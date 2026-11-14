package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type ArceeProvider struct{}

func init() {
	collectors.Register(&ArceeProvider{})
}

func (p *ArceeProvider) ID() string   { return "arcee" }
func (p *ArceeProvider) Name() string { return "Arcee AI" }

func (p *ArceeProvider) DefaultURLs() []string {
	return []string{"https://docs.arcee.ai/get-started/pricing.md"}
}

func (p *ArceeProvider) AllowedHosts() []string {
	return []string{"docs.arcee.ai", "arcee.ai"}
}

func (p *ArceeProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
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
		inputIdx, outputIdx, cacheIdx := -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(h)
			if strings.Contains(hl, "cached") || strings.Contains(hl, "cache") {
				cacheIdx = idx
			} else if strings.Contains(hl, "input") {
				inputIdx = idx
			} else if strings.Contains(hl, "output") {
				outputIdx = idx
			}
		}
		if inputIdx == -1 {
			continue
		}

		for _, row := range table[1:] {
			if len(row) <= inputIdx {
				continue
			}
			modelName := strings.TrimSpace(row[0])
			if modelName == "" || strings.EqualFold(modelName, "model name") {
				continue
			}
			if seen[modelName] {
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

			seen[modelName] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelName,
				DisplayName: modelName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	return models, nil
}
