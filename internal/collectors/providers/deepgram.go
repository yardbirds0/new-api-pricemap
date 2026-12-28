package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type DeepgramProvider struct{}

func init() {
	collectors.Register(&DeepgramProvider{})
}

func (p *DeepgramProvider) ID() string   { return "deepgram" }
func (p *DeepgramProvider) Name() string { return "Deepgram" }

func (p *DeepgramProvider) DefaultURLs() []string {
	return []string{"https://deepgram.com/pricing"}
}

func (p *DeepgramProvider) AllowedHosts() []string {
	return []string{"deepgram.com", "developers.deepgram.com"}
}

var reDeepgramFirstPrice = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)`)

func mapDeepgramRow(name, section, submode string) (officialID, displayName, modelType string, ok bool) {
	nl := strings.ToLower(strings.TrimSpace(name))
	if nl == "" || nl == "custom" || nl == "api" {
		return "", "", "", false
	}

	switch section {
	case "stt":
		isStream := submode == "streaming"
		switch nl {
		case "flux stt english":
			return "flux-general-en", "Flux STT English", "asr", true
		case "flux stt multilingual":
			return "flux-general-multi", "Flux STT Multilingual", "asr", true
		case "nova-3 monolingual":
			if isStream {
				return "nova-3-streaming", "Nova-3 Monolingual (Streaming)", "asr", true
			}
			return "nova-3", "Nova-3 Monolingual", "asr", true
		case "nova-3 multilingual":
			if isStream {
				return "nova-3-multilingual-streaming", "Nova-3 Multilingual (Streaming)", "asr", true
			}
			return "nova-3-multilingual", "Nova-3 Multilingual", "asr", true
		case "nova-2 monolingual", "nova-2":
			if isStream {
				return "nova-2-streaming", "Nova-2 (Streaming)", "asr", true
			}
			return "nova-2", "Nova-2", "asr", true
		case "whisper large":
			return "whisper-large", "Whisper Large", "asr", true
		}
	case "tts":
		switch nl {
		case "flux tts":
			return "flux-tts", "Flux TTS", "tts", true
		case "aura-2":
			return "aura-2", "Aura-2", "tts", true
		case "aura-1":
			return "aura-1", "Aura-1", "tts", true
		}
	}
	return "", "", "", false
}

func (p *DeepgramProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	section := ""
	subSection := ""
	subMode := ""
	var tableLines []string

	flushTable := func() {
		if len(tableLines) < 3 {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		if (section != "stt" && section != "tts") || strings.Contains(subSection, "add-on") {
			return
		}
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			apiCol, paygCol := -1, -1
			for idx, h := range header {
				hl := strings.ToLower(kit.CleanTableCell(h))
				if hl == "api" || hl == "model" {
					apiCol = idx
				} else if strings.Contains(hl, "pay as you go") {
					paygCol = idx
				}
			}
			if apiCol < 0 || paygCol < 0 {
				continue
			}
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= apiCol || len(row) <= paygCol {
					continue
				}
				name := kit.CleanTableCell(row[apiCol])
				officialID, displayName, modelType, ok := mapDeepgramRow(name, section, subMode)
				if !ok || seen[officialID] {
					continue
				}
				cell := kit.CleanTableCell(row[paygCol])
				m := reDeepgramFirstPrice.FindStringSubmatch(cell)
				if m == nil {
					continue
				}
				lc := strings.ToLower(cell)
				var unit, unitSize string
				switch {
				case strings.Contains(lc, "/ min") || strings.Contains(lc, "/min"):
					unit, unitSize = "minute", "1"
				case strings.Contains(lc, "/ hr") || strings.Contains(lc, "/hr"):
					unit, unitSize = "hour", "1"
				case strings.Contains(lc, "/1k char") || strings.Contains(lc, "/ 1k char"):
					unit, unitSize = "character", "1000"
				case strings.Contains(lc, "/1m char") || strings.Contains(lc, "/ 1m char"):
					unit, unitSize = "character", "1000000"
				default:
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
						Amount:    m[1],
						UnitSize:  unitSize,
						Unit:      unit,
					}},
				})
			}
		}
	}

	for _, rawLine := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(rawLine)
		switch {
		case strings.HasPrefix(tr, "### "):
			flushTable()
			hl := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tr, "### ")))
			subSection = ""
			subMode = ""
			switch {
			case strings.Contains(hl, "speech-to-text"):
				section = "stt"
			case strings.Contains(hl, "text-to-speech"):
				section = "tts"
			default:
				section = ""
			}
			continue
		case strings.HasPrefix(tr, "#### "):
			flushTable()
			subSection = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tr, "#### ")))
			subMode = ""
			continue
		case strings.HasPrefix(tr, "##### "):
			flushTable()
			subMode = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tr, "##### ")))
			continue
		}
		if strings.HasPrefix(tr, "|") {
			tableLines = append(tableLines, tr)
		} else if len(tableLines) > 0 {
			flushTable()
		}
	}
	flushTable()

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Deepgram TTS/ASR models extracted from pricing page")
	}
	return models, nil
}
