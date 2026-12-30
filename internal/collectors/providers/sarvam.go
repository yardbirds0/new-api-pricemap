package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// SarvamProvider extracts Sarvam AI pay-as-you-go TTS (Bulbul) and STT (Saaras)
// official API pricing in INR from sarvam.ai/api-pricing.
type SarvamProvider struct{}

func init() {
	collectors.Register(&SarvamProvider{})
}

func (p *SarvamProvider) ID() string   { return "sarvam" }
func (p *SarvamProvider) Name() string { return "Sarvam AI" }

func (p *SarvamProvider) DefaultURLs() []string {
	return []string{"https://www.sarvam.ai/api-pricing"}
}

func (p *SarvamProvider) AllowedHosts() []string {
	return []string{"www.sarvam.ai", "sarvam.ai", "docs.sarvam.ai"}
}

var (
	reSarvamBulbulRow = regexp.MustCompile(`(?i)\b(Bulbul\s+V[0-9]+(?:\s+Flash)?)\s*,\s*real-?time\s*per\s*1,000\s*characters\s*₹\s*([0-9]+(?:\.[0-9]+)?)`)
	reSarvamBulbulAlt = regexp.MustCompile(`(?i)\b(Bulbul\s+V[0-9]+(?:\s+Flash)?)\s+text\s+to\s+speech\s+at\s+₹\s*([0-9]+(?:\.[0-9]+)?)\s*per\s*1,000\s*characters`)
	reSarvamSTTBase   = regexp.MustCompile(`(?i)Speech\s+to\s+text\s+at\s+₹\s*([0-9]+(?:\.[0-9]+)?)\s*per\s*minute`)
)

func (p *SarvamProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	add := func(id, disp, modelType, amt, unitSize, unit string) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   modelType,
			OfficialID:  id,
			DisplayName: disp,
			Currency:    "INR",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  unitSize,
				Unit:      unit,
			}},
		})
	}

	for _, re := range []*regexp.Regexp{reSarvamBulbulRow, reSarvamBulbulAlt} {
		for _, m := range re.FindAllStringSubmatch(cleanText, -1) {
			name := strings.Join(strings.Fields(strings.TrimSpace(m[1])), " ")
			id := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
			if kit.IsValidModelID(id) {
				add(id, "Sarvam "+name, "tts", m[2], "1000", "character")
			}
		}
	}

	if m := reSarvamSTTBase.FindStringSubmatch(cleanText); len(m) == 2 {
		add("saaras-v4", "Sarvam Saaras STT", "asr", m[1], "1", "minute")
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Sarvam AI speech models extracted")
	}
	return models, nil
}
