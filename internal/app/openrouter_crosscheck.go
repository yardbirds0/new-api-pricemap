package app

import (
	"context"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"new-api-pricemap/internal/collectors/providers"
)

const openRouterAutoCacheTTL = 10 * time.Minute

type openRouterCrossCheckVendor struct {
	SourceID             string
	PublisherID          string
	OpenRouterPrefix     string
	NormalizeDotToHyphen bool
}

var openRouterClosedSourceVendors = []openRouterCrossCheckVendor{
	{SourceID: "openai", PublisherID: "openai", OpenRouterPrefix: "openai/"},
	{SourceID: "anthropic", PublisherID: "anthropic", OpenRouterPrefix: "anthropic/", NormalizeDotToHyphen: true},
	{SourceID: "google-gemini", PublisherID: "google-gemini", OpenRouterPrefix: "google/"},
	{SourceID: "xai", PublisherID: "xai", OpenRouterPrefix: "x-ai/"},
}

var reDigitDotDigit = regexp.MustCompile(`(\d)\.(\d)`)

func openRouterSupportedSourceIDs() []string {
	out := make([]string, 0, len(openRouterClosedSourceVendors))
	for _, v := range openRouterClosedSourceVendors {
		out = append(out, v.SourceID)
	}
	return out
}

func openRouterCrossCheckVendorBySource(sourceID string) (openRouterCrossCheckVendor, bool) {
	key := strings.ToLower(strings.TrimSpace(sourceID))
	for _, v := range openRouterClosedSourceVendors {
		if v.SourceID == key {
			return v, true
		}
	}
	return openRouterCrossCheckVendor{}, false
}

func isOpenWeightUnderClosedSourceVendor(sourceID, bareID string) bool {
	lower := strings.ToLower(strings.TrimSpace(bareID))
	switch sourceID {
	case "openai":
		return strings.HasPrefix(lower, "gpt-oss")
	case "google-gemini":
		return strings.HasPrefix(lower, "gemma")
	default:
		return false
	}
}

func openRouterNormalizedMatchKey(v openRouterCrossCheckVendor, bareID string) string {
	key := strings.ToLower(strings.TrimSpace(bareID))
	if !v.NormalizeDotToHyphen {
		return key
	}
	for {
		next := reDigitDotDigit.ReplaceAllString(key, "$1-$2")
		if next == key {
			return next
		}
		key = next
	}
}

func extractUSDPer1MComponents(price Object) (map[string]*big.Rat, bool) {
	if !strings.EqualFold(str(price, "currency"), "USD") {
		return nil, false
	}
	million := big.NewRat(1_000_000, 1)
	out := map[string]*big.Rat{}
	for _, raw := range array(price, "components") {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		c := Object(m)
		dim := str(c, "dimension")
		switch dim {
		case "input", "output", "cache_read", "cache_write":
		default:
			continue
		}
		unit := strings.ToLower(strings.TrimSpace(str(c, "unit")))
		if unit != "tokens" && unit != "token" {
			continue
		}
		amt, err := decimal(c["amount"])
		if err != nil {
			continue
		}
		unitSize, err := decimal(c["unit_size"])
		if err != nil || unitSize.Sign() <= 0 {
			continue
		}
		per1M := new(big.Rat).Mul(amt, new(big.Rat).Quo(million, unitSize))
		out[dim] = per1M
	}
	if _, hasIn := out["input"]; !hasIn {
		return nil, false
	}
	if _, hasOut := out["output"]; !hasOut {
		return nil, false
	}
	return out, true
}

func formatUSDPer1MMap(m map[string]*big.Rat) Object {
	if len(m) == 0 {
		return Object{}
	}
	out := Object{}
	for _, dim := range []string{"input", "output", "cache_read", "cache_write"} {
		if v, ok := m[dim]; ok && v != nil {
			out[dim] = amount(v)
		}
	}
	return out
}

func compareUSDPer1MMaps(official, openrouter map[string]*big.Rat) (bool, []Object) {
	tolerance := big.NewRat(1, 1000) // 0.1%
	hundred := big.NewRat(100, 1)
	diffs := []Object{}
	for _, dim := range []string{"input", "output", "cache_read", "cache_write"} {
		offVal, okOff := official[dim]
		orVal, okOR := openrouter[dim]
		if !okOff || !okOR {
			continue
		}
		delta := new(big.Rat).Sub(orVal, offVal)
		if delta.Sign() == 0 {
			continue
		}
		absDelta := new(big.Rat).Abs(delta)
		if offVal.Sign() == 0 {
			diffs = append(diffs, Object{
				"dimension":          dim,
				"official_usd_per_1m":   amount(offVal),
				"openrouter_usd_per_1m": amount(orVal),
				"delta_usd_per_1m":      amount(delta),
				"delta_pct":             "inf",
			})
			continue
		}
		rel := new(big.Rat).Quo(absDelta, new(big.Rat).Abs(offVal))
		if rel.Cmp(tolerance) > 0 {
			pct := new(big.Rat).Mul(new(big.Rat).Quo(delta, offVal), hundred)
			diffs = append(diffs, Object{
				"dimension":             dim,
				"official_usd_per_1m":   amount(offVal),
				"openrouter_usd_per_1m": amount(orVal),
				"delta_usd_per_1m":      amount(delta),
				"delta_pct":             pct.FloatString(2),
			})
		}
	}
	return len(diffs) == 0, diffs
}

type openRouterCandidate struct {
	Model      Resource
	Price      Resource
	BareID     string
	RatesUSD1M map[string]*big.Rat
}

type officialCandidate struct {
	Model      Resource
	Price      Resource
	HasPrice   bool
	RatesUSD1M map[string]*big.Rat
}

func selectPreferredPrice(existing Resource, hasExisting bool, candidate Resource) Resource {
	if !hasExisting {
		return candidate
	}
	exCond := len(object(existing.Data, "conditions"))
	candCond := len(object(candidate.Data, "conditions"))
	if exCond > 0 && candCond == 0 {
		return candidate
	}
	if exCond == 0 && candCond > 0 {
		return existing
	}
	exStale := boolean(existing.Data, "stale")
	candStale := boolean(candidate.Data, "stale")
	if exStale && !candStale {
		return candidate
	}
	if !exStale && candStale {
		return existing
	}
	if str(candidate.Data, "observed_at") > str(existing.Data, "observed_at") {
		return candidate
	}
	return existing
}

func (a *App) collectOpenRouterCandidates(vendor openRouterCrossCheckVendor, includeStale bool) ([]openRouterCandidate, int, error) {
	models, err := a.store.List("models")
	if err != nil {
		return nil, 0, err
	}
	prices, err := a.store.List("prices")
	if err != nil {
		return nil, 0, err
	}
	modelByID := make(map[string]Resource, len(models))
	for _, m := range models {
		modelByID[m.ID] = m
	}

	bestByModel := map[string]Resource{}
	totalORPrices := 0
	for _, p := range prices {
		if str(p.Data, "source_id") != "openrouter" {
			continue
		}
		if str(p.Data, "origin") == "openrouter_fallback" {
			continue
		}
		if !includeStale && boolean(p.Data, "stale") {
			continue
		}
		totalORPrices++
		mid := str(p.Data, "model_id")
		prev, ok := bestByModel[mid]
		bestByModel[mid] = selectPreferredPrice(prev, ok, p)
	}

	out := []openRouterCandidate{}
	prefix := strings.ToLower(vendor.OpenRouterPrefix)
	for mid, price := range bestByModel {
		model, ok := modelByID[mid]
		if !ok || str(model.Data, "source_id") != "openrouter" {
			continue
		}
		oid := strings.TrimSpace(str(model.Data, "official_id"))
		if !strings.HasPrefix(strings.ToLower(oid), prefix) {
			continue
		}
		bareID := oid[len(vendor.OpenRouterPrefix):]
		if bareID == "" || strings.Contains(bareID, ":") || isOpenWeightUnderClosedSourceVendor(vendor.SourceID, bareID) {
			continue
		}
		rates, ok := extractUSDPer1MComponents(price.Data)
		if !ok {
			continue
		}
		out = append(out, openRouterCandidate{
			Model:      model,
			Price:      price,
			BareID:     bareID,
			RatesUSD1M: rates,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].BareID) < strings.ToLower(out[j].BareID)
	})
	return out, totalORPrices, nil
}

func (a *App) collectOfficialCandidates(vendor openRouterCrossCheckVendor, includeLegacy, includeStale, includeWithoutPrice bool) ([]officialCandidate, error) {
	models, err := a.store.List("models")
	if err != nil {
		return nil, err
	}
	prices, err := a.store.List("prices")
	if err != nil {
		return nil, err
	}
	bestPriceByModel := map[string]Resource{}
	for _, p := range prices {
		if str(p.Data, "source_id") != vendor.SourceID {
			continue
		}
		if str(p.Data, "basis") != "official" {
			continue
		}
		if !includeStale && boolean(p.Data, "stale") {
			continue
		}
		mid := str(p.Data, "model_id")
		prev, ok := bestPriceByModel[mid]
		bestPriceByModel[mid] = selectPreferredPrice(prev, ok, p)
	}

	out := []officialCandidate{}
	for _, m := range models {
		if str(m.Data, "source_id") != vendor.SourceID {
			continue
		}
		if str(m.Data, "basis") == "channel" {
			continue
		}
		if !includeLegacy && (boolean(m.Data, "legacy") || str(m.Data, "status") == "legacy") {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid == "" || isOpenWeightUnderClosedSourceVendor(vendor.SourceID, oid) {
			continue
		}
		price, hasPrice := bestPriceByModel[m.ID]
		var rates map[string]*big.Rat
		if hasPrice {
			r, ok := extractUSDPer1MComponents(price.Data)
			if ok {
				rates = r
			} else {
				hasPrice = false
			}
		}
		if !hasPrice && !includeWithoutPrice {
			continue
		}
		out = append(out, officialCandidate{
			Model:      m,
			Price:      price,
			HasPrice:   hasPrice,
			RatesUSD1M: rates,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(str(out[i].Model.Data, "official_id")) < strings.ToLower(str(out[j].Model.Data, "official_id"))
	})
	return out, nil
}

type matchedVendorPair struct {
	Official   officialCandidate
	OpenRouter openRouterCandidate
	MatchMode  string
}

func matchVendorWithOpenRouter(vendor openRouterCrossCheckVendor, officials []officialCandidate, openrouters []openRouterCandidate) ([]matchedVendorPair, []officialCandidate, []openRouterCandidate) {
	orByExact := map[string][]int{}
	orByNorm := map[string][]int{}
	for i, c := range openrouters {
		exact := strings.ToLower(strings.TrimSpace(c.BareID))
		orByExact[exact] = append(orByExact[exact], i)
		if vendor.NormalizeDotToHyphen {
			norm := openRouterNormalizedMatchKey(vendor, c.BareID)
			orByNorm[norm] = append(orByNorm[norm], i)
		}
	}

	usedOR := make([]bool, len(openrouters))
	usedOff := make([]bool, len(officials))
	matched := []matchedVendorPair{}

	// Pass 1: exact lowercase ID matches first.
	for i, off := range officials {
		exact := strings.ToLower(strings.TrimSpace(str(off.Model.Data, "official_id")))
		idxs := orByExact[exact]
		if len(idxs) == 1 && !usedOR[idxs[0]] {
			usedOff[i] = true
			usedOR[idxs[0]] = true
			matched = append(matched, matchedVendorPair{
				Official:   off,
				OpenRouter: openrouters[idxs[0]],
				MatchMode:  "exact",
			})
		}
	}

	// Pass 2: Anthropic dot-to-hyphen normalization when unambiguous.
	if vendor.NormalizeDotToHyphen {
		offByNorm := map[string][]int{}
		for i, off := range officials {
			if usedOff[i] {
				continue
			}
			norm := openRouterNormalizedMatchKey(vendor, str(off.Model.Data, "official_id"))
			offByNorm[norm] = append(offByNorm[norm], i)
		}
		for norm, offIdxs := range offByNorm {
			if len(offIdxs) != 1 {
				continue
			}
			orIdxs := []int{}
			for _, j := range orByNorm[norm] {
				if !usedOR[j] {
					orIdxs = append(orIdxs, j)
				}
			}
			if len(orIdxs) != 1 {
				continue
			}
			i, j := offIdxs[0], orIdxs[0]
			usedOff[i] = true
			usedOR[j] = true
			matched = append(matched, matchedVendorPair{
				Official:   officials[i],
				OpenRouter: openrouters[j],
				MatchMode:  "dot_hyphen_normalized",
			})
		}
	}

	sort.Slice(matched, func(i, j int) bool {
		return strings.ToLower(str(matched[i].Official.Model.Data, "official_id")) < strings.ToLower(str(matched[j].Official.Model.Data, "official_id"))
	})

	officialOnly := []officialCandidate{}
	for i, off := range officials {
		if !usedOff[i] {
			officialOnly = append(officialOnly, off)
		}
	}
	orOnly := []openRouterCandidate{}
	for j, cand := range openrouters {
		if !usedOR[j] {
			orOnly = append(orOnly, cand)
		}
	}
	return matched, officialOnly, orOnly
}

func (a *App) openRouterCrossCheck(sourceFilter string, includeLegacy, includeStale bool) (Object, error) {
	vendors := openRouterClosedSourceVendors
	if strings.TrimSpace(sourceFilter) != "" {
		v, ok := openRouterCrossCheckVendorBySource(sourceFilter)
		if !ok {
			return nil, bad(fmt.Sprintf("OpenRouter 交叉校验仅支持海外闭源主力厂商：%s", strings.Join(openRouterSupportedSourceIDs(), " / ")))
		}
		vendors = []openRouterCrossCheckVendor{v}
	}

	totalMatched, totalDrift, totalOffOnly, totalOROnly := 0, 0, 0, 0
	totalORLoaded := 0
	sourceReports := make([]Object, 0, len(vendors))

	for idx, v := range vendors {
		orCands, orLoaded, err := a.collectOpenRouterCandidates(v, includeStale)
		if err != nil {
			return nil, err
		}
		if idx == 0 {
			totalORLoaded = orLoaded
		}
		offCands, err := a.collectOfficialCandidates(v, includeLegacy, includeStale, false)
		if err != nil {
			return nil, err
		}
		// Always collect ALL known local models (including legacy archive & previously adopted discoveries)
		// so retired historical models on OpenRouter are never misclassified as "new models".
		knownAllKeys := a.collectAllKnownKeysForVendor(v)
		matched, offOnly, rawOROnly := matchVendorWithOpenRouter(v, offCands, orCands)
		orOnly := make([]openRouterCandidate, 0, len(rawOROnly))
		for _, cand := range rawOROnly {
			exact := strings.ToLower(strings.TrimSpace(cand.BareID))
			norm := openRouterNormalizedMatchKey(v, cand.BareID)
			if knownAllKeys[exact] || knownAllKeys[norm] {
				continue
			}
			orOnly = append(orOnly, cand)
		}

		vMatched, vDrift := 0, 0
		items := make([]Object, 0, len(matched)+len(offOnly)+len(orOnly))
		for _, pair := range matched {
			ok, diffs := compareUSDPer1MMaps(pair.Official.RatesUSD1M, pair.OpenRouter.RatesUSD1M)
			status := "matched"
			if ok {
				vMatched++
			} else {
				status = "drift"
				vDrift++
			}
			item := Object{
				"status":                status,
				"match_mode":            pair.MatchMode,
				"official_model_id":     pair.Official.Model.ID,
				"official_id":           str(pair.Official.Model.Data, "official_id"),
				"official_price_id":     pair.Official.Price.ID,
				"openrouter_model_id":   str(pair.OpenRouter.Model.Data, "official_id"),
				"openrouter_price_id":   pair.OpenRouter.Price.ID,
				"official_usd_per_1m":   formatUSDPer1MMap(pair.Official.RatesUSD1M),
				"openrouter_usd_per_1m": formatUSDPer1MMap(pair.OpenRouter.RatesUSD1M),
			}
			if len(diffs) > 0 {
				item["diffs"] = diffs
			}
			items = append(items, item)
		}
		for _, off := range offOnly {
			items = append(items, Object{
				"status":              "official_only",
				"official_model_id":   off.Model.ID,
				"official_id":         str(off.Model.Data, "official_id"),
				"official_price_id":   off.Price.ID,
				"official_usd_per_1m": formatUSDPer1MMap(off.RatesUSD1M),
			})
		}
		for _, cand := range orOnly {
			items = append(items, Object{
				"status":                "openrouter_only",
				"openrouter_model_id":   str(cand.Model.Data, "official_id"),
				"openrouter_bare_id":    cand.BareID,
				"openrouter_price_id":   cand.Price.ID,
				"released_at":           str(cand.Model.Data, "released_at"),
				"openrouter_usd_per_1m": formatUSDPer1MMap(cand.RatesUSD1M),
			})
		}

		totalMatched += vMatched
		totalDrift += vDrift
		totalOffOnly += len(offOnly)
		totalOROnly += len(orOnly)

		sourceReports = append(sourceReports, Object{
			"source_id":         v.SourceID,
			"publisher_id":      v.PublisherID,
			"openrouter_prefix": v.OpenRouterPrefix,
			"summary": Object{
				"matched":         vMatched,
				"drift":           vDrift,
				"official_only":   len(offOnly),
				"openrouter_only": len(orOnly),
			},
			"items": items,
		})
	}

	return Object{
		"checked_at":               now(),
		"supported_sources":        openRouterSupportedSourceIDs(),
		"openrouter_prices_loaded": totalORLoaded,
		"summary": Object{
			"matched":         totalMatched,
			"drift":           totalDrift,
			"official_only":   totalOffOnly,
			"openrouter_only": totalOROnly,
		},
		"sources": sourceReports,
	}, nil
}

func (a *App) buildOpenRouterFallbackPreview(sourceID string) Object {
	v, ok := openRouterCrossCheckVendorBySource(sourceID)
	if !ok {
		return nil
	}
	orCands, orLoaded, err := a.collectOpenRouterCandidates(v, false)
	if err != nil {
		return Object{
			"supported": true,
			"available": false,
			"error":     err.Error(),
		}
	}
	offCands, err := a.collectOfficialCandidates(v, true, true, true)
	if err != nil {
		return Object{
			"supported": true,
			"available": false,
			"error":     err.Error(),
		}
	}
	matched, _, orOnly := matchVendorWithOpenRouter(v, offCands, orCands)
	sample := make([]string, 0, 5)
	for _, pair := range matched {
		if len(sample) >= 5 {
			break
		}
		sample = append(sample, str(pair.Official.Model.Data, "official_id"))
	}
	return Object{
		"supported":                true,
		"available":                len(matched) > 0,
		"source_id":                sourceID,
		"openrouter_prices_loaded": orLoaded,
		"matched_models":           len(matched),
		"openrouter_only_models":   len(orOnly),
		"sample_models":            sample,
		"fallback_basis":           "channel",
		"suggested_action":         fmt.Sprintf("POST /api/v1/sources/%s/openrouter-fallback", sourceID),
		"note":                     "官网抓取失败时可调用 OpenRouter 渠道兜底；兜底价目严格标记为 basis=channel 与 provider_id=openrouter，不会伪造或覆盖 official 官方价",
	}
}

func (a *App) applyOpenRouterFallback(ctx context.Context, sourceID string, spec Object) (Object, error) {
	v, ok := openRouterCrossCheckVendorBySource(sourceID)
	if !ok {
		return nil, bad(fmt.Sprintf("仅支持海外闭源主力厂商（%s）使用 OpenRouter 渠道兜底；国产及开源模型请继续使用原厂采集", strings.Join(openRouterSupportedSourceIDs(), " / ")))
	}
	if _, err := a.store.Get("sources", sourceID); err != nil {
		return nil, err
	}

	refreshedOpenRouter := false
	if boolean(spec, "refresh_openrouter") {
		if _, err := a.refreshSource(ctx, "", "openrouter"); err != nil {
			return nil, fmt.Errorf("刷新 OpenRouter 渠道价源失败：%w", err)
		}
		refreshedOpenRouter = true
	}

	includeStaleOfficial := true
	if _, exists := spec["include_stale_official"]; exists {
		includeStaleOfficial = boolean(spec, "include_stale_official")
	}
	includeLegacy := boolean(spec, "include_legacy")
	applyChanges := boolean(spec, "apply")

	orCands, orLoaded, err := a.collectOpenRouterCandidates(v, false)
	if err != nil {
		return nil, err
	}
	if len(orCands) == 0 {
		return nil, bad("本地暂无可用的 OpenRouter 渠道价格，请先刷新 openrouter 价格源或在请求中传入 refresh_openrouter=true")
	}
	offCands, err := a.collectOfficialCandidates(v, includeLegacy, includeStaleOfficial, true)
	if err != nil {
		return nil, err
	}
	matched, offOnly, orOnly := matchVendorWithOpenRouter(v, offCands, orCands)

	items := make([]Object, 0, len(matched))
	appliedCount := 0
	skippedLocked := 0
	observedAt := now()

	for _, pair := range matched {
		orCurrency := str(pair.OpenRouter.Price.Data, "currency")
		if orCurrency == "" {
			orCurrency = "USD"
		}
		pid := hash(Object{
			"source":       "openrouter",
			"model":        pair.Official.Model.ID,
			"basis":        "channel",
			"currency":     orCurrency,
			"fallback_for": sourceID,
		})
		item := Object{
			"official_model_id":     pair.Official.Model.ID,
			"official_id":           str(pair.Official.Model.Data, "official_id"),
			"openrouter_model_id":   str(pair.OpenRouter.Model.Data, "official_id"),
			"openrouter_price_id":   pair.OpenRouter.Price.ID,
			"fallback_price_id":     pid,
			"match_mode":            pair.MatchMode,
			"basis":                 "channel",
			"provider_id":           "openrouter",
			"openrouter_usd_per_1m": formatUSDPer1MMap(pair.OpenRouter.RatesUSD1M),
		}
		if pair.Official.HasPrice {
			item["official_price_id"] = pair.Official.Price.ID
			item["official_stale"] = boolean(pair.Official.Price.Data, "stale")
			item["official_usd_per_1m"] = formatUSDPer1MMap(pair.Official.RatesUSD1M)
			_, diffs := compareUSDPer1MMaps(pair.Official.RatesUSD1M, pair.OpenRouter.RatesUSD1M)
			if len(diffs) > 0 {
				item["diffs"] = diffs
			}
		}

		if applyChanges {
			clonedOR := clone(pair.OpenRouter.Price.Data)
			fallbackPrice := Object{
				"model_id":            pair.Official.Model.ID,
				"provider_id":         "openrouter",
				"source_id":           "openrouter",
				"currency":            orCurrency,
				"basis":               "channel",
				"components":          clonedOR["components"],
				"evidence_ids":        clonedOR["evidence_ids"],
				"origin":              "openrouter_fallback",
				"status":              "channel_fallback",
				"fallback_for_source": sourceID,
				"openrouter_model_id": str(pair.OpenRouter.Model.Data, "official_id"),
				"openrouter_price_id": pair.OpenRouter.Price.ID,
				"observed_at":         observedAt,
				"stale":               false,
			}
			if s := object(clonedOR, "schedule"); len(s) > 0 {
				fallbackPrice["schedule"] = s
			}
			if ep := object(clonedOR, "extended_pricing"); len(ep) > 0 {
				fallbackPrice["extended_pricing"] = ep
			}
			if err := validatePrice(fallbackPrice); err != nil {
				return nil, err
			}
			if existing, err := a.store.Get("prices", pid); err == nil {
				if boolean(existing.Data, "locked") {
					skippedLocked++
					item["action"] = "skipped_locked"
					items = append(items, item)
					continue
				}
				if _, err := a.store.Put("prices", pid, fallbackPrice, existing.Version); err != nil {
					return nil, err
				}
				item["action"] = "updated"
			} else {
				if _, err := a.store.Put("prices", pid, fallbackPrice, 0); err != nil {
					return nil, err
				}
				item["action"] = "created"
			}
			appliedCount++
		} else {
			item["action"] = "preview"
		}
		items = append(items, item)
	}

	orOnlyList := make([]Object, 0, len(orOnly))
	for _, cand := range orOnly {
		orOnlyList = append(orOnlyList, Object{
			"openrouter_model_id":   str(cand.Model.Data, "official_id"),
			"openrouter_bare_id":    cand.BareID,
			"openrouter_price_id":   cand.Price.ID,
			"openrouter_usd_per_1m": formatUSDPer1MMap(cand.RatesUSD1M),
		})
	}

	if applyChanges && !boolean(spec, "_skip_source_update") && len(matched) > 0 && (appliedCount > 0 || skippedLocked > 0) {
		if srcRes, gErr := a.store.Get("sources", sourceID); gErr == nil {
			sample := make([]string, 0, 5)
			for _, pair := range matched {
				if len(sample) >= 5 {
					break
				}
				sample = append(sample, str(pair.Official.Model.Data, "official_id"))
			}
			nextSrc := clone(srcRes.Data)
			nextSrc["openrouter_fallback"] = Object{
				"supported":                true,
				"available":                true,
				"active":                   true,
				"auto_applied":             false,
				"applied_at":               observedAt,
				"source_id":                sourceID,
				"fallback_basis":           "channel",
				"provider_id":              "openrouter",
				"openrouter_prices_loaded": orLoaded,
				"matched_models":           len(matched),
				"applied_count":            appliedCount,
				"skipped_locked_count":     skippedLocked,
				"openrouter_only_models":   len(orOnly),
				"sample_models":            sample,
				"note":                     "已启用 OpenRouter 渠道兜底价目（严格标记为 basis=channel / provider_id=openrouter，不会覆盖 official 官方价）",
			}
			_, _ = a.store.Put("sources", sourceID, nextSrc, srcRes.Version)
		}
	}

	return Object{
		"source_id":                sourceID,
		"apply":                    applyChanges,
		"refreshed_openrouter":     refreshedOpenRouter,
		"basis":                    "channel",
		"provider_id":              "openrouter",
		"openrouter_prices_loaded": orLoaded,
		"matched_count":            len(matched),
		"applied_count":            appliedCount,
		"skipped_locked_count":     skippedLocked,
		"official_unmatched_count": len(offOnly),
		"openrouter_only_count":    len(orOnly),
		"items":                    items,
		"openrouter_only_models":   orOnlyList,
		"note":                     "兜底价目严格标记为 basis=channel（provider_id=openrouter），不会覆盖或伪造 official 官方基准价",
	}, nil
}

func isLoopbackURLList(urls []string) bool {
	if len(urls) == 0 {
		return false
	}
	for _, raw := range urls {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil {
			return false
		}
		host := strings.ToLower(strings.TrimSpace(u.Hostname()))
		if host == "localhost" {
			continue
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return false
		}
	}
	return true
}

func (a *App) ensureFreshOpenRouterPrices(ctx context.Context, job string, callerURLs []string, maxAge time.Duration) (refreshed bool, reused bool, err error) {
	orSrc, getErr := a.store.Get("sources", "openrouter")
	if getErr != nil || !boolean(orSrc.Data, "enabled") {
		return false, false, nil
	}
	orURLs := sourceURLsForRole(orSrc, "pricing")
	if len(orURLs) == 0 {
		return false, false, nil
	}

	// Check if local OpenRouter prices already exist and were refreshed recently.
	existingOR, totalLoaded, listErr := a.collectOpenRouterCandidates(openRouterClosedSourceVendors[0], false)
	_ = existingOR
	hasFreshLocal := listErr == nil && totalLoaded > 0
	if hasFreshLocal {
		if tsRaw := str(orSrc.Data, "last_success_at"); tsRaw != "" {
			if ts, parseErr := time.Parse(time.RFC3339Nano, tsRaw); parseErr == nil && time.Since(ts) <= maxAge {
				return false, true, nil
			}
		}
	}

	// Avoid unexpected live internet fetches during isolated loopback-only tests.
	if isLoopbackURLList(callerURLs) && !isLoopbackURLList(orURLs) {
		return false, hasFreshLocal, nil
	}

	orCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if _, rErr := a.refreshSource(orCtx, job, "openrouter"); rErr != nil {
		return false, hasFreshLocal, rErr
	}
	return true, false, nil
}

func (a *App) summarizeOpenRouterCrossCheckForSource(sourceID string, cacheReused, cacheRefreshed bool, refreshErr error) (Object, error) {
	report, err := a.openRouterCrossCheck(sourceID, false, false)
	if err != nil {
		return nil, err
	}
	sourcesArr := array(report, "sources")
	if len(sourcesArr) == 0 {
		return nil, nil
	}
	srcRep, ok := sourcesArr[0].(Object)
	if !ok {
		if m, ok2 := sourcesArr[0].(map[string]any); ok2 {
			srcRep = Object(m)
		}
	}
	if len(srcRep) == 0 {
		return nil, nil
	}
	sum := object(srcRep, "summary")
	driftItems := []Object{}
	orOnlyItems := []Object{}
	for _, raw := range array(srcRep, "items") {
		m, ok := raw.(map[string]any)
		if !ok {
			if o, ok2 := raw.(Object); ok2 {
				m = map[string]any(o)
			} else {
				continue
			}
		}
		item := Object(m)
		switch str(item, "status") {
		case "drift":
			if len(driftItems) < 30 {
				driftItems = append(driftItems, item)
			}
		case "openrouter_only":
			if len(orOnlyItems) < 30 {
				orOnlyItems = append(orOnlyItems, item)
			}
		}
	}
	out := Object{
		"checked_at":               str(report, "checked_at"),
		"openrouter_prices_loaded": integer(report, "openrouter_prices_loaded"),
		"openrouter_cache_reused":  cacheReused,
		"openrouter_refreshed":     cacheRefreshed,
		"matched":                  integer(sum, "matched"),
		"drift":                    integer(sum, "drift"),
		"official_only":            integer(sum, "official_only"),
		"openrouter_only":          integer(sum, "openrouter_only"),
		"drift_items":              driftItems,
		"openrouter_only_items":    orOnlyItems,
	}
	if refreshErr != nil {
		out["openrouter_refresh_error"] = refreshErr.Error()
	}
	return out, nil
}

func (a *App) autoHandleOpenRouterOnSourceRefresh(
	ctx context.Context,
	job string,
	sourceID string,
	callerURLs []string,
	normalized int,
	errList []string,
	checkedAt string,
) (crossCheck Object, fallback Object) {
	if _, supported := openRouterCrossCheckVendorBySource(sourceID); !supported {
		return nil, nil
	}

	// Official scrape succeeded: run automatic OpenRouter cross-check (reusing fresh cache).
	if normalized > 0 {
		refreshed, reused, orErr := a.ensureFreshOpenRouterPrices(ctx, job, callerURLs, openRouterAutoCacheTTL)
		summary, sumErr := a.summarizeOpenRouterCrossCheckForSource(sourceID, reused, refreshed, orErr)
		if sumErr != nil {
			return Object{
				"checked_at": checkedAt,
				"error":      sumErr.Error(),
			}, nil
		}
		if summary != nil && integer(summary, "drift") > 0 {
			driftedORIDs := []string{}
			for _, raw := range array(summary, "drift_items") {
				if o, ok := raw.(Object); ok {
					if orID := str(o, "openrouter_model_id"); orID != "" {
						driftedORIDs = append(driftedORIDs, orID)
					}
				} else if m, ok := raw.(map[string]any); ok {
					if orID := str(Object(m), "openrouter_model_id"); orID != "" {
						driftedORIDs = append(driftedORIDs, orID)
					}
				}
			}
			if len(driftedORIDs) > 0 {
				if orSrc, gErr := a.store.Get("sources", "openrouter"); gErr == nil {
					orURL := ""
					if uList := sourceURLsForRole(orSrc, "pricing"); len(uList) > 0 {
						orURL = uList[0]
					}
					if a.reconcileOpenRouterStandardEndpoints(ctx, orSrc, orURL, driftedORIDs) > 0 {
						if refreshedSum, rErr := a.summarizeOpenRouterCrossCheckForSource(sourceID, reused, refreshed, orErr); rErr == nil && refreshedSum != nil {
							summary = refreshedSum
						}
					}
				}
			}
		}
		if summary != nil {
			_, _ = a.store.Event(job, "source.openrouter_crosscheck.completed", Object{
				"source_id":                sourceID,
				"matched":                  summary["matched"],
				"drift":                    summary["drift"],
				"official_only":            summary["official_only"],
				"openrouter_only":          summary["openrouter_only"],
				"openrouter_cache_reused":  reused,
				"openrouter_refreshed":     refreshed,
			})
		}
		return summary, nil
	}

	// Official scrape failed: automatically apply OpenRouter channel fallback (strictly basis=channel).
	if len(errList) > 0 {
		refreshed, reused, orErr := a.ensureFreshOpenRouterPrices(ctx, job, callerURLs, openRouterAutoCacheTTL)
		appliedRes, fbErr := a.applyOpenRouterFallback(ctx, sourceID, Object{
			"apply":                  true,
			"include_stale_official": true,
			"_skip_source_update":    true,
		})
		if fbErr != nil {
			preview := a.buildOpenRouterFallbackPreview(sourceID)
			if preview == nil {
				preview = Object{"supported": true, "available": false, "source_id": sourceID}
			}
			preview["active"] = false
			preview["auto_applied"] = false
			preview["error"] = fbErr.Error()
			if orErr != nil {
				preview["openrouter_refresh_error"] = orErr.Error()
			}
			return nil, preview
		}
		sample := []string{}
		for _, raw := range array(appliedRes, "items") {
			if len(sample) >= 5 {
				break
			}
			if m, ok := raw.(map[string]any); ok {
				if oid := str(Object(m), "official_id"); oid != "" {
					sample = append(sample, oid)
				}
			} else if o, ok := raw.(Object); ok {
				if oid := str(o, "official_id"); oid != "" {
					sample = append(sample, oid)
				}
			}
		}
		matchedCount := int(integer(appliedRes, "matched_count"))
		appliedCount := int(integer(appliedRes, "applied_count"))
		active := matchedCount > 0 && (appliedCount > 0 || int(integer(appliedRes, "skipped_locked_count")) > 0)
		fbSummary := Object{
			"supported":                true,
			"available":                matchedCount > 0,
			"active":                   active,
			"auto_applied":             true,
			"applied_at":               checkedAt,
			"source_id":                sourceID,
			"fallback_basis":           "channel",
			"provider_id":              "openrouter",
			"openrouter_prices_loaded": integer(appliedRes, "openrouter_prices_loaded"),
			"openrouter_cache_reused":  reused,
			"openrouter_refreshed":     refreshed,
			"matched_models":           matchedCount,
			"applied_count":            appliedCount,
			"skipped_locked_count":     integer(appliedRes, "skipped_locked_count"),
			"openrouter_only_models":   integer(appliedRes, "openrouter_only_count"),
			"sample_models":            sample,
			"suggested_action":         fmt.Sprintf("POST /api/v1/sources/%s/openrouter-fallback", sourceID),
			"note":                     "官网抓取失败，已自动从 OpenRouter 同步渠道兜底价目（严格标记为 basis=channel / provider_id=openrouter，未覆盖 official 官方价）",
		}
		if orErr != nil {
			fbSummary["openrouter_refresh_error"] = orErr.Error()
		}
		if active {
			_, _ = a.store.Event(job, "source.openrouter_fallback.applied", fbSummary)
		}
		return nil, fbSummary
	}

	return nil, nil
}

func (a *App) collectAllKnownKeysForVendor(v openRouterCrossCheckVendor) map[string]bool {
	keys := map[string]bool{}
	models, err := a.store.List("models")
	if err != nil {
		return keys
	}
	for _, m := range models {
		src := str(m.Data, "source_id")
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		origin := str(m.Data, "origin")
		if src != v.SourceID && !(pub == v.PublisherID && origin == "openrouter_discovered") {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid == "" {
			continue
		}
		keys[strings.ToLower(oid)] = true
		if v.NormalizeDotToHyphen {
			keys[openRouterNormalizedMatchKey(v, oid)] = true
		}
	}
	return keys
}

func openRouterDriftDecisionID(sourceID, officialID string) string {
	return "or-drift:" + hash(Object{"source_id": strings.ToLower(sourceID), "official_id": strings.ToLower(strings.TrimSpace(officialID))})[:16]
}

func openRouterNewModelDecisionID(sourceID, bareID string) string {
	return "or-new:" + hash(Object{"source_id": strings.ToLower(sourceID), "bare_id": strings.ToLower(strings.TrimSpace(bareID))})[:16]
}

func openRouterDriftFingerprint(officialRates, orRates Object) string {
	return hash(Object{"official": officialRates, "openrouter": orRates})[:16]
}

func (a *App) getOpenRouterConflicts(sourceFilter string, includeResolved bool) (Object, error) {
	report, err := a.openRouterCrossCheck(sourceFilter, false, false)
	if err != nil {
		return nil, err
	}
	decisions, err := a.store.List("decisions")
	if err != nil {
		return nil, err
	}
	decByID := make(map[string]Resource, len(decisions))
	for _, d := range decisions {
		decByID[d.ID] = d
	}

	sourcesList, err := a.store.List("sources")
	if err != nil {
		return nil, err
	}
	srcByID := make(map[string]Resource, len(sourcesList))
	for _, s := range sourcesList {
		srcByID[s.ID] = s
	}

	conflicts := []Object{}
	fallbacks := []Object{}
	newModels := []Object{}
	unresolvedCount := 0
	activeFallbackCount := 0
	newModelsCount := 0

	for _, rawSrc := range array(report, "sources") {
		srcRep, ok := rawSrc.(Object)
		if !ok {
			if m, ok2 := rawSrc.(map[string]any); ok2 {
				srcRep = Object(m)
			} else {
				continue
			}
		}
		sid := str(srcRep, "source_id")
		pub := str(srcRep, "publisher_id")

		if srcRes, exists := srcByID[sid]; exists {
			fb := object(srcRes.Data, "openrouter_fallback")
			if boolean(fb, "active") {
				activeFallbackCount++
				fallbacks = append(fallbacks, Object{
					"source_id":      sid,
					"publisher_id":   pub,
					"applied_at":     str(fb, "applied_at"),
					"applied_count":  integer(fb, "applied_count"),
					"matched_models": integer(fb, "matched_models"),
					"fallback_basis": "channel",
					"provider_id":    "openrouter",
					"note":           str(fb, "note"),
				})
			}
		}

		for _, rawItem := range array(srcRep, "items") {
			item, ok := rawItem.(Object)
			if !ok {
				if m, ok2 := rawItem.(map[string]any); ok2 {
					item = Object(m)
				} else {
					continue
				}
			}
			switch str(item, "status") {
			case "drift":
				oid := str(item, "official_id")
				offRates := object(item, "official_usd_per_1m")
				orRates := object(item, "openrouter_usd_per_1m")
				fp := openRouterDriftFingerprint(offRates, orRates)
				decID := openRouterDriftDecisionID(sid, oid)
				resolved := false
				choice := ""
				resolvedAt := ""
				if dec, ok := decByID[decID]; ok && str(dec.Data, "fingerprint") == fp {
					resolved = true
					choice = str(dec.Data, "choice")
					resolvedAt = str(dec.Data, "resolved_at")
				}
				if !resolved {
					unresolvedCount++
				}
				if !resolved || includeResolved {
					conflicts = append(conflicts, Object{
						"conflict_id":           decID,
						"source_id":             sid,
						"publisher_id":          pub,
						"official_model_id":     str(item, "official_model_id"),
						"official_id":           oid,
						"official_price_id":     str(item, "official_price_id"),
						"openrouter_model_id":   str(item, "openrouter_model_id"),
						"openrouter_price_id":   str(item, "openrouter_price_id"),
						"official_usd_per_1m":   offRates,
						"openrouter_usd_per_1m": orRates,
						"diffs":                 item["diffs"],
						"fingerprint":           fp,
						"resolved":              resolved,
						"choice":                choice,
						"resolved_at":           resolvedAt,
					})
				}
			case "openrouter_only":
				bareID := str(item, "openrouter_bare_id")
				decID := openRouterNewModelDecisionID(sid, bareID)
				resolved := false
				choice := ""
				if dec, ok := decByID[decID]; ok {
					resolved = true
					choice = str(dec.Data, "choice")
				}
				if !resolved {
					newModelsCount++
				}
				if !resolved || includeResolved {
					newModels = append(newModels, Object{
						"discovery_id":          decID,
						"source_id":             sid,
						"publisher_id":          pub,
						"openrouter_model_id":   str(item, "openrouter_model_id"),
						"openrouter_bare_id":    bareID,
						"openrouter_price_id":   str(item, "openrouter_price_id"),
						"released_at":           str(item, "released_at"),
						"openrouter_usd_per_1m": object(item, "openrouter_usd_per_1m"),
						"resolved":              resolved,
						"choice":                choice,
					})
				}
			}
		}
	}

	sort.Slice(newModels, func(i, j int) bool {
		ri, rj := str(newModels[i], "released_at"), str(newModels[j], "released_at")
		if ri != rj {
			return ri > rj
		}
		return str(newModels[i], "openrouter_bare_id") < str(newModels[j], "openrouter_bare_id")
	})

	return Object{
		"checked_at":           now(),
		"unresolved_conflicts": unresolvedCount,
		"active_fallbacks":     activeFallbackCount,
		"new_models_count":     newModelsCount,
		"conflicts":            conflicts,
		"fallbacks":            fallbacks,
		"new_models":           newModels,
	}, nil
}

func (a *App) resolveOpenRouterConflict(spec Object) (Object, error) {
	sourceID := strings.TrimSpace(str(spec, "source_id"))
	action := strings.TrimSpace(str(spec, "action"))
	v, ok := openRouterCrossCheckVendorBySource(sourceID)
	if !ok {
		return nil, bad(fmt.Sprintf("仅支持海外闭源主力厂商（%s）处理 OpenRouter 冲突", strings.Join(openRouterSupportedSourceIDs(), " / ")))
	}

	switch action {
	case "keep_official", "use_openrouter":
		officialID := strings.TrimSpace(str(spec, "official_id"))
		if officialID == "" {
			return nil, bad("缺少 official_id")
		}
		orCands, _, err := a.collectOpenRouterCandidates(v, false)
		if err != nil {
			return nil, err
		}
		offCands, err := a.collectOfficialCandidates(v, true, true, false)
		if err != nil {
			return nil, err
		}
		matched, _, _ := matchVendorWithOpenRouter(v, offCands, orCands)
		var target *matchedVendorPair
		for i := range matched {
			if strings.EqualFold(str(matched[i].Official.Model.Data, "official_id"), officialID) {
				target = &matched[i]
				break
			}
		}
		if target == nil {
			return nil, ErrNotFound
		}
		offRates := formatUSDPer1MMap(target.Official.RatesUSD1M)
		orRates := formatUSDPer1MMap(target.OpenRouter.RatesUSD1M)
		fp := openRouterDriftFingerprint(offRates, orRates)
		decID := openRouterDriftDecisionID(sourceID, str(target.Official.Model.Data, "official_id"))
		resolvedAt := now()
		fallbackPriceID := ""

		if action == "use_openrouter" {
			orCurrency := str(target.OpenRouter.Price.Data, "currency")
			if orCurrency == "" {
				orCurrency = "USD"
			}
			pid := hash(Object{
				"source":       "openrouter",
				"model":        target.Official.Model.ID,
				"basis":        "channel",
				"currency":     orCurrency,
				"fallback_for": sourceID,
			})
			clonedOR := clone(target.OpenRouter.Price.Data)
			fbPrice := Object{
				"model_id":            target.Official.Model.ID,
				"provider_id":         "openrouter",
				"source_id":           "openrouter",
				"currency":            orCurrency,
				"basis":               "channel",
				"components":          clonedOR["components"],
				"evidence_ids":        clonedOR["evidence_ids"],
				"origin":              "openrouter_fallback",
				"status":              "channel_fallback",
				"fallback_for_source": sourceID,
				"openrouter_model_id": str(target.OpenRouter.Model.Data, "official_id"),
				"openrouter_price_id": target.OpenRouter.Price.ID,
				"observed_at":         resolvedAt,
				"stale":               false,
			}
			if s := object(clonedOR, "schedule"); len(s) > 0 {
				fbPrice["schedule"] = s
			}
			if ep := object(clonedOR, "extended_pricing"); len(ep) > 0 {
				fbPrice["extended_pricing"] = ep
			}
			if err := validatePrice(fbPrice); err != nil {
				return nil, err
			}
			ver := int64(0)
			if existing, gErr := a.store.Get("prices", pid); gErr == nil {
				if boolean(existing.Data, "locked") {
					return nil, &APIError{423, "locked", "目标 OpenRouter 渠道价已锁定，请先解锁", nil}
				}
				ver = existing.Version
			}
			if _, err := a.store.Put("prices", pid, fbPrice, ver); err != nil {
				return nil, err
			}
			fallbackPriceID = pid
		}

		decData := Object{
			"type":                "openrouter_price_conflict",
			"source_id":           sourceID,
			"official_id":         str(target.Official.Model.Data, "official_id"),
			"openrouter_model_id": str(target.OpenRouter.Model.Data, "official_id"),
			"choice":              action,
			"fingerprint":         fp,
			"resolved_at":         resolvedAt,
		}
		if fallbackPriceID != "" {
			decData["fallback_price_id"] = fallbackPriceID
		}
		ver := int64(0)
		if old, gErr := a.store.Get("decisions", decID); gErr == nil {
			ver = old.Version
		}
		if _, err := a.store.Put("decisions", decID, decData, ver); err != nil {
			return nil, err
		}
		return Object{
			"resolved":          true,
			"conflict_id":       decID,
			"action":            action,
			"official_id":       str(target.Official.Model.Data, "official_id"),
			"fallback_price_id": fallbackPriceID,
			"basis":             "channel",
			"resolved_at":       resolvedAt,
		}, nil

	case "adopt_new_model", "dismiss_new_model":
		bareID := strings.TrimSpace(str(spec, "openrouter_bare_id"))
		orModelID := strings.TrimSpace(str(spec, "openrouter_model_id"))
		if bareID == "" && strings.HasPrefix(strings.ToLower(orModelID), strings.ToLower(v.OpenRouterPrefix)) {
			bareID = orModelID[len(v.OpenRouterPrefix):]
		}
		if bareID == "" {
			return nil, bad("缺少 openrouter_bare_id 或 openrouter_model_id")
		}
		decID := openRouterNewModelDecisionID(sourceID, bareID)
		resolvedAt := now()
		adoptedModelID := ""
		adoptedPriceID := ""

		if action == "adopt_new_model" {
			orCands, _, err := a.collectOpenRouterCandidates(v, false)
			if err != nil {
				return nil, err
			}
			var cand *openRouterCandidate
			for i := range orCands {
				if strings.EqualFold(orCands[i].BareID, bareID) || strings.EqualFold(str(orCands[i].Model.Data, "official_id"), orModelID) {
					cand = &orCands[i]
					break
				}
			}
			if cand == nil {
				return nil, ErrNotFound
			}
			mid := hash(Object{"publisher": v.PublisherID, "official_id": cand.BareID})
			modelObj := Object{
				"official_id":         cand.BareID,
				"publisher_id":        v.PublisherID,
				"source_id":           "openrouter",
				"basis":               "channel",
				"identity_status":     "verified",
				"origin":              "openrouter_discovered",
				"status":              "active",
				"openrouter_model_id": str(cand.Model.Data, "official_id"),
				"evidence_ids":        cand.Model.Data["evidence_ids"],
				"last_seen_at":        resolvedAt,
			}
			if dn := str(cand.Model.Data, "display_name"); dn != "" {
				modelObj["display_name"] = dn
			}
			if rel := str(cand.Model.Data, "released_at"); rel != "" {
				modelObj["released_at"] = rel
			}
			if cps := object(cand.Model.Data, "capability_profiles"); len(cps) > 0 {
				modelObj["capability_profiles"] = clone(cps)
			}
			if err := a.upsertCollected("models", mid, modelObj); err != nil {
				return nil, err
			}

			orCurrency := str(cand.Price.Data, "currency")
			if orCurrency == "" {
				orCurrency = "USD"
			}
			pid := hash(Object{"source": "openrouter", "model": mid, "basis": "channel", "currency": orCurrency})
			clonedOR := clone(cand.Price.Data)
			priceObj := Object{
				"model_id":            mid,
				"provider_id":         "openrouter",
				"source_id":           "openrouter",
				"currency":            orCurrency,
				"basis":               "channel",
				"components":          clonedOR["components"],
				"evidence_ids":        clonedOR["evidence_ids"],
				"origin":              "openrouter_discovered",
				"status":              "channel_discovered",
				"fallback_for_source": sourceID,
				"openrouter_model_id": str(cand.Model.Data, "official_id"),
				"openrouter_price_id": cand.Price.ID,
				"observed_at":         resolvedAt,
				"stale":               false,
			}
			if s := object(clonedOR, "schedule"); len(s) > 0 {
				priceObj["schedule"] = s
			}
			if ep := object(clonedOR, "extended_pricing"); len(ep) > 0 {
				priceObj["extended_pricing"] = ep
			}
			if err := validatePrice(priceObj); err != nil {
				return nil, err
			}
			ver := int64(0)
			if existing, gErr := a.store.Get("prices", pid); gErr == nil {
				ver = existing.Version
			}
			if _, err := a.store.Put("prices", pid, priceObj, ver); err != nil {
				return nil, err
			}
			adoptedModelID = mid
			adoptedPriceID = pid
		}

		decData := Object{
			"type":                "openrouter_new_model",
			"source_id":           sourceID,
			"openrouter_bare_id":  bareID,
			"openrouter_model_id": orModelID,
			"choice":              action,
			"resolved_at":         resolvedAt,
		}
		if adoptedModelID != "" {
			decData["model_id"] = adoptedModelID
			decData["price_id"] = adoptedPriceID
		}
		ver := int64(0)
		if old, gErr := a.store.Get("decisions", decID); gErr == nil {
			ver = old.Version
		}
		if _, err := a.store.Put("decisions", decID, decData, ver); err != nil {
			return nil, err
		}
		return Object{
			"resolved":     true,
			"discovery_id": decID,
			"action":       action,
			"model_id":     adoptedModelID,
			"price_id":     adoptedPriceID,
			"basis":        "channel",
			"resolved_at":  resolvedAt,
		}, nil

	default:
		return nil, bad("action 必须为 keep_official、use_openrouter、adopt_new_model 或 dismiss_new_model")
	}
}

func buildOpenRouterEndpointsURL(pricingURL, orModelID string) string {
	orModelID = strings.TrimSpace(orModelID)
	if orModelID == "" || !strings.Contains(orModelID, "/") {
		return ""
	}
	rawBase := strings.TrimSpace(pricingURL)
	if rawBase == "" {
		rawBase = "https://openrouter.ai/api/v1/models"
	}
	u, err := url.Parse(rawBase)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	cleanPath := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(cleanPath, "/models") {
		return u.Scheme + "://" + u.Host + cleanPath + "/" + orModelID + "/endpoints"
	}
	return u.Scheme + "://" + u.Host + "/api/v1/models/" + orModelID + "/endpoints"
}

func (a *App) fetchOpenRouterEndpointBody(ctx context.Context, source Resource, epURL string) (string, error) {
	if epURL == "" || !allowedSourceURL(source.Data, epURL) {
		return "", bad("OpenRouter 端点 URL 不在允许域名范围内")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, "GET", epURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	client := *a.client
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || !allowedSourceURL(source.Data, req.URL.String()) {
			return bad("OpenRouter 端点重定向超出允许域名范围")
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// reconcileOpenRouterStandardEndpoints queries OpenRouter's per-model /endpoints API for targeted
// models (Google Gemini models prone to Vertex regional +10% inflation, plus any drifted closed-source
// vendor models) and normalizes stored OpenRouter prices to the standard global pay-as-you-go endpoint.
func (a *App) reconcileOpenRouterStandardEndpoints(ctx context.Context, source Resource, pricingURL string, targetModelIDs []string) int {
	models, err := a.store.List("models")
	if err != nil {
		return 0
	}
	prices, err := a.store.List("prices")
	if err != nil {
		return 0
	}
	modelByID := make(map[string]Resource, len(models))
	for _, m := range models {
		modelByID[m.ID] = m
	}

	type orPriceEntry struct {
		orModelID string
		price     Resource
		rates     map[string]*big.Rat
	}
	byLowerORID := map[string]orPriceEntry{}
	for _, p := range prices {
		if str(p.Data, "source_id") != "openrouter" || str(p.Data, "origin") != "collector" {
			continue
		}
		if boolean(p.Data, "locked") || boolean(p.Data, "stale") {
			continue
		}
		if len(object(p.Data, "schedule")) > 0 {
			// Preserve scheduled off-peak models intact.
			continue
		}
		m, ok := modelByID[str(p.Data, "model_id")]
		if !ok {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		if oid == "" || strings.Contains(oid, ":") {
			continue
		}
		rates, ok := extractUSDPer1MComponents(p.Data)
		if !ok {
			continue
		}
		byLowerORID[strings.ToLower(oid)] = orPriceEntry{
			orModelID: oid,
			price:     p,
			rates:     rates,
		}
	}

	seen := map[string]bool{}
	candidates := []orPriceEntry{}
	addCand := func(rawID string) {
		key := strings.ToLower(strings.TrimSpace(rawID))
		if key == "" || seen[key] {
			return
		}
		if entry, ok := byLowerORID[key]; ok {
			seen[key] = true
			candidates = append(candidates, entry)
		}
	}

	if len(targetModelIDs) > 0 {
		for _, id := range targetModelIDs {
			addCand(id)
		}
	} else {
		// 1. All Google Gemini models (Vertex AI in-region endpoints carry +10% surcharge that can leak into top-level /models pricing).
		for key, entry := range byLowerORID {
			if strings.HasPrefix(key, "google/gemini-") {
				addCand(entry.orModelID)
			}
		}
		// 2. Any currently drifting closed-source vendor models across OpenAI / Anthropic / Google / xAI.
		if rep, rErr := a.openRouterCrossCheck("", false, false); rErr == nil {
			for _, rawSrc := range array(rep, "sources") {
				var srcObj Object
				if o, ok := rawSrc.(Object); ok {
					srcObj = o
				} else if m, ok := rawSrc.(map[string]any); ok {
					srcObj = Object(m)
				}
				for _, rawItem := range array(srcObj, "items") {
					var item Object
					if o, ok := rawItem.(Object); ok {
						item = o
					} else if m, ok := rawItem.(map[string]any); ok {
						item = Object(m)
					}
					if str(item, "status") == "drift" {
						addCand(str(item, "openrouter_model_id"))
					}
				}
			}
		}
	}

	if len(candidates) == 0 {
		return 0
	}

	type fetchResult struct {
		entry orPriceEntry
		quote *providers.OpenRouterStandardEndpointQuote
	}
	results := make([]fetchResult, 0, len(candidates))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	for _, entry := range candidates {
		if ctx.Err() != nil {
			break
		}
		epURL := buildOpenRouterEndpointsURL(pricingURL, entry.orModelID)
		if epURL == "" {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(ent orPriceEntry, urlStr string) {
			defer wg.Done()
			defer func() { <-sem }()
			body, fErr := a.fetchOpenRouterEndpointBody(ctx, source, urlStr)
			if fErr != nil || body == "" {
				return
			}
			quote, ok := providers.ParseOpenRouterStandardEndpoint(ent.orModelID, body)
			if !ok || quote == nil {
				return
			}
			mu.Lock()
			results = append(results, fetchResult{entry: ent, quote: quote})
			mu.Unlock()
		}(entry, epURL)
	}
	wg.Wait()

	updated := 0
	for _, res := range results {
		newComps := make([]Object, 0, len(res.quote.Components))
		for _, c := range res.quote.Components {
			newComps = append(newComps, Object{
				"dimension": c.Dimension,
				"amount":    c.Amount,
				"unit_size": c.UnitSize,
				"unit":      c.Unit,
			})
		}
		newRates, ok := extractUSDPer1MComponents(Object{
			"currency":   "USD",
			"components": newComps,
		})
		if !ok {
			continue
		}
		equal, _ := compareUSDPer1MMaps(res.entry.rates, newRates)
		if equal {
			continue
		}
		latest, gErr := a.store.Get("prices", res.entry.price.ID)
		if gErr != nil || boolean(latest.Data, "locked") || str(latest.Data, "origin") == "local" {
			continue
		}
		next := clone(latest.Data)
		next["components"] = newComps
		next["endpoint_normalized"] = true
		next["endpoint_tag"] = res.quote.Tag
		if res.quote.ProviderName != "" {
			next["endpoint_provider"] = res.quote.ProviderName
		}
		next["top_level_usd_per_1m"] = formatUSDPer1MMap(res.entry.rates)
		if len(res.quote.ExtendedPricing) > 0 {
			ep := clone(object(next, "extended_pricing"))
			if cw1h, ok := res.quote.ExtendedPricing["cache_write_1h"]; ok {
				ep["cache_write_1h"] = cw1h
			}
			if len(ep) > 0 {
				next["extended_pricing"] = ep
			}
		}
		if validatePrice(next) != nil {
			continue
		}
		if _, pErr := a.store.Put("prices", latest.ID, next, latest.Version); pErr == nil {
			updated++
		}
	}
	return updated
}
