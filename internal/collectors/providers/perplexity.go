package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// PerplexityProvider parses official first-party Perplexity model rates (Embeddings, Decisions, Sonar)
// and changelog release dates. Third-party models served by Agent/Orchestrator APIs are excluded here.
type PerplexityProvider struct{}

func init() {
	collectors.Register(&PerplexityProvider{})
}

func (p *PerplexityProvider) ID() string   { return "perplexity" }
func (p *PerplexityProvider) Name() string { return "Perplexity" }

func (p *PerplexityProvider) DefaultURLs() []string {
	return []string{"https://docs.perplexity.ai/docs/getting-started/pricing.md"}
}

func (p *PerplexityProvider) AllowedHosts() []string {
	return []string{"docs.perplexity.ai"}
}

var (
	rePerplexityModelID = regexp.MustCompile(`(?i)\b(pplx-[a-z0-9._-]+|sonar(?:-[a-z0-9._-]+)?|guardian-[a-z0-9._-]+)\b`)
	rePerplexityBoldMon = regexp.MustCompile(`(?i)^\*\*(Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)\s+(202\d)\*\*$`)
)

func (p *PerplexityProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in Perplexity pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol, inCol, outCol, tokenPriceCol := -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case modelCol == -1 && strings.Contains(hl, "model"):
				modelCol = idx
			case strings.Contains(hl, "input"):
				inCol = idx
			case strings.Contains(hl, "output"):
				outCol = idx
			case strings.Contains(hl, "1m tokens") && inCol == -1:
				tokenPriceCol = idx
			}
		}
		if modelCol == -1 || (inCol == -1 && outCol == -1 && tokenPriceCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[modelCol])))
			if !(strings.HasPrefix(raw, "pplx-") || strings.HasPrefix(raw, "sonar") || strings.HasPrefix(raw, "guardian-")) {
				continue
			}
			if !kit.IsValidModelID(raw) || seen[raw] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if tokenPriceCol >= 0 && tokenPriceCol < len(row) && inCol == -1 {
				if amt, ok := kit.ExtractPriceAmount(row[tokenPriceCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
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
					cell := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[outCol])))
					if strings.Contains(cell, "free") {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    "0",
							UnitSize:  "1000000",
							Unit:      "token",
						})
					} else if amt, ok := kit.ExtractPriceAmount(row[outCol]); ok {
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
				seen[raw] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  raw,
					DisplayName: raw,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Perplexity first-party models extracted")
	}
	return models, nil
}

func (p *PerplexityProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.perplexity.ai/docs/resources/changelog.md"}
}

func (p *PerplexityProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseEnglishReleaseNotes(body)
	activeYM := ""
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := rePerplexityBoldMon.FindStringSubmatch(line); m != nil {
			if ym := kit.NormalizeReleaseDate(m[1] + " " + m[2]); ym != "" {
				activeYM = ym
			}
			continue
		}
		if activeYM == "" || line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "deprecat") || strings.Contains(lower, "retir") {
			continue
		}
		if strings.HasPrefix(line, "### ") || strings.Contains(lower, "new model") || strings.Contains(lower, "releas") || strings.Contains(lower, "introduc") || strings.Contains(lower, "launch") {
			for _, mm := range rePerplexityModelID.FindAllStringSubmatch(line, -1) {
				id := strings.ToLower(strings.TrimSpace(mm[1]))
				if kit.IsValidModelID(id) {
					out[id] = kit.MergeReleaseDate(out[id], activeYM)
				}
			}
		}
	}
	return out, nil
}
