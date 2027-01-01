package app

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"new-api-pricemap/internal/collectors/kit"
)

//go:embed pages_assets/site pages_assets/stats pages_assets/functions/api/stats.js
var pagesAssetsFS embed.FS

type NewAPIExportOptions struct {
	Mode          string // "v1" (default), "hybrid", "ratio"
	Scope         string // "all" (default), "official", "channel"
	SourceID      string // optional source_id filter
	IncludeLegacy bool   // default true
	IncludeStale  bool   // default true
	CNYPerUSD     *big.Rat
	CNYPerUSDStr  string
	Multiplier    *big.Rat
	MultiplierStr string
}

type newAPIExportEntry struct {
	ModelName        string
	DisplayName      string
	PublisherID      string
	SourceID         string
	Basis            string
	Currency         string
	IsLegacy         bool
	IsStale          bool
	HasOffpeak       bool
	InputUSD         *big.Rat
	OutputUSD        *big.Rat
	CacheReadUSD     *big.Rat
	CacheWriteUSD    *big.Rat
	ModelRatio       *big.Rat
	CompletionRatio  *big.Rat
	CacheRatio       *big.Rat
	CreateCacheRatio *big.Rat
	BillingMode            string
	BillingExpr            string
	HolidayCalendarApplied bool
	HolidayCalendarYear    int
}

type newAPIExportBundle struct {
	Entries       []newAPIExportEntry
	TotalModels   int
	OfficialCount int
	ChannelCount  int
	RetailCount   int
	LegacyCount   int
	OffpeakCount  int
	SkippedCount  int
	ExchangeRate  string
	Multiplier    string
	Mode          string
	Scope         string
	SourceID      string
	GeneratedAt   string
}

func formatCleanRat(n *big.Rat) string {
	if n == nil || n.Sign() == 0 {
		return "0"
	}
	abs := new(big.Rat).Abs(n)
	prec := 6
	if abs.Cmp(big.NewRat(1, 100)) < 0 {
		prec = 8
	}
	s := n.FloatString(prec)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

func jsonRatNumber(n *big.Rat) json.Number {
	return json.Number(formatCleanRat(n))
}

func (a *App) resolveExportOptions(mode, scope string, includeLegacy bool, cnyPerUSDOverride string) (NewAPIExportOptions, error) {
	if mode == "" {
		mode = "v1"
	}
	if mode != "v1" && mode != "hybrid" && mode != "ratio" {
		return NewAPIExportOptions{}, bad("导出模式 mode 必须为 v1、hybrid 或 ratio")
	}
	if scope == "" {
		scope = "official"
	}
	if scope != "all" && scope != "official" && scope != "channel" {
		return NewAPIExportOptions{}, bad("导出范围 scope 必须为 all、official 或 channel")
	}

	fxObj, err := a.getExchangeRate()
	if err != nil {
		return NewAPIExportOptions{}, err
	}
	fxStr := str(fxObj, "rate")
	if fxStr == "" {
		fxStr = "7.20"
	}
	if strings.TrimSpace(cnyPerUSDOverride) != "" {
		norm, e := normalizeFXRate(cnyPerUSDOverride)
		if e != nil {
			return NewAPIExportOptions{}, e
		}
		fxStr = norm
	}
	cnyPerUSD, err := decimal(fxStr)
	if err != nil || cnyPerUSD.Sign() <= 0 {
		return NewAPIExportOptions{}, bad("汇率 cny_per_usd 必须为正数")
	}

	return NewAPIExportOptions{
		Mode:          mode,
		Scope:         scope,
		IncludeLegacy: includeLegacy,
		IncludeStale:  true,
		CNYPerUSD:     cnyPerUSD,
		CNYPerUSDStr:  formatCleanRat(cnyPerUSD),
		Multiplier:    big.NewRat(1, 1),
		MultiplierStr: "1",
	}, nil
}

type exportCandidateRank struct {
	basisRank    int
	uncondRank   int
	freshRank    int
	observedAt   string
	authorRank   int
	currencyRank int
	sourceID     string
	priceID      string
}

func candidateBeats(a, b exportCandidateRank) bool {
	if a.basisRank != b.basisRank {
		return a.basisRank > b.basisRank
	}
	if a.uncondRank != b.uncondRank {
		return a.uncondRank > b.uncondRank
	}
	if a.freshRank != b.freshRank {
		return a.freshRank > b.freshRank
	}
	if a.observedAt != b.observedAt {
		return a.observedAt > b.observedAt
	}
	if a.authorRank != b.authorRank {
		return a.authorRank > b.authorRank
	}
	if a.currencyRank != b.currencyRank {
		return a.currencyRank > b.currencyRank
	}
	if a.sourceID != b.sourceID {
		return a.sourceID < b.sourceID
	}
	return a.priceID < b.priceID
}

func isEmbeddingOrRerankModel(officialID, sourceID string) bool {
	id := strings.ToLower(strings.TrimSpace(officialID))
	src := strings.ToLower(strings.TrimSpace(sourceID))
	if src == "voyage-ai" || src == "jina-ai" {
		return true
	}
	for _, kw := range []string{
		"embed", "rerank", "bge-", "/bge", "gte-", "bce-", "e5-",
		"voyage-", "jina-clip", "jina-colbert", "moderation",
		"text2vec", "minilm", "mpnet", "tao-8k", "decision", "-decide",
		"qwen-mt-uni",
	} {
		if strings.Contains(id, kw) {
			return true
		}
	}
	return false
}

func parseHHMMMinutes(hhmm string) (int, bool) {
	s := strings.TrimSpace(hhmm)
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, false
	}
	if h == 24 && m == 0 {
		return 1440, true
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func compileWindowClause(tz, startStr, endStr string) string {
	sMin, ok1 := parseHHMMMinutes(startStr)
	eMin, ok2 := parseHHMMMinutes(endStr)
	if !ok1 || !ok2 || sMin == eMin || (sMin == 0 && eMin == 1440) {
		return ""
	}
	if sMin%60 == 0 && eMin%60 == 0 {
		sH := sMin / 60
		eH := eMin / 60
		if sH < eH {
			if sH == 0 {
				return fmt.Sprintf(`hour(%q) < %d`, tz, eH)
			}
			if eH >= 24 {
				return fmt.Sprintf(`hour(%q) >= %d`, tz, sH)
			}
			return fmt.Sprintf(`(hour(%q) >= %d && hour(%q) < %d)`, tz, sH, tz, eH)
		}
		return fmt.Sprintf(`(hour(%q) >= %d || hour(%q) < %d)`, tz, sH, tz, eH)
	}
	mExpr := fmt.Sprintf(`(hour(%q) * 60 + minute(%q))`, tz, tz)
	if sMin < eMin {
		return fmt.Sprintf(`(%s >= %d && %s < %d)`, mExpr, sMin, mExpr, eMin)
	}
	return fmt.Sprintf(`(%s >= %d || %s < %d)`, mExpr, sMin, mExpr, eMin)
}

func stripOuterParensSimple(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		depth := 0
		wraps := true
		inQuote := false
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if inQuote {
				if ch == '\\' {
					i++
					continue
				}
				if ch == '"' {
					inQuote = false
				}
				continue
			}
			if ch == '"' {
				inQuote = true
				continue
			}
			if ch == '(' {
				depth++
			} else if ch == ')' {
				depth--
				if depth == 0 && i < len(s)-1 {
					wraps = false
					break
				}
			}
		}
		if wraps && depth == 0 {
			return strings.TrimSpace(s[1 : len(s)-1])
		}
	}
	return s
}

func inferPeakScheduleCondition(price Object, sourceID string) string {
	sched := object(price, "schedule")
	tz := strings.TrimSpace(str(sched, "timezone"))
	if tz == "" {
		tz = "Asia/Shanghai"
	}

	if wins := array(sched, "peak_windows"); len(wins) > 0 {
		clauses := []string{}
		dayMode := strings.TrimSpace(str(sched, "peak_day_mode"))
		if dayMode == "workdays" {
			clauses = append(clauses, fmt.Sprintf(`weekday(%q) >= 1 && weekday(%q) <= 5`, tz, tz))
		} else if dayMode == "weekends" {
			clauses = append(clauses, fmt.Sprintf(`(weekday(%q) == 0 || weekday(%q) == 6)`, tz, tz))
		}
		winExprs := []string{}
		for _, rawW := range wins {
			if wm, ok := rawW.(map[string]any); ok {
				if expr := compileWindowClause(tz, str(Object(wm), "start"), str(Object(wm), "end")); expr != "" {
					winExprs = append(winExprs, expr)
				}
			}
		}
		if len(winExprs) == 1 {
			if len(clauses) == 0 {
				clauses = append(clauses, stripOuterParensSimple(winExprs[0]))
			} else {
				clauses = append(clauses, winExprs[0])
			}
		} else if len(winExprs) > 1 {
			clauses = append(clauses, "("+strings.Join(winExprs, " || ")+")")
		}
		if len(clauses) > 0 {
			return strings.Join(clauses, " && ")
		}
	}

	if periods := array(sched, "periods"); len(periods) > 0 {
		if pm, ok := periods[0].(map[string]any); ok {
			p := Object(pm)
			clauses := []string{}
			if days := array(p, "weekdays"); len(days) > 0 {
				isWorkdays := len(days) == 5
				seen := map[int]bool{}
				dayInts := []int{}
				for _, d := range days {
					if di, err := strconv.Atoi(fmt.Sprint(d)); err == nil && di >= 0 && di <= 6 {
						if !seen[di] {
							seen[di] = true
							dayInts = append(dayInts, di)
						}
						if di < 1 || di > 5 {
							isWorkdays = false
						}
					} else {
						isWorkdays = false
					}
				}
				if isWorkdays && len(dayInts) == 5 {
					clauses = append(clauses, fmt.Sprintf(`weekday(%q) >= 1 && weekday(%q) <= 5`, tz, tz))
				} else if len(dayInts) == 1 {
					clauses = append(clauses, fmt.Sprintf(`weekday(%q) == %d`, tz, dayInts[0]))
				} else if len(dayInts) > 1 {
					parts := []string{}
					for _, di := range dayInts {
						parts = append(parts, fmt.Sprintf(`weekday(%q) == %d`, tz, di))
					}
					clauses = append(clauses, "("+strings.Join(parts, " || ")+")")
				}
			}
			winExprs := []string{}
			for _, rawR := range array(p, "ranges") {
				if pair, ok := rawR.([]any); ok && len(pair) == 2 {
					if expr := compileWindowClause(tz, fmt.Sprint(pair[0]), fmt.Sprint(pair[1])); expr != "" {
						winExprs = append(winExprs, expr)
					}
				}
			}
			if len(winExprs) == 1 {
				if len(clauses) == 0 {
					clauses = append(clauses, stripOuterParensSimple(winExprs[0]))
				} else {
					clauses = append(clauses, winExprs[0])
				}
			} else if len(winExprs) > 1 {
				clauses = append(clauses, "("+strings.Join(winExprs, " || ")+")")
			}
			if len(clauses) > 0 {
				return strings.Join(clauses, " && ")
			}
		}
	}

	src := strings.ToLower(sourceID)
	if strings.Contains(src, "deepseek") {
		return `weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && ((hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12) || (hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18))`
	}
	return `hour("Asia/Shanghai") >= 8 && hour("Asia/Shanghai") < 22`
}

func inferPeakScheduleConditionWithCalendars(price Object, sourceID string, calendars map[string]Object, targetYear int) (string, bool) {
	baseCond := inferPeakScheduleCondition(price, sourceID)
	sched := object(price, "schedule")
	if len(sched) == 0 || len(calendars) == 0 {
		return baseCond, false
	}
	excludeHolidays := boolean(sched, "exclude_holidays")
	if !excludeHolidays {
		if periods := array(sched, "periods"); len(periods) > 0 {
			if pm, ok := periods[0].(map[string]any); ok {
				excludeHolidays = boolean(Object(pm), "exclude_holidays")
			}
		}
	}
	calID := strings.TrimSpace(str(sched, "calendar_id"))
	if !excludeHolidays || calID == "" {
		return baseCond, false
	}
	cal, ok := calendars[calID]
	if !ok {
		return baseCond, false
	}
	tz := strings.TrimSpace(str(sched, "timezone"))
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	dayMode := strings.TrimSpace(str(sched, "peak_day_mode"))
	if dayMode == "" {
		if periods := array(sched, "periods"); len(periods) > 0 {
			if pm, ok := periods[0].(map[string]any); ok {
				days := array(Object(pm), "weekdays")
				if len(days) == 5 {
					dayMode = "workdays"
				} else if len(days) == 2 {
					dayMode = "weekends"
				}
			}
		}
	}
	if dayMode == "" {
		dayMode = "everyday"
	}
	clause, covered := compileHolidayExclusionClause(cal, tz, targetYear, dayMode)
	if !covered {
		return baseCond, false
	}
	if clause == "" {
		return baseCond, true
	}
	return baseCond + " && " + clause, true
}

func formatTierLeaf(tierName string, inUSD, outUSD, crUSD, ccUSD *big.Rat) string {
	parts := []string{
		"p * " + formatCleanRat(inUSD),
		"c * " + formatCleanRat(outUSD),
	}
	if crUSD != nil {
		parts = append(parts, "cr * "+formatCleanRat(crUSD))
	}
	if ccUSD != nil {
		parts = append(parts, "cc * "+formatCleanRat(ccUSD))
	}
	return fmt.Sprintf("tier(%q, %s)", tierName, strings.Join(parts, " + "))
}

func scaleCompToUSDPer1M(comp Object, currency string, cnyPerUSD, multiplier *big.Rat) (*big.Rat, error) {
	amt, err := decimal(comp["amount"])
	if err != nil || amt.Sign() < 0 {
		return nil, bad("价格分项单价无效")
	}
	unitSizeRaw := comp["unit_size"]
	if unitSizeRaw == nil || fmt.Sprint(unitSizeRaw) == "" {
		unitSizeRaw = "1000000"
	}
	unitSize, err := decimal(unitSizeRaw)
	if err != nil || unitSize.Sign() <= 0 {
		return nil, bad("价格分项计费步长无效")
	}
	per1M := new(big.Rat).Mul(amt, big.NewRat(1000000, 1))
	per1M.Quo(per1M, unitSize)
	per1M.Mul(per1M, multiplier)

	curr := strings.ToUpper(strings.TrimSpace(currency))
	if curr == "" {
		curr = "USD"
	}
	if curr == "CNY" {
		per1M.Quo(per1M, cnyPerUSD)
	} else if curr != "USD" {
		return nil, bad("不支持的币种：" + curr)
	}
	return per1M, nil
}

func (a *App) buildNewAPIExportBundle(opts NewAPIExportOptions) (*newAPIExportBundle, error) {
	modelsList, err := a.store.List("models")
	if err != nil {
		return nil, err
	}
	pricesList, err := a.store.List("prices")
	if err != nil {
		return nil, err
	}
	calendarsList, _ := a.store.List("calendars")
	calendarsByID := map[string]Object{}
	for _, cal := range calendarsList {
		calendarsByID[cal.ID] = cal.Data
	}
	nowUTC := time.Now().UTC()
	exportYear := nowUTC.Year()
	exportToday := nowUTC.Format("2006-01-02")

	_, canonical := canonicalModels(modelsList)
	modelsByID := map[string]Resource{}
	for _, m := range modelsList {
		modelsByID[m.ID] = m
	}
	channelOnly := buildChannelOnlyModelSet(pricesList)
	effectiveScope := strings.ToLower(strings.TrimSpace(opts.Scope))
	if effectiveScope == "" {
		effectiveScope = "official"
	}

	type winner struct {
		officialID string
		rank       exportCandidateRank
		price      Resource
		model      Resource
	}
	type pubModelKey struct {
		pub     string
		idLower string
	}
	pubWinners := map[pubModelKey]winner{}
	skipped := 0

	for _, p := range pricesList {
		comps := array(p.Data, "components")
		if len(comps) == 0 {
			continue
		}
		conds := object(p.Data, "conditions")
		if integer(conds, "context_min") > 0 {
			continue
		}

		rawModelID := str(p.Data, "model_id")
		canonID := canonical[rawModelID]
		if canonID == "" {
			canonID = rawModelID
		}
		m, hasModel := modelsByID[canonID]
		if !hasModel {
			m, hasModel = modelsByID[rawModelID]
		}
		officialID := strings.TrimSpace(str(m.Data, "official_id"))
		if officialID == "" {
			officialID = strings.TrimSpace(rawModelID)
		}
		if officialID == "" {
			continue
		}
		// TTS / ASR and local open-weight models are cataloged in Open Data but intentionally excluded from New API exports.
		if isSpeechModelType(m.Data, p.Data) || isOpenWeightsPrice(p.Data) {
			skipped++
			continue
		}

		isLegacy := boolean(p.Data, "legacy") || boolean(m.Data, "legacy") || isScheduledDeprecationPassed(m.Data, exportToday)
		if !opts.IncludeLegacy && isLegacy {
			continue
		}
		isStale := boolean(p.Data, "stale")
		if !opts.IncludeStale && isStale {
			continue
		}

		basis := strings.ToLower(strings.TrimSpace(str(p.Data, "basis")))
		sourceID := str(p.Data, "source_id")
		if sourceID == "" {
			sourceID = str(p.Data, "provider_id")
		}
		if sourceID == "" {
			sourceID = str(m.Data, "source_id")
		}
		providerID := str(p.Data, "provider_id")
		isNonOfficial := basis != "official" ||
			isPureAggregatorSource(sourceID) ||
			isPureAggregatorSource(providerID) ||
			(hasModel && isChannelReferenceModel(m, channelOnly))

		if effectiveScope == "official" && isNonOfficial {
			continue
		}
		if effectiveScope == "channel" && !isNonOfficial {
			continue
		}
		if opts.SourceID != "" && sourceID != opts.SourceID {
			continue
		}

		basisRank := 0
		switch basis {
		case "official":
			basisRank = 3
		case "channel":
			basisRank = 2
		case "retail":
			basisRank = 1
		}

		uncondRank := 1
		if len(conds) > 0 {
			uncondRank = 0
		}

		freshRank := 0
		if !isLegacy && !isStale {
			freshRank = 3
		} else if isLegacy && !isStale {
			freshRank = 2
		} else if !isLegacy && isStale {
			freshRank = 1
		}

		authorRank := 0
		if str(p.Data, "provider_id") != "" && str(p.Data, "provider_id") == str(m.Data, "publisher_id") {
			authorRank = 1
		}

		currencyRank := 0
		if strings.EqualFold(str(p.Data, "currency"), "USD") {
			currencyRank = 1
		}

		rk := exportCandidateRank{
			basisRank:    basisRank,
			uncondRank:   uncondRank,
			freshRank:    freshRank,
			observedAt:   strings.TrimSpace(str(p.Data, "observed_at")),
			authorRank:   authorRank,
			currencyRank: currencyRank,
			sourceID:     sourceID,
			priceID:      p.ID,
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = strings.ToLower(strings.TrimSpace(sourceID))
		}
		pk := pubModelKey{pub: pub, idLower: strings.ToLower(officialID)}
		if prev, exists := pubWinners[pk]; !exists || candidateBeats(rk, prev.rank) {
			pubWinners[pk] = winner{officialID: officialID, rank: rk, price: p, model: m}
		}
	}

	winners := map[string]winner{}
	for _, w := range pubWinners {
		if prev, exists := winners[w.officialID]; !exists || candidateBeats(w.rank, prev.rank) {
			winners[w.officialID] = w
		}
	}

	keys := make([]string, 0, len(winners))
	for k := range winners {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	entries := make([]newAPIExportEntry, 0, len(keys))
	officialCount, channelCount, retailCount, legacyCount, offpeakCount := 0, 0, 0, 0, 0

	for _, officialID := range keys {
		w := winners[officialID]
		p := w.price.Data
		m := w.model.Data
		currency := strings.ToUpper(strings.TrimSpace(str(p, "currency")))
		if currency == "" {
			currency = "USD"
		}

		dimRates := map[string]*big.Rat{}
		dimExempt := map[string]bool{}
		validComps := true
		for _, rawC := range array(p, "components") {
			cm, ok := rawC.(map[string]any)
			if !ok {
				continue
			}
			c := Object(cm)
			if str(c, "unit") != "token" {
				continue
			}
			dim := str(c, "dimension")
			if dim == "" {
				continue
			}
			scaled, err := scaleCompToUSDPer1M(c, currency, opts.CNYPerUSD, opts.Multiplier)
			if err != nil {
				validComps = false
				break
			}
			dimRates[dim] = scaled
			dimExempt[dim] = boolean(c, "schedule_exempt")
		}
		if !validComps {
			skipped++
			continue
		}

		sourceID := str(p, "source_id")
		if sourceID == "" {
			sourceID = str(p, "provider_id")
		}
		if sourceID == "" {
			sourceID = str(m, "source_id")
		}

		inPeak := dimRates["input"]
		outPeak := dimRates["output"]
		if inPeak == nil {
			skipped++
			continue
		}
		if outPeak == nil {
			if isEmbeddingOrRerankModel(officialID, sourceID) {
				outPeak = big.NewRat(0, 1)
			} else {
				skipped++
				continue
			}
		}
		crPeak := dimRates["cache_read"]
		ccPeak := dimRates["cache_write"]
		if ccPeak == nil {
			ccPeak = dimRates["cache_write_5m"]
		}

		inOff := dimRates["input_offpeak"]
		outOff := dimRates["output_offpeak"]
		crOff := dimRates["cache_read_offpeak"]
		ccOff := dimRates["cache_write_offpeak"]

		hasOffpeak := inOff != nil || outOff != nil || crOff != nil || ccOff != nil

		sched := object(p, "schedule")
		if !hasOffpeak && len(array(sched, "periods")) > 0 {
			if pm, ok := array(sched, "periods")[0].(map[string]any); ok {
				pMult, e1 := decimal(Object(pm)["multiplier"])
				defMult := big.NewRat(1, 1)
				if rawDef, hasDef := sched["default_multiplier"]; hasDef {
					if dm, e2 := decimal(rawDef); e2 == nil && dm.Sign() >= 0 {
						defMult = dm
					}
				}
				if e1 == nil && pMult.Sign() >= 0 && pMult.Cmp(defMult) != 0 {
					applyMult := func(r *big.Rat, dim string, mult *big.Rat) *big.Rat {
						if r == nil {
							return nil
						}
						if dimExempt[dim] {
							return new(big.Rat).Set(r)
						}
						return new(big.Rat).Mul(r, mult)
					}
					baseIn, baseOut, baseCR, baseCC := inPeak, outPeak, crPeak, ccPeak
					inPeak = applyMult(baseIn, "input", pMult)
					outPeak = applyMult(baseOut, "output", pMult)
					crPeak = applyMult(baseCR, "cache_read", pMult)
					ccPeak = applyMult(baseCC, "cache_write", pMult)
					inOff = applyMult(baseIn, "input", defMult)
					outOff = applyMult(baseOut, "output", defMult)
					crOff = applyMult(baseCR, "cache_read", defMult)
					ccOff = applyMult(baseCC, "cache_write", defMult)
					hasOffpeak = true
				}
			}
		}

		var expr string
		holidayApplied := false
		if hasOffpeak {
			cond, calApplied := inferPeakScheduleConditionWithCalendars(p, sourceID, calendarsByID, exportYear)
			holidayApplied = calApplied
			effInOff := inOff
			if effInOff == nil {
				effInOff = inPeak
			}
			effOutOff := outOff
			if effOutOff == nil {
				effOutOff = outPeak
			}
			effCROff := crOff
			if effCROff == nil {
				effCROff = crPeak
			}
			effCCOff := ccOff
			if effCCOff == nil {
				effCCOff = ccPeak
			}
			peakLeaf := formatTierLeaf("peak", inPeak, outPeak, crPeak, ccPeak)
			offLeaf := formatTierLeaf("off_peak", effInOff, effOutOff, effCROff, effCCOff)
			expr = fmt.Sprintf("%s ? %s : %s", cond, peakLeaf, offLeaf)
		} else {
			expr = formatTierLeaf("standard", inPeak, outPeak, crPeak, ccPeak)
		}

		var modelRatio, compRatio, cacheRatio, createCacheRatio *big.Rat
		if inPeak.Sign() > 0 {
			modelRatio = new(big.Rat).Quo(inPeak, big.NewRat(2, 1))
			compRatio = new(big.Rat).Quo(outPeak, inPeak)
			if crPeak != nil {
				cacheRatio = new(big.Rat).Quo(crPeak, inPeak)
			}
			if ccPeak != nil {
				createCacheRatio = new(big.Rat).Quo(ccPeak, inPeak)
			}
		} else if inPeak.Sign() == 0 && outPeak.Sign() == 0 {
			modelRatio = big.NewRat(0, 1)
			compRatio = big.NewRat(1, 1)
		}

		if opts.Mode == "ratio" && modelRatio == nil {
			skipped++
			continue
		}

		basis := strings.ToLower(strings.TrimSpace(str(p, "basis")))
		switch basis {
		case "official":
			officialCount++
		case "channel":
			channelCount++
		case "retail":
			retailCount++
		}
		isLegacy := boolean(p, "legacy") || boolean(m, "legacy") || isScheduledDeprecationPassed(m, exportToday)
		if isLegacy {
			legacyCount++
		}
		if hasOffpeak {
			offpeakCount++
		}

		entry := newAPIExportEntry{
			ModelName:        officialID,
			DisplayName:      str(m, "display_name"),
			PublisherID:      str(m, "publisher_id"),
			SourceID:         sourceID,
			Basis:            basis,
			Currency:         currency,
			IsLegacy:         isLegacy,
			IsStale:          boolean(p, "stale"),
			HasOffpeak:       hasOffpeak,
			InputUSD:         inPeak,
			OutputUSD:        outPeak,
			CacheReadUSD:     crPeak,
			CacheWriteUSD:    ccPeak,
			ModelRatio:       modelRatio,
			CompletionRatio:  compRatio,
			CacheRatio:             cacheRatio,
			CreateCacheRatio:       createCacheRatio,
			HolidayCalendarApplied: holidayApplied,
		}
		if holidayApplied {
			entry.HolidayCalendarYear = exportYear
		}

		switch opts.Mode {
		case "v1":
			entry.BillingMode = "tiered_expr"
			entry.BillingExpr = expr
		case "hybrid":
			if hasOffpeak || modelRatio == nil {
				entry.BillingMode = "tiered_expr"
				entry.BillingExpr = expr
			}
		case "ratio":
		}

		entries = append(entries, entry)
	}

	return &newAPIExportBundle{
		Entries:       entries,
		TotalModels:   len(entries),
		OfficialCount: officialCount,
		ChannelCount:  channelCount,
		RetailCount:   retailCount,
		LegacyCount:   legacyCount,
		OffpeakCount:  offpeakCount,
		SkippedCount:  skipped,
		ExchangeRate:  opts.CNYPerUSDStr,
		Multiplier:    opts.MultiplierStr,
		Mode:          opts.Mode,
		Scope:         opts.Scope,
		SourceID:      opts.SourceID,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func buildRatioConfigPayload(bundle *newAPIExportBundle) Object {
	data := Object{}
	switch bundle.Mode {
	case "v1":
		billingMode := Object{}
		billingExpr := Object{}
		for _, e := range bundle.Entries {
			billingMode[e.ModelName] = e.BillingMode
			billingExpr[e.ModelName] = e.BillingExpr
		}
		data["billing_mode"] = billingMode
		data["billing_expr"] = billingExpr
	case "ratio":
		modelRatio := Object{}
		compRatio := Object{}
		cacheRatio := Object{}
		createCacheRatio := Object{}
		for _, e := range bundle.Entries {
			if e.ModelRatio == nil {
				continue
			}
			modelRatio[e.ModelName] = jsonRatNumber(e.ModelRatio)
			compRatio[e.ModelName] = jsonRatNumber(e.CompletionRatio)
			if e.CacheRatio != nil {
				cacheRatio[e.ModelName] = jsonRatNumber(e.CacheRatio)
			}
			if e.CreateCacheRatio != nil {
				createCacheRatio[e.ModelName] = jsonRatNumber(e.CreateCacheRatio)
			}
		}
		data["model_ratio"] = modelRatio
		data["completion_ratio"] = compRatio
		if len(cacheRatio) > 0 {
			data["cache_ratio"] = cacheRatio
		}
		if len(createCacheRatio) > 0 {
			data["create_cache_ratio"] = createCacheRatio
		}
	case "hybrid":
		billingMode := Object{}
		billingExpr := Object{}
		modelRatio := Object{}
		compRatio := Object{}
		cacheRatio := Object{}
		createCacheRatio := Object{}
		for _, e := range bundle.Entries {
			if e.BillingMode == "tiered_expr" && e.BillingExpr != "" {
				billingMode[e.ModelName] = e.BillingMode
				billingExpr[e.ModelName] = e.BillingExpr
				continue
			}
			if e.ModelRatio != nil {
				modelRatio[e.ModelName] = jsonRatNumber(e.ModelRatio)
				compRatio[e.ModelName] = jsonRatNumber(e.CompletionRatio)
				if e.CacheRatio != nil {
					cacheRatio[e.ModelName] = jsonRatNumber(e.CacheRatio)
				}
				if e.CreateCacheRatio != nil {
					createCacheRatio[e.ModelName] = jsonRatNumber(e.CreateCacheRatio)
				}
			}
		}
		if len(modelRatio) > 0 {
			data["model_ratio"] = modelRatio
			data["completion_ratio"] = compRatio
		}
		if len(cacheRatio) > 0 {
			data["cache_ratio"] = cacheRatio
		}
		if len(createCacheRatio) > 0 {
			data["create_cache_ratio"] = createCacheRatio
		}
		if len(billingMode) > 0 {
			data["billing_mode"] = billingMode
			data["billing_expr"] = billingExpr
		}
	}
	return Object{
		"success": true,
		"message": "",
		"data":    data,
	}
}

func buildPricingListPayload(bundle *newAPIExportBundle) Object {
	items := make([]Object, 0, len(bundle.Entries))
	for _, e := range bundle.Entries {
		row := Object{
			"model_name":               e.ModelName,
			"quota_type":               0,
			"model_price":              0,
			"owner_by":                 e.PublisherID,
			"enable_groups":            []string{"default"},
			"supported_endpoint_types": []string{"openai"},
		}
		if e.DisplayName != "" {
			row["description"] = e.DisplayName
		}
		if e.ModelRatio != nil {
			row["model_ratio"] = jsonRatNumber(e.ModelRatio)
			row["completion_ratio"] = jsonRatNumber(e.CompletionRatio)
			if e.CacheRatio != nil {
				row["cache_ratio"] = jsonRatNumber(e.CacheRatio)
			}
			if e.CreateCacheRatio != nil {
				row["create_cache_ratio"] = jsonRatNumber(e.CreateCacheRatio)
			}
		} else {
			row["model_ratio"] = 0
			row["completion_ratio"] = 1
		}
		if e.BillingMode == "tiered_expr" && e.BillingExpr != "" {
			row["billing_mode"] = e.BillingMode
			row["billing_expr"] = e.BillingExpr
		}
		items = append(items, row)
	}
	return Object{
		"success": true,
		"message": "",
		"data":    items,
	}
}

func writeFormattedJSONFile(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

// ExportMaintainerCatalog writes a sanitized, credential-free public catalog baseline
// (sources, models, prices + exchange_rate) to catalogPath (e.g. data/catalog/catalog.json).
func (a *App) ExportMaintainerCatalog(catalogPath string) (Object, error) {
	publicKinds := []string{"sources", "models", "prices"}
	resources := []Resource{}
	counts := Object{}
	fixedTime := time.Now().UTC().Format(time.RFC3339)

	for _, kind := range publicKinds {
		rows, err := a.store.List(kind)
		if err != nil {
			return nil, err
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
		for _, r := range rows {
			cleanData := clone(r.Data)
			// Strip local-only evidence blob IDs or transient errors so public baseline stays self-contained
			delete(cleanData, "evidence_ids")
			delete(cleanData, "last_error")
			delete(cleanData, "locked")
			for _, profile := range object(cleanData, "capability_profiles") {
				for _, fact := range object(asCapabilityObject(profile), "fields") {
					delete(asCapabilityObject(fact), "evidence_id")
				}
			}
			if kind == "sources" {
				if str(cleanData, "origin") == "local" {
					continue
				}
				cleanData["origin"] = "bundled_baseline"
			}
			updatedAt := r.UpdatedAt
			if updatedAt == "" {
				updatedAt = fixedTime
			}
			resources = append(resources, Resource{
				ID:        r.ID,
				Kind:      kind,
				Version:   1,
				UpdatedAt: updatedAt,
				Data:      cleanData,
			})
		}
		counts[kind] = len(rows)
	}

	fxObj, err := a.getExchangeRate()
	if err != nil {
		return nil, err
	}

	fxOut := Object{
		"base":   "USD",
		"quote":  "CNY",
		"rate":   str(fxObj, "rate"),
		"source": str(fxObj, "source"),
	}
	if rates := object(fxObj, "rates"); len(rates) > 0 {
		fxOut["rates"] = clone(rates)
	}

	doc := Object{
		"schema_version": "1",
		"product_name":   "new-api-pricemap",
		"exported_at":    fixedTime,
		"exchange_rate":  fxOut,
		"resources":      a.store.Redact(resources),
	}

	if err := writeFormattedJSONFile(catalogPath, doc); err != nil {
		return nil, err
	}
	return Object{
		"path":      catalogPath,
		"total":     len(resources),
		"counts":    counts,
		"fx_rate":   str(fxObj, "rate"),
		"timestamp": fixedTime,
	}, nil
}

// LoadMaintainerCatalog loads sources, models, prices, and baseline exchange rate from catalogPath into App store.
func (a *App) LoadMaintainerCatalog(catalogPath string) error {
	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		return err
	}
	var doc struct {
		ExchangeRate Object     `json:"exchange_rate"`
		Resources    []Resource `json:"resources"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return err
	}

	if rateStr := strings.TrimSpace(str(doc.ExchangeRate, "rate")); rateStr != "" {
		if norm, e := normalizeFXRate(rateStr); e == nil {
			fxPayload := Object{
				"base":       "USD",
				"quote":      "CNY",
				"rate":       norm,
				"source":     str(doc.ExchangeRate, "source"),
				"manual":     false,
				"is_default": false,
				"updated_at": time.Now().UTC().Format(time.RFC3339),
			}
			if rates := object(doc.ExchangeRate, "rates"); len(rates) > 0 {
				fxPayload["rates"] = clone(rates)
			}
			_ = a.putExchangeRate(fxPayload)
		}
	}

	for _, r := range doc.Resources {
		if r.Kind != "sources" && r.Kind != "models" && r.Kind != "prices" {
			continue
		}
		if r.ID == "" {
			continue
		}
		if err := a.validate(r.Kind, r.ID, r.Data); err != nil {
			continue
		}
		existing, getErr := a.store.Get(r.Kind, r.ID)
		ver := int64(0)
		data := clone(r.Data)
		if getErr == nil {
			ver = existing.Version
			if r.Kind == "sources" {
				// Preserve fresher bundled recipe URLs & targets from data/source-recipes.json when
				// reloading an older catalog.json snapshot so upstream URL fixes take effect immediately.
				if str(existing.Data, "origin") == "bundled_baseline" {
					if bundledPricing := object(existing.Data, "pricing"); len(stringsFromField(bundledPricing, "urls")) > 0 {
						data["pricing"] = clone(bundledPricing)
					}
					if bundledRel := object(existing.Data, "release_dates"); len(stringsFromField(bundledRel, "urls")) > 0 {
						data["release_dates"] = clone(bundledRel)
					}
					if bundledHosts := stringsFromField(existing.Data, "allowed_hosts"); len(bundledHosts) > 0 {
						mergedHosts, _ := mergeUniqueStringList(stringsFromField(data, "allowed_hosts"), bundledHosts)
						if len(mergedHosts) > 0 {
							data["allowed_hosts"] = mergedHosts
						}
					}
				} else if mergedRel, changed := mergeBundledReleaseDates(object(data, "release_dates"), object(existing.Data, "release_dates")); changed {
					data["release_dates"] = mergedRel
				}
				if mergedTargets := mergeBundledSourceTargets(array(data, "targets"), array(existing.Data, "targets")); len(mergedTargets) > 0 {
					data["targets"] = mergedTargets
				}
			}
			if r.Kind == "models" {
				if str(data, "model_type") == "" && str(existing.Data, "model_type") != "" {
					data["model_type"] = str(existing.Data, "model_type")
				}
				if str(data, "released_at") == "" && str(existing.Data, "released_at") != "" {
					data["released_at"] = str(existing.Data, "released_at")
				}
				if existingAliases := stringsFromField(existing.Data, "aliases"); len(existingAliases) > 0 {
					mergedAliases, _ := mergeUniqueStringList(stringsFromField(data, "aliases"), existingAliases)
					if len(mergedAliases) > 0 {
						data["aliases"] = mergedAliases
					}
				}
				if existingProfiles := object(existing.Data, "capability_profiles"); len(existingProfiles) > 0 {
					mergeProfiles(data, existingProfiles, true)
				}
			}
		}
		if r.Kind == "models" && str(data, "released_at") == "" {
			oid := str(data, "official_id")
			sid := str(data, "source_id")
			dt := kit.ExtractDateFromModelID(oid)
			if dt == "" {
				dt = kit.LookupKnownReleaseDate(sid, oid)
			}
			if dt != "" {
				data["released_at"] = dt
			}
		}
		_, _ = a.store.Put(r.Kind, r.ID, data, ver)
	}
	return nil
}

// LoadPreviousCatalogSnapshot carries forward previously auto-archived rolling-alias checkpoints
// and fresher active official display_name/price state from an earlier published catalog snapshot
// (e.g. yesterday's data branch) so multi-generation in-place upgrades automatically retain every
// superseded checkpoint without requiring manual commits to main.
func (a *App) LoadPreviousCatalogSnapshot(prevCatalogPath string) error {
	raw, err := os.ReadFile(prevCatalogPath)
	if err != nil {
		return err
	}
	var doc struct {
		Resources []Resource `json:"resources"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return err
	}

	// Retain a copy of the previous published snapshot in memory so RefreshPublicSources can
	// fall back to yesterday's live data when an upstream source times out, without polluting
	// sources that refresh cleanly today.
	snapshotCopy := make([]Resource, 0, len(doc.Resources))
	for _, r := range doc.Resources {
		if (r.Kind == "models" || r.Kind == "prices") && r.ID != "" {
			snapshotCopy = append(snapshotCopy, Resource{Kind: r.Kind, ID: r.ID, Data: clone(r.Data)})
		}
	}
	a.mu.Lock()
	a.prevSnapshot = snapshotCopy
	a.mu.Unlock()

	pricesByModel := map[string][]Resource{}
	for _, r := range doc.Resources {
		if r.Kind == "prices" && r.ID != "" {
			if mid := str(r.Data, "model_id"); mid != "" {
				pricesByModel[mid] = append(pricesByModel[mid], r)
			}
		}
	}

	for _, r := range doc.Resources {
		if r.Kind != "models" || r.ID == "" {
			continue
		}
		if err := a.validate("models", r.ID, r.Data); err != nil {
			continue
		}
		// 1. Preserve any previously auto-archived rolling-alias checkpoints & their historical prices.
		if boolean(r.Data, "legacy") && str(r.Data, "archived_from_alias") != "" {
			if _, getErr := a.store.Get("models", r.ID); getErr == ErrNotFound {
				data := clone(r.Data)
				if profs := object(data, "capability_profiles"); len(profs) > 0 {
					for pk := range profs {
						if strings.HasPrefix(pk, "performance:") || strings.HasPrefix(pk, "speech_performance:") {
							delete(profs, pk)
						}
					}
					if len(profs) == 0 {
						delete(data, "capability_profiles")
					}
				}
				_, _ = a.store.Put("models", r.ID, data, 0)
			}
			for _, pr := range pricesByModel[r.ID] {
				if err := a.validate("prices", pr.ID, pr.Data); err != nil {
					continue
				}
				if _, getErr := a.store.Get("prices", pr.ID); getErr == ErrNotFound {
					_, _ = a.store.Put("prices", pr.ID, clone(pr.Data), 0)
				}
			}
			continue
		}

		// 2. Carry forward fresher active rolling-alias checkpoints (and auto-archive the older
		// baseline checkpoint if main's catalog.json was behind yesterday's data branch).
		if str(r.Data, "basis") == "channel" || boolean(r.Data, "legacy") {
			continue
		}
		prevDN := strings.TrimSpace(str(r.Data, "display_name"))
		if prevDN == "" {
			continue
		}
		existing, getErr := a.store.Get("models", r.ID)
		if getErr != nil || boolean(existing.Data, "locked") || str(existing.Data, "origin") == "local" || boolean(existing.Data, "legacy") {
			continue
		}
		oid := strings.TrimSpace(str(existing.Data, "official_id"))
		curDN := strings.TrimSpace(str(existing.Data, "display_name"))
		prevSeen := strings.TrimSpace(str(r.Data, "last_seen_at"))
		curSeen := strings.TrimSpace(str(existing.Data, "last_seen_at"))
		if prevSeen != "" && curSeen != "" && prevSeen <= curSeen {
			continue
		}
		if isRollingCheckpointUpgrade(oid, curDN, prevDN) {
			a.archiveSupersededCheckpoint(existing, prevDN)
			next := clone(existing.Data)
			next["display_name"] = prevDN
			if prevRel := kit.NormalizeReleaseDate(str(r.Data, "released_at")); prevRel != "" {
				next["released_at"] = prevRel
			}
			if prevSeen != "" {
				next["last_seen_at"] = prevSeen
			}
			_, _ = a.store.Put("models", existing.ID, next, existing.Version)
			for _, pr := range pricesByModel[r.ID] {
				if str(pr.Data, "basis") == "channel" || boolean(pr.Data, "legacy") {
					continue
				}
				if err := a.validate("prices", pr.ID, pr.Data); err != nil {
					continue
				}
				if oldP, gErr := a.store.Get("prices", pr.ID); gErr == nil && !boolean(oldP.Data, "locked") && str(oldP.Data, "origin") != "local" {
					_, _ = a.store.Put("prices", pr.ID, clone(pr.Data), oldP.Version)
				}
			}
		}
	}
	return nil
}

func isObsoletePerformanceTarget(tObj map[string]any) bool {
	role := str(Object(tObj), "role")
	u := strings.ToLower(strings.TrimSpace(str(Object(tObj), "url")))
	return role == "performance" && (u == "" || strings.Contains(u, "artificialanalysis.ai"))
}

// mergeBundledSourceTargets preserves fresh bundled targets from source-recipes.json when
// LoadMaintainerCatalog reloads older catalog.json source snapshots, while keeping any
// additional non-obsolete targets defined in the catalog.
func mergeBundledSourceTargets(catalogTargets, existingTargets []any) []any {
	out := make([]any, 0, len(existingTargets)+len(catalogTargets))
	seen := map[string]bool{}
	for _, rawT := range existingTargets {
		tObj, ok := rawT.(map[string]any)
		if !ok || isObsoletePerformanceTarget(tObj) {
			continue
		}
		id := str(Object(tObj), "id")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, clone(Object(tObj)))
	}
	for _, rawT := range catalogTargets {
		tObj, ok := rawT.(map[string]any)
		if !ok || isObsoletePerformanceTarget(tObj) {
			continue
		}
		id := str(Object(tObj), "id")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, clone(Object(tObj)))
	}
	return out
}

const prevSnapshotCarryoverReason = "最近一次刷新失败，已保留上一日最新快照"

// restoreSourceFromPreviousSnapshot restores fresher active models and prices for a source
// that failed/timed out during RefreshPublicSources from the previous published snapshot
// (e.g. yesterday's data branch), marking restored prices stale so temporary outages neither
// drop newly discovered models nor revert prices to an older static baseline in main.
// Multi-day outages preserve previously carried-forward snapshot prices while still excluding
// models that were retired/unconfirmed during a successful scrape.
func (a *App) restoreSourceFromPreviousSnapshot(sourceID string) int {
	a.mu.Lock()
	snap := a.prevSnapshot
	a.mu.Unlock()
	if len(snap) == 0 || sourceID == "" {
		return 0
	}

	prevModels := map[string]Resource{}
	prevPricesByModel := map[string][]Resource{}
	for _, r := range snap {
		if str(r.Data, "source_id") != sourceID {
			continue
		}
		switch r.Kind {
		case "models":
			if !boolean(r.Data, "legacy") && str(r.Data, "origin") == "collector" {
				prevModels[r.ID] = r
			}
		case "prices":
			if !boolean(r.Data, "legacy") && str(r.Data, "origin") == "collector" &&
				(!boolean(r.Data, "stale") || str(r.Data, "stale_reason") == prevSnapshotCarryoverReason) {
				if mid := str(r.Data, "model_id"); mid != "" {
					prevPricesByModel[mid] = append(prevPricesByModel[mid], r)
				}
			}
		}
	}
	if len(prevPricesByModel) == 0 {
		return 0
	}

	// Index existing observed_at per (lower official_id) for this source so we only carry
	// forward entries strictly fresher than the static baseline.
	existingModels, _ := a.store.List("models")
	existingPrices, _ := a.store.List("prices")
	existingModelOID := map[string]string{}
	for _, m := range existingModels {
		if str(m.Data, "source_id") == sourceID {
			existingModelOID[m.ID] = strings.ToLower(strings.TrimSpace(str(m.Data, "official_id")))
		}
	}
	freshestObsByOID := map[string]string{}
	for _, p := range existingPrices {
		if str(p.Data, "source_id") != sourceID || boolean(p.Data, "legacy") {
			continue
		}
		oidLow := existingModelOID[str(p.Data, "model_id")]
		if oidLow == "" {
			continue
		}
		obs := strings.TrimSpace(str(p.Data, "observed_at"))
		if obs > freshestObsByOID[oidLow] {
			freshestObsByOID[oidLow] = obs
		}
	}

	restored := 0
	for mid, pList := range prevPricesByModel {
		pm, hasModel := prevModels[mid]
		if !hasModel {
			continue
		}
		oidLow := strings.ToLower(strings.TrimSpace(str(pm.Data, "official_id")))
		if oidLow == "" {
			continue
		}
		if err := a.validate("models", pm.ID, pm.Data); err != nil {
			continue
		}

		// Determine if any previous non-stale price is strictly newer than what the store has.
		hasFresher := false
		for _, pr := range pList {
			obs := strings.TrimSpace(str(pr.Data, "observed_at"))
			if obs != "" && obs > freshestObsByOID[oidLow] {
				hasFresher = true
				break
			}
		}
		if !hasFresher {
			continue
		}

		modelData := clone(pm.Data)
		if profs := object(modelData, "capability_profiles"); len(profs) > 0 {
			for pk := range profs {
				if strings.HasPrefix(pk, "performance:") || strings.HasPrefix(pk, "speech_performance:") {
					delete(profs, pk)
				}
			}
			if len(profs) == 0 {
				delete(modelData, "capability_profiles")
			}
		}
		if existing, getErr := a.store.Get("models", pm.ID); getErr == ErrNotFound {
			if _, putErr := a.store.Put("models", pm.ID, modelData, 0); putErr != nil {
				continue
			}
		} else if getErr == nil && !boolean(existing.Data, "locked") && str(existing.Data, "origin") != "local" {
			if _, putErr := a.store.Put("models", pm.ID, modelData, existing.Version); putErr != nil {
				continue
			}
		}

		for _, pr := range pList {
			if err := a.validate("prices", pr.ID, pr.Data); err != nil {
				continue
			}
			pData := clone(pr.Data)
			pData["stale"] = true
			pData["stale_reason"] = prevSnapshotCarryoverReason
			if existing, getErr := a.store.Get("prices", pr.ID); getErr == ErrNotFound {
				if _, putErr := a.store.Put("prices", pr.ID, pData, 0); putErr == nil {
					restored++
				}
			} else if getErr == nil && !boolean(existing.Data, "locked") && str(existing.Data, "origin") != "local" {
				if _, putErr := a.store.Put("prices", pr.ID, pData, existing.Version); putErr == nil {
					restored++
				}
			}
		}
	}
	return restored
}

// RefreshPublicSources refreshes holiday calendars, USD/CNY exchange rate, OpenRouter
// (first, for standard-global-endpoint normalization & free specs), and enabled public sources
// concurrently, keeping existing baseline prices for any source that fails or times out.
func (a *App) RefreshPublicSources(ctx context.Context) Object {
	a.ensureAllCalendarsUpToDate(ctx)

	fxStatus := "kept_baseline"
	if fxObj, err := a.refreshExchangeRate(ctx); err == nil {
		fxStatus = "refreshed:" + str(fxObj, "rate")
	}

	sources, err := a.store.List("sources")
	if err != nil {
		return Object{"fx": fxStatus, "error": err.Error()}
	}

	var mu sync.Mutex
	succeeded := 0
	partial := []string{}
	failed := []string{}
	failedIDs := []string{}
	capSucceeded := 0
	capFailed := []string{}

	recordResult := func(src Resource, res any, rErr error) {
		mu.Lock()
		defer mu.Unlock()
		srcID := src.ID
		resObj := asCapabilityObject(res)
		status := str(resObj, "status")
		normCount := int(integer(resObj, "normalized_models"))
		errs := stringsFromField(resObj, "errors")
		errSummary := strings.Join(errs, "; ")

		if rErr != nil {
			failed = append(failed, srcID+": "+rErr.Error())
			failedIDs = append(failedIDs, srcID)
		} else if status == "failed" || (len(sourceURLsForRole(src, "pricing")) > 0 && normCount == 0) {
			msg := status
			if errSummary != "" {
				msg = errSummary
			} else if msg == "" {
				msg = "0 models normalized"
			}
			failed = append(failed, srcID+": "+msg)
			failedIDs = append(failedIDs, srcID)
		} else if status == "partial_failure" || status == "fetched_requires_extraction" {
			msg := status
			if errSummary != "" {
				msg += " (" + errSummary + ")"
			}
			partial = append(partial, srcID+": "+msg)
			succeeded++
		} else {
			succeeded++
		}

		// Record capability target outcomes directly from the single full refresh pass
		// (avoiding duplicate HTTP requests against every vendor's spec documentation).
		for _, rawT := range array(resObj, "targets") {
			tObj := asCapabilityObject(rawT)
			if str(tObj, "role") != "capabilities" {
				continue
			}
			tID := str(tObj, "target_id")
			tStatus := str(tObj, "status")
			tMatched := int(integer(tObj, "records_matched"))
			tErrs := stringsFromField(tObj, "errors")
			if tStatus == "normalized" || tMatched > 0 {
				capSucceeded++
			} else {
				detail := tStatus
				if detail == "" {
					detail = "0 specs matched"
				}
				if len(tErrs) > 0 {
					detail += " (" + strings.Join(tErrs, "; ") + ")"
				}
				capFailed = append(capFailed, srcID+"/"+tID+": "+detail)
			}
		}
	}

	// Refresh OpenRouter first so standard global endpoint normalization and fresh cache
	// are ready before overseas closed-source vendors cross-check.
	var openRouterBody string
	var openRouterEvID string
	var openRouterURL string
	hasOpenRouter := false
	for _, src := range sources {
		if src.ID == "openrouter" && boolean(src.Data, "enabled") {
			hasOpenRouter = true
			oCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
			oRes, rErr := a.refreshSource(oCtx, "ghpages-sync", "openrouter")
			cancel()
			recordResult(src, oRes, rErr)
			if rErr == nil {
				if urls := sourceURLsForRole(src, "pricing"); len(urls) > 0 {
					openRouterURL = urls[0]
				}
				row := a.store.db.QueryRow("SELECT id, body FROM evidence WHERE url LIKE '%openrouter.ai/api/v1/models%' ORDER BY checked_at DESC LIMIT 1")
				var bBytes []byte
				if scanErr := row.Scan(&openRouterEvID, &bBytes); scanErr == nil && len(bBytes) > 0 {
					openRouterBody = string(bBytes)
				}
			}
			break
		}
	}

	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for _, src := range sources {
		if !boolean(src.Data, "enabled") {
			continue
		}
		if hasOpenRouter && src.ID == "openrouter" {
			continue
		}
		srcCopy := src
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			sCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			sRes, rErr := a.refreshSource(sCtx, "ghpages-sync", srcCopy.ID)
			recordResult(srcCopy, sRes, rErr)
		}()
	}
	wg.Wait()

	restoredFromPrev := []string{}
	sort.Strings(failedIDs)
	for _, srcID := range failedIDs {
		if n := a.restoreSourceFromPreviousSnapshot(srcID); n > 0 {
			restoredFromPrev = append(restoredFromPrev, fmt.Sprintf("%s:%d", srcID, n))
		}
	}

	// Re-apply OpenRouter free capability & release-date enrichment once more against any newly discovered official models.
	orSpecsEnriched := 0
	if openRouterBody != "" {
		if n, eErr := a.enrichCapabilitiesFromOpenRouterBody(openRouterBody, openRouterURL, openRouterEvID); eErr == nil {
			orSpecsEnriched = n
		}
	}

	// Sync public per-provider LLM speed/latency leaderboard (Artificial Analysis Providers, no API key required).
	aaProvidersBench := a.SyncAAProvidersBenchmarks(ctx)

	// Sync public TTS/ASR latency, speed, WER & Elo leaderboards (AA, Coval, Cekura, HF Open ASR, TTS Arena V2; no API key required).
	speechBench := a.SyncSpeechBenchmarks(ctx)

	coverageGaps := a.summarizeOpenRouterCoverageGaps()

	sort.Strings(failed)
	sort.Strings(partial)
	sort.Strings(capFailed)
	summary := Object{
		"fx":                       fxStatus,
		"holidays_checked":         true,
		"succeeded":                succeeded,
		"partial":                  partial,
		"failed":                   failed,
		"capabilities_succeeded":   capSucceeded,
		"capabilities_failed":      capFailed,
		"openrouter_specs_updated": orSpecsEnriched,
		"aa_providers_benchmarks":  aaProvidersBench,
		"speech_benchmarks":        speechBench,
		"openrouter_coverage_gaps": coverageGaps,
	}
	if len(restoredFromPrev) > 0 {
		summary["restored_from_previous"] = restoredFromPrev
	}
	return summary
}

// summarizeOpenRouterCoverageGaps inspects OpenRouter channel models whose publisher matches
// a tracked official source, reporting any recent non-legacy models absent from official feeds
// so collector blindspots surface automatically in daily sync logs without polluting official prices.
func (a *App) summarizeOpenRouterCoverageGaps() Object {
	models, err := a.store.List("models")
	if err != nil {
		return Object{"count": 0}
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
	trackedOfficial := map[string]bool{}
	officialKeys := map[string]map[string]bool{}
	for _, m := range models {
		if str(m.Data, "basis") == "channel" {
			continue
		}
		sid := str(m.Data, "source_id")
		oid := strings.ToLower(strings.TrimSpace(str(m.Data, "official_id")))
		if sid == "" || oid == "" {
			continue
		}
		pub := normalizePublisherKey(str(m.Data, "publisher_id"))
		if pub == "" {
			pub = sid
		}
		trackedOfficial[pub] = true
		if officialKeys[pub] == nil {
			officialKeys[pub] = map[string]bool{}
		}
		officialKeys[pub][oid] = true
		for _, ck := range canonicalOpenRouterSpecKeys(pub, oid) {
			officialKeys[pub][ck] = true
		}
		if dn := strings.ToLower(strings.TrimSpace(str(m.Data, "display_name"))); dn != "" && !strings.ContainsAny(dn, " \t") {
			officialKeys[pub][dn] = true
			for _, ck := range canonicalOpenRouterSpecKeys(pub, dn) {
				officialKeys[pub][ck] = true
			}
		}
	}

	missing := []string{}
	seenMissing := map[string]bool{}
	for _, m := range models {
		if str(m.Data, "source_id") != "openrouter" || boolean(m.Data, "legacy") || boolean(m.Data, "stale") {
			continue
		}
		if orHasPrice[m.ID] && !orHasFreshPrice[m.ID] {
			continue
		}
		oid := strings.TrimSpace(str(m.Data, "official_id"))
		pub, bare, ok := resolveNamespacedVendorSlug(oid)
		if !ok || !trackedOfficial[pub] {
			continue
		}
		if isOpenWeightUnderClosedSourceVendor(pub, bare) {
			continue
		}
		bareLow := strings.ToLower(bare)
		if officialKeys[pub][bareLow] {
			continue
		}
		matched := false
		for _, ck := range canonicalOpenRouterSpecKeys(pub, bareLow) {
			if officialKeys[pub][ck] {
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		// Only alert on recently released models (2026+) to keep logs focused on actionable new launches.
		rel := str(m.Data, "released_at")
		if rel < "2026-06-01" {
			continue
		}
		label := fmt.Sprintf("%s (%s)", oid, rel)
		if !seenMissing[oid] {
			seenMissing[oid] = true
			missing = append(missing, label)
		}
	}
	sort.Strings(missing)
	sample := missing
	if len(sample) > 15 {
		sample = sample[:15]
	}
	return Object{
		"count":  len(missing),
		"sample": sample,
	}
}

func renderGitHubPagesIndexHTML(v1Base, v1Official, v1Active, hybrid, classicRatio *newAPIExportBundle, openData *PublicFeedSummary) string {
	genAt := html.EscapeString(v1Base.GeneratedAt)
	fx := html.EscapeString(v1Base.ExchangeRate)
	odOfficial := 0
	odActive := 0
	odChannel := 0
	odVendors := 0
	odSpecs := 0
	odPerf := 0
	odASR := 0
	odTTS := 0
	odTotalASR := 0
	odTotalTTS := 0
	odChannelASR := 0
	odChannelTTS := 0
	odActiveLLM := 0
	odTotalLLM := 0
	odSpeechPerf := 0
	if openData != nil {
		odOfficial = openData.OfficialModels
		odActive = openData.ActiveOfficialCount
		odChannel = openData.ChannelModels
		odVendors = openData.VendorCount
		odSpecs = openData.ModelsWithSpecs
		odPerf = openData.ModelsWithPerf
		odASR = openData.ActiveASRModels
		odTTS = openData.ActiveTTSModels
		odTotalASR = openData.ASRModels
		odTotalTTS = openData.TTSModels
		odChannelASR = openData.ChannelASRModels
		odChannelTTS = openData.ChannelTTSModels
		odActiveLLM = openData.ActiveLLMModels
		odTotalLLM = openData.LLMModels
		odSpeechPerf = openData.ModelsWithSpeechPerf
		if odActiveLLM == 0 && openData.ActiveOfficialCount > openData.ActiveASRModels+openData.ActiveTTSModels {
			odActiveLLM = openData.ActiveOfficialCount - openData.ActiveASRModels - openData.ActiveTTSModels
		}
		if odTotalLLM == 0 && openData.OfficialModels > openData.ASRModels+openData.TTSModels {
			odTotalLLM = openData.OfficialModels - openData.ASRModels - openData.TTSModels
		}
	}
	raw, err := pagesAssetsFS.ReadFile("pages_assets/site/index.html")
	if err != nil {
		panic(fmt.Sprintf("embedded pages_assets/site/index.html missing: %v", err))
	}
	replacer := strings.NewReplacer(
		"__GENERATED_AT__", genAt,
		"__FX_RATE__", fx,
		"__ACTIVE_OFFICIAL__", strconv.Itoa(odActive),
		"__TOTAL_OFFICIAL__", strconv.Itoa(odOfficial),
		"__ACTIVE_LLM__", strconv.Itoa(odActiveLLM),
		"__TOTAL_LLM__", strconv.Itoa(odTotalLLM),
		"__VENDOR_COUNT__", strconv.Itoa(odVendors),
		"__SPECS_COUNT__", strconv.Itoa(odSpecs),
		"__PERF_COUNT__", strconv.Itoa(odPerf),
		"__SPEECH_PERF_COUNT__", strconv.Itoa(odSpeechPerf),
		"__CHANNEL_COUNT__", strconv.Itoa(odChannel),
		"__OFFPEAK_COUNT__", strconv.Itoa(v1Base.OffpeakCount),
		"__ASR_COUNT__", strconv.Itoa(odASR),
		"__TTS_COUNT__", strconv.Itoa(odTTS),
		"__TOTAL_ASR__", strconv.Itoa(odTotalASR),
		"__TOTAL_TTS__", strconv.Itoa(odTotalTTS),
		"__CHANNEL_ASR__", strconv.Itoa(odChannelASR),
		"__CHANNEL_TTS__", strconv.Itoa(odChannelTTS),
		"__V1_BASE_TOTAL__", strconv.Itoa(v1Base.TotalModels),
		"__V1_ACTIVE_TOTAL__", strconv.Itoa(v1Active.TotalModels),
		"__HYBRID_TOTAL__", strconv.Itoa(hybrid.TotalModels),
		"__RATIO_TOTAL__", strconv.Itoa(classicRatio.TotalModels),
	)
	return replacer.Replace(string(raw))
}

// BuildGitHubPagesSite compiles all static New API upstream pricing endpoints, general-purpose
// Open Data feeds (/api/v1/*, CSV, PRICING.md), and landing page into outDir.
func (a *App) BuildGitHubPagesSite(outDir string, cnyPerUSDOverride string) (Object, error) {
	return a.BuildGitHubPagesSiteWithReport(outDir, cnyPerUSDOverride, nil)
}

// BuildGitHubPagesSiteWithReport builds the static site and attaches optional syncReport metadata.
func (a *App) BuildGitHubPagesSiteWithReport(outDir string, cnyPerUSDOverride string, syncReport Object) (Object, error) {
	if err := os.RemoveAll(outDir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(outDir, ".nojekyll"), []byte{}, 0o644); err != nil {
		return nil, err
	}

	buildVariant := func(mode, scope string, includeLegacy bool) (*newAPIExportBundle, error) {
		opts, err := a.resolveExportOptions(mode, scope, includeLegacy, cnyPerUSDOverride)
		if err != nil {
			return nil, err
		}
		return a.buildNewAPIExportBundle(opts)
	}

	v1Base, err := buildVariant("v1", "official", true)
	if err != nil {
		return nil, err
	}
	v1Official, err := buildVariant("v1", "official", true)
	if err != nil {
		return nil, err
	}
	v1Active, err := buildVariant("v1", "official", false)
	if err != nil {
		return nil, err
	}
	hybrid, err := buildVariant("hybrid", "official", true)
	if err != nil {
		return nil, err
	}
	classicRatio, err := buildVariant("ratio", "official", true)
	if err != nil {
		return nil, err
	}

	v1BasePayload := buildRatioConfigPayload(v1Base)
	v1OfficialPayload := buildRatioConfigPayload(v1Official)
	v1ActivePayload := buildRatioConfigPayload(v1Active)
	hybridPayload := buildRatioConfigPayload(hybrid)
	classicRatioPayload := buildRatioConfigPayload(classicRatio)
	pricingListPayload := buildPricingListPayload(v1Base)

	files := map[string]any{
		// Custom preset JSON endpoints
		"api/newapi/ratio_config-v1-base.json":              v1BasePayload,
		"llm-metadata/api/newapi/ratio_config-v1-base.json": v1BasePayload,
		"api/newapi/ratio_config-v1-official.json":          v1OfficialPayload,
		"api/newapi/ratio_config-v1-active.json":            v1ActivePayload,
		"api/newapi/ratio_config-hybrid.json":               hybridPayload,
		"api/newapi/ratio_config-ratio.json":                classicRatioPayload,
		"api/newapi/pricing.json":                           pricingListPayload,
		// Standard New API /api/ratio_config & /api/pricing endpoints (with and without .json)
		"api/ratio_config":      v1BasePayload,
		"api/ratio_config.json": v1BasePayload,
		"api/pricing":           pricingListPayload,
		"api/pricing.json":      pricingListPayload,
	}

	for rel, payload := range files {
		if err := writeFormattedJSONFile(filepath.Join(outDir, filepath.FromSlash(rel)), payload); err != nil {
			return nil, err
		}
	}

	// Build general-purpose Open Data feed (strictly without New API fields)
	openData, err := a.BuildPublicOpenDataFeed(outDir, cnyPerUSDOverride, syncReport)
	if err != nil {
		return nil, err
	}

	// Also export sanitized PriceMap catalog baseline into api/catalog/catalog.json
	if _, err := a.ExportMaintainerCatalog(filepath.Join(outDir, "api", "catalog", "catalog.json")); err != nil {
		return nil, err
	}

	manifest := Object{
		"product":       "new-api-pricemap",
		"generated_at":  v1Base.GeneratedAt,
		"exchange_rate": v1Base.ExchangeRate,
		"endpoints": Object{
			"v1_base":       "/api/newapi/ratio_config-v1-base.json",
			"v1_basellm":    "/llm-metadata/api/newapi/ratio_config-v1-base.json",
			"v1_official":   "/api/newapi/ratio_config-v1-official.json",
			"v1_active":     "/api/newapi/ratio_config-v1-active.json",
			"hybrid":        "/api/newapi/ratio_config-hybrid.json",
			"classic_ratio": "/api/newapi/ratio_config-ratio.json",
			"ratio_config":  "/api/ratio_config",
			"pricing":       "/api/pricing",
			"catalog":       "/api/catalog/catalog.json",
		},
		"open_data_endpoints": Object{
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
		"counts": Object{
			"total_models":               v1Base.TotalModels,
			"official_count":             v1Base.OfficialCount,
			"channel_count":              v1Base.ChannelCount,
			"legacy_count":               v1Base.LegacyCount,
			"offpeak_count":              v1Base.OffpeakCount,
			"active_only":                v1Active.TotalModels,
			"open_data_official":         openData.OfficialModels,
			"open_data_llm":              openData.LLMModels,
			"open_data_active_llm":       openData.ActiveLLMModels,
			"open_data_channels":         openData.ChannelModels,
			"open_data_channel_asr":      openData.ChannelASRModels,
			"open_data_channel_tts":      openData.ChannelTTSModels,
			"open_data_with_specs":       openData.ModelsWithSpecs,
			"open_data_with_perf":        openData.ModelsWithPerf,
			"open_data_with_speech_perf": openData.ModelsWithSpeechPerf,
			"open_data_tts":              openData.TTSModels,
			"open_data_asr":              openData.ASRModels,
			"open_data_active_tts":       openData.ActiveTTSModels,
			"open_data_active_asr":       openData.ActiveASRModels,
			"open_data_vendor_shards":    openData.VendorCount,
		},
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "api", "newapi", "manifest.json"), manifest); err != nil {
		return nil, err
	}

	indexHTML := renderGitHubPagesIndexHTML(v1Base, v1Official, v1Active, hybrid, classicRatio, openData)
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(indexHTML), 0o644); err != nil {
		return nil, err
	}

	if err := writeCloudflarePagesFiles(outDir); err != nil {
		return nil, err
	}

	return manifest, nil
}

// writeCloudflarePagesFiles emits _headers, _routes.json, and a lightweight Pages Function
// middleware (functions/_middleware.js) for Cloudflare Pages deployments from the data branch.
// GitHub Pages ignores these files harmlessly.
func writeCloudflarePagesFiles(outDir string) error {
	headersContent := `/*
  Access-Control-Allow-Origin: *
  Access-Control-Allow-Methods: GET, HEAD, OPTIONS
  X-Content-Type-Options: nosniff

/api/pricing
  Content-Type: application/json; charset=utf-8
  Cache-Control: public, max-age=300

/api/ratio_config
  Content-Type: application/json; charset=utf-8
  Cache-Control: public, max-age=300

/api/v1/*
  Cache-Control: public, max-age=300

/api/newapi/*
  Cache-Control: public, max-age=300

/PRICING.md
  Content-Type: text/markdown; charset=utf-8
  Cache-Control: public, max-age=300

/site/icons/*
  Cache-Control: public, max-age=86400

/favicon.svg
  Content-Type: image/svg+xml; charset=utf-8
  Cache-Control: public, max-age=86400

/favicon.ico
  Cache-Control: public, max-age=86400

/favicon-32x32.png
  Cache-Control: public, max-age=86400

/apple-touch-icon.png
  Cache-Control: public, max-age=86400

/site/*
  Cache-Control: public, max-age=300

/stats/*
  X-Robots-Tag: noindex, nofollow
  Cache-Control: public, max-age=300
`
	if err := os.WriteFile(filepath.Join(outDir, "_headers"), []byte(headersContent), 0o644); err != nil {
		return err
	}

	routesDoc := Object{
		"version": 1,
		"include": []string{
			"/",
			"/index.html",
			"/PRICING.md",
			"/api/*",
			"/llm-metadata/*",
		},
		"exclude": []string{},
	}
	if err := writeFormattedJSONFile(filepath.Join(outDir, "_routes.json"), routesDoc); err != nil {
		return err
	}

	middlewareJS := `function classifyFeed(pathname, method, status) {
  if (status >= 400 || (method !== "GET" && method !== "HEAD")) {
    return "probe";
  }
  if (
    pathname === "/api/v1/meta.json" ||
    pathname === "/api/v1/models.json" ||
    pathname === "/api/v1/models-active.json" ||
    pathname === "/api/v1/llm.json" ||
    pathname === "/api/v1/llm-active.json" ||
    pathname === "/api/v1/asr.json" ||
    pathname === "/api/v1/asr-active.json" ||
    pathname === "/api/v1/tts.json" ||
    pathname === "/api/v1/tts-active.json" ||
    pathname === "/api/v1/channels.json" ||
    pathname === "/api/v1/calendars.json" ||
    pathname === "/api/v1/pricing.csv" ||
    /^\/api\/v1\/vendors\/[a-z0-9-]+\.json$/i.test(pathname)
  ) {
    return "open_data";
  }
  if (
    pathname === "/api/ratio_config" ||
    pathname === "/api/ratio_config.json" ||
    pathname === "/api/pricing" ||
    pathname === "/api/pricing.json" ||
    /^\/api\/newapi\/[a-z0-9_.-]+\.json$/i.test(pathname) ||
    /^\/llm-metadata\/(?:api\/newapi\/)?[a-z0-9_.-]+\.json$/i.test(pathname)
  ) {
    return "new_api";
  }
  if (pathname.startsWith("/api/catalog/")) return "catalog";
  if (pathname === "/PRICING.md") return "markdown";
  if (pathname === "/" || pathname === "/index.html") return "landing";
  return "probe";
}

function classifyClient(ua) {
  const s = (ua || "").toLowerCase();
  if (!s) return "unknown";
  if (s.includes("new-api") || s.includes("one-api")) return "new_api";
  if (s.includes("curl/")) return "curl";
  if (s.includes("python") || s.includes("httpx") || s.includes("aiohttp")) return "python";
  if (s.includes("node") || s.includes("undici") || s.includes("deno") || s.includes("bun")) return "js_runtime";
  if (s.includes("go-http-client")) return "go";
  if (s.includes("bot") || s.includes("spider") || s.includes("crawler")) return "bot";
  if (s.includes("mozilla/") || s.includes("chrome/") || s.includes("safari/")) return "browser";
  return "other";
}

function classifyNetworkType(asnOrg, client) {
  const s = (asnOrg || "").toLowerCase();
  if (
    client === "bot" ||
    /censys|shodan|palo alto|netcraft|rapid7|binaryedge|stretchoid|shadowserver|internet measurement|zgrab|expanse|onyphe|bitsight|qualys|leakix|driftnet|alpha strike|criminalip|urlscan|uptimerobot|pingdom|datadog|new relic|statuscake|fofa|zoomeye|securitytrails|cyberscan|recyber/.test(s)
  ) {
    return "scanner";
  }
  if (!s || s === "unknown") return "unknown";
  if (
    /amazon|aws|google|microsoft|azure|hetzner|digitalocean|ovh|linode|akamai|vultr|choopa|contabo|oracle|alibaba|aliyun|tencent|huawei|byteplus|bytedance|cloudflare|fastly|fly\.io|render|railway|scaleway|upcloud|leaseweb|m247|datacamp|cogent|equinix|rackspace|softlayer|ibm|ionos|1&1|hostinger|namecheap|gcore|bunny|kamatera|frantech|buyvm|dedipath|quadranet|psychz|multacom|sharktech|zenlayer|ucloud|ksyun|baidu|vercel|netlify|heroku|racknerd|colocrossing|hostwinds|interserver|\bserver\b|\bhosting\b|datacenter|data center|\bvps\b|\bcloud\b/.test(s)
  ) {
    return "cloud";
  }
  return "isp";
}

export async function onRequest(context) {
  const { request, env, next } = context;
  if (request.method === "OPTIONS") {
    return new Response(null, {
      status: 204,
      headers: {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
        "Access-Control-Max-Age": "86400",
      },
    });
  }

  const url = new URL(request.url);
  const path = url.pathname;
  if (path === "/api/stats" || path === "/stats" || path === "/stats/" || path.startsWith("/stats/")) {
    return next();
  }
  const upstream = await next();

  const headers = new Headers(upstream.headers);
  headers.set("Access-Control-Allow-Origin", "*");
  headers.set("X-Content-Type-Options", "nosniff");
  if (path === "/api/pricing" || path === "/api/ratio_config") {
    headers.set("Content-Type", "application/json; charset=utf-8");
  } else if (path === "/PRICING.md") {
    headers.set("Content-Type", "text/markdown; charset=utf-8");
  }

  const ua = request.headers.get("user-agent") || "";
  if (ua.toLowerCase().includes("pricemap-verify")) {
    return new Response(upstream.body, {
      status: upstream.status,
      statusText: upstream.statusText,
      headers,
    });
  }

  const feed = classifyFeed(path, request.method, upstream.status);
  const client = classifyClient(ua);
  const country = request.cf?.country || "XX";
  const colo = request.cf?.colo || "";
  const asnOrg = String(request.cf?.asOrganization || "").trim().slice(0, 80) || "Unknown";
  const netType = classifyNetworkType(asnOrg, client);

  // Structured privacy-friendly log for Cloudflare Workers Logs (groupable by path/feed/client/country/org).
  console.log(
    JSON.stringify({
      event: "pricemap_request",
      path,
      feed,
      method: request.method,
      status: upstream.status,
      country,
      colo,
      client,
      asn_org: asnOrg,
      net_type: netType,
    })
  );

  // Optional Cloudflare Workers Analytics Engine hook if bound as PRICEMAP_ANALYTICS.
  try {
    env?.PRICEMAP_ANALYTICS?.writeDataPoint({
      blobs: [path, feed, country, client, String(upstream.status), asnOrg, netType],
      doubles: [1],
      indexes: [feed],
    });
  } catch {
    // Analytics must never break pricing responses.
  }

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers,
  });
}
`
	// Emit an explicit 404.html so Cloudflare Pages disables SPA fallback and returns real 404
	// status codes for non-existent scanner/probe paths instead of 200 index.html.
	notFoundHTML := `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta name="robots" content="noindex, nofollow" />
  <title>404 Not Found · PriceMap</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg?v=1" />
  <link rel="shortcut icon" href="/favicon.ico?v=1" />
  <style>
    body { margin: 0; font-family: system-ui, -apple-system, sans-serif; background: #f2f4f7; color: #0f172a; display: grid; place-items: center; min-height: 100vh; }
    main { background: #fff; border: 1px solid #dce3ee; border-radius: 8px; padding: 28px 32px; max-width: 440px; }
    h1 { margin: 0 0 8px; font-size: 20px; font-weight: 600; }
    p { margin: 0 0 16px; font-size: 14px; color: #4b5563; line-height: 1.5; }
    a { color: #1d5fbf; text-decoration: none; font-size: 14px; font-weight: 500; }
    a:hover { text-decoration: underline; }
  </style>
</head>
<body>
  <main>
    <h1>404 · 路径不存在</h1>
    <p>该地址不是有效的 PriceMap 公开数据接口。完整端点清单请访问主索引页。</p>
    <a href="/">返回 PriceMap 公开价格站</a>
  </main>
</body>
</html>
`
	if err := os.WriteFile(filepath.Join(outDir, "404.html"), []byte(notFoundHTML), 0o644); err != nil {
		return err
	}
	fnDir := filepath.Join(outDir, "functions")
	if err := os.MkdirAll(fnDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(fnDir, "_middleware.js"), []byte(middlewareJS), 0o644); err != nil {
		return err
	}

	return fs.WalkDir(pagesAssetsFS, "pages_assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, "pages_assets")
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" || rel == "site/index.html" {
			return nil
		}
		if strings.HasPrefix(rel, "site/favicon") || rel == "site/apple-touch-icon.png" {
			raw, err := pagesAssetsFS.ReadFile(p)
			if err != nil {
				return err
			}
			base := strings.TrimPrefix(rel, "site/")
			return os.WriteFile(filepath.Join(outDir, base), raw, 0o644)
		}
		dst := filepath.Join(outDir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		raw, err := pagesAssetsFS.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, raw, 0o644)
	})
}
