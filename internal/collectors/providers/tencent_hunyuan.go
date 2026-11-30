package providers

import (
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type TencentHunyuanProvider struct{}

func init() {
	collectors.Register(&TencentHunyuanProvider{})
}

func (p *TencentHunyuanProvider) ID() string   { return "tencent-hunyuan" }
func (p *TencentHunyuanProvider) Name() string { return "腾讯混元" }

func (p *TencentHunyuanProvider) DefaultURLs() []string {
	return []string{
		"https://cloud.tencent.com/document/product/1823/130055",
	}
}

func (p *TencentHunyuanProvider) AllowedHosts() []string {
	return []string{"cloud.tencent.com", "tencent.com"}
}

func (p *TencentHunyuanProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no table rows found")
	}

	type hunyuanAcc struct {
		displayName string
		baseCond    string
		comps       map[string]collectors.ExtractedComponent
		peakWins    []kit.TimeWindow
		offpeakWins []kit.TimeWindow
		schedNote   string
	}

	var pagePeakWins, pageOffpeakWins []kit.TimeWindow
	var pageSchedNote string
	for _, line := range strings.Split(kit.ReadableText(body), "\n") {
		clean := strings.TrimSpace(kit.CleanTableCell(line))
		if clean == "" {
			continue
		}
		if !(strings.Contains(clean, "空闲") || strings.Contains(clean, "闲时") || strings.Contains(clean, "高峰") || strings.Contains(clean, "峰谷")) {
			continue
		}
		ws := kit.ParseTimeWindowsFromText(clean)
		if len(ws) == 0 {
			continue
		}
		if strings.Contains(clean, "空闲") || strings.Contains(clean, "闲时") {
			pageOffpeakWins = append(pageOffpeakWins, ws...)
			if pageSchedNote == "" {
				pageSchedNote = clean
			}
		} else if strings.Contains(clean, "高峰") {
			pagePeakWins = append(pagePeakWins, ws...)
			if pageSchedNote == "" {
				pageSchedNote = clean
			}
		}
	}

	globalSeen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		headerJoin := strings.ToLower(strings.Join(table[0], " "))
		if len(table) > 2 && strings.Contains(strings.Join(table[1], " "), "推理输入") {
			headerJoin += " " + strings.ToLower(strings.Join(table[1], " "))
		}
		// Skip provisioned throughput (KTPM), monthly subscription, or fine-tuning tables
		if strings.Contains(headerJoin, "ktpm") ||
			strings.Contains(headerJoin, "元/个/月") ||
			strings.Contains(headerJoin, "精调") ||
			strings.Contains(headerJoin, "批量推理") ||
			strings.Contains(headerJoin, "batch") {
			continue
		}

		dispCol := -1
		idCol := -1
		condCol := -1
		peakCol := -1
		inCol := -1
		outCol := -1
		cacheReadCol := -1
		cacheWriteCol := -1

		// Inspect up to 2 header rows in case of merged multi-row thead
		headerRows := 1
		if len(table) > 2 && (strings.Contains(table[1][0], "模型") || strings.Contains(strings.Join(table[1], " "), "输入")) {
			headerRows = 2
		}
		maxHCols := len(table[0])
		for hr := 0; hr < headerRows; hr++ {
			if len(table[hr]) > maxHCols {
				maxHCols = len(table[hr])
			}
		}
		for idx := 0; idx < maxHCols; idx++ {
			var parts []string
			for hr := 0; hr < headerRows; hr++ {
				if idx < len(table[hr]) {
					parts = append(parts, kit.CleanTableCell(table[hr][idx]))
				}
			}
			hl := strings.ToLower(strings.Join(parts, " "))
			switch {
			case dispCol == -1 && strings.Contains(hl, "模型名称"):
				dispCol = idx
			case idCol == -1 && (strings.Contains(hl, "调用参数") || strings.Contains(hl, "model")):
				idCol = idx
			case condCol == -1 && (strings.Contains(hl, "条件") || strings.Contains(hl, "上下文") || strings.Contains(hl, "区间")):
				condCol = idx
			case peakCol == -1 && (strings.Contains(hl, "峰谷") || strings.Contains(hl, "时段")):
				peakCol = idx
			case cacheWriteCol == -1 && strings.Contains(hl, "缓存写入") && !strings.Contains(hl, "1h") && !strings.Contains(hl, "24h"):
				cacheWriteCol = idx
			case cacheReadCol == -1 && (strings.Contains(hl, "缓存命中") || strings.Contains(hl, "缓存读取")):
				cacheReadCol = idx
			case inCol == -1 && strings.Contains(hl, "输入") && !strings.Contains(hl, "缓存") && !strings.Contains(hl, "条件") && !strings.Contains(hl, "长度"):
				inCol = idx
			case outCol == -1 && strings.Contains(hl, "输出") && !strings.Contains(hl, "长度"):
				outCol = idx
			}
		}

		if idCol == -1 || inCol == -1 {
			continue
		}

		tableAcc := map[string]*hunyuanAcc{}
		var tableOrder []string

		for _, row := range table[headerRows:] {
			if kit.IsSeparatorRow(row) || len(row) <= idCol || len(row) <= inCol {
				continue
			}
			dispName := ""
			if dispCol >= 0 && dispCol < len(row) {
				dispName = stripParenNote(row[dispCol])
			}
			rawModelIDs := row[idCol]
			if rawModelIDs == "" || rawModelIDs == "-" || strings.Contains(rawModelIDs, "调用参数") || strings.Contains(dispName, "模型名称") {
				continue
			}

			lowerRaw := strings.ToLower(rawModelIDs)
			lowerDisp := strings.ToLower(dispName)
			if strings.Contains(dispName, "视频") || strings.Contains(dispName, "图生") || strings.Contains(dispName, "生图") ||
				strings.Contains(rawModelIDs, "视频") || strings.Contains(rawModelIDs, "图生") || strings.Contains(rawModelIDs, "生图") ||
				strings.Contains(lowerRaw, "speech") || strings.Contains(lowerRaw, "tts") || strings.Contains(lowerRaw, "dubbing") ||
				strings.Contains(lowerRaw, "music") || strings.Contains(lowerRaw, "voice") || strings.Contains(lowerRaw, "kling") ||
				strings.Contains(lowerRaw, "vidu") || strings.Contains(lowerRaw, "wand") || strings.Contains(lowerRaw, "image") ||
				strings.Contains(lowerDisp, "speech") || strings.Contains(lowerDisp, "tts") || strings.Contains(lowerDisp, "dubbing") ||
				strings.Contains(lowerDisp, "music") || strings.Contains(lowerDisp, "voice") || strings.Contains(lowerDisp, "kling") ||
				strings.Contains(lowerDisp, "vidu") || strings.Contains(lowerDisp, "wand") {
				continue
			}

			inCell := row[inCol]
			if strings.Contains(inCell, "秒") || strings.Contains(inCell, "字") || strings.Contains(inCell, "张") || strings.Contains(inCell, "次") {
				continue
			}
			inAmt, ok := kit.ExtractPriceAmount(inCell)
			if !ok || inAmt == "" {
				continue
			}
			if inVal, _ := strconv.ParseFloat(inAmt, 64); inVal > 100 {
				continue
			}

			outAmt := ""
			if outCol >= 0 && outCol < len(row) {
				outCell := row[outCol]
				if !strings.Contains(outCell, "秒") && !strings.Contains(outCell, "字") && !strings.Contains(outCell, "张") && !strings.Contains(outCell, "次") {
					outAmt, _ = kit.ExtractPriceAmount(outCell)
				}
			}

			cacheReadAmt := ""
			if cacheReadCol >= 0 && cacheReadCol < len(row) {
				cacheReadAmt, _ = kit.ExtractPriceAmount(row[cacheReadCol])
			}
			cacheWriteAmt := ""
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				cacheWriteAmt, _ = kit.ExtractPriceAmount(row[cacheWriteCol])
			}

			cond := ""
			if condCol >= 0 && condCol < len(row) {
				cond = strings.TrimSpace(row[condCol])
			}
			isOffpeak := false
			var rowPeakWins, rowOffpeakWins []kit.TimeWindow
			rowSchedNote := ""
			if peakCol >= 0 && peakCol < len(row) {
				pk := row[peakCol]
				if strings.Contains(pk, "空闲") || strings.Contains(pk, "闲时") || strings.Contains(pk, "谷") {
					isOffpeak = true
				}
				if ws := kit.ParseTimeWindowsFromText(pk); len(ws) > 0 {
					if isOffpeak {
						rowOffpeakWins = ws
					} else {
						rowPeakWins = ws
					}
					rowSchedNote = kit.CleanTableCell(pk)
				}
			}

			lines := strings.FieldsFunc(rawModelIDs, func(c rune) bool {
				return c == '\n' || c == '\r' || c == ' ' || c == ',' || c == '、'
			})

			for _, rawID := range lines {
				modelID := stripParenNote(strings.TrimPrefix(strings.TrimSpace(rawID), "\ufeff"))
				if !kit.IsValidModelID(modelID) || globalSeen[modelID] {
					continue
				}

				acc, exists := tableAcc[modelID]
				if !exists {
					dn := dispName
					if dn == "" || dn == "-" {
						dn = modelID
					}
					acc = &hunyuanAcc{
						displayName: dn,
						baseCond:    cond,
						comps:       map[string]collectors.ExtractedComponent{},
					}
					tableAcc[modelID] = acc
					tableOrder = append(tableOrder, modelID)
				} else if cond != acc.baseCond {
					// Keep only the first (lowest/standard) context tier, while still merging peak + off-peak of that base tier
					continue
				}

				setComp := func(dim, amt string) {
					if amt != "" && acc.comps[dim].Amount == "" {
						acc.comps[dim] = collectors.ExtractedComponent{
							Dimension: dim,
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						}
					}
				}

				if isOffpeak {
					setComp("input_offpeak", inAmt)
					setComp("output_offpeak", outAmt)
					setComp("cache_read_offpeak", cacheReadAmt)
					acc.offpeakWins = append(acc.offpeakWins, rowOffpeakWins...)
				} else {
					setComp("input", inAmt)
					setComp("output", outAmt)
					setComp("cache_read", cacheReadAmt)
					setComp("cache_write", cacheWriteAmt)
					acc.peakWins = append(acc.peakWins, rowPeakWins...)
				}
				if rowSchedNote != "" && acc.schedNote == "" {
					acc.schedNote = rowSchedNote
				}
			}
		}

		dimOrder := []string{"input", "input_offpeak", "cache_write", "cache_read", "cache_read_offpeak", "output", "output_offpeak"}
		for _, id := range tableOrder {
			acc := tableAcc[id]
			if acc.comps["input"].Amount == "" {
				continue
			}
			var comps []collectors.ExtractedComponent
			hasOffpeak := false
			for _, d := range dimOrder {
				if c, ok := acc.comps[d]; ok && c.Amount != "" {
					if strings.HasSuffix(d, "_offpeak") {
						hasOffpeak = true
					}
					comps = append(comps, c)
				}
			}
			globalSeen[id] = true
			var conditions map[string]any
			if strings.TrimSpace(acc.baseCond) != "" {
				conditions = map[string]any{"source_condition": acc.baseCond}
			}
			var sched map[string]any
			if hasOffpeak {
				peakWins := kit.NormalizeTimeWindows(acc.peakWins)
				if len(peakWins) == 0 && len(acc.offpeakWins) > 0 {
					peakWins = kit.ComplementDailyWindows(acc.offpeakWins)
				}
				if len(peakWins) == 0 && len(pagePeakWins) > 0 {
					peakWins = kit.NormalizeTimeWindows(pagePeakWins)
				}
				if len(peakWins) == 0 && len(pageOffpeakWins) > 0 {
					peakWins = kit.ComplementDailyWindows(pageOffpeakWins)
				}
				if len(peakWins) > 0 {
					note := acc.schedNote
					if note == "" {
						note = pageSchedNote
					}
					sched = kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
						Timezone:          "Asia/Shanghai",
						PeakDayMode:       "everyday",
						PeakWindows:       peakWins,
						DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(comps),
						SourceNote:        note,
					})
				}
			}
			models = append(models, collectors.ExtractedModel{
				Conditions:  conditions,
				Schedule:    sched,
				OfficialID:  id,
				DisplayName: acc.displayName,
				Currency:    "CNY",
				Components:  comps,
			})
		}
	}

	return models, nil
}
