package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type AnthropicProvider struct{}

func init() {
	collectors.Register(&AnthropicProvider{})
}

func (p *AnthropicProvider) ID() string   { return "anthropic" }
func (p *AnthropicProvider) Name() string { return "Anthropic / Claude" }

func (p *AnthropicProvider) DefaultURLs() []string {
	return []string{
		"https://platform.claude.com/docs/en/about-claude/pricing.md",
	}
}

func (p *AnthropicProvider) AllowedHosts() []string {
	return []string{
		"platform.claude.com",
		"www.anthropic.com",
		"api.anthropic.com",
	}
}

var (
	reClaudeCardA = regexp.MustCompile(`(?i)\b(Fable\s+\d+(?:\.\d+)?|Opus\s+\d+(?:\.\d+)?|Sonnet\s+\d+(?:\.\d+)?|Haiku\s+\d+(?:\.\d+)?)\b[\s\S]{0,180}?Input(?:\s+Prompts[^$]*)?\s+\$([0-9.]+)\s*/\s*MTok[\s\S]{0,120}?Output(?:\s+Prompts[^$]*)?\s+\$([0-9.]+)\s*/\s*MTok(?:[\s\S]{0,120}?Prompt caching[\s\S]{0,80}?\$([0-9.]+)\s*/\s*MTok\s*write\s+\$([0-9.]+)\s*/\s*MTok\s*read)?`)
	reClaudeCardB = regexp.MustCompile(`(?i)\b(Fable\s+\d+(?:\.\d+)?|Opus\s+\d+(?:\.\d+)?|Sonnet\s+\d+(?:\.\d+)?|Haiku\s+\d+(?:\.\d+)?)\b[\s\S]{0,180}?Prompt caching[\s\S]{0,80}?Read\s+\$([0-9.]+)\s*/\s*MTok\s+Write\s+\$([0-9.]+)\s*/\s*MTok[\s\S]{0,120}?Input(?:\s+Prompts[^$]*)?\s+\$([0-9.]+)\s*/\s*MTok[\s\S]{0,120}?Output(?:\s+Prompts[^$]*)?\s+\$([0-9.]+)\s*/\s*MTok`)
)

func (p *AnthropicProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// 1. Try Markdown Table parsing (primary on platform.claude.com)
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) > 0 {
		models := p.parseMarkdownTables(tables)
		if len(models) > 0 {
			return models, nil
		}
	}

	// 2. Try HTML Card parsing (fallback on www.anthropic.com/pricing)
	models := p.parseHTMLCards(body)
	if len(models) > 0 {
		return models, nil
	}

	return nil, collectors.FormatError(p.ID(), "no Claude pricing models found in response")
}

func (p *AnthropicProvider) parseMarkdownTables(tables [][][]string) []collectors.ExtractedModel {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		inputCol := -1
		cache5mCol := -1
		cacheHitCol := -1
		outputCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if hl == "model" || strings.Contains(hl, "model") {
				modelCol = idx
			}
			if strings.Contains(hl, "base input") || (hl == "input" && !strings.Contains(hl, "batch")) {
				inputCol = idx
			}
			if strings.Contains(hl, "5m cache") {
				cache5mCol = idx
			}
			if strings.Contains(hl, "cache hits") || strings.Contains(hl, "cache read") {
				cacheHitCol = idx
			}
			if strings.Contains(hl, "output tokens") || (hl == "output" && !strings.Contains(hl, "batch")) {
				outputCol = idx
			}
		}

		if modelCol == -1 || inputCol == -1 || outputCol == -1 {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			raw := kit.CleanTableCell(row[modelCol])
			if !strings.HasPrefix(strings.ToLower(raw), "claude ") {
				continue
			}
			// Strip context indicators like (for prompts over 100,000 tokens)
			lower := strings.ToLower(raw)
			if strings.Contains(lower, "over 100,000") || strings.Contains(lower, "over 200k") {
				continue
			}
			if idx := strings.Index(raw, "("); idx > 0 {
				raw = strings.TrimSpace(raw[:idx])
			}
			if idx := strings.Index(raw, " / "); idx > 0 {
				raw = strings.TrimSpace(raw[:idx])
			}

			// e.g. "Claude Opus 4.6" -> "claude-opus-4-6"
			words := strings.Fields(strings.ToLower(raw))
			if len(words) < 2 || len(words) > 4 {
				continue
			}
			for i, w := range words {
				words[i] = strings.ReplaceAll(w, ".", "-")
			}
			officialID := strings.Join(words, "-")
			if seen[officialID] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheHitCol >= 0 && cacheHitCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheHitCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cache5mCol >= 0 && cache5mCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cache5mCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) >= 2 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: raw,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models
}

func (p *AnthropicProvider) parseHTMLCards(body string) []collectors.ExtractedModel {
	clean := kit.ReadableText(body)
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	addCard := func(rawName, inputAmt, outputAmt, cacheWrite, cacheRead string) {
		rawName = strings.TrimSpace(rawName)
		parts := strings.Fields(strings.ToLower(rawName))
		if len(parts) != 2 {
			return
		}
		family := parts[0]
		ver := strings.ReplaceAll(parts[1], ".", "-")
		officialID := "claude-" + family + "-" + ver
		if seen[officialID] {
			return
		}
		seen[officialID] = true

		comps := []collectors.ExtractedComponent{
			{Dimension: "input", Amount: inputAmt, UnitSize: "1000000", Unit: "token"},
			{Dimension: "output", Amount: outputAmt, UnitSize: "1000000", Unit: "token"},
		}
		if cacheRead != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    cacheRead,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if cacheWrite != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_write",
				Amount:    cacheWrite,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}

		models = append(models, collectors.ExtractedModel{
			OfficialID:  officialID,
			DisplayName: "Claude " + rawName,
			Currency:    "USD",
			Components:  comps,
		})
	}

	for _, m := range reClaudeCardA.FindAllStringSubmatch(clean, -1) {
		addCard(m[1], m[2], m[3], m[4], m[5])
	}
	for _, m := range reClaudeCardB.FindAllStringSubmatch(clean, -1) {
		addCard(m[1], m[4], m[5], m[3], m[2])
	}

	return models
}

var (
	reClaudeReleaseName = regexp.MustCompile(`(?i)\bClaude\s+(Fable|Mythos|Opus|Sonnet|Haiku)\s+(\d+(?:\.\d+)?)\b`)
	reClaudeModelURL    = regexp.MustCompile(`platform\.claude\.com/docs/en/models/([a-z0-9-]+)/(?:overview|whats-new)`)
)

func (p *AnthropicProvider) DefaultReleaseURLs() []string {
	return []string{"https://platform.claude.com/docs/en/release-notes/overview.md"}
}

func (p *AnthropicProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseEnglishReleaseNotes(body)
	activeDate := ""
	var block []string
	flush := func() {
		if activeDate == "" || len(block) == 0 {
			block = nil
			return
		}
		text := strings.Join(block, " ")
		lower := strings.ToLower(text)
		isRelease := strings.Contains(lower, "releas") ||
			strings.Contains(lower, "launch") ||
			strings.Contains(lower, "introduc") ||
			strings.Contains(lower, "now available") ||
			strings.Contains(lower, "generally available")
		if isRelease {
			for _, m := range reClaudeReleaseName.FindAllStringSubmatch(text, -1) {
				family := strings.ToLower(m[1])
				ver := strings.ReplaceAll(m[2], ".", "-")
				id := "claude-" + family + "-" + ver
				out[id] = kit.MergeReleaseDate(out[id], activeDate)
			}
			for _, m := range reClaudeModelURL.FindAllStringSubmatch(text, -1) {
				slug := strings.ToLower(strings.TrimSpace(m[1]))
				if !strings.HasPrefix(slug, "claude-") {
					slug = "claude-" + slug
				}
				if kit.IsValidModelID(slug) {
					out[slug] = kit.MergeReleaseDate(out[slug], activeDate)
				}
			}
		}
		block = nil
	}
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "### ") {
			if norm := kit.NormalizeReleaseDate(strings.TrimPrefix(line, "### ")); len(norm) == 10 {
				flush()
				activeDate = norm
				continue
			}
		}
		if line == "" || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "- ") {
			flush()
		}
		if line != "" {
			block = append(block, line)
		}
	}
	flush()
	return out, nil
}
