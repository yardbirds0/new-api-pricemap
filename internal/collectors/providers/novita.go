package providers

import (
	"encoding/json"
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type NovitaProvider struct{}

func init() {
	collectors.Register(&NovitaProvider{})
}

func (p *NovitaProvider) ID() string   { return "novita" }
func (p *NovitaProvider) Name() string { return "Novita AI" }

func (p *NovitaProvider) DefaultURLs() []string {
	return []string{
		"https://api.novita.ai/openai/v1/models",
		"https://novita.ai/pricing",
	}
}

func (p *NovitaProvider) AllowedHosts() []string {
	return []string{"novita.ai", "api.novita.ai"}
}

type novitaModelsResponse struct {
	Data []struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		Title       string `json:"title"`
		Pricing     struct {
			Prompt struct {
				PricePerMDecimal string `json:"price_per_m_decimal"`
			} `json:"prompt"`
			Completion struct {
				PricePerMDecimal string `json:"price_per_m_decimal"`
			} `json:"completion"`
			InputCacheRead struct {
				PricePerMDecimal string `json:"price_per_m_decimal"`
			} `json:"input_cache_read"`
			InputCacheWrite struct {
				PricePerMDecimal string `json:"price_per_m_decimal"`
			} `json:"input_cache_write"`
		} `json:"pricing"`
	} `json:"data"`
}

var (
	reNovitaCard  = regexp.MustCompile(`<a[^>]+href="\/models\/model-detail\/([^"?]+)\?from=pricing"[^>]*>([^<]+)<\/a><\/h4>[\s\S]*?Input<\/dt><dd[^>]*>([\s\S]*?)<\/dd>[\s\S]*?Output<\/dt><dd[^>]*>([\s\S]*?)<\/dd>`)
	reNovitaPrice = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)\s*\/Mt`)
	reNovitaCache = regexp.MustCompile(`Cache Read[\s\S]*?\$([0-9]+(?:\.[0-9]+)?)\s*\/Mt`)
)

func (p *NovitaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// 1. Try official JSON API
	if strings.Contains(body, `"data"`) && strings.Contains(body, `"pricing"`) {
		var resp novitaModelsResponse
		if err := json.Unmarshal([]byte(body), &resp); err == nil && len(resp.Data) > 0 {
			seen := map[string]bool{}
			var models []collectors.ExtractedModel

			for _, item := range resp.Data {
				modelID := strings.TrimSpace(item.ID)
				if modelID == "" || seen[modelID] {
					continue
				}

				inAmt := strings.TrimSpace(item.Pricing.Prompt.PricePerMDecimal)
				outAmt := strings.TrimSpace(item.Pricing.Completion.PricePerMDecimal)
				cacheAmt := strings.TrimSpace(item.Pricing.InputCacheRead.PricePerMDecimal)
				cacheWriteAmt := strings.TrimSpace(item.Pricing.InputCacheWrite.PricePerMDecimal)

				if inAmt == "" || inAmt == "0" && outAmt == "" {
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

				if cacheWriteAmt != "" && cacheWriteAmt != "0" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    cacheWriteAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}

				if cacheAmt != "" && cacheAmt != "0" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cacheAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}

				if outAmt != "" && outAmt != "0" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}

				dName := item.DisplayName
				if dName == "" {
					dName = item.Title
				}
				if dName == "" {
					dName = modelID
				}

				seen[modelID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  modelID,
					DisplayName: dName,
					Currency:    "USD",
					Components:  comps,
				})
			}

			if len(models) > 0 {
				return models, nil
			}
		}
	}

	// 2. Try HTML card parser
	matches := reNovitaCard.FindAllStringSubmatch(body, -1)
	if len(matches) > 0 {
		seen := map[string]bool{}
		var models []collectors.ExtractedModel

		for _, m := range matches {
			slug := strings.TrimSpace(m[1])
			displayName := strings.TrimSpace(m[2])
			if slug == "" || displayName == "More" || seen[slug] {
				continue
			}

			inMatch := reNovitaPrice.FindStringSubmatch(m[3])
			outMatch := reNovitaPrice.FindStringSubmatch(m[4])
			if len(inMatch) == 0 {
				continue
			}

			comps := []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    inMatch[1],
					UnitSize:  "1000000",
					Unit:      "token",
				},
			}

			if len(outMatch) > 0 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    outMatch[1],
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			cacheMatch := reNovitaCache.FindStringSubmatch(m[3])
			if len(cacheMatch) > 0 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    cacheMatch[1],
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			seen[slug] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  slug,
				DisplayName: displayName,
				Currency:    "USD",
				Components:  comps,
			})
		}

		if len(models) > 0 {
			return models, nil
		}
	}

	// 3. Fallback to tables
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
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
			if modelCol >= len(row) {
				continue
			}
			modelID := kit.CleanTableCell(row[modelCol])
			if modelID == "" || seen[modelID] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inCol != -1 && inCol < len(row) {
				if amt, _ := kit.ExtractPriceAmount(row[inCol]); amt != "" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol != -1 && outCol < len(row) {
				if amt, _ := kit.ExtractPriceAmount(row[outCol]); amt != "" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[modelID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  modelID,
					DisplayName: modelID,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
