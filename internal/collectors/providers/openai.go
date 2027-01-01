package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type OpenAIProvider struct{}

func init() {
	collectors.Register(&OpenAIProvider{})
}

func (p *OpenAIProvider) ID() string   { return "openai" }
func (p *OpenAIProvider) Name() string { return "OpenAI" }

func (p *OpenAIProvider) DefaultURLs() []string {
	return []string{"https://developers.openai.com/api/docs/pricing.md"}
}

func (p *OpenAIProvider) AllowedHosts() []string {
	return []string{"developers.openai.com", "api.openai.com"}
}

func (p *OpenAIProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	type ttsTokenAcc struct {
		displayName string
		inputAmt    string
		outputAmt   string
	}
	ttsTokenMap := map[string]*ttsTokenAcc{}
	var ttsTokenOrder []string

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		modalityCol := -1
		useCaseCol := -1
		audioInCol := -1
		textInCol := -1
		textOutCol := -1
		estCostCol := -1
		activeAudioCol := -1
		activeVideoCol := -1
		standbyCol := -1
		inputCol := -1
		cacheCol := -1
		cacheWriteCol := -1
		outputCol := -1
		isTraining := false

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case hl == "model" || hl == "model id":
				if modelCol == -1 {
					modelCol = idx
				}
			case hl == "modality":
				modalityCol = idx
			case hl == "use case":
				useCaseCol = idx
			case hl == "audio input":
				audioInCol = idx
			case hl == "text input":
				textInCol = idx
			case hl == "text output":
				textOutCol = idx
			case hl == "estimated cost":
				estCostCol = idx
			case hl == "active audio":
				activeAudioCol = idx
			case hl == "active audio and video":
				activeVideoCol = idx
			case hl == "standby":
				standbyCol = idx
			case hl == "training" || strings.Contains(hl, "training"):
				isTraining = true
			case hl == "short context 30m write" || hl == "30m write" || strings.Contains(hl, "cache write"):
				if cacheWriteCol == -1 {
					cacheWriteCol = idx
				}
			case hl == "cached input" || hl == "short context cached input":
				if cacheCol == -1 {
					cacheCol = idx
				}
			case hl == "input" || hl == "short context input" || hl == "cost":
				if inputCol == -1 {
					inputCol = idx
				}
			case hl == "output" || hl == "short context output":
				if outputCol == -1 {
					outputCol = idx
				}
			}
		}

		// Handle GPT-Live session-duration table:
		// | Model | Active audio | Active audio and video | Standby |
		if !isTraining && modelCol >= 0 && activeAudioCol >= 0 {
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= modelCol || len(row) <= activeAudioCol {
					continue
				}
				rawModel := kit.CleanTableCell(row[modelCol])
				if idx := strings.Index(rawModel, "("); idx > 0 {
					rawModel = strings.TrimSpace(rawModel[:idx])
				}
				rawModel = strings.TrimSuffix(rawModel, "*")
				officialID := strings.ToLower(strings.TrimSpace(rawModel))
				if officialID == "" || !kit.IsValidModelID(officialID) || seen[officialID] {
					continue
				}
				audioCell := kit.CleanTableCell(row[activeAudioCol])
				if !strings.Contains(strings.ToLower(audioCell), "/ minute") && !strings.Contains(strings.ToLower(audioCell), "/ min") {
					continue
				}
				amt, ok := kit.ExtractAnyPriceAmount(audioCell)
				if !ok {
					continue
				}
				var noteParts []string
				noteParts = append(noteParts, "Active audio "+audioCell)
				if activeVideoCol >= 0 && activeVideoCol < len(row) {
					if vc := kit.CleanTableCell(row[activeVideoCol]); vc != "" && vc != "-" {
						noteParts = append(noteParts, "audio+video "+vc)
					}
				}
				if standbyCol >= 0 && standbyCol < len(row) {
					if sc := kit.CleanTableCell(row[standbyCol]); sc != "" && sc != "-" {
						noteParts = append(noteParts, "standby "+sc)
					}
				}
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: rawModel,
					Currency:    "USD",
					ExtendedPricing: map[string]any{
						"billing_note": "Session duration billing (billed per second): " + strings.Join(noteParts, ", "),
					},
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "minute",
					}},
				})
			}
			continue
		}

		// Handle Speech & Transcription (ASR / Live Translation) table:
		// | Model | Use case | Audio input | Text input | Text output | Estimated cost |
		if !isTraining && modelCol >= 0 && useCaseCol >= 0 && estCostCol >= 0 {
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= modelCol || len(row) <= useCaseCol {
					continue
				}
				useCase := strings.ToLower(kit.CleanTableCell(row[useCaseCol]))
				if !strings.Contains(useCase, "transcription") && !strings.Contains(useCase, "translation") {
					continue
				}
				rawModel := kit.CleanTableCell(row[modelCol])
				if idx := strings.Index(rawModel, "("); idx > 0 {
					rawModel = strings.TrimSpace(rawModel[:idx])
				}
				rawModel = strings.TrimSuffix(rawModel, "*")
				officialID := strings.ToLower(strings.TrimSpace(rawModel))
				displayName := rawModel
				if officialID == "whisper" {
					officialID = "whisper-1"
					displayName = "Whisper"
				}
				if officialID == "" || !kit.IsValidModelID(officialID) || seen[officialID] {
					continue
				}

				var comps []collectors.ExtractedComponent
				var ext map[string]any
				estCell := ""
				if estCostCol < len(row) {
					estCell = kit.CleanTableCell(row[estCostCol])
				}
				// Prefer explicit token rates when present (e.g. gpt-4o-transcribe), recording estimated per-minute in extended_pricing.
				if audioInCol >= 0 && audioInCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[audioInCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
				if textOutCol >= 0 && textOutCol < len(row) {
					if amt, ok := kit.ExtractPriceAmount(row[textOutCol]); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
				if len(comps) > 0 {
					ext = map[string]any{}
					if estCell != "" && estCell != "-" {
						ext["estimated_per_minute"] = estCell
					}
					if textInCol >= 0 && textInCol < len(row) {
						if txtIn, ok := kit.ExtractPriceAmount(row[textInCol]); ok {
							ext["billing_note"] = "Audio input + text output per 1M tokens (text prompt input $" + txtIn + "/1M)"
						}
					}
					if len(ext) == 0 {
						ext = nil
					}
				} else if estCell != "" && strings.Contains(strings.ToLower(estCell), "/ minute") {
					if amt, ok := kit.ExtractAnyPriceAmount(estCell); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1",
							Unit:      "minute",
						})
						if strings.Contains(useCase, "translation") {
							ext = map[string]any{"billing_note": "Live speech translation"}
						}
					}
				}
				if len(comps) > 0 {
					seen[officialID] = true
					models = append(models, collectors.ExtractedModel{
						ModelType:       "asr",
						OfficialID:      officialID,
						DisplayName:     displayName,
						Currency:        "USD",
						ExtendedPricing: ext,
						Components:      comps,
					})
				}
			}
			continue
		}

		if isTraining || modelCol == -1 || (inputCol == -1 && outputCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.EqualFold(rawModel, "Model") {
				continue
			}
			// Strip context indicators
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			rawModel = strings.TrimSuffix(rawModel, "*")
			officialID := strings.ToLower(strings.TrimSpace(rawModel))

			if officialID == "" || !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}

			// Handle TTS rows inside the Modality table (tts-1, tts-1-hd, gpt-4o-mini-tts).
			if strings.HasPrefix(officialID, "tts-") || strings.HasSuffix(officialID, "-tts") {
				mod := ""
				if modalityCol >= 0 && modalityCol < len(row) {
					mod = strings.ToLower(kit.CleanTableCell(row[modalityCol]))
				}
				inCell := ""
				if inputCol >= 0 && inputCol < len(row) {
					inCell = kit.CleanTableCell(row[inputCol])
				}
				outCell := ""
				if outputCol >= 0 && outputCol < len(row) {
					outCell = kit.CleanTableCell(row[outputCol])
				}
				if strings.Contains(strings.ToLower(inCell), "1m characters") || strings.Contains(strings.ToLower(inCell), "characters") {
					if amt, ok := kit.ExtractAnyPriceAmount(inCell); ok {
						seen[officialID] = true
						models = append(models, collectors.ExtractedModel{
							ModelType:   "tts",
							OfficialID:  officialID,
							DisplayName: rawModel,
							Currency:    "USD",
							Components: []collectors.ExtractedComponent{{
								Dimension: "input",
								Amount:    amt,
								UnitSize:  "1000000",
								Unit:      "character",
							}},
						})
					}
					continue
				}
				// Token-billed TTS split across Audio (output) and Text (input) rows (e.g. gpt-4o-mini-tts).
				acc, ok := ttsTokenMap[officialID]
				if !ok {
					acc = &ttsTokenAcc{displayName: rawModel}
					ttsTokenMap[officialID] = acc
					ttsTokenOrder = append(ttsTokenOrder, officialID)
				}
				if mod == "text" || mod == "" {
					if amt, ok := kit.ExtractPriceAmount(inCell); ok && acc.inputAmt == "" {
						acc.inputAmt = amt
					}
				}
				if mod == "audio" || mod == "" {
					if amt, ok := kit.ExtractPriceAmount(outCell); ok && acc.outputAmt == "" {
						acc.outputAmt = amt
					}
				}
				continue
			}

			if modalityCol >= 0 && modalityCol < len(row) {
				mod := strings.ToLower(kit.CleanTableCell(row[modalityCol]))
				if mod != "" && mod != "text" {
					continue
				}
			}
			if strings.HasPrefix(officialID, "whisper") ||
				strings.HasPrefix(officialID, "dall-e") ||
				strings.Contains(officialID, "-image") ||
				strings.HasPrefix(officialID, "sora") ||
				strings.HasSuffix(officialID, "-transcribe") ||
				strings.HasSuffix(officialID, "-diarize") {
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
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheWriteCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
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

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: rawModel,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	for _, id := range ttsTokenOrder {
		if seen[id] {
			continue
		}
		acc := ttsTokenMap[id]
		var comps []collectors.ExtractedComponent
		if acc.inputAmt != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    acc.inputAmt,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if acc.outputAmt != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    acc.outputAmt,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if len(comps) > 0 {
			seen[id] = true
			models = append(models, collectors.ExtractedModel{
				ModelType:   "tts",
				OfficialID:  id,
				DisplayName: acc.displayName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	return models, nil
}

var (
	reOpenAIMonthYear   = regexp.MustCompile(`(?i)^##\s+([A-Za-z]+),?\s+(202\d)\s*$`)
	reOpenAIMonthDay    = regexp.MustCompile(`(?i)^###\s+([A-Za-z]+)\s+(\d{1,2})\s*$`)
	reOpenAIModelTag    = regexp.MustCompile(`Model:\s*([a-zA-Z0-9][a-zA-Z0-9._:-]+)`)
	reOpenAIDocsModel   = regexp.MustCompile(`/api/docs/models/([a-zA-Z0-9][a-zA-Z0-9._-]+)`)
	reOpenAICodeToken   = regexp.MustCompile("`((?:gpt|o[1-9]|chatgpt|text-embedding|omni-moderation|whisper|tts|dall-e|sora)[a-zA-Z0-9._-]*)`")
	reOpenAIModelPageID = regexp.MustCompile(`(?m)^Model ID:\s*` + "`" + `([a-zA-Z0-9][a-zA-Z0-9._-]+)` + "`")
	reOpenAISnapshotDt  = regexp.MustCompile(`(?m)^-\s*Default snapshot:\s*` + "`" + `[a-zA-Z0-9._-]+-(202\d-\d{2}-\d{2})` + "`")
)

func (p *OpenAIProvider) DefaultReleaseURLs() []string {
	return []string{
		"https://developers.openai.com/api/docs/changelog.md",
		"https://developers.openai.com/api/docs/models/gpt-5.2-pro.md",
		"https://developers.openai.com/api/docs/models/gpt-realtime.md",
		"https://developers.openai.com/api/docs/models/gpt-audio.md",
	}
}

func (p *OpenAIProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	if strings.Contains(url, "/api/docs/models/") {
		out := map[string]string{}
		if snap := reOpenAISnapshotDt.FindStringSubmatch(body); snap != nil {
			dt := kit.NormalizeReleaseDate(snap[1])
			if dt != "" {
				id := ""
				if mid := reOpenAIModelPageID.FindStringSubmatch(body); mid != nil {
					id = strings.ToLower(strings.TrimSpace(mid[1]))
				} else if um := reOpenAIDocsModel.FindStringSubmatch(url); um != nil {
					id = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(um[1]), ".md"))
				}
				if kit.IsValidModelID(id) {
					out[id] = dt
				}
			}
		}
		return out, nil
	}
	out := kit.ParseEnglishReleaseNotes(body)
	activeYM := ""
	activeDate := ""
	var block []string

	flush := func() {
		if activeDate == "" || len(block) == 0 {
			block = nil
			return
		}
		text := strings.Join(block, " ")
		lower := strings.ToLower(text)
		hasModelFeature := strings.Contains(lower, "feature · model:") || strings.HasPrefix(lower, "feature ·")
		isDep := strings.Contains(lower, "deprecation of") || strings.Contains(lower, "shut down") || strings.Contains(lower, "shutting down") || strings.HasPrefix(lower, "deprecation")
		if isDep && !strings.Contains(lower, "released ") {
			block = nil
			return
		}
		if strings.Contains(lower, "released embedding v3 models") {
			out["text-embedding-3-large"] = kit.MergeReleaseDate(out["text-embedding-3-large"], activeDate)
			out["text-embedding-3-small"] = kit.MergeReleaseDate(out["text-embedding-3-small"], activeDate)
		}
		for _, m := range reOpenAIModelTag.FindAllStringSubmatch(text, -1) {
			id := strings.ToLower(strings.TrimSpace(m[1]))
			if hasModelFeature || strings.Contains(lower, "released") || strings.Contains(lower, "introducing") || strings.Contains(lower, "now available") {
				if kit.IsValidModelID(id) {
					out[id] = kit.MergeReleaseDate(out[id], activeDate)
				}
			}
		}
		if strings.Contains(lower, "released") || strings.Contains(lower, "introducing") || strings.Contains(lower, "now available") || hasModelFeature {
			for _, re := range []*regexp.Regexp{reOpenAIDocsModel, reOpenAICodeToken} {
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
		if m := reOpenAIMonthYear.FindStringSubmatch(line); m != nil {
			flush()
			if ym := kit.NormalizeReleaseDate(m[1] + " " + m[2]); len(ym) == 7 {
				activeYM = ym
				activeDate = ym
			}
			continue
		}
		if m := reOpenAIMonthDay.FindStringSubmatch(line); m != nil && len(activeYM) >= 4 {
			flush()
			if full := kit.NormalizeReleaseDate(m[1] + " " + m[2] + ", " + activeYM[:4]); len(full) == 10 {
				activeDate = full
			}
			continue
		}
		if line == "" {
			flush()
			continue
		}
		block = append(block, line)
	}
	flush()
	return out, nil
}
