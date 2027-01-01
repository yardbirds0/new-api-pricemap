package providers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// MicrosoftProvider collects official Microsoft AI (MAI), Phi, and Azure Speech pricing
// from Azure's official pricing pages (embedded regional data-amount JSON) and the
// unauthenticated Azure Retail Prices REST API.
type MicrosoftProvider struct{}

func init() {
	collectors.Register(&MicrosoftProvider{})
}

func (p *MicrosoftProvider) ID() string   { return "microsoft" }
func (p *MicrosoftProvider) Name() string { return "Microsoft / MAI & Azure Speech" }

func (p *MicrosoftProvider) DefaultURLs() []string {
	return []string{
		"https://azure.microsoft.com/en-us/pricing/details/cognitive-services/speech-services/",
		"https://azure.microsoft.com/en-us/pricing/details/ai-foundry-models/microsoft/",
	}
}

func (p *MicrosoftProvider) AllowedHosts() []string {
	return []string{"azure.microsoft.com", "prices.azure.com", "learn.microsoft.com"}
}

var (
	reAzureDataAmountSpan = regexp.MustCompile(`(?is)<span[^>]*data-amount=(?:'([^']+)'|"([^"]+)")[^>]*>.*?</span>`)
	reAzureDollarVal      = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)`)
	reAzureMAITranscribe  = regexp.MustCompile(`(?i)MAI[- ]Transcribe[- ]([0-9]+(?:\.[0-9]+)?(?:-streaming)?)\s*:\s*\$([0-9]+(?:\.[0-9]+)?)\s*per\s*hour`)
)

func formatCleanFloat(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return "0"
	}
	return s
}

// injectAzureDataAmounts replaces Azure's dynamic <span class="price-data" data-amount='...'>
// placeholders with the concrete US East (or first regional) USD price so HTML table parsing works.
func injectAzureDataAmounts(html string) string {
	return reAzureDataAmountSpan.ReplaceAllStringFunc(html, func(match string) string {
		sub := reAzureDataAmountSpan.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		rawJSON := sub[1]
		if rawJSON == "" {
			rawJSON = sub[2]
		}
		rawJSON = strings.ReplaceAll(rawJSON, "&quot;", `"`)
		var payload struct {
			Regional map[string]float64 `json:"regional"`
		}
		if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil || len(payload.Regional) == 0 {
			var flat map[string]float64
			if err2 := json.Unmarshal([]byte(rawJSON), &flat); err2 != nil || len(flat) == 0 {
				return match
			}
			payload.Regional = flat
		}
		for _, pref := range []string{"us-east", "us-east-2", "us-central", "us-west-2", "europe-west"} {
			if val, ok := payload.Regional[pref]; ok && val >= 0 {
				return "$" + formatCleanFloat(val)
			}
		}
		keys := make([]string, 0, len(payload.Regional))
		for k := range payload.Regional {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if val := payload.Regional[k]; val >= 0 {
				return "$" + formatCleanFloat(val)
			}
		}
		return match
	})
}

func parseAzureSpeechPricingHTML(body string) []collectors.ExtractedModel {
	hydrated := injectAzureDataAmounts(body)
	tables := kit.ExtractHTMLTables(hydrated)
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	addSpeech := func(id, display, modelType, amt, unitSize, unit string, ext map[string]any) {
		if id == "" || amt == "" || seen[id] {
			return
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:       modelType,
			OfficialID:      id,
			DisplayName:     display,
			Currency:        "USD",
			ExtendedPricing: ext,
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  unitSize,
				Unit:      unit,
			}},
		})
	}

	reFirstAfter := func(text, label string) string {
		re := regexp.MustCompile(`(?i)` + label + `[^$]{0,40}\$([0-9]+(?:\.[0-9]+)?)`)
		if m := re.FindStringSubmatch(text); len(m) == 2 {
			return m[1]
		}
		return ""
	}

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := strings.ToLower(strings.Join(table[0], " "))
		if !strings.Contains(header, "category") || !strings.Contains(header, "price") {
			continue
		}
		// Skip monthly/annual commitment tier tables
		if strings.Contains(header, "per month") || strings.Contains(header, "per year") || strings.Contains(header, "overage") {
			continue
		}

		currentCategory := ""
		for _, row := range table[1:] {
			if len(row) < 2 {
				continue
			}
			var feat, priceCell string
			if len(row) >= 3 {
				if c := strings.TrimSpace(kit.CleanTableCell(row[0])); c != "" {
					currentCategory = strings.ToLower(c)
				}
				feat = strings.ToLower(kit.CleanTableCell(row[1]))
				priceCell = kit.CleanTableCell(row[2])
			} else {
				feat = strings.ToLower(kit.CleanTableCell(row[0]))
				priceCell = kit.CleanTableCell(row[1])
			}
			if strings.Contains(strings.ToLower(priceCell), "free per month") {
				continue
			}

			if strings.Contains(currentCategory, "speech to text") && strings.Contains(feat, "standard transcription") {
				// Dynamically capture every MAI Transcribe-X row present on Azure Speech pricing.
				mai2Amt := ""
				hasMAI25 := false
				for _, m := range reAzureMAITranscribe.FindAllStringSubmatch(priceCell, -1) {
					ver := strings.ToLower(strings.TrimSpace(m[1]))
					amt := strings.TrimSpace(m[2])
					id := "mai-transcribe-" + ver
					disp := "MAI-Transcribe-" + m[1]
					addSpeech(id, disp, "asr", amt, "1", "hour", nil)
					if ver == "2" {
						mai2Amt = amt
					}
					if ver == "2.5" {
						hasMAI25 = true
					}
				}
				// MAI-Transcribe-2.5 shares Azure Speech's MAI-Transcribe-2 public preview rate ($0.10/hr)
				// until Azure lists an independent SKU line.
				if mai2Amt != "" && !hasMAI25 {
					addSpeech("mai-transcribe-2.5", "MAI-Transcribe-2.5", "asr", mai2Amt, "1", "hour", map[string]any{
						"shared_meter_row": "MAI Transcribe-2",
					})
				}
				if amt := reFirstAfter(priceCell, `Real-time\s+Transcription\s*:`); amt != "" {
					addSpeech("azure-speech-stt-realtime", "Azure Speech Real-time STT", "asr", amt, "1", "hour", nil)
				}
				if amt := reFirstAfter(priceCell, `Fast\s+Transcription\s*:`); amt != "" {
					addSpeech("azure-speech-stt-fast", "Azure Speech Fast Transcription", "asr", amt, "1", "hour", nil)
				}
				if amt := reFirstAfter(priceCell, `Batch\s+Transcription\s*:`); amt != "" {
					addSpeech("azure-speech-stt-batch", "Azure Speech Batch STT", "asr", amt, "1", "hour", nil)
				}
			}

			if strings.Contains(currentCategory, "text to speech") && strings.Contains(feat, "standard voice") {
				if amt := reFirstAfter(priceCell, `Neural/Neural\s+HD\s+Flash[^:]*:`); amt != "" {
					addSpeech("azure-speech-tts-neural", "Azure Neural TTS", "tts", amt, "1000000", "character", nil)
				}
				if amt := reFirstAfter(priceCell, `Neural\s+HD\s*\([^)]*\)[^:]*:`); amt != "" {
					addSpeech("azure-speech-tts-neural-hd", "Azure Neural HD TTS", "tts", amt, "1000000", "character", nil)
				}
				if amt := reFirstAfter(priceCell, `MAI-Voice\s*:`); amt != "" {
					addSpeech("mai-voice-1", "MAI-Voice", "tts", amt, "1000000", "character", nil)
					addSpeech("mai-voice-2.1", "MAI-Voice-2.1", "tts", amt, "1000000", "character", map[string]any{
						"shared_meter_row": "MAI-Voice",
						"billing_note":     "Shares Azure Speech MAI-Voice official meter ($" + amt + "/1M characters)",
					})
				}
			}
		}
	}
	return models
}

func parseAzureMicrosoftModelsHTML(body string) []collectors.ExtractedModel {
	hydrated := injectAzureDataAmounts(body)
	tables := kit.ExtractHTMLTables(hydrated)
	var models []collectors.ExtractedModel
	seen := map[string]bool{}

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol, inCol, cacheCol, outCol := -1, -1, -1, -1
		isTrainingOrPTU := false
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "training") || strings.Contains(hl, "ptu") || strings.Contains(hl, "gpu"):
				isTrainingOrPTU = true
			case modelCol == -1 && strings.Contains(hl, "model"):
				modelCol = idx
			case strings.Contains(hl, "cached"):
				cacheCol = idx
			case strings.Contains(hl, "input"):
				inCol = idx
			case strings.Contains(hl, "output"):
				outCol = idx
			}
		}
		if isTrainingOrPTU || modelCol == -1 || inCol == -1 {
			continue
		}

		for _, row := range table[1:] {
			if len(row) <= modelCol || len(row) <= inCol {
				continue
			}
			raw := strings.TrimSpace(kit.CleanTableCell(row[modelCol]))
			low := strings.ToLower(raw)
			if raw == "" || strings.Contains(low, "image") || strings.Contains(low, "regional") || strings.Contains(low, ", audio") {
				continue
			}
			// Normalize display name & canonical ID
			cleanName := strings.TrimSpace(strings.TrimSuffix(raw, " Global"))
			cleanName = strings.TrimSpace(strings.TrimSuffix(cleanName, ", text and image"))
			id := strings.ToLower(strings.Join(strings.Fields(cleanName), "-"))
			if !kit.IsValidModelID(id) || seen[id] {
				continue
			}

			inCell := kit.CleanTableCell(row[inCol])
			inM := reAzureDollarVal.FindStringSubmatch(inCell)
			if inM == nil {
				continue
			}
			comps := []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    inM[1],
				UnitSize:  "1000000",
				Unit:      "token",
			}}
			if outCol >= 0 && outCol < len(row) {
				if outM := reAzureDollarVal.FindStringSubmatch(kit.CleanTableCell(row[outCol])); outM != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outM[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if cM := reAzureDollarVal.FindStringSubmatch(kit.CleanTableCell(row[cacheCol])); cM != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cM[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			seen[id] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: cleanName,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}
	return models
}

type azureRetailResponse struct {
	Items []struct {
		ProductName   string  `json:"productName"`
		SkuName       string  `json:"skuName"`
		MeterName     string  `json:"meterName"`
		RetailPrice   float64 `json:"retailPrice"`
		UnitOfMeasure string  `json:"unitOfMeasure"`
		Type          string  `json:"type"`
		CurrencyCode  string  `json:"currencyCode"`
	} `json:"Items"`
}

func parseAzureRetailMAIJSON(body string) []collectors.ExtractedModel {
	var doc azureRetailResponse
	if err := json.Unmarshal([]byte(body), &doc); err != nil || len(doc.Items) == 0 {
		return nil
	}

	type bucket struct {
		display string
		comps   map[string]string
	}
	tokenModels := map[string]*bucket{}
	var out []collectors.ExtractedModel
	seenAudio := map[string]bool{}

	for _, it := range doc.Items {
		if !strings.EqualFold(it.Type, "Consumption") || it.RetailPrice <= 0 {
			continue
		}
		sku := strings.TrimSpace(it.SkuName)
		low := strings.ToLower(sku)
		if sku == "" || strings.Contains(low, "image") || strings.Contains(low, "img ") ||
			strings.Contains(low, " ft") || strings.Contains(low, "sft") || strings.Contains(low, "rft") ||
			strings.Contains(low, "host") || strings.Contains(low, "provisioned") || strings.Contains(low, "grounding") ||
			strings.Contains(low, " dev") || strings.Contains(low, " dz") {
			continue
		}

		// Audio transcription meters (e.g. MAI-Transcribe-2.5, MAI-Transcribe-2)
		if strings.Contains(low, "transcribe") && strings.Contains(strings.ToLower(it.UnitOfMeasure), "hour") {
			fields := strings.Fields(sku)
			if len(fields) == 0 {
				continue
			}
			base := strings.ToLower(fields[0])
			if !strings.HasPrefix(base, "mai-transcribe-") {
				continue
			}
			// Keep only new MAI-Transcribe versions not already covered by promo rate on Azure Speech page
			// unless no promo exists; let's emit standard retail rate for versions > 2 or if not seen.
			if base == "mai-transcribe-2" {
				// Azure Speech page carries the active promotional $0.10/hr rate; avoid clobbering with $0.54/hr.
				continue
			}
			if !seenAudio[base] {
				seenAudio[base] = true
				out = append(out, collectors.ExtractedModel{
					ModelType:   "asr",
					OfficialID:  base,
					DisplayName: fields[0],
					Currency:    "USD",
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    formatCleanFloat(it.RetailPrice),
						UnitSize:  "1",
						Unit:      "hour",
					}},
				})
			}
			continue
		}

		// Token models in MAI Models (prefer Global "glbl" meters billed per 1M tokens)
		if !strings.Contains(low, "glbl") || !strings.Contains(strings.ToLower(it.UnitOfMeasure), "1m") {
			continue
		}
		var dim string
		var prefix string
		switch {
		case strings.Contains(low, " cd inp ") || strings.Contains(low, " cd input "):
			dim = "cache_read"
			if idx := strings.Index(low, " cd "); idx > 0 {
				prefix = strings.TrimSpace(sku[:idx])
			}
		case strings.Contains(low, " inp ") || strings.Contains(low, " input "):
			dim = "input"
			if idx := strings.Index(low, " inp"); idx > 0 {
				prefix = strings.TrimSpace(sku[:idx])
			}
		case strings.Contains(low, " opt ") || strings.Contains(low, " output "):
			dim = "output"
			if idx := strings.Index(low, " opt"); idx > 0 {
				prefix = strings.TrimSpace(sku[:idx])
			} else if idx := strings.Index(low, " output"); idx > 0 {
				prefix = strings.TrimSpace(sku[:idx])
			}
		}
		if dim == "" || prefix == "" {
			continue
		}
		id := strings.ToLower(strings.Join(strings.Fields(prefix), "-"))
		if !strings.HasPrefix(id, "mai-") {
			id = "mai-" + id
			prefix = "MAI-" + strings.ReplaceAll(prefix, " ", "-")
		}
		if !kit.IsValidModelID(id) {
			continue
		}
		b := tokenModels[id]
		if b == nil {
			b = &bucket{display: prefix, comps: map[string]string{}}
			tokenModels[id] = b
		}
		if _, exists := b.comps[dim]; !exists {
			b.comps[dim] = formatCleanFloat(it.RetailPrice)
		}
	}

	keys := make([]string, 0, len(tokenModels))
	for k := range tokenModels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, id := range keys {
		b := tokenModels[id]
		var comps []collectors.ExtractedComponent
		for _, dim := range []string{"input", "output", "cache_read"} {
			if amt := b.comps[dim]; amt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: dim,
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
		}
		if len(comps) > 0 && b.comps["input"] != "" {
			out = append(out, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: b.display,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}
	return out
}

func (p *MicrosoftProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	lowerURL := strings.ToLower(url)
	var models []collectors.ExtractedModel
	switch {
	case strings.Contains(lowerURL, "prices.azure.com") || strings.HasPrefix(strings.TrimSpace(body), "{"):
		models = parseAzureRetailMAIJSON(body)
	case strings.Contains(lowerURL, "speech-services"):
		models = parseAzureSpeechPricingHTML(body)
	case strings.Contains(lowerURL, "ai-foundry-models"):
		models = parseAzureMicrosoftModelsHTML(body)
	default:
		if m := parseAzureSpeechPricingHTML(body); len(m) > 0 {
			models = m
		} else {
			models = parseAzureMicrosoftModelsHTML(body)
		}
	}
	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("no Microsoft/Azure models extracted from %s", url))
	}
	return models, nil
}
