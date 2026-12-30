package providers

import (
	"encoding/json"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type BytedanceArkProvider struct{}

func init() {
	collectors.Register(&BytedanceArkProvider{})
}

func (p *BytedanceArkProvider) ID() string   { return "bytedance-ark" }
func (p *BytedanceArkProvider) Name() string { return "火山方舟 / 豆包 Seed" }

func (p *BytedanceArkProvider) DefaultURLs() []string {
	return []string{
		"https://docs.volcengine.com/docs/ark/model-pricing?lang=zh",
		"https://www.volcengine.com/docs/6561/1359370",
	}
}

func (p *BytedanceArkProvider) AllowedHosts() []string {
	return []string{"docs.volcengine.com", "www.volcengine.com", "ark.cn-beijing.volces.com"}
}

// extractVolcengineRouterMDContent extracts the embedded Markdown document from
// docs.volcengine.com's window._ROUTER_DATA SSR payload, which is present even
// when Volcengine omits SSR HTML <table> elements.
func extractVolcengineRouterMDContent(body string) string {
	idx := strings.Index(body, "window._ROUTER_DATA")
	if idx < 0 {
		return ""
	}
	start := strings.IndexByte(body[idx:], '{')
	if start < 0 {
		return ""
	}
	dec := json.NewDecoder(strings.NewReader(body[idx+start:]))
	var root any
	if err := dec.Decode(&root); err != nil {
		return ""
	}
	md := findLargestMDContent(root)
	if md == "" {
		return ""
	}
	md = strings.ReplaceAll(md, `\-`, "-")
	md = strings.ReplaceAll(md, `\_`, "_")
	md = strings.ReplaceAll(md, "<br>", " ")
	md = strings.ReplaceAll(md, "<br/>", " ")
	md = strings.ReplaceAll(md, "<br />", " ")
	return md
}

func findLargestMDContent(v any) string {
	best := ""
	var walk func(any)
	walk = func(node any) {
		switch x := node.(type) {
		case map[string]any:
			if raw, ok := x["MDContent"].(string); ok && len(raw) > len(best) {
				best = raw
			}
			for _, child := range x {
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(v)
	return best
}

// filterVolcengineStandardMarkdownSections keeps standard online inference and vector
// embedding sections so low-latency, low-priority, batch, video, image, 3D, and fine-tuning
// tables cannot pollute standard token pricing.
func filterVolcengineStandardMarkdownSections(md string) string {
	var out strings.Builder
	include := true
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			heading := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			switch {
			case strings.Contains(heading, "低延迟"),
				strings.Contains(heading, "低优"),
				strings.Contains(heading, "批量推理"),
				strings.Contains(heading, "TPM"),
				strings.Contains(heading, "视频生成"),
				strings.Contains(heading, "图片生成"),
				strings.Contains(heading, "3D"),
				strings.Contains(heading, "模型精调"),
				strings.Contains(heading, "精调"),
				strings.Contains(heading, "模型单元"),
				strings.Contains(heading, "Managed Agents"),
				strings.Contains(heading, "工具及插件"),
				strings.Contains(heading, "知识库"),
				strings.Contains(heading, "版权"),
				strings.Contains(heading, "Plan"):
				include = false
			case strings.Contains(heading, "大语言模型"),
				strings.Contains(heading, "在线推理（常规）"),
				strings.Contains(heading, "在线推理(常规)"),
				strings.Contains(heading, "向量模型"):
				include = true
			}
		}
		if include {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func parseVolcengineSpeechPricing(md string) []collectors.ExtractedModel {
	type spec struct {
		officialID  string
		displayName string
		modelType   string
	}
	mapService := func(raw string, isLegacy bool) ([]spec, bool) {
		clean := kit.CleanTableCell(raw)
		switch {
		case strings.Contains(clean, "豆包语音合成模型3.0") || strings.Contains(strings.ToLower(clean), "doubao-seed-tts-3.0"):
			return []spec{{"doubao-seed-tts-3-0", "Doubao-Seed-TTS-3.0", "tts"}}, true
		case strings.Contains(clean, "豆包语音合成模型2.0") || strings.Contains(strings.ToLower(clean), "doubao-seed-tts-2.0"):
			return []spec{{"doubao-seed-tts-2-0", "Doubao-Seed-TTS-2.0", "tts"}}, true
		case strings.Contains(clean, "豆包流式语音识别模型2.0") && strings.Contains(clean, "2.5"):
			return []spec{
				{"doubao-seed-asr-2-0-streaming", "Doubao-Seed-ASR-2.0 Streaming", "asr"},
				{"doubao-seed-asr-2-5-streaming", "Doubao-Seed-ASR-2.5 Streaming", "asr"},
			}, true
		case strings.Contains(clean, "豆包流式语音识别模型2.5"):
			return []spec{{"doubao-seed-asr-2-5-streaming", "Doubao-Seed-ASR-2.5 Streaming", "asr"}}, true
		case strings.Contains(clean, "豆包流式语音识别模型2.0"):
			return []spec{{"doubao-seed-asr-2-0-streaming", "Doubao-Seed-ASR-2.0 Streaming", "asr"}}, true
		case strings.Contains(clean, "豆包录音文件识别模型2.0") && strings.Contains(clean, "2.5"):
			return []spec{
				{"doubao-seed-asr-2-0", "Doubao-Seed-ASR-2.0", "asr"},
				{"doubao-seed-asr-2-5", "Doubao-Seed-ASR-2.5", "asr"},
			}, true
		case strings.Contains(clean, "豆包录音文件识别模型2.5"):
			return []spec{{"doubao-seed-asr-2-5", "Doubao-Seed-ASR-2.5", "asr"}}, true
		case strings.Contains(clean, "豆包录音文件识别模型2.0"):
			return []spec{{"doubao-seed-asr-2-0", "Doubao-Seed-ASR-2.0", "asr"}}, true
		case isLegacy && clean == "大模型语音合成":
			return []spec{{"ve-tts", "豆包大模型语音合成", "tts"}}, true
		case isLegacy && clean == "大模型流式语音识别":
			return []spec{{"seedasr-streaming", "豆包大模型流式语音识别", "asr"}}, true
		case isLegacy && strings.HasPrefix(clean, "大模型录音文件识别（标准版）"):
			return []spec{{"seedasr-auc", "豆包大模型录音文件识别（标准版）", "asr"}}, true
		}
		return nil, false
	}

	var out []collectors.ExtractedModel
	seen := map[string]bool{}
	isLegacy := false
	inPayg := false
	hasStreaming25SharedNote := strings.Contains(md, "豆包流式语音识别模型2.0和2.5两个版本模型同价") ||
		strings.Contains(md, "豆包流式语音识别模型2.0/2.5") ||
		strings.Contains(md, "豆包流式语音识别模型2.0 / 2.5")
	var tableLines []string

	flushTable := func() {
		if len(tableLines) < 3 {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			svcCol, itemCol, priceCol := -1, -1, -1
			for idx, h := range header {
				hl := strings.ToLower(kit.CleanTableCell(h))
				switch {
				case strings.Contains(hl, "商品服务"):
					svcCol = idx
				case strings.Contains(hl, "计费项"):
					itemCol = idx
				case strings.Contains(hl, "单价"):
					priceCol = idx
				}
			}
			if svcCol < 0 || priceCol < 0 {
				continue
			}
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= svcCol || len(row) <= priceCol {
					continue
				}
				svcName := kit.CleanTableCell(row[svcCol])
				if svcName == "" {
					continue
				}
				if itemCol >= 0 && itemCol < len(row) {
					itemTxt := kit.CleanTableCell(row[itemCol])
					if itemTxt != "" && !strings.Contains(itemTxt, "API调用") {
						continue
					}
				}
				specs, ok := mapService(svcName, isLegacy)
				if !ok {
					continue
				}
				if hasStreaming25SharedNote && len(specs) == 1 && specs[0].officialID == "doubao-seed-asr-2-0-streaming" {
					specs = append(specs, spec{"doubao-seed-asr-2-5-streaming", "Doubao-Seed-ASR-2.5 Streaming", "asr"})
				}
				priceCell := kit.CleanTableCell(row[priceCol])
				amt, okAmt := kit.ExtractAnyPriceAmount(priceCell)
				if !okAmt {
					continue
				}
				var unit, unitSize string
				switch {
				case strings.Contains(priceCell, "元/万字符") || strings.Contains(priceCell, "元/万字"):
					unit, unitSize = "character", "10000"
				case strings.Contains(priceCell, "元/百万字符"):
					unit, unitSize = "character", "1000000"
				case strings.Contains(priceCell, "元/小时"):
					unit, unitSize = "hour", "1"
				case strings.Contains(priceCell, "元/分钟"):
					unit, unitSize = "minute", "1"
				case strings.Contains(priceCell, "元/秒"):
					unit, unitSize = "second", "1"
				default:
					continue
				}
				for _, sp := range specs {
					if seen[sp.officialID] {
						continue
					}
					seen[sp.officialID] = true
					out = append(out, collectors.ExtractedModel{
						ModelType:   sp.modelType,
						OfficialID:  sp.officialID,
						DisplayName: sp.displayName,
						Currency:    "CNY",
						Legacy:      isLegacy,
						Components: []collectors.ExtractedComponent{{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  unitSize,
							Unit:      unit,
						}},
					})
				}
			}
		}
	}

	for _, line := range strings.Split(md, "\n") {
		tr := strings.TrimSpace(line)
		if strings.HasPrefix(tr, "#") {
			flushTable()
			heading := strings.TrimSpace(strings.TrimLeft(tr, "#"))
			if strings.HasPrefix(tr, "# ") {
				if strings.Contains(heading, "历史模型价格") {
					isLegacy = true
				}
				inPayg = false
			} else if strings.HasPrefix(tr, "## ") {
				inPayg = strings.Contains(heading, "按调用后付费")
			}
			continue
		}
		if inPayg && strings.HasPrefix(tr, "|") {
			tableLines = append(tableLines, tr)
		} else if len(tableLines) > 0 {
			flushTable()
		}
	}
	flushTable()
	return out
}

func (p *BytedanceArkProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var tables [][][]string
	if mdContent := extractVolcengineRouterMDContent(body); mdContent != "" {
		if strings.Contains(url, "/docs/6561/") || strings.Contains(mdContent, "豆包语音合成模型") {
			if speech := parseVolcengineSpeechPricing(mdContent); len(speech) > 0 {
				return speech, nil
			}
		}
		filtered := filterVolcengineStandardMarkdownSections(mdContent)
		tables = kit.ExtractMarkdownTables(filtered)
	}
	if len(tables) == 0 && (strings.Contains(url, "/docs/6561/") || strings.Contains(body, "豆包语音合成模型")) {
		if speech := parseVolcengineSpeechPricing(body); len(speech) > 0 {
			return speech, nil
		}
	}
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
	}
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		condCol := -1
		inputCol := -1
		outputCol := -1
		cacheCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			isNonAudio := strings.Contains(hl, "非音频") || (!strings.Contains(hl, "音频") && !strings.Contains(hl, "图片输入"))
			if modelCol == -1 && (strings.Contains(hl, "模型") || hl == "model") && !strings.Contains(hl, "说明") && !strings.Contains(hl, "基础模型") {
				modelCol = idx
			} else if condCol == -1 && (strings.Contains(hl, "条件") || strings.Contains(hl, "区间")) {
				condCol = idx
			} else if (strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache hit")) && isNonAudio {
				if cacheCol == -1 {
					cacheCol = idx
				}
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "条件") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "token数") && !strings.Contains(hl, "区间") && !strings.Contains(hl, "图片") && !strings.Contains(hl, "存储") && isNonAudio {
				if inputCol == -1 {
					inputCol = idx
				}
			} else if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "图片") && isNonAudio {
				if outputCol == -1 {
					outputCol = idx
				}
			}
		}

		if modelCol == -1 || (inputCol == -1 && outputCol == -1) {
			continue
		}

		lastModelIdx := -1
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			// Handle continuation rows for time-of-use (高峰时段 following 空闲时段).
			if rawModel == "" && lastModelIdx >= 0 && condCol >= 0 && condCol < len(row) {
				cond := kit.CleanTableCell(row[condCol])
				if strings.Contains(cond, "高峰") {
					// Promote standard input/output/cache_read to peak rates and move prior off-peak rates.
					prev := &models[lastModelIdx]
					var nextComps []collectors.ExtractedComponent
					for _, c := range prev.Components {
						switch c.Dimension {
						case "input":
							c.Dimension = "input_offpeak"
						case "output":
							c.Dimension = "output_offpeak"
						case "cache_read":
							c.Dimension = "cache_read_offpeak"
						}
						nextComps = append(nextComps, c)
					}
					if inputCol >= 0 && inputCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "input", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					if outputCol >= 0 && outputCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "output", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					if cacheCol >= 0 && cacheCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "cache_read", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					prev.Components = nextComps
				}
				continue
			}
			lastModelIdx = -1

			if rawModel == "" || strings.Contains(rawModel, "模型") || strings.Contains(rawModel, "说明") {
				continue
			}
			if idx := strings.Index(rawModel, "（"); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if fields := strings.Fields(rawModel); len(fields) > 0 {
				rawModel = fields[0]
			}
			rawDisplay := strings.TrimSpace(rawModel)
			officialID := strings.ToLower(rawDisplay)
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}
			// Skip pure image/video/3D models or empty strings
			lowerOfficial := officialID
			if strings.Contains(rawDisplay, "生图") || strings.Contains(rawDisplay, "视频") ||
				strings.Contains(lowerOfficial, "seedream") || strings.Contains(lowerOfficial, "seevideo") ||
				strings.Contains(lowerOfficial, "seedance") || strings.Contains(lowerOfficial, "seed3d") ||
				strings.Contains(lowerOfficial, "image") || strings.Contains(lowerOfficial, "video") ||
				strings.Contains(lowerOfficial, "3d") || strings.Contains(lowerOfficial, "gen2") ||
				officialID == "\u200b" || officialID == "/" {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					if val, _ := strconv.ParseFloat(amt, 64); val <= 100 {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					if val, _ := strconv.ParseFloat(amt, 64); val <= 100 {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: rawDisplay,
					Currency:    "CNY",
					Components:  comps,
				})
				if condCol >= 0 && condCol < len(row) && strings.Contains(kit.CleanTableCell(row[condCol]), "空闲") {
					lastModelIdx = len(models) - 1
				}
			}
		}
	}

	return models, nil
}
