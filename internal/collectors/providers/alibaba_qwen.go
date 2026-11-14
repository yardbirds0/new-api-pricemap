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
		inputUnitSize := "1000000"
		outputUnitSize := "1000000"

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && (strings.Contains(hl, "模型") || hl == "model") && !strings.Contains(hl, "参考") && !strings.Contains(hl, "说明") {
				modelCol = idx
			}
			if regionCol == -1 && (strings.Contains(hl, "部署范围") || strings.Contains(hl, "服务地域") || strings.Contains(hl, "地域")) {
				regionCol = idx
			}
			if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "数") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "范围") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "条件") {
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
					if strings.Contains(hl, "千") {
						inputUnitSize = "1000"
					}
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
					if strings.Contains(hl, "千") {
						outputUnitSize = "1000"
					}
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
				if (strings.Contains(reg, "国际") || strings.Contains(reg, "美国") || strings.Contains(reg, "新加坡") || strings.Contains(reg, "弗吉尼亚")) &&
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
			if !kit.IsValidModelID(officialID) || seen[officialID] ||
				strings.Contains(officialID, "思考模式") || strings.Contains(officialID, "视频") || strings.Contains(officialID, "音频") || strings.Contains(officialID, "语音") || strings.Contains(officialID, "图生") ||
				officialID == "MiniMax/MiniMax-M3" || officialID == "无声视频" || strings.Contains(officialID, "输入") || strings.Contains(officialID, "输出") ||
				strings.HasPrefix(lowerID, "wan2") || strings.HasPrefix(lowerID, "wanx") || strings.HasPrefix(lowerID, "vidu") || strings.HasPrefix(lowerID, "pixverse") || strings.HasPrefix(lowerID, "happyhorse") || strings.HasPrefix(lowerID, "kling") || strings.HasPrefix(lowerID, "fun-music") ||
				strings.Contains(lowerID, "virtualmodel") || strings.Contains(lowerID, "realtime") || strings.Contains(lowerID, "video") || strings.Contains(lowerID, "image") || strings.Contains(lowerID, "audio") || strings.Contains(lowerID, "speech") || strings.Contains(lowerID, "tts") || strings.Contains(lowerID, "cosyvoice") || strings.Contains(lowerID, "sambert") || strings.Contains(lowerID, "paraformer") || strings.Contains(lowerID, "sensevoice") || strings.Contains(lowerID, "fun-asr") || strings.Contains(lowerID, "gummy") {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  inputUnitSize,
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  inputUnitSize,
						Unit:      "token",
					})
				}
			}
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheWriteCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    amt,
						UnitSize:  inputUnitSize,
						Unit:      "token",
					})
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  outputUnitSize,
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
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
