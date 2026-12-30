package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultAAProvidersURL       = "https://artificialanalysis.ai/leaderboards/providers"
	defaultOpenRouterAPIBaseURL = "https://openrouter.ai/api/v1"
)

var (
	reAAProviderParenGroup  = regexp.MustCompile(`\(([^()]+)\)`)
	reAAProviderQuantTag    = regexp.MustCompile(`(?i)^(?:fp4|fp8|fp16|bf16|int4|int8|nvfp4|mxfp4|w8a8|w4a16|awq|gptq|gguf|q4|q8|non-reasoning|reasoning|default|preview|experimental|thinking|low|medium|high|xhigh|max|minimal|none|adaptive)$`)
	reAAProviderFastTier    = regexp.MustCompile(`(?i)\b(?:ultrafast|fast|turbo\s+tier|speculative|express)\b`)
	reFireworksPVersion     = regexp.MustCompile(`(\d)p(\d)`)
	reAAProviderNonAlnum    = regexp.MustCompile(`[^a-z0-9]+`)
	reOpenRouterNonEndpoint = regexp.MustCompile(`(?i)(?:embed|rerank|moderation|guard|ocr|whisper|transcribe|tts|speech|audio|image|video|flux|dall-e|sora|veo|lyria|imagen)`)
)

type aaProviderRecord struct {
	HostSlug         string
	HostName         string
	HostSourceID     string
	ReleaseSlug      string
	Label            string
	CreatorPub       string
	EffortKey        string
	EffortLabel      string
	IsFastTier       bool
	OutputTPS        float64
	FirstTokenSec    float64
	FirstAnswerSec   float64
	EndpointErrRate  float64
	HasErrRate       bool
	SourceURL        string
}

func mapAAProviderHostToSourceID(hostSlug string) string {
	switch strings.ToLower(strings.TrimSpace(hostSlug)) {
	// Third-party inference channels
	case "deepinfra":
		return "deepinfra"
	case "togetherai", "together-ai", "together":
		return "together-ai"
	case "fireworks", "fireworks-ai":
		return "fireworks-ai"
	case "groq":
		return "groq"
	case "siliconflow":
		return "siliconflow"
	case "novita", "novita-ai":
		return "novita"
	case "nebius", "nebius-token-factory":
		return "nebius-token-factory"
	case "sambanova":
		return "sambanova"
	case "cerebras":
		return "cerebras"
	case "parasail":
		return "parasail"
	case "friendli", "friendli-ai":
		return "friendli"
	case "cloudflare", "cloudflare-workers-ai":
		return "cloudflare-workers-ai"
	// First-party official hosts
	case "openai":
		return "openai"
	case "anthropic":
		return "anthropic"
	case "google", "google-ai-studio", "google-gemini":
		return "google-gemini"
	case "microsoft", "microsoft-ai", "azure":
		return "microsoft"
	case "sarvam":
		return "sarvam"
	case "reka", "reka-ai":
		return "reka"
	case "mixedbread":
		return "mixedbread"
	case "deepseek":
		return "deepseek"
	case "xai":
		return "xai"
	case "alibaba_cloud", "alibaba-cloud", "alibaba", "qwen":
		return "alibaba-qwen"
	case "zai", "z-ai", "zhipu":
		return "zhipu"
	case "kimi", "moonshot", "moonshotai":
		return "moonshot-kimi"
	case "minimax":
		return "minimax-cn"
	case "mistral":
		return "mistral"
	case "meta":
		return "meta"
	case "cohere":
		return "cohere"
	case "baidu":
		return "baidu-qianfan"
	case "tencent":
		return "tencent-hunyuan"
	case "stepfun":
		return "stepfun"
	case "xiaomi":
		return "xiaomi-mimo"
	case "inclusionai":
		return "ant-ling"
	case "liquid-ai", "liquid":
		return "liquid"
	case "inception":
		return "inception"
	case "upstage":
		return "upstage"
	case "thinking-machines", "thinkingmachines":
		return "thinkingmachines"
	case "amazon_bedrock", "amazon-bedrock":
		return "amazon-nova"
	default:
		return ""
	}
}

func canonicalAAProviderModelKey(pub, raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "accounts/fireworks/models/") {
		s = strings.TrimPrefix(s, "accounts/fireworks/models/")
		s = reFireworksPVersion.ReplaceAllString(s, "$1.$2")
	}
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimSuffix(s, ":free")
	s = strings.TrimSuffix(s, ":extended")
	s = strings.TrimSuffix(s, ":exacto")
	s = normalizeAAVersionSlug(s)
	s = reAAProviderNonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	// Apply publisher-specific exact normalizations
	switch pub {
	case "mistral":
		s = strings.ReplaceAll(s, "mistral-5-0-", "mistral-5-")
	case "bytedance-ark":
		s = strings.TrimPrefix(s, "doubao-")
	case "meta":
		s = strings.TrimPrefix(s, "meta-")
	case "tencent-hunyuan":
		s = strings.TrimPrefix(s, "tencent-")
	}
	return s
}

func parseAAProviderLabelMeta(label string) (cleanName, effortKey, effortLabel string, isFastTier bool) {
	isFastTier = reAAProviderFastTier.MatchString(label)
	cleaned := reAAProviderParenGroup.ReplaceAllStringFunc(label, func(m string) string {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(m, "("), ")"))
		if inner == "" {
			return ""
		}
		if reAAProviderFastTier.MatchString(inner) {
			return ""
		}
		if k, lbl := parseAAEffortFromSegment(inner); k != "" {
			if effortKey == "" {
				effortKey = k
				effortLabel = lbl
			}
			return ""
		}
		// Strip quantization / precision annotations like (FP8), (BF16), (FP4)
		parts := strings.Split(inner, ",")
		allMeta := true
		for _, p := range parts {
			pt := strings.TrimSpace(p)
			if pt == "" {
				continue
			}
			if !reAAProviderQuantTag.MatchString(pt) && !reAAProviderFastTier.MatchString(pt) {
				allMeta = false
				break
			}
		}
		if allMeta {
			return ""
		}
		return m
	})
	cleanName = strings.TrimSpace(reAASpaceRun.ReplaceAllString(cleaned, " "))
	return cleanName, effortKey, effortLabel, isFastTier
}

func parseAAProvidersPage(html, pageURL string) []aaProviderRecord {
	stream := extractNextFStreamText(html)
	if stream == "" {
		stream = html
	}
	arrays := extractJSONObjectArraysContaining(stream, `"host"`)
	var best []map[string]any
	for _, arr := range arrays {
		if len(arr) > len(best) {
			if _, hasHost := arr[0]["host"]; hasHost {
				if _, hasPerf := arr[0]["performance"]; hasPerf {
					best = arr
				}
			}
		}
	}
	if len(best) == 0 {
		return nil
	}
	out := make([]aaProviderRecord, 0, len(best))
	for _, row := range best {
		hostObj := speechMap(row, "host")
		modelObj := speechMap(row, "model")
		perfObj := speechMap(row, "performance")
		if len(hostObj) == 0 || len(modelObj) == 0 || len(perfObj) == 0 {
			continue
		}
		hostSlug := strings.ToLower(strings.TrimSpace(speechStr(hostObj, "slug")))
		hostSourceID := mapAAProviderHostToSourceID(hostSlug)
		if hostSourceID == "" {
			continue
		}
		tps, okTPS := speechFloat(perfObj, "outputSpeed")
		ttft, okTTFT := speechFloat(perfObj, "timeToFirstToken")
		ttfat, okTTFAT := speechFloat(perfObj, "timeToFirstAnswerToken")
		if (!okTPS || tps <= 0) && (!okTTFT || ttft <= 0) {
			continue
		}
		relObj := speechMap(modelObj, "release")
		relSlug := strings.ToLower(strings.TrimSpace(speechStr(relObj, "slug")))
		creatorObj := speechMap(modelObj, "creator")
		creatorPub := normalizeAACreatorToPublisher(speechStr(creatorObj, "name"))
		label := strings.TrimSpace(speechStr(row, "label"))
		_, effKey, effLbl, isFast := parseAAProviderLabelMeta(label)

		rec := aaProviderRecord{
			HostSlug:       hostSlug,
			HostName:       strings.TrimSpace(speechStr(hostObj, "name")),
			HostSourceID:   hostSourceID,
			ReleaseSlug:    relSlug,
			Label:          label,
			CreatorPub:     creatorPub,
			EffortKey:      effKey,
			EffortLabel:    effLbl,
			IsFastTier:     isFast,
			SourceURL:      pageURL,
		}
		if okTPS && tps > 0 {
			rec.OutputTPS = roundFloat(tps, 2)
		}
		if okTTFT && ttft > 0 {
			rec.FirstTokenSec = roundFloat(ttft, 3)
		}
		if okTTFAT && ttfat > 0 {
			rec.FirstAnswerSec = roundFloat(ttfat, 3)
		}
		if errRate, okErr := speechFloat(perfObj, "endpointErrorRate"); okErr && errRate >= 0 {
			rec.EndpointErrRate = roundFloat(errRate, 4)
			rec.HasErrRate = true
		}
		out = append(out, rec)
	}
	return out
}

func (a *App) applyAAProviderBenchmarks(records []aaProviderRecord, checkedAt string) (int, int) {
	if len(records) == 0 {
		return 0, 0
	}
	models, err := a.store.List("models")
	if err != nil {
		return 0, 0
	}

	type modelCandidate struct {
		res      Resource
		sourceID string
		pub      string
		oid      string
		isFast   bool
	}
	// Index LLM models strictly by (source_id, canonical_key)
	bySourceKey := map[string][]modelCandidate{}
	bySourcePubKey := map[string][]modelCandidate{}

	addIndex := func(srcID, pub, key string, cand modelCandidate) {
		if key == "" {
			return
		}
		sk := srcID + "|" + key
		bySourceKey[sk] = append(bySourceKey[sk], cand)
		if pub != "" {
			spk := srcID + "|" + pub + "|" + key
			bySourcePubKey[spk] = append(bySourcePubKey[spk], cand)
		}
	}

	for _, m := range models {
		if boolean(m.Data, "locked") || str(m.Data, "origin") == "local" {
			continue
		}
		if normalizeModelType(str(m.Data, "model_type")) != "" {
			continue // Never attach LLM benchmarks to ASR/TTS models
		}
		sid := strings.TrimSpace(str(m.Data, "source_id"))
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if sid == "" || oid == "" {
			continue
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = sid
		}
		oidLow := strings.ToLower(oid)
		isFast := strings.HasSuffix(oidLow, "-fast") || strings.HasSuffix(oidLow, "-highspeed") || strings.HasSuffix(oidLow, "-ultraspeed")
		cand := modelCandidate{res: m, sourceID: sid, pub: pub, oid: oid, isFast: isFast}

		seen := map[string]bool{}
		register := func(k string) {
			if k != "" && !seen[k] {
				seen[k] = true
				addIndex(sid, pub, k, cand)
			}
		}
		register(canonicalAAProviderModelKey(pub, oid))
		for _, ck := range canonicalAASlugKeys(pub, oid) {
			register(canonicalAAProviderModelKey(pub, ck))
		}
		if idx := strings.LastIndex(oid, "/"); idx > 0 {
			bare := oid[idx+1:]
			register(canonicalAAProviderModelKey(pub, bare))
			for _, ck := range canonicalAASlugKeys(pub, bare) {
				register(canonicalAAProviderModelKey(pub, ck))
			}
		}
		if dn := strings.TrimSpace(str(m.Data, "display_name")); dn != "" && dn != oid {
			if dnSlug := canonicalAADisplaySlug(dn); dnSlug != "" {
				register(canonicalAAProviderModelKey(pub, dnSlug))
			}
		}
	}

	matchedRecords := 0
	variantsByModelID := map[string][]aaProviderRecord{}
	modelByID := map[string]Resource{}

	for _, r := range records {
		keys := []string{}
		seenK := map[string]bool{}
		addK := func(raw string) {
			k := canonicalAAProviderModelKey(r.CreatorPub, raw)
			if k != "" && !seenK[k] {
				seenK[k] = true
				keys = append(keys, k)
			}
			for _, ck := range canonicalAASlugKeys(r.CreatorPub, raw) {
				k2 := canonicalAAProviderModelKey(r.CreatorPub, ck)
				if k2 != "" && !seenK[k2] {
					seenK[k2] = true
					keys = append(keys, k2)
				}
			}
		}
		addK(r.ReleaseSlug)
		cleanName, _, _, _ := parseAAProviderLabelMeta(r.Label)
		if cleanName != "" {
			if dnSlug := canonicalAADisplaySlug(cleanName); dnSlug != "" {
				addK(dnSlug)
			}
		}

		var hits []modelCandidate
		for _, k := range keys {
			if r.CreatorPub != "" {
				if list := bySourcePubKey[r.HostSourceID+"|"+r.CreatorPub+"|"+k]; len(list) > 0 {
					hits = list
					break
				}
			}
			if list := bySourceKey[r.HostSourceID+"|"+k]; len(list) > 0 {
				// Filter by creator when known so distinct publishers never collide
				for _, c := range list {
					if r.CreatorPub == "" || c.pub == "" || c.pub == "unknown" || c.pub == r.CreatorPub {
						hits = append(hits, c)
					}
				}
				if len(hits) > 0 {
					break
				}
			}
		}
		if len(hits) == 0 {
			continue
		}

		// Keep fast-tier rows aligned with -fast SKUs so Ultrafast/Preview rows never overwrite standard SKUs
		var aligned []modelCandidate
		for _, h := range hits {
			if r.IsFastTier != h.isFast {
				continue
			}
			aligned = append(aligned, h)
		}
		if len(aligned) == 0 {
			continue
		}

		matchedRecords++
		seenMid := map[string]bool{}
		for _, h := range aligned {
			if seenMid[h.res.ID] {
				continue
			}
			seenMid[h.res.ID] = true
			modelByID[h.res.ID] = h.res
			variantsByModelID[h.res.ID] = append(variantsByModelID[h.res.ID], r)
		}
	}

	updatedModels := 0
	for mid, list := range variantsByModelID {
		target := modelByID[mid]
		// Deduplicate by effortKey, keeping fastest valid measurement when multiple quantizations exist
		byEff := map[string]aaProviderRecord{}
		for _, r := range list {
			ek := r.EffortKey
			if prev, exists := byEff[ek]; !exists || r.OutputTPS > prev.OutputTPS {
				byEff[ek] = r
			}
		}
		deduped := make([]aaProviderRecord, 0, len(byEff))
		for _, r := range byEff {
			deduped = append(deduped, r)
		}
		sort.Slice(deduped, func(i, j int) bool {
			oi, oj := aaEffortRank(deduped[i].EffortKey), aaEffortRank(deduped[j].EffortKey)
			if oi != oj {
				return oi < oj
			}
			return deduped[i].OutputTPS > deduped[j].OutputTPS
		})

		// Pick headline: lowest TTFT if available, else highest TPS
		headline := deduped[0]
		for _, r := range deduped[1:] {
			if r.FirstTokenSec > 0 && (headline.FirstTokenSec == 0 || r.FirstTokenSec < headline.FirstTokenSec) {
				headline = r
			} else if r.FirstTokenSec == headline.FirstTokenSec && r.OutputTPS > headline.OutputTPS {
				headline = r
			}
		}

		makeFact := func(v any) Object {
			return Object{
				"value":      v,
				"origin":     "reference",
				"url":        headline.SourceURL,
				"checked_at": checkedAt,
			}
		}
		fields := Object{
			"host_slug": makeFact(headline.HostSlug),
		}
		if headline.HostName != "" {
			fields["host_name"] = makeFact(headline.HostName)
		}
		if headline.OutputTPS > 0 {
			fields["output_tps"] = makeFact(headline.OutputTPS)
		}
		if headline.FirstTokenSec > 0 {
			fields["first_token_seconds"] = makeFact(headline.FirstTokenSec)
		}
		if headline.FirstAnswerSec > 0 {
			fields["first_answer_token_seconds"] = makeFact(headline.FirstAnswerSec)
		}
		if headline.HasErrRate {
			fields["endpoint_error_rate"] = makeFact(headline.EndpointErrRate)
		}
		if headline.EffortKey != "" {
			fields["effort"] = makeFact(headline.EffortKey)
		}
		if headline.EffortLabel != "" {
			fields["effort_label"] = makeFact(headline.EffortLabel)
		}
		if headline.ReleaseSlug != "" {
			fields["aa_slug"] = makeFact(headline.ReleaseSlug)
		}
		if len(deduped) >= 2 {
			efforts := make([]Object, 0, len(deduped))
			for _, r := range deduped {
				eObj := Object{
					"effort": r.EffortKey,
					"label":  r.EffortLabel,
					"slug":   r.ReleaseSlug,
				}
				if r.OutputTPS > 0 {
					eObj["output_tps"] = r.OutputTPS
				}
				if r.FirstTokenSec > 0 {
					eObj["first_token_seconds"] = r.FirstTokenSec
				}
				if r.FirstAnswerSec > 0 {
					eObj["first_answer_token_seconds"] = r.FirstAnswerSec
				}
				efforts = append(efforts, eObj)
			}
			fields["efforts"] = makeFact(efforts)
		}

		profiles := Object{
			"performance:artificial-analysis-providers": Object{
				"provider_id": "artificial-analysis-providers",
				"scope":       "performance:artificial-analysis-providers",
				"conditions":  Object{},
				"fields":      fields,
			},
		}
		if _, changed, mErr := a.mergeModelCapabilities(target.ID, target.Data, profiles, false); mErr == nil && changed {
			updatedModels++
		}
	}
	return matchedRecords, updatedModels
}

// SyncAAProvidersBenchmarks fetches Artificial Analysis's public per-provider LLM speed/latency
// leaderboard (no API key required) and attaches host-exact measurements to channel and official LLMs.
func (a *App) SyncAAProvidersBenchmarks(ctx context.Context) Object {
	return a.syncAAProvidersBenchmarksWithURL(ctx, defaultAAProvidersURL)
}

func (a *App) syncAAProvidersBenchmarksWithURL(ctx context.Context, targetURL string) Object {
	checkedAt := now()
	if strings.TrimSpace(targetURL) == "" {
		return Object{"status": "skipped"}
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	body, err := a.fetchSpeechBenchmarkHTML(fetchCtx, targetURL)
	if err != nil {
		return Object{"status": "error", "error": err.Error()}
	}
	records := parseAAProvidersPage(body, targetURL)
	matched, updated := a.applyAAProviderBenchmarks(records, checkedAt)
	return Object{
		"status":          "ok",
		"checked_at":      checkedAt,
		"total_records":   len(records),
		"records_matched": matched,
		"models_updated":  updated,
	}
}

// ---------- Optional OpenRouter Real-Time Telemetry Fallback ----------

type openRouterEndpointStats struct {
	Tag             string
	ProviderName    string
	MappedSourceID  string
	Status          int
	Uptime30m       float64
	LatencyP50Sec   float64
	LatencyP90Sec   float64
	ThroughputP50   float64
	ThroughputP90   float64
}

func mapOpenRouterProviderToSourceID(tag, providerName string) string {
	baseTag := strings.ToLower(strings.TrimSpace(tag))
	if idx := strings.IndexByte(baseTag, '/'); idx > 0 {
		baseTag = baseTag[:idx]
	}
	pname := strings.ToLower(strings.TrimSpace(providerName))
	for _, cand := range []string{baseTag, pname} {
		switch cand {
		case "openai":
			return "openai"
		case "anthropic":
			return "anthropic"
		case "google", "google-ai-studio", "google ai studio":
			return "google-gemini"
		case "deepseek":
			return "deepseek"
		case "xai", "x.ai":
			return "xai"
		case "alibaba", "alibaba-cloud", "alibaba cloud", "qwen":
			return "alibaba-qwen"
		case "z-ai", "zai", "zhipu":
			return "zhipu"
		case "moonshotai", "moonshot", "moonshot ai", "kimi":
			return "moonshot-kimi"
		case "minimax":
			return "minimax-cn"
		case "mistral", "mistral ai":
			return "mistral"
		case "cohere":
			return "cohere"
		case "bytedance", "byteplus", "volcengine":
			return "bytedance-ark"
		case "baidu":
			return "baidu-qianfan"
		case "tencent":
			return "tencent-hunyuan"
		case "stepfun":
			return "stepfun"
		case "xiaomi":
			return "xiaomi-mimo"
		case "perplexity":
			return "perplexity"
		case "ai21":
			return "ai21"
		case "liquid":
			return "liquid"
		case "inception":
			return "inception"
		case "upstage":
			return "upstage"
		case "meta":
			return "meta"
		case "deepinfra":
			return "deepinfra"
		case "together", "together-ai", "together ai":
			return "together-ai"
		case "fireworks", "fireworks-ai", "fireworks ai":
			return "fireworks-ai"
		case "groq":
			return "groq"
		case "siliconflow":
			return "siliconflow"
		case "novita", "novita-ai", "novita ai":
			return "novita"
		case "nebius", "nebius ai studio", "nebius-token-factory":
			return "nebius-token-factory"
		case "sambanova":
			return "sambanova"
		case "amazon-bedrock", "amazon bedrock":
			return "amazon-nova"
		}
	}
	return ""
}

func parseOpenRouterEndpointsResponse(body []byte) ([]openRouterEndpointStats, error) {
	var envelope struct {
		Data struct {
			Endpoints []map[string]any `json:"endpoints"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}
	out := make([]openRouterEndpointStats, 0, len(envelope.Data.Endpoints))
	for _, ep := range envelope.Data.Endpoints {
		tag := strings.TrimSpace(speechStr(ep, "tag"))
		pname := strings.TrimSpace(speechStr(ep, "provider_name"))
		latObj := speechMap(ep, "latency_last_30m")
		thrObj := speechMap(ep, "throughput_last_30m")
		latP50Ms, hasLat := speechFloat(latObj, "p50")
		thrP50, hasThr := speechFloat(thrObj, "p50")
		if (!hasLat || latP50Ms <= 0) && (!hasThr || thrP50 <= 0) {
			continue
		}
		rec := openRouterEndpointStats{
			Tag:            tag,
			ProviderName:   pname,
			MappedSourceID: mapOpenRouterProviderToSourceID(tag, pname),
		}
		if st, ok := speechFloat(ep, "status"); ok {
			rec.Status = int(st)
		}
		if up, ok := speechFloat(ep, "uptime_last_30m"); ok && up >= 0 {
			rec.Uptime30m = roundFloat(up, 2)
		}
		if hasLat && latP50Ms > 0 {
			// OpenRouter latency_last_30m is reported in milliseconds.
			rec.LatencyP50Sec = roundFloat(latP50Ms/1000.0, 3)
		}
		if latP90Ms, ok := speechFloat(latObj, "p90"); ok && latP90Ms > 0 {
			rec.LatencyP90Sec = roundFloat(latP90Ms/1000.0, 3)
		}
		if hasThr && thrP50 > 0 {
			rec.ThroughputP50 = roundFloat(thrP50, 2)
		}
		if thrP90, ok := speechFloat(thrObj, "p90"); ok && thrP90 > 0 {
			rec.ThroughputP90 = roundFloat(thrP90, 2)
		}
		out = append(out, rec)
	}
	return out, nil
}

// SyncOpenRouterTelemetry fetches live 30-minute rolling TTFT & throughput percentiles from
// OpenRouter's /models/{author}/{slug}/endpoints API for models missing Artificial Analysis speed.
// Requires an OPENROUTER_API_KEY (free account key works); gracefully skips when empty.
// Never persists or leaks apiKey into evidence, SQLite, logs, or exported files.
func (a *App) SyncOpenRouterTelemetry(ctx context.Context, apiKey string) Object {
	return a.syncOpenRouterTelemetryWithBaseURL(ctx, defaultOpenRouterAPIBaseURL, apiKey, 500)
}

func (a *App) syncOpenRouterTelemetryWithBaseURL(ctx context.Context, baseURL, apiKey string, maxSlugs int) Object {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return Object{"status": "skipped", "reason": "no_api_key"}
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "https" && !isLoopbackURLList([]string{baseURL})) {
		return Object{"status": "error", "error": "invalid OpenRouter API base URL"}
	}
	if maxSlugs <= 0 {
		maxSlugs = 500
	}

	models, err := a.store.List("models")
	if err != nil {
		return Object{"status": "error", "error": err.Error()}
	}
	prices, _ := a.store.List("prices")
	orHasPrice := map[string]bool{}
	orHasFreshPrice := map[string]bool{}
	for _, p := range prices {
		if str(p.Data, "source_id") != "openrouter" {
			continue
		}
		mid := strings.TrimSpace(str(p.Data, "model_id"))
		if mid == "" {
			continue
		}
		orHasPrice[mid] = true
		if !boolean(p.Data, "stale") {
			orHasFreshPrice[mid] = true
		}
	}
	isStaleOpenRouter := func(m Resource) bool {
		if boolean(m.Data, "stale") {
			return true
		}
		return orHasPrice[m.ID] && !orHasFreshPrice[m.ID]
	}

	hasAAPerf := func(m Resource) bool {
		profs := object(m.Data, "capability_profiles")
		if len(object(asCapabilityObject(profs["performance:artificial-analysis"]), "fields")) > 0 {
			return true
		}
		if len(object(asCapabilityObject(profs["performance:artificial-analysis-providers"]), "fields")) > 0 {
			return true
		}
		return false
	}

	// Build mapping from (publisher, canonical_key) -> openrouter {author}/{slug} using stored OpenRouter catalog models
	orSlugByPubKey := map[string]string{}
	orChannelBySlug := map[string][]Resource{}
	for _, m := range models {
		if str(m.Data, "source_id") != "openrouter" {
			continue
		}
		if boolean(m.Data, "legacy") || strings.EqualFold(str(m.Data, "status"), "legacy") || isStaleOpenRouter(m) {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if !strings.Contains(oid, "/") || reOpenRouterNonEndpoint.MatchString(oid) {
			continue
		}
		if strings.HasSuffix(oid, ":free") {
			continue
		}
		orChannelBySlug[oid] = append(orChannelBySlug[oid], m)
		pub, bare, ok := resolveNamespacedVendorSlug(oid)
		if !ok || pub == "" || bare == "" {
			continue
		}
		k := canonicalAAProviderModelKey(pub, bare)
		if k != "" {
			if _, exists := orSlugByPubKey[pub+"|"+k]; !exists {
				orSlugByPubKey[pub+"|"+k] = oid
			}
		}
		for _, ck := range canonicalOpenRouterSpecKeys(pub, strings.ToLower(bare)) {
			k2 := canonicalAAProviderModelKey(pub, ck)
			if k2 != "" {
				if _, exists := orSlugByPubKey[pub+"|"+k2]; !exists {
					orSlugByPubKey[pub+"|"+k2] = oid
				}
			}
		}
	}

	type slugTargets struct {
		slug     string
		priority int // 1 = active official missing AA, 2 = non-OR channel missing AA, 3 = OR channel
		targets  []Resource
	}
	bySlug := map[string]*slugTargets{}
	addTarget := func(slug string, prio int, m Resource) {
		if slug == "" {
			return
		}
		st := bySlug[slug]
		if st == nil {
			st = &slugTargets{slug: slug, priority: prio}
			bySlug[slug] = st
		} else if prio < st.priority {
			st.priority = prio
		}
		st.targets = append(st.targets, m)
	}

	for _, m := range models {
		if boolean(m.Data, "locked") || str(m.Data, "origin") == "local" {
			continue
		}
		if normalizeModelType(str(m.Data, "model_type")) != "" {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		sid := strings.TrimSpace(str(m.Data, "source_id"))
		if oid == "" || sid == "" || reOpenRouterNonEndpoint.MatchString(oid) {
			continue
		}
		if hasAAPerf(m) {
			continue
		}
		isLegacy := boolean(m.Data, "legacy") || strings.EqualFold(str(m.Data, "status"), "legacy")
		if isLegacy {
			continue
		}
		if sid == "openrouter" {
			if isStaleOpenRouter(m) {
				continue
			}
			if strings.Contains(oid, "/") && !strings.HasSuffix(oid, ":free") {
				addTarget(oid, 3, m)
			}
			continue
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = sid
		}
		isChannel := isPureAggregatorSource(sid) || strings.EqualFold(str(m.Data, "basis"), "channel")

		// Find matching OpenRouter {author}/{slug}
		orSlug := ""
		candidates := []string{oid}
		if idx := strings.LastIndex(oid, "/"); idx > 0 {
			candidates = append(candidates, oid[idx+1:])
		}
		for _, c := range candidates {
			if s, ok := orSlugByPubKey[pub+"|"+canonicalAAProviderModelKey(pub, c)]; ok {
				orSlug = s
				break
			}
			for _, ck := range canonicalAASlugKeys(pub, c) {
				if s, ok := orSlugByPubKey[pub+"|"+canonicalAAProviderModelKey(pub, ck)]; ok {
					orSlug = s
					break
				}
			}
			if orSlug != "" {
				break
			}
		}
		if orSlug == "" {
			continue
		}
		if !isChannel {
			addTarget(orSlug, 1, m)
		} else {
			addTarget(orSlug, 2, m)
		}
	}

	plan := make([]*slugTargets, 0, len(bySlug))
	for _, st := range bySlug {
		plan = append(plan, st)
	}
	sort.Slice(plan, func(i, j int) bool {
		if plan[i].priority != plan[j].priority {
			return plan[i].priority < plan[j].priority
		}
		return plan[i].slug < plan[j].slug
	})
	if len(plan) > maxSlugs {
		plan = plan[:maxSlugs]
	}
	if len(plan) == 0 {
		return Object{"status": "ok", "slugs_queried": 0, "models_updated": 0}
	}

	client := *a.client
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || !strings.EqualFold(r.URL.Host, u.Host) {
			return bad("OpenRouter telemetry redirect denied")
		}
		return nil
	}

	type fetchOut struct {
		st        *slugTargets
		endpoints []openRouterEndpointStats
		errMsg    string
		authFail  bool
	}

	jobs := make(chan *slugTargets, len(plan))
	results := make(chan fetchOut, len(plan))
	var abortFlag atomic.Bool

	workers := 6
	if len(plan) < workers {
		workers = len(plan)
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for st := range jobs {
				if abortFlag.Load() || ctx.Err() != nil {
					continue
				}
				epURL := fmt.Sprintf("%s/models/%s/endpoints", baseURL, st.slug)
				reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				req, rErr := http.NewRequestWithContext(reqCtx, http.MethodGet, epURL, nil)
				if rErr != nil {
					cancel()
					results <- fetchOut{st: st, errMsg: strings.ReplaceAll(rErr.Error(), key, "[REDACTED]")}
					continue
				}
				req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; PriceMap/1.0)")
				req.Header.Set("Accept", "application/json")
				req.Header.Set("Authorization", "Bearer "+key)
				resp, dErr := client.Do(req)
				if dErr != nil {
					cancel()
					results <- fetchOut{st: st, errMsg: strings.ReplaceAll(dErr.Error(), key, "[REDACTED]")}
					continue
				}
				body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
				resp.Body.Close()
				cancel()
				if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
					abortFlag.Store(true)
					results <- fetchOut{st: st, authFail: true, errMsg: fmt.Sprintf("HTTP %d", resp.StatusCode)}
					continue
				}
				if resp.StatusCode == http.StatusTooManyRequests {
					abortFlag.Store(true)
					results <- fetchOut{st: st, errMsg: "HTTP 429 rate limited"}
					continue
				}
				if resp.StatusCode != http.StatusOK || readErr != nil {
					results <- fetchOut{st: st, errMsg: fmt.Sprintf("HTTP %d", resp.StatusCode)}
					continue
				}
				eps, pErr := parseOpenRouterEndpointsResponse(body)
				if pErr != nil {
					results <- fetchOut{st: st, errMsg: pErr.Error()}
					continue
				}
				results <- fetchOut{st: st, endpoints: eps}
			}
		}()
	}

	for _, st := range plan {
		jobs <- st
	}
	close(jobs)
	wg.Wait()
	close(results)

	checkedAt := now()
	slugsQueried := 0
	endpointsWithStats := 0
	modelsUpdated := 0
	authFailed := false
	errCount := 0

	pickEndpointForSource := func(sourceID string, eps []openRouterEndpointStats) (openRouterEndpointStats, bool) {
		if len(eps) == 0 {
			return openRouterEndpointStats{}, false
		}
		if sourceID == "openrouter" {
			// Pick healthy endpoint (status==0) with highest uptime, breaking ties by highest throughput.
			bestIdx := -1
			for i, ep := range eps {
				if ep.ThroughputP50 <= 0 && ep.LatencyP50Sec <= 0 {
					continue
				}
				if bestIdx < 0 {
					bestIdx = i
					continue
				}
				cur := eps[bestIdx]
				epHealthy := ep.Status == 0
				curHealthy := cur.Status == 0
				if epHealthy != curHealthy {
					if epHealthy {
						bestIdx = i
					}
					continue
				}
				if ep.Uptime30m != cur.Uptime30m {
					if ep.Uptime30m > cur.Uptime30m {
						bestIdx = i
					}
					continue
				}
				if ep.ThroughputP50 > cur.ThroughputP50 {
					bestIdx = i
				}
			}
			if bestIdx >= 0 {
				return eps[bestIdx], true
			}
			return openRouterEndpointStats{}, false
		}

		// For any first-party or specific channel source, require an EXACT host match!
		bestIdx := -1
		for i, ep := range eps {
			if ep.MappedSourceID != sourceID {
				continue
			}
			if ep.ThroughputP50 <= 0 && ep.LatencyP50Sec <= 0 {
				continue
			}
			if bestIdx < 0 || (ep.Status == 0 && eps[bestIdx].Status != 0) || ep.Uptime30m > eps[bestIdx].Uptime30m || (ep.Uptime30m == eps[bestIdx].Uptime30m && ep.ThroughputP50 > eps[bestIdx].ThroughputP50) {
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			return eps[bestIdx], true
		}
		return openRouterEndpointStats{}, false
	}

	for res := range results {
		slugsQueried++
		if res.authFail {
			authFailed = true
			continue
		}
		if res.errMsg != "" {
			errCount++
			continue
		}
		if len(res.endpoints) == 0 {
			continue
		}
		endpointsWithStats++
		epURL := fmt.Sprintf("https://openrouter.ai/%s", res.st.slug)

		for _, target := range res.st.targets {
			sid := strings.TrimSpace(str(target.Data, "source_id"))
			chosen, ok := pickEndpointForSource(sid, res.endpoints)
			if !ok {
				continue
			}
			makeFact := func(v any) Object {
				return Object{
					"value":      v,
					"origin":     "reference",
					"url":        epURL,
					"checked_at": checkedAt,
				}
			}
			fields := Object{
				"or_slug": makeFact(res.st.slug),
			}
			if chosen.ThroughputP50 > 0 {
				fields["output_tps"] = makeFact(chosen.ThroughputP50)
			}
			if chosen.LatencyP50Sec > 0 {
				fields["first_token_seconds"] = makeFact(chosen.LatencyP50Sec)
			}
			if chosen.LatencyP90Sec > 0 {
				fields["latency_p90_seconds"] = makeFact(chosen.LatencyP90Sec)
			}
			if chosen.ThroughputP90 > 0 {
				fields["throughput_p90"] = makeFact(chosen.ThroughputP90)
			}
			if chosen.Uptime30m > 0 {
				fields["uptime_30m"] = makeFact(chosen.Uptime30m)
			}
			if chosen.Tag != "" {
				fields["provider_tag"] = makeFact(chosen.Tag)
			}
			if chosen.ProviderName != "" {
				fields["provider_name"] = makeFact(chosen.ProviderName)
			}

			profiles := Object{
				"performance:openrouter": Object{
					"provider_id": "openrouter",
					"scope":       "performance:openrouter",
					"conditions":  Object{},
					"fields":      fields,
				},
			}
			if _, changed, mErr := a.mergeModelCapabilities(target.ID, target.Data, profiles, false); mErr == nil && changed {
				modelsUpdated++
			}
		}
	}

	status := "ok"
	if authFailed {
		status = "auth_error"
	}
	return Object{
		"status":               status,
		"checked_at":           checkedAt,
		"slugs_planned":        len(plan),
		"slugs_queried":        slugsQueried,
		"slugs_with_telemetry": endpointsWithStats,
		"models_updated":       modelsUpdated,
		"errors":               errCount,
	}
}
