package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type CohereProvider struct{}

func init() {
	collectors.Register(&CohereProvider{})
}

func (p *CohereProvider) ID() string   { return "cohere" }
func (p *CohereProvider) Name() string { return "Cohere" }

func (p *CohereProvider) DefaultURLs() []string {
	return []string{"https://cohere.com/pricing"}
}

func (p *CohereProvider) AllowedHosts() []string {
	return []string{"cohere.com", "www.cohere.com", "docs.cohere.com", "api.cohere.ai", "api.cohere.com"}
}

var (
	reCohereModel = regexp.MustCompile(`(?i)\b(Command(?:\s+A(?:\s+[A-Za-z0-9.\-]+)?|\s+R\+(?:\s+\d{2}-\d{4})?|\s+R7B(?:\s+\d{2}-\d{4})?|\s+R(?:\s+\d{2}-\d{4})?|\-light|\s+Light)?|Aya\s+Expanse(?:\s+models\s*\(8B\s+and\s+32B\))?)\s+(?:on\s+the\s+API\s+)?(?:pricing\s+is|(?:is|are)\s+charged\s+at|is)\s+\$([0-9.]+)\s*/\s*1M\s*tokens\s+for\s+input\s+and\s+\$([0-9.]+)\s*/\s*1M\s*tokens\s+for\s+output`)
	reCohereEmbed = regexp.MustCompile(`(?i)\b(Embed\s+[0-9a-zA-Z.\-]+)\s+(?:pricing\s+is|is\s+charged\s+at|is)\s+\$([0-9.]+)\s*/\s*1M\s*(?:text\s*)?tokens`)
)

func (p *CohereProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	addModel := func(id, disp, inAmt, outAmt string) {
		if id == "" || seen[id] {
			return
		}
		comps := []collectors.ExtractedComponent{
			{Dimension: "input", Amount: inAmt, UnitSize: "1000000", Unit: "token"},
		}
		if outAmt != "" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output", Amount: outAmt, UnitSize: "1000000", Unit: "token",
			})
		}
		seen[id] = true
		models = append(models, collectors.ExtractedModel{
			OfficialID:  id,
			DisplayName: disp,
			Currency:    "USD",
			Components:  comps,
		})
	}

	// 1. Match inline pricing descriptions from readable text
	for _, m := range reCohereModel.FindAllStringSubmatch(cleanText, -1) {
		rawName := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[1]), " pricing"))
		if rawName == "" {
			continue
		}
		inAmt := m[2]
		outAmt := m[3]
		if strings.Contains(strings.ToLower(rawName), "aya expanse") {
			addModel("c4ai-aya-expanse-8b", "Aya Expanse 8B", inAmt, outAmt)
			addModel("c4ai-aya-expanse-32b", "Aya Expanse 32B", inAmt, outAmt)
			continue
		}
		modelID := strings.ToLower(rawName)
		modelID = strings.ReplaceAll(modelID, "+", "-plus")
		modelID = strings.Join(strings.Fields(modelID), "-")
		addModel(modelID, rawName, inAmt, outAmt)
	}

	for _, m := range reCohereEmbed.FindAllStringSubmatch(cleanText, -1) {
		rawName := strings.TrimSpace(m[1])
		id := strings.Join(strings.Fields(strings.ToLower(rawName)), "-")
		if id == "embed-4" {
			id = "embed-v4.0"
		}
		addModel(id, rawName, m[2], "")
	}

	if len(models) > 0 {
		return models, nil
	}

	// 2. Fallback to HTML/Markdown tables
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}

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

		if modelCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range t[1:] {
			if modelCol >= len(row) {
				continue
			}
			modelID := kit.CleanTableCell(row[modelCol])
			if modelID == "" || seen[modelID] {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inCol != -1 && inCol < len(row) {
				if amt, _ := kit.ExtractPriceAmount(row[inCol]); amt != "" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol != -1 && outCol < len(row) {
				if amt, _ := kit.ExtractPriceAmount(row[outCol]); amt != "" {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[modelID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  modelID,
					DisplayName: modelID,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}

var reCohereSlugDate = regexp.MustCompile(`(202\d-\d{2}-\d{2})[^"'<>]{0,40}?\b(command-[a-z0-9-]+|embed-[a-z0-9.-]+|rerank-[a-z0-9.-]+)\b`)

func (p *CohereProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.cohere.com/changelog"}
}

func (p *CohereProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	for _, m := range reCohereSlugDate.FindAllStringSubmatch(body, -1) {
		id := strings.ToLower(strings.TrimSpace(m[2]))
		if kit.IsValidModelID(id) {
			out[id] = kit.MergeReleaseDate(out[id], m[1])
		}
	}
	return out, nil
}
