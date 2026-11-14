package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type MistralProvider struct{}

func init() {
	collectors.Register(&MistralProvider{})
}

func (p *MistralProvider) ID() string   { return "mistral" }
func (p *MistralProvider) Name() string { return "Mistral AI" }

func (p *MistralProvider) DefaultURLs() []string {
	return []string{
		"https://docs.mistral.ai/inference/pricing.md",
		"https://docs.mistral.ai/deployment/laplateforme/pricing",
	}
}

func (p *MistralProvider) AllowedHosts() []string {
	return []string{"docs.mistral.ai", "api.mistral.ai"}
}

var (
	reMistralCachedIn = regexp.MustCompile(`(?i)cached\s+input\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
	reMistralOut      = regexp.MustCompile(`(?i)\boutput\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
	reMistralSingle   = regexp.MustCompile(`(?i)^\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens\s*$`)
	reMistralAnyIn    = regexp.MustCompile(`(?i)\binput\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
)

func (p *MistralProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	tables = append(tables, kit.ExtractHTMLTables(body)...)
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
		modelCol := -1
		apiCol := -1
		priceCol := -1
		inputCol := -1
		cacheCol := -1
		outputCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "api name") || strings.Contains(hl, "endpoint"):
				apiCol = idx
			case modelCol == -1 && strings.Contains(hl, "model"):
				modelCol = idx
			case strings.Contains(hl, "cached") || strings.Contains(hl, "cache"):
				cacheCol = idx
			case strings.Contains(hl, "input"):
				if inputCol == -1 {
					inputCol = idx
				}
			case strings.Contains(hl, "output"):
				if outputCol == -1 {
					outputCol = idx
				}
			case hl == "price" || hl == "pricing":
				priceCol = idx
			}
		}

		// Format A: 3-column official Markdown table (Model | API name | Price)
		if apiCol >= 0 && priceCol >= 0 {
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= apiCol || len(row) <= priceCol {
					continue
				}
				rawAPI := kit.CleanTableCell(row[apiCol])
				if rawAPI == "" || strings.EqualFold(rawAPI, "API name") || rawAPI == "-" {
					continue
				}
				fields := strings.Fields(rawAPI)
				if len(fields) == 0 {
					continue
				}
				officialID := strings.TrimSpace(strings.Trim(fields[0], ",;"))
				if !kit.IsValidModelID(officialID) || seen[officialID] {
					continue
				}

				displayName := officialID
				if modelCol >= 0 && modelCol < len(row) {
					if dn := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(kit.CleanTableCell(row[modelCol]), "↗", ""), "→", "")); dn != "" {
						displayName = dn
					}
				}

				priceText := kit.CleanTableCell(row[priceCol])
				lowerPrice := strings.ToLower(priceText)
				if strings.Contains(lowerPrice, "/1000 pages") || strings.Contains(lowerPrice, "/m chars") {
					continue
				}

				// Strip "Cached input $X /M Tokens" before matching plain "Input $Y /M Tokens"
				var comps []collectors.ExtractedComponent
				cachedMatch := reMistralCachedIn.FindStringSubmatch(priceText)
				strippedForInput := reMistralCachedIn.ReplaceAllString(priceText, " ")
				inMatch := reMistralAnyIn.FindStringSubmatch(strippedForInput)
				outMatch := reMistralOut.FindStringSubmatch(priceText)

				if inMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    inMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if cachedMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cachedMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if outMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if len(comps) == 0 {
					if singleMatch := reMistralSingle.FindStringSubmatch(priceText); singleMatch != nil {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    singleMatch[1],
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}

				if len(comps) > 0 {
					seen[officialID] = true
					models = append(models, collectors.ExtractedModel{
						OfficialID:  officialID,
						DisplayName: displayName,
						Currency:    "USD",
						ReleasedAt:  extractMistralReleaseDate(officialID),
						Components:  comps,
					})
				}
			}
			continue
		}

		// Format B: Multi-column table (Model | Input | Cached | Output)
		if modelCol == -1 || (inputCol == -1 && outputCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.EqualFold(rawModel, "Model") {
				continue
			}
			rawModel = strings.ReplaceAll(rawModel, "↗", "")
			rawModel = strings.ReplaceAll(rawModel, "→", "")
			rawModel = strings.TrimSpace(rawModel)
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}

			officialID := ""
			if apiCol >= 0 && apiCol < len(row) {
				if fields := strings.Fields(kit.CleanTableCell(row[apiCol])); len(fields) > 0 {
					officialID = fields[0]
				}
			}
			if officialID == "" {
				officialID = strings.Join(strings.Fields(strings.ToLower(rawModel)), "-")
			}
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: rawModel,
					Currency:    "USD",
					ReleasedAt:  extractMistralReleaseDate(officialID),
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}

var (
	reMistralYYMM      = regexp.MustCompile(`-(2[2-9])(0[1-9]|1[0-2])(?:$|-|:)`)
	reMistralSlugYM    = regexp.MustCompile(`/models/([a-z0-9-]+)-(2[2-9])-(0[1-9]|1[0-2])\)`)
	reMistralRowBacktk = regexp.MustCompile("`([a-zA-Z0-9][a-zA-Z0-9._-]+)`")
)

func extractMistralReleaseDate(apiID string) string {
	out := kit.ExtractDateFromModelID(apiID)
	if m := reMistralYYMM.FindStringSubmatch(strings.ToLower(apiID)); m != nil {
		out = kit.MergeReleaseDate(out, "20"+m[1]+"-"+m[2])
	}
	return out
}

func (p *MistralProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.mistral.ai/models.md"}
}

func (p *MistralProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	for _, table := range kit.ExtractMarkdownTables(body) {
		if len(table) < 2 {
			continue
		}
		apiCol, summaryCol := -1, -1
		for idx, h := range table[0] {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if strings.Contains(hl, "api name") {
				apiCol = idx
			} else if strings.Contains(hl, "summary") || strings.Contains(hl, "description") {
				summaryCol = idx
			}
		}
		if apiCol < 0 {
			continue
		}
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= apiCol {
				continue
			}
			rawCell := row[apiCol]
			apiID := ""
			if m := reMistralRowBacktk.FindStringSubmatch(rawCell); m != nil {
				apiID = strings.ToLower(strings.TrimSpace(m[1]))
			} else {
				apiID = strings.ToLower(kit.CleanTableCell(rawCell))
			}
			if !kit.IsValidModelID(apiID) {
				continue
			}
			if d := extractMistralReleaseDate(apiID); d != "" {
				out[apiID] = kit.MergeReleaseDate(out[apiID], d)
			}
			if m := reMistralSlugYM.FindStringSubmatch(strings.Join(row, " ")); m != nil {
				out[apiID] = kit.MergeReleaseDate(out[apiID], "20"+m[2]+"-"+m[3])
			}
			if summaryCol >= 0 && summaryCol < len(row) {
				if norm := kit.NormalizeReleaseDate(kit.CleanTableCell(row[summaryCol])); norm != "" {
					out[apiID] = kit.MergeReleaseDate(out[apiID], norm)
				}
			}
		}
	}
	return out, nil
}
