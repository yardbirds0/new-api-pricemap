package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type StepFunProvider struct{}

func init() {
	collectors.Register(&StepFunProvider{})
}

func (p *StepFunProvider) ID() string   { return "stepfun" }
func (p *StepFunProvider) Name() string { return "阶跃星辰 / StepFun" }

func (p *StepFunProvider) DefaultURLs() []string {
	return []string{"https://platform.stepfun.com/docs/zh/guides/pricing/details.md"}
}

func (p *StepFunProvider) AllowedHosts() []string {
	return []string{"platform.stepfun.com", "api.stepfun.com"}
}

func (p *StepFunProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		capCol := -1
		priceCol := -1
		inputCol := -1
		outputCol := -1
		cacheCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if strings.Contains(hl, "模型") || strings.Contains(hl, "model") {
				modelCol = idx
			} else if hl == "能力" {
				capCol = idx
			} else if hl == "单价" || hl == "价格" {
				priceCol = idx
			} else if strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache hit") {
				cacheCol = idx
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "缓存命中") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "token数") {
				inputCol = idx
			} else if strings.Contains(hl, "输出") || strings.Contains(hl, "output") {
				outputCol = idx
			}
		}

		if modelCol == -1 || (inputCol == -1 && outputCol == -1 && priceCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.Contains(rawModel, "模型") || strings.EqualFold(rawModel, "model") || strings.Contains(rawModel, "、") {
				continue
			}
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if idx := strings.Index(rawModel, "（"); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			officialID := strings.Trim(strings.TrimSpace(rawModel), "` \t\r\n")
			if officialID == "" || !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}

			currency := "CNY"
			var comps []collectors.ExtractedComponent
			var modelType string

			if priceCol >= 0 && priceCol < len(row) && inputCol == -1 && outputCol == -1 {
				capTxt := ""
				if capCol >= 0 && capCol < len(row) {
					capTxt = kit.CleanTableCell(row[capCol])
					if strings.Contains(capTxt, "音色复刻") || strings.Contains(capTxt, "音色设计") || strings.Contains(capTxt, "音乐") || strings.Contains(capTxt, "音频生成") || strings.Contains(capTxt, "实时语音") {
						continue
					}
				}
				lowerID := strings.ToLower(officialID)
				if strings.Contains(lowerID, "-tts") || strings.Contains(capTxt, "语音合成") {
					modelType = "tts"
				} else if strings.Contains(lowerID, "-asr") || strings.Contains(capTxt, "语音识别") {
					modelType = "asr"
				} else {
					continue
				}
				pCell := strings.ReplaceAll(kit.CleanTableCell(row[priceCol]), "／", "/")
				amt, okAmt := kit.ExtractAnyPriceAmount(pCell)
				if !okAmt {
					continue
				}
				switch {
				case strings.Contains(pCell, "元/百万") && strings.Contains(pCell, "字符"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "character",
					})
				case strings.Contains(pCell, "元/万字符"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "10000",
						Unit:      "character",
					})
				case strings.Contains(pCell, "元/音频小时") || strings.Contains(pCell, "元/小时"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "hour",
					})
				case strings.Contains(pCell, "元/分钟"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "minute",
					})
				}
			} else {
				if inputCol >= 0 && inputCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
				if outputCol >= 0 && outputCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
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
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   modelType,
					OfficialID:  officialID,
					DisplayName: officialID,
					Currency:    currency,
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
