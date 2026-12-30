package providers

import (
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// MixedbreadProvider extracts Mixedbread specialized search/agent LLM token pricing
// (e.g. Toast 1) from mixedbread.com/pricing Markdown tables.
type MixedbreadProvider struct{}

func init() {
	collectors.Register(&MixedbreadProvider{})
}

func (p *MixedbreadProvider) ID() string   { return "mixedbread" }
func (p *MixedbreadProvider) Name() string { return "Mixedbread" }

func (p *MixedbreadProvider) DefaultURLs() []string {
	return []string{"https://www.mixedbread.com/pricing"}
}

func (p *MixedbreadProvider) AllowedHosts() []string {
	return []string{"www.mixedbread.com", "mixedbread.com"}
}

func (p *MixedbreadProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	currentModel := ""
	var tableLines []string

	flush := func() {
		if len(tableLines) < 3 || currentModel == "" {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		for _, t := range tables {
			if len(t) < 2 || len(t[0]) < 2 {
				continue
			}
			h1 := strings.ToLower(kit.CleanTableCell(t[0][1]))
			if !strings.Contains(h1, "1m llm tokens") && !strings.Contains(h1, "1m tokens") {
				continue
			}
			var comps []collectors.ExtractedComponent
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) < 2 {
					continue
				}
				item := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[0])))
				amt, ok := kit.ExtractPriceAmount(row[1])
				if !ok {
					continue
				}
				switch {
				case strings.Contains(item, "cached"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read", Amount: amt, UnitSize: "1000000", Unit: "token",
					})
				case strings.Contains(item, "input"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input", Amount: amt, UnitSize: "1000000", Unit: "token",
					})
				case strings.Contains(item, "output"):
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output", Amount: amt, UnitSize: "1000000", Unit: "token",
					})
				}
			}
			id := strings.ToLower(strings.Join(strings.Fields(currentModel), "-"))
			if len(comps) > 0 && kit.IsValidModelID(id) && !seen[id] {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: currentModel,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	for _, line := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(line)
		if strings.HasPrefix(tr, "#### ") {
			flush()
			currentModel = strings.TrimSpace(strings.TrimPrefix(tr, "#### "))
			continue
		}
		if strings.HasPrefix(tr, "## ") || strings.HasPrefix(tr, "### ") {
			flush()
			currentModel = ""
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
		return nil, collectors.FormatError(p.ID(), "no Mixedbread LLM models extracted")
	}
	return models, nil
}
