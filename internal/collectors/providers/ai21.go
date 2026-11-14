package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
)

type AI21Provider struct{}

func init() {
	collectors.Register(&AI21Provider{})
}

func (p *AI21Provider) ID() string   { return "ai21" }
func (p *AI21Provider) Name() string { return "AI21 Labs" }

func (p *AI21Provider) DefaultURLs() []string {
	return []string{
		"https://www.ai21.com/pricing/",
	}
}

func (p *AI21Provider) AllowedHosts() []string {
	return []string{"www.ai21.com", "docs.ai21.com", "api.ai21.com", "ai21.com"}
}

var (
	reAI21Card = regexp.MustCompile(`(?i)<h3[^>]*>\s*(Jamba\s+[A-Za-z0-9.\-]+)\s*</h3>[\s\S]{0,350}?\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*(?:input|prompt)\s*tokens[\s\S]{0,120}?\$([0-9]+(?:\.[0-9]+)?)\s*/\s*1M\s*(?:output|completion)\s*tokens`)
)

func (p *AI21Provider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	matches := reAI21Card.FindAllStringSubmatch(body, -1)
	for _, m := range matches {
		dispName := strings.TrimSpace(m[1])
		modelID := strings.Join(strings.Fields(strings.ToLower(dispName)), "-")
		if modelID == "" || seen[modelID] {
			continue
		}

		inAmt := m[2]
		outAmt := m[3]

		seen[modelID] = true
		models = append(models, collectors.ExtractedModel{
			OfficialID:  modelID,
			DisplayName: dispName,
			Currency:    "USD",
			Components: []collectors.ExtractedComponent{
				{
					Dimension: "input",
					Amount:    inAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
				{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				},
			},
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Jamba pricing cards found on page")
	}

	return models, nil
}
