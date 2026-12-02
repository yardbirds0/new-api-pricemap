package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type UpstageProvider struct{}

func init() {
	collectors.Register(&UpstageProvider{})
}

func (p *UpstageProvider) ID() string   { return "upstage" }
func (p *UpstageProvider) Name() string { return "Upstage" }

func (p *UpstageProvider) DefaultURLs() []string {
	return []string{
		"https://www.upstage.ai/pricing/api",
		"https://console.upstage.ai/docs/models.md",
	}
}

func (p *UpstageProvider) AllowedHosts() []string {
	return []string{"www.upstage.ai", "console.upstage.ai", "api.upstage.ai", "upstage.ai"}
}

var (
	reUpstageCard      = regexp.MustCompile(`(?s)<div[^>]+class="[^"]*pricing-card-v2[^"]*"[^>]*>(.*?)</div></div></div></div>`)
	reUpstageH4        = regexp.MustCompile(`(?i)<h4[^>]*>([^<]+)</h4>`)
	reUpstageRate      = regexp.MustCompile(`(?i)data-rate="(input|cached|output)"[^>]*>([0-9]+(?:\.[0-9]+)?)<`)
	reUpstageConfig    = regexp.MustCompile(`modelTitle:\s*['"]([^'"]+)['"][^{]*?standard:\s*\[([^\]]+)\]`)
	reQuotePrice       = regexp.MustCompile(`['"]\$?([0-9.]+)['"]`)
	reUpstageMDSource  = regexp.MustCompile(`(?mi)^>\s*Source:\s*/docs/models/([a-z0-9][a-z0-9._-]+)`)
	reUpstageMDTitle   = regexp.MustCompile(`(?m)^#\s+([^\n]+)`)
	reUpstageMDPrice   = regexp.MustCompile(`(?mi)^-\s*\*\*Price\*\*:\s*(?:\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*tokens|(Free))\s*\((Input|Output|Cached)\s+Token\)`)
)

func (p *UpstageProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	// 0. Parse Upstage Console official model-card Markdown (console.upstage.ai/docs/models/*.md)
	if srcM := reUpstageMDSource.FindStringSubmatch(body); srcM != nil {
		modelID := strings.ToLower(strings.TrimSpace(srcM[1]))
		if modelID != "" && !strings.HasPrefix(modelID, "document-") && !strings.HasPrefix(modelID, "information-") && !strings.HasPrefix(modelID, "prebuilt-") {
			dispName := modelID
			if tm := reUpstageMDTitle.FindStringSubmatch(body); tm != nil {
				if dn := strings.TrimSpace(tm[1]); dn != "" {
					dispName = dn
				}
			}
			var comps []collectors.ExtractedComponent
			seenDim := map[string]bool{}
			for _, pm := range reUpstageMDPrice.FindAllStringSubmatch(body, -1) {
				amt := strings.TrimSpace(pm[1])
				if amt == "" && strings.EqualFold(strings.TrimSpace(pm[2]), "free") {
					amt = "0"
				}
				if amt == "" {
					continue
				}
				dim := ""
				switch strings.ToLower(strings.TrimSpace(pm[3])) {
				case "input":
					dim = "input"
				case "output":
					dim = "output"
				case "cached":
					dim = "cache_read"
				}
				if dim == "" || seenDim[dim] {
					continue
				}
				seenDim[dim] = true
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: dim,
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if len(comps) > 0 {
				return []collectors.ExtractedModel{{
					OfficialID:  modelID,
					DisplayName: dispName,
					Currency:    "USD",
					Components:  comps,
				}}, nil
			}
		}
	}

	// 1. Parse Webflow CMS pricing cards (<div class="pricing-card-v2"> ... data-rate="input|cached|output">)
	cardStarts := regexp.MustCompile(`class="[^"]*pricing-card-v2[^"]*"`).FindAllStringIndex(body, -1)
	for i, loc := range cardStarts {
		end := len(body)
		if i+1 < len(cardStarts) {
			end = cardStarts[i+1][0]
		}
		card := body[loc[0]:end]
		if !strings.Contains(card, "1M tokens") {
			continue
		}
		h4 := reUpstageH4.FindStringSubmatch(card)
		if h4 == nil {
			continue
		}
		dispName := strings.TrimSpace(h4[1])
		lowerDisp := strings.ToLower(dispName)
		if strings.Contains(lowerDisp, "document") || strings.Contains(lowerDisp, "extract") || strings.Contains(lowerDisp, "ocr") || strings.Contains(lowerDisp, "classify") {
			continue
		}
		modelID := strings.Join(strings.Fields(lowerDisp), "-")
		if modelID == "embed" {
			modelID = "embedding-query"
		} else if modelID == "embed-2" {
			modelID = "embedding-2"
		}
		if modelID == "" || seen[modelID] {
			continue
		}

		rates := map[string]string{}
		for _, rm := range reUpstageRate.FindAllStringSubmatch(card, -1) {
			rates[strings.ToLower(rm[1])] = rm[2]
		}
		if rates["input"] == "" {
			continue
		}

		comps := []collectors.ExtractedComponent{
			{Dimension: "input", Amount: rates["input"], UnitSize: "1000000", Unit: "token"},
		}
		if rates["cached"] != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read", Amount: rates["cached"], UnitSize: "1000000", Unit: "token",
			})
		}
		if rates["output"] != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output", Amount: rates["output"], UnitSize: "1000000", Unit: "token",
			})
		} else if strings.HasPrefix(modelID, "solar-") {
			// Solar Mini uses a single unified rate for input and output
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output", Amount: rates["input"], UnitSize: "1000000", Unit: "token",
			})
		}

		seen[modelID] = true
		models = append(models, collectors.ExtractedModel{
			OfficialID:  modelID,
			DisplayName: dispName,
			Currency:    "USD",
			Components:  comps,
		})
	}
	if len(models) > 0 {
		return models, nil
	}

	// 2. Fallback to inline JS config
	matches := reUpstageConfig.FindAllStringSubmatch(body, -1)
	if len(matches) > 0 {
		for _, m := range matches {
			dispName := strings.TrimSpace(m[1])
			modelID := strings.ToLower(dispName)
			modelID = strings.ReplaceAll(modelID, " ", "-")

			if seen[modelID] {
				continue
			}

			priceMatches := reQuotePrice.FindAllStringSubmatch(m[2], -1)
			if len(priceMatches) < 2 {
				continue
			}

			inAmt := priceMatches[0][1]
			var cacheAmt string
			var outAmt string

			if len(priceMatches) >= 3 {
				cacheAmt = priceMatches[1][1]
				outAmt = priceMatches[2][1]
			} else {
				outAmt = priceMatches[1][1]
			}

			comps := []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    inAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
				{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
			}

			if cacheAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    cacheAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: dispName,
				Currency:    "USD",
				Components:  comps,
			})
		}

		if len(models) > 0 {
			return models, nil
		}
	}

	// Fallback to table parser
	tables := kit.ExtractMarkdownTables(body)
	for _, t := range tables {
		for _, row := range t {
			if len(row) < 2 {
				continue
			}
			mID := kit.CleanTableCell(row[0])
			amt, _ := kit.ExtractPriceAmount(row[1])
			if mID != "" && amt != "" {
				return []collectors.ExtractedModel{
					{
						OfficialID:  mID,
						DisplayName: mID,
						Currency:    "USD",
						Components: []collectors.ExtractedComponent{
							{Dimension: "input", Amount: amt, UnitSize: "1000000", Unit: "token"},
						},
					},
				}, nil
			}
		}
	}

	return nil, nil
}

var (
	reUpstageModelCode = regexp.MustCompile("`([a-z0-9-]+)`")
	reUpstageModelWord = regexp.MustCompile(`\b(solar-[a-z0-9.-]+)\b`)
	reUpstageRelCell   = regexp.MustCompile(`(?is)Release\s*date\s*</t[dh]>\s*<td[^>]*>\s*(202\d-\d{1,2}-\d{1,2})\s*<`)
	reUpstageYYMMDD    = regexp.MustCompile(`-(2[4-9])(0[1-9]|1[0-2])([0-3]\d)$`)
	reUpstageFamilyHyp = regexp.MustCompile(`^(solar-(?:pro|mini))(\d+)(?:-|$)`)
)

func expandUpstageAliases(id string) []string {
	out := []string{id}
	if m := reUpstageFamilyHyp.FindStringSubmatch(id); m != nil {
		// Map solar-pro4 -> solar-pro-4, solar-pro3 -> solar-pro-3, solar-mini4 -> solar-mini-4
		hyphenAlias := m[1] + "-" + m[2]
		out = append(out, m[1]+m[2], hyphenAlias)
	} else if strings.HasPrefix(id, "solar-pro-") {
		out = append(out, "solar-pro")
	} else if strings.HasPrefix(id, "solar-mini-") && !strings.Contains(id, "-ja-") {
		out = append(out, "solar-mini")
	}
	return out
}

func extractUpstageHeadingIDs(line string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, m := range reUpstageModelCode.FindAllStringSubmatch(line, -1) {
		id := strings.ToLower(strings.TrimSpace(m[1]))
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		for _, m := range reUpstageModelWord.FindAllStringSubmatch(strings.ToLower(line), -1) {
			id := strings.TrimSpace(m[1])
			if id != "" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func (p *UpstageProvider) DefaultReleaseURLs() []string {
	return []string{"https://console.upstage.ai/docs/models/history.md"}
}

func (p *UpstageProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	sections := strings.Split("\n"+body, "\n## ")
	for _, sec := range sections {
		if strings.TrimSpace(sec) == "" {
			continue
		}
		lines := strings.SplitN(sec, "\n", 2)
		heading := lines[0]
		rest := ""
		if len(lines) > 1 {
			rest = lines[1]
		}
		ids := extractUpstageHeadingIDs(heading)
		subSections := strings.Split("\n"+rest, "\n### ")
		for idx, sub := range subSections {
			subIDs := ids
			if idx > 0 {
				subLine := strings.SplitN(sub, "\n", 2)[0]
				if found := extractUpstageHeadingIDs(subLine); len(found) > 0 {
					subIDs = found
				}
			}
			relDate := ""
			if dm := reUpstageRelCell.FindStringSubmatch(sub); dm != nil {
				relDate = dm[1]
			} else {
				for _, id := range subIDs {
					if ym := reUpstageYYMMDD.FindStringSubmatch(id); ym != nil {
						relDate = "20" + ym[1] + "-" + ym[2] + "-" + ym[3]
						break
					}
				}
			}
			if relDate == "" {
				continue
			}
			for _, id := range subIDs {
				for _, alias := range expandUpstageAliases(id) {
					if kit.IsValidModelID(alias) {
						out[alias] = kit.MergeReleaseDate(out[alias], relDate)
					}
				}
			}
		}
	}
	return out, nil
}
