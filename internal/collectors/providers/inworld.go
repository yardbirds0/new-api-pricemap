package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// InworldProvider extracts Inworld AI official On-Demand TTS & STT pricing from inworld.ai/pricing.
type InworldProvider struct{}

func init() {
	collectors.Register(&InworldProvider{})
}

func (p *InworldProvider) ID() string   { return "inworld" }
func (p *InworldProvider) Name() string { return "Inworld AI" }

func (p *InworldProvider) DefaultURLs() []string {
	return []string{"https://inworld.ai/pricing"}
}

func (p *InworldProvider) AllowedHosts() []string {
	return []string{"inworld.ai", "www.inworld.ai", "docs.inworld.ai"}
}

var (
	reInworldDollar  = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)`)
	reInworldSTTLine = regexp.MustCompile(`(?i)\bSTT\s*([0-9]+(?:\.[0-9]+)?)\s*\$([0-9]+(?:\.[0-9]+)?)\s*/\s*hr`)
)

func (p *InworldProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	add := func(id, disp, modelType, amt, unitSize, unit string) {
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
				UnitSize:  unitSize,
				Unit:      unit,
			}},
		})
	}

	// 1. Parse TTS On-Demand rates from the Text-to-Speech HTML table.
	for _, table := range kit.ExtractHTMLTables(body) {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		onDemandCol := -1
		for idx, h := range header {
			if strings.Contains(strings.ToLower(kit.CleanTableCell(h)), "on-demand") {
				onDemandCol = idx
				break
			}
		}
		if onDemandCol < 0 {
			continue
		}
		for _, row := range table[1:] {
			if len(row) <= onDemandCol {
				continue
			}
			label := strings.TrimSpace(kit.CleanTableCell(row[0]))
			low := strings.ToLower(label)
			if !strings.Contains(low, "tts") {
				continue
			}
			m := reInworldDollar.FindStringSubmatch(kit.CleanTableCell(row[onDemandCol]))
			if m == nil {
				continue
			}
			clean := strings.TrimPrefix(low, "realtime ")
			id := "inworld-" + strings.Join(strings.Fields(clean), "-")
			if kit.IsValidModelID(id) {
				add(id, label, "tts", m[1], "1000000", "character")
			}
		}
	}

	// 2. Parse STT per-hour rate from readable page text (e.g. "STT 1 $0.10/hr").
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	for _, m := range reInworldSTTLine.FindAllStringSubmatch(cleanText, -1) {
		ver := strings.TrimSpace(m[1])
		id := "inworld-stt-" + ver
		add(id, "Inworld Realtime STT "+ver, "asr", m[2], "1", "hour")
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Inworld AI speech models extracted")
	}
	return models, nil
}
