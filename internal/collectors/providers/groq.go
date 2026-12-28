package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type GroqProvider struct{}

func init() {
	collectors.Register(&GroqProvider{})
}

func (p *GroqProvider) ID() string   { return "groq" }
func (p *GroqProvider) Name() string { return "Groq" }

func (p *GroqProvider) DefaultURLs() []string {
	return []string{"https://console.groq.com/docs/models.md"}
}

func (p *GroqProvider) AllowedHosts() []string {
	return []string{"console.groq.com", "groq.com", "api.groq.com"}
}

var (
	reGroqModelPath = regexp.MustCompile(`/docs/model/([a-zA-Z0-9][a-zA-Z0-9._/-]*)\)`)
	reGroqInPrice   = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*input`)
	reGroqOutPrice  = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*output`)
	reGroqPerHour   = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*per\s+hour`)
	reGroqPer1MChar = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*per\s+1M\s+characters?`)
)

func extractRawMarkdownTables(body string) [][][]string {
	var tables [][][]string
	var currentTable [][]string
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ">"))
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			parts := strings.Split(trimmed, "|")
			if len(parts) >= 3 {
				cells := make([]string, 0, len(parts)-2)
				for i := 1; i < len(parts)-1; i++ {
					cells = append(cells, strings.TrimSpace(parts[i]))
				}
				currentTable = append(currentTable, cells)
			}
		} else if len(currentTable) > 0 {
			tables = append(tables, currentTable)
			currentTable = nil
		}
	}
	if len(currentTable) > 0 {
		tables = append(tables, currentTable)
	}
	return tables
}

func (p *GroqProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := extractRawMarkdownTables(body)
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
		modelCol, priceCol, inCol, outCol := -1, -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && strings.Contains(hl, "model") {
				modelCol = idx
			}
			if strings.Contains(hl, "price") && !strings.Contains(hl, "input") && !strings.Contains(hl, "output") {
				priceCol = idx
			}
			if strings.Contains(hl, "input") {
				inCol = idx
			}
			if strings.Contains(hl, "output") {
				outCol = idx
			}
		}

		if modelCol == -1 || (priceCol == -1 && inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawCell := row[modelCol]
			id := ""
			if m := reGroqModelPath.FindStringSubmatch(rawCell); m != nil {
				id = strings.TrimSpace(m[1])
			} else {
				raw := kit.CleanTableCell(rawCell)
				if raw == "" || strings.EqualFold(raw, "Model") || strings.EqualFold(raw, "Model ID") {
					continue
				}
				id = strings.ToLower(strings.ReplaceAll(raw, " ", "-"))
			}
			if !kit.IsValidModelID(id) || seen[id] {
				continue
			}

			var comps []collectors.ExtractedComponent
			modelType := ""
			if priceCol >= 0 && priceCol < len(row) && inCol == -1 && outCol == -1 {
				pc := kit.CleanTableCell(row[priceCol])
				if strings.Contains(strings.ToLower(pc), "contact") {
					continue
				}
				if m := reGroqPerHour.FindStringSubmatch(pc); m != nil {
					modelType = "asr"
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    m[1],
						UnitSize:  "1",
						Unit:      "hour",
					})
				} else if m := reGroqPer1MChar.FindStringSubmatch(pc); m != nil {
					modelType = "tts"
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "character",
					})
				} else {
					if m := reGroqInPrice.FindStringSubmatch(pc); m != nil {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    m[1],
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
					if m := reGroqOutPrice.FindStringSubmatch(pc); m != nil {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    m[1],
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			} else {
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
			}

			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   modelType,
					OfficialID:  id,
					DisplayName: id,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
