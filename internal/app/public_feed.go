package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors/kit"
)

var publicVendorPopularityOrder = []string{
	"openai",
	"anthropic",
	"google-gemini",
	"deepseek",
	"xai",
	"alibaba-qwen",
	"zhipu",
	"moonshot-kimi",
	"minimax-cn",
	"bytedance-ark",
	"mistral",
	"meta",
	"microsoft",
	"nvidia",
	"amazon-nova",
	"tencent-hunyuan",
	"stepfun",
	"baidu-qianfan",
	"cohere",
	"telegram",
	"elevenlabs",
	"deepgram",
	"assemblyai",
	"fish-audio",
	"cartesia",
	"speechmatics",
	"gladia",
	"inworld",
	"soniox",
	"rime",
	"gradium",
	"smallest",
	"revai",
	"boson",
	"sarvam",
	"perplexity",
	"inception",
	"upstage",
	"xiaomi-mimo",
	"meituan-longcat",
	"ant-ling",
	"baichuan",
	"iflytek-spark",
	"voyage-ai",
	"mixedbread",
	"ai21",
	"writer",
	"ibm",
	"allenai",
	"arcee",
	"hexgrad",
	"resemble",
	"nari-labs",
	"sesame",
	"coqui",
	"ai-sage",
	"usefulsensors",
	"kyutai",
}

var publicVendorRank = func() map[string]int {
	m := make(map[string]int, len(publicVendorPopularityOrder))
	for i, id := range publicVendorPopularityOrder {
		m[id] = i
	}
	return m
}()

func publicVendorOrderRank(vendorID string) int {
	if r, ok := publicVendorRank[strings.ToLower(strings.TrimSpace(vendorID))]; ok {
		return r
	}
	return 9999
}

// PublicFeedSummary summarizes the generated general-purpose Open Data feed (no New API fields).
type PublicFeedSummary struct {
	GeneratedAt          string
	ExchangeRate         string
	ExchangeRateSource   string
	OfficialModels       int
	ActiveOfficialCount  int
	LegacyOfficialCount  int
	ChannelModels        int
	VendorCount          int
	ModelsWithSpecs      int
	ModelsWithPerf       int
	ModelsWithSpeechPerf int
	OffpeakModels        int
	StaleOfficialCount   int
	TTSModels            int
	ASRModels            int
	ActiveTTSModels      int
	ActiveASRModels      int
	LLMModels            int
	ActiveLLMModels      int
	ChannelASRModels     int
	ChannelTTSModels     int
	Vendors              []Object
	Files                map[string]Object
}

type publicModelCandidate struct {
	model         Resource
	price         Resource
	hasP          bool
	rank          exportCandidateRank
	entry         Object
	vendor        string
	relDate       string
	modelType     string
	legacy        bool
	stale         bool
	hasSpec       bool
	hasPerf       bool
	hasSpeechPerf bool
	offpeak       bool
}

func extractRawPer1MRates(priceData Object) (currency string, native map[string]*big.Rat, offpeak map[string]*big.Rat) {
	currency = strings.ToUpper(strings.TrimSpace(str(priceData, "currency")))
	if currency == "" {
		currency = "USD"
	}
	native = map[string]*big.Rat{}
	offpeak = map[string]*big.Rat{}
	million := big.NewRat(1_000_000, 1)

	for _, rawComp := range array(priceData, "components") {
		var comp Object
		if o, ok := rawComp.(Object); ok {
			comp = o
		} else if m, ok := rawComp.(map[string]any); ok {
			comp = Object(m)
		} else {
			continue
		}
		unit := strings.ToLower(strings.TrimSpace(str(comp, "unit")))
		if unit != "" && unit != "token" && unit != "tokens" {
			continue
		}
		amt, err := decimal(comp["amount"])
		if err != nil || amt.Sign() < 0 {
			continue
		}
		unitSizeStr := strings.TrimSpace(str(comp, "unit_size"))
		if unitSizeStr == "" {
			unitSizeStr = "1000000"
		}
		unitSize, err := decimal(unitSizeStr)
		if err != nil || unitSize.Sign() <= 0 {
			continue
		}
		per1M := new(big.Rat).Mul(new(big.Rat).Quo(amt, unitSize), million)
		dim := strings.ToLower(strings.TrimSpace(str(comp, "dimension")))
		switch dim {
		case "input", "output", "cache_read", "cache_write", "cache_write_5m":
			if dim == "cache_write_5m" {
				dim = "cache_write"
			}
			native[dim] = per1M
		case "input_offpeak":
			offpeak["input"] = per1M
		case "output_offpeak":
			offpeak["output"] = per1M
		case "cache_read_offpeak":
			offpeak["cache_read"] = per1M
		case "cache_write_offpeak":
			offpeak["cache_write"] = per1M
		}
	}
	return currency, native, offpeak
}

func formatRatesMap(rates map[string]*big.Rat) Object {
	out := Object{}
	for _, dim := range []string{"input", "output", "cache_read", "cache_write"} {
		if r, ok := rates[dim]; ok && r != nil {
			out[dim] = formatCleanRat(r)
		}
	}
	return out
}

func convertRatesToUSD(currency string, rates map[string]*big.Rat, fxRates map[string]*big.Rat) Object {
	out := Object{}
	for _, dim := range []string{"input", "output", "cache_read", "cache_write"} {
		r, ok := rates[dim]
		if !ok || r == nil {
			continue
		}
		if converted := convertSingleRateToUSD(currency, r, fxRates); converted != "" {
			out[dim] = converted
		}
	}
	return out
}

func extractPublicPricingSchedule(priceData Object) Object {
	sched := object(priceData, "schedule")
	if len(sched) == 0 {
		return nil
	}
	out := Object{}
	if tz := strings.TrimSpace(str(sched, "timezone")); tz != "" {
		out["timezone"] = tz
	}
	if dm := strings.TrimSpace(str(sched, "peak_day_mode")); dm != "" {
		out["peak_day_mode"] = dm
	}
	if wins := array(sched, "peak_windows"); len(wins) > 0 {
		out["peak_windows"] = wins
	}
	if boolean(sched, "exclude_holidays") {
		out["exclude_holidays"] = true
		if cid := strings.TrimSpace(str(sched, "holiday_calendar_id")); cid != "" {
			out["holiday_calendar_id"] = cid
		}
	}
	if sum := strings.TrimSpace(str(sched, "peak_summary")); sum != "" {
		out["summary"] = sum
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func extractPublicExtendedPricing(priceData Object) Object {
	ep := object(priceData, "extended_pricing")
	if len(ep) == 0 {
		return nil
	}
	out := Object{}
	if cw1h := object(ep, "cache_write_1h"); len(cw1h) > 0 {
		if amt := strings.TrimSpace(str(cw1h, "amount")); amt != "" {
			out["cache_write_1h"] = amt
		}
	}
	if tiers := array(ep, "context_tiers"); len(tiers) > 0 {
		out["context_tiers"] = tiers
	}
	for _, k := range []string{
		"estimated_per_minute", "billing_note", "standard_rate", "launch_price_until",
		"deployment", "license", "hf_repo", "repo_url", "note", "note_en",
	} {
		if v := strings.TrimSpace(str(ep, k)); v != "" {
			out[k] = v
		}
	}
	if boolean(ep, "streaming") {
		out["streaming"] = true
	}
	for _, k := range []string{"hf_likes", "languages_count"} {
		if v := integer(ep, k); v > 0 {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func publicProfilePriority(scope string) int {
	switch {
	case scope == "official":
		return 0
	case strings.HasPrefix(scope, "service:"):
		return 1
	case scope == "openrouter":
		return 2
	case strings.HasPrefix(scope, "reference:"):
		return 3
	default:
		return 4
	}
}

var publicSpecAllowedKeys = []string{
	"context_window",
	"max_input_tokens",
	"max_output_tokens",
	"max_reasoning_tokens",
	"input_modalities",
	"output_modalities",
	"image_input",
	"vision",
	"audio_input",
	"pdf_input",
	"file_uploads",
	"image_generation",
	"reasoning",
	"reasoning_mode",
	"reasoning_effort",
	"reasoning_can_disable",
	"function_calling",
	"parallel_tool_calls",
	"structured_outputs",
	"json_mode",
	"prompt_caching",
	"cache_retention",
	"streaming",
	"batch",
	"web_search",
	"fine_tuning",
	"realtime",
	"knowledge_cutoff",
	"open_weights",
	"lifecycle",
	"deprecation_scheduled_at",
	"retired_at",
}

func specPositiveInt(v any) (int64, bool) {
	if v == nil {
		return 0, false
	}
	n, err := decimal(v)
	if err != nil || n.Sign() <= 0 {
		return 0, false
	}
	f, _ := n.Float64()
	if f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return int64(f), true
}

func isScheduledDeprecationPassed(modelData Object, todayUTC string) bool {
	if todayUTC == "" {
		todayUTC = time.Now().UTC().Format("2006-01-02")
	}
	rawProfiles := object(modelData, "capability_profiles")
	if len(rawProfiles) == 0 {
		return false
	}
	for scopeKey, raw := range rawProfiles {
		if strings.HasPrefix(scopeKey, "performance:") || strings.HasPrefix(scopeKey, "speech_performance:") {
			continue
		}
		fields := object(asCapabilityObject(raw), "fields")
		for _, k := range []string{"retired_at", "deprecation_scheduled_at"} {
			fact := asCapabilityObject(fields[k])
			dt := kit.NormalizeReleaseDate(str(fact, "value"))
			if len(dt) == 10 && dt < todayUTC {
				return true
			}
		}
	}
	return false
}

func mergePublicModelSpecs(modelData Object) Object {
	rawProfiles := object(modelData, "capability_profiles")
	if len(rawProfiles) == 0 {
		return nil
	}
	type scopedProfile struct {
		scope  string
		order  int
		fields Object
	}
	profiles := []scopedProfile{}
	for scopeKey, raw := range rawProfiles {
		if strings.HasPrefix(scopeKey, "performance:") || strings.HasPrefix(scopeKey, "speech_performance:") {
			continue
		}
		prof := asCapabilityObject(raw)
		fields := object(prof, "fields")
		if len(fields) == 0 {
			continue
		}
		profiles = append(profiles, scopedProfile{
			scope:  scopeKey,
			order:  publicProfilePriority(scopeKey),
			fields: fields,
		})
	}
	if len(profiles) == 0 {
		return nil
	}
	sort.Slice(profiles, func(i, j int) bool {
		if profiles[i].order != profiles[j].order {
			return profiles[i].order < profiles[j].order
		}
		return profiles[i].scope < profiles[j].scope
	})

	allowed := make(map[string]bool, len(publicSpecAllowedKeys))
	for _, k := range publicSpecAllowedKeys {
		allowed[k] = true
	}

	merged := Object{}
	usedSources := []string{}
	seenSources := map[string]bool{}
	for _, p := range profiles {
		contributed := false
		for key, rawFact := range p.fields {
			if !allowed[key] {
				continue
			}
			if _, exists := merged[key]; exists {
				continue
			}
			fact := asCapabilityObject(rawFact)
			val, hasVal := fact["value"]
			if !hasVal || val == nil {
				continue
			}
			// Guard against contradictory cross-source token limits (e.g. a higher-priority vendor
			// table providing context_window=128000 while a lower-priority aggregator reports
			// max_output_tokens=204800): reject incompatible lower-priority bounds so a consistent
			// fallback source can fill the field cleanly.
			if key == "max_output_tokens" || key == "max_input_tokens" || key == "max_reasoning_tokens" {
				if ctxVal, okCtx := specPositiveInt(merged["context_window"]); okCtx {
					if boundVal, okBound := specPositiveInt(val); okBound && boundVal > ctxVal {
						continue
					}
				}
			} else if key == "context_window" {
				if incomingCtx, okCtx := specPositiveInt(val); okCtx {
					if mout, okOut := specPositiveInt(merged["max_output_tokens"]); okOut && incomingCtx < mout {
						continue
					}
				}
			}
			merged[key] = val
			contributed = true
		}
		if contributed && !seenSources[p.scope] {
			seenSources[p.scope] = true
			usedSources = append(usedSources, p.scope)
		}
	}
	if len(merged) == 0 {
		return nil
	}
	merged["sources"] = usedSources
	return merged
}

func extractPublicModelPerformance(modelData Object) Object {
	rawProfiles := object(modelData, "capability_profiles")
	if len(rawProfiles) == 0 {
		return nil
	}
	readFields := func(scope string) Object {
		return object(asCapabilityObject(rawProfiles[scope]), "fields")
	}
	aaFields := readFields("performance:artificial-analysis")
	aaHostFields := readFields("performance:artificial-analysis-providers")
	orFields := readFields("performance:openrouter")
	if len(aaFields) == 0 && len(aaHostFields) == 0 && len(orFields) == 0 {
		return nil
	}

	sources := []string{}
	if len(aaFields) > 0 {
		sources = append(sources, "artificial-analysis")
	}
	if len(aaHostFields) > 0 {
		sources = append(sources, "artificial-analysis-providers")
	}
	if len(orFields) > 0 {
		sources = append(sources, "openrouter")
	}

	isChannel := strings.EqualFold(str(modelData, "basis"), "channel") || isPureAggregatorSource(str(modelData, "source_id"))

	// Priority:
	// - Official models: AA v3 > AA Providers (host-exact) > OpenRouter 30m telemetry
	// - Channel models:  AA Providers (host-exact) > OpenRouter 30m telemetry > AA v3
	var primaryFields Object
	var primarySource, methodology string
	if isChannel {
		switch {
		case len(aaHostFields) > 0:
			primaryFields, primarySource, methodology = aaHostFields, "artificial-analysis-providers", "v3-host"
		case len(orFields) > 0:
			primaryFields, primarySource, methodology = orFields, "openrouter", "rolling-30m"
		default:
			primaryFields, primarySource, methodology = aaFields, "artificial-analysis", "v3"
		}
	} else {
		switch {
		case len(aaFields) > 0:
			primaryFields, primarySource, methodology = aaFields, "artificial-analysis", "v3"
		case len(aaHostFields) > 0:
			primaryFields, primarySource, methodology = aaHostFields, "artificial-analysis-providers", "v3-host"
		default:
			primaryFields, primarySource, methodology = orFields, "openrouter", "rolling-30m"
		}
	}

	out := Object{}
	var checkedAt string
	for _, key := range []string{
		"output_tps", "first_token_seconds", "first_answer_token_seconds", "median_e2e_seconds",
		"effort", "effort_label", "aa_slug", "efforts",
		"host_slug", "host_name", "endpoint_error_rate",
		"latency_p90_seconds", "throughput_p90", "uptime_30m", "provider_tag", "provider_name", "or_slug",
	} {
		fact := asCapabilityObject(primaryFields[key])
		if val, ok := fact["value"]; ok && val != nil {
			out[key] = val
			if checkedAt == "" {
				checkedAt = str(fact, "checked_at")
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	out["source"] = primarySource
	out["sources"] = sources
	out["methodology"] = methodology
	if checkedAt != "" {
		out["checked_at"] = checkedAt
	}
	return out
}

func extractPublicSpeechPerformance(modelData Object) Object {
	rawProfiles := object(modelData, "capability_profiles")
	if len(rawProfiles) == 0 {
		return nil
	}
	aaFields := object(asCapabilityObject(rawProfiles["speech_performance:artificial-analysis"]), "fields")
	covalFields := object(asCapabilityObject(rawProfiles["speech_performance:coval"]), "fields")
	cekuraFields := object(asCapabilityObject(rawProfiles["speech_performance:cekura"]), "fields")
	hfASRFields := object(asCapabilityObject(rawProfiles["speech_performance:hf-open-asr"]), "fields")
	ttsArenaFields := object(asCapabilityObject(rawProfiles["speech_performance:tts-arena-v2"]), "fields")
	if len(aaFields) == 0 && len(covalFields) == 0 && len(cekuraFields) == 0 && len(hfASRFields) == 0 && len(ttsArenaFields) == 0 {
		return nil
	}

	readField := func(fields Object, key string) (any, string, bool) {
		fact := asCapabilityObject(fields[key])
		if val, ok := fact["value"]; ok && val != nil {
			return val, str(fact, "checked_at"), true
		}
		return nil, "", false
	}

	out := Object{}
	sources := []string{}
	checkedAt := ""

	if len(aaFields) > 0 {
		sources = append(sources, "artificial-analysis")
		out["source"] = "artificial-analysis"
		for _, key := range []string{
			"mode", "ttfa_ms", "ttfa_p90_ms", "first_audio_chunk_ms", "energy_onset_offset_ms",
			"progressive_audio", "chars_per_second", "generation_time_seconds",
			"elo", "elo_ci_lower", "elo_ci_upper",
			"wer_percent", "streaming_wer_percent", "speed_factor",
			"ttfp_ms", "final_latency_ms", "sample_count", "aa_slug", "aa_name",
		} {
			if val, ca, ok := readField(aaFields, key); ok {
				out[key] = val
				if checkedAt == "" && ca != "" {
					checkedAt = ca
				}
			}
		}
		if out["ttfa_ms"] != nil || out["ttfp_ms"] != nil || out["final_latency_ms"] != nil || out["speed_factor"] != nil {
			out["latency_source"] = "artificial-analysis"
		}
		if out["wer_percent"] != nil || out["streaming_wer_percent"] != nil {
			out["wer_source"] = "artificial-analysis"
		}
		if out["elo"] != nil {
			out["elo_source"] = "artificial-analysis"
		}
	}

	if len(covalFields) > 0 {
		covalSub := Object{}
		for _, key := range []string{
			"mode", "ttfa_ms", "ttfa_p90_ms", "ttfa_roundtrip_ms", "ttfa_leading_silence_ms",
			"wer_percent", "streaming_wer_percent", "ttfp_ms", "final_latency_ms", "final_latency_p90_ms",
			"sample_count", "coval_model",
		} {
			if val, ca, ok := readField(covalFields, key); ok {
				covalSub[key] = val
				if checkedAt == "" && ca != "" {
					checkedAt = ca
				}
			}
		}
		if len(covalSub) > 0 {
			sources = append(sources, "coval")
			out["coval"] = covalSub
			if str(out, "source") == "" {
				out["source"] = "coval"
			}
			// Fill missing primary latency/WER metrics from Coval when AA lacks them, explicitly recording source.
			if out["mode"] == nil && covalSub["mode"] != nil {
				out["mode"] = covalSub["mode"]
			}
			if out["ttfa_ms"] == nil && covalSub["ttfa_ms"] != nil {
				out["ttfa_ms"] = covalSub["ttfa_ms"]
				if covalSub["ttfa_p90_ms"] != nil {
					out["ttfa_p90_ms"] = covalSub["ttfa_p90_ms"]
				}
				if str(out, "latency_source") == "" {
					out["latency_source"] = "coval"
				}
			}
			if out["ttfp_ms"] == nil && covalSub["ttfp_ms"] != nil {
				out["ttfp_ms"] = covalSub["ttfp_ms"]
				if str(out, "latency_source") == "" {
					out["latency_source"] = "coval"
				}
			}
			if out["final_latency_ms"] == nil && covalSub["final_latency_ms"] != nil {
				out["final_latency_ms"] = covalSub["final_latency_ms"]
				if str(out, "latency_source") == "" {
					out["latency_source"] = "coval"
				}
			}
			if out["wer_percent"] == nil && out["streaming_wer_percent"] == nil {
				if covalSub["streaming_wer_percent"] != nil {
					out["streaming_wer_percent"] = covalSub["streaming_wer_percent"]
					out["wer_source"] = "coval"
				} else if covalSub["wer_percent"] != nil {
					out["wer_percent"] = covalSub["wer_percent"]
					out["wer_source"] = "coval"
				}
			}
			if out["sample_count"] == nil && covalSub["sample_count"] != nil {
				out["sample_count"] = covalSub["sample_count"]
			}
		}
	}

	var cekuraSub Object
	if len(cekuraFields) > 0 {
		cekuraSub = Object{}
		for _, key := range []string{
			"mode", "ttfa_ms", "ttfa_p90_ms", "latency_type",
			"elo", "elo_ci_lower", "elo_ci_upper",
			"wer_percent", "streaming_wer_percent",
			"pipecat_wer_percent", "ocular_wer_percent", "cekura_model",
		} {
			if val, ca, ok := readField(cekuraFields, key); ok {
				cekuraSub[key] = val
				if checkedAt == "" && ca != "" {
					checkedAt = ca
				}
			}
		}
		if len(cekuraSub) > 0 {
			sources = append(sources, "cekura")
			out["cekura"] = cekuraSub
			if str(out, "source") == "" {
				out["source"] = "cekura"
			}
			if out["mode"] == nil && cekuraSub["mode"] != nil {
				out["mode"] = cekuraSub["mode"]
			}
			if out["ttfa_ms"] == nil && cekuraSub["ttfa_ms"] != nil {
				out["ttfa_ms"] = cekuraSub["ttfa_ms"]
				if out["ttfa_p90_ms"] == nil && cekuraSub["ttfa_p90_ms"] != nil {
					out["ttfa_p90_ms"] = cekuraSub["ttfa_p90_ms"]
				}
				if cekuraSub["latency_type"] != nil {
					out["latency_type"] = cekuraSub["latency_type"]
				}
				if str(out, "latency_source") == "" {
					out["latency_source"] = "cekura"
				}
			}
			if out["wer_percent"] == nil && out["streaming_wer_percent"] == nil {
				if cekuraSub["streaming_wer_percent"] != nil {
					out["streaming_wer_percent"] = cekuraSub["streaming_wer_percent"]
					out["wer_source"] = "cekura"
				} else if cekuraSub["wer_percent"] != nil {
					out["wer_percent"] = cekuraSub["wer_percent"]
					out["wer_source"] = "cekura"
				}
			}
		}
	}

	if len(hfASRFields) > 0 {
		hfSub := Object{}
		for _, key := range []string{"wer_percent", "hf_model_id", "hf_rank", "mode"} {
			if val, ca, ok := readField(hfASRFields, key); ok {
				hfSub[key] = val
				if checkedAt == "" && ca != "" {
					checkedAt = ca
				}
			}
		}
		if len(hfSub) > 0 {
			sources = append(sources, "hf-open-asr")
			out["hf_open_asr"] = hfSub
			if str(out, "source") == "" {
				out["source"] = "hf-open-asr"
			}
			if out["mode"] == nil && hfSub["mode"] != nil {
				out["mode"] = hfSub["mode"]
			}
			if out["wer_percent"] == nil && out["streaming_wer_percent"] == nil && hfSub["wer_percent"] != nil {
				out["wer_percent"] = hfSub["wer_percent"]
				out["wer_source"] = "hf-open-asr"
			}
		}
	}

	if len(ttsArenaFields) > 0 {
		arenaSub := Object{}
		for _, key := range []string{"elo", "elo_ci_lower", "elo_ci_upper", "win_rate_percent", "sample_count", "arena_rank", "arena_name"} {
			if val, ca, ok := readField(ttsArenaFields, key); ok {
				arenaSub[key] = val
				if checkedAt == "" && ca != "" {
					checkedAt = ca
				}
			}
		}
		if len(arenaSub) > 0 {
			sources = append(sources, "tts-arena-v2")
			out["tts_arena_v2"] = arenaSub
			if str(out, "source") == "" {
				out["source"] = "tts-arena-v2"
			}
			// Keep Elo arena scales strictly attributed via elo_source; never overwrite AA Speech Arena Elo.
			if out["elo"] == nil && arenaSub["elo"] != nil {
				out["elo"] = arenaSub["elo"]
				if arenaSub["elo_ci_lower"] != nil {
					out["elo_ci_lower"] = arenaSub["elo_ci_lower"]
				}
				if arenaSub["elo_ci_upper"] != nil {
					out["elo_ci_upper"] = arenaSub["elo_ci_upper"]
				}
				out["elo_source"] = "tts-arena-v2"
			}
		}
	}

	if out["elo"] == nil && len(cekuraSub) > 0 && cekuraSub["elo"] != nil {
		out["elo"] = cekuraSub["elo"]
		if cekuraSub["elo_ci_lower"] != nil {
			out["elo_ci_lower"] = cekuraSub["elo_ci_lower"]
		}
		if cekuraSub["elo_ci_upper"] != nil {
			out["elo_ci_upper"] = cekuraSub["elo_ci_upper"]
		}
		out["elo_source"] = "cekura"
	}

	if len(out) == 0 {
		return nil
	}
	out["sources"] = sources
	if checkedAt != "" {
		out["checked_at"] = checkedAt
	}
	return out
}

func convertSingleRateToUSD(currency string, r *big.Rat, fxRates map[string]*big.Rat) string {
	if r == nil {
		return ""
	}
	cur := strings.ToUpper(strings.TrimSpace(currency))
	if cur == "" || cur == "USD" {
		return formatCleanRat(r)
	}
	if denom := fxRates[cur]; denom != nil && denom.Sign() > 0 {
		return formatCleanRat(new(big.Rat).Quo(r, denom))
	}
	return ""
}

func buildPublicNonTokenPricingObject(priceData Object, fxRates map[string]*big.Rat) Object {
	currency := strings.ToUpper(strings.TrimSpace(str(priceData, "currency")))
	if currency == "" {
		currency = "USD"
	}
	for _, rawComp := range array(priceData, "components") {
		var comp Object
		if o, ok := rawComp.(Object); ok {
			comp = o
		} else if m, ok := rawComp.(map[string]any); ok {
			comp = Object(m)
		} else {
			continue
		}
		unit := strings.ToLower(strings.TrimSpace(str(comp, "unit")))
		if unit == "" || unit == "token" || unit == "tokens" {
			continue
		}
		amt, err := decimal(comp["amount"])
		if err != nil || amt.Sign() < 0 {
			continue
		}
		unitSizeStr := strings.TrimSpace(str(comp, "unit_size"))
		if unitSizeStr == "" {
			unitSizeStr = "1"
		}
		unitSize, err := decimal(unitSizeStr)
		if err != nil || unitSize.Sign() <= 0 {
			continue
		}
		perBase := new(big.Rat).Quo(amt, unitSize)
		var (
			publicUnit  string
			displayRate *big.Rat
			normKey     string
			normRate    *big.Rat
		)
		switch unit {
		case "open_weights", "local_open_weights", "self_hosted":
			pObj := Object{
				"unit": "open_weights",
				"note": "开源权重 · 免费本地/自部署（无官方云端 API）",
			}
			if ext := extractPublicExtendedPricing(priceData); len(ext) > 0 {
				if n := str(ext, "note"); n != "" {
					pObj["note"] = n
				}
				pObj["extended"] = ext
			}
			if obs := strings.TrimSpace(str(priceData, "observed_at")); obs != "" {
				pObj["observed_at"] = obs
			}
			return pObj
		case "second", "seconds":
			publicUnit = "per_second"
			displayRate = perBase
			normKey = "per_hour"
			normRate = new(big.Rat).Mul(perBase, big.NewRat(3600, 1))
		case "minute", "minutes":
			publicUnit = "per_minute"
			displayRate = perBase
			normKey = "per_hour"
			normRate = new(big.Rat).Mul(perBase, big.NewRat(60, 1))
		case "hour", "hours":
			publicUnit = "per_hour"
			displayRate = perBase
			normKey = "per_hour"
			normRate = perBase
		case "character", "characters", "char", "chars":
			normKey = "per_1m_chars"
			normRate = new(big.Rat).Mul(perBase, big.NewRat(1_000_000, 1))
			switch unitSizeStr {
			case "1000":
				publicUnit = "per_1k_chars"
				displayRate = new(big.Rat).Mul(perBase, big.NewRat(1000, 1))
			case "10000":
				publicUnit = "per_10k_chars"
				displayRate = new(big.Rat).Mul(perBase, big.NewRat(10_000, 1))
			default:
				publicUnit = "per_1m_chars"
				displayRate = normRate
			}
		case "utf8_byte", "utf8_bytes", "byte", "bytes":
			normKey = "per_1m_utf8_bytes"
			normRate = new(big.Rat).Mul(perBase, big.NewRat(1_000_000, 1))
			switch unitSizeStr {
			case "1000":
				publicUnit = "per_1k_utf8_bytes"
				displayRate = new(big.Rat).Mul(perBase, big.NewRat(1000, 1))
			default:
				publicUnit = "per_1m_utf8_bytes"
				displayRate = normRate
			}
		default:
			continue
		}

		pObj := Object{
			"currency": currency,
			"unit":     publicUnit,
			"input":    formatCleanRat(displayRate),
		}
		if normKey != "" && normRate != nil {
			pObj[normKey] = formatCleanRat(normRate)
		}
		usdObj := Object{}
		if uIn := convertSingleRateToUSD(currency, displayRate, fxRates); uIn != "" {
			usdObj["input"] = uIn
		}
		if normKey != "" {
			if uNorm := convertSingleRateToUSD(currency, normRate, fxRates); uNorm != "" {
				usdObj[normKey] = uNorm
			}
		}
		if len(usdObj) > 0 {
			pObj["usd"] = usdObj
		}
		if ext := extractPublicExtendedPricing(priceData); len(ext) > 0 {
			pObj["extended"] = ext
		}
		if obs := strings.TrimSpace(str(priceData, "observed_at")); obs != "" {
			pObj["observed_at"] = obs
		}
		return pObj
	}
	return nil
}

func buildPublicModelPricingObject(priceData Object, fxRates map[string]*big.Rat) (Object, bool) {
	currency, native, offpeak := extractRawPer1MRates(priceData)
	nativeFmt := formatRatesMap(native)
	if len(nativeFmt) == 0 {
		if nonTok := buildPublicNonTokenPricingObject(priceData, fxRates); nonTok != nil {
			return nonTok, false
		}
		return nil, false
	}
	pObj := Object{
		"currency": currency,
		"unit":     "per_1m_tokens",
	}
	for k, v := range nativeFmt {
		pObj[k] = v
	}
	if usdFmt := convertRatesToUSD(currency, native, fxRates); len(usdFmt) > 0 {
		pObj["usd"] = usdFmt
	}
	hasOffpeak := false
	if offFmt := formatRatesMap(offpeak); len(offFmt) > 0 {
		hasOffpeak = true
		offObj := Object{}
		for k, v := range offFmt {
			offObj[k] = v
		}
		if offUSD := convertRatesToUSD(currency, offpeak, fxRates); len(offUSD) > 0 {
			offObj["usd"] = offUSD
		}
		pObj["offpeak"] = offObj
	}
	if sched := extractPublicPricingSchedule(priceData); len(sched) > 0 {
		pObj["schedule"] = sched
	}
	if ext := extractPublicExtendedPricing(priceData); len(ext) > 0 {
		pObj["extended"] = ext
	}
	if obs := strings.TrimSpace(str(priceData, "observed_at")); obs != "" {
		pObj["observed_at"] = obs
	}
	return pObj, hasOffpeak
}

func fileSHA256AndSize(path string) (string, int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), int64(len(data)), nil
}

func renderPublicPricingMarkdown(
	generatedAt string,
	fxRate string,
	activeOfficial []Object,
	vendorOrder []string,
) string {
	byVendor := map[string][]Object{}
	for _, m := range activeOfficial {
		v := str(m, "publisher")
		if v == "" {
			v = str(m, "source_id")
		}
		byVendor[v] = append(byVendor[v], m)
	}

	var b strings.Builder
	b.WriteString("# PriceMap Open LLM Pricing & Specs\n\n")
	b.WriteString(fmt.Sprintf("- **Generated At (UTC)**: `%s`\n", generatedAt))
	b.WriteString(fmt.Sprintf("- **Exchange Rate**: `1 USD = %s CNY`\n", fxRate))
	b.WriteString(fmt.Sprintf("- **Active Official Models**: `%d` across `%d` vendors\n", len(activeOfficial), len(vendorOrder)))
	b.WriteString("- **Machine-Readable JSON**: [`/api/v1/models.json`](./api/v1/models.json) · [`/api/v1/meta.json`](./api/v1/meta.json) · [`/api/v1/pricing.csv`](./api/v1/pricing.csv)\n\n")
	b.WriteString("> Token-billed models are priced per 1M tokens in decimal strings; TTS/ASR models with duration, character, or UTF-8 byte billing show their explicit unit. Missing fields indicate unknown/unreported (never zero).\n\n")

	unitSuffix := func(unit string) string {
		switch unit {
		case "per_second":
			return "/s"
		case "per_minute":
			return "/min"
		case "per_hour":
			return "/hr"
		case "per_1k_chars":
			return "/1K chars"
		case "per_10k_chars":
			return "/10K chars"
		case "per_1m_chars":
			return "/1M chars"
		case "per_1k_utf8_bytes":
			return "/1K UTF-8 B"
		case "per_1m_utf8_bytes":
			return "/1M UTF-8 B"
		default:
			return ""
		}
	}
	fmtCell := func(currency, val string) string {
		if val == "" {
			return "—"
		}
		switch strings.ToUpper(strings.TrimSpace(currency)) {
		case "CNY":
			return "¥" + val
		case "EUR":
			return "€" + val
		case "INR":
			return "₹" + val
		default:
			return "$" + val
		}
	}
	fmtTokens := func(v any) string {
		n, err := decimal(v)
		if err != nil || n.Sign() <= 0 {
			return "—"
		}
		f, _ := n.Float64()
		switch {
		case f >= 1_000_000:
			s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", f/1_000_000), "0"), ".")
			return s + "M"
		case f >= 1_000:
			s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", f/1_000), "0"), ".")
			return s + "K"
		default:
			return fmt.Sprintf("%.0f", f)
		}
	}

	for _, vendor := range vendorOrder {
		items := byVendor[vendor]
		if len(items) == 0 {
			continue
		}
		b.WriteString(fmt.Sprintf("## %s (%d)\n\n", vendor, len(items)))
		b.WriteString("| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
		for _, m := range items {
			id := strings.ReplaceAll(str(m, "id"), "|", "\\|")
			mt := strings.ToUpper(str(m, "model_type"))
			idCell := fmt.Sprintf("`%s`", id)
			if mt == "TTS" || mt == "ASR" {
				idCell += " (" + mt + ")"
			}
			rel := str(m, "released_at")
			if rel == "" {
				rel = "—"
			}
			p := object(m, "pricing")
			cur := str(p, "currency")
			pUnit := str(p, "unit")
			uSuf := unitSuffix(pUnit)
			inCell := fmtCell(cur, str(p, "input"))
			if pUnit == "open_weights" {
				ext := object(p, "extended")
				lic := str(ext, "license")
				lbl := "Open Weights (Local)"
				if str(ext, "deployment") == "on_device" {
					lbl = "On-Device (Local)"
				}
				if lic != "" {
					lbl += " · " + lic
				}
				inCell = lbl
			} else if inCell != "—" && uSuf != "" {
				inCell += " " + uSuf
			}
			outCell := fmtCell(cur, str(p, "output"))
			crCell := fmtCell(cur, str(p, "cache_read"))
			if off := object(p, "offpeak"); len(off) > 0 {
				if oi := str(off, "input"); oi != "" {
					inCell += " (off-peak " + fmtCell(cur, oi) + ")"
				}
			}
			specs := object(m, "specs")
			ctxCell := fmtTokens(specs["context_window"])
			maxOutCell := fmtTokens(specs["max_output_tokens"])
			tpsCell := "—"
			if perf := object(m, "performance"); len(perf) > 0 {
				if tps := perf["output_tps"]; tps != nil {
					tpsCell = fmt.Sprintf("%v tok/s", tps)
				}
			} else if sp := object(m, "speech_performance"); len(sp) > 0 {
				parts := []string{}
				if v := sp["ttfa_ms"]; v != nil {
					parts = append(parts, fmt.Sprintf("TTFA %vms", v))
				}
				if v := sp["ttfp_ms"]; v != nil {
					parts = append(parts, fmt.Sprintf("TTFP %vms", v))
				}
				if v := sp["speed_factor"]; v != nil {
					parts = append(parts, fmt.Sprintf("%vx", v))
				}
				if v := sp["elo"]; v != nil {
					parts = append(parts, fmt.Sprintf("Elo %v", v))
				}
				if v := sp["wer_percent"]; v != nil {
					parts = append(parts, fmt.Sprintf("WER %v%%", v))
				} else if v := sp["streaming_wer_percent"]; v != nil {
					parts = append(parts, fmt.Sprintf("WER %v%%", v))
				}
				if len(parts) > 0 {
					tpsCell = strings.Join(parts, " / ")
				}
			}
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s |\n",
				idCell, rel, inCell, outCell, crCell, ctxCell, maxOutCell, tpsCell))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func renderPublicPricingCSV(models []Object) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"publisher", "source_id", "model_id", "display_name", "model_type", "released_at", "legacy",
		"currency", "pricing_unit", "input_per_1m", "output_per_1m", "cache_read_per_1m", "cache_write_per_1m",
		"usd_input_per_1m", "usd_output_per_1m", "has_offpeak",
		"context_window", "max_output_tokens", "reasoning", "function_calling",
		"output_tps", "first_token_seconds", "aa_effort",
		"speech_ttfa_ms", "speech_chars_per_sec", "speech_elo", "speech_wer_percent",
		"speech_speed_factor", "speech_ttfp_ms", "speech_final_latency_ms", "speech_perf_source",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	optStr := func(v any) string {
		if v == nil {
			return ""
		}
		switch x := v.(type) {
		case json.Number:
			return x.String()
		case int:
			return strconv.Itoa(x)
		case int64:
			return strconv.FormatInt(x, 10)
		case uint64:
			return strconv.FormatUint(x, 10)
		case float64:
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return ""
			}
			if math.Trunc(x) == x {
				return strconv.FormatFloat(x, 'f', 0, 64)
			}
			return strconv.FormatFloat(x, 'f', -1, 64)
		default:
			return fmt.Sprint(v)
		}
	}
	for _, m := range models {
		p := object(m, "pricing")
		usd := object(p, "usd")
		specs := object(m, "specs")
		perf := object(m, "performance")
		sp := object(m, "speech_performance")
		hasOffpeak := "false"
		if len(object(p, "offpeak")) > 0 {
			hasOffpeak = "true"
		}
		werVal := sp["wer_percent"]
		if werVal == nil {
			werVal = sp["streaming_wer_percent"]
		}
		row := []string{
			str(m, "publisher"),
			str(m, "source_id"),
			str(m, "id"),
			str(m, "display_name"),
			str(m, "model_type"),
			str(m, "released_at"),
			fmt.Sprint(boolean(m, "legacy")),
			str(p, "currency"),
			str(p, "unit"),
			str(p, "input"),
			str(p, "output"),
			str(p, "cache_read"),
			str(p, "cache_write"),
			str(usd, "input"),
			str(usd, "output"),
			hasOffpeak,
			optStr(specs["context_window"]),
			optStr(specs["max_output_tokens"]),
			optStr(specs["reasoning"]),
			optStr(specs["function_calling"]),
			optStr(perf["output_tps"]),
			optStr(perf["first_token_seconds"]),
			optStr(perf["effort"]),
			optStr(sp["ttfa_ms"]),
			optStr(sp["chars_per_second"]),
			optStr(sp["elo"]),
			optStr(werVal),
			optStr(sp["speed_factor"]),
			optStr(sp["ttfp_ms"]),
			optStr(sp["final_latency_ms"]),
			str(sp, "source"),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// BuildPublicOpenDataFeed compiles general-purpose, New-API-free JSON/CSV/Markdown datasets
// under outDir (/api/v1/models.json, /api/v1/models-active.json, /api/v1/vendors/*.json,
// /api/v1/channels.json, /api/v1/calendars.json, /api/v1/pricing.csv, /PRICING.md, /api/v1/meta.json).
func (a *App) BuildPublicOpenDataFeed(outDir string, cnyPerUSDOverride string, syncReport Object) (*PublicFeedSummary, error) {
	fxObj, err := a.getExchangeRate()
	if err != nil {
		return nil, err
	}
	fxStr := str(fxObj, "rate")
	if fxStr == "" {
		fxStr = "7.20"
	}
	fxSource := str(fxObj, "source")
	if strings.TrimSpace(cnyPerUSDOverride) != "" {
		norm, e := normalizeFXRate(cnyPerUSDOverride)
		if e != nil {
			return nil, e
		}
		fxStr = norm
		fxSource = "override"
	}
	cnyPerUSD, err := decimal(fxStr)
	if err != nil || cnyPerUSD.Sign() <= 0 {
		return nil, bad("汇率 cny_per_usd 必须为正数")
	}
	fxRates := map[string]*big.Rat{
		"CNY": cnyPerUSD,
		"EUR": big.NewRat(92, 100),  // conservative fallback until live FX rates populate
		"INR": big.NewRat(85, 1),    // conservative fallback until live FX rates populate
	}
	if rawRates := object(fxObj, "rates"); len(rawRates) > 0 {
		for code, val := range rawRates {
			if r, dErr := decimal(val); dErr == nil && r.Sign() > 0 {
				fxRates[strings.ToUpper(strings.TrimSpace(code))] = r
			}
		}
	}
	fxRates["CNY"] = cnyPerUSD

	sources, err := a.store.List("sources")
	if err != nil {
		return nil, err
	}
	models, err := a.store.List("models")
	if err != nil {
		return nil, err
	}
	prices, err := a.store.List("prices")
	if err != nil {
		return nil, err
	}
	calendars, err := a.store.List("calendars")
	if err != nil {
		return nil, err
	}

	sourceByID := make(map[string]Resource, len(sources))
	for _, s := range sources {
		sourceByID[s.ID] = s
	}

	// Pick best price per model_id separated into official vs channel pools.
	bestOfficialPrice := map[string]Resource{}
	bestOfficialRank := map[string]exportCandidateRank{}
	bestChannelPrice := map[string]Resource{}
	bestChannelRank := map[string]exportCandidateRank{}

	for _, p := range prices {
		mid := strings.TrimSpace(str(p.Data, "model_id"))
		if mid == "" {
			continue
		}
		srcID := str(p.Data, "source_id")
		if srcID == "" {
			srcID = str(p.Data, "provider_id")
		}
		basis := strings.ToLower(strings.TrimSpace(str(p.Data, "basis")))
		if basis == "" {
			basis = "official"
		}
		isPureAgg := isPureAggregatorSource(srcID)
		isOfficial := !isPureAgg && basis == "official"

		freshRank := 1
		if boolean(p.Data, "stale") {
			freshRank = 0
		}
		currRank := 0
		if strings.EqualFold(str(p.Data, "currency"), "USD") {
			currRank = 1
		}
		basisRankVal := 1
		if isOfficial {
			if isOpenWeightsPrice(p.Data) {
				basisRankVal = 2
			} else {
				basisRankVal = 3
			}
		}
		rank := exportCandidateRank{
			basisRank:    basisRankVal,
			uncondRank:   1,
			freshRank:    freshRank,
			observedAt:   strings.TrimSpace(str(p.Data, "observed_at")),
			authorRank:   1,
			currencyRank: currRank,
			sourceID:     srcID,
			priceID:      p.ID,
		}
		if isOfficial {
			if prev, exists := bestOfficialRank[mid]; !exists || candidateBeats(rank, prev) {
				bestOfficialRank[mid] = rank
				bestOfficialPrice[mid] = p
			}
		} else {
			if prev, exists := bestChannelRank[mid]; !exists || candidateBeats(rank, prev) {
				bestChannelRank[mid] = rank
				bestChannelPrice[mid] = p
			}
		}
	}

	generatedAt := time.Now().UTC().Format(time.RFC3339)
	todayUTC := time.Now().UTC().Format("2006-01-02")

	// Deduplicate official models cleanly by (publisher, lowercase official_id).
	type officialKey struct {
		pub string
		id  string
	}
	officialBest := map[officialKey]publicModelCandidate{}
	channelEntries := []Object{}

	for _, m := range models {
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid == "" {
			continue
		}
		srcID := strings.TrimSpace(str(m.Data, "source_id"))
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = srcID
		}
		isLegacy := boolean(m.Data, "legacy") || strings.EqualFold(str(m.Data, "status"), "legacy") || isScheduledDeprecationPassed(m.Data, todayUTC)
		basis := strings.ToLower(strings.TrimSpace(str(m.Data, "basis")))
		isPureAgg := isPureAggregatorSource(srcID)
		isOfficialModel := !isPureAgg && basis != "channel" && str(m.Data, "identity_status") != "provider_id_only"

		if isOfficialModel {
			pRes, hasP := bestOfficialPrice[m.ID]
			if !hasP {
				continue
			}
			pObj, hasOffpeak := buildPublicModelPricingObject(pRes.Data, fxRates)
			if pObj == nil {
				continue
			}
			isLegacy = isLegacy || boolean(pRes.Data, "legacy") || strings.EqualFold(str(pRes.Data, "status"), "historical_reference")
			isStale := !isLegacy && boolean(pRes.Data, "stale")
			if isStale {
				pObj["stale"] = true
			}
			entrySourceID := srcID
			if srcID == "huggingface-open" && pub != "" {
				entrySourceID = pub
			}
			entry := Object{
				"id":        oid,
				"publisher": pub,
				"source_id": entrySourceID,
				"basis":     "official",
				"legacy":    isLegacy,
				"pricing":   pObj,
			}
			if srcID == "huggingface-open" {
				entry["source_registry"] = "huggingface-open"
			}
			if aliases := stringsFromField(m.Data, "aliases"); len(aliases) > 0 {
				entry["aliases"] = aliases
			}
			if isStale {
				entry["stale"] = true
			}
			if dn := strings.TrimSpace(str(m.Data, "display_name")); dn != "" && dn != oid {
				entry["display_name"] = dn
			}
			mt := normalizeModelType(str(m.Data, "model_type"))
			if mt != "" {
				entry["model_type"] = mt
			}
			rel := strings.TrimSpace(str(m.Data, "released_at"))
			if rel != "" {
				entry["released_at"] = rel
			}
			specs := mergePublicModelSpecs(m.Data)
			if len(specs) > 0 {
				entry["specs"] = specs
			}
			perf := extractPublicModelPerformance(m.Data)
			if len(perf) > 0 {
				entry["performance"] = perf
			}
			speechPerf := extractPublicSpeechPerformance(m.Data)
			if len(speechPerf) > 0 {
				entry["speech_performance"] = speechPerf
			}

			key := officialKey{pub: pub, id: strings.ToLower(oid)}
			cand := publicModelCandidate{
				model:         m,
				price:         pRes,
				hasP:          true,
				rank:          bestOfficialRank[m.ID],
				entry:         entry,
				vendor:        pub,
				relDate:       rel,
				modelType:     mt,
				legacy:        isLegacy,
				stale:         isStale,
				hasSpec:       len(specs) > 0,
				hasPerf:       len(perf) > 0,
				hasSpeechPerf: len(speechPerf) > 0,
				offpeak:       hasOffpeak,
			}
			if prev, exists := officialBest[key]; !exists || (!cand.legacy && prev.legacy) || (cand.legacy == prev.legacy && candidateBeats(cand.rank, prev.rank)) {
				officialBest[key] = cand
			}
			continue
		}

		// Channel / aggregator model
		pRes, hasP := bestChannelPrice[m.ID]
		if !hasP {
			continue
		}
		pObj, _ := buildPublicModelPricingObject(pRes.Data, fxRates)
		if pObj == nil {
			continue
		}
		chLegacy := isLegacy || boolean(pRes.Data, "legacy")
		chStale := !chLegacy && boolean(pRes.Data, "stale")
		if chStale {
			pObj["stale"] = true
		}
		chEntry := Object{
			"id":             oid,
			"channel_source": srcID,
			"publisher":      pub,
			"basis":          "channel",
			"legacy":         chLegacy,
			"pricing":        pObj,
		}
		if chStale {
			chEntry["stale"] = true
		}
		if dn := strings.TrimSpace(str(m.Data, "display_name")); dn != "" && dn != oid {
			chEntry["display_name"] = dn
		}
		if mt := normalizeModelType(str(m.Data, "model_type")); mt != "" {
			chEntry["model_type"] = mt
		}
		if rel := strings.TrimSpace(str(m.Data, "released_at")); rel != "" {
			chEntry["released_at"] = rel
		}
		if specs := mergePublicModelSpecs(m.Data); len(specs) > 0 {
			chEntry["specs"] = specs
		}
		if perf := extractPublicModelPerformance(m.Data); len(perf) > 0 {
			chEntry["performance"] = perf
		}
		if speechPerf := extractPublicSpeechPerformance(m.Data); len(speechPerf) > 0 {
			chEntry["speech_performance"] = speechPerf
		}
		channelEntries = append(channelEntries, chEntry)
	}

	officialCands := make([]publicModelCandidate, 0, len(officialBest))
	for _, c := range officialBest {
		officialCands = append(officialCands, c)
	}
	sort.Slice(officialCands, func(i, j int) bool {
		ri, rj := publicVendorOrderRank(officialCands[i].vendor), publicVendorOrderRank(officialCands[j].vendor)
		if ri != rj {
			return ri < rj
		}
		if officialCands[i].vendor != officialCands[j].vendor {
			return officialCands[i].vendor < officialCands[j].vendor
		}
		if officialCands[i].legacy != officialCands[j].legacy {
			return !officialCands[i].legacy
		}
		if officialCands[i].relDate != officialCands[j].relDate {
			return officialCands[i].relDate > officialCands[j].relDate
		}
		return strings.ToLower(str(officialCands[i].entry, "id")) < strings.ToLower(str(officialCands[j].entry, "id"))
	})

	sort.Slice(channelEntries, func(i, j int) bool {
		si, sj := str(channelEntries[i], "channel_source"), str(channelEntries[j], "channel_source")
		if si != sj {
			return si < sj
		}
		return strings.ToLower(str(channelEntries[i], "id")) < strings.ToLower(str(channelEntries[j], "id"))
	})

	allOfficial := make([]Object, 0, len(officialCands))
	activeOfficial := make([]Object, 0, len(officialCands))
	allLLM := make([]Object, 0, len(officialCands))
	activeLLM := make([]Object, 0, len(officialCands))
	allASR := make([]Object, 0)
	activeASR := make([]Object, 0)
	allTTS := make([]Object, 0)
	activeTTS := make([]Object, 0)
	channelASR := make([]Object, 0)
	channelTTS := make([]Object, 0)
	byVendor := map[string][]Object{}
	vendorSet := map[string]bool{}
	specsCount := 0
	perfCount := 0
	speechPerfCount := 0
	offpeakCount := 0
	legacyCount := 0
	staleCount := 0
	ttsCount := 0
	asrCount := 0
	activeTTSCount := 0
	activeASRCount := 0
	openWeightsCount := 0

	for _, c := range officialCands {
		if str(object(c.entry, "pricing"), "unit") == "open_weights" {
			openWeightsCount++
		}
		allOfficial = append(allOfficial, c.entry)
		switch c.modelType {
		case "tts":
			ttsCount++
			allTTS = append(allTTS, c.entry)
			if !c.legacy {
				activeTTSCount++
				activeTTS = append(activeTTS, c.entry)
			}
		case "asr":
			asrCount++
			allASR = append(allASR, c.entry)
			if !c.legacy {
				activeASRCount++
				activeASR = append(activeASR, c.entry)
			}
		default:
			allLLM = append(allLLM, c.entry)
			if !c.legacy {
				activeLLM = append(activeLLM, c.entry)
			}
		}
		if c.legacy {
			legacyCount++
		} else {
			activeOfficial = append(activeOfficial, c.entry)
			if c.stale {
				staleCount++
			}
		}
		if c.hasSpec {
			specsCount++
		}
		if c.hasPerf {
			perfCount++
		}
		if c.hasSpeechPerf {
			speechPerfCount++
		}
		if c.offpeak {
			offpeakCount++
		}
		byVendor[c.vendor] = append(byVendor[c.vendor], c.entry)
		vendorSet[c.vendor] = true
	}

	for _, ch := range channelEntries {
		switch normalizeModelType(str(ch, "model_type")) {
		case "asr":
			channelASR = append(channelASR, ch)
		case "tts":
			channelTTS = append(channelTTS, ch)
		}
	}

	vendorList := make([]string, 0, len(vendorSet))
	for v := range vendorSet {
		vendorList = append(vendorList, v)
	}
	sort.Slice(vendorList, func(i, j int) bool {
		ri, rj := publicVendorOrderRank(vendorList[i]), publicVendorOrderRank(vendorList[j])
		if ri != rj {
			return ri < rj
		}
		return vendorList[i] < vendorList[j]
	})

	fxMeta := Object{
		"base":   "USD",
		"quote":  "CNY",
		"rate":   formatCleanRat(cnyPerUSD),
		"source": fxSource,
	}

	// 1. /api/v1/models.json
	modelsDoc := Object{
		"schema_version": "1.0",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(allOfficial),
		"active_count":   len(activeOfficial),
		"legacy_count":   legacyCount,
		"models":         allOfficial,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "models.json"), modelsDoc); err != nil {
		return nil, err
	}

	// 2. /api/v1/models-active.json
	activeDoc := Object{
		"schema_version": "1.0",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(activeOfficial),
		"models":         activeOfficial,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "models-active.json"), activeDoc); err != nil {
		return nil, err
	}

	// 2b. Modality-scoped endpoints: LLM, ASR, TTS (official strictly isolated from channel)
	llmDoc := Object{
		"schema_version": "1.0",
		"modality":       "llm",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(allLLM),
		"active_count":   len(activeLLM),
		"legacy_count":   len(allLLM) - len(activeLLM),
		"models":         allLLM,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "llm.json"), llmDoc); err != nil {
		return nil, err
	}
	llmActiveDoc := Object{
		"schema_version": "1.0",
		"modality":       "llm",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(activeLLM),
		"models":         activeLLM,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "llm-active.json"), llmActiveDoc); err != nil {
		return nil, err
	}

	asrDoc := Object{
		"schema_version": "1.0",
		"modality":       "asr",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(allASR),
		"active_count":   len(activeASR),
		"legacy_count":   len(allASR) - len(activeASR),
		"channel_count":  len(channelASR),
		"models":         allASR,
		"channels":       channelASR,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "asr.json"), asrDoc); err != nil {
		return nil, err
	}
	asrActiveDoc := Object{
		"schema_version": "1.0",
		"modality":       "asr",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(activeASR),
		"models":         activeASR,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "asr-active.json"), asrActiveDoc); err != nil {
		return nil, err
	}

	ttsDoc := Object{
		"schema_version": "1.0",
		"modality":       "tts",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(allTTS),
		"active_count":   len(activeTTS),
		"legacy_count":   len(allTTS) - len(activeTTS),
		"channel_count":  len(channelTTS),
		"models":         allTTS,
		"channels":       channelTTS,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "tts.json"), ttsDoc); err != nil {
		return nil, err
	}
	ttsActiveDoc := Object{
		"schema_version": "1.0",
		"modality":       "tts",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(activeTTS),
		"models":         activeTTS,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "tts-active.json"), ttsActiveDoc); err != nil {
		return nil, err
	}

	// 3. /api/v1/vendors/{vendor}.json
	vendorSummaries := make([]Object, 0, len(vendorList))
	writtenRelPaths := []string{
		"api/v1/models.json",
		"api/v1/models-active.json",
		"api/v1/llm.json",
		"api/v1/llm-active.json",
		"api/v1/asr.json",
		"api/v1/asr-active.json",
		"api/v1/tts.json",
		"api/v1/tts-active.json",
	}
	for _, vendor := range vendorList {
		items := byVendor[vendor]
		activeCnt := 0
		for _, it := range items {
			if !boolean(it, "legacy") {
				activeCnt++
			}
		}
		vendorName := vendor
		if src, ok := sourceByID[vendor]; ok && str(src.Data, "name") != "" {
			vendorName = str(src.Data, "name")
		} else if n := builtinSourceNames[strings.ToLower(vendor)]; n != "" {
			vendorName = n
		}
		relPath := "api/v1/vendors/" + vendor + ".json"
		vDoc := Object{
			"schema_version": "1.0",
			"generated_at":   generatedAt,
			"exchange_rate":  fxMeta,
			"vendor":         vendor,
			"vendor_name":    vendorName,
			"total":          len(items),
			"active_count":   activeCnt,
			"models":         items,
		}
		if err := writeFormattedJSONFile(filepath.Join(outDir, filepath.FromSlash(relPath)), vDoc); err != nil {
			return nil, err
		}
		writtenRelPaths = append(writtenRelPaths, relPath)
		vendorSummaries = append(vendorSummaries, Object{
			"id":           vendor,
			"name":         vendorName,
			"total":        len(items),
			"active_count": activeCnt,
			"path":         "/" + relPath,
		})
	}

	// 4. /api/v1/channels.json
	channelsDoc := Object{
		"schema_version": "1.0",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"total":          len(channelEntries),
		"models":         channelEntries,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "channels.json"), channelsDoc); err != nil {
		return nil, err
	}
	writtenRelPaths = append(writtenRelPaths, "api/v1/channels.json")

	// 5. /api/v1/calendars.json
	calItems := make([]Object, 0, len(calendars))
	sort.Slice(calendars, func(i, j int) bool { return calendars[i].ID < calendars[j].ID })
	for _, cal := range calendars {
		cData := clone(cal.Data)
		delete(cData, "evidence_ids")
		cData["id"] = cal.ID
		calItems = append(calItems, cData)
	}
	calendarsDoc := Object{
		"schema_version": "1.0",
		"generated_at":   generatedAt,
		"total":          len(calItems),
		"calendars":      calItems,
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "calendars.json"), calendarsDoc); err != nil {
		return nil, err
	}
	writtenRelPaths = append(writtenRelPaths, "api/v1/calendars.json")

	// 6. /api/v1/pricing.csv
	csvBytes, err := renderPublicPricingCSV(allOfficial)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(outDir, "api", "v1", "pricing.csv"), csvBytes, 0o644); err != nil {
		return nil, err
	}
	writtenRelPaths = append(writtenRelPaths, "api/v1/pricing.csv")

	// 7. /PRICING.md
	mdContent := renderPublicPricingMarkdown(generatedAt, formatCleanRat(cnyPerUSD), activeOfficial, vendorList)
	if err := os.WriteFile(filepath.Join(outDir, "PRICING.md"), []byte(mdContent), 0o644); err != nil {
		return nil, err
	}
	writtenRelPaths = append(writtenRelPaths, "PRICING.md")

	// Compute SHA256 + byte size for every generated Open Data file.
	filesIndex := map[string]Object{}
	for _, rel := range writtenRelPaths {
		full := filepath.Join(outDir, filepath.FromSlash(rel))
		shaHex, sz, sErr := fileSHA256AndSize(full)
		if sErr != nil {
			return nil, sErr
		}
		filesIndex["/"+rel] = Object{
			"size_bytes": sz,
			"sha256":     shaHex,
		}
	}

	// 8. /api/v1/meta.json
	metaDoc := Object{
		"schema_version": "1.0",
		"product":        "new-api-pricemap",
		"generated_at":   generatedAt,
		"exchange_rate":  fxMeta,
		"counts": Object{
			"official_models":                len(allOfficial),
			"active_official_models":         len(activeOfficial),
			"legacy_official_models":         legacyCount,
			"stale_official_models":          staleCount,
			"llm_models":                     len(allLLM),
			"active_llm_models":              len(activeLLM),
			"channel_models":                 len(channelEntries),
			"channel_asr_models":             len(channelASR),
			"channel_tts_models":             len(channelTTS),
			"vendors":                        len(vendorList),
			"models_with_specs":              specsCount,
			"models_with_performance":        perfCount,
			"models_with_speech_performance": speechPerfCount,
			"offpeak_models":                 offpeakCount,
			"tts_models":                     ttsCount,
			"asr_models":                     asrCount,
			"active_tts_models":              activeTTSCount,
			"active_asr_models":              activeASRCount,
			"open_weights_models":            openWeightsCount,
		},
		"endpoints": Object{
			"meta":          "/api/v1/meta.json",
			"models":        "/api/v1/models.json",
			"models_active": "/api/v1/models-active.json",
			"llm":           "/api/v1/llm.json",
			"llm_active":    "/api/v1/llm-active.json",
			"asr":           "/api/v1/asr.json",
			"asr_active":    "/api/v1/asr-active.json",
			"tts":           "/api/v1/tts.json",
			"tts_active":    "/api/v1/tts-active.json",
			"channels":      "/api/v1/channels.json",
			"calendars":     "/api/v1/calendars.json",
			"pricing_csv":   "/api/v1/pricing.csv",
			"pricing_md":    "/PRICING.md",
		},
		"vendors": vendorSummaries,
		"files":   filesIndex,
	}
	if len(syncReport) > 0 {
		metaDoc["sync_report"] = syncReport
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "v1", "meta.json"), metaDoc); err != nil {
		return nil, err
	}

	return &PublicFeedSummary{
		GeneratedAt:         generatedAt,
		ExchangeRate:        formatCleanRat(cnyPerUSD),
		ExchangeRateSource:  fxSource,
		OfficialModels:      len(allOfficial),
		ActiveOfficialCount: len(activeOfficial),
		LegacyOfficialCount: legacyCount,
		ChannelModels:       len(channelEntries),
		VendorCount:         len(vendorList),
		ModelsWithSpecs:      specsCount,
		ModelsWithPerf:       perfCount,
		ModelsWithSpeechPerf: speechPerfCount,
		OffpeakModels:        offpeakCount,
		StaleOfficialCount:  staleCount,
		TTSModels:            ttsCount,
		ASRModels:            asrCount,
		ActiveTTSModels:      activeTTSCount,
		ActiveASRModels:      activeASRCount,
		LLMModels:            len(allLLM),
		ActiveLLMModels:      len(activeLLM),
		ChannelASRModels:     len(channelASR),
		ChannelTTSModels:     len(channelTTS),
		Vendors:              vendorSummaries,
		Files:                filesIndex,
	}, nil
}

// SetArtificialAnalysisAPIKeyTemp stores an Artificial Analysis API key inside an ephemeral
// builder App instance (used by cmd/ghpages when ARTIFICIAL_ANALYSIS_API_KEY env var is set).
func (a *App) SetArtificialAnalysisAPIKeyTemp(apiKey string) error {
	_, err := a.saveArtificialAnalysisConfig(Object{"api_key": strings.TrimSpace(apiKey)})
	return err
}

// SyncArtificialAnalysisGlobal triggers a global Artificial Analysis v3 performance sync.
func (a *App) SyncArtificialAnalysisGlobal(ctx context.Context) (Object, error) {
	return a.syncArtificialAnalysisGlobal(ctx)
}

// EnsureAllCalendarsUpToDate refreshes bundled public holiday calendars in the background.
func (a *App) EnsureAllCalendarsUpToDate(ctx context.Context) {
	a.ensureAllCalendarsUpToDate(ctx)
}

// ValidateGitHubPagesOutput runs pre-publish quality & credential-leak guardrails on outDir.
func ValidateGitHubPagesOutput(outDir string, forbiddenSecrets ...string) error {
	required := []string{
		"index.html",
		"PRICING.md",
		"api/v1/meta.json",
		"api/v1/models.json",
		"api/v1/models-active.json",
		"api/v1/llm.json",
		"api/v1/llm-active.json",
		"api/v1/asr.json",
		"api/v1/asr-active.json",
		"api/v1/tts.json",
		"api/v1/tts-active.json",
		"api/v1/channels.json",
		"api/v1/calendars.json",
		"api/v1/pricing.csv",
		"api/newapi/ratio_config-v1-base.json",
		"api/newapi/manifest.json",
	}
	for _, rel := range required {
		p := filepath.Join(outDir, filepath.FromSlash(rel))
		info, err := os.Stat(p)
		if err != nil || info.Size() == 0 {
			return fmt.Errorf("missing or empty required artifact: %s", rel)
		}
	}

	// Verify Open Data JSON feeds parse cleanly and contain ZERO New API fields.
	forbiddenNewAPIKeys := []string{"model_ratio", "completion_ratio", "cache_ratio", "create_cache_ratio", "billing_expr", "billing_mode", "quota_type"}
	checkOpenDataJSON := func(rel string, requireNonEmpty bool) error {
		raw, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		var doc struct {
			Total    int              `json:"total"`
			Models   []map[string]any `json:"models"`
			Channels []map[string]any `json:"channels"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("invalid %s: %w", rel, err)
		}
		if requireNonEmpty && (doc.Total == 0 || len(doc.Models) == 0) {
			return fmt.Errorf("%s contains 0 official models", rel)
		}
		for _, list := range [][]map[string]any{doc.Models, doc.Channels} {
			for _, m := range list {
				for _, badKey := range forbiddenNewAPIKeys {
					if _, exists := m[badKey]; exists {
						return fmt.Errorf("%s must not contain New API field %q", rel, badKey)
					}
				}
				if _, hasNA := m["newapi"]; hasNA {
					return fmt.Errorf("%s must not contain newapi section", rel)
				}
			}
		}
		return nil
	}
	if err := checkOpenDataJSON("api/v1/models.json", true); err != nil {
		return err
	}
	for _, rel := range []string{
		"api/v1/models-active.json",
		"api/v1/llm.json",
		"api/v1/llm-active.json",
		"api/v1/asr.json",
		"api/v1/asr-active.json",
		"api/v1/tts.json",
		"api/v1/tts-active.json",
	} {
		if err := checkOpenDataJSON(rel, false); err != nil {
			return err
		}
	}

	// Scan every output file to ensure zero secrets ever leaked.
	cleanSecrets := []string{}
	for _, s := range forbiddenSecrets {
		s = strings.TrimSpace(s)
		if len(s) >= 6 {
			cleanSecrets = append(cleanSecrets, s)
		}
	}
	if len(cleanSecrets) > 0 {
		if err := filepath.WalkDir(outDir, func(path string, d fs.DirEntry, wErr error) error {
			if wErr != nil || d.IsDir() {
				return wErr
			}
			b, rErr := os.ReadFile(path)
			if rErr != nil {
				return rErr
			}
			for _, sec := range cleanSecrets {
				if bytes.Contains(b, []byte(sec)) {
					return fmt.Errorf("credential leak detected in generated artifact %s", path)
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}
