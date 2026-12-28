package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type DeepInfraProvider struct{}

func init() {
	collectors.Register(&DeepInfraProvider{})
}

func (p *DeepInfraProvider) ID() string   { return "deepinfra" }
func (p *DeepInfraProvider) Name() string { return "DeepInfra" }

func (p *DeepInfraProvider) DefaultURLs() []string {
	return []string{"https://deepinfra.com/pricing"}
}

func (p *DeepInfraProvider) AllowedHosts() []string {
	return []string{"deepinfra.com", "api.deepinfra.com"}
}

var reDeepInfraPromo = regexp.MustCompile(`(?i)\s*\b\d+%\s*off\b.*$`)

func (p *DeepInfraProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, t := range tables {
		if len(t) < 2 {
			continue
		}
		header := t[0]
		modelCol, inCol, cacheCol, outCol, audioMinCol, ttsCharCol := -1, -1, -1, -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && strings.Contains(hl, "model") {
				modelCol = idx
			}
			if strings.Contains(hl, "per minute") && strings.Contains(hl, "audio") {
				audioMinCol = idx
				continue
			}
			if strings.Contains(hl, "character") && (strings.Contains(hl, "1m") || strings.Contains(hl, "million") || strings.Contains(hl, "1000") || strings.Contains(hl, "1k")) {
				ttsCharCol = idx
				continue
			}
			if strings.Contains(hl, "cache") {
				cacheCol = idx
			} else if strings.Contains(hl, "input") {
				inCol = idx
			}
			if strings.Contains(hl, "output") {
				outCol = idx
			}
		}

		if modelCol >= 0 && (audioMinCol >= 0 || ttsCharCol >= 0) {
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= modelCol {
					continue
				}
				raw := kit.CleanTableCell(row[modelCol])
				raw = strings.TrimSpace(reDeepInfraPromo.ReplaceAllString(raw, ""))
				if raw == "" || strings.EqualFold(raw, "Model") {
					continue
				}
				id := strings.Join(strings.Fields(strings.ToLower(raw)), "-")
				if !kit.IsValidModelID(id) || seen[id] {
					continue
				}
				if audioMinCol >= 0 && audioMinCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[audioMinCol]); ok {
						seen[id] = true
						models = append(models, collectors.ExtractedModel{
							ModelType:   "asr",
							OfficialID:  id,
							DisplayName: raw,
							Currency:    "USD",
							Components: []collectors.ExtractedComponent{{
								Dimension: "input",
								Amount:    amt,
								UnitSize:  "1",
								Unit:      "minute",
							}},
						})
					}
				} else if ttsCharCol >= 0 && ttsCharCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[ttsCharCol]); ok {
						hl := strings.ToLower(kit.CleanTableCell(header[ttsCharCol]))
						uSize := "1000000"
						if strings.Contains(hl, "1000") || strings.Contains(hl, "1k") {
							uSize = "1000"
						}
						seen[id] = true
						models = append(models, collectors.ExtractedModel{
							ModelType:   "tts",
							OfficialID:  id,
							DisplayName: raw,
							Currency:    "USD",
							Components: []collectors.ExtractedComponent{{
								Dimension: "input",
								Amount:    amt,
								UnitSize:  uSize,
								Unit:      "character",
							}},
						})
					}
				}
			}
			continue
		}

		if modelCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := kit.CleanTableCell(row[modelCol])
			raw = strings.TrimSpace(reDeepInfraPromo.ReplaceAllString(raw, ""))
			if raw == "" || strings.EqualFold(raw, "Model") {
				continue
			}
			id := strings.Join(strings.Fields(strings.ToLower(raw)), "-")
			if !kit.IsValidModelID(id) || seen[id] {
				continue
			}

			var inAmt, cacheAmt, outAmt string
			if inCol >= 0 && inCol < len(row) {
				inAmt, _ = kit.ExtractPriceAmount(row[inCol])
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				cacheAmt, _ = kit.ExtractPriceAmount(row[cacheCol])
			}
			if outCol >= 0 && outCol < len(row) {
				outAmt, _ = kit.ExtractPriceAmount(row[outCol])
			}

			// Skip per-minute ASR / speech models that appear with no output token rate
			if outAmt == "" && (strings.Contains(id, "whisper") || strings.Contains(id, "asr") || strings.Contains(id, "voxtral") || strings.Contains(id, "diarization") || strings.Contains(id, "tts") || strings.Contains(id, "kokoro") || strings.Contains(id, "orpheus")) {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "input",
					Amount:    inAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if cacheAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    cacheAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if outAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: raw,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}
