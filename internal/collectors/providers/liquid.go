package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
)

// LiquidProvider parses official Hosted API pay-per-token pricing from liquid.ai/pricing
// for Liquid Foundation Models (LFM) and Liquid Decision Models (d1.x).
type LiquidProvider struct{}

func init() {
	collectors.Register(&LiquidProvider{})
}

func (p *LiquidProvider) ID() string   { return "liquid" }
func (p *LiquidProvider) Name() string { return "Liquid AI / LFM" }

func (p *LiquidProvider) DefaultURLs() []string {
	return []string{"https://www.liquid.ai/pricing"}
}

func (p *LiquidProvider) AllowedHosts() []string {
	return []string{"www.liquid.ai", "liquid.ai", "docs.liquid.ai"}
}

var (
	reLiquidScript     = regexp.MustCompile(`(?is)<(?:script|style)[^>]*>.*?</(?:script|style)>`)
	reLiquidTag        = regexp.MustCompile(`<[^>]+>`)
	reLiquidModelLine  = regexp.MustCompile(`^(?:LFM[0-9][A-Za-z0-9._-]*|d[0-9][A-Za-z0-9._-]*)$`)
	reLiquidDollarRate = regexp.MustCompile(`^\$([0-9]+(?:\.[0-9]+)?)$`)
)

func isLiquidLegacyModel(lowerID string) bool {
	return lowerID == "d1" || lowerID == "d1.1" || lowerID == "d1-ultra"
}

func (p *LiquidProvider) Parse(body, rawURL string) ([]collectors.ExtractedModel, error) {
	// Scope to Hosted API section so marketing/enterprise pricing ($10M, $2 free credit) is ignored.
	section := body
	if idx := strings.Index(section, "Hosted API"); idx >= 0 {
		// Jump to the second "Hosted API" occurrence if first is tab navigation button
		if idx2 := strings.Index(section[idx+10:], "Pay per token"); idx2 >= 0 {
			section = section[idx+10+idx2:]
		} else {
			section = section[idx:]
		}
	}
	if end := strings.Index(section, "The price is the same wherever you call"); end > 0 {
		section = section[:end]
	}

	cleanSection := reLiquidScript.ReplaceAllString(section, "")
	text := reLiquidTag.ReplaceAllString(cleanSection, "\n")
	rawLines := strings.Split(text, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		t := strings.TrimSpace(l)
		if t != "" {
			lines = append(lines, t)
		}
	}

	type liquidDraft struct {
		id      string
		display string
		comps   map[string]string
		inAudio bool
		inImage bool
	}

	var drafts []*liquidDraft
	seen := map[string]bool{}
	var cur *liquidDraft

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if reLiquidModelLine.MatchString(line) {
			low := strings.ToLower(line)
			if seen[low] {
				cur = nil
				continue
			}
			seen[low] = true
			cur = &liquidDraft{
				id:      low,
				display: line,
				comps:   map[string]string{},
			}
			drafts = append(drafts, cur)
			continue
		}
		if cur == nil {
			continue
		}
		ll := strings.ToLower(line)
		// Multimodal models (LFM3-Audio-2B, LFM3-Omni-2B, LFM3-VL-2B) list Text first,
		// then Image/Audio sub-rows. Keep the primary Text token rates.
		if ll == "audio" {
			cur.inAudio = true
			continue
		}
		if ll == "image" {
			cur.inImage = true
			continue
		}
		if ll == "text" {
			cur.inAudio = false
			cur.inImage = false
			continue
		}
		if cur.inAudio || cur.inImage {
			continue
		}

		var dim string
		switch ll {
		case "input":
			dim = "input"
		case "cached":
			dim = "cache_read"
		case "output":
			dim = "output"
		}
		if dim == "" {
			continue
		}
		if _, exists := cur.comps[dim]; exists {
			continue
		}
		if i+1 < len(lines) {
			if m := reLiquidDollarRate.FindStringSubmatch(lines[i+1]); m != nil {
				cur.comps[dim] = m[1]
				i++
			}
		}
	}

	var models []collectors.ExtractedModel
	for _, d := range drafts {
		var comps []collectors.ExtractedComponent
		for _, dim := range []string{"input", "output", "cache_read"} {
			if amt, ok := d.comps[dim]; ok && amt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: dim,
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
		}
		if len(comps) == 0 {
			continue
		}
		models = append(models, collectors.ExtractedModel{
			OfficialID:  d.id,
			DisplayName: d.display,
			Currency:    "USD",
			Legacy:      isLiquidLegacyModel(d.id),
			Components:  comps,
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Liquid AI hosted API models extracted")
	}
	return models, nil
}
