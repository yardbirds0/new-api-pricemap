package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type GoogleGeminiProvider struct{}

func init() {
	collectors.Register(&GoogleGeminiProvider{})
}

func (p *GoogleGeminiProvider) ID() string   { return "google-gemini" }
func (p *GoogleGeminiProvider) Name() string { return "Google / Gemini" }

func (p *GoogleGeminiProvider) DefaultURLs() []string {
	return []string{
		"https://aistudio.google.com/docs/pricing.md",
	}
}

func (p *GoogleGeminiProvider) AllowedHosts() []string {
	return []string{
		"aistudio.google.com",
		"ai.google.dev",
		"generativelanguage.googleapis.com",
	}
}

var (
	reGeminiHeader   = regexp.MustCompile(`(?m)^##\s+([^\n{]+)\s*\{%\s*id="([^"]+)"\s*%\}`)
	reGeminiCodeLink = regexp.MustCompile(`\*\[` + "`" + `([a-z0-9][a-z0-9._-]+)` + "`" + `\]`)
	reGeminiPrice    = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)`)
)

func (p *GoogleGeminiProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// 1. Try DevSite custom Markdown block parsing using non-consuming header indices
	headerIdx := reGeminiHeader.FindAllStringSubmatchIndex(body, -1)
	if len(headerIdx) > 0 {
		seen := map[string]bool{}
		var models []collectors.ExtractedModel

		for sIdx, loc := range headerIdx {
			displayName := strings.TrimSpace(body[loc[2]:loc[3]])
			id := strings.TrimSpace(body[loc[4]:loc[5]])
			secEnd := len(body)
			if sIdx+1 < len(headerIdx) {
				secEnd = headerIdx[sIdx+1][0]
			}
			content := body[loc[1]:secEnd]

			// Skip non-model and non-token-LLM documentation sections
			switch id {
			case "pricing-for-tools", "pricing-for-agents", "notes", "tuning":
				continue
			}
			if !strings.HasPrefix(id, "gemini-") && !strings.HasPrefix(id, "gemma-") {
				continue
			}
			if strings.Contains(id, "-image") || strings.Contains(id, "nano-banana") ||
				strings.Contains(id, "-tts") || strings.Contains(id, "imagen") ||
				strings.Contains(id, "veo") || strings.Contains(id, "lyria") ||
				strings.Contains(id, "transcribe") || strings.Contains(id, "live-translate") {
				continue
			}

			// Extract explicit backtick model IDs in header intro before {% tabs %} / {% table %}
			intro := content
			for _, cut := range []string{`{% tabs`, `{% table`} {
				if idx := strings.Index(intro, cut); idx >= 0 {
					intro = intro[:idx]
				}
			}
			if idx := strings.Index(intro, "{% hr"); idx >= 0 {
				intro = intro[:idx]
			}
			var targetIDs []string
			for _, cm := range reGeminiCodeLink.FindAllStringSubmatch(intro, -1) {
				cid := strings.TrimSpace(cm[1])
				if strings.HasPrefix(cid, "gemini-") || strings.HasPrefix(cid, "gemma-") {
					targetIDs = append(targetIDs, cid)
				}
			}
			if len(targetIDs) == 0 {
				targetIDs = []string{id}
			}

			// Restrict to Standard pricing tab (stop before Batch / Flex / Priority tabs)
			for _, tabMarker := range []string{`{% tab title="Batch"`, `{% tab title="Flex"`, `{% tab title="Priority"`} {
				if idx := strings.Index(content, tabMarker); idx >= 0 {
					content = content[:idx]
				}
			}

			isAudioModel := strings.Contains(id, "audio") || strings.Contains(id, "live")
			var comps []collectors.ExtractedComponent
			seenDim := map[string]bool{}
			lines := strings.Split(content, "\n")
			for i := 0; i < len(lines); i++ {
				line := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(line, "* ") {
					continue
				}
				lower := strings.ToLower(line)

				var dim string
				switch {
				case strings.Contains(lower, "context caching") || strings.Contains(lower, "cache read"):
					if !strings.Contains(lower, "storage") {
						dim = "cache_read"
					}
				case strings.Contains(lower, "input price") || strings.Contains(lower, "input tokens"):
					dim = "input"
				case strings.Contains(lower, "output price") || strings.Contains(lower, "output tokens"):
					dim = "output"
				}

				if dim == "" || seenDim[dim] {
					continue
				}

				// Look at the Paid Tier lines inside this row block (before next ---)
				for j := i + 1; j < len(lines) && j <= i+8; j++ {
					l2 := strings.TrimSpace(lines[j])
					lower2 := strings.ToLower(l2)
					if strings.HasPrefix(l2, "---") || strings.HasPrefix(l2, "{% /table") {
						break
					}
					if strings.Contains(lower2, "per image") || strings.Contains(lower2, "/image") ||
						strings.Contains(lower2, "per second") || strings.Contains(lower2, "storage") ||
						strings.Contains(lower2, "per hour") || strings.Contains(lower2, "1,000 requests") ||
						strings.Contains(lower2, "grounded prompts") {
						continue
					}
					if strings.Contains(lower2, "audio)") && !strings.Contains(lower2, "text") && !isAudioModel {
						continue
					}
					if m := reGeminiPrice.FindStringSubmatch(l2); m != nil {
						seenDim[dim] = true
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: dim,
							Amount:    m[1],
							UnitSize:  "1000000",
							Unit:      "token",
						})
						break
					}
				}
			}

			if len(comps) > 0 {
				cleanDisp := displayName
				if len(targetIDs) > 1 {
					cleanDisp = ""
				}
				for _, tid := range targetIDs {
					if seen[tid] {
						continue
					}
					seen[tid] = true
					dName := cleanDisp
					if dName == "" {
						dName = tid
					}
					models = append(models, collectors.ExtractedModel{
						OfficialID:  tid,
						DisplayName: dName,
						Currency:    "USD",
						Components:  comps,
					})
				}
			}
		}

		if len(models) > 0 {
			return models, nil
		}
	}

	// 2. Fallback to standard Markdown/HTML tables
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
	}
	if len(tables) > 0 {
		seen := map[string]bool{}
		var models []collectors.ExtractedModel
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			modelCol, inCol, outCol := -1, -1, -1
			for idx, h := range header {
				hl := strings.ToLower(kit.CleanTableCell(h))
				if strings.Contains(hl, "model") {
					modelCol = idx
				}
				if strings.Contains(hl, "input") {
					inCol = idx
				}
				if strings.Contains(hl, "output") {
					outCol = idx
				}
			}
			if modelCol >= 0 && (inCol >= 0 || outCol >= 0) {
				for _, row := range t[1:] {
					if kit.IsSeparatorRow(row) || len(row) <= modelCol {
						continue
					}
					raw := kit.CleanTableCell(row[modelCol])
					if !strings.HasPrefix(strings.ToLower(raw), "gemini") {
						continue
					}
					id := strings.ToLower(strings.ReplaceAll(raw, " ", "-"))
					if seen[id] {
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
		}
		if len(models) > 0 {
			return models, nil
		}
	}

	return nil, collectors.FormatError(p.ID(), "no Gemini models extracted from page")
}

var (
	reGeminiModelURL   = regexp.MustCompile(`/(?:docs/)?models/(gemini-[a-z0-9._-]+)`)
	reGeminiInlineID   = regexp.MustCompile(`\(` + "`?" + `(gemini-[a-z0-9._-]+)` + "`?" + `\)`)
	reGeminiBacktickID = regexp.MustCompile("`(" + `gemini-[a-z0-9._-]+` + ")`")
)

func (p *GoogleGeminiProvider) DefaultReleaseURLs() []string {
	return []string{"https://aistudio.google.com/docs/changelog.md"}
}

func (p *GoogleGeminiProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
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
			strings.Contains(lower, "generally available") ||
			strings.Contains(lower, "introduc") ||
			strings.Contains(lower, "now available") ||
			strings.Contains(lower, "preview")
		isDep := strings.Contains(lower, "deprecat") ||
			strings.Contains(lower, "shut down") ||
			strings.Contains(lower, "automatically route to")
		if isRelease && !isDep {
			for _, re := range []*regexp.Regexp{reGeminiModelURL, reGeminiInlineID, reGeminiBacktickID} {
				for _, m := range re.FindAllStringSubmatch(text, -1) {
					id := strings.ToLower(strings.TrimSpace(m[1]))
					if kit.IsValidModelID(id) {
						out[id] = kit.MergeReleaseDate(out[id], activeDate)
					}
				}
			}
		}
		block = nil
	}
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "## ") {
			heading := strings.Split(strings.TrimPrefix(line, "## "), "{%")[0]
			if norm := kit.NormalizeReleaseDate(heading); len(norm) >= 7 {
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
