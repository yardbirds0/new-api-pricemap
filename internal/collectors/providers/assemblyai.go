package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type AssemblyAIProvider struct{}

func init() {
	collectors.Register(&AssemblyAIProvider{})
}

func (p *AssemblyAIProvider) ID() string   { return "assemblyai" }
func (p *AssemblyAIProvider) Name() string { return "AssemblyAI" }

func (p *AssemblyAIProvider) DefaultURLs() []string {
	return []string{"https://www.assemblyai.com/pricing"}
}

func (p *AssemblyAIProvider) AllowedHosts() []string {
	return []string{"www.assemblyai.com", "assemblyai.com"}
}

var (
	reAssemblyID       = regexp.MustCompile(`^([a-z0-9][a-z0-9._-]+)`)
	reAssemblyLaunched = regexp.MustCompile(`(?i)launched\s+([A-Za-z]+\s+\d{1,2},\s+202\d)`)
)

func (p *AssemblyAIProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	section := ""
	var tableLines []string

	flushTable := func() {
		if len(tableLines) < 3 {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		if section == "" {
			return
		}
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			modelCol, idCol, priceCol := -1, -1, -1
			priceHeader := ""
			for idx, h := range header {
				hl := strings.ToLower(kit.CleanTableCell(h))
				switch {
				case hl == "model":
					modelCol = idx
				case strings.Contains(hl, "api value") || hl == "model_id":
					idCol = idx
				case strings.Contains(hl, "price"):
					priceCol = idx
					priceHeader = hl
				}
			}
			if modelCol < 0 || idCol < 0 || priceCol < 0 {
				continue
			}
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= modelCol || len(row) <= idCol || len(row) <= priceCol {
					continue
				}
				idCell := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[idCol])))
				idMatch := reAssemblyID.FindStringSubmatch(idCell)
				if idMatch == nil {
					continue
				}
				officialID := strings.TrimSpace(idMatch[1])
				if !kit.IsValidModelID(officialID) || seen[officialID] {
					continue
				}
				rawName := kit.CleanTableCell(row[modelCol])
				displayName := rawName
				if idx := strings.Index(displayName, "("); idx > 0 {
					displayName = strings.TrimSpace(displayName[:idx])
				}
				isLegacy := strings.Contains(strings.ToLower(rawName), "deprecated") ||
					strings.Contains(strings.ToLower(rawName), "replaced by") ||
					strings.Contains(strings.ToLower(rawName), "previous generation")
				releasedAt := ""
				if lm := reAssemblyLaunched.FindStringSubmatch(rawName); lm != nil {
					releasedAt = kit.NormalizeReleaseDate(lm[1])
				}

				priceCell := kit.CleanTableCell(row[priceCol])
				amt, okAmt := kit.ExtractAnyPriceAmount(priceCell)
				if !okAmt {
					continue
				}
				var unit, unitSize, modelType string
				if section == "tts" || strings.Contains(priceHeader, "1m characters") {
					modelType = "tts"
					unit, unitSize = "character", "1000000"
				} else {
					modelType = "asr"
					lc := strings.ToLower(priceCell)
					switch {
					case strings.Contains(lc, "/hr") || strings.Contains(lc, "per hour"):
						unit, unitSize = "hour", "1"
					case strings.Contains(lc, "/min") || strings.Contains(lc, "per minute"):
						unit, unitSize = "minute", "1"
					default:
						continue
					}
				}
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   modelType,
					OfficialID:  officialID,
					DisplayName: displayName,
					Currency:    "USD",
					Legacy:      isLegacy,
					ReleasedAt:  releasedAt,
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  unitSize,
						Unit:      unit,
					}},
				})
			}
		}
	}

	for _, rawLine := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(rawLine)
		if strings.HasPrefix(tr, "## ") {
			flushTable()
			hl := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tr, "## ")))
			switch {
			case strings.Contains(hl, "pre-recorded") && strings.Contains(hl, "rate card"):
				section = "asr_async"
			case strings.Contains(hl, "streaming") && strings.Contains(hl, "rate card"):
				section = "asr_stream"
			case strings.Contains(hl, "text-to-speech") && strings.Contains(hl, "rate card"):
				section = "tts"
			default:
				section = ""
			}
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
		return nil, collectors.FormatError(p.ID(), "no AssemblyAI TTS/ASR models extracted from pricing page")
	}
	return models, nil
}
