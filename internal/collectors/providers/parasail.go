package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// ParasailProvider extracts Parasail serverless inference token pricing tables from parasail.io/pricing.
type ParasailProvider struct{}

func init() {
	collectors.Register(&ParasailProvider{})
}

func (p *ParasailProvider) ID() string   { return "parasail" }
func (p *ParasailProvider) Name() string { return "Parasail" }

func (p *ParasailProvider) DefaultURLs() []string {
	return []string{"https://www.parasail.io/pricing"}
}

func (p *ParasailProvider) AllowedHosts() []string {
	return []string{"www.parasail.io", "parasail.io", "docs.parasail.io"}
}

func (p *ParasailProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol, inCol, outCol, cacheCol := -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case modelCol == -1 && hl == "model":
				modelCol = idx
			case strings.Contains(hl, "cache"):
				cacheCol = idx
			case hl == "input" || strings.Contains(hl, "input"):
				if inCol == -1 {
					inCol = idx
				}
			case hl == "output" || strings.Contains(hl, "output"):
				if outCol == -1 {
					outCol = idx
				}
			}
		}
		if modelCol < 0 || inCol < 0 {
			continue
		}
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= inCol || len(row) <= modelCol {
				continue
			}
			raw := strings.TrimSpace(kit.CleanTableCell(row[modelCol]))
			if raw == "" || strings.EqualFold(raw, "model") {
				continue
			}
			id := raw
			if !strings.Contains(id, "/") {
				id = strings.ToLower(strings.Join(strings.Fields(raw), "-"))
			}
			if !kit.IsValidModelID(id) || seen[strings.ToLower(id)] {
				continue
			}

			inAmt, okIn := kit.ExtractPriceAmount(row[inCol])
			if !okIn {
				continue
			}
			comps := []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    inAmt,
				UnitSize:  "1000000",
				Unit:      "token",
			}}
			if outCol >= 0 && outCol < len(row) {
				if outAmt, okOut := kit.ExtractPriceAmount(row[outCol]); okOut {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if cAmt, okC := kit.ExtractPriceAmount(row[cacheCol]); okC {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			seen[strings.ToLower(id)] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: raw,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Parasail models extracted")
	}
	return models, nil
}
