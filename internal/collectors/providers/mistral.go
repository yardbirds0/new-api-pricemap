package providers

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type MistralProvider struct{}

func init() {
	collectors.Register(&MistralProvider{})
}

func (p *MistralProvider) ID() string   { return "mistral" }
func (p *MistralProvider) Name() string { return "Mistral AI" }

func (p *MistralProvider) DefaultURLs() []string {
	return []string{
		"https://docs.mistral.ai/inference/pricing",
		"https://docs.mistral.ai/inference/pricing.md",
	}
}

func (p *MistralProvider) AllowedHosts() []string {
	return []string{"docs.mistral.ai", "api.mistral.ai"}
}

// MistralRSCPrice represents one pricing tier embedded in docs.mistral.ai Next.js RSC payloads.
type MistralRSCPrice struct {
	Direction string      `json:"direction"`
	Label     string      `json:"label"`
	PriceUSD  json.Number `json:"priceUsd"`
	Unit      string      `json:"unit"`
}

// MistralRSCModel represents one structured model entry embedded in docs.mistral.ai Next.js RSC payloads.
type MistralRSCModel struct {
	Name            string            `json:"name"`
	Slug            string            `json:"slug"`
	Status          string            `json:"status"`
	ReleasedAt      string            `json:"releasedAt"`
	DeprecationDate string            `json:"deprecationDate"`
	RetirementDate  string            `json:"retirementDate"`
	ModelIDs        []string          `json:"modelIds"`
	Tags            []string          `json:"tags"`
	Inputs          []string          `json:"inputs"`
	Outputs         []string          `json:"outputs"`
	Features        []string          `json:"features"`
	ContextWindow   int64             `json:"contextWindow"`
	MaxOutputTokens int64             `json:"maxOutputTokens"`
	IsFree          bool              `json:"isFree"`
	IsSelfHosted    bool              `json:"isSelfHosted"`
	Pricing         []MistralRSCPrice `json:"pricing"`
}

var (
	reNextFPush       = regexp.MustCompile(`self\.__next_f\.push\(\[1,"((?:\\.|[^"\\])*)"\]\)`)
	reMistralCachedIn = regexp.MustCompile(`(?i)cached\s+input\s+\$\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
	reMistralOut      = regexp.MustCompile(`(?i)\boutput\s+\$\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
	reMistralSingle   = regexp.MustCompile(`(?i)^\s*\$\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens\s*$`)
	reMistralAnyIn    = regexp.MustCompile(`(?i)\binput\s+\$\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*m\s*tokens`)
)

// ParseMistralRSCModels extracts structured model objects embedded in docs.mistral.ai Next.js RSC HTML.
func ParseMistralRSCModels(body string) []MistralRSCModel {
	if !strings.Contains(body, "__next_f") {
		return nil
	}
	matches := reNextFPush.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	var joined strings.Builder
	for _, m := range matches {
		var chunk string
		if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &chunk); err == nil {
			joined.WriteString(chunk)
		}
	}
	text := joined.String()
	if !strings.Contains(text, `"modelIds":[`) {
		return nil
	}

	var out []MistralRSCModel
	seen := map[string]bool{}
	searchPos := 0
	const needle = `"modelIds":[`
	for {
		rel := strings.Index(text[searchPos:], needle)
		if rel < 0 {
			break
		}
		pos := searchPos + rel
		searchPos = pos + len(needle)

		// Scan backwards from `"modelIds":[` to find the enclosing `{` that decodes into MistralRSCModel.
		minStart := pos - 4096
		if minStart < 0 {
			minStart = 0
		}
		for i := pos - 1; i >= minStart; i-- {
			if text[i] != '{' {
				continue
			}
			dec := json.NewDecoder(strings.NewReader(text[i:]))
			dec.UseNumber()
			var raw map[string]any
			if err := dec.Decode(&raw); err != nil {
				continue
			}
			if _, hasIDs := raw["modelIds"]; !hasIDs {
				continue
			}
			if _, hasPricing := raw["pricing"]; !hasPricing {
				if _, hasCtx := raw["contextWindow"]; !hasCtx {
					continue
				}
			}
			b, err := json.Marshal(raw)
			if err != nil {
				break
			}
			var model MistralRSCModel
			if err := json.Unmarshal(b, &model); err != nil {
				break
			}
			primary := pickPrimaryMistralModelID(model.ModelIDs)
			if primary == "" {
				break
			}
			key := strings.ToLower(primary)
			if !seen[key] {
				seen[key] = true
				out = append(out, model)
			}
			break
		}
	}
	return out
}

func pickPrimaryMistralModelID(ids []string) string {
	firstValid := ""
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if !kit.IsValidModelID(id) {
			continue
		}
		if firstValid == "" {
			firstValid = id
		}
		if !strings.HasSuffix(strings.ToLower(id), "-latest") {
			return id
		}
	}
	return firstValid
}

func formatMistralPriceNumber(n json.Number) (string, bool) {
	s := strings.TrimSpace(n.String())
	if s == "" || s == "null" {
		return "", false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return "", false
	}
	return strconv.FormatFloat(v, 'f', -1, 64), true
}

func isMistralTokenUnit(unit string) bool {
	u := strings.ToLower(strings.TrimSpace(unit))
	return u == "/m tokens" || u == "/m token" || strings.Contains(u, "/m token")
}

func normalizeMistralISODate(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		s = s[:10]
	}
	return kit.NormalizeReleaseDate(s)
}

func parseMistralRSCExtracted(body string) []collectors.ExtractedModel {
	rscModels := ParseMistralRSCModels(body)
	if len(rscModels) == 0 {
		return nil
	}
	var models []collectors.ExtractedModel
	seen := map[string]bool{}
	for _, m := range rscModels {
		if m.IsSelfHosted {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(m.Status))
		if status == "deprecated" || status == "retired" {
			continue
		}
		officialID := pickPrimaryMistralModelID(m.ModelIDs)
		if officialID == "" || seen[officialID] {
			continue
		}

		var comps []collectors.ExtractedComponent
		hasIn, hasOut, hasCache := false, false, false
		for _, pr := range m.Pricing {
			if !isMistralTokenUnit(pr.Unit) {
				continue
			}
			amt, ok := formatMistralPriceNumber(pr.PriceUSD)
			if !ok {
				continue
			}
			dir := strings.ToLower(strings.TrimSpace(pr.Direction))
			lbl := strings.ToLower(strings.TrimSpace(pr.Label))
			switch {
			case strings.Contains(lbl, "cache"):
				if !hasCache {
					hasCache = true
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			case dir == "output" || strings.Contains(lbl, "output"):
				if !hasOut {
					hasOut = true
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			case dir == "input" || strings.Contains(lbl, "input"):
				if !hasIn {
					hasIn = true
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
		}
		modelType := ""
		if len(comps) == 0 {
			for _, pr := range m.Pricing {
				amt, ok := formatMistralPriceNumber(pr.PriceUSD)
				if !ok {
					continue
				}
				u := strings.ToLower(strings.TrimSpace(pr.Unit))
				switch {
				case u == "/min" || strings.Contains(u, "/min"):
					modelType = "asr"
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1",
						Unit:      "minute",
					})
				case strings.Contains(u, "/m char"):
					modelType = "tts"
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "character",
					})
				}
				if len(comps) > 0 {
					break
				}
			}
		}
		if len(comps) == 0 {
			continue
		}

		displayName := strings.TrimSpace(m.Name)
		if displayName == "" {
			displayName = officialID
		}
		released := normalizeMistralISODate(m.ReleasedAt)
		if released == "" {
			released = extractMistralReleaseDate(officialID)
		}
		seen[officialID] = true
		models = append(models, collectors.ExtractedModel{
			ModelType:   modelType,
			OfficialID:  officialID,
			DisplayName: displayName,
			Currency:    "USD",
			ReleasedAt:  released,
			Components:  comps,
		})
	}
	return models
}

func (p *MistralProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// Primary path: docs.mistral.ai embeds full structured model catalog & pricing in Next.js RSC payloads.
	if rscModels := parseMistralRSCExtracted(body); len(rscModels) > 0 {
		return rscModels, nil
	}

	tables := kit.ExtractMarkdownTables(body)
	tables = append(tables, kit.ExtractHTMLTables(body)...)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		apiCol := -1
		priceCol := -1
		inputCol := -1
		cacheCol := -1
		outputCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "api name") || strings.Contains(hl, "endpoint"):
				apiCol = idx
			case modelCol == -1 && strings.Contains(hl, "model"):
				modelCol = idx
			case strings.Contains(hl, "cached") || strings.Contains(hl, "cache"):
				cacheCol = idx
			case strings.Contains(hl, "input"):
				if inputCol == -1 {
					inputCol = idx
				}
			case strings.Contains(hl, "output"):
				if outputCol == -1 {
					outputCol = idx
				}
			case hl == "price" || hl == "pricing":
				priceCol = idx
			}
		}

		// Format A: 3-column official Markdown table (Model | API name | Price)
		if apiCol >= 0 && priceCol >= 0 {
			for _, row := range table[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= apiCol || len(row) <= priceCol {
					continue
				}
				rawAPI := kit.CleanTableCell(row[apiCol])
				if rawAPI == "" || strings.EqualFold(rawAPI, "API name") || rawAPI == "-" {
					continue
				}
				fields := strings.Fields(rawAPI)
				if len(fields) == 0 {
					continue
				}
				officialID := strings.TrimSpace(strings.Trim(fields[0], ",;"))
				if !kit.IsValidModelID(officialID) || seen[officialID] {
					continue
				}

				displayName := officialID
				if modelCol >= 0 && modelCol < len(row) {
					if dn := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(kit.CleanTableCell(row[modelCol]), "↗", ""), "→", "")); dn != "" {
						displayName = dn
					}
				}

				priceText := kit.CleanTableCell(row[priceCol])
				lowerPrice := strings.ToLower(priceText)
				if strings.Contains(lowerPrice, "/1000 pages") {
					continue
				}
				if strings.Contains(lowerPrice, "/m chars") || strings.Contains(lowerPrice, "/min") {
					if amt, ok := kit.ExtractPriceAmount(strings.ReplaceAll(priceText, "$ ", "$")); ok {
						u, uSize, mt := "minute", "1", "asr"
						if strings.Contains(lowerPrice, "/m chars") {
							u, uSize, mt = "character", "1000000", "tts"
						}
						seen[officialID] = true
						models = append(models, collectors.ExtractedModel{
							ModelType:   mt,
							OfficialID:  officialID,
							DisplayName: displayName,
							Currency:    "USD",
							ReleasedAt:  extractMistralReleaseDate(officialID),
							Components: []collectors.ExtractedComponent{{
								Dimension: "input",
								Amount:    amt,
								UnitSize:  uSize,
								Unit:      u,
							}},
						})
					}
					continue
				}

				// Strip "Cached input $X /M Tokens" before matching plain "Input $Y /M Tokens"
				var comps []collectors.ExtractedComponent
				cachedMatch := reMistralCachedIn.FindStringSubmatch(priceText)
				strippedForInput := reMistralCachedIn.ReplaceAllString(priceText, " ")
				inMatch := reMistralAnyIn.FindStringSubmatch(strippedForInput)
				outMatch := reMistralOut.FindStringSubmatch(priceText)

				if inMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    inMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if cachedMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    cachedMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if outMatch != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    outMatch[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
				if len(comps) == 0 {
					if singleMatch := reMistralSingle.FindStringSubmatch(priceText); singleMatch != nil {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    singleMatch[1],
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}

				if len(comps) > 0 {
					seen[officialID] = true
					models = append(models, collectors.ExtractedModel{
						OfficialID:  officialID,
						DisplayName: displayName,
						Currency:    "USD",
						ReleasedAt:  extractMistralReleaseDate(officialID),
						Components:  comps,
					})
				}
			}
			continue
		}

		// Format B: Multi-column table (Model | Input | Cached | Output)
		if modelCol == -1 || (inputCol == -1 && outputCol == -1) {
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
			rawModel = strings.ReplaceAll(rawModel, "↗", "")
			rawModel = strings.ReplaceAll(rawModel, "→", "")
			rawModel = strings.TrimSpace(rawModel)
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}

			officialID := ""
			if apiCol >= 0 && apiCol < len(row) {
				if fields := strings.Fields(kit.CleanTableCell(row[apiCol])); len(fields) > 0 {
					officialID = fields[0]
				}
			}
			if officialID == "" {
				officialID = strings.Join(strings.Fields(strings.ToLower(rawModel)), "-")
			}
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				inCell := strings.ToLower(row[inputCol])
				if !strings.Contains(inCell, "/1000 pages") && !strings.Contains(inCell, "/m chars") && !strings.Contains(inCell, "/min") {
					if amt, ok := kit.ExtractPriceAmount(strings.ReplaceAll(row[inputCol], "$ ", "$")); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(strings.ReplaceAll(row[cacheCol], "$ ", "$")); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				outCell := strings.ToLower(row[outputCol])
				if !strings.Contains(outCell, "/1000 pages") && !strings.Contains(outCell, "/m chars") && !strings.Contains(outCell, "/min") {
					if amt, ok := kit.ExtractPriceAmount(strings.ReplaceAll(row[outputCol], "$ ", "$")); ok {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: rawModel,
					Currency:    "USD",
					ReleasedAt:  extractMistralReleaseDate(officialID),
					Components:  comps,
				})
			}
		}
	}

	if len(models) == 0 {
		return nil, fmt.Errorf("[%s] no token pricing rows parsed", p.ID())
	}
	return models, nil
}

var (
	reMistralYYMM      = regexp.MustCompile(`-(2[2-9])(0[1-9]|1[0-2])(?:$|-|:)`)
	reMistralSlugYM    = regexp.MustCompile(`/models/([a-z0-9-]+)-(2[2-9])-(0[1-9]|1[0-2])\)`)
	reMistralRowBacktk = regexp.MustCompile("`([a-zA-Z0-9][a-zA-Z0-9._-]+)`")
)

func extractMistralReleaseDate(apiID string) string {
	out := kit.ExtractDateFromModelID(apiID)
	if m := reMistralYYMM.FindStringSubmatch(strings.ToLower(apiID)); m != nil {
		out = kit.MergeReleaseDate(out, "20"+m[1]+"-"+m[2])
	}
	return out
}

func (p *MistralProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.mistral.ai/inference/pricing"}
}

func (p *MistralProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}

	// Primary path: Next.js RSC embedded model metadata on docs.mistral.ai/inference/pricing or /models.
	for _, m := range ParseMistralRSCModels(body) {
		norm := normalizeMistralISODate(m.ReleasedAt)
		for _, rawID := range m.ModelIDs {
			apiID := strings.ToLower(strings.TrimSpace(rawID))
			if !kit.IsValidModelID(apiID) {
				continue
			}
			dt := norm
			if dt == "" {
				dt = extractMistralReleaseDate(apiID)
			}
			if dt != "" {
				out[apiID] = kit.MergeReleaseDate(out[apiID], dt)
			}
		}
	}

	for _, table := range kit.ExtractMarkdownTables(body) {
		if len(table) < 2 {
			continue
		}
		apiCol, summaryCol := -1, -1
		for idx, h := range table[0] {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if strings.Contains(hl, "api name") {
				apiCol = idx
			} else if strings.Contains(hl, "summary") || strings.Contains(hl, "description") {
				summaryCol = idx
			}
		}
		if apiCol < 0 {
			continue
		}
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= apiCol {
				continue
			}
			rawCell := row[apiCol]
			apiID := ""
			if m := reMistralRowBacktk.FindStringSubmatch(rawCell); m != nil {
				apiID = strings.ToLower(strings.TrimSpace(m[1]))
			} else {
				apiID = strings.ToLower(kit.CleanTableCell(rawCell))
			}
			if !kit.IsValidModelID(apiID) {
				continue
			}
			if d := extractMistralReleaseDate(apiID); d != "" {
				out[apiID] = kit.MergeReleaseDate(out[apiID], d)
			}
			if m := reMistralSlugYM.FindStringSubmatch(strings.Join(row, " ")); m != nil {
				out[apiID] = kit.MergeReleaseDate(out[apiID], "20"+m[2]+"-"+m[3])
			}
			if summaryCol >= 0 && summaryCol < len(row) {
				if norm := kit.NormalizeReleaseDate(kit.CleanTableCell(row[summaryCol])); norm != "" {
					out[apiID] = kit.MergeReleaseDate(out[apiID], norm)
				}
			}
		}
	}
	return out, nil
}
