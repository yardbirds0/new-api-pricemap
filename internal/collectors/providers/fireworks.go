package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type FireworksProvider struct{}

func init() {
	collectors.Register(&FireworksProvider{})
}

func (p *FireworksProvider) ID() string   { return "fireworks-ai" }
func (p *FireworksProvider) Name() string { return "Fireworks AI" }

func (p *FireworksProvider) DefaultURLs() []string {
	return []string{
		"https://docs.fireworks.ai/serverless/pricing.md",
	}
}

func (p *FireworksProvider) AllowedHosts() []string {
	return []string{"docs.fireworks.ai", "api.fireworks.ai", "fireworks.ai"}
}

var (
	reFireworksLink = regexp.MustCompile(`\[([^\]]+)\]\(https?://(?:app\.)?fireworks\.ai/models/([a-zA-Z0-9_\-]+)/([a-zA-Z0-9._\-]+)\)`)
	reFireworksRate = regexp.MustCompile(`\\?\$([0-9.]+)\s*/\s*\\?\$([0-9.]+)\s*/\s*\\?\$([0-9.]+)`)
)

func (p *FireworksProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	lines := strings.Split(body, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ">"))
		if !strings.HasPrefix(trimmed, "|") || !strings.HasSuffix(trimmed, "|") {
			continue
		}
		parts := strings.Split(trimmed, "|")
		if len(parts) < 4 {
			continue
		}
		rawCol0 := strings.TrimSpace(parts[1])
		rawCol1 := strings.TrimSpace(parts[2])
		if kit.IsSeparatorRow([]string{rawCol0, rawCol1}) {
			continue
		}

		// Require an explicit Fireworks model catalog link so generic parameter-size tiers, regional "(US)" variants, and Fast/Ultra-fast duplicates collapse cleanly onto the canonical standard endpoint
		linkMatch := reFireworksLink.FindStringSubmatch(rawCol0)
		if len(linkMatch) == 0 {
			continue
		}
		displayName := kit.CleanTableCell(linkMatch[1])
		org := linkMatch[2]
		slug := linkMatch[3]
		modelID := "accounts/" + org + "/models/" + slug
		lowerDisp := strings.ToLower(displayName)
		lowerSlug := strings.ToLower(slug)
		if seen[modelID] ||
			strings.Contains(lowerDisp, "(us)") ||
			strings.Contains(lowerSlug, "whisper") ||
			strings.Contains(lowerSlug, "flux") ||
			strings.Contains(lowerSlug, "kontext") ||
			strings.Contains(lowerSlug, "playground-v") ||
			strings.Contains(lowerSlug, "stable-diffusion") {
			continue
		}

		cleanCol1 := kit.CleanTableCell(rawCol1)
		lowerCol1 := strings.ToLower(cleanCol1)
		if strings.Contains(lowerCol1, "step") || strings.Contains(lowerCol1, "image") || strings.Contains(lowerCol1, "minute") || strings.Contains(lowerCol1, "second") {
			continue
		}

		if rateMatch := reFireworksRate.FindStringSubmatch(rawCol1); len(rateMatch) > 0 {
			inAmt := rateMatch[1]
			cacheAmt := rateMatch[2]
			outAmt := rateMatch[3]

			comps := []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    inAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
			}
			if cacheAmt != "0.00" && cacheAmt != "0" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    cacheAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if outAmt != "0.00" && outAmt != "0" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: displayName,
				Currency:    "USD",
				Components:  comps,
			})
		} else if inAmt, ok := kit.ExtractPriceAmount(cleanCol1); ok && inAmt != "" {
			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: displayName,
				Currency:    "USD",
				Components: []collectors.ExtractedComponent{
					{
						Dimension: "input",
						Amount:    inAmt,
						UnitSize:  "1000000",
						Unit:      "token",
					},
				},
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Fireworks models extracted")
	}
	return models, nil
}
