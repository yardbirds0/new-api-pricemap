package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"new-api-pricemap/internal/collectors/kit"
)

const (
	defaultAATTSPageURL          = "https://artificialanalysis.ai/text-to-speech"
	defaultAASTTOfflinePageURL   = "https://artificialanalysis.ai/speech-to-text"
	defaultAASTTStreamingPageURL = "https://artificialanalysis.ai/speech-to-text/streaming"
	defaultCovalTTSPageURL       = "https://benchmarks.coval.ai/tts"
	defaultCovalSTTPageURL       = "https://benchmarks.coval.ai/stt"
)

type speechBenchmarkSourceURLs struct {
	AATTS          string
	AASTTOffline   string
	AASTTStreaming string
	CovalTTS       string
	CovalSTT       string
}

func defaultSpeechBenchmarkURLs() speechBenchmarkSourceURLs {
	return speechBenchmarkSourceURLs{
		AATTS:          defaultAATTSPageURL,
		AASTTOffline:   defaultAASTTOfflinePageURL,
		AASTTStreaming: defaultAASTTStreamingPageURL,
		CovalTTS:       defaultCovalTTSPageURL,
		CovalSTT:       defaultCovalSTTPageURL,
	}
}

type speechBenchmarkRecord struct {
	BenchmarkSource string // "artificial-analysis" or "coval"
	SourceURL       string
	ModelType       string // "tts" or "asr"
	Mode            string // "offline", "streaming", or ""
	HostSourceID    string // canonical source_id in PriceMap (e.g. "elevenlabs", "together-ai")
	CreatorSourceID string // optional creator publisher_id
	RawSlug         string
	ModelSlug       string
	Name            string
	ReleaseDate     string
	IsRep           bool
	Fields          Object
}

// extractNextFStreamText decodes all Next.js App Router RSC payload strings from
// `self.__next_f.push([1,"..."])` script tags using a literal JS string scanner.
func extractNextFStreamText(html string) string {
	const marker = `self.__next_f.push([1,"`
	var sb strings.Builder
	pos := 0
	for {
		idx := strings.Index(html[pos:], marker)
		if idx < 0 {
			break
		}
		start := pos + idx + len(marker)
		i := start
		for i < len(html) {
			ch := html[i]
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '"' {
				break
			}
			i++
		}
		if i >= len(html) {
			break
		}
		rawQuoted := `"` + html[start:i] + `"`
		var decoded string
		if err := json.Unmarshal([]byte(rawQuoted), &decoded); err == nil {
			sb.WriteString(decoded)
			sb.WriteByte('\n')
		}
		pos = i + 1
	}
	return sb.String()
}

// extractJSONObjectArraysContaining scans decoded RSC text for JSON arrays of objects
// whose text contains anchorKey and parses each unique outermost array once.
func extractJSONObjectArraysContaining(text, anchorKey string) [][]map[string]any {
	var out [][]map[string]any
	seenStarts := map[int]bool{}
	offset := 0
	for {
		rel := strings.Index(text[offset:], anchorKey)
		if rel < 0 {
			break
		}
		pos := offset + rel
		offset = pos + len(anchorKey)

		searchEnd := pos
		for attempts := 0; attempts < 140; attempts++ {
			s := strings.LastIndex(text[:searchEnd], "[{")
			if s < 0 {
				break
			}
			if seenStarts[s] {
				break
			}
			end := findBalancedJSONArrayEnd(text, s)
			if end >= pos {
				seenStarts[s] = true
				var arr []map[string]any
				if err := json.Unmarshal([]byte(text[s:end+1]), &arr); err == nil && len(arr) > 0 {
					out = append(out, arr)
				}
				break
			}
			searchEnd = s
		}
	}
	return out
}

func findBalancedJSONArrayEnd(text string, start int) int {
	if start < 0 || start >= len(text) || text[start] != '[' {
		return -1
	}
	depth := 0
	inStr := false
	esc := false
	limit := start + 2_000_000
	if limit > len(text) {
		limit = len(text)
	}
	for i := start; i < limit; i++ {
		c := text[i]
		if inStr {
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func speechFloat(obj map[string]any, key string) (float64, bool) {
	if obj == nil {
		return 0, false
	}
	v, ok := obj[key]
	if !ok || v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return 0, false
		}
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case string:
		s := strings.TrimSpace(t)
		if s == "" || strings.EqualFold(s, "$NaN") || strings.EqualFold(s, "nan") {
			return 0, false
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	}
	return 0, false
}

func roundFloat(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

func speechMap(obj map[string]any, key string) map[string]any {
	if obj == nil {
		return nil
	}
	if m, ok := obj[key].(map[string]any); ok {
		return m
	}
	return nil
}

func speechStr(obj map[string]any, key string) string {
	if obj == nil {
		return ""
	}
	if s, ok := obj[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func mapSpeechVendorSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "-")
	switch s {
	case "alibaba", "alibaba_cloud", "alibaba-cloud", "qwen", "dashscope":
		return "alibaba-qwen"
	case "assemblyai":
		return "assemblyai"
	case "byteplus", "bytedance", "bytedance-seed", "volcengine", "doubao":
		return "bytedance-ark"
	case "cartesia":
		return "cartesia"
	case "deepgram":
		return "deepgram"
	case "deepinfra":
		return "deepinfra"
	case "elevenlabs", "eleven-labs":
		return "elevenlabs"
	case "fishaudio", "fish-audio", "fish_audio":
		return "fish-audio"
	case "google", "gemini", "google-gemini", "google_cloud":
		return "google-gemini"
	case "groq":
		return "groq"
	case "meta", "meta-ai":
		return "meta"
	case "minimax", "minimax-cn", "minimax_cn":
		return "minimax-cn"
	case "mistral", "mistralai":
		return "mistral"
	case "nvidia":
		return "nvidia"
	case "openai":
		return "openai"
	case "siliconflow":
		return "siliconflow"
	case "stepfun", "step-fun":
		return "stepfun"
	case "together", "togetherai", "together-ai", "together_ai":
		return "together-ai"
	case "xai", "x-ai", "grok":
		return "xai"
	case "xiaomi", "xiaomi-mimo", "mimo":
		return "xiaomi-mimo"
	case "zhipu", "zhipu-ai", "glm":
		return "zhipu"
	default:
		return s
	}
}

func parseArtificialAnalysisTTSPage(html, pageURL string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	arrays := extractJSONObjectArraysContaining(stream, `"pricePer1mCharacters"`)
	var out []speechBenchmarkRecord
	seen := map[string]bool{}
	for _, arr := range arrays {
		for _, item := range arr {
			slug := speechStr(item, "slug")
			name := speechStr(item, "name")
			if slug == "" && name == "" {
				continue
			}
			hostObj := speechMap(item, "host")
			mdlObj := speechMap(item, "model")
			crObj := speechMap(mdlObj, "creator")
			hostSrc := mapSpeechVendorSlug(speechStr(hostObj, "slug"))
			crSrc := mapSpeechVendorSlug(speechStr(crObj, "slug"))
			if hostSrc == "" {
				hostSrc = crSrc
			}
			if hostSrc == "" {
				continue
			}

			fields := Object{}
			if lp := speechMap(item, "latencyPerformance"); len(lp) > 0 {
				if v, ok := speechFloat(lp, "medianTimeToFirstAudioMs"); ok && v > 0 {
					fields["ttfa_ms"] = roundFloat(v, 1)
				}
				if v, ok := speechFloat(lp, "p90TimeToFirstAudioMs"); ok && v > 0 {
					fields["ttfa_p90_ms"] = roundFloat(v, 1)
				}
				if v, ok := speechFloat(lp, "medianFirstAudioChunkMs"); ok && v > 0 {
					fields["first_audio_chunk_ms"] = roundFloat(v, 1)
				}
				if v, ok := speechFloat(lp, "medianEnergyOnsetOffsetMs"); ok && v >= 0 {
					fields["energy_onset_offset_ms"] = roundFloat(v, 1)
				}
				if pa, ok := lp["progressiveAudio"].(bool); ok {
					fields["progressive_audio"] = pa
				}
				if v, ok := speechFloat(lp, "sampleCount"); ok && v > 0 {
					fields["sample_count"] = int(v)
				}
			}
			if pf := speechMap(item, "performance"); len(pf) > 0 {
				if v, ok := speechFloat(pf, "medianCharactersPerSecond"); ok && v > 0 {
					fields["chars_per_second"] = roundFloat(v, 1)
				}
				if v, ok := speechFloat(pf, "medianGenerationTimeSeconds"); ok && v > 0 {
					fields["generation_time_seconds"] = roundFloat(v, 2)
				}
			}
			if elo, ok := speechFloat(mdlObj, "qualityElo"); ok && elo > 0 {
				fields["elo"] = roundFloat(elo, 1)
				if lo, okLo := speechFloat(mdlObj, "qualityEloCi95Lower"); okLo && lo > 0 {
					fields["elo_ci_lower"] = roundFloat(lo, 1)
				}
				if hi, okHi := speechFloat(mdlObj, "qualityEloCi95Upper"); okHi && hi > 0 {
					fields["elo_ci_upper"] = roundFloat(hi, 1)
				}
			}
			if len(fields) == 0 {
				continue
			}
			if slug != "" {
				fields["aa_slug"] = slug
			}
			if name != "" {
				fields["aa_name"] = name
			}

			dedupKey := hostSrc + "|" + strings.ToLower(slug+"|"+name)
			if seen[dedupKey] {
				continue
			}
			seen[dedupKey] = true

			isRep, _ := item["isRepresentative"].(bool)
			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "artificial-analysis",
				SourceURL:       pageURL,
				ModelType:       "tts",
				HostSourceID:    hostSrc,
				CreatorSourceID: crSrc,
				RawSlug:         slug,
				ModelSlug:       speechStr(mdlObj, "slug"),
				Name:            name,
				ReleaseDate:     kit.NormalizeReleaseDate(speechStr(mdlObj, "releaseDate")),
				IsRep:           isRep,
				Fields:          fields,
			})
		}
	}
	return out
}

func parseArtificialAnalysisSTTOfflinePage(html, pageURL string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	arrays := extractJSONObjectArraysContaining(stream, `"defaultSelectedApi"`)
	var out []speechBenchmarkRecord
	seen := map[string]bool{}
	for _, arr := range arrays {
		for _, item := range arr {
			hostObj := speechMap(item, "host")
			if len(hostObj) == 0 {
				continue
			}
			mdlObj := speechMap(item, "model")
			crObj := speechMap(mdlObj, "creator")
			hostSrc := mapSpeechVendorSlug(speechStr(hostObj, "slug"))
			crSrc := mapSpeechVendorSlug(speechStr(crObj, "slug"))
			if hostSrc == "" {
				hostSrc = crSrc
			}
			name := speechStr(item, "name")
			if name == "" {
				name = speechStr(item, "displayName")
			}
			if hostSrc == "" || name == "" {
				continue
			}

			fields := Object{}
			if wer, ok := speechFloat(item, "aaWerIndex"); ok && wer >= 0 && wer <= 1 {
				fields["wer_percent"] = roundFloat(wer*100, 2)
			} else if wer2, ok := speechFloat(item, "wordErrorRate"); ok && wer2 >= 0 && wer2 <= 1 {
				fields["wer_percent"] = roundFloat(wer2*100, 2)
			}
			if pf := speechMap(item, "performance"); len(pf) > 0 {
				if sf, ok := speechFloat(pf, "medianSpeedFactor"); ok && sf > 0 {
					fields["speed_factor"] = roundFloat(sf, 1)
				}
			}
			if len(fields) == 0 {
				continue
			}
			fields["aa_name"] = name
			fields["mode"] = "offline"

			dedupKey := hostSrc + "|" + strings.ToLower(name)
			if seen[dedupKey] {
				continue
			}
			seen[dedupKey] = true

			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "artificial-analysis",
				SourceURL:       pageURL,
				ModelType:       "asr",
				Mode:            "offline",
				HostSourceID:    hostSrc,
				CreatorSourceID: crSrc,
				RawSlug:         speechStr(item, "hostsUrl"),
				ModelSlug:       speechStr(mdlObj, "name"),
				Name:            name,
				ReleaseDate:     kit.NormalizeReleaseDate(speechStr(mdlObj, "releaseDate")),
				IsRep:           true,
				Fields:          fields,
			})
		}
	}

	// Also capture top Speed Factor chart models not in the top-27 WER table (e.g. Groq Whisper v3, Together Parakeet).
	for _, chartArr := range extractJSONObjectArraysContaining(stream, `"displayValue"`) {
		if len(chartArr) < 5 {
			continue
		}
		isSpeedChart := true
		for _, item := range chartArr {
			dv := speechStr(item, "displayValue")
			if dv == "" || strings.Contains(dv, "%") || strings.Contains(dv, "$") {
				isSpeedChart = false
				break
			}
			if v, ok := speechFloat(item, "value"); !ok || v <= 1 {
				isSpeedChart = false
				break
			}
		}
		if !isSpeedChart {
			continue
		}
		for _, item := range chartArr {
			label := speechStr(item, "label")
			val, ok := speechFloat(item, "value")
			if label == "" || !ok || val <= 1 {
				continue
			}
			hostSrc := ""
			if idx := strings.LastIndex(label, ","); idx > 0 {
				hostSrc = mapSpeechVendorSlug(label[idx+1:])
			}
			if hostSrc == "" {
				logo := speechStr(item, "logo")
				if slash := strings.LastIndex(logo, "/"); slash >= 0 {
					stem := strings.TrimSuffix(strings.TrimSuffix(logo[slash+1:], ".svg"), ".png")
					hostSrc = mapSpeechVendorSlug(stem)
				}
			}
			if hostSrc == "" {
				continue
			}
			dedupKey := hostSrc + "|" + strings.ToLower(label)
			if seen[dedupKey] {
				continue
			}
			seen[dedupKey] = true
			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "artificial-analysis",
				SourceURL:       pageURL,
				ModelType:       "asr",
				Mode:            "offline",
				HostSourceID:    hostSrc,
				Name:            label,
				IsRep:           false,
				Fields: Object{
					"speed_factor": roundFloat(val, 1),
					"aa_name":      label,
					"mode":         "offline",
				},
			})
		}
	}
	return out
}

func parseArtificialAnalysisSTTStreamingPage(html, pageURL string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	arrays := extractJSONObjectArraysContaining(stream, `"aaWerStreamingIndex"`)
	var out []speechBenchmarkRecord
	seen := map[string]bool{}
	for _, arr := range arrays {
		for _, item := range arr {
			hostObj := speechMap(item, "host")
			mdlObj := speechMap(item, "model")
			crObj := speechMap(mdlObj, "creator")
			hostSrc := mapSpeechVendorSlug(speechStr(hostObj, "slug"))
			crSrc := mapSpeechVendorSlug(speechStr(crObj, "slug"))
			if hostSrc == "" {
				hostSrc = crSrc
			}
			name := speechStr(item, "name")
			if name == "" {
				name = speechStr(item, "displayName")
			}
			if hostSrc == "" || name == "" {
				continue
			}

			fields := Object{}
			if wer, ok := speechFloat(item, "aaWerStreamingIndex"); ok && wer >= 0 && wer <= 1 {
				fields["streaming_wer_percent"] = roundFloat(wer*100, 2)
			}
			if ttfp, ok := speechFloat(item, "timeToFirstPartialTranscriptSeconds"); ok && ttfp > 0 {
				fields["ttfp_ms"] = roundFloat(ttfp*1000, 1)
			}
			if ttfn, ok := speechFloat(item, "timeToFinalTranscriptSeconds"); ok && ttfn > 0 {
				fields["final_latency_ms"] = roundFloat(ttfn*1000, 1)
			}
			if len(fields) == 0 {
				continue
			}
			fields["aa_name"] = name
			fields["mode"] = "streaming"

			dedupKey := hostSrc + "|" + strings.ToLower(name)
			if seen[dedupKey] {
				continue
			}
			seen[dedupKey] = true

			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "artificial-analysis",
				SourceURL:       pageURL,
				ModelType:       "asr",
				Mode:            "streaming",
				HostSourceID:    hostSrc,
				CreatorSourceID: crSrc,
				RawSlug:         speechStr(item, "hostsUrl"),
				ModelSlug:       speechStr(mdlObj, "name"),
				Name:            name,
				ReleaseDate:     kit.NormalizeReleaseDate(speechStr(mdlObj, "releaseDate")),
				IsRep:           true,
				Fields:          fields,
			})
		}
	}
	return out
}

var reCovalMetricObj = regexp.MustCompile(`\{"provider":"[^"]+","model":"[^"]+","metric_type":"[^"]+"[^}]+\}`)

func parseCovalSpeechPage(html, pageURL, modelType string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	matches := reCovalMetricObj.FindAllString(stream, -1)
	if len(matches) == 0 {
		return nil
	}
	type covalAgg struct {
		provider string
		model    string
		fields   Object
	}
	byKey := map[string]*covalAgg{}
	var order []string
	for _, raw := range matches {
		var row map[string]any
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			continue
		}
		if ins, ok := row["insufficient_samples"].(bool); ok && ins {
			continue
		}
		prov := speechStr(row, "provider")
		mdl := speechStr(row, "model")
		mtype := speechStr(row, "metric_type")
		if prov == "" || mdl == "" || mtype == "" {
			continue
		}
		key := strings.ToLower(prov + "|" + mdl)
		agg, ok := byKey[key]
		if !ok {
			agg = &covalAgg{provider: prov, model: mdl, fields: Object{}}
			byKey[key] = agg
			order = append(order, key)
		}
		p50, hasP50 := speechFloat(row, "p50")
		p90, hasP90 := speechFloat(row, "p90")
		avg, hasAvg := speechFloat(row, "avg_value")
		sc, hasSC := speechFloat(row, "sample_count")
		if hasSC && sc > 0 && agg.fields["sample_count"] == nil {
			agg.fields["sample_count"] = int(sc)
		}
		if modelType == "tts" {
			switch mtype {
			case "TTFA":
				// Coval TTS TTFA is already in milliseconds
				if hasP50 && p50 > 0 {
					agg.fields["ttfa_ms"] = roundFloat(p50, 1)
				} else if hasAvg && avg > 0 {
					agg.fields["ttfa_ms"] = roundFloat(avg, 1)
				}
				if hasP90 && p90 > 0 {
					agg.fields["ttfa_p90_ms"] = roundFloat(p90, 1)
				}
			case "TTFARoundtrip":
				if hasP50 && p50 > 0 {
					agg.fields["ttfa_roundtrip_ms"] = roundFloat(p50, 1)
				}
			case "TTFALeadingSilence":
				if hasP50 && p50 >= 0 {
					agg.fields["ttfa_leading_silence_ms"] = roundFloat(p50, 1)
				}
			case "WER":
				// Coval WER is already a percentage (e.g. 1.71 = 1.71%)
				if hasAvg && avg >= 0 && avg <= 100 {
					agg.fields["wer_percent"] = roundFloat(avg, 2)
				}
			}
		} else {
			switch mtype {
			case "TTFS":
				// Coval STT TTFS (Time to Final Segment) is in seconds -> convert to ms
				if hasP50 && p50 > 0 {
					agg.fields["final_latency_ms"] = roundFloat(p50*1000, 1)
				} else if hasAvg && avg > 0 {
					agg.fields["final_latency_ms"] = roundFloat(avg*1000, 1)
				}
				if hasP90 && p90 > 0 {
					agg.fields["final_latency_p90_ms"] = roundFloat(p90*1000, 1)
				}
			case "TTFT":
				// Coval STT TTFT (Time to First Token) is in seconds -> convert to ms
				if hasP50 && p50 > 0 {
					agg.fields["ttfp_ms"] = roundFloat(p50*1000, 1)
				} else if hasAvg && avg > 0 {
					agg.fields["ttfp_ms"] = roundFloat(avg*1000, 1)
				}
			case "WER":
				if hasAvg && avg >= 0 && avg <= 100 {
					agg.fields["streaming_wer_percent"] = roundFloat(avg, 2)
				}
			}
		}
	}

	var out []speechBenchmarkRecord
	for _, k := range order {
		agg := byKey[k]
		if len(agg.fields) == 0 {
			continue
		}
		hostSrc := mapSpeechVendorSlug(agg.provider)
		if hostSrc == "" {
			continue
		}
		agg.fields["coval_model"] = agg.provider + "/" + agg.model
		mode := ""
		if modelType == "asr" {
			mode = "streaming"
			agg.fields["mode"] = "streaming"
		}
		out = append(out, speechBenchmarkRecord{
			BenchmarkSource: "coval",
			SourceURL:       pageURL,
			ModelType:       modelType,
			Mode:            mode,
			HostSourceID:    hostSrc,
			RawSlug:         agg.model,
			ModelSlug:       agg.model,
			Name:            agg.model,
			IsRep:           true,
			Fields:          agg.fields,
		})
	}
	return out
}

// canonicalSpeechKey produces a deterministic vendor-scoped key that normalizes
// separators and strips trailing vendor/date labels without collapsing versions.
var (
	reSpeechParenDate   = regexp.MustCompile(`\s*\((?:(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\s+20\d{2}|20\d{2})\)\s*$`)
	reSpeechSlugDate    = regexp.MustCompile(`-(?:jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)-20\d{2}$`)
	reSpeechNonAlnum    = regexp.MustCompile(`[^a-z0-9]+`)
	reSpeechHostSuffix  = regexp.MustCompile(`,\s*(?:elevenlabs|assemblyai|deepgram|openai|google|mistral|stepfun|minimax|alibaba\s+cloud|xai|xiaomi|cartesia|together\s*ai|deepinfra|groq|meta|nvidia|byteplus|bytedance)$`)
)

func canonicalSpeechKey(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	// Strip URL paths like /speech-to-text/models/...
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	s = reSpeechHostSuffix.ReplaceAllString(s, "")
	s = reSpeechParenDate.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	// Strip leading vendor slug prefixes used by AA (e.g. elevenlabs_eleven-v4 -> eleven-v4)
	for _, pref := range []string{
		"alibaba_cloud_", "alibaba-cloud-", "alibaba_",
		"assemblyai_", "deepgram_", "deepinfra_", "elevenlabs_",
		"fishaudio_", "google_", "groq_", "meta_", "minimax_",
		"mistral_", "nvidia_", "openai_", "stepfun_", "togetherai_",
		"xai_", "xiaomi_", "zhipu_", "cartesia_",
		"elevenlabs ", "deepgram ", "openai ", "mistral ", "fish audio ",
	} {
		if strings.HasPrefix(s, pref) && len(s) > len(pref)+1 {
			// Preserve model IDs whose official ID legitimately starts with the vendor prefix
			// (e.g. "assemblyai-tts-1", "eleven_v4") by only stripping underscore/space vendor prefixes
			// unless the remainder still has a full model stem.
			rem := strings.TrimPrefix(s, pref)
			if pref == "assemblyai_" || pref == "elevenlabs_" || pref == "deepgram_" ||
				pref == "alibaba_cloud_" || pref == "fishaudio_" || pref == "google_" ||
				pref == "minimax_" || pref == "mistral_" || pref == "openai_" ||
				pref == "stepfun_" || pref == "xai_" || pref == "xiaomi_" ||
				pref == "deepinfra_" || pref == "togetherai_" || pref == "groq_" ||
				strings.HasSuffix(pref, " ") {
				s = rem
			}
		}
	}
	s = reSpeechSlugDate.ReplaceAllString(s, "")
	// Strip redundant trailing vendor tag (e.g. speech-02-hd-minimax)
	for _, suf := range []string{"-minimax", "-replicate"} {
		s = strings.TrimSuffix(s, suf)
	}
	s = reSpeechNonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// speechBenchmarkAliasMap maps verified exact AA/Coval benchmark keys (scoped by source_id + model_type)
// to our exact catalog official_id. Every entry is verified against live vendor pages; never used across versions.
var speechBenchmarkAliasMap = map[string]string{
	// ElevenLabs TTS
	"elevenlabs|tts|flash-v2-5":      "eleven_flash_v2_5",
	"elevenlabs|tts|multilingual-v2": "eleven_multilingual_v2",
	"elevenlabs|tts|eleven-v3":       "eleven_v3",
	"elevenlabs|tts|eleven-v4":       "eleven_v4",
	"elevenlabs|tts|eleven-v4-turbo": "eleven_v4_turbo",
	// ElevenLabs ASR
	"elevenlabs|asr|scribe-v2":          "scribe_v2",
	"elevenlabs|asr|scribe-v2-realtime": "scribe_v2_realtime",
	"elevenlabs|asr|scribe-v3":          "scribe_v3",
	"elevenlabs|asr|scribe-v3-live":     "scribe_v3_live",
	// Deepgram TTS & ASR
	"deepgram|tts|flux":             "flux-tts",
	"deepgram|tts|flux-tts":         "flux-tts",
	"deepgram|tts|aura-2-thalia-en": "aura-2",
	"deepgram|tts|flux-haley-en":    "flux-tts",
	"deepgram|asr|flux":             "flux-general-en",
	"deepgram|asr|nova-3-realtime":  "nova-3-streaming",
	"deepgram|asr|streaming|nova-3": "nova-3-streaming",
	// AssemblyAI
	"assemblyai|asr|stt-3-7-realtime-agent":          "assemblyai-stt-3-7-realtime-agent",
	"assemblyai|asr|universal-3-6-pro-realtime-min-latency": "universal-3-6-pro",
	"assemblyai|asr|universal-streaming":             "universal-streaming-english",
	// Fish Audio
	"fish-audio|tts|drama3":       "drama-3",
	"fish-audio|tts|openaudio-s1": "s1",
	"fish-audio|tts|fishaudio-s2-pro": "s2-pro",
	// OpenAI
	"openai|asr|whisper": "whisper-1",
	// Google Gemini
	"google-gemini|tts|gemini-3-1-tts":           "gemini-3.1-flash-tts-preview",
	"google-gemini|tts|gemini-3-1-flash-tts":     "gemini-3.1-flash-tts-preview",
	"google-gemini|tts|gemini-2-5-flash":         "gemini-2.5-flash-preview-tts",
	"google-gemini|tts|gemini-2-5-pro":           "gemini-2.5-pro-preview-tts",
	// Mistral
	"mistral|tts|voxtral-3-tts":                        "voxtral-mini-tts-3-0",
	"mistral|tts|voxtral-3-1-tts":                      "voxtral-mini-tts-3-1",
	"mistral|asr|voxtral-mini-transcribe-realtime-3-480ms": "voxtral-mini-transcribe-realtime-3-0",
	// Meta
	"meta|asr|muse-voice-transcribe": "muse-voice-transcribe-1.0",
	// xAI
	"xai|tts|xai-text-to-speech":            "grok-tts",
	"xai|asr|grok-voice-transcribe-2-0-streaming": "grok-voice-transcribe-2.0-streaming",
	// Alibaba Qwen
	"alibaba-qwen|asr|qwen-audio-3-1-asr-flash-message-streaming": "qwen-audio-3.1-asr-flash-streaming",
	"alibaba-qwen|asr|fun-realtime-asr-preview":                   "fun-asr-realtime",
	"alibaba-qwen|tts|qwen-audio-3-1-tts-flash-controlled-voice":  "qwen-audio-3.1-tts-flash",
	// MiniMax
	"minimax-cn|tts|t2a-01-hd":    "speech-01-hd",
	"minimax-cn|tts|t2a-01-turbo": "speech-01-turbo",
	// Groq (channel)
	"groq|asr|whisper-l-v3":       "whisper-large-v3",
	"groq|asr|whisper-l-v3-turbo": "whisper-large-v3-turbo",
	// Together AI (channel)
	"together-ai|asr|nemotron-3-asr-80ms": "nvidia/nemotron-3-asr-streaming-0.6b",
	"together-ai|asr|parakeet-tdt-0-6b-v3": "nvidia/parakeet-tdt-0.6b-v3",
	// DeepInfra (channel)
	"deepinfra|asr|voxtral-small": "voxtral-small-24b-2507",
}

func isStreamingSpeechModelID(id string) bool {
	l := strings.ToLower(id)
	return strings.Contains(l, "realtime") ||
		strings.Contains(l, "streaming") ||
		strings.Contains(l, "stream") ||
		strings.Contains(l, "-live") ||
		strings.Contains(l, "_live") ||
		strings.HasPrefix(l, "flux-general") ||
		strings.HasPrefix(l, "gpt-live-")
}

// speechRecordPreference scores competing AA variants for the exact same catalog model
// (e.g. preferring the canonical non-suffixed variant with TTFA over a controlled-voice variant).
func speechRecordPreference(r speechBenchmarkRecord) int {
	score := 0
	if r.IsRep {
		score += 4
	}
	if r.Fields["ttfa_ms"] != nil || r.Fields["ttfp_ms"] != nil || r.Fields["speed_factor"] != nil {
		score += 8
	}
	if r.Fields["elo"] != nil || r.Fields["wer_percent"] != nil || r.Fields["streaming_wer_percent"] != nil {
		score += 4
	}
	sl := strings.ToLower(r.RawSlug + " " + r.Name)
	if strings.Contains(sl, "controlled-voice") || strings.Contains(sl, "provider-voice") || strings.Contains(sl, "preview") {
		score -= 3
	}
	return score
}

func (a *App) applySpeechBenchmarks(records []speechBenchmarkRecord, checkedAt string) (int, int) {
	if len(records) == 0 {
		return 0, 0
	}
	models, err := a.store.List("models")
	if err != nil {
		return 0, 0
	}

	// Index speech models in store by (source_id, model_type, canonicalKey)
	type modelEntry struct {
		res       Resource
		sourceID  string
		modelType string
		official  string
		streaming bool
	}
	exactLookup := map[string][]modelEntry{} // "source|type|canonical" -> models
	idLookup := map[string][]modelEntry{}    // "source|type|lower_official_id" -> models

	for _, m := range models {
		mt := normalizeModelType(str(m.Data, "model_type"))
		if mt != "asr" && mt != "tts" {
			continue
		}
		if boolean(m.Data, "locked") || str(m.Data, "origin") == "local" {
			continue
		}
		sid := str(m.Data, "source_id")
		oid := str(m.Data, "official_id")
		if sid == "" || oid == "" {
			continue
		}
		ent := modelEntry{
			res:       m,
			sourceID:  sid,
			modelType: mt,
			official:  oid,
			streaming: isStreamingSpeechModelID(oid),
		}
		idKey := sid + "|" + mt + "|" + strings.ToLower(oid)
		idLookup[idKey] = append(idLookup[idKey], ent)

		ck := canonicalSpeechKey(oid)
		if ck != "" {
			exactLookup[sid+"|"+mt+"|"+ck] = append(exactLookup[sid+"|"+mt+"|"+ck], ent)
		}
		// Also index stripped-org ID for channel models (e.g. "openai/whisper-large-v3" -> "whisper-large-v3")
		if idx := strings.LastIndex(oid, "/"); idx > 0 {
			ckBare := canonicalSpeechKey(oid[idx+1:])
			if ckBare != "" && ckBare != ck {
				exactLookup[sid+"|"+mt+"|"+ckBare] = append(exactLookup[sid+"|"+mt+"|"+ckBare], ent)
			}
		}
	}

	// Best record per (modelID, benchmarkSource, mode)
	type chosenRec struct {
		rec   speechBenchmarkRecord
		score int
	}
	bestByModel := map[string]map[string]chosenRec{} // modelID -> "benchSource|mode" -> chosenRec

	matchCandidates := func(r speechBenchmarkRecord) []modelEntry {
		keys := []string{}
		seenK := map[string]bool{}
		addK := func(raw string) {
			ck := canonicalSpeechKey(raw)
			if ck != "" && !seenK[ck] {
				seenK[ck] = true
				keys = append(keys, ck)
			}
		}
		addK(r.RawSlug)
		addK(r.ModelSlug)
		addK(r.Name)

		// 1. Check explicit alias map first (mode-scoped before generic)
		for _, ck := range keys {
			if r.Mode != "" {
				if targetOID, ok := speechBenchmarkAliasMap[r.HostSourceID+"|"+r.ModelType+"|"+r.Mode+"|"+ck]; ok {
					if hits := idLookup[r.HostSourceID+"|"+r.ModelType+"|"+strings.ToLower(targetOID)]; len(hits) > 0 {
						return hits
					}
				}
			}
			if targetOID, ok := speechBenchmarkAliasMap[r.HostSourceID+"|"+r.ModelType+"|"+ck]; ok {
				if hits := idLookup[r.HostSourceID+"|"+r.ModelType+"|"+strings.ToLower(targetOID)]; len(hits) > 0 {
					return hits
				}
			}
		}
		// 2. Check exact canonical key match within same (source_id, model_type)
		for _, ck := range keys {
			if hits := exactLookup[r.HostSourceID+"|"+r.ModelType+"|"+ck]; len(hits) > 0 {
				return hits
			}
		}
		return nil
	}

	matchedRecords := 0
	for _, r := range records {
		hits := matchCandidates(r)
		if len(hits) == 0 {
			continue
		}
		// For ASR, enforce streaming vs offline alignment unless there is only 1 SKU
		// (like meta/muse-voice-transcribe-1.0) or explicit alias match.
		var filtered []modelEntry
		for _, h := range hits {
			if r.ModelType == "asr" && r.Mode != "" {
				if r.Mode == "streaming" && !h.streaming && r.HostSourceID != "meta" && !strings.HasPrefix(strings.ToLower(h.official), "universal-3") {
					continue
				}
				if r.Mode == "offline" && h.streaming && h.official != "fun-asr-realtime" {
					continue
				}
			}
			filtered = append(filtered, h)
		}
		if len(filtered) == 0 {
			continue
		}
		matchedRecords++
		pref := speechRecordPreference(r)
		slot := r.BenchmarkSource + "|" + r.Mode
		for _, h := range filtered {
			if bestByModel[h.res.ID] == nil {
				bestByModel[h.res.ID] = map[string]chosenRec{}
			}
			cur, exists := bestByModel[h.res.ID][slot]
			if !exists || pref > cur.score {
				bestByModel[h.res.ID][slot] = chosenRec{rec: r, score: pref}
			}
		}
	}

	updatedModels := 0
	for modelID, slots := range bestByModel {
		old, err := a.store.Get("models", modelID)
		if err != nil || boolean(old.Data, "locked") || str(old.Data, "origin") == "local" {
			continue
		}
		next := clone(old.Data)
		profiles := object(next, "capability_profiles")
		if profiles == nil {
			profiles = Object{}
		}

		// Merge slots by benchmark source ("artificial-analysis" vs "coval")
		byBench := map[string]Object{}
		bestRelDate := ""
		for _, ch := range slots {
			r := ch.rec
			if bestRelDate == "" && r.BenchmarkSource == "artificial-analysis" && r.ReleaseDate != "" {
				bestRelDate = r.ReleaseDate
			}
			scope := "speech_performance:" + r.BenchmarkSource
			prof := byBench[scope]
			if prof == nil {
				prof = Object{
					"scope":       scope,
					"provider_id": r.BenchmarkSource,
					"conditions":  Object{},
					"fields":      Object{},
				}
				byBench[scope] = prof
			}
			fields := object(prof, "fields")
			for fk, fv := range r.Fields {
				fields[fk] = Object{
					"value":      fv,
					"origin":     "reference",
					"url":        r.SourceURL,
					"checked_at": checkedAt,
				}
			}
			prof["fields"] = fields
		}

		for scope, prof := range byBench {
			profiles[scope] = prof
		}
		next["capability_profiles"] = profiles
		if str(next, "released_at") == "" && bestRelDate != "" {
			next["released_at"] = bestRelDate
		}

		if encoded(old.Data) == encoded(next) {
			continue
		}
		if _, pErr := a.store.Put("models", modelID, next, old.Version); pErr == nil {
			updatedModels++
		}
	}
	return matchedRecords, updatedModels
}

func (a *App) fetchSpeechBenchmarkHTML(ctx context.Context, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; PriceMap/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SyncSpeechBenchmarks fetches public speech latency/speed/accuracy leaderboards from
// Artificial Analysis (TTS, STT offline, STT streaming) and Coval (TTS, STT) with no API key required.
func (a *App) SyncSpeechBenchmarks(ctx context.Context) Object {
	return a.syncSpeechBenchmarksWithURLs(ctx, defaultSpeechBenchmarkURLs())
}

func (a *App) syncSpeechBenchmarksWithURLs(ctx context.Context, urls speechBenchmarkSourceURLs) Object {
	type fetchSpec struct {
		name  string
		url   string
		parse func(html, u string) []speechBenchmarkRecord
	}
	specs := []fetchSpec{
		{"aa_tts", urls.AATTS, parseArtificialAnalysisTTSPage},
		{"aa_stt_offline", urls.AASTTOffline, parseArtificialAnalysisSTTOfflinePage},
		{"aa_stt_streaming", urls.AASTTStreaming, parseArtificialAnalysisSTTStreamingPage},
		{"coval_tts", urls.CovalTTS, func(h, u string) []speechBenchmarkRecord { return parseCovalSpeechPage(h, u, "tts") }},
		{"coval_stt", urls.CovalSTT, func(h, u string) []speechBenchmarkRecord { return parseCovalSpeechPage(h, u, "asr") }},
	}

	var mu sync.Mutex
	var allRecords []speechBenchmarkRecord
	perSource := Object{}
	errorsList := []string{}

	var wg sync.WaitGroup
	for _, sp := range specs {
		if strings.TrimSpace(sp.url) == "" {
			continue
		}
		spec := sp
		wg.Add(1)
		go func() {
			defer wg.Done()
			fCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			html, err := a.fetchSpeechBenchmarkHTML(fCtx, spec.url)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errorsList = append(errorsList, spec.name+": "+err.Error())
				perSource[spec.name] = Object{"status": "failed", "error": err.Error()}
				return
			}
			recs := spec.parse(html, spec.url)
			allRecords = append(allRecords, recs...)
			perSource[spec.name] = Object{"status": "ok", "records": len(recs)}
		}()
	}
	wg.Wait()
	sort.Strings(errorsList)

	checkedAt := now()
	matched, updated := a.applySpeechBenchmarks(allRecords, checkedAt)

	status := "ok"
	if len(errorsList) > 0 && len(allRecords) > 0 {
		status = "partial"
	} else if len(allRecords) == 0 && len(errorsList) > 0 {
		status = "failed"
	}
	return Object{
		"status":          status,
		"total_records":   len(allRecords),
		"records_matched": matched,
		"models_updated":  updated,
		"sources":         perSource,
		"errors":          errorsList,
	}
}
