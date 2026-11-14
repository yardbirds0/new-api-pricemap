package providers

import (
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
	return []string{"https://docs.volcengine.com/docs/ark/model-pricing?lang=zh"}
}

func (p *BytedanceArkProvider) AllowedHosts() []string {
	return []string{"docs.volcengine.com", "ark.cn-beijing.volces.com"}
}

func (p *BytedanceArkProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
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
		inputCol := -1
		outputCol := -1
		cacheCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			isNonAudio := strings.Contains(hl, "非音频") || !strings.Contains(hl, "音频")
			if modelCol == -1 && (strings.Contains(hl, "模型") || hl == "model") && !strings.Contains(hl, "说明") {
				modelCol = idx
			} else if (strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache hit")) && isNonAudio {
				if cacheCol == -1 {
					cacheCol = idx
				}
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "条件") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "token数") && !strings.Contains(hl, "区间") && isNonAudio {
				if inputCol == -1 {
					inputCol = idx
				}
			} else if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "长度") && isNonAudio {
				if outputCol == -1 {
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
			rawModel := kit.CleanTableCell(row[modelCol])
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
			officialID := strings.TrimSpace(rawModel)
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}
			// Skip pure image/video models or empty strings
			lowerOfficial := strings.ToLower(officialID)
			if strings.Contains(officialID, "生图") || strings.Contains(officialID, "视频") ||
				strings.Contains(lowerOfficial, "seedream") || strings.Contains(lowerOfficial, "seevideo") ||
				strings.Contains(lowerOfficial, "image") || strings.Contains(lowerOfficial, "video") ||
				strings.Contains(lowerOfficial, "3d") || strings.Contains(lowerOfficial, "gen2") ||
				officialID == "​" || officialID == "/" {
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
					DisplayName: officialID,
					Currency:    "CNY",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
