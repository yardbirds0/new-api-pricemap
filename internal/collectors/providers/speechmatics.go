package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// SpeechmaticsProvider extracts Speechmatics STT list rates (USD/hour) from the
// official Speechmatics Markdown pricing page.
type SpeechmaticsProvider struct{}

func init() {
	collectors.Register(&SpeechmaticsProvider{})
}

func (p *SpeechmaticsProvider) ID() string   { return "speechmatics" }
func (p *SpeechmaticsProvider) Name() string { return "Speechmatics" }

func (p *SpeechmaticsProvider) DefaultURLs() []string {
	return []string{"https://www.speechmatics.com/pricing"}
}

func (p *SpeechmaticsProvider) AllowedHosts() []string {
	return []string{"www.speechmatics.com", "speechmatics.com", "docs.speechmatics.com"}
}

func (p *SpeechmaticsProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
	}
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, t := range tables {
		if len(t) < 2 {
			continue
		}
		header := t[0]
		modeCol, modelCol, rateCol := -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case hl == "mode":
				modeCol = idx
			case hl == "model":
				modelCol = idx
			case strings.Contains(hl, "current list rate") || strings.Contains(hl, "list rate"):
				rateCol = idx
			}
		}
		if modeCol < 0 || modelCol < 0 || rateCol < 0 {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= rateCol || len(row) <= modelCol || len(row) <= modeCol {
				continue
			}
			mode := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[modeCol])))
			rawModel := strings.TrimSpace(kit.CleanTableCell(row[modelCol]))
			if rawModel == "" {
				continue
			}
			amt, ok := kit.ExtractAnyPriceAmount(kit.CleanTableCell(row[rateCol]))
			if !ok {
				continue
			}
			slug := strings.ToLower(strings.Join(strings.Fields(rawModel), "-"))
			isRealtime := strings.Contains(mode, "real-time") || strings.Contains(mode, "realtime")
			officialID := "speechmatics-" + slug
			display := "Speechmatics " + rawModel
			if isRealtime {
				officialID += "-realtime"
				display += " (Real-time)"
			}
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}
			seen[officialID] = true
			models = append(models, collectors.ExtractedModel{
				ModelType:   "asr",
				OfficialID:  officialID,
				DisplayName: display,
				Currency:    "USD",
				Components: []collectors.ExtractedComponent{{
					Dimension: "input",
					Amount:    amt,
					UnitSize:  "1",
					Unit:      "hour",
				}},
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Speechmatics STT models extracted")
	}
	return models, nil
}
