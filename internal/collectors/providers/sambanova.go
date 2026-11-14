package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type SambaNovaProvider struct{}

func init() {
	collectors.Register(&SambaNovaProvider{})
}

func (p *SambaNovaProvider) ID() string   { return "sambanova" }
func (p *SambaNovaProvider) Name() string { return "SambaNova Cloud" }

func (p *SambaNovaProvider) DefaultURLs() []string {
	return []string{"https://cloud.sambanova.ai/plans/pricing"}
}

func (p *SambaNovaProvider) AllowedHosts() []string {
	return []string{"cloud.sambanova.ai", "sambanova.ai"}
}

func (p *SambaNovaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no html tables found in sambanova pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelIdx, cacheIdx, inputIdx, outputIdx := -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(h)
			if strings.Contains(hl, "model") {
				modelIdx = idx
			} else if strings.Contains(hl, "cached") {
				cacheIdx = idx
			} else if strings.Contains(hl, "input") {
				inputIdx = idx
			} else if strings.Contains(hl, "output") {
				outputIdx = idx
			}
		}

		if modelIdx == -1 || inputIdx == -1 {
			continue
		}

		for _, row := range table[1:] {
			if len(row) <= inputIdx {
				continue
			}
			rawName := strings.TrimSpace(row[modelIdx])
			if rawName == "" || strings.EqualFold(rawName, "model") {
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

			seen[rawName] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  rawName,
				DisplayName: rawName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	return models, nil
}
