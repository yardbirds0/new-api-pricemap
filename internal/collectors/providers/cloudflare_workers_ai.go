package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// CloudflareWorkersAIProvider parses Cloudflare Workers AI official Markdown pricing tables
// (LLM, Embeddings, Audio ASR/TTS, and other text/reranker models).
type CloudflareWorkersAIProvider struct{}

func init() {
	collectors.Register(&CloudflareWorkersAIProvider{})
}

func (p *CloudflareWorkersAIProvider) ID() string   { return "cloudflare-workers-ai" }
func (p *CloudflareWorkersAIProvider) Name() string { return "Cloudflare Workers AI" }

func (p *CloudflareWorkersAIProvider) DefaultURLs() []string {
	return []string{"https://developers.cloudflare.com/workers-ai/platform/pricing/index.md"}
}

func (p *CloudflareWorkersAIProvider) AllowedHosts() []string {
	return []string{"developers.cloudflare.com"}
}

var (
	reCFInputTok  = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+M\s+input\s+tokens`)
	reCFCachedTok = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+M\s+cached\s+input\s+tokens`)
	reCFOutputTok = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+M\s+output\s+tokens`)
	reCFAudioMin  = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+audio\s+minute`)
	reCFAudio1KCh = regexp.MustCompile(`(?i)\$([0-9]+(?:\.[0-9]+)?)\s+per\s+1k\s+characters`)
)

func (p *CloudflareWorkersAIProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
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
		if section == "image" || section == "" {
			return
		}
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			modelCol, priceCol := -1, -1
			for idx, h := range header {
				hl := strings.ToLower(kit.CleanTableCell(h))
				if modelCol == -1 && hl == "model" {
					modelCol = idx
				} else if priceCol == -1 && strings.Contains(hl, "price in tokens") {
					priceCol = idx
				}
			}
			if modelCol < 0 || priceCol < 0 {
				continue
			}
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= priceCol || len(row) <= modelCol {
					continue
				}
				rawModel := strings.TrimSpace(kit.CleanTableCell(row[modelCol]))
				if !strings.HasPrefix(rawModel, "@cf/") && !strings.HasPrefix(rawModel, "@hf/") {
					continue
				}
				// Strip @cf/ / @hf/ prefix; distinguish (WebSocket) streaming variants cleanly.
				isWS := strings.Contains(strings.ToLower(rawModel), "(websocket)")
				cleanID := strings.TrimPrefix(rawModel, "@cf/")
				cleanID = strings.TrimPrefix(cleanID, "@hf/")
				if idx := strings.Index(cleanID, "("); idx > 0 {
					cleanID = strings.TrimSpace(cleanID[:idx])
				}
				if isWS {
					cleanID += "-websocket"
				}
				if !kit.IsValidModelID(cleanID) || seen[cleanID] {
					continue
				}

				priceCell := kit.CleanTableCell(row[priceCol])
				if strings.Contains(strings.ToLower(priceCell), "per m images") {
					continue
				}

				if section == "audio" {
					lowID := strings.ToLower(cleanID)
					if strings.Contains(lowID, "smart-turn") {
						continue
					}
					var mt, amt, unit, unitSize string
					if m := reCFAudio1KCh.FindStringSubmatch(priceCell); len(m) == 2 {
						amt, unit, unitSize = m[1], "character", "1000"
						mt = "tts"
					} else if m := reCFAudioMin.FindStringSubmatch(priceCell); len(m) == 2 {
						amt, unit, unitSize = m[1], "minute", "1"
						if strings.Contains(lowID, "melotts") || strings.Contains(lowID, "tts") || strings.Contains(lowID, "aura") {
							mt = "tts"
						} else {
							mt = "asr"
						}
					}
					if amt == "" || mt == "" {
						continue
					}
					seen[cleanID] = true
					models = append(models, collectors.ExtractedModel{
						ModelType:   mt,
						OfficialID:  cleanID,
						DisplayName: rawModel,
						Currency:    "USD",
						Components: []collectors.ExtractedComponent{{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  unitSize,
							Unit:      unit,
						}},
					})
					continue
				}

				var comps []collectors.ExtractedComponent
				if m := reCFInputTok.FindStringSubmatch(priceCell); len(m) == 2 {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if m := reCFOutputTok.FindStringSubmatch(priceCell); len(m) == 2 {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if m := reCFCachedTok.FindStringSubmatch(priceCell); len(m) == 2 {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if len(comps) > 0 {
					seen[cleanID] = true
					models = append(models, collectors.ExtractedModel{
						OfficialID:  cleanID,
						DisplayName: rawModel,
						Currency:    "USD",
						Components:  comps,
					})
				}
			}
		}
	}

	for _, line := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(line)
		if strings.HasPrefix(tr, "## ") {
			flush()
			hl := strings.ToLower(tr)
			switch {
			case strings.Contains(hl, "llm model pricing"):
				section = "llm"
			case strings.Contains(hl, "embeddings model pricing"):
				section = "embed"
			case strings.Contains(hl, "audio model pricing"):
				section = "audio"
			case strings.Contains(hl, "image model pricing"):
				section = "image"
			case strings.Contains(hl, "other model pricing"):
				section = "other"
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
		return nil, collectors.FormatError(p.ID(), "no Cloudflare Workers AI models extracted")
	}
	return models, nil
}
