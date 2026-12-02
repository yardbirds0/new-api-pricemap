package providers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type XAIProvider struct{}

func init() {
	collectors.Register(&XAIProvider{})
}

func (p *XAIProvider) ID() string   { return "xai" }
func (p *XAIProvider) Name() string { return "xAI / Grok" }

func (p *XAIProvider) DefaultURLs() []string {
	return []string{
		"https://docs.grok.com/developers/models",
		"https://docs.x.ai/developers/models",
	}
}

func (p *XAIProvider) AllowedHosts() []string {
	return []string{"docs.grok.com", "docs.x.ai", "api.x.ai"}
}

type xaiPublicModelsPayload struct {
	ClusterConfigs []struct {
		LanguageModels []struct {
			Name                     string   `json:"name"`
			Aliases                  []string `json:"aliases"`
			PromptTextTokenPrice     string   `json:"promptTextTokenPrice"`
			CachedPromptTokenPrice   string   `json:"cachedPromptTokenPrice"`
			CompletionTextTokenPrice string   `json:"completionTextTokenPrice"`
		} `json:"languageModels"`
	} `json:"clusterConfigs"`
}

func formatXAITokenPrice(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 {
		return "", false
	}
	usdPer1M := v / 10000.0
	s := fmt.Sprintf("%.6f", usdPer1M)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		s = "0"
	}
	return s, true
}

func isCanonicalXAIAlias(alias string) bool {
	a := strings.ToLower(strings.TrimSpace(alias))
	if !strings.HasPrefix(a, "grok-") || a == "grok-code-fast" {
		return false
	}
	for _, skip := range []string{"beta", "experimental", "latest", "gv2", "-0309", "-0304", "-0825"} {
		if strings.Contains(a, skip) {
			return false
		}
	}
	return true
}

func parseXAIPublicModelsJSON(body string) []collectors.ExtractedModel {
	const marker = "globalThis.__XAI_PUBLIC_MODELS__="
	idx := strings.Index(body, marker)
	if idx < 0 {
		return nil
	}
	rest := body[idx+len(marker):]
	endScript := strings.Index(rest, "</script>")
	if endScript < 0 {
		return nil
	}
	jsonStr := strings.TrimSpace(rest[:endScript])
	jsonStr = strings.TrimSuffix(jsonStr, ";")

	var payload xaiPublicModelsPayload
	if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
		return nil
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, cc := range payload.ClusterConfigs {
		for _, lm := range cc.LanguageModels {
			baseID := strings.ToLower(strings.TrimSpace(lm.Name))
			if baseID == "" || seen[baseID] || strings.Contains(baseID, "-image") || strings.Contains(baseID, "imagine") {
				continue
			}

			var comps []collectors.ExtractedComponent
			if amt, ok := formatXAITokenPrice(lm.PromptTextTokenPrice); ok {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "input",
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if amt, ok := formatXAITokenPrice(lm.CachedPromptTokenPrice); ok {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "cache_read",
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if amt, ok := formatXAITokenPrice(lm.CompletionTextTokenPrice); ok {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if len(comps) == 0 {
				continue
			}

			ids := []string{baseID}
			for _, al := range lm.Aliases {
				alClean := strings.ToLower(strings.TrimSpace(al))
				if isCanonicalXAIAlias(alClean) {
					ids = append(ids, alClean)
				}
			}

			for _, id := range ids {
				if seen[id] {
					continue
				}
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: id,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}
	return models
}

func (p *XAIProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	if ssrModels := parseXAIPublicModelsJSON(body); len(ssrModels) > 0 {
		return ssrModels, nil
	}

	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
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
		modelCol, inCol, outCol, cacheCol := -1, -1, -1, -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && strings.Contains(hl, "model") {
				modelCol = idx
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

		if modelCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range t[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := kit.CleanTableCell(row[modelCol])
			if !strings.HasPrefix(strings.ToLower(raw), "grok") {
				continue
			}
			if idx := strings.Index(raw, "("); idx > 0 {
				raw = strings.TrimSpace(raw[:idx])
			}
			if fields := strings.Fields(raw); len(fields) > 0 {
				raw = fields[0]
			}
			id := strings.ToLower(strings.TrimSpace(raw))
			if id == "" || seen[id] || strings.Contains(id, "-image") || strings.Contains(id, "imagine") {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inCol >= 0 && inCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol >= 0 && outCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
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

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Grok models extracted")
	}
	return models, nil
}

var (
	reXAIHeadingYear = regexp.MustCompile(`(?i)^##\s+(202\d)\b`)
	reXAIHeadingMon  = regexp.MustCompile(`(?i)^##\s+(January|February|March|April|May|June|July|August|September|October|November|December)(?:\s+(202\d))?`)
	reXAIGrokID      = regexp.MustCompile("`?(grok-[a-z0-9._-]+)`?")
	reXAIGrokTitle   = regexp.MustCompile(`(?i)\bGrok\s+(build\s+\d+(?:\.\d+)*|\d+(?:\.\d+)?(?:\s+(?:Fast|Mini|Code|Voice|Multi-agent))*)`)
	reXAIMonDayID    = regexp.MustCompile(`^grok-([0-9.]+)-(0[1-9]|1[0-2])([0-3]\d)-`)
)

func (p *XAIProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.grok.com/developers/release-notes.md"}
}

func (p *XAIProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseEnglishReleaseNotes(body)
	activeYear := 2026
	activeDate := ""
	var block []string
	flush := func() {
		if activeDate == "" || len(block) == 0 {
			block = nil
			return
		}
		text := strings.Join(block, " ")
		lower := strings.ToLower(text)
		isDeprecation := strings.Contains(lower, "retired") || strings.Contains(lower, "end of life") || strings.Contains(lower, "retirement") || strings.Contains(lower, "deprecation")
		isRelease := strings.Contains(lower, "available") || strings.Contains(lower, "releas") || strings.Contains(lower, "introduc") || strings.Contains(lower, "launch") || strings.Contains(lower, "live") || strings.HasPrefix(lower, "### grok ")
		if isRelease && !isDeprecation {
			for _, m := range reXAIGrokID.FindAllStringSubmatch(text, -1) {
				id := strings.TrimRight(strings.ToLower(strings.TrimSpace(m[1])), ".,;:)")
				if kit.IsValidModelID(id) && !strings.Contains(id, "imagine") {
					out[id] = kit.MergeReleaseDate(out[id], activeDate)
				}
			}
			for _, m := range reXAIGrokTitle.FindAllStringSubmatch(text, -1) {
				slug := "grok-" + strings.ReplaceAll(strings.ToLower(strings.TrimSpace(m[1])), " ", "-")
				if kit.IsValidModelID(slug) && !strings.Contains(slug, "imagine") {
					out[slug] = kit.MergeReleaseDate(out[slug], activeDate)
					if slug == "grok-4.20" && strings.HasPrefix(activeDate, "2026-03") {
						for _, v := range []string{"grok-4.20-reasoning", "grok-4.20-non-reasoning", "grok-4.20-0309-reasoning", "grok-4.20-0309-non-reasoning"} {
							out[v] = kit.MergeReleaseDate(out[v], "2026-03-09")
						}
					}
					if slug == "grok-4.20-multi-agent" && activeDate == "2026-03" {
						out["grok-4.20-multi-agent-0309"] = kit.MergeReleaseDate(out["grok-4.20-multi-agent-0309"], "2026-03-09")
					}
				}
			}
		}
		block = nil
	}
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := reXAIHeadingYear.FindStringSubmatch(line); m != nil {
			flush()
			activeYear, _ = strconv.Atoi(m[1])
			continue
		}
		if m := reXAIHeadingMon.FindStringSubmatch(line); m != nil {
			flush()
			if m[2] != "" {
				activeYear, _ = strconv.Atoi(m[2])
			}
			if ym := kit.NormalizeReleaseDate(fmt.Sprintf("%s %d", m[1], activeYear)); ym != "" {
				activeDate = ym
			}
			continue
		}
		if strings.HasPrefix(line, "### ") {
			flush()
		}
		if line != "" {
			block = append(block, line)
		}
	}
	flush()
	return out, nil
}
