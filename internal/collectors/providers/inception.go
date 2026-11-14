package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// InceptionProvider parses Mercury diffusion LLM token pricing from Inception Labs docs.
type InceptionProvider struct{}

func init() {
	collectors.Register(&InceptionProvider{})
}

func (p *InceptionProvider) ID() string   { return "inception" }
func (p *InceptionProvider) Name() string { return "Inception / Mercury" }

func (p *InceptionProvider) DefaultURLs() []string {
	return []string{"https://docs.inceptionlabs.ai/get-started/models.md"}
}

func (p *InceptionProvider) AllowedHosts() []string {
	return []string{"docs.inceptionlabs.ai"}
}

var reStrikeSection = regexp.MustCompile(`~~[^~]*~~`)

func extractLastActiveDollarAmount(cell string) (string, bool) {
	cleaned := reStrikeSection.ReplaceAllString(cell, " ")
	return kit.ExtractPriceAmount(cleaned)
}

func (p *InceptionProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in Inception models page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol, inCol, cacheCol, outCol := -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case modelCol == -1 && hl == "model":
				modelCol = idx
			case strings.Contains(hl, "cached") && strings.Contains(hl, "price"):
				cacheCol = idx
			case strings.Contains(hl, "input") && strings.Contains(hl, "price"):
				inCol = idx
			case strings.Contains(hl, "output") && strings.Contains(hl, "price"):
				outCol = idx
			}
		}
		if modelCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			disp := strings.TrimSpace(kit.CleanTableCell(row[modelCol]))
			if disp == "" {
				continue
			}
			slug := strings.ToLower(strings.Join(strings.Fields(disp), "-"))
			if !strings.HasPrefix(slug, "mercury") || !kit.IsValidModelID(slug) || seen[slug] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inCol >= 0 && inCol < len(row) {
				if amt, ok := extractLastActiveDollarAmount(row[inCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := extractLastActiveDollarAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol >= 0 && outCol < len(row) {
				if amt, ok := extractLastActiveDollarAmount(row[outCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[slug] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  slug,
					DisplayName: disp,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Inception Mercury models extracted")
	}
	return models, nil
}
