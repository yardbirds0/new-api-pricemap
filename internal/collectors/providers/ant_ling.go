package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type AntLingProvider struct{}

func init() {
	collectors.Register(&AntLingProvider{})
}

func (p *AntLingProvider) ID() string   { return "ant-ling" }
func (p *AntLingProvider) Name() string { return "蚂蚁百灵 / inclusionAI" }

func (p *AntLingProvider) DefaultURLs() []string {
	return []string{"https://developer.ant-ling.com/zh-CN/docs/models/price/"}
}

func (p *AntLingProvider) AllowedHosts() []string {
	return []string{"developer.ant-ling.com", "ant-ling.com"}
}

func (p *AntLingProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no html tables found in ant-ling pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelIdx, inputIdx, outputIdx, cacheIdx, cacheWriteIdx := -1, -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(h)
			if modelIdx == -1 && (strings.Contains(hl, "模型") || strings.Contains(hl, "model")) {
				modelIdx = idx
			} else if (strings.Contains(hl, "缓存") || strings.Contains(hl, "cache")) && (strings.Contains(hl, "写入") || strings.Contains(hl, "创建") || strings.Contains(hl, "write")) {
				if cacheWriteIdx == -1 {
					cacheWriteIdx = idx
				}
			} else if strings.Contains(hl, "缓存") || strings.Contains(hl, "cache") {
				if cacheIdx == -1 {
					cacheIdx = idx
				}
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "区间") && !strings.Contains(hl, "模态") {
				if inputIdx == -1 {
					inputIdx = idx
				}
			} else if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "模态") {
				if outputIdx == -1 {
					outputIdx = idx
				}
			}
		}

		if modelIdx == -1 || inputIdx == -1 {
			continue
		}

		for _, row := range table[1:] {
			if len(row) <= inputIdx || len(row) <= modelIdx {
				continue
			}
			rawName := stripParenNote(row[modelIdx])
			if !kit.IsValidModelID(rawName) || strings.Contains(rawName, "模型") {
				continue
			}
			// Skip pure image/audio generation rows without token pricing
			if strings.Contains(rawName, "Image") || strings.Contains(rawName, "Design") || strings.Contains(rawName, "Audio") {
				continue
			}
			if seen[rawName] {
				continue
			}

			inAmt, ok := kit.ExtractPriceAmount(row[inputIdx])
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

			if cacheWriteIdx != -1 && len(row) > cacheWriteIdx {
				if cwAmt, ok := kit.ExtractPriceAmount(row[cacheWriteIdx]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    cwAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if cacheIdx != -1 && len(row) > cacheIdx {
				if cacheAmt, ok := kit.ExtractPriceAmount(row[cacheIdx]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cacheAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if outputIdx != -1 && len(row) > outputIdx {
				if outAmt, ok := kit.ExtractPriceAmount(row[outputIdx]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			seen[rawName] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  rawName,
				DisplayName: rawName,
				Currency:    "CNY",
				Components:  comps,
			})
		}
	}

	return models, nil
}
