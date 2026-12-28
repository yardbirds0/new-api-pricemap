package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
)

type ElevenLabsProvider struct{}

func init() {
	collectors.Register(&ElevenLabsProvider{})
}

func (p *ElevenLabsProvider) ID() string   { return "elevenlabs" }
func (p *ElevenLabsProvider) Name() string { return "ElevenLabs" }

func (p *ElevenLabsProvider) DefaultURLs() []string {
	return []string{"https://elevenlabs.io/pricing/api"}
}

func (p *ElevenLabsProvider) AllowedHosts() []string {
	return []string{"elevenlabs.io", "api.elevenlabs.io"}
}

var reElevenDollar = regexp.MustCompile(`^\$([0-9]+(?:\.[0-9]+)?)$`)

func mapElevenLabsCardModel(heading, category string) (officialID, displayName, modelType string, ok bool) {
	hl := strings.ToLower(strings.TrimSpace(heading))
	cat := strings.ToLower(strings.TrimSpace(category))

	switch cat {
	case "text to speech":
		switch hl {
		case "v4", "eleven v4":
			return "eleven_v4", "Eleven v4", "tts", true
		case "v4 turbo", "eleven v4 turbo":
			return "eleven_v4_turbo", "Eleven v4 Turbo", "tts", true
		case "v3", "eleven v3":
			return "eleven_v3", "Eleven v3", "tts", true
		case "v3 conversational", "eleven v3 conversational":
			return "eleven_v3_conversational", "Eleven v3 Conversational", "tts", true
		case "v2 multilingual", "multilingual v2", "eleven multilingual v2":
			return "eleven_multilingual_v2", "Eleven Multilingual v2", "tts", true
		case "flash / turbo", "flash v2.5", "eleven flash v2.5":
			return "eleven_flash_v2_5", "Eleven Flash v2.5", "tts", true
		}
	case "speech to text":
		switch hl {
		case "scribe v3":
			return "scribe_v3", "Scribe v3", "asr", true
		case "scribe v3 live":
			return "scribe_v3_live", "Scribe v3 Live", "asr", true
		case "scribe v2":
			return "scribe_v2", "Scribe v2", "asr", true
		case "scribe v2 medical":
			return "scribe_v2_medical", "Scribe v2 Medical", "asr", true
		case "scribe v2 realtime":
			return "scribe_v2_realtime", "Scribe v2 Realtime", "asr", true
		case "scribe v1":
			return "scribe_v1", "Scribe v1", "asr", true
		}
	}
	return "", "", "", false
}

func (p *ElevenLabsProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	lines := strings.Split(body, "\n")
	for i := 0; i < len(lines); i++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, "### ") {
			continue
		}
		heading := strings.TrimSpace(strings.TrimPrefix(tr, "### "))
		if heading == "" {
			continue
		}

		// Scan up to 14 lines inside this pricing card until the next heading.
		var category, priceAmt, unit, unitSize string
		for j := i + 1; j < len(lines) && j <= i+14; j++ {
			l := strings.TrimSpace(lines[j])
			if strings.HasPrefix(l, "##") {
				break
			}
			if l == "" {
				continue
			}
			low := strings.ToLower(l)
			if category == "" && (low == "text to speech" || low == "speech to text") {
				category = l
				continue
			}
			if priceAmt == "" {
				if m := reElevenDollar.FindStringSubmatch(l); m != nil {
					priceAmt = m[1]
					continue
				}
			}
			if unit == "" {
				switch {
				case strings.Contains(low, "price per 1k characters"):
					unit, unitSize = "character", "1000"
				case strings.Contains(low, "price per 1m characters"):
					unit, unitSize = "character", "1000000"
				case strings.Contains(low, "price per hour"):
					unit, unitSize = "hour", "1"
				case strings.Contains(low, "price per minute"):
					unit, unitSize = "minute", "1"
				}
			}
		}

		if category == "" || priceAmt == "" || unit == "" {
			continue
		}
		officialID, displayName, modelType, ok := mapElevenLabsCardModel(heading, category)
		if !ok || seen[officialID] {
			continue
		}
		seen[officialID] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   modelType,
			OfficialID:  officialID,
			DisplayName: displayName,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    priceAmt,
				UnitSize:  unitSize,
				Unit:      unit,
			}},
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no ElevenLabs TTS/ASR models extracted from pricing page")
	}
	return models, nil
}
