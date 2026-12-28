package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type XiaomiMimoProvider struct{}

func init() {
	collectors.Register(&XiaomiMimoProvider{})
}

func (p *XiaomiMimoProvider) ID() string   { return "xiaomi-mimo" }
func (p *XiaomiMimoProvider) Name() string { return "小米 / MiMo" }

func (p *XiaomiMimoProvider) DefaultURLs() []string {
	return []string{"https://mimo.mi.com/docs/en-US/price/pay-as-you-go"}
}

func (p *XiaomiMimoProvider) AllowedHosts() []string {
	return []string{"mimo.mi.com"}
}

func (p *XiaomiMimoProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no html tables found in mimo pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		infCol := -1
		modelCol := -1
		cacheCol := -1
		inCol := -1
		outCol := -1
		audioDurCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "inference") || strings.Contains(hl, "推理"):
				infCol = idx
			case strings.Contains(hl, "model name") || strings.Contains(hl, "模型"):
				modelCol = idx
			case strings.Contains(hl, "audio duration") || strings.Contains(hl, "音频时长"):
				audioDurCol = idx
			case strings.Contains(hl, "cache hit") || strings.Contains(hl, "缓存命中"):
				cacheCol = idx
			case strings.Contains(hl, "cache miss") || strings.Contains(hl, "缓存未命中") || (strings.Contains(hl, "input") && !strings.Contains(hl, "hit")) || (strings.Contains(hl, "输入") && !strings.Contains(hl, "命中")):
				if inCol == -1 {
					inCol = idx
				}
			case strings.Contains(hl, "output") || strings.Contains(hl, "输出"):
				if outCol == -1 {
					outCol = idx
				}
			}
		}
		if modelCol == -1 || (inCol == -1 && audioDurCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			if infCol >= 0 && infCol < len(row) {
				inf := strings.ToLower(row[infCol])
				if strings.Contains(inf, "batch") || strings.Contains(inf, "批量") {
					continue
				}
			}

			modelName := strings.Trim(strings.TrimSpace(kit.CleanTableCell(row[modelCol])), "`")
			lowerModel := strings.ToLower(modelName)
			if !kit.IsValidModelID(modelName) || strings.Contains(lowerModel, "model name") || seen[modelName] {
				continue
			}

			if audioDurCol >= 0 && audioDurCol < len(row) {
				cell := strings.TrimSpace(kit.CleanTableCell(row[audioDurCol]))
				amt, ok := kit.ExtractPriceAmount(cell)
				if !ok {
					continue
				}
				currency := "CNY"
				if strings.Contains(cell, "$") {
					currency = "USD"
				}
				unit := "hour"
				lc := strings.ToLower(cell)
				if strings.Contains(lc, "/min") || strings.Contains(lc, "/分钟") {
					unit = "minute"
				} else if strings.Contains(lc, "/s") || strings.Contains(lc, "/秒") {
					unit = "second"
				}
				seen[modelName] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   "asr",
					OfficialID:  modelName,
					DisplayName: modelName,
					Currency:    currency,
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      unit,
					}},
				})
				continue
			}

			if len(row) <= inCol || strings.Contains(lowerModel, "asr") || strings.Contains(lowerModel, "tts") {
				continue
			}

			inputMissCell := row[inCol]
			cacheHitCell := ""
			if cacheCol >= 0 && cacheCol < len(row) {
				cacheHitCell = row[cacheCol]
			}
			outputCell := ""
			if outCol >= 0 && outCol < len(row) {
				outputCell = row[outCol]
			}

			currency := "CNY"
			if strings.Contains(inputMissCell, "$") || strings.Contains(cacheHitCell, "$") {
				currency = "USD"
			}

			inAmt, ok := kit.ExtractPriceAmount(inputMissCell)
			if !ok {
				continue
			}

			comps := []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    inAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
			}

			if cacheHitCell != "" {
				if cacheAmt, ok := kit.ExtractPriceAmount(cacheHitCell); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cacheAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if outputCell != "" {
				if outAmt, ok := kit.ExtractPriceAmount(outputCell); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			seen[modelName] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelName,
				DisplayName: modelName,
				Currency:    currency,
				Components:  comps,
			})
		}
	}

	return models, nil
}
