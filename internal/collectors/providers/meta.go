package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// MetaProvider parses pay-as-you-go token pricing from Meta Model API (Muse) docs.
type MetaProvider struct{}

func init() {
	collectors.Register(&MetaProvider{})
}

func (p *MetaProvider) ID() string   { return "meta" }
func (p *MetaProvider) Name() string { return "Meta / Muse" }

func (p *MetaProvider) DefaultURLs() []string {
	return []string{"https://dev.meta.ai/docs/pricing-rate-limits.md"}
}

func (p *MetaProvider) AllowedHosts() []string {
	return []string{"dev.meta.ai"}
}

var reMetaModelSlug = regexp.MustCompile("`(" + `muse-[a-z0-9.-]+` + ")`")

func (p *MetaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	sections := strings.Split("\n"+body, "\n### ")
	for _, sec := range sections[1:] {
		lines := strings.Split(sec, "\n")
		if len(lines) == 0 {
			continue
		}
		heading := strings.TrimSpace(lines[0])
		if !strings.HasPrefix(strings.ToLower(heading), "muse ") {
			continue
		}

		// Collect only text before the first markdown table so we pair exact model IDs in the section intro.
		var introLines []string
		var tableLines []string
		inTable := false
		for _, l := range lines[1:] {
			tr := strings.TrimSpace(l)
			if strings.HasPrefix(tr, "|") {
				inTable = true
				tableLines = append(tableLines, tr)
				continue
			}
			if inTable && tr == "" {
				break
			}
			if !inTable {
				introLines = append(introLines, tr)
			}
		}
		if len(tableLines) < 3 {
			continue
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		if len(tables) == 0 || len(tables[0]) < 2 {
			continue
		}
		table := tables[0]
		header := table[0]

		// Handle Muse Voice Transcribe (ASR per-hour billing).
		if strings.EqualFold(heading, "Muse Voice Transcribe") {
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) < 2 {
					continue
				}
				usage := strings.ToLower(kit.CleanTableCell(row[0]))
				priceCell := strings.ToLower(kit.CleanTableCell(row[1]))
				if !strings.Contains(usage, "audio") {
					continue
				}
				amt, ok := kit.ExtractPriceAmount(priceCell)
				if !ok {
					continue
				}
				unit := "hour"
				if strings.Contains(priceCell, "per minute") {
					unit = "minute"
				} else if strings.Contains(priceCell, "per second") {
					unit = "second"
				}
				id := "muse-voice-transcribe-1.0"
				for _, m := range reMetaModelSlug.FindAllStringSubmatch(body, -1) {
					if strings.HasPrefix(strings.ToLower(m[1]), "muse-voice-transcribe") {
						id = strings.ToLower(m[1])
						break
					}
				}
				if !seen[id] {
					seen[id] = true
					models = append(models, collectors.ExtractedModel{
						ModelType:   "asr",
						OfficialID:  id,
						DisplayName: "Muse Voice Transcribe",
						Currency:    "USD",
						Components: []collectors.ExtractedComponent{{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1",
							Unit:      unit,
						}},
					})
				}
			}
			continue
		}

		stdCol, contribCol, baseTierCol := -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "standard mode"):
				stdCol = idx
			case strings.Contains(hl, "contributor mode"):
				contribCol = idx
			case strings.Contains(hl, "up to 200k") || strings.Contains(hl, "per 1m"):
				if baseTierCol == -1 {
					baseTierCol = idx
				}
			}
		}

		extractRates := func(colIdx int) []collectors.ExtractedComponent {
			if colIdx < 0 {
				return nil
			}
			var comps []collectors.ExtractedComponent
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= colIdx {
					continue
				}
				label := strings.ToLower(kit.CleanTableCell(row[0]))
				cell := strings.TrimSpace(kit.CleanTableCell(row[colIdx]))
				if cell == "" || strings.Contains(strings.ToLower(cell), "not available") || cell == "-" || cell == "—" {
					continue
				}
				amt, ok := kit.ExtractPriceAmount(cell)
				if !ok {
					continue
				}
				var dim string
				switch {
				case strings.Contains(label, "cached input"):
					dim = "cache_read"
				case label == "input" || strings.HasPrefix(label, "input"):
					dim = "input"
				case label == "output" || strings.HasPrefix(label, "output"):
					dim = "output"
				}
				if dim == "" {
					continue
				}
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: dim,
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			return comps
		}

		intro := strings.Join(introLines, " ")
		matches := reMetaModelSlug.FindAllStringSubmatch(intro, -1)
		stdComps := extractRates(stdCol)
		if len(stdComps) == 0 && baseTierCol >= 0 {
			stdComps = extractRates(baseTierCol)
		}
		contribComps := extractRates(contribCol)

		for _, m := range matches {
			id := strings.ToLower(strings.TrimSpace(m[1]))
			if !kit.IsValidModelID(id) || seen[id] {
				continue
			}
			isContrib := strings.Contains(id, "-contributor")
			comps := stdComps
			if isContrib {
				comps = contribComps
			}
			if len(comps) == 0 {
				continue
			}
			var cond map[string]any
			if baseTierCol >= 0 && stdCol == -1 {
				cond = map[string]any{"prompt_tokens": "<=200k"}
			}
			seen[id] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: id,
				Currency:    "USD",
				Conditions:  cond,
				Components:  comps,
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Meta Muse token models extracted")
	}
	return models, nil
}
