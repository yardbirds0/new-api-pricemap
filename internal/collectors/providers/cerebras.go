package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type CerebrasProvider struct{}

func init() {
	collectors.Register(&CerebrasProvider{})
}

func (p *CerebrasProvider) ID() string   { return "cerebras" }
func (p *CerebrasProvider) Name() string { return "Cerebras" }

func (p *CerebrasProvider) DefaultURLs() []string {
	return []string{
		"https://inference-docs.cerebras.ai/models/overview.md",
	}
}

func (p *CerebrasProvider) AllowedHosts() []string {
	return []string{"cerebras.ai", "www.cerebras.ai", "api.cerebras.ai", "inference-docs.cerebras.ai"}
}

var reCerebrasModelMDLink = regexp.MustCompile(`https://inference-docs\.cerebras\.ai/models/([a-z0-9._-]+\.md)`)

// DiscoverPricingURLs follows live per-model markdown documentation links from Cerebras's
// model catalog overview so newly launched models are picked up without a hardcoded list.
func (p *CerebrasProvider) DiscoverPricingURLs(body, url string) []string {
	if !strings.Contains(strings.ToLower(url), "/models/overview") {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range reCerebrasModelMDLink.FindAllStringSubmatch(body, -1) {
		slug := strings.ToLower(strings.TrimSpace(m[1]))
		if slug == "overview.md" || slug == "choose-a-model.md" {
			continue
		}
		full := m[0]
		if !seen[full] {
			seen[full] = true
			out = append(out, full)
		}
	}
	return out
}

var (
	reCerebrasModelID   = regexp.MustCompile("(?i)Model\\s+ID\\s*:\\s*`([^`]+)`")
	reCerebrasMDHeading = regexp.MustCompile(`(?m)^#\s+([^\n]+)$`)
	reCerebrasInlinePr  = regexp.MustCompile(`(?i)pricing\s*:\s*\\?\$([0-9]+(?:\.[0-9]+)?)\s*per\s*million\s*input\s*tokens[^$\n]{0,30}\\?\$([0-9]+(?:\.[0-9]+)?)\s*per\s*million\s*output\s*tokens`)
	reCerebrasSecPr     = regexp.MustCompile(`(?is)###\s*Pricing[\s\S]{0,120}?\\?\$([0-9]+(?:\.[0-9]+)?)\s+\\?\$([0-9]+(?:\.[0-9]+)?)`)
)

func (p *CerebrasProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// 1. Parse official Cerebras Shared Inference model Markdown docs (inference-docs.cerebras.ai/models/*.md)
	if idM := reCerebrasModelID.FindStringSubmatch(body); len(idM) == 2 {
		id := strings.TrimSpace(idM[1])
		disp := id
		if hm := reCerebrasMDHeading.FindStringSubmatch(body); len(hm) == 2 {
			disp = strings.TrimSpace(hm[1])
		}
		var inAmt, outAmt string
		if pm := reCerebrasInlinePr.FindStringSubmatch(body); len(pm) == 3 {
			inAmt, outAmt = pm[1], pm[2]
		} else if pm := reCerebrasSecPr.FindStringSubmatch(body); len(pm) == 3 {
			inAmt, outAmt = pm[1], pm[2]
		}
		if kit.IsValidModelID(id) && inAmt != "" {
			comps := []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    inAmt,
				UnitSize:  "1000000",
				Unit:      "token",
			}}
			if outAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			return []collectors.ExtractedModel{{
				OfficialID:  id,
				DisplayName: disp,
				Currency:    "USD",
				Components:  comps,
			}}, nil
		}
	}

	// 2. Fallback: HTML/Markdown pricing tables
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables or model pricing docs found")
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
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := kit.CleanTableCell(row[modelCol])
			if raw == "" || strings.EqualFold(raw, "Model") {
				continue
			}
			id := strings.ToLower(strings.ReplaceAll(raw, " ", "-"))
			if seen[id] {
				continue
			}

			var comps []collectors.ExtractedComponent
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

			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: raw,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
