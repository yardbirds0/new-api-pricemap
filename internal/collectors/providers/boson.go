package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// BosonProvider extracts Boson AI Higgs TTS (3 / 3.1) and Higgs Realtime token pricing
// from boson.ai/pricing.
type BosonProvider struct{}

func init() {
	collectors.Register(&BosonProvider{})
}

func (p *BosonProvider) ID() string   { return "boson" }
func (p *BosonProvider) Name() string { return "Boson AI" }

func (p *BosonProvider) DefaultURLs() []string {
	return []string{"https://www.boson.ai/pricing"}
}

func (p *BosonProvider) AllowedHosts() []string {
	return []string{"www.boson.ai", "boson.ai", "docs.boson.ai"}
}

var (
	reBosonTTSRate   = regexp.MustCompile(`(?i)TTS\s+input\s*\(Chars\)\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1K\s*chars`)
	reBosonTTSVer    = regexp.MustCompile(`(?i)Same\s+price\s+for\s+Higgs\s+TTS\s+([0-9]+(?:\.[0-9]+)?)\s+and\s+([0-9]+(?:\.[0-9]+)?)`)
	reBosonRTInput   = regexp.MustCompile(`(?i)\bInput\s+tokens\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*tokens`)
	reBosonRTCached  = regexp.MustCompile(`(?i)\bCached\s+input\s+tokens\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*tokens`)
	reBosonRTOutput  = regexp.MustCompile(`(?i)\bOutput\s+tokens\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*tokens`)
)

func (p *BosonProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	if m := reBosonTTSRate.FindStringSubmatch(cleanText); len(m) == 2 {
		amt := m[1]
		versions := []string{"3"}
		if vm := reBosonTTSVer.FindStringSubmatch(cleanText); len(vm) == 3 {
			versions = []string{vm[1], vm[2]}
		}
		for _, v := range versions {
			id := "higgs-tts-" + strings.ToLower(strings.TrimSpace(v))
			if seen[id] {
				continue
			}
			seen[id] = true
			models = append(models, collectors.ExtractedModel{
				ModelType:   "tts",
				OfficialID:  id,
				DisplayName: "Higgs TTS " + v,
				Currency:    "USD",
				Components: []collectors.ExtractedComponent{{
					Dimension: "input",
					Amount:    amt,
					UnitSize:  "1000",
					Unit:      "character",
				}},
			})
		}
	}

	if inM := reBosonRTInput.FindStringSubmatch(cleanText); len(inM) == 2 {
		comps := []collectors.ExtractedComponent{{
			Dimension: "input",
			Amount:    inM[1],
			UnitSize:  "1000000",
			Unit:      "token",
		}}
		if outM := reBosonRTOutput.FindStringSubmatch(cleanText); len(outM) == 2 {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    outM[1],
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if cM := reBosonRTCached.FindStringSubmatch(cleanText); len(cM) == 2 {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    cM[1],
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		models = append(models, collectors.ExtractedModel{
			OfficialID:  "higgs-realtime",
			DisplayName: "Higgs Realtime",
			Currency:    "USD",
			Components:  comps,
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Boson AI models extracted")
	}
	return models, nil
}
