package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// SakanaProvider parses Sakana AI official pay-as-you-go token pricing from console.sakana.ai/pricing
// (Fugu, Fugu Ultra, Fugu Max, and Sakana Namazu).
type SakanaProvider struct{}

func init() {
	collectors.Register(&SakanaProvider{})
}

func (p *SakanaProvider) ID() string   { return "sakana" }
func (p *SakanaProvider) Name() string { return "Sakana AI / Fugu & Namazu" }

func (p *SakanaProvider) DefaultURLs() []string {
	return []string{"https://console.sakana.ai/pricing"}
}

func (p *SakanaProvider) AllowedHosts() []string {
	return []string{"console.sakana.ai", "sakana.ai"}
}

var (
	reSakanaHeading = regexp.MustCompile(`(?is)<h([234])[^>]*>(.*?)</h[234]>`)
	reSakanaCodeID  = regexp.MustCompile(`(?is)<code[^>]*>\s*([a-z0-9][a-z0-9._-]+)\s*</code>`)
)

func sakanaModelIDFromSection(heading, sectionHTML string) (id string, display string) {
	hClean := strings.TrimSpace(kit.CleanTableCell(heading))
	hl := strings.ToLower(hClean)
	if hl == "" || strings.Contains(hl, "subscription") || strings.Contains(hl, "usage") ||
		strings.Contains(hl, "tool") || strings.Contains(hl, "cyber") || strings.Contains(hl, "pay as you go") {
		return "", ""
	}
	// If heading itself is an explicit model slug (e.g., sakana-namazu-v1.0)
	if strings.HasPrefix(hl, "sakana-") || strings.HasPrefix(hl, "fugu-") {
		return hl, hClean
	}
	// Prefer explicit <code> model identifier in the section intro before <table>
	intro := sectionHTML
	if tIdx := strings.Index(strings.ToLower(intro), "<table"); tIdx >= 0 {
		intro = intro[:tIdx]
	}
	for _, m := range reSakanaCodeID.FindAllStringSubmatch(intro, -1) {
		cand := strings.ToLower(strings.TrimSpace(m[1]))
		if strings.HasPrefix(cand, "fugu") || strings.HasPrefix(cand, "sakana-") {
			return cand, hClean
		}
	}
	switch hl {
	case "fugu":
		return "fugu", "Fugu"
	case "fugu ultra":
		return "fugu-ultra-v2.0", "Fugu Ultra"
	case "fugu max":
		return "fugu-max-v1.0", "Fugu Max"
	}
	return "", ""
}

func (p *SakanaProvider) Parse(body, rawURL string) ([]collectors.ExtractedModel, error) {
	locs := reSakanaHeading.FindAllStringSubmatchIndex(body, -1)
	if len(locs) == 0 {
		return nil, collectors.FormatError(p.ID(), "no headings found in sakana pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for i, loc := range locs {
		headingRaw := body[loc[4]:loc[5]]
		secStart := loc[1]
		secEnd := len(body)
		if i+1 < len(locs) {
			secEnd = locs[i+1][0]
		}
		secHTML := body[secStart:secEnd]

		modelID, dispName := sakanaModelIDFromSection(headingRaw, secHTML)
		if modelID == "" || seen[modelID] {
			continue
		}

		tables := kit.ExtractHTMLTables(secHTML)
		if len(tables) == 0 {
			continue
		}

		var comps []collectors.ExtractedComponent
		seenDim := map[string]bool{}

		for _, tbl := range tables {
			if len(tbl) < 2 {
				continue
			}
			// Find standard price column (first column with "price", "standard", or "below")
			priceCol := -1
			for ci, h := range tbl[0] {
				hl := strings.ToLower(strings.TrimSpace(h))
				if ci == 0 {
					continue
				}
				if strings.Contains(hl, "standard") || strings.Contains(hl, "below") || hl == "price" {
					priceCol = ci
					break
				}
			}
			if priceCol == -1 && len(tbl[0]) >= 2 && strings.Contains(strings.ToLower(tbl[0][0]), "token") {
				priceCol = 1
			}
			if priceCol == -1 {
				continue
			}

			for _, row := range tbl[1:] {
				if len(row) <= priceCol {
					continue
				}
				label := strings.ToLower(strings.TrimSpace(row[0]))
				var dim string
				switch {
				case strings.Contains(label, "cached"):
					dim = "cache_read"
				case strings.Contains(label, "input"):
					dim = "input"
				case strings.Contains(label, "output"):
					dim = "output"
				}
				if dim == "" || seenDim[dim] {
					continue
				}
				if amt, ok := kit.ExtractPriceAmount(row[priceCol]); ok {
					seenDim[dim] = true
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: dim,
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
		}

		if len(comps) > 0 {
			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: dispName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Sakana AI models extracted from pricing tables")
	}
	return models, nil
}
