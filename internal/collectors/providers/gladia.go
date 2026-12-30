package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// GladiaProvider extracts Gladia Solaria async and real-time STT pricing (EUR/hour)
// from Gladia's official Markdown pricing page.
type GladiaProvider struct{}

func init() {
	collectors.Register(&GladiaProvider{})
}

func (p *GladiaProvider) ID() string   { return "gladia" }
func (p *GladiaProvider) Name() string { return "Gladia" }

func (p *GladiaProvider) DefaultURLs() []string {
	return []string{"https://www.gladia.io/pricing"}
}

func (p *GladiaProvider) AllowedHosts() []string {
	return []string{"www.gladia.io", "gladia.io", "docs.gladia.io"}
}

var reGladiaEURHour = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(?:€|EUR)\s*/\s*hr`)

func (p *GladiaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	section := ""
	var tableLines []string

	flush := func() {
		if len(tableLines) < 3 {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		if section != "async" && section != "realtime" {
			return
		}
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			if len(header) < 2 || !strings.Contains(strings.ToLower(kit.CleanTableCell(header[0])), "monthly volume") {
				continue
			}
			// First data row is the 0 - 100 hours base tier.
			var baseRow []string
			for _, row := range t[1:] {
				if !kit.IsSeparatorRow(row) && len(row) >= 2 {
					baseRow = row
					break
				}
			}
			if len(baseRow) == 0 {
				continue
			}
			for col := 1; col < len(header) && col < len(baseRow); col++ {
				modelName := strings.TrimSpace(kit.CleanTableCell(header[col]))
				if modelName == "" {
					continue
				}
				m := reGladiaEURHour.FindStringSubmatch(kit.CleanTableCell(baseRow[col]))
				if m == nil {
					continue
				}
				id := strings.ToLower(strings.Join(strings.Fields(modelName), "-"))
				disp := modelName
				if section == "realtime" {
					id += "-realtime"
					disp += " (Real-time)"
				}
				if !kit.IsValidModelID(id) || seen[id] {
					continue
				}
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:   "asr",
					OfficialID:  id,
					DisplayName: disp,
					Currency:    "EUR",
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    m[1],
						UnitSize:  "1",
						Unit:      "hour",
					}},
				})
			}
		}
	}

	for _, line := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(line)
		if strings.HasPrefix(tr, "## ") {
			flush()
			hl := strings.ToLower(tr)
			switch {
			case strings.Contains(hl, "async"):
				section = "async"
			case strings.Contains(hl, "real-time") || strings.Contains(hl, "realtime"):
				section = "realtime"
			default:
				section = ""
			}
			continue
		}
		if strings.HasPrefix(tr, "|") {
			tableLines = append(tableLines, tr)
		} else if len(tableLines) > 0 {
			flush()
		}
	}
	flush()

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Gladia STT models extracted")
	}
	return models, nil
}
