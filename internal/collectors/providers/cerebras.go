package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type CerebrasProvider struct{}

func init() {
	collectors.Register(&CerebrasProvider{})
}

func (p *CerebrasProvider) ID() string   { return "cerebras" }
func (p *CerebrasProvider) Name() string { return "Cerebras" }

func (p *CerebrasProvider) DefaultURLs() []string {
	return []string{"https://cerebras.ai/pricing"}
}

func (p *CerebrasProvider) AllowedHosts() []string {
	return []string{"cerebras.ai", "api.cerebras.ai"}
}

func (p *CerebrasProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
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
		modelCol, inCol, outCol := -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if strings.Contains(hl, "model") {
				modelCol = idx
			}
			if strings.Contains(hl, "input") {
				inCol = idx
			}
			if strings.Contains(hl, "output") {
				outCol = idx
			}
		}

		if modelCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := kit.CleanTableCell(row[modelCol])
			if raw == "" || strings.EqualFold(raw, "Model") {
				continue
			}
			id := strings.ToLower(strings.ReplaceAll(raw, " ", "-"))
			if seen[id] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inCol >= 0 && inCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol >= 0 && outCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: raw,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
