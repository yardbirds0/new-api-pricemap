package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type ZhipuProvider struct{}

func init() {
	collectors.Register(&ZhipuProvider{})
}

func (p *ZhipuProvider) ID() string   { return "zhipu" }
func (p *ZhipuProvider) Name() string { return "智谱 / GLM" }

func (p *ZhipuProvider) DefaultURLs() []string {
	return []string{"https://docs.bigmodel.cn/cn/guide/start/pricing.md"}
}

func (p *ZhipuProvider) AllowedHosts() []string {
	return []string{"docs.bigmodel.cn", "open.bigmodel.cn"}
}

func (p *ZhipuProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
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
		inputCol := -1
		outputCol := -1
		cacheCol := -1
		singleTokenCol := -1
		genericPriceCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && (strings.Contains(hl, "模型") || strings.Contains(hl, "model")) {
				modelCol = idx
			} else if strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache hit") {
				cacheCol = idx
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "模态") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "token数") && !strings.Contains(hl, "命中") {
				inputCol = idx
			} else if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "模态") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "token数") {
				outputCol = idx
			} else if strings.Contains(hl, "单价") && strings.Contains(hl, "token") && !strings.Contains(hl, "batch") {
				singleTokenCol = idx
			} else if hl == "单价" && genericPriceCol == -1 {
				genericPriceCol = idx
			}
		}

		if modelCol == -1 || (inputCol == -1 && outputCol == -1 && singleTokenCol == -1 && genericPriceCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.Contains(rawModel, "模型") {
				continue
			}
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if idx := strings.Index(rawModel, "（"); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			officialID := strings.TrimSpace(rawModel)
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}

			currency := "CNY"
			var comps []collectors.ExtractedComponent
			var modelType string
			var extPricing map[string]any

			if genericPriceCol >= 0 && genericPriceCol < len(row) && inputCol == -1 && outputCol == -1 && singleTokenCol == -1 {
				lowerID := strings.ToLower(officialID)
				if strings.Contains(lowerID, "clone") {
					continue
				}
				if strings.Contains(lowerID, "-tts") {
					modelType = "tts"
				} else if strings.Contains(lowerID, "-asr") {
					modelType = "asr"
				} else {
					continue
				}
				priceCell := kit.CleanTableCell(row[genericPriceCol])
				priceLower := strings.ToLower(priceCell)
				amt, okAmt := kit.ExtractAnyPriceAmount(priceCell)
				if !okAmt {
					continue
				}
				switch {
				case strings.Contains(priceCell, "元/万字符"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "10000",
						Unit:      "character",
					})
				case strings.Contains(priceCell, "元/百万字符"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "character",
					})
				case strings.Contains(priceCell, "元/小时"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "hour",
					})
				case strings.Contains(priceCell, "元/分钟"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "minute",
					})
				case strings.Contains(priceCell, "元/秒") && !strings.Contains(priceLower, "token"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "second",
					})
				case strings.Contains(priceLower, "token"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
					if strings.Contains(priceCell, "输出：不计费") || strings.Contains(priceCell, "输出:不计费") {
						extPricing = map[string]any{"billing_note": priceCell}
					}
				}
			} else if singleTokenCol >= 0 && singleTokenCol < len(row) && inputCol == -1 {
				if amt, ok := kit.ExtractPriceAmount(row[singleTokenCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
					if strings.HasPrefix(strings.ToLower(officialID), "codegeex") {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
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
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:       modelType,
					ExtendedPricing: extPricing,
					OfficialID:      officialID,
					DisplayName:     officialID,
					Currency:        currency,
					Components:      comps,
				})
			}
		}
	}

	return models, nil
}

var (
	reZhipuBoldDate  = regexp.MustCompile(`^\*\*(202\d-\d{1,2}-\d{1,2})\*\*$`)
	reZhipuModelName = regexp.MustCompile(`(?i)\b(glm-[a-z0-9.-]+|codegeex-[a-z0-9.-]+|cogvideox-[a-z0-9.-]+|cogview-[a-z0-9.-]+|embedding-[a-z0-9.-]+)\b`)
)

func (p *ZhipuProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.bigmodel.cn/cn/update/new-releases.md"}
}

func (p *ZhipuProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseChineseReleaseNotes(body, reZhipuModelName)
	activeDate := ""
	inBlock := false
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := reZhipuBoldDate.FindStringSubmatch(line); m != nil {
			activeDate = kit.NormalizeReleaseDate(m[1])
			inBlock = true
			continue
		}
		if line == "" || activeDate == "" {
			continue
		}
		if strings.HasPrefix(line, "*") && !strings.Contains(line, "上线") {
			inBlock = false
			continue
		}
		if inBlock && !strings.Contains(line, "下线") && !strings.Contains(line, "停用") {
			for _, m := range reZhipuModelName.FindAllStringSubmatch(line, -1) {
				id := strings.TrimRight(strings.TrimSpace(m[1]), ".,;:)")
				if kit.IsValidModelID(id) {
					out[strings.ToLower(id)] = kit.MergeReleaseDate(out[strings.ToLower(id)], activeDate)
					out[id] = kit.MergeReleaseDate(out[id], activeDate)
				}
			}
		}
	}
	return out, nil
}
