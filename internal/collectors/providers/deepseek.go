package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type DeepSeekProvider struct{}

func init() {
	collectors.Register(&DeepSeekProvider{})
}

func (p *DeepSeekProvider) ID() string   { return "deepseek" }
func (p *DeepSeekProvider) Name() string { return "DeepSeek" }

func (p *DeepSeekProvider) DefaultURLs() []string {
	return []string{"https://api-docs.deepseek.com/zh-cn/quick_start/pricing.md"}
}

func (p *DeepSeekProvider) AllowedHosts() []string {
	return []string{"api-docs.deepseek.com", "api.deepseek.com"}
}

func (p *DeepSeekProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	tables = append(tables, kit.ExtractHTMLTables(body)...)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no tables found in pricing page")
	}

	var models []collectors.ExtractedModel
	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		if len(header) >= 3 {
			h0 := strings.ToUpper(kit.CleanTableCell(header[0]))
			if h0 == "MODEL" || h0 == "模型" || strings.HasPrefix(h0, "模型") {
				parsed := p.parseDeepSeekTable(table, body)
				if len(parsed) > 0 {
					models = p.appendFootnoteLegacyModels(body, parsed)
					break
				}
			}
		}
	}

	seen := map[string]bool{}
	for _, m := range models {
		seen[strings.ToLower(strings.TrimSpace(m.OfficialID))] = true
	}
	models = append(models, parseDeepSeekSpeechTables(tables, seen)...)

	if len(models) > 0 {
		return models, nil
	}

	return nil, collectors.FormatError(p.ID(), "no DeepSeek models extracted")
}

func parseDeepSeekSpeechTables(tables [][][]string, seen map[string]bool) []collectors.ExtractedModel {
	var out []collectors.ExtractedModel
	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		apiCol, unitCol, listCol, promoCol := -1, -1, -1, -1
		defaultCurrency := "USD"
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if strings.Contains(hl, "计费") || strings.Contains(hl, "刊例") || strings.Contains(hl, "折扣") || strings.Contains(hl, "价格") {
				defaultCurrency = "CNY"
			}
			switch {
			case apiCol == -1 && (hl == "api" || hl == "项目" || hl == "服务"):
				apiCol = idx
			case unitCol == -1 && (strings.Contains(hl, "计费单位") || strings.Contains(hl, "unit")):
				unitCol = idx
			case promoCol == -1 && (strings.Contains(hl, "折扣") || strings.Contains(hl, "优惠") || strings.Contains(hl, "discount") || strings.Contains(hl, "promo")):
				promoCol = idx
			case listCol == -1 && (strings.Contains(hl, "刊例") || strings.Contains(hl, "价格") || strings.Contains(hl, "price")):
				listCol = idx
			}
		}
		if apiCol < 0 || unitCol < 0 || (listCol < 0 && promoCol < 0) {
			continue
		}
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= apiCol || len(row) <= unitCol {
				continue
			}
			apiCell := strings.ToLower(kit.CleanTableCell(row[apiCol]))
			unitCell := strings.ToLower(kit.CleanTableCell(row[unitCol]))

			var officialID, displayName, modelType string
			switch {
			case strings.Contains(apiCell, "语音合成") || strings.Contains(apiCell, "tts") || strings.Contains(apiCell, "text-to-speech"):
				officialID, displayName, modelType = "deepseek-tts", "DeepSeek TTS", "tts"
			case strings.Contains(apiCell, "语音识别") || strings.Contains(apiCell, "asr") || strings.Contains(apiCell, "speech-to-text"):
				officialID, displayName, modelType = "deepseek-asr", "DeepSeek ASR", "asr"
			default:
				continue
			}
			if seen[officialID] {
				continue
			}

			var unit, unitSize string
			switch {
			case (strings.Contains(unitCell, "10,000") || strings.Contains(unitCell, "10000") || strings.Contains(unitCell, "万")) &&
				(strings.Contains(unitCell, "字符") || strings.Contains(unitCell, "char")):
				unit, unitSize = "character", "10000"
			case (strings.Contains(unitCell, "百万") || strings.Contains(unitCell, "1m") || strings.Contains(unitCell, "1,000,000")) &&
				(strings.Contains(unitCell, "字符") || strings.Contains(unitCell, "char")):
				unit, unitSize = "character", "1000000"
			case strings.Contains(unitCell, "小时") || strings.Contains(unitCell, "hour") || strings.Contains(unitCell, "hr"):
				unit, unitSize = "hour", "1"
			case strings.Contains(unitCell, "分钟") || strings.Contains(unitCell, "minute") || strings.Contains(unitCell, "min"):
				unit, unitSize = "minute", "1"
			default:
				continue
			}

			var listAmt, promoAmt, rawPriceCell string
			if listCol >= 0 && listCol < len(row) {
				if amt, ok := kit.ExtractAnyPriceAmount(row[listCol]); ok {
					listAmt = amt
					rawPriceCell = row[listCol]
				}
			}
			if promoCol >= 0 && promoCol < len(row) {
				if amt, ok := kit.ExtractAnyPriceAmount(row[promoCol]); ok {
					promoAmt = amt
					rawPriceCell = row[promoCol]
				}
			}
			activeAmt := promoAmt
			if activeAmt == "" {
				activeAmt = listAmt
			}
			if activeAmt == "" {
				continue
			}

			currency := defaultCurrency
			if strings.Contains(rawPriceCell, "$") {
				currency = "USD"
			} else if strings.Contains(rawPriceCell, "元") || strings.Contains(rawPriceCell, "¥") || strings.Contains(rawPriceCell, "￥") {
				currency = "CNY"
			}

			var ext map[string]any
			if promoAmt != "" && listAmt != "" && promoAmt != listAmt {
				sym := "¥"
				if currency == "USD" {
					sym = "$"
				}
				ext = map[string]any{
					"standard_rate": sym + listAmt,
					"billing_note":  "限时折扣价（刊例价 " + sym + listAmt + "）",
				}
			}

			seen[officialID] = true
			out = append(out, collectors.ExtractedModel{
				ModelType:       modelType,
				OfficialID:      officialID,
				DisplayName:     displayName,
				Currency:        currency,
				ExtendedPricing: ext,
				Components: []collectors.ExtractedComponent{{
					Dimension: "input",
					Amount:    activeAmt,
					UnitSize:  unitSize,
					Unit:      unit,
				}},
			})
		}
	}
	return out
}

func parseDeepSeekScheduleFromDoc(body string, comps []collectors.ExtractedComponent) map[string]any {
	text := body
	if strings.Contains(body, "<html") || strings.Contains(body, "<table") {
		text = kit.ReadableText(body)
	}

	var ruleLine string
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(kit.CleanTableCell(rawLine))
		if line == "" {
			continue
		}
		low := strings.ToLower(line)
		hasPeakHint := strings.Contains(line, "高峰时段") || strings.Contains(line, "空闲时段") ||
			strings.Contains(low, "peak hours") || strings.Contains(low, "off-peak")
		if hasPeakHint && len(kit.ParseTimeWindowsFromText(line)) > 0 {
			ruleLine = line
			break
		}
	}
	if ruleLine == "" {
		return nil
	}

	low := strings.ToLower(ruleLine)
	tz := "Asia/Shanghai"
	if strings.Contains(low, "utc") && !strings.Contains(low, "utc+8") && !strings.Contains(ruleLine, "北京时间") && !strings.Contains(low, "beijing") {
		tz = "UTC"
	}

	dayMode := "everyday"
	switch {
	case strings.Contains(ruleLine, "周一至周五") || strings.Contains(ruleLine, "工作日") ||
		strings.Contains(low, "monday through friday") || strings.Contains(low, "monday to friday") ||
		strings.Contains(low, "mon-fri"):
		dayMode = "workdays"
	case strings.Contains(ruleLine, "周末为高峰"):
		dayMode = "weekends"
	}

	excludeHolidays := strings.Contains(ruleLine, "法定节假日") || strings.Contains(ruleLine, "节假日") ||
		strings.Contains(low, "public holiday")

	// Split clauses so we prefer windows from the peak clause; if only an off-peak clause carries windows, complement them.
	clauses := strings.FieldsFunc(ruleLine, func(r rune) bool {
		return r == '；' || r == ';' || r == '。' || r == '.'
	})
	var peakWins []kit.TimeWindow
	var offpeakWins []kit.TimeWindow
	for _, cl := range clauses {
		ws := kit.ParseTimeWindowsFromText(cl)
		if len(ws) == 0 {
			continue
		}
		clLow := strings.ToLower(cl)
		if strings.Contains(cl, "高峰") || (strings.Contains(clLow, "peak") && !strings.Contains(clLow, "off-peak")) {
			peakWins = append(peakWins, ws...)
		} else if strings.Contains(cl, "空闲") || strings.Contains(cl, "闲时") || strings.Contains(clLow, "off-peak") {
			offpeakWins = append(offpeakWins, ws...)
		}
	}
	if len(peakWins) == 0 && len(offpeakWins) > 0 {
		peakWins = kit.ComplementDailyWindows(offpeakWins)
	}
	if len(peakWins) == 0 {
		peakWins = kit.ParseTimeWindowsFromText(ruleLine)
	}
	if len(peakWins) == 0 {
		return nil
	}

	calID := ""
	if excludeHolidays {
		calID = kit.CNPublicHolidaysCalendarID
	}
	return kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
		Timezone:          tz,
		PeakDayMode:       dayMode,
		PeakWindows:       peakWins,
		ExcludeHolidays:   excludeHolidays,
		CalendarID:        calID,
		DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(comps),
		SourceNote:        ruleLine,
	})
}

func (p *DeepSeekProvider) parseDeepSeekTable(table [][]string, body string) []collectors.ExtractedModel {
	header := table[0]
	h0 := kit.CleanTableCell(header[0])
	defaultCurrency := "USD"
	if strings.Contains(h0, "模型") {
		defaultCurrency = "CNY"
	}

	firstModelCol := -1
	var colOrder []int
	modelCols := map[int]string{}
	modelVersions := map[int]string{}

	for idx := 1; idx < len(header); idx++ {
		cell := kit.CleanTableCell(header[idx])
		if cell == "" || strings.EqualFold(cell, "MODEL") || cell == "模型" {
			continue
		}
		if idxP := strings.Index(cell, "("); idxP > 0 {
			cell = strings.TrimSpace(cell[:idxP])
		}
		if idxP := strings.Index(cell, "（"); idxP > 0 {
			cell = strings.TrimSpace(cell[:idxP])
		}
		if cell != "" && kit.IsValidModelID(cell) {
			if firstModelCol == -1 {
				firstModelCol = idx
			}
			colOrder = append(colOrder, idx)
			modelCols[idx] = strings.ToLower(cell)
		}
	}

	if len(modelCols) == 0 || firstModelCol == -1 {
		return nil
	}

	type priceSet struct {
		currency        string
		inputPeak       string
		inputOffpeak    string
		outputPeak      string
		outputOffpeak   string
		cacheHitPeak    string
		cacheHitOffpeak string
	}
	modelPrices := map[int]*priceSet{}
	for _, colIdx := range colOrder {
		modelPrices[colIdx] = &priceSet{currency: defaultCurrency}
	}

	prevPrefix := make([]string, firstModelCol)

	for _, row := range table[1:] {
		if kit.IsSeparatorRow(row) || len(row) <= firstModelCol {
			continue
		}

		// Maintain carried-down prefix labels for merged cells in Markdown or HTML tables
		for i := 0; i < firstModelCol && i < len(row); i++ {
			clean := kit.CleanTableCell(row[i])
			if clean != "" {
				if prevPrefix[i] != clean {
					prevPrefix[i] = clean
					for j := i + 1; j < firstModelCol; j++ {
						prevPrefix[j] = ""
					}
				}
			}
		}

		label := strings.ToUpper(strings.Join(prevPrefix, " "))

		// Capture model version row for clean DisplayName (e.g. DeepSeek-V4.1-Flash-1017)
		if strings.Contains(label, "MODEL VERSION") || strings.Contains(label, "模型版本") {
			for _, colIdx := range colOrder {
				if colIdx < len(row) {
					ver := kit.CleanTableCell(row[colIdx])
					if ver != "" && ver != "-" {
						modelVersions[colIdx] = ver
					}
				}
			}
			continue
		}

		if !strings.Contains(label, "PRICING") &&
			!strings.Contains(label, "TOKEN") &&
			!strings.Contains(label, "价格") &&
			!strings.Contains(label, "缓存") &&
			!strings.Contains(label, "百万") {
			continue
		}
		if strings.Contains(label, "MAX OUTPUT") ||
			strings.Contains(label, "输出长度") ||
			strings.Contains(label, "CONTEXT") ||
			strings.Contains(label, "上下文") ||
			strings.Contains(label, "CONCURRENCY") ||
			strings.Contains(label, "并发") {
			continue
		}

		isOffpeak := strings.Contains(label, "OFF-PEAK") || strings.Contains(label, "空闲") || strings.Contains(label, "谷")
		isCacheHit := strings.Contains(label, "CACHE HIT") || strings.Contains(label, "缓存命中")
		isCacheMiss := strings.Contains(label, "CACHE MISS") || strings.Contains(label, "缓存未命中")
		isInput := strings.Contains(label, "INPUT") || strings.Contains(label, "输入")
		isOutput := strings.Contains(label, "OUTPUT") || strings.Contains(label, "输出")

		for _, colIdx := range colOrder {
			if colIdx >= len(row) {
				continue
			}
			rawCell := row[colIdx]
			amt, ok := kit.ExtractPriceAmount(rawCell)
			if !ok {
				continue
			}

			ps := modelPrices[colIdx]
			if strings.Contains(rawCell, "$") {
				ps.currency = "USD"
			} else if strings.Contains(rawCell, "元") || strings.Contains(rawCell, "¥") || strings.Contains(rawCell, "￥") {
				ps.currency = "CNY"
			}

			if isCacheHit {
				if isOffpeak {
					ps.cacheHitOffpeak = amt
				} else {
					ps.cacheHitPeak = amt
				}
			} else if isOutput {
				if isOffpeak {
					ps.outputOffpeak = amt
				} else {
					ps.outputPeak = amt
				}
			} else if isInput || isCacheMiss {
				if isOffpeak {
					ps.inputOffpeak = amt
				} else {
					ps.inputPeak = amt
				}
			}
		}
	}

	var result []collectors.ExtractedModel
	for _, colIdx := range colOrder {
		rawID := modelCols[colIdx]
		ps := modelPrices[colIdx]
		if ps.inputPeak == "" && ps.outputPeak == "" {
			continue
		}

		var comps []collectors.ExtractedComponent
		if ps.inputPeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    ps.inputPeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if ps.inputOffpeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input_offpeak",
				Amount:    ps.inputOffpeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if ps.cacheHitPeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    ps.cacheHitPeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if ps.cacheHitOffpeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read_offpeak",
				Amount:    ps.cacheHitOffpeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if ps.outputPeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    ps.outputPeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if ps.outputOffpeak != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output_offpeak",
				Amount:    ps.outputOffpeak,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}

		dispName := rawID
		if ver := modelVersions[colIdx]; ver != "" {
			dispName = ver
		}

		var schedule map[string]any
		if ps.inputOffpeak != "" || ps.outputOffpeak != "" || ps.cacheHitOffpeak != "" {
			schedule = parseDeepSeekScheduleFromDoc(body, comps)
		}

		result = append(result, collectors.ExtractedModel{
			OfficialID:  rawID,
			DisplayName: dispName,
			Currency:    ps.currency,
			Schedule:    schedule,
			Components:  comps,
		})
	}

	return result
}

var deepSeekBacktickIDRe = regexp.MustCompile("`([A-Za-z0-9._-]+)`")

func formatDeepSeekLegacyDisplayName(id string) string {
	parts := strings.Split(strings.TrimSpace(id), "-")
	for i, part := range parts {
		low := strings.ToLower(part)
		switch {
		case low == "deepseek":
			parts[i] = "DeepSeek"
		case strings.HasPrefix(low, "v") && len(low) > 1 && low[1] >= '0' && low[1] <= '9':
			parts[i] = "V" + low[1:]
		case strings.HasPrefix(low, "r") && len(low) > 1 && low[1] >= '0' && low[1] <= '9':
			parts[i] = "R" + low[1:]
		case len(low) > 0:
			parts[i] = strings.ToUpper(low[:1]) + low[1:]
		}
	}
	return strings.Join(parts, "-")
}

func (p *DeepSeekProvider) appendFootnoteLegacyModels(body string, models []collectors.ExtractedModel) []collectors.ExtractedModel {
	var flashBase *collectors.ExtractedModel
	seen := make(map[string]bool, len(models))
	for i := range models {
		low := strings.ToLower(strings.TrimSpace(models[i].OfficialID))
		seen[low] = true
		if low == "deepseek-flash" {
			flashBase = &models[i]
		}
	}
	if flashBase == nil {
		return models
	}

	targetVer := strings.TrimSpace(flashBase.DisplayName)
	if targetVer == "" || strings.EqualFold(targetVer, flashBase.OfficialID) {
		targetVer = "deepseek-flash"
	}
	note := "DeepSeek 官方旧模型名（仍可调用，现由 " + targetVer + " 提供服务并按 Flash 价格计费）"

	for _, line := range strings.Split(body, "\n") {
		lowLine := strings.ToLower(line)
		if !strings.Contains(line, "旧模型名") &&
			!strings.Contains(lowLine, "legacy model") &&
			!strings.Contains(lowLine, "old model") &&
			!strings.Contains(lowLine, "deprecated model") {
			continue
		}
		matches := deepSeekBacktickIDRe.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			cand := strings.ToLower(strings.TrimSpace(m[1]))
			if !strings.HasPrefix(cand, "deepseek-") || !kit.IsValidModelID(cand) || seen[cand] {
				continue
			}
			seen[cand] = true
			comps := make([]collectors.ExtractedComponent, len(flashBase.Components))
			copy(comps, flashBase.Components)
			models = append(models, collectors.ExtractedModel{
				OfficialID:  cand,
				DisplayName: formatDeepSeekLegacyDisplayName(cand),
				Currency:    flashBase.Currency,
				Schedule:    flashBase.Schedule,
				Components:  comps,
				Legacy:      true,
				LegacyNote:  note,
			})
		}
	}
	return models
}

var (
	reDeepSeekDateHeading = regexp.MustCompile(`(?i)(?:Date:\s*|id="date-)(202\d-\d{2}-\d{2})`)
	reDeepSeekIDMention   = regexp.MustCompile(`(?i)\b(deepseek-[a-z0-9._-]+)\b`)
)

func (p *DeepSeekProvider) DefaultReleaseURLs() []string {
	return []string{"https://api-docs.deepseek.com/updates"}
}

func (p *DeepSeekProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	text := body
	if strings.Contains(body, "<h2") || strings.Contains(body, "<html") {
		text = kit.ReadableText(body)
	}
	matches := reDeepSeekDateHeading.FindAllStringSubmatchIndex(text, -1)
	for idx, loc := range matches {
		dateStr := kit.NormalizeReleaseDate(text[loc[2]:loc[3]])
		if dateStr == "" {
			continue
		}
		end := len(text)
		if idx+1 < len(matches) {
			end = matches[idx+1][0]
		}
		section := text[loc[1]:end]
		for _, m := range reDeepSeekIDMention.FindAllStringSubmatch(section, -1) {
			id := strings.ToLower(strings.TrimSpace(m[1]))
			if id == "deepseek-api" || id == "deepseek-app" || !kit.IsValidModelID(id) {
				continue
			}
			out[id] = kit.MergeReleaseDate(out[id], dateStr)
		}
	}
	return out, nil
}
