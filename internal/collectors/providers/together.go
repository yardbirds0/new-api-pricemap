package providers

import (
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type TogetherProvider struct{}

func init() {
	collectors.Register(&TogetherProvider{})
}

func (p *TogetherProvider) ID() string   { return "together-ai" }
func (p *TogetherProvider) Name() string { return "Together AI" }

func (p *TogetherProvider) DefaultURLs() []string {
	return []string{"https://docs.together.ai/docs/serverless/models.md"}
}

func (p *TogetherProvider) AllowedHosts() []string {
	return []string{"docs.together.ai", "www.together.ai", "api.together.xyz"}
}

func (p *TogetherProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, t := range tables {
		if len(t) < 2 {
			continue
		}
		header := t[0]
		typeCol, nameCol, apiCol, inCol, cacheCol, outCol, priceCol := -1, -1, -1, -1, -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case hl == "type" || hl == "modality":
				typeCol = idx
			case hl == "api model string" || hl == "model string for api":
				apiCol = idx
			case hl == "model name" || (nameCol == -1 && hl == "model"):
				nameCol = idx
			case strings.Contains(hl, "cached input"):
				cacheCol = idx
			case strings.Contains(hl, "input pricing") || hl == "input":
				if inCol == -1 {
					inCol = idx
				}
			case strings.Contains(hl, "output pricing") || hl == "output":
				if outCol == -1 {
					outCol = idx
				}
			case hl == "pricing" || hl == "price":
				priceCol = idx
			}
		}

		// Handle Audio models table (Text-to-Speech per 1M chars, Speech-to-Text per audio min).
		if apiCol >= 0 && inCol == -1 && priceCol >= 0 && typeCol >= 0 {
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= apiCol || len(row) <= priceCol || len(row) <= typeCol {
					continue
				}
				rowType := strings.ToLower(kit.CleanTableCell(row[typeCol]))
				modelType := ""
				switch {
				case strings.Contains(rowType, "text-to-speech"):
					modelType = "tts"
				case strings.Contains(rowType, "speech-to-text"):
					modelType = "asr"
				default:
					continue
				}
				id := strings.TrimSpace(kit.CleanTableCell(row[apiCol]))
				if !kit.IsValidModelID(id) || seen[id] {
					continue
				}
				dispName := id
				if nameCol >= 0 && nameCol < len(row) {
					if dn := strings.TrimSpace(kit.CleanTableCell(row[nameCol])); dn != "" {
						dispName = dn
					}
				}
				pCell := strings.ReplaceAll(kit.CleanTableCell(row[priceCol]), `\$`, "$")
				pLower := strings.ToLower(pCell)
				amt, ok := kit.ExtractAnyPriceAmount(pCell)
				if !ok {
					continue
				}
				var unit, unitSize string
				switch {
				case strings.Contains(pLower, "per 1m chars") || strings.Contains(pLower, "per million chars"):
					unit, unitSize = "character", "1000000"
				case strings.Contains(pLower, "per audio min") || strings.Contains(pLower, "per min"):
					unit, unitSize = "minute", "1"
				case strings.Contains(pLower, "per hour"):
					unit, unitSize = "hour", "1"
				default:
					continue
				}
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   modelType,
					OfficialID:  id,
					DisplayName: dispName,
					Currency:    "USD",
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  unitSize,
						Unit:      unit,
					}},
				})
			}
			continue
		}

		// Require canonical API model string + token Input pricing (skips US-only +25% surcharge table and non-token Image/Video tables)
		if apiCol == -1 || inCol == -1 {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= apiCol {
				continue
			}
			id := strings.TrimSpace(kit.CleanTableCell(row[apiCol]))
			if !kit.IsValidModelID(id) || seen[id] {
				continue
			}
			dispName := id
			if nameCol >= 0 && nameCol < len(row) {
				if dn := strings.TrimSpace(kit.CleanTableCell(row[nameCol])); dn != "" {
					dispName = dn
				}
			}

			var comps []collectors.ExtractedComponent
			if inCol >= 0 && inCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inCol]); ok {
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
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					if val, _ := strconv.ParseFloat(amt, 64); val <= 100 {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "cache_read",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if outCol >= 0 && outCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outCol]); ok {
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

			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: dispName,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
