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
	defaultCekuraTTSPageURL      = "https://benchmarks.cekura.ai/text-to-speech"
	defaultCekuraSTTPageURL      = "https://benchmarks.cekura.ai/stt"
	defaultHFOpenASRURL          = "https://huggingface.co/api/datasets/hf-audio/open-asr-leaderboard/leaderboard"
	defaultTTSArenaV2URL         = "https://tts-agi-tts-arena-v2.hf.space/api/leaderboard?type=tts"
)

type speechBenchmarkSourceURLs struct {
	AATTS          string
	AASTTOffline   string
	AASTTStreaming string
	CovalTTS       string
	CovalSTT       string
	CekuraTTS      string
	CekuraSTT      string
	HFOpenASR      string
	TTSArenaV2     string
}

func defaultSpeechBenchmarkURLs() speechBenchmarkSourceURLs {
	return speechBenchmarkSourceURLs{
		AATTS:          defaultAATTSPageURL,
		AASTTOffline:   defaultAASTTOfflinePageURL,
		AASTTStreaming: defaultAASTTStreamingPageURL,
		CovalTTS:       defaultCovalTTSPageURL,
		CovalSTT:       defaultCovalSTTPageURL,
		CekuraTTS:      defaultCekuraTTSPageURL,
		CekuraSTT:      defaultCekuraSTTPageURL,
		HFOpenASR:      defaultHFOpenASRURL,
		TTSArenaV2:     defaultTTSArenaV2URL,
	}
}

type speechBenchmarkRecord struct {
	BenchmarkSource string // "artificial-analysis", "coval", "cekura", "hf-open-asr", "tts-arena-v2"
	SourceURL       string
	ModelType       string // "tts" or "asr"
	Mode            string // "offline", "streaming", or ""
	HostSourceID    string // canonical source_id in PriceMap (e.g. "elevenlabs", "together-ai")
	CreatorSourceID string // optional creator publisher_id
	IntrinsicOnly   bool   // true when metrics are model-intrinsic (WER / Elo only, never host latency) and safe across official + channel hosts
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
		for attempts := 0; attempts < 200; attempts++ {
			s := strings.LastIndexByte(text[:searchEnd], '[')
			if s < 0 {
				break
			}
			j := s + 1
			for j < len(text) && (text[j] == ' ' || text[j] == '\t' || text[j] == '\n' || text[j] == '\r') {
				j++
			}
			if j >= len(text) || text[j] != '{' {
				searchEnd = s
				continue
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
	case "alibaba", "alibaba_cloud", "alibaba-cloud", "qwen", "dashscope", "funaudiollm":
		return "alibaba-qwen"
	case "amazon", "aws", "amazon_bedrock", "amazon-bedrock", "amazon-polly", "amazon-transcribe":
		return "amazon-nova"
	case "assemblyai":
		return "assemblyai"
	case "azure", "microsoft", "microsoft-ai", "microsoft_ai":
		return "microsoft"
	case "boson", "boson-ai", "bosonai":
		return "boson"
	case "byteplus", "bytedance", "bytedance-seed", "volcengine", "doubao":
		return "bytedance-ark"
	case "canopy", "canopy-labs", "canopylabs":
		return "canopylabs"
	case "cartesia":
		return "cartesia"
	case "cloudflare":
		return "cloudflare-workers-ai"
	case "cohere", "coherelabs":
		return "cohere"
	case "deepgram":
		return "deepgram"
	case "deepinfra":
		return "deepinfra"
	case "elevenlabs", "eleven-labs":
		return "elevenlabs"
	case "fishaudio", "fish-audio", "fish_audio":
		return "fish-audio"
	case "fnlp", "openmoss", "openmoss-team":
		return "openmoss"
	case "gladia":
		return "gladia"
	case "google", "gemini", "google-gemini", "google_cloud":
		return "google-gemini"
	case "gradium":
		return "gradium"
	case "groq":
		return "groq"
	case "hexgrad", "kokoro":
		return "hexgrad"
	case "inworld", "inworld-ai":
		return "inworld"
	case "liquid", "liquidai":
		return "liquid"
	case "meta", "meta-ai", "facebook":
		return "meta"
	case "minimax", "minimax-cn", "minimax_cn":
		return "minimax-cn"
	case "mistral", "mistralai":
		return "mistral"
	case "nvidia":
		return "nvidia"
	case "openai":
		return "openai"
	case "resemble", "resembleai":
		return "resemble"
	case "revai", "rev-ai":
		return "revai"
	case "rime", "rime-ai":
		return "rime"
	case "sarvam", "sarvam-ai":
		return "sarvam"
	case "siliconflow":
		return "siliconflow"
	case "smallest", "smallestai", "smallest-ai":
		return "smallest"
	case "soniox":
		return "soniox"
	case "speechmatics":
		return "speechmatics"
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
	case "telegram", "telegrammessenger":
		return "telegram"
	case "kyutai":
		return "kyutai"
	case "usefulsensors":
		return "usefulsensors"
	case "ai-sage":
		return "ai-sage"
	case "edge0":
		return "edge0"
	case "swivid", "f5-tts":
		return "f5-tts"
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
	reSpeechHostSuffix  = regexp.MustCompile(`,\s*(?:elevenlabs|assemblyai|deepgram|openai|google|mistral|stepfun|minimax|alibaba\s+cloud|xai|xiaomi|cartesia|together\s*ai|deepinfra|groq|meta|nvidia|byteplus|bytedance|gladia|speechmatics|soniox|inworld|rime|gradium|smallest|smallest\s*ai|revai|boson|sarvam|azure|microsoft|microsoft\s*ai|amazon|aws)$`)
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
		"amazon_bedrock_", "assemblyai_", "azure_", "boson_", "deepgram_", "deepinfra_", "elevenlabs_",
		"fishaudio_", "gladia_", "google_", "gradium_", "groq_", "inworld_", "meta_", "microsoft_", "minimax_",
		"mistral_", "nvidia_", "openai_", "revai_", "rime_", "sarvam_", "smallestai_", "soniox_", "speechmatics_",
		"stepfun_", "togetherai_", "xai_", "xiaomi_", "zhipu_", "cartesia_",
		"elevenlabs ", "deepgram ", "openai ", "mistral ", "fish audio ", "gladia ", "smallest ai ", "smallest ", "cartesia ", "inworld ", "rime ", "sarvam ", "boson ",
	} {
		if strings.HasPrefix(s, pref) && len(s) > len(pref)+1 {
			rem := strings.TrimPrefix(s, pref)
			if strings.HasSuffix(pref, "_") || strings.HasSuffix(pref, " ") {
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
	// Cekura TTS exact mappings (post canonicalSpeechKey vendor-prefix stripping)
	"openai|tts|gpt-4o-mini-tts":          "gpt-4o-mini-tts",
	"elevenlabs|tts|v3":                   "eleven_v3",
	"elevenlabs|tts|v4":                   "eleven_v4",
	"elevenlabs|tts|v4-turbo":             "eleven_v4_turbo",
	"elevenlabs|tts|elevenlabs-flash-v2-5": "eleven_flash_v2_5",
	"elevenlabs|tts|elevenlabs-v3":        "eleven_v3",
	"elevenlabs|tts|elevenlabs-v4-turbo":  "eleven_v4_turbo",
	"elevenlabs|tts|elevenlabs-v4":        "eleven_v4",
	"deepgram|tts|deepgram-aura-2":          "aura-2",
	"deepgram|tts|deepgram-flux":            "flux-tts",
	"xai|tts|grok-tts":                      "grok-tts",
	"xai|tts|xai-grok-tts":                  "grok-tts",
	"google-gemini|tts|gemini-3-1-flash":    "gemini-3.1-flash-tts-preview",
	"google-gemini|tts|gemini-3-8-flash":    "gemini-3.8-flash-tts",
	"google-gemini|tts|gemini-3-8-flash-tts": "gemini-3.8-flash-tts",
	"google-gemini|tts|gemini-3-8-flash-lite": "gemini-3.8-flash-lite-tts",
	"google-gemini|tts|gemini-3-8-flash-lite-tts": "gemini-3.8-flash-lite-tts",
	"alibaba-qwen|tts|qwen-audio-4-tts":     "qwen-audio-4-tts",
	"fish-audio|tts|fish-audio-s3-pro":      "s3-pro",
	"fish-audio|tts|fish-audio-drama-3":     "drama-3",
	"assemblyai|tts|assemblyai-tts-1":       "assemblyai-tts-1",
	"assemblyai|tts|assemblyai-tts-1-1":     "assemblyai-tts-1.1",
	"mistral|tts|voxtral-tts-3":             "voxtral-mini-tts-3-0",
	"mistral|tts|mistral-voxtral-tts-3":     "voxtral-mini-tts-3-0",
	"inworld|tts|inworld-tts-2":             "inworld-tts-2",
	"inworld|tts|inworld-tts-2-flash":       "inworld-tts-2-flash",
	"boson|tts|boson-higgs-tts-3-1":         "higgs-tts-3.1",
	"rime|tts|rime-coda":                    "coda-v2",
	"smallest|tts|smallest-lightning-v3-1":  "lightning-v3.1",
	"smallest|tts|smallest-lightning-v3-1-pro": "lightning-v3.1-pro",
	"microsoft|tts|mai-voice-2-1":           "mai-voice-2.1",
	"microsoft|tts|mai-voice-2-1-flash":     "mai-voice-2.1-flash",
	// Cekura STT exact mappings
	"openai|asr|gpt-4o-mini-transcribe":                    "gpt-4o-mini-transcribe",
	"openai|asr|gpt-4o-transcribe":                         "gpt-4o-transcribe",
	"fish-audio|asr|fish-audio-transcribe-stream-1":        "transcribe-stream-1",
	"fish-audio|asr|fish-audio-transcribe-stream-2":        "transcribe-stream-2",
	"deepgram|asr|flux-english":                            "flux-general-en",
	"deepgram|asr|deepgram-flux-english":                   "flux-general-en",
	"deepgram|asr|deepgram-nova-3":                         "nova-3-streaming",
	"assemblyai|asr|assemblyai-stt-3-7-realtime-agent":     "assemblyai-stt-3-7-realtime-agent",
	"assemblyai|asr|assemblyai-universal-3-6-pro":          "universal-3-6-pro",
	"elevenlabs|asr|elevenlabs-scribe-v3-live":             "scribe_v3_live",
	"mistral|asr|voxtral-mini-transcribe-realtime-3":       "voxtral-mini-transcribe-realtime-3-0",
	"mistral|asr|mistral-voxtral-mini-transcribe-realtime-3": "voxtral-mini-transcribe-realtime-3-0",
	"google-gemini|asr|google-gemini-transcribe-live-1":    "gemini-transcribe-live-1",
	"google-gemini|asr|google-chirp-3":                     "chirp-3",
	"google-gemini|asr|chirp-3-streaming":                  "chirp-3",
	"google-gemini|tts|chirp3hd":                           "chirp-3-hd",
	// Microsoft AI & Azure Speech
	"microsoft|asr|mai-transcribe-2-5":                     "mai-transcribe-2.5",
	"microsoft|asr|mai-transcribe-2":                       "mai-transcribe-2",
	"microsoft|asr|mai-transcribe-1-5":                     "mai-transcribe-1.5",
	"microsoft|asr|azure-stt-real-time-transcription":      "azure-speech-stt-realtime",
	"microsoft|asr|azure-speech-11-2026":                   "azure-speech-stt-fast",
	"microsoft|tts|azure-neural":                           "azure-speech-tts-neural",
	"microsoft|tts|azure-hd-2-5":                           "azure-speech-tts-neural-hd",
	"microsoft|tts|mai-voice-1":                            "mai-voice-1",
	// Amazon Polly & Transcribe
	"amazon-nova|tts|polly-generative":                     "polly-generative",
	"amazon-nova|tts|polly-neural":                         "polly-neural",
	"amazon-nova|tts|polly-long-form":                      "polly-long-form",
	"amazon-nova|tts|polly-standard":                       "polly-standard",
	"amazon-nova|asr|amazon-transcribe-streaming":          "amazon-transcribe-streaming",
	"amazon-nova|asr|amazon-transcribe-turbo":              "amazon-transcribe-streaming",
	// Cartesia
	"cartesia|tts|sonic-3-6":                               "sonic-3.6",
	"cartesia|tts|cartesia-sonic-3-6":                      "sonic-3.6",
	"cartesia|asr|ink-2":                                   "ink-2",
	"cartesia|asr|ink-2-external-endpoints":                "ink-2",
	"cartesia|asr|ink-2-semantic-endpoints":                "ink-2",
	"cartesia|asr|cartesia-ink-2":                          "ink-2",
	// Speechmatics
	"speechmatics|asr|speechmatics-realtime-enhanced":      "speechmatics-enhanced-realtime",
	"speechmatics|asr|speechmatics-agent-stt-linden-1":     "speechmatics-linden-1-realtime",
	"speechmatics|asr|speechmatics-linden":                 "speechmatics-linden-1-realtime",
	// Gladia
	"gladia|asr|solaria-3":                                 "solaria-3",
	"gladia|asr|solaria-1-realtime":                        "solaria-1-realtime",
	// Inworld AI
	"inworld|tts|realtime-tts-2":                           "inworld-tts-2",
	"inworld|tts|tts-2":                                    "inworld-tts-2",
	"inworld|tts|realtime-tts-2-flash-research-preview":    "inworld-tts-2-flash",
	"inworld|tts|tts-2-flash":                              "inworld-tts-2-flash",
	"inworld|asr|realtime-stt-1":                           "inworld-stt-1",
	"inworld|asr|stt-1":                                    "inworld-stt-1",
	// Soniox
	"soniox|asr|soniox-v6-async":                           "stt-async-v6",
	"soniox|asr|soniox-v6-real-time":                       "stt-rt-v6",
	"soniox|tts|tts-rt-v2":                                 "tts-rt-v2",
	"soniox|tts|soniox-tts-rt-v2":                          "tts-rt-v2",
	// Rime
	"rime|tts|coda-v2":                                     "coda-v2",
	"rime|tts|coda":                                        "coda-v2",
	"rime|tts|mist-v3":                                     "mist-v3",
	"rime|asr|rime":                                        "rime-stt",
	// Gradium
	"gradium|tts|gradium-tts":                              "gradium-tts",
	"gradium|tts|gradium-default-oct-2026":                 "gradium-tts",
	"gradium|asr|gradium-stt-realtime":                     "gradium-stt",
	"gradium|asr|gradium":                                  "gradium-stt",
	// Smallest.ai
	"smallest|tts|lightning-v3-1":                          "lightning-v3.1",
	"smallest|tts|lightning-v3-1-pro-oct-2026":             "lightning-v3.1-pro",
	"smallest|asr|pulse":                                   "pulse",
	"smallest|asr|pulse-realtime":                          "pulse-realtime",
	// Rev AI
	"revai|asr|revai-streaming":                            "reverb",
	// Boson AI
	"boson|tts|higgs-audio-v3-tts":                         "higgs-tts-3",
	"boson|tts|higgs-tts-3":                                "higgs-tts-3",
	"boson|tts|higgs-tts-3-1":                              "higgs-tts-3.1",
	// Sarvam AI
	"sarvam|asr|saaras-v4-realtime":                        "saaras-v4",
	"sarvam|asr|saaras-v4":                                 "saaras-v4",
	// ByteDance Seed ASR 2.5
	"bytedance-ark|asr|offline|seed-asr-2-5":               "doubao-seed-asr-2-5-streaming",
	"bytedance-ark|asr|seed-asr-2-5":                       "doubao-seed-asr-2-5-streaming",
}

// intrinsicSpeechAliasMap maps verified model-intrinsic benchmark keys (scoped by publisher + model_type)
// to one or more canonical bare IDs so model-intrinsic Elo / WER apply accurately to both official & channel entries.
var intrinsicSpeechAliasMap = map[string][]string{
	"alibaba-qwen|tts|cosyvoice-2-0":       {"cosyvoice-v2", "cosyvoice2-0-5b"},
	"hexgrad|tts|kokoro-v1-0":              {"kokoro-82m"},
	"hexgrad|tts|kokoro-82m":               {"kokoro-82m"},
	"hexgrad|tts|kokoro":                   {"kokoro-82m"},
	"canopylabs|tts|orpheus-3b":            {"orpheus-v1-english"},
	"canopylabs|tts|orpheus-v1-english":    {"orpheus-v1-english"},
	"cartesia|tts|cartesia-sonic-2":        {"sonic-2"},
	"cartesia|tts|sonic-2":                 {"sonic-2"},
	"cartesia|tts|sonic":                   {"sonic"},
	"minimax-cn|tts|minimax-speech-02-hd":     {"speech-02-hd"},
	"minimax-cn|tts|minimax-speech-02-turbo":  {"speech-02-turbo"},
	"minimax-cn|tts|minimax-speech-2-6-hd":    {"speech-2-6-hd"},
	"minimax-cn|tts|minimax-speech-2-6-turbo": {"speech-2-6-turbo"},
	"minimax-cn|tts|minimax-speech-2-8-hd":    {"speech-2-8-hd"},
	"minimax-cn|tts|minimax-speech-2-8-turbo": {"speech-2-8-turbo"},
	"fish-audio|tts|openaudio-s1":          {"s1"},
	"elevenlabs|tts|eleven-v3":             {"eleven-v3"},
	"elevenlabs|tts|eleven-flash-v2-5":     {"eleven-flash-v2-5"},
	"elevenlabs|tts|eleven-multilingual-v2": {"eleven-multilingual-v2"},
	"gradium|tts|gradium-tts-2026-10":       {"gradium-tts"},
	"smallest|tts|lightning-v3-1-pro":       {"lightning-v3.1-pro"},
}

var (
	reCekuraTTSLatency = regexp.MustCompile(`(?i)^Median (non-streaming|streaming) latency \((.+)\)$`)
	reCekuraSTTWER     = regexp.MustCompile(`(?i)^(Pipecat|Ocular) Dataset word error rate \((.+)\)$`)
)

func inferCekuraVendor(modelName string) string {
	low := strings.ToLower(strings.TrimSpace(modelName))
	switch {
	case strings.HasPrefix(low, "gpt-") || strings.HasPrefix(low, "openai"):
		return "openai"
	case strings.HasPrefix(low, "elevenlabs") || strings.HasPrefix(low, "eleven "):
		return "elevenlabs"
	case strings.HasPrefix(low, "deepgram"):
		return "deepgram"
	case strings.HasPrefix(low, "gemini") || strings.HasPrefix(low, "google"):
		return "google-gemini"
	case strings.HasPrefix(low, "fish audio"):
		return "fish-audio"
	case strings.HasPrefix(low, "assemblyai"):
		return "assemblyai"
	case strings.HasPrefix(low, "mistral") || strings.HasPrefix(low, "voxtral"):
		return "mistral"
	case strings.HasPrefix(low, "cartesia"):
		return "cartesia"
	case strings.HasPrefix(low, "nvidia"):
		return "nvidia"
	case strings.HasPrefix(low, "qwen") || strings.HasPrefix(low, "alibaba"):
		return "alibaba-qwen"
	case strings.HasPrefix(low, "grok") || strings.HasPrefix(low, "xai") || strings.HasPrefix(low, "x-ai"):
		return "xai"
	case strings.HasPrefix(low, "minimax"):
		return "minimax-cn"
	case strings.HasPrefix(low, "step"):
		return "stepfun"
	case strings.HasPrefix(low, "mai-") || strings.HasPrefix(low, "azure") || strings.HasPrefix(low, "microsoft"):
		return "microsoft"
	case strings.HasPrefix(low, "amazon"):
		return "amazon-nova"
	case strings.HasPrefix(low, "speechmatics"):
		return "speechmatics"
	case strings.HasPrefix(low, "gladia"):
		return "gladia"
	case strings.HasPrefix(low, "inworld"):
		return "inworld"
	case strings.HasPrefix(low, "soniox"):
		return "soniox"
	case strings.HasPrefix(low, "rime"):
		return "rime"
	case strings.HasPrefix(low, "gradium"):
		return "gradium"
	case strings.HasPrefix(low, "smallest"):
		return "smallest"
	case strings.HasPrefix(low, "boson"):
		return "boson"
	case strings.HasPrefix(low, "sarvam"):
		return "sarvam"
	default:
		return ""
	}
}

func inferCekuraHost(vendorRaw, creator string) string {
	low := strings.ToLower(strings.TrimSpace(vendorRaw))
	switch {
	case strings.Contains(low, "via deepinfra"):
		return "deepinfra"
	case strings.Contains(low, "via together"):
		return "together-ai"
	case strings.Contains(low, "via fireworks"):
		return "fireworks"
	case strings.Contains(low, "via replicate"):
		return "replicate"
	default:
		return creator
	}
}

func parseCekuraTTSPage(html, pageURL string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}

	// 1. Current CK-TTS Auto schema: Next.js RSC payload embeds rows with elo, latencyMs, latencyP90Ms, streamsText.
	var out []speechBenchmarkRecord
	seen := map[string]bool{}
	rowArrays := extractJSONObjectArraysContaining(stream, `"latencyMs"`)
	if len(rowArrays) == 0 && stream != html {
		rowArrays = extractJSONObjectArraysContaining(html, `"latencyMs"`)
	}
	for _, arr := range rowArrays {
		for _, item := range arr {
			modelName := strings.TrimSpace(speechStr(item, "name"))
			rowID := strings.TrimSpace(speechStr(item, "id"))
			vendorRaw := strings.TrimSpace(speechStr(item, "vendor"))
			if modelName == "" {
				continue
			}
			lat, hasLat := speechFloat(item, "latencyMs")
			p90, hasP90 := speechFloat(item, "latencyP90Ms")
			elo, hasElo := speechFloat(item, "elo")
			if (!hasLat || lat <= 0 || lat > 30000) && (!hasElo || elo <= 0) {
				continue
			}
			creator := inferCekuraVendor(modelName)
			if creator == "" {
				creator = inferCekuraVendor(vendorRaw)
			}
			if creator == "" {
				creator = inferCekuraVendor(rowID)
			}
			if creator == "" {
				continue
			}
			host := inferCekuraHost(vendorRaw, creator)
			dk := host + "|" + strings.ToLower(modelName)
			if seen[dk] {
				continue
			}
			seen[dk] = true

			fields := Object{
				"cekura_model": modelName,
			}
			if hasLat && lat > 0 && lat <= 30000 {
				fields["ttfa_ms"] = roundFloat(lat, 1)
			}
			if hasP90 && p90 > 0 && p90 <= 30000 {
				fields["ttfa_p90_ms"] = roundFloat(p90, 1)
			}
			if streamsText, ok := item["streamsText"].(bool); ok {
				if streamsText {
					fields["latency_type"] = "streaming"
					fields["mode"] = "streaming"
				} else {
					fields["latency_type"] = "non-streaming"
					fields["mode"] = "non-streaming"
				}
			}
			if hasElo && elo > 0 {
				fields["elo"] = roundFloat(elo, 1)
				if lo, ok := speechFloat(item, "low"); ok && lo > 0 {
					fields["elo_ci_lower"] = roundFloat(lo, 1)
				}
				if hi, ok := speechFloat(item, "high"); ok && hi > 0 {
					fields["elo_ci_upper"] = roundFloat(hi, 1)
				}
			}
			slug := rowID
			if slug == "" {
				slug = modelName
			}
			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "cekura",
				SourceURL:       pageURL,
				ModelType:       "tts",
				HostSourceID:    host,
				CreatorSourceID: creator,
				RawSlug:         modelName,
				ModelSlug:       slug,
				Name:            modelName,
				Fields:          fields,
			})
		}
	}
	if len(out) > 0 {
		return out
	}

	// 2. Legacy schema fallback: JSON-LD PropertyValue latency entries.
	arrays := extractJSONObjectArraysContaining(stream, `"PropertyValue"`)
	if len(arrays) == 0 {
		arrays = extractJSONObjectArraysContaining(html, `"PropertyValue"`)
	}
	for _, arr := range arrays {
		for _, item := range arr {
			if speechStr(item, "@type") != "PropertyValue" {
				continue
			}
			unit := strings.ToLower(speechStr(item, "unitText"))
			if unit != "milliseconds" && unit != "ms" {
				continue
			}
			m := reCekuraTTSLatency.FindStringSubmatch(speechStr(item, "name"))
			if len(m) != 3 {
				continue
			}
			latType := strings.ToLower(strings.TrimSpace(m[1]))
			modelName := strings.TrimSpace(m[2])
			val, ok := speechFloat(item, "value")
			if !ok || val <= 0 || val > 30000 {
				continue
			}
			vendor := inferCekuraVendor(modelName)
			if vendor == "" {
				continue
			}
			dk := vendor + "|" + strings.ToLower(modelName)
			if seen[dk] {
				continue
			}
			seen[dk] = true
			out = append(out, speechBenchmarkRecord{
				BenchmarkSource: "cekura",
				SourceURL:       pageURL,
				ModelType:       "tts",
				HostSourceID:    vendor,
				CreatorSourceID: vendor,
				RawSlug:         modelName,
				ModelSlug:       modelName,
				Name:            modelName,
				Fields: Object{
					"ttfa_ms":      roundFloat(val, 1),
					"latency_type": latType,
					"cekura_model": modelName,
				},
			})
		}
	}
	return out
}

func parseCekuraSTTPage(html, pageURL string) []speechBenchmarkRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	arrays := extractJSONObjectArraysContaining(stream, `"PropertyValue"`)
	if len(arrays) == 0 {
		arrays = extractJSONObjectArraysContaining(html, `"PropertyValue"`)
	}
	type agg struct {
		vendor  string
		name    string
		pipecat float64
		hasPipe bool
		ocular  float64
		hasOcul bool
	}
	byModel := map[string]*agg{}
	order := []string{}
	for _, arr := range arrays {
		for _, item := range arr {
			if speechStr(item, "@type") != "PropertyValue" {
				continue
			}
			unit := strings.ToLower(speechStr(item, "unitText"))
			if unit != "percent" && unit != "%" {
				continue
			}
			m := reCekuraSTTWER.FindStringSubmatch(speechStr(item, "name"))
			if len(m) != 3 {
				continue
			}
			ds := strings.ToLower(strings.TrimSpace(m[1]))
			modelName := strings.TrimSpace(m[2])
			val, ok := speechFloat(item, "value")
			if !ok || val <= 0 || val > 100 {
				continue
			}
			vendor := inferCekuraVendor(modelName)
			if vendor == "" {
				continue
			}
			k := vendor + "|" + strings.ToLower(modelName)
			ent := byModel[k]
			if ent == nil {
				ent = &agg{vendor: vendor, name: modelName}
				byModel[k] = ent
				order = append(order, k)
			}
			if ds == "pipecat" {
				ent.pipecat = roundFloat(val, 2)
				ent.hasPipe = true
			} else if ds == "ocular" {
				ent.ocular = roundFloat(val, 2)
				ent.hasOcul = true
			}
		}
	}
	out := make([]speechBenchmarkRecord, 0, len(order))
	for _, k := range order {
		ent := byModel[k]
		fields := Object{
			"cekura_model": ent.name,
		}
		sum := 0.0
		cnt := 0.0
		if ent.hasPipe {
			fields["pipecat_wer_percent"] = ent.pipecat
			sum += ent.pipecat
			cnt++
		}
		if ent.hasOcul {
			fields["ocular_wer_percent"] = ent.ocular
			sum += ent.ocular
			cnt++
		}
		if cnt == 0 {
			continue
		}
		avg := roundFloat(sum/cnt, 2)
		mode := "streaming"
		lowName := strings.ToLower(ent.name)
		// OpenAI gpt-4o-transcribe / gpt-4o-mini-transcribe are non-streaming SKUs evaluated in Cekura's STT suite.
		if ent.vendor == "openai" && strings.Contains(lowName, "transcribe") && !strings.Contains(lowName, "realtime") {
			mode = ""
			fields["wer_percent"] = avg
		} else {
			fields["streaming_wer_percent"] = avg
			fields["mode"] = "streaming"
		}
		out = append(out, speechBenchmarkRecord{
			BenchmarkSource: "cekura",
			SourceURL:       pageURL,
			ModelType:       "asr",
			Mode:            mode,
			HostSourceID:    ent.vendor,
			CreatorSourceID: ent.vendor,
			RawSlug:         ent.name,
			ModelSlug:       ent.name,
			Name:            ent.name,
			Fields:          fields,
		})
	}
	return out
}

func parseHFOpenASRJSON(body, pageURL string) []speechBenchmarkRecord {
	var rows []struct {
		Rank    int     `json:"rank"`
		ModelID string  `json:"modelId"`
		Value   float64 `json:"value"`
	}
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		return nil
	}
	out := make([]speechBenchmarkRecord, 0, len(rows))
	for _, r := range rows {
		mid := strings.TrimSpace(r.ModelID)
		if mid == "" || r.Value <= 0 || r.Value > 100 {
			continue
		}
		org, repo := "", mid
		if idx := strings.IndexByte(mid, '/'); idx > 0 {
			org = mid[:idx]
			repo = mid[idx+1:]
		}
		pub := mapSpeechVendorSlug(org)
		if pub == "" {
			continue
		}
		fields := Object{
			"wer_percent": roundFloat(r.Value, 2),
			"hf_model_id": mid,
			"mode":        "offline",
		}
		if r.Rank > 0 {
			fields["hf_rank"] = r.Rank
		}
		out = append(out, speechBenchmarkRecord{
			BenchmarkSource: "hf-open-asr",
			SourceURL:       pageURL,
			ModelType:       "asr",
			Mode:            "offline",
			HostSourceID:    pub,
			CreatorSourceID: pub,
			IntrinsicOnly:   true,
			RawSlug:         mid,
			ModelSlug:       repo,
			Name:            mid,
			Fields:          fields,
		})
	}
	return out
}

func inferTTSArenaVendor(name, siteURL string) string {
	lowName := strings.ToLower(strings.TrimSpace(name))
	lowURL := strings.ToLower(strings.TrimSpace(siteURL))
	switch {
	case strings.Contains(lowName, "minimax") || strings.Contains(lowURL, "minimax"):
		return "minimax-cn"
	case strings.Contains(lowName, "eleven") || strings.Contains(lowURL, "elevenlabs"):
		return "elevenlabs"
	case strings.Contains(lowName, "openaudio") || strings.Contains(lowName, "fish") || strings.Contains(lowURL, "fish.audio"):
		return "fish-audio"
	case strings.Contains(lowName, "cartesia") || strings.Contains(lowURL, "cartesia"):
		return "cartesia"
	case strings.Contains(lowName, "cosyvoice") || strings.Contains(lowName, "qwen"):
		return "alibaba-qwen"
	case strings.Contains(lowName, "kokoro"):
		return "hexgrad"
	case strings.Contains(lowName, "orpheus"):
		return "canopylabs"
	case strings.Contains(lowName, "deepgram") || strings.Contains(lowName, "aura"):
		return "deepgram"
	case strings.Contains(lowName, "openai") || strings.Contains(lowName, "gpt-4o") || strings.Contains(lowName, "tts-1"):
		return "openai"
	case strings.Contains(lowName, "gemini") || strings.Contains(lowName, "google"):
		return "google-gemini"
	case strings.Contains(lowName, "step"):
		return "stepfun"
	case strings.Contains(lowName, "gradium") || strings.Contains(lowURL, "gradium.ai"):
		return "gradium"
	case strings.Contains(lowName, "inworld") || strings.Contains(lowURL, "inworld.ai"):
		return "inworld"
	case strings.Contains(lowName, "lightning") || strings.Contains(lowURL, "smallest.ai"):
		return "smallest"
	case strings.Contains(lowName, "chatterbox") || strings.Contains(lowURL, "resemble.ai"):
		return "resemble"
	case strings.Contains(lowName, "magpie") || strings.Contains(lowURL, "nvidia"):
		return "nvidia"
	case strings.Contains(lowName, "maya") || strings.Contains(lowURL, "mayaresearch"):
		return "maya-research"
	case strings.Contains(lowName, "neutts") || strings.Contains(lowURL, "neuphonic"):
		return "neuphonic"
	case strings.Contains(lowName, "spark tts") || strings.Contains(lowURL, "spark-tts"):
		return "sparkaudio"
	default:
		return ""
	}
}

func parseTTSArenaV2JSON(body, pageURL string) []speechBenchmarkRecord {
	var envelope struct {
		Rows []struct {
			Rank        int     `json:"rank"`
			ID          string  `json:"id"`
			Name        string  `json:"name"`
			URL         string  `json:"url"`
			Elo         float64 `json:"elo"`
			Uncertainty float64 `json:"uncertainty"`
			WinRate     float64 `json:"winRate"`
			TotalVotes  int     `json:"totalVotes"`
			Suspended   bool    `json:"suspended"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		return nil
	}
	out := make([]speechBenchmarkRecord, 0, len(envelope.Rows))
	for _, r := range envelope.Rows {
		if r.Suspended || r.Elo <= 0 {
			continue
		}
		vendor := inferTTSArenaVendor(r.Name, r.URL)
		if vendor == "" {
			continue
		}
		fields := Object{
			"elo":        roundFloat(r.Elo, 1),
			"arena_name": strings.TrimSpace(r.Name),
		}
		if r.Uncertainty > 0 {
			fields["elo_ci_lower"] = roundFloat(r.Elo-r.Uncertainty, 1)
			fields["elo_ci_upper"] = roundFloat(r.Elo+r.Uncertainty, 1)
		}
		if r.WinRate > 0 {
			fields["win_rate_percent"] = roundFloat(r.WinRate, 1)
		}
		if r.TotalVotes > 0 {
			fields["sample_count"] = r.TotalVotes
		}
		if r.Rank > 0 {
			fields["arena_rank"] = r.Rank
		}
		out = append(out, speechBenchmarkRecord{
			BenchmarkSource: "tts-arena-v2",
			SourceURL:       pageURL,
			ModelType:       "tts",
			HostSourceID:    vendor,
			CreatorSourceID: vendor,
			IntrinsicOnly:   true,
			RawSlug:         r.ID,
			ModelSlug:       r.Name,
			Name:            r.Name,
			Fields:          fields,
		})
	}
	return out
}

func isStreamingSpeechModelID(id string) bool {
	l := strings.ToLower(id)
	return strings.Contains(l, "realtime") ||
		strings.Contains(l, "streaming") ||
		strings.Contains(l, "stream") ||
		strings.Contains(l, "-live") ||
		strings.Contains(l, "_live") ||
		strings.Contains(l, "-rt-") ||
		strings.HasSuffix(l, "-rt") ||
		strings.HasPrefix(l, "flux-general") ||
		strings.HasPrefix(l, "gpt-live-") ||
		strings.Contains(l, "tinyasr")
}

// isDualModeSpeechModelID identifies single-SKU ASR models whose published API
// rate covers both streaming/real-time and synchronous/offline transcription.
func isDualModeSpeechModelID(sourceID, id string) bool {
	l := strings.ToLower(id)
	switch sourceID {
	case "meta":
		return true
	case "assemblyai":
		return strings.HasPrefix(l, "universal-3")
	case "google-gemini":
		return l == "chirp-3"
	case "microsoft":
		return strings.HasPrefix(l, "mai-transcribe-")
	case "cartesia":
		return l == "ink-2"
	case "inworld":
		return l == "inworld-stt-1"
	case "rime":
		return l == "rime-stt"
	case "gradium":
		return l == "gradium-stt"
	case "revai":
		return l == "reverb"
	case "sarvam":
		return l == "saaras-v4"
	}
	return false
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

	// Index speech models in store by (source_id, model_type, canonicalKey) AND by (publisher_id, model_type, canonicalKey)
	// for strictly model-intrinsic benchmarks (HF Open ASR WER, TTS Arena V2 Elo, AA intrinsic Elo/WER on channel weights).
	type modelEntry struct {
		res       Resource
		sourceID  string
		pubID     string
		basis     string
		modelType string
		official  string
		streaming bool
	}
	exactLookup := map[string][]modelEntry{}     // "source|type|canonical" -> models
	idLookup := map[string][]modelEntry{}        // "source|type|lower_official_id" -> models
	intrinsicLookup := map[string][]modelEntry{} // "publisher|type|canonical" -> models (official + channel)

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
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = sid
		}
		basis := strings.ToLower(strings.TrimSpace(str(m.Data, "basis")))
		if basis == "" {
			basis = "official"
		}
		ent := modelEntry{
			res:       m,
			sourceID:  sid,
			pubID:     pub,
			basis:     basis,
			modelType: mt,
			official:  oid,
			streaming: isStreamingSpeechModelID(oid),
		}
		idKey := sid + "|" + mt + "|" + strings.ToLower(oid)
		idLookup[idKey] = append(idLookup[idKey], ent)

		ck := canonicalSpeechKey(oid)
		if ck != "" {
			exactLookup[sid+"|"+mt+"|"+ck] = append(exactLookup[sid+"|"+mt+"|"+ck], ent)
			intrinsicLookup[pub+"|"+mt+"|"+ck] = append(intrinsicLookup[pub+"|"+mt+"|"+ck], ent)
		}
		// Also index stripped-org ID for channel models (e.g. "openai/whisper-large-v3" -> "whisper-large-v3")
		if idx := strings.LastIndex(oid, "/"); idx > 0 {
			ckBare := canonicalSpeechKey(oid[idx+1:])
			if ckBare != "" && ckBare != ck {
				exactLookup[sid+"|"+mt+"|"+ckBare] = append(exactLookup[sid+"|"+mt+"|"+ckBare], ent)
				intrinsicLookup[pub+"|"+mt+"|"+ckBare] = append(intrinsicLookup[pub+"|"+mt+"|"+ckBare], ent)
			}
		}
	}

	// Best record per (modelID, benchmarkSource, mode)
	type chosenRec struct {
		rec   speechBenchmarkRecord
		score int
	}
	bestByModel := map[string]map[string]chosenRec{} // modelID -> "benchSource|mode" -> chosenRec

	collectKeys := func(r speechBenchmarkRecord) []string {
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
		return keys
	}

	matchCandidates := func(r speechBenchmarkRecord) ([]modelEntry, bool) {
		keys := collectKeys(r)
		if r.IntrinsicOnly {
			pub := r.CreatorSourceID
			if pub == "" {
				pub = r.HostSourceID
			}
			var hits []modelEntry
			seenID := map[string]bool{}
			appendHits := func(list []modelEntry) {
				for _, h := range list {
					if !seenID[h.res.ID] {
						seenID[h.res.ID] = true
						hits = append(hits, h)
					}
				}
			}
			for _, ck := range keys {
				if mapped, ok := intrinsicSpeechAliasMap[pub+"|"+r.ModelType+"|"+ck]; ok {
					for _, targetCK := range mapped {
						appendHits(intrinsicLookup[pub+"|"+r.ModelType+"|"+targetCK])
					}
				}
				appendHits(intrinsicLookup[pub+"|"+r.ModelType+"|"+ck])
			}
			return hits, false
		}

		// 1. Check explicit alias map first (mode-scoped before generic)
		for _, ck := range keys {
			if r.Mode != "" {
				if targetOID, ok := speechBenchmarkAliasMap[r.HostSourceID+"|"+r.ModelType+"|"+r.Mode+"|"+ck]; ok {
					if hits := idLookup[r.HostSourceID+"|"+r.ModelType+"|"+strings.ToLower(targetOID)]; len(hits) > 0 {
						return hits, true
					}
				}
			}
			if targetOID, ok := speechBenchmarkAliasMap[r.HostSourceID+"|"+r.ModelType+"|"+ck]; ok {
				if hits := idLookup[r.HostSourceID+"|"+r.ModelType+"|"+strings.ToLower(targetOID)]; len(hits) > 0 {
					return hits, false
				}
			}
		}
		// 2. Check exact canonical key match within same (source_id, model_type)
		for _, ck := range keys {
			if hits := exactLookup[r.HostSourceID+"|"+r.ModelType+"|"+ck]; len(hits) > 0 {
				return hits, false
			}
		}
		return nil, false
	}

	// Derive model-intrinsic-only (Elo / offline WER, strictly NO latency) copies of AA records
	// for channel-hosted third-party models (e.g. Together hosting Cartesia Sonic / Kokoro, Alibaba hosting MiniMax TTS).
	expandedRecords := make([]speechBenchmarkRecord, 0, len(records)+32)
	expandedRecords = append(expandedRecords, records...)
	for _, r := range records {
		if r.BenchmarkSource != "artificial-analysis" || r.IntrinsicOnly {
			continue
		}
		intrFields := Object{}
		if r.ModelType == "tts" && r.Fields["elo"] != nil {
			intrFields["elo"] = r.Fields["elo"]
			if v := r.Fields["elo_ci_lower"]; v != nil {
				intrFields["elo_ci_lower"] = v
			}
			if v := r.Fields["elo_ci_upper"]; v != nil {
				intrFields["elo_ci_upper"] = v
			}
			if v := r.Fields["aa_slug"]; v != nil {
				intrFields["aa_slug"] = v
			}
			if v := r.Fields["aa_name"]; v != nil {
				intrFields["aa_name"] = v
			}
		} else if r.ModelType == "asr" && r.Mode == "offline" && r.Fields["wer_percent"] != nil {
			intrFields["wer_percent"] = r.Fields["wer_percent"]
			intrFields["mode"] = "offline"
			if v := r.Fields["aa_name"]; v != nil {
				intrFields["aa_name"] = v
			}
		}
		if len(intrFields) > 0 {
			cp := r
			cp.IntrinsicOnly = true
			cp.Fields = intrFields
			expandedRecords = append(expandedRecords, cp)
		}
	}

	matchedRecords := 0
	for _, r := range expandedRecords {
		hits, modeScoped := matchCandidates(r)
		if len(hits) == 0 {
			continue
		}
		// For ASR, enforce streaming vs offline alignment unless the model is a
		// dual-mode single SKU or matched a mode-scoped explicit alias.
		var filtered []modelEntry
		for _, h := range hits {
			// Derived AA intrinsic copies only apply to channel models (official models already get full host-matched AA rows).
			if r.BenchmarkSource == "artificial-analysis" && r.IntrinsicOnly && h.basis != "channel" {
				continue
			}
			if r.ModelType == "asr" && r.Mode != "" && !modeScoped {
				dualMode := isDualModeSpeechModelID(h.sourceID, h.official)
				if r.Mode == "streaming" && !h.streaming && !dualMode {
					continue
				}
				if r.Mode == "offline" && h.streaming && !dualMode && h.official != "fun-asr-realtime" {
					continue
				}
			}
			filtered = append(filtered, h)
		}
		if len(filtered) == 0 {
			continue
		}
		if !r.IntrinsicOnly || r.BenchmarkSource != "artificial-analysis" {
			matchedRecords++
		}
		pref := speechRecordPreference(r)
		if r.IntrinsicOnly && r.BenchmarkSource == "artificial-analysis" {
			// Ensure host-matched AA records (if present for that channel host) always outrank intrinsic-only copies.
			pref -= 100
		}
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
		{"cekura_tts", urls.CekuraTTS, parseCekuraTTSPage},
		{"cekura_stt", urls.CekuraSTT, parseCekuraSTTPage},
		{"hf_open_asr", urls.HFOpenASR, parseHFOpenASRJSON},
		{"tts_arena_v2", urls.TTSArenaV2, parseTTSArenaV2JSON},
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
			if len(recs) == 0 {
				errorsList = append(errorsList, spec.name+": parsed 0 records (page schema may have changed)")
				perSource[spec.name] = Object{"status": "empty", "records": 0, "error": "parsed 0 records (page schema may have changed)"}
				return
			}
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
