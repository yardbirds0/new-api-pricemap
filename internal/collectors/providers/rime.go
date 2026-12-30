package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// RimeProvider extracts Rime pay-as-you-go TTS (Mist v3, Coda v2) and STT rates from rime.ai/pricing.
type RimeProvider struct{}

func init() {
	collectors.Register(&RimeProvider{})
}

func (p *RimeProvider) ID() string   { return "rime" }
func (p *RimeProvider) Name() string { return "Rime" }

func (p *RimeProvider) DefaultURLs() []string {
	return []string{"https://rime.ai/pricing"}
}

func (p *RimeProvider) AllowedHosts() []string {
	return []string{"rime.ai", "www.rime.ai", "docs.rime.ai"}
}

var (
	reRimeMist = regexp.MustCompile(`(?i)\bMist\s+(v[0-9]+(?:\.[0-9]+)?)\s+is\s+\$([0-9]+(?:\.[0-9]+)?)\s+per\s+minute`)
	reRimeCoda = regexp.MustCompile(`(?i)\bCoda(?:\s+(v[0-9]+(?:\.[0-9]+)?))?\s+is\s+\$([0-9]+(?:\.[0-9]+)?)\s+per\s+minute`)
	reRimeSTT  = regexp.MustCompile(`(?i)\bRime\s+STT[^.\n]{0,80}\$([0-9]+(?:\.[0-9]+)?)\s+per\s+minute`)
)

func (p *RimeProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	add := func(id, disp, modelType, amt string) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   modelType,
			OfficialID:  id,
			DisplayName: disp,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  "1",
				Unit:      "minute",
			}},
		})
	}

	if m := reRimeMist.FindStringSubmatch(cleanText); len(m) == 3 {
		ver := strings.ToLower(m[1])
		add("mist-"+ver, "Rime Mist "+ver, "tts", m[2])
	}
	if m := reRimeCoda.FindStringSubmatch(cleanText); len(m) == 3 {
		ver := strings.ToLower(strings.TrimSpace(m[1]))
		if ver == "" {
			add("coda", "Rime Coda", "tts", m[2])
		} else {
			add("coda-"+ver, "Rime Coda "+ver, "tts", m[2])
		}
	}
	if m := reRimeSTT.FindStringSubmatch(cleanText); len(m) == 2 {
		add("rime-stt", "Rime STT", "asr", m[1])
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Rime speech models extracted")
	}
	return models, nil
}
