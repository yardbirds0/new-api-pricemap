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
		nameCol, apiCol, inCol, cacheCol, outCol := -1, -1, -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case hl == "api model string":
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
			}
		}

		// Require canonical API model string + token Input pricing (skips US-only +25% surcharge table and non-token Image/Video/Audio tables)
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
