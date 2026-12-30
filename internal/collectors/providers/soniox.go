package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// SonioxProvider extracts Soniox Speech-to-Text (async & real-time) and Text-to-Speech
// official pay-as-you-go API rates from soniox.com/pricing.
type SonioxProvider struct{}

func init() {
	collectors.Register(&SonioxProvider{})
}

func (p *SonioxProvider) ID() string   { return "soniox" }
func (p *SonioxProvider) Name() string { return "Soniox" }

func (p *SonioxProvider) DefaultURLs() []string {
	return []string{"https://soniox.com/pricing"}
}

func (p *SonioxProvider) AllowedHosts() []string {
	return []string{"soniox.com", "www.soniox.com", "docs.soniox.com"}
}

var (
	reSonioxSTTAsync = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour\s+for\s+async`)
	reSonioxSTTRT    = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour\s+for\s+real-?time`)
	reSonioxSTTRTB   = regexp.MustCompile(`(?i)real-?time\s+streaming\s+is\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour\s+and\s+async\s+file\s+transcription\s+is\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour`)
	reSonioxTTSTok   = regexp.MustCompile(`(?i)TTS\s+from\s+\$([0-9]+(?:\.[0-9]+)?)\s+per\s+1M\s+tokens`)
	reSonioxTTSOut   = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+1M\s+tokens[^$]{0,200}Equivalent\s+to\s+about\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour\s+of\s+generated\s+speech`)
	reSonioxTTSHour  = regexp.MustCompile(`(?i)about\s+\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hour\s+of\s+generated\s+speech`)
	reSonioxModelVer = regexp.MustCompile(`(?i)\bstt-rt-(v[0-9]+)\b`)
)

func (p *SonioxProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	ver := "v6"
	if vm := reSonioxModelVer.FindStringSubmatch(body); len(vm) == 2 {
		ver = strings.ToLower(vm[1])
	}

	asyncAmt, rtAmt := "", ""
	if m := reSonioxSTTRTB.FindStringSubmatch(cleanText); len(m) == 3 {
		rtAmt = m[1]
		asyncAmt = m[2]
	}
	if asyncAmt == "" {
		if m := reSonioxSTTAsync.FindStringSubmatch(cleanText); len(m) == 2 {
			asyncAmt = m[1]
		}
	}
	if rtAmt == "" {
		if m := reSonioxSTTRT.FindStringSubmatch(cleanText); len(m) == 2 {
			rtAmt = m[1]
		}
	}

	if asyncAmt != "" {
		id := "stt-async-" + ver
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   "asr",
			OfficialID:  id,
			DisplayName: "Soniox " + strings.ToUpper(ver) + " Async",
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    asyncAmt,
				UnitSize:  "1",
				Unit:      "hour",
			}},
		})
	}
	if rtAmt != "" {
		id := "stt-rt-" + ver
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   "asr",
			OfficialID:  id,
			DisplayName: "Soniox " + strings.ToUpper(ver) + " Real-Time",
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    rtAmt,
				UnitSize:  "1",
				Unit:      "hour",
			}},
		})
	}

	// Soniox TTS (tts-rt-v2): token-billed ($4/1M input text tokens, $21.50/1M output audio tokens, ~$0.70/hr)
	ttsIn, ttsOut, ttsHour := "", "", ""
	if m := reSonioxTTSTok.FindStringSubmatch(body); len(m) == 2 {
		ttsIn = m[1]
	}
	if m := reSonioxTTSOut.FindStringSubmatch(cleanText); len(m) == 3 {
		ttsOut = m[1]
		ttsHour = m[2]
	} else if m := reSonioxTTSHour.FindStringSubmatch(cleanText); len(m) == 2 {
		ttsHour = m[1]
	}
	if ttsIn != "" || ttsHour != "" {
		var comps []collectors.ExtractedComponent
		ext := map[string]any{}
		if ttsIn != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    ttsIn,
				UnitSize:  "1000000",
				Unit:      "token",
			})
			if ttsOut != "" && ttsOut != ttsIn {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    ttsOut,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if ttsHour != "" {
				ext["estimated_per_hour_usd"] = ttsHour
			}
		} else {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    ttsHour,
				UnitSize:  "1",
				Unit:      "hour",
			})
		}
		if len(ext) == 0 {
			ext = nil
		}
		models = append(models, collectors.ExtractedModel{
			ModelType:       "tts",
			OfficialID:      "tts-rt-v2",
			DisplayName:     "Soniox TTS RT v2",
			Currency:        "USD",
			ExtendedPricing: ext,
			Components:      comps,
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Soniox speech models extracted")
	}
	return models, nil
}
