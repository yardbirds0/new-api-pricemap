package providers

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type OpenRouterProvider struct{}

func init() {
	collectors.Register(&OpenRouterProvider{})
}

func (p *OpenRouterProvider) ID() string   { return "openrouter" }
func (p *OpenRouterProvider) Name() string { return "OpenRouter" }

func (p *OpenRouterProvider) DefaultURLs() []string {
	return []string{"https://openrouter.ai/api/v1/models"}
}

func (p *OpenRouterProvider) AllowedHosts() []string {
	return []string{"openrouter.ai"}
}

type openRouterPricingOverride struct {
	MinPromptTokens  *int64   `json:"min_prompt_tokens"`
	UTCDays          []string `json:"utc_days"`
	UTCStart         *int     `json:"utc_start"`
	UTCEnd           *int     `json:"utc_end"`
	Prompt           string   `json:"prompt"`
	Completion       string   `json:"completion"`
	InputCacheRead   string   `json:"input_cache_read"`
	InputCacheWrite  string   `json:"input_cache_write"`
	InputCacheWrite1 string   `json:"input_cache_write_1h"`
}

type openRouterResponse struct {
	Data []struct {
		ID            string          `json:"id"`
		CanonicalSlug string          `json:"canonical_slug"`
		AliasTarget   json.RawMessage `json:"alias_target"`
		Name          string          `json:"name"`
		Created       int64           `json:"created"`
		Pricing       struct {
			Prompt           string                      `json:"prompt"`
			Completion       string                      `json:"completion"`
			InputCacheRead   string                      `json:"input_cache_read"`
			InputCacheWrite  string                      `json:"input_cache_write"`
			InputCacheWrite1 string                      `json:"input_cache_write_1h"`
			Request          string                      `json:"request"`
			Image            string                      `json:"image"`
			Overrides        []openRouterPricingOverride `json:"overrides"`
		} `json:"pricing"`
	} `json:"data"`
}

var openRouterMillion = big.NewRat(1_000_000, 1)

func hasOpenRouterAliasTarget(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return s != "" && s != "null" && s != `""` && s != "{}"
}

func shouldSkipOpenRouterID(id string, aliasTarget json.RawMessage) bool {
	if id == "" || hasOpenRouterAliasTarget(aliasTarget) {
		return true
	}
	// Floating aliases (~vendor/model-latest), virtual meta-routers (openrouter/*),
	// and modifier variants (:batch, :free, :nitro, :floor, :online, :extended, etc.)
	// are not standard interactive pay-as-you-go models.
	if strings.HasPrefix(id, "~") || strings.Contains(id, ":") {
		return true
	}
	if strings.HasPrefix(strings.ToLower(id), "openrouter/") {
		return true
	}
	return false
}

// parseOpenRouterPer1M converts an OpenRouter per-token decimal string into an exact
// USD-per-1M-tokens rational and clean plain decimal string (no scientific notation).
func parseOpenRouterPer1M(raw string) (rate *big.Rat, formatted string, ok bool, negative bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.Contains(s, "/") {
		return nil, "", false, false
	}
	r, valid := new(big.Rat).SetString(s)
	if !valid {
		return nil, "", false, false
	}
	if r.Sign() < 0 {
		return nil, "", false, true
	}
	scaled := new(big.Rat).Mul(r, openRouterMillion)
	out := scaled.FloatString(12)
	out = strings.TrimRight(strings.TrimRight(out, "0"), ".")
	if out == "" || out == "-0" {
		out = "0"
	}
	return scaled, out, true, false
}

type openRouterRateTier struct {
	inputRat      *big.Rat
	outputRat     *big.Rat
	cacheReadRat  *big.Rat
	cacheWriteRat *big.Rat
	input         string
	output        string
	cacheRead     string
	cacheWrite    string
}

func (t openRouterRateTier) key() string {
	return t.input + "|" + t.output + "|" + t.cacheRead + "|" + t.cacheWrite
}

func parseOpenRouterTier(prompt, completion, cacheRead, cacheWrite string) (openRouterRateTier, bool, bool) {
	var tier openRouterRateTier
	inRat, inStr, inOK, inNeg := parseOpenRouterPer1M(prompt)
	outRat, outStr, outOK, outNeg := parseOpenRouterPer1M(completion)
	if inNeg || outNeg {
		return tier, false, true
	}
	if !inOK && !outOK {
		return tier, false, false
	}
	if inOK {
		tier.inputRat = inRat
		tier.input = inStr
	}
	if outOK {
		tier.outputRat = outRat
		tier.output = outStr
	}
	if crRat, crStr, crOK, crNeg := parseOpenRouterPer1M(cacheRead); crOK && !crNeg && crRat.Sign() > 0 {
		tier.cacheReadRat = crRat
		tier.cacheRead = crStr
	}
	if cwRat, cwStr, cwOK, cwNeg := parseOpenRouterPer1M(cacheWrite); cwOK && !cwNeg && cwRat.Sign() > 0 {
		tier.cacheWriteRat = cwRat
		tier.cacheWrite = cwStr
	}
	return tier, true, false
}

func compareRatOpt(a, b *big.Rat) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	default:
		return a.Cmp(b)
	}
}

func classifyOpenRouterDayMode(days []string) (string, bool) {
	if len(days) == 0 {
		return "everyday", true
	}
	set := map[string]bool{}
	for _, d := range days {
		norm := strings.ToLower(strings.TrimSpace(d))
		if norm != "" {
			set[norm] = true
		}
	}
	if len(set) == 7 {
		return "everyday", true
	}
	if len(set) == 5 && set["monday"] && set["tuesday"] && set["wednesday"] && set["thursday"] && set["friday"] {
		return "workdays", true
	}
	if len(set) == 2 && set["saturday"] && set["sunday"] {
		return "weekends", true
	}
	return "", false
}

func formatOpenRouterUTCHHMM(v int, isEnd bool, start int) (string, bool) {
	if v < 0 || v > 2400 {
		return "", false
	}
	h, m := v/100, v%100
	if m >= 60 || h > 24 || (h == 24 && m > 0) {
		return "", false
	}
	if isEnd && v == 0 && start > 0 {
		return "24:00", true
	}
	return fmt.Sprintf("%02d:%02d", h, m), true
}

// extractOpenRouterTimeSchedule extracts clean two-tier peak/off-peak UTC schedules
// from OpenRouter pricing.overrides while leaving context-length tiers untouched.
func extractOpenRouterTimeSchedule(overrides []openRouterPricingOverride) (peak openRouterRateTier, offpeak openRouterRateTier, schedule map[string]any, ok bool) {
	type timedOverride struct {
		ov   openRouterPricingOverride
		tier openRouterRateTier
	}
	var timed []timedOverride
	for _, ov := range overrides {
		if ov.MinPromptTokens != nil {
			continue
		}
		if len(ov.UTCDays) == 0 && ov.UTCStart == nil && ov.UTCEnd == nil {
			continue
		}
		tier, valid, neg := parseOpenRouterTier(ov.Prompt, ov.Completion, ov.InputCacheRead, ov.InputCacheWrite)
		if !valid || neg {
			return peak, offpeak, nil, false
		}
		timed = append(timed, timedOverride{ov: ov, tier: tier})
	}
	if len(timed) < 2 {
		return peak, offpeak, nil, false
	}

	distinct := map[string]openRouterRateTier{}
	for _, entry := range timed {
		distinct[entry.tier.key()] = entry.tier
	}
	if len(distinct) != 2 {
		return peak, offpeak, nil, false
	}

	tiers := make([]openRouterRateTier, 0, 2)
	for _, t := range distinct {
		tiers = append(tiers, t)
	}
	// Ensure tiers[0] is the higher (peak) tier and tiers[1] is the lower (off-peak) tier.
	inCmp := compareRatOpt(tiers[0].inputRat, tiers[1].inputRat)
	outCmp := compareRatOpt(tiers[0].outputRat, tiers[1].outputRat)
	crCmp := compareRatOpt(tiers[0].cacheReadRat, tiers[1].cacheReadRat)
	if inCmp < 0 || (inCmp == 0 && outCmp < 0) || (inCmp == 0 && outCmp == 0 && crCmp < 0) {
		tiers[0], tiers[1] = tiers[1], tiers[0]
		inCmp, outCmp = -inCmp, -outCmp
	}
	if inCmp < 0 || outCmp < 0 {
		// Inverted rate tiers (one dimension higher, another lower) cannot be framed as a simple off-peak discount.
		return peak, offpeak, nil, false
	}
	peak, offpeak = tiers[0], tiers[1]
	peakKey := peak.key()

	dayMode := ""
	var windows []kit.TimeWindow
	for _, entry := range timed {
		if entry.tier.key() != peakKey {
			continue
		}
		dm, validDay := classifyOpenRouterDayMode(entry.ov.UTCDays)
		if !validDay {
			return peak, offpeak, nil, false
		}
		if dayMode == "" {
			dayMode = dm
		} else if dayMode != dm {
			return peak, offpeak, nil, false
		}
		startStr, endStr := "00:00", "24:00"
		if entry.ov.UTCStart != nil || entry.ov.UTCEnd != nil {
			if entry.ov.UTCStart == nil || entry.ov.UTCEnd == nil {
				return peak, offpeak, nil, false
			}
			var ok1, ok2 bool
			startStr, ok1 = formatOpenRouterUTCHHMM(*entry.ov.UTCStart, false, *entry.ov.UTCStart)
			endStr, ok2 = formatOpenRouterUTCHHMM(*entry.ov.UTCEnd, true, *entry.ov.UTCStart)
			if !ok1 || !ok2 || startStr == endStr {
				return peak, offpeak, nil, false
			}
		}
		windows = append(windows, kit.TimeWindow{Start: startStr, End: endStr})
	}
	normWins := kit.NormalizeTimeWindows(windows)
	if len(normWins) == 0 || dayMode == "" {
		return peak, offpeak, nil, false
	}

	previewComps := appendOpenRouterTierComponents(nil, peak, "")
	previewComps = appendOpenRouterTierComponents(previewComps, offpeak, "_offpeak")
	schedule = kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
		Timezone:          "UTC",
		PeakDayMode:       dayMode,
		PeakWindows:       normWins,
		DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(previewComps),
		SourceNote:        "OpenRouter pricing.overrides UTC schedule",
	})
	if schedule == nil {
		return peak, offpeak, nil, false
	}
	return peak, offpeak, schedule, true
}

// extractOpenRouterExtendedPricing preserves 1h cache write and long-context pricing tiers
// without polluting standard short-context components or blocking legacy ratio compilation.
func extractOpenRouterExtendedPricing(cacheWrite1h string, overrides []openRouterPricingOverride) map[string]any {
	ext := map[string]any{}
	if cw1Rat, cw1Str, ok, neg := parseOpenRouterPer1M(cacheWrite1h); ok && !neg && cw1Rat.Sign() > 0 {
		ext["cache_write_1h"] = map[string]any{
			"dimension": "cache_write_1h",
			"amount":    cw1Str,
			"unit_size": "1000000",
			"unit":      "token",
		}
	}

	var ctxTiers []map[string]any
	for _, ov := range overrides {
		if ov.MinPromptTokens == nil || *ov.MinPromptTokens <= 0 {
			continue
		}
		tier, valid, neg := parseOpenRouterTier(ov.Prompt, ov.Completion, ov.InputCacheRead, ov.InputCacheWrite)
		if !valid || neg {
			continue
		}
		row := map[string]any{
			"min_prompt_tokens": *ov.MinPromptTokens,
			"unit_size":         "1000000",
			"unit":              "token",
		}
		if tier.input != "" {
			row["input"] = tier.input
		}
		if tier.output != "" {
			row["output"] = tier.output
		}
		if tier.cacheRead != "" {
			row["cache_read"] = tier.cacheRead
		}
		if tier.cacheWrite != "" {
			row["cache_write"] = tier.cacheWrite
		}
		if cw1Rat, cw1Str, ok, neg := parseOpenRouterPer1M(ov.InputCacheWrite1); ok && !neg && cw1Rat.Sign() > 0 {
			row["cache_write_1h"] = cw1Str
		}
		ctxTiers = append(ctxTiers, row)
	}
	if len(ctxTiers) > 0 {
		sort.Slice(ctxTiers, func(i, j int) bool {
			return ctxTiers[i]["min_prompt_tokens"].(int64) < ctxTiers[j]["min_prompt_tokens"].(int64)
		})
		ext["context_tiers"] = ctxTiers
	}
	if len(ext) == 0 {
		return nil
	}
	return ext
}

func appendOpenRouterTierComponents(comps []collectors.ExtractedComponent, tier openRouterRateTier, suffix string) []collectors.ExtractedComponent {
	add := func(dim, amt string) {
		if amt == "" {
			return
		}
		comps = append(comps, collectors.ExtractedComponent{
			Dimension: dim + suffix,
			Amount:    amt,
			UnitSize:  "1000000",
			Unit:      "token",
		})
	}
	add("input", tier.input)
	add("cache_write", tier.cacheWrite)
	add("cache_read", tier.cacheRead)
	add("output", tier.output)
	return comps
}

func (p *OpenRouterProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var resp openRouterResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("invalid JSON response: %v", err))
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, item := range resp.Data {
		id := strings.TrimSpace(item.ID)
		if seen[id] || shouldSkipOpenRouterID(id, item.AliasTarget) {
			continue
		}

		baseTier, valid, neg := parseOpenRouterTier(
			item.Pricing.Prompt,
			item.Pricing.Completion,
			item.Pricing.InputCacheRead,
			item.Pricing.InputCacheWrite,
		)
		if !valid || neg {
			continue
		}
		inZero := baseTier.inputRat == nil || baseTier.inputRat.Sign() == 0
		outZero := baseTier.outputRat == nil || baseTier.outputRat.Sign() == 0
		if inZero && outZero {
			// Skip zero/zero free or non-token media models; unknown or non-token is not zero.
			continue
		}

		var comps []collectors.ExtractedComponent
		var schedule map[string]any
		if peak, offpeak, sched, hasSched := extractOpenRouterTimeSchedule(item.Pricing.Overrides); hasSched {
			// Inherit base cache_write if time overrides omit it.
			if peak.cacheWrite == "" && baseTier.cacheWrite != "" {
				peak.cacheWrite = baseTier.cacheWrite
				peak.cacheWriteRat = baseTier.cacheWriteRat
			}
			comps = appendOpenRouterTierComponents(comps, peak, "")
			comps = appendOpenRouterTierComponents(comps, offpeak, "_offpeak")
			schedule = sched
		} else {
			comps = appendOpenRouterTierComponents(comps, baseTier, "")
		}

		if len(comps) == 0 {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = id
		}
		releasedAt := kit.ExtractDateFromModelID(item.CanonicalSlug)
		if releasedAt == "" {
			releasedAt = kit.ExtractDateFromModelID(id)
		}
		if releasedAt == "" && item.Created > 1577836800 && item.Created < 2524608000 {
			releasedAt = time.Unix(item.Created, 0).UTC().Format("2006-01-02")
		}
		models = append(models, collectors.ExtractedModel{
			OfficialID:      id,
			DisplayName:     name,
			Currency:        "USD",
			ReleasedAt:      releasedAt,
			Schedule:        schedule,
			ExtendedPricing: extractOpenRouterExtendedPricing(item.Pricing.InputCacheWrite1, item.Pricing.Overrides),
			Components:      comps,
		})
	}

	return models, nil
}

// OpenRouterStandardEndpointQuote represents the standard global pay-as-you-go quote
// selected from OpenRouter's /api/v1/models/{author}/{slug}/endpoints response.
type OpenRouterStandardEndpointQuote struct {
	Tag             string
	ProviderName    string
	Components      []collectors.ExtractedComponent
	ExtendedPricing map[string]any
}

type openRouterEndpointsResponse struct {
	Data struct {
		ID        string `json:"id"`
		Endpoints []struct {
			Name         string `json:"name"`
			ProviderName string `json:"provider_name"`
			Tag          string `json:"tag"`
			Pricing      struct {
				Prompt           string `json:"prompt"`
				Completion       string `json:"completion"`
				InputCacheRead   string `json:"input_cache_read"`
				InputCacheWrite  string `json:"input_cache_write"`
				InputCacheWrite1 string `json:"input_cache_write_1h"`
			} `json:"pricing"`
		} `json:"endpoints"`
	} `json:"data"`
}

func isNonStandardOrRegionalOpenRouterTag(tag string) bool {
	low := strings.ToLower(strings.TrimSpace(tag))
	if low == "" {
		return true
	}
	// Split on '/' and ':' to inspect tier or regional modifiers accurately.
	segments := strings.FieldsFunc(low, func(r rune) bool {
		return r == '/' || r == ':'
	})
	for _, seg := range segments {
		switch seg {
		case "flex", "batch", "priority", "fast", "turbo", "free", "nitro", "floor", "extended", "online",
			"europe", "eu", "us", "asia", "in-region", "regional", "region":
			return true
		}
		if strings.HasPrefix(seg, "eu-") || strings.HasPrefix(seg, "us-") ||
			strings.HasPrefix(seg, "ap-") || strings.HasPrefix(seg, "me-") ||
			strings.HasPrefix(seg, "sa-") || strings.HasPrefix(seg, "europe-") ||
			strings.HasPrefix(seg, "asia-") || strings.HasPrefix(seg, "northamerica-") ||
			strings.HasPrefix(seg, "southamerica-") {
			return true
		}
	}
	return false
}

func openRouterEndpointPreferenceRank(modelID, tag string) int {
	mid := strings.ToLower(strings.TrimSpace(modelID))
	t := strings.ToLower(strings.TrimSpace(tag))
	switch {
	case strings.HasPrefix(mid, "google/"):
		switch t {
		case "google-ai-studio":
			return 0
		case "google-vertex/global":
			return 1
		case "google-vertex":
			// Bare google-vertex without /global can carry regional +10% surcharges.
			return 9
		default:
			return 5
		}
	case strings.HasPrefix(mid, "anthropic/"):
		switch t {
		case "anthropic":
			return 0
		case "google-vertex/global", "amazon-bedrock", "claude-on-aws", "azure/global":
			return 1
		case "google-vertex":
			return 9
		default:
			return 5
		}
	case strings.HasPrefix(mid, "openai/"):
		switch t {
		case "openai":
			return 0
		case "azure/global", "azure":
			return 1
		default:
			return 5
		}
	case strings.HasPrefix(mid, "x-ai/"):
		switch t {
		case "xai", "x-ai":
			return 0
		default:
			return 5
		}
	default:
		if strings.HasSuffix(t, "/global") {
			return 2
		}
		if t == "google-vertex" {
			return 9
		}
		return 5
	}
}

// ParseOpenRouterStandardEndpoint selects the standard global (non-regional, non-flex/priority/batch)
// endpoint quote from an OpenRouter /api/v1/models/{author}/{slug}/endpoints JSON response.
func ParseOpenRouterStandardEndpoint(modelID, body string) (*OpenRouterStandardEndpointQuote, bool) {
	var resp openRouterEndpointsResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, false
	}
	type candidate struct {
		rank  int
		tag   string
		prov  string
		tier  openRouterRateTier
		cw1h  string
		score *big.Rat
	}
	var cands []candidate
	for _, ep := range resp.Data.Endpoints {
		tag := strings.TrimSpace(ep.Tag)
		if isNonStandardOrRegionalOpenRouterTag(tag) {
			continue
		}
		tier, valid, neg := parseOpenRouterTier(
			ep.Pricing.Prompt,
			ep.Pricing.Completion,
			ep.Pricing.InputCacheRead,
			ep.Pricing.InputCacheWrite,
		)
		if !valid || neg {
			continue
		}
		inZero := tier.inputRat == nil || tier.inputRat.Sign() == 0
		outZero := tier.outputRat == nil || tier.outputRat.Sign() == 0
		if inZero && outZero {
			continue
		}
		rank := openRouterEndpointPreferenceRank(modelID, tag)
		if rank >= 9 {
			// Skip bare potentially-regional vertex tag when choosing a standard global baseline.
			continue
		}
		score := new(big.Rat)
		if tier.inputRat != nil {
			score.Add(score, tier.inputRat)
		}
		if tier.outputRat != nil {
			score.Add(score, tier.outputRat)
		}
		cands = append(cands, candidate{
			rank:  rank,
			tag:   tag,
			prov:  strings.TrimSpace(ep.ProviderName),
			tier:  tier,
			cw1h:  ep.Pricing.InputCacheWrite1,
			score: score,
		})
	}
	if len(cands) == 0 {
		return nil, false
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].rank != cands[j].rank {
			return cands[i].rank < cands[j].rank
		}
		if cmp := cands[i].score.Cmp(cands[j].score); cmp != 0 {
			return cmp < 0
		}
		return cands[i].tag < cands[j].tag
	})
	best := cands[0]
	comps := appendOpenRouterTierComponents(nil, best.tier, "")
	if len(comps) == 0 {
		return nil, false
	}
	return &OpenRouterStandardEndpointQuote{
		Tag:             best.tag,
		ProviderName:    best.prov,
		Components:      comps,
		ExtendedPricing: extractOpenRouterExtendedPricing(best.cw1h, nil),
	}, true
}
