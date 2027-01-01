package providers

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"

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
		"https://cloud.google.com/speech-to-text/pricing?hl=en",
		"https://cloud.google.com/text-to-speech/pricing?hl=en",
	}
}

func (p *GoogleGeminiProvider) AllowedHosts() []string {
	return []string{
		"aistudio.google.com",
		"ai.google.dev",
		"generativelanguage.googleapis.com",
		"cloud.google.com",
	}
}

var (
	reGeminiHeader   = regexp.MustCompile(`(?m)^##\s+([^\n{]+?)\s*\{(?:#([a-zA-Z0-9._-]+)|%\s*id="([^"]+)"\s*%)\}`)
	reGeminiCodeLink = regexp.MustCompile(`\[` + "`" + `([a-z0-9][a-z0-9._-]+)` + "`" + `\]\(/docs/models/`)
	reGeminiOldCode  = regexp.MustCompile(`\*\[` + "`" + `([a-z0-9][a-z0-9._-]+)` + "`" + `\]`)
	reGeminiPrice    = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)`)
	reGeminiTabCut   = regexp.MustCompile(`(?m)^(?:Batch|Flex|Priority)\s*$`)
	reGeminiMDLink   = regexp.MustCompile(`^\[([^\]]+)\]\([^)]+\)$`)
)

func parseGoogleCloudSTTPricing(body string) []collectors.ExtractedModel {
	tables := kit.ExtractHTMLTables(body)
	var models []collectors.ExtractedModel
	seen := map[string]bool{}
	rePrice := regexp.MustCompile(`(?:US)?\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1\s*minute`)

	add := func(id, display, amt string) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   "asr",
			OfficialID:  id,
			DisplayName: display,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  "1",
				Unit:      "minute",
			}},
		})
	}

	firstNonZeroPrice := func(cell string) string {
		for _, m := range rePrice.FindAllStringSubmatch(cell, -1) {
			if m[1] != "0" && m[1] != "0.00" && m[1] != "0.0" {
				return m[1]
			}
		}
		return ""
	}

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := strings.ToLower(strings.Join(table[0], " "))
		if !strings.Contains(header, "price") && !strings.Contains(header, "价格") {
			continue
		}
		priceCol := 2
		for idx, h := range table[0] {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if (strings.Contains(hl, "price") || strings.Contains(hl, "价格")) && !strings.Contains(hl, "savings") && !strings.Contains(hl, "flex") {
				priceCol = idx
				break
			}
		}
		for _, row := range table[1:] {
			if len(row) <= priceCol {
				continue
			}
			cat := strings.ToLower(kit.CleanTableCell(row[0]))
			amt := firstNonZeroPrice(kit.CleanTableCell(row[priceCol]))
			if amt == "" {
				continue
			}
			switch {
			case strings.Contains(cat, "3099-b70f-0949") || (strings.HasPrefix(cat, "recognition") && !strings.Contains(cat, "batch")):
				add("chirp-3", "Google Cloud Chirp 3 (STT V2)", amt)
			case strings.Contains(cat, "7700-6778-ef8e") || strings.Contains(cat, "dynamic batch"):
				add("chirp-3-batch", "Google Cloud Chirp 3 Dynamic Batch", amt)
			case strings.Contains(cat, "6649-62ef-cb8f") || strings.Contains(cat, "medical dictation"):
				add("google-cloud-stt-medical", "Google Cloud Medical STT", amt)
			}
		}
	}
	return models
}

func parseGoogleCloudTTSPricing(body string) []collectors.ExtractedModel {
	tables := kit.ExtractHTMLTables(body)
	var models []collectors.ExtractedModel
	seen := map[string]bool{}
	rePer1M := regexp.MustCompile(`(?:US)?\$([0-9]+(?:\.[0-9]+)?)\s*per\s*1\s*million\s*characters`)
	rePer1MZh := regexp.MustCompile(`每\s*100\s*万字符\s*(?:US)?\$?([0-9]+(?:\.[0-9]+)?)`)

	add := func(id, display, amt string) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   "tts",
			OfficialID:  id,
			DisplayName: display,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  "1000000",
				Unit:      "character",
			}},
		})
	}

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		for _, row := range table[1:] {
			if len(row) < 3 {
				continue
			}
			label := strings.ToLower(kit.CleanTableCell(row[0]))
			// Gemini TTS models are already captured cleanly from AI Studio pricing.md with exact model IDs.
			if strings.Contains(label, "gemini") {
				continue
			}
			priceCell := kit.CleanTableCell(row[len(row)-1])
			amt := ""
			if m := rePer1M.FindStringSubmatch(priceCell); len(m) == 2 {
				amt = m[1]
			} else if m := rePer1MZh.FindStringSubmatch(priceCell); len(m) == 2 {
				amt = m[1]
			}
			if amt == "" {
				continue
			}
			switch {
			case strings.Contains(label, "chirp 3") && (strings.Contains(label, "hd") || strings.Contains(label, "高清")):
				add("chirp-3-hd", "Google Cloud Chirp 3 HD Voices", amt)
			case strings.Contains(label, "instant custom") || strings.Contains(label, "即时自定义"):
				add("chirp-3-instant-custom-voice", "Google Cloud Instant Custom Voice", amt)
			case strings.Contains(label, "neural2"):
				add("google-cloud-tts-neural2", "Google Cloud Neural2 Voices", amt)
			case strings.Contains(label, "wavenet"):
				add("google-cloud-tts-wavenet", "Google Cloud WaveNet Voices", amt)
			case strings.Contains(label, "studio"):
				add("google-cloud-tts-studio", "Google Cloud Studio Voices", amt)
			case strings.Contains(label, "polyglot"):
				add("google-cloud-tts-polyglot", "Google Cloud Polyglot Voices", amt)
			case strings.HasPrefix(label, "standard") || strings.HasPrefix(label, "标准"):
				add("google-cloud-tts-standard", "Google Cloud Standard Voices", amt)
			}
		}
	}
	return models
}

func (p *GoogleGeminiProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	lowerURL := strings.ToLower(url)
	if strings.Contains(lowerURL, "cloud.google.com/speech-to-text") {
		if m := parseGoogleCloudSTTPricing(body); len(m) > 0 {
			return m, nil
		}
		return nil, collectors.FormatError(p.ID(), "no Google Cloud Speech-to-Text models extracted")
	}
	if strings.Contains(lowerURL, "cloud.google.com/text-to-speech") {
		if m := parseGoogleCloudTTSPricing(body); len(m) > 0 {
			return m, nil
		}
		return nil, collectors.FormatError(p.ID(), "no Google Cloud Text-to-Speech models extracted")
	}

	// 1. Try DevSite Markdown section parsing using non-consuming header indices
	// (supports both current {#id} + HTML <table> format and legacy {% id="..." %} + Markdoc format).
	headerIdx := reGeminiHeader.FindAllStringSubmatchIndex(body, -1)
	if len(headerIdx) > 0 {
		seen := map[string]bool{}
		var models []collectors.ExtractedModel

		for sIdx, loc := range headerIdx {
			displayName := strings.TrimSpace(body[loc[2]:loc[3]])
			if m := reGeminiMDLink.FindStringSubmatch(displayName); len(m) == 2 {
				displayName = strings.TrimSpace(m[1])
			}
			id := ""
			if loc[4] >= 0 && loc[5] >= 0 {
				id = strings.TrimSpace(body[loc[4]:loc[5]])
			} else if loc[6] >= 0 && loc[7] >= 0 {
				id = strings.TrimSpace(body[loc[6]:loc[7]])
			}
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
				strings.Contains(id, "imagen") || strings.Contains(id, "veo") ||
				strings.Contains(id, "lyria") {
				continue
			}
			modelType := ""
			if strings.Contains(id, "-tts") {
				modelType = "tts"
			} else if strings.Contains(id, "transcribe") {
				modelType = "asr"
			}

			// Extract explicit backtick model IDs in header intro before <table> / {% tabs %} / {% table %}
			intro := content
			for _, cut := range []string{"<table", `{% tabs`, `{% table`, `{% hr`} {
				if idx := strings.Index(intro, cut); idx >= 0 {
					intro = intro[:idx]
				}
			}
			var targetIDs []string
			seenTarget := map[string]bool{}
			addTarget := func(cid string) {
				cid = strings.TrimSpace(cid)
				if (strings.HasPrefix(cid, "gemini-") || strings.HasPrefix(cid, "gemma-")) && !seenTarget[cid] {
					seenTarget[cid] = true
					targetIDs = append(targetIDs, cid)
				}
			}
			for _, cm := range reGeminiCodeLink.FindAllStringSubmatch(intro, -1) {
				addTarget(cm[1])
			}
			if len(targetIDs) == 0 {
				for _, cm := range reGeminiOldCode.FindAllStringSubmatch(intro, -1) {
					addTarget(cm[1])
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
			if tabLoc := reGeminiTabCut.FindStringIndex(content); tabLoc != nil {
				content = content[:tabLoc[0]]
			}

			isAudioModel := strings.Contains(id, "audio") || strings.Contains(id, "live") || modelType != ""
			var comps []collectors.ExtractedComponent
			var ext map[string]any
			seenDim := map[string]bool{}
			if tbl := extractFirstGeminiHTMLTable(content); len(tbl) >= 2 {
				header := tbl[0]
				paidCol := len(header) - 1
				paidHeader := ""
				for ci, h := range header {
					hl := strings.ToLower(strings.TrimSpace(h))
					if strings.Contains(hl, "paid") {
						paidCol = ci
						paidHeader = hl
						break
					}
				}
				if strings.Contains(paidHeader, "per request") || strings.Contains(paidHeader, "per image") || strings.Contains(paidHeader, "per second") {
					continue
				}
				var sessionAudioAmt string
				var sessionNotes []string
				for _, row := range tbl[1:] {
					if len(row) <= paidCol || len(row) < 2 {
						continue
					}
					featLow := strings.ToLower(strings.TrimSpace(row[0]))
					paidCell := strings.TrimSpace(row[paidCol])
					if strings.Contains(featLow, "session time") {
						paidLow := strings.ToLower(paidCell)
						if strings.Contains(paidLow, "per minute") || strings.Contains(paidLow, "/min") {
							if m := reGeminiPrice.FindStringSubmatch(paidCell); m != nil {
								if strings.Contains(featLow, "audio") && !strings.Contains(featLow, "video") && sessionAudioAmt == "" {
									sessionAudioAmt = m[1]
									sessionNotes = append(sessionNotes, "audio $"+m[1]+"/min")
								} else if strings.Contains(featLow, "video") {
									sessionNotes = append(sessionNotes, "audio+video $"+m[1]+"/min")
								} else if strings.Contains(featLow, "standby") {
									sessionNotes = append(sessionNotes, "standby $"+m[1]+"/min")
								}
							}
						}
						continue
					}
					dim := geminiFeatureDimension(row[0])
					if dim == "" || seenDim[dim] {
						continue
					}
					if amt, ok := extractGeminiPaidTierAmount(paidCell, isAudioModel); ok {
						seenDim[dim] = true
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: dim,
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
				// Session-time models (e.g. gemini-live-duplex-1) bill per minute rather than per-1M input/output tokens.
				// Emit clean per-minute pricing without mixing token cache-only rows.
				if !(seenDim["input"] || seenDim["output"]) && sessionAudioAmt != "" {
					seenDim = map[string]bool{"input": true}
					comps = []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    sessionAudioAmt,
						UnitSize:  "1",
						Unit:      "minute",
					}}
					ext = map[string]any{
						"billing_note": "Live session billing (per second): " + strings.Join(sessionNotes, ", "),
					}
				}
			} else {
				lines := strings.Split(content, "\n")
				for i := 0; i < len(lines); i++ {
					line := strings.TrimSpace(lines[i])
					if !strings.HasPrefix(line, "* ") {
						continue
					}
					dim := geminiFeatureDimension(line)
					if dim == "" || seenDim[dim] {
						continue
					}

					// Look at the Paid Tier lines inside this row block (before next ---)
					for j := i + 1; j < len(lines) && j <= i+8; j++ {
						l2 := strings.TrimSpace(lines[j])
						if strings.HasPrefix(l2, "---") || strings.HasPrefix(l2, "{% /table") {
							break
						}
						if amt, ok := extractGeminiPaidTierAmount(l2, isAudioModel); ok {
							seenDim[dim] = true
							comps = append(comps, collectors.ExtractedComponent{
								Dimension: dim,
								Amount:    amt,
								UnitSize:  "1000000",
								Unit:      "token",
							})
							break
						}
					}
				}
			}

			if len(comps) > 0 && (seenDim["input"] || seenDim["output"]) {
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
						ModelType:       modelType,
						OfficialID:      tid,
						DisplayName:     dName,
						Currency:        "USD",
						ExtendedPricing: ext,
						Components:      comps,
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

func geminiFeatureDimension(feature string) string {
	lower := strings.ToLower(strings.TrimSpace(feature))
	switch {
	case strings.Contains(lower, "context caching") || strings.Contains(lower, "cache read"):
		if !strings.Contains(lower, "storage") {
			return "cache_read"
		}
	case strings.Contains(lower, "input price") || strings.Contains(lower, "input tokens"):
		return "input"
	case strings.Contains(lower, "output price") || strings.Contains(lower, "output tokens"):
		return "output"
	}
	return ""
}

func extractGeminiPaidTierAmount(cell string, isAudioModel bool) (string, bool) {
	normalized := strings.ReplaceAll(cell, `\\`, "\n")
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.Contains(lower, "per image") || strings.Contains(lower, "/image") ||
			strings.Contains(lower, "per second") || strings.Contains(lower, "per minute") ||
			strings.Contains(lower, "storage") || strings.Contains(lower, "per hour") ||
			strings.Contains(lower, "1,000 requests") || strings.Contains(lower, "grounded prompts") {
			continue
		}
		if strings.Contains(lower, "audio)") && !strings.Contains(lower, "text") && !isAudioModel {
			continue
		}
		if m := reGeminiPrice.FindStringSubmatch(line); m != nil {
			return m[1], true
		}
	}
	return "", false
}

// extractFirstGeminiHTMLTable parses the first HTML <table> in a section while preserving
// newlines inside cells so multi-line Paid Tier entries (e.g. price + storage rate) can be
// filtered line by line.
func extractFirstGeminiHTMLTable(section string) [][]string {
	idx := strings.Index(strings.ToLower(section), "<table")
	if idx < 0 {
		return nil
	}
	doc, err := html.Parse(strings.NewReader(section[idx:]))
	if err != nil {
		return nil
	}
	var tableNode *html.Node
	var findTable func(*html.Node)
	findTable = func(n *html.Node) {
		if tableNode != nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "table" {
			tableNode = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findTable(c)
		}
	}
	findTable(doc)
	if tableNode == nil {
		return nil
	}
	var rows [][]string
	var walkRows func(*html.Node)
	walkRows = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			var cells []string
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "th" || c.Data == "td") {
					cells = append(cells, extractHTMLCellLines(c))
				}
			}
			if len(cells) > 0 {
				rows = append(rows, cells)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "table" {
				continue
			}
			walkRows(c)
		}
	}
	walkRows(tableNode)
	return rows
}

func extractHTMLCellLines(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			if node.Data == "script" || node.Data == "style" {
				return
			}
			if node.Data == "br" {
				b.WriteByte('\n')
				return
			}
		}
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if node.Type == html.ElementNode && (node.Data == "p" || node.Data == "div" || node.Data == "li") {
			b.WriteByte('\n')
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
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
			heading = strings.Split(heading, "{#")[0]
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
