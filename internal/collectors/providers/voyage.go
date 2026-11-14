package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type VoyageProvider struct{}

func init() {
	collectors.Register(&VoyageProvider{})
}

func (p *VoyageProvider) ID() string   { return "voyage-ai" }
func (p *VoyageProvider) Name() string { return "Voyage AI" }

func (p *VoyageProvider) DefaultURLs() []string {
	return []string{
		"https://docs.voyageai.com/docs/pricing.md",
	}
}

func (p *VoyageProvider) AllowedHosts() []string {
	return []string{"docs.voyageai.com", "api.voyageai.com", "voyageai.com"}
}

func (p *VoyageProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, t := range tables {
		for _, row := range t {
			if len(row) < 3 {
				continue
			}

			modelCell := kit.CleanTableCell(row[0])
			if strings.EqualFold(modelCell, "model") || strings.Contains(modelCell, "---") || strings.Contains(strings.ToLower(modelCell), "px") {
				continue
			}
			// May have multiple models separated by space or <br> (already turned into space)
			modelParts := strings.Fields(modelCell)
			for _, part := range modelParts {
				modelID := strings.Trim(part, "` \t\r\n,")
				if modelID == "" || seen[modelID] || strings.EqualFold(modelID, "model") || strings.Contains(strings.ToLower(modelID), "px") || strings.HasPrefix(modelID, "http") {
					continue
				}

				// Prefer Price per million tokens (col 2), fallback to col 1
				amt, _ := kit.ExtractPriceAmount(row[2])
				unitSize := "1000000"
				if amt == "" {
					amt, _ = kit.ExtractPriceAmount(row[1])
					unitSize = "1000"
				}

				if amt == "" {
					continue
				}

				seen[modelID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  modelID,
					DisplayName: modelID,
					Currency:    "USD",
					Components: []collectors.ExtractedComponent{
						{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  unitSize,
							Unit:      "token",
						},
					},
				})
			}
		}
	}

	return models, nil
}
