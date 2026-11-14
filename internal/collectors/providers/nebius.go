package providers

import (
	"encoding/json"
	"strings"

	"new-api-pricemap/internal/collectors"
)

type NebiusProvider struct{}

func init() {
	collectors.Register(&NebiusProvider{})
}

func (p *NebiusProvider) ID() string   { return "nebius-token-factory" }
func (p *NebiusProvider) Name() string { return "Nebius Token Factory" }

func (p *NebiusProvider) DefaultURLs() []string {
	return []string{
		"https://tokenfactory.nebius.com/api/public/models_info",
	}
}

func (p *NebiusProvider) AllowedHosts() []string {
	return []string{"tokenfactory.nebius.com", "nebius.com"}
}

type nebiusFlavor struct {
	ModelID                          string  `json:"model_id"`
	ModelName                        string  `json:"model_name"`
	InputPricePerMillionTokens       float64 `json:"input_price_per_million_tokens"`
	InputCachedPricePerMillionTokens float64 `json:"input_cached_price_per_million_tokens"`
	OutputPricePerMillionTokens      float64 `json:"output_price_per_million_tokens"`
}

type nebiusModelItem struct {
	Name    string         `json:"name"`
	Flavors []nebiusFlavor `json:"flavors"`
}

func (p *NebiusProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var items []nebiusModelItem
	if err := json.Unmarshal([]byte(body), &items); err != nil {
		return nil, collectors.FormatError(p.ID(), "failed to parse nebius json: "+err.Error())
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, item := range items {
		for _, f := range item.Flavors {
			modelID := strings.TrimSpace(f.ModelID)
			if modelID == "" {
				modelID = strings.TrimSpace(f.ModelName)
			}
			if modelID == "" || seen[modelID] {
				continue
			}

			if f.InputPricePerMillionTokens <= 0 {
				continue
			}

			comps := []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    formatAmount(f.InputPricePerMillionTokens),
					UnitSize:  "1000000",
					Unit:      "token",
				},
			}

			if f.InputCachedPricePerMillionTokens > 0 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    formatAmount(f.InputCachedPricePerMillionTokens),
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			if f.OutputPricePerMillionTokens > 0 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    formatAmount(f.OutputPricePerMillionTokens),
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			dispName := f.ModelName
			if dispName == "" {
				dispName = item.Name
			}
			if dispName == "" {
				dispName = modelID
			}

			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: dispName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	return models, nil
}
