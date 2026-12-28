package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type AlibabaQwenProvider struct{}

func init() {
	collectors.Register(&AlibabaQwenProvider{})
}

func (p *AlibabaQwenProvider) ID() string   { return "alibaba-qwen" }
func (p *AlibabaQwenProvider) Name() string { return "阿里百炼 / Qwen" }

func (p *AlibabaQwenProvider) DefaultURLs() []string {
	return []string{"https://help.aliyun.com/zh/model-studio/model-pricing"}
}

func (p *AlibabaQwenProvider) AllowedHosts() []string {
	return []string{"help.aliyun.com", "dashscope.aliyuncs.com"}
}

func isNonSpeechDisallowedHeader(hl string) bool {
	for _, kw := range []string{
		"/首", "元/首", "每首", "按首",
		"/张", "元/张", "每张", "按张",
		"/次", "元/次", "每次", "按次",
		"/个", "元/个", "/幅", "元/幅", "/条", "元/条",
		"复刻",
	} {
		if strings.Contains(hl, kw) {
			return true
		}
	}
	return false
}

func classifyAlibabaSpeechModel(lowerID string) string {
	switch {
	case strings.Contains(lowerID, "-asr"),
		strings.HasPrefix(lowerID, "paraformer"),
		strings.HasPrefix(lowerID, "fun-asr"),
		strings.HasPrefix(lowerID, "sensevoice"),
		strings.HasPrefix(lowerID, "gummy"):
		return "asr"
	case strings.Contains(lowerID, "-tts"),
		strings.HasPrefix(lowerID, "cosyvoice"),
		strings.HasPrefix(lowerID, "sambert"),
		strings.HasPrefix(lowerID, "minimax/speech-"):
		return "tts"
	default:
		return ""
	}
}

func detectAlibabaUnit(headerCell, valueCell string) (unit, unitSize string, ok bool) {
	vl := strings.ToLower(kit.CleanTableCell(valueCell))
	hl := strings.ToLower(kit.CleanTableCell(headerCell))
	// Prefer explicit unit in cell text when present.
	switch {
	case strings.Contains(vl, "百万") && strings.Contains(vl, "token"):
		return "token", "1000000", true
	case strings.Contains(vl, "千") && strings.Contains(vl, "token"):
		return "token", "1000", true
	case strings.Contains(vl, "百万字符"):
		return "character", "1000000", true
	case strings.Contains(vl, "万字符"):
		return "character", "10000", true
	case strings.Contains(vl, "/秒") || strings.Contains(vl, "元/秒") || strings.Contains(vl, "每秒"):
		return "second", "1", true
	case strings.Contains(vl, "/分钟") || strings.Contains(vl, "元/分钟") || strings.Contains(vl, "每分钟"):
		return "minute", "1", true
	case strings.Contains(vl, "/小时") || strings.Contains(vl, "元/小时") || strings.Contains(vl, "每小时"):
		return "hour", "1", true
	case strings.Contains(vl, "/张") || strings.Contains(vl, "/幅") || strings.Contains(vl, "/首") || strings.Contains(vl, "/次"):
		return "", "", false
	}
	// Fall back to column header unit.
	switch {
	case strings.Contains(hl, "百万字符"):
		return "character", "1000000", true
	case strings.Contains(hl, "万字符"):
		return "character", "10000", true
	case strings.Contains(hl, "/秒") || strings.Contains(hl, "元/秒") || strings.Contains(hl, "每秒"):
		return "second", "1", true
	case strings.Contains(hl, "/分钟") || strings.Contains(hl, "元/分钟") || strings.Contains(hl, "每分钟"):
		return "minute", "1", true
	case strings.Contains(hl, "/小时") || strings.Contains(hl, "元/小时") || strings.Contains(hl, "每小时"):
		return "hour", "1", true
	case strings.Contains(hl, "千") && strings.Contains(hl, "token"):
		return "token", "1000", true
	case strings.Contains(hl, "千"):
		return "token", "1000", true
	default:
		return "token", "1000000", true
	}
}

func (p *AlibabaQwenProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		// Also try markdown if help.aliyun serves markdown
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no HTML or Markdown tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		regionCol := -1
		inputCol := -1
		outputCol := -1
		cacheCol := -1
		cacheWriteCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && (strings.Contains(hl, "模型") || hl == "model") && !strings.Contains(hl, "参考") && !strings.Contains(hl, "说明") {
				modelCol = idx
			}
			if regionCol == -1 && (strings.Contains(hl, "部署范围") || strings.Contains(hl, "服务地域") || strings.Contains(hl, "地域")) {
				regionCol = idx
			}
			if isNonSpeechDisallowedHeader(hl) {
				continue
			}
			if (strings.Contains(hl, "输入") || strings.Contains(hl, "input") || strings.Contains(hl, "语音合成单价")) && !strings.Contains(hl, "数") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "范围") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "条件") {
				if strings.Contains(hl, "缓存") {
					if strings.Contains(hl, "写入") || strings.Contains(hl, "创建") {
						if cacheWriteCol == -1 {
							cacheWriteCol = idx
						}
					} else if cacheCol == -1 {
						cacheCol = idx
					}
				} else if inputCol == -1 && !strings.Contains(hl, "图片") && !strings.Contains(hl, "音频") && !strings.Contains(hl, "视频") {
					inputCol = idx
				}
			}
			if (strings.Contains(hl, "缓存") || strings.Contains(hl, "cache")) && (strings.Contains(hl, "写入") || strings.Contains(hl, "创建") || strings.Contains(hl, "write")) {
				if cacheWriteCol == -1 {
					cacheWriteCol = idx
				}
			}
			if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "数") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "范围") && !strings.Contains(hl, "模态") {
				if outputCol == -1 && !strings.Contains(hl, "图片") && !strings.Contains(hl, "视频") {
					outputCol = idx
				}
			}
		}

		if modelCol == -1 || (inputCol == -1 && outputCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			if regionCol >= 0 && regionCol < len(row) {
				reg := row[regionCol]
				if (strings.Contains(reg, "国际") || strings.Contains(reg, "美国") || strings.Contains(reg, "新加坡") || strings.Contains(reg, "弗吉尼亚") || strings.Contains(reg, "欧盟")) &&
					!strings.Contains(reg, "中国内地") && !strings.Contains(reg, "北京") && !strings.Contains(reg, "全球") {
					continue
				}
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.Contains(rawModel, "模型名称") {
				continue
			}
			words := strings.Fields(rawModel)
			if len(words) == 0 {
				continue
			}
			officialID := words[0]
			if idx := strings.Index(officialID, "（"); idx > 0 {
				officialID = officialID[:idx]
			}
			if idx := strings.Index(officialID, "("); idx > 0 {
				officialID = officialID[:idx]
			}
			officialID = strings.TrimSpace(strings.TrimSuffix(officialID, "*"))
			lowerID := strings.ToLower(officialID)
			modelType := classifyAlibabaSpeechModel(lowerID)

			if !kit.IsValidModelID(officialID) || seen[officialID] ||
				strings.Contains(officialID, "思考模式") || strings.Contains(officialID, "视频") || strings.Contains(officialID, "音频") || strings.Contains(officialID, "语音") || strings.Contains(officialID, "图生") ||
				officialID == "MiniMax/MiniMax-M3" || officialID == "无声视频" || strings.Contains(officialID, "输入") || strings.Contains(officialID, "输出") ||
				strings.HasPrefix(lowerID, "wan2") || strings.HasPrefix(lowerID, "wanx") || strings.HasPrefix(lowerID, "vidu") || strings.HasPrefix(lowerID, "pixverse") || strings.HasPrefix(lowerID, "happyhorse") || strings.HasPrefix(lowerID, "happyshrimp") || strings.HasPrefix(lowerID, "kling") || strings.HasPrefix(lowerID, "fun-music") || strings.Contains(lowerID, "music") ||
				strings.Contains(lowerID, "virtualmodel") || strings.Contains(lowerID, "video") || strings.Contains(lowerID, "image") {
				continue
			}
			if modelType == "" && (strings.Contains(lowerID, "realtime") || strings.Contains(lowerID, "audio") || strings.Contains(lowerID, "speech")) {
				continue
			}

			var comps []collectors.ExtractedComponent
			extractAmt := kit.ExtractPriceAmount
			if modelType != "" {
				extractAmt = kit.ExtractAnyPriceAmount
			}
			if inputCol >= 0 && inputCol < len(row) {
				cell := row[inputCol]
				if !strings.Contains(cell, "免费体验") && !strings.Contains(cell, "不计费") {
					if unit, uSize, okU := detectAlibabaUnit(header[inputCol], cell); okU {
						if modelType != "" || unit == "token" {
							if amt, ok := extractAmt(cell); ok {
								comps = append(comps, collectors.ExtractedComponent{
									Dimension: "input",
									Amount:    amt,
									UnitSize:  uSize,
									Unit:      unit,
								})
							}
						}
					}
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if unit, uSize, okU := detectAlibabaUnit(header[cacheCol], row[cacheCol]); okU && unit == "token" {
					if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "cache_read",
							Amount:    amt,
							UnitSize:  uSize,
							Unit:      "token",
						})
					}
				}
			}
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				if unit, uSize, okU := detectAlibabaUnit(header[cacheWriteCol], row[cacheWriteCol]); okU && unit == "token" {
					if amt, ok := kit.ExtractPriceAmount(row[cacheWriteCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "cache_write",
							Amount:    amt,
							UnitSize:  uSize,
							Unit:      "token",
						})
					}
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				cell := row[outputCol]
				if !strings.Contains(cell, "免费体验") && !strings.Contains(cell, "不计费") {
					if unit, uSize, okU := detectAlibabaUnit(header[outputCol], cell); okU {
						if modelType != "" || unit == "token" {
							if amt, ok := extractAmt(cell); ok {
								comps = append(comps, collectors.ExtractedComponent{
									Dimension: "output",
									Amount:    amt,
									UnitSize:  uSize,
									Unit:      unit,
								})
							}
						}
					}
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   modelType,
					Conditions:  map[string]any{"source_scope": "该记录为来源表中首个地区/上下文档位，请按原文确认；需要固定本站价时使用固定售价规则"},
					OfficialID:  officialID,
					DisplayName: officialID,
					Currency:    "CNY",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
