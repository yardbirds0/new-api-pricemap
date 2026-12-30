package providers

import (
	"math/big"
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// GradiumProvider extracts Gradium TTS & STT rates from gradium.ai/pricing by parsing
// the credit plan table (e.g., S $33/mo for 1M credits) and credit conversion rules.
type GradiumProvider struct{}

func init() {
	collectors.Register(&GradiumProvider{})
}

func (p *GradiumProvider) ID() string   { return "gradium" }
func (p *GradiumProvider) Name() string { return "Gradium" }

func (p *GradiumProvider) DefaultURLs() []string {
	return []string{"https://gradium.ai/pricing"}
}

func (p *GradiumProvider) AllowedHosts() []string {
	return []string{"gradium.ai", "www.gradium.ai", "docs.gradium.ai"}
}

var (
	reGradiumPrice   = regexp.MustCompile(`\$([0-9]+(?:\.[0-9]+)?)\s*/\s*month`)
	reGradiumCredits = regexp.MustCompile(`(?i)^([0-9]+(?:\.[0-9]+)?)\s*([kKmM])$`)
	reGradiumTTSRate = regexp.MustCompile(`(?i)Text-to-Speech\s*:\s*([0-9]+(?:\.[0-9]+)?)\s*credits?\s*/\s*character`)
	reGradiumSTTRate = regexp.MustCompile(`(?i)Speech-to-Text\s*:\s*([0-9]+(?:\.[0-9]+)?)\s*credits?\s*/\s*second`)
)

func (p *GradiumProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	var basePer1M *big.Rat
	ext := map[string]any{}

	for _, table := range tables {
		if len(table) < 3 {
			continue
		}
		header := table[0]
		var creditRow []string
		for _, row := range table[1:] {
			if len(row) >= 2 && strings.EqualFold(strings.TrimSpace(kit.CleanTableCell(row[0])), "Credits") {
				creditRow = row
				break
			}
		}
		if len(creditRow) == 0 {
			continue
		}
		for col := 1; col < len(header) && col < len(creditRow); col++ {
			h := kit.CleanTableCell(header[col])
			pm := reGradiumPrice.FindStringSubmatch(h)
			cm := reGradiumCredits.FindStringSubmatch(strings.TrimSpace(kit.CleanTableCell(creditRow[col])))
			if pm == nil || cm == nil {
				continue
			}
			pRat, ok1 := new(big.Rat).SetString(pm[1])
			cRat, ok2 := new(big.Rat).SetString(cm[1])
			if !ok1 || !ok2 || pRat.Sign() <= 0 || cRat.Sign() <= 0 {
				continue
			}
			switch strings.ToUpper(cm[2]) {
			case "K":
				cRat.Mul(cRat, big.NewRat(1_000, 1))
			case "M":
				cRat.Mul(cRat, big.NewRat(1_000_000, 1))
			}
			per1M := new(big.Rat).Quo(new(big.Rat).Mul(pRat, big.NewRat(1_000_000, 1)), cRat)
			tierName := strings.TrimSpace(strings.Fields(h)[0])
			ext[strings.ToLower(tierName)+"_per_1m_credits_usd"] = formatCartesiaRat(per1M, 2)
			// Prefer S plan (1M credits/mo = $33/1M) as standard developer rate, else first positive paid plan.
			if strings.EqualFold(tierName, "S") || basePer1M == nil {
				basePer1M = per1M
				ext["pricing_basis"] = tierName + " plan ($" + pm[1] + "/mo)"
			}
		}
		if basePer1M != nil {
			break
		}
	}

	if basePer1M == nil {
		return nil, collectors.FormatError(p.ID(), "no Gradium credit plan rates found")
	}

	cleanText := kit.CleanTableCell(kit.ReadableText(body))
	ttsCredsPerChar := big.NewRat(1, 1)
	if m := reGradiumTTSRate.FindStringSubmatch(cleanText); len(m) == 2 {
		if r, ok := new(big.Rat).SetString(m[1]); ok && r.Sign() > 0 {
			ttsCredsPerChar = r
		}
	}
	sttCredsPerSec := big.NewRat(2, 1)
	if m := reGradiumSTTRate.FindStringSubmatch(cleanText); len(m) == 2 {
		if r, ok := new(big.Rat).SetString(m[1]); ok && r.Sign() > 0 {
			sttCredsPerSec = r
		}
	}

	ttsPer1M := new(big.Rat).Mul(basePer1M, ttsCredsPerChar)
	sttPerHour := new(big.Rat).Mul(basePer1M, new(big.Rat).Quo(new(big.Rat).Mul(sttCredsPerSec, big.NewRat(3600, 1)), big.NewRat(1_000_000, 1)))

	models := []collectors.ExtractedModel{
		{
			ModelType:       "tts",
			OfficialID:      "gradium-tts",
			DisplayName:     "Gradium TTS",
			Currency:        "USD",
			ExtendedPricing: ext,
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    formatCartesiaRat(ttsPer1M, 2),
				UnitSize:  "1000000",
				Unit:      "character",
			}},
		},
		{
			ModelType:       "asr",
			OfficialID:      "gradium-stt",
			DisplayName:     "Gradium STT",
			Currency:        "USD",
			ExtendedPricing: ext,
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    formatCartesiaRat(sttPerHour, 4),
				UnitSize:  "1",
				Unit:      "hour",
			}},
		},
	}
	return models, nil
}
