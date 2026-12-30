package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// RevAIProvider extracts Rev AI pay-as-you-go Speech-to-Text rates (Reverb, Reverb Foreign,
// Whisper Large) from rev.ai/pricing.
type RevAIProvider struct{}

func init() {
	collectors.Register(&RevAIProvider{})
}

func (p *RevAIProvider) ID() string   { return "revai" }
func (p *RevAIProvider) Name() string { return "Rev AI" }

func (p *RevAIProvider) DefaultURLs() []string {
	return []string{"https://www.rev.ai/pricing"}
}

func (p *RevAIProvider) AllowedHosts() []string {
	return []string{"www.rev.ai", "rev.ai", "docs.rev.ai"}
}

var (
	reRevReverb        = regexp.MustCompile(`(?i)\bReverb\s+Transcription\s*\$([0-9]+(?:\.[0-9]+)?)\s*per\s*(hour|minute)`)
	reRevReverbForeign = regexp.MustCompile(`(?i)\bReverb\s+Foreign\s+Language\s+Transcription\s*\$([0-9]+(?:\.[0-9]+)?)\s*per\s*(hour|minute)`)
	reRevWhisper       = regexp.MustCompile(`(?i)\bWhisper\s+Large\s+Transcription\s*\$([0-9]+(?:\.[0-9]+)?)\s*per\s*(hour|minute)`)
)

func (p *RevAIProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	add := func(id, disp, amt, unit string) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   "asr",
			OfficialID:  id,
			DisplayName: disp,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  "1",
				Unit:      strings.ToLower(unit),
			}},
		})
	}

	if m := reRevReverb.FindStringSubmatch(cleanText); len(m) == 3 {
		add("reverb", "Rev AI Reverb", m[1], m[2])
	}
	if m := reRevReverbForeign.FindStringSubmatch(cleanText); len(m) == 3 {
		add("reverb-foreign", "Rev AI Reverb Foreign Language", m[1], m[2])
	}
	if m := reRevWhisper.FindStringSubmatch(cleanText); len(m) == 3 {
		add("whisper-large", "Whisper Large (Rev AI)", m[1], m[2])
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Rev AI ASR models extracted")
	}
	return models, nil
}
