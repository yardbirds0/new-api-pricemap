package providers

import (
	"math/big"
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// CartesiaProvider extracts Cartesia Sonic (TTS) and Ink (STT) official API pricing
// from Cartesia's public Markdown pricing page, computing exact per-1M-character and
// per-hour USD rates from the published plan credit prices and credit consumption rules.
type CartesiaProvider struct{}

func init() {
	collectors.Register(&CartesiaProvider{})
}

func (p *CartesiaProvider) ID() string   { return "cartesia" }
func (p *CartesiaProvider) Name() string { return "Cartesia" }

func (p *CartesiaProvider) DefaultURLs() []string {
	return []string{"https://www.cartesia.ai/pricing"}
}

func (p *CartesiaProvider) AllowedHosts() []string {
	return []string{"www.cartesia.ai", "cartesia.ai", "docs.cartesia.ai"}
}

var (
	reCartesiaPlanLine    = regexp.MustCompile(`(?mi)^\s*-\s*\*\*([A-Za-z]+)\*\*\s*\(\$([0-9]+(?:\.[0-9]+)?)/mo\):\s*([0-9]+(?:\.[0-9]+)?)\s*([KkMm])\s*credits`)
	reCartesiaOverageLine = regexp.MustCompile(`(?mi)^\s*-\s*\*\*([A-Za-z]+):\*\*\s*\$([0-9]+(?:\.[0-9]+)?)\s*per\s*1M\s*credits`)
	reCartesiaTTSCredits  = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*character\s+costs?\s*(\d+(?:\.\d+)?)\s*credit`)
	reCartesiaSTTCredits  = regexp.MustCompile(`(?i)(?:one\s+second|1\s+second)\s+of\s+audio[^.\n]*?(\d+(?:\.\d+)?)\s*credits\s+for\s+STT|(\d+(?:\.\d+)?)\s*credits\s+per\s+second\s+of\s+audio`)
	reCartesiaModelHeading = regexp.MustCompile(`(?i)^((?:Sonic|Ink)[A-Za-z0-9._ -]*)$`)
)

func formatCartesiaRat(r *big.Rat, decimals int) string {
	s := r.FloatString(decimals)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return "0"
	}
	return s
}

func (p *CartesiaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// Parse plan USD per 1M credits (e.g., Pro $5 / 100K = $50/1M, Startup $49 / 1.25M = $39.2/1M, Scale $299 / 8M = $37.375/1M).
	planPer1M := map[string]*big.Rat{}
	for _, m := range reCartesiaPlanLine.FindAllStringSubmatch(body, -1) {
		tier := strings.ToLower(strings.TrimSpace(m[1]))
		priceRat, ok1 := new(big.Rat).SetString(m[2])
		credRat, ok2 := new(big.Rat).SetString(m[3])
		if !ok1 || !ok2 || priceRat.Sign() <= 0 || credRat.Sign() <= 0 {
			continue
		}
		switch strings.ToUpper(m[4]) {
		case "K":
			credRat.Mul(credRat, big.NewRat(1_000, 1))
		case "M":
			credRat.Mul(credRat, big.NewRat(1_000_000, 1))
		}
		// USD per 1M credits = price / credits * 1_000_000
		rate := new(big.Rat).Quo(new(big.Rat).Mul(priceRat, big.NewRat(1_000_000, 1)), credRat)
		planPer1M[tier] = rate
	}
	overagePer1M := map[string]*big.Rat{}
	for _, m := range reCartesiaOverageLine.FindAllStringSubmatch(body, -1) {
		tier := strings.ToLower(strings.TrimSpace(m[1]))
		if r, ok := new(big.Rat).SetString(m[2]); ok && r.Sign() > 0 {
			overagePer1M[tier] = r
		}
	}

	// Pick Startup included rate ($39.20/1M credits, standard developer API tier) or fallback to Pro / Scale / overage.
	var basePer1M *big.Rat
	baseTierLabel := ""
	for _, cand := range []struct {
		key   string
		label string
		src   map[string]*big.Rat
	}{
		{"startup", "Startup plan ($49/1.25M credits)", planPer1M},
		{"pro", "Pro plan", planPer1M},
		{"scale", "Scale plan", planPer1M},
		{"startup", "Startup overage", overagePer1M},
		{"scale", "Scale overage", overagePer1M},
	} {
		if r := cand.src[cand.key]; r != nil && r.Sign() > 0 {
			basePer1M = new(big.Rat).Set(r)
			baseTierLabel = cand.label
			break
		}
	}
	if basePer1M == nil {
		return nil, collectors.FormatError(p.ID(), "no Cartesia credit plan rates found")
	}

	// Parse credit conversion rules
	ttsCreditsPerChar := big.NewRat(1, 1)
	if m := reCartesiaTTSCredits.FindStringSubmatch(body); len(m) == 3 {
		if chars, ok1 := new(big.Rat).SetString(m[1]); ok1 && chars.Sign() > 0 {
			if creds, ok2 := new(big.Rat).SetString(m[2]); ok2 && creds.Sign() > 0 {
				ttsCreditsPerChar = new(big.Rat).Quo(creds, chars)
			}
		}
	}
	sttCreditsPerSec := big.NewRat(3, 1)
	if m := reCartesiaSTTCredits.FindStringSubmatch(body); len(m) == 3 {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		if creds, ok := new(big.Rat).SetString(raw); ok && creds.Sign() > 0 {
			sttCreditsPerSec = creds
		}
	}

	// Discover current TTS & STT model headings from ### Text to Speech / ### Speech to Text sections
	ttsModelName := ""
	sttModelName := ""
	section := ""
	for _, line := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(line)
		low := strings.ToLower(tr)
		if strings.HasPrefix(tr, "### ") {
			switch {
			case strings.Contains(low, "text to speech"):
				section = "tts"
			case strings.Contains(low, "speech to text"):
				section = "stt"
			default:
				section = ""
			}
			continue
		}
		if section != "" && tr != "" && !strings.HasPrefix(tr, "|") && !strings.HasPrefix(tr, "-") && !strings.HasPrefix(tr, "#") {
			if m := reCartesiaModelHeading.FindStringSubmatch(tr); m != nil {
				if section == "tts" && ttsModelName == "" {
					ttsModelName = strings.TrimSpace(m[1])
				} else if section == "stt" && sttModelName == "" {
					sttModelName = strings.TrimSpace(m[1])
				}
			}
		}
	}
	if ttsModelName == "" {
		ttsModelName = "Sonic-3"
	}
	if sttModelName == "" {
		sttModelName = "Ink-2"
	}

	extTiers := map[string]any{"pricing_basis": baseTierLabel}
	if r := planPer1M["pro"]; r != nil {
		extTiers["pro_per_1m_credits_usd"] = formatCartesiaRat(r, 2)
	}
	if r := planPer1M["startup"]; r != nil {
		extTiers["startup_per_1m_credits_usd"] = formatCartesiaRat(r, 2)
	}
	if r := planPer1M["scale"]; r != nil {
		extTiers["scale_per_1m_credits_usd"] = formatCartesiaRat(r, 2)
	}

	ttsID := strings.ToLower(strings.Join(strings.Fields(ttsModelName), "-"))
	sttID := strings.ToLower(strings.Join(strings.Fields(sttModelName), "-"))

	// TTS: USD per 1M characters = basePer1M * ttsCreditsPerChar
	ttsRate := new(big.Rat).Mul(basePer1M, ttsCreditsPerChar)
	// STT: USD per hour = (sttCreditsPerSec * 3600 / 1_000_000) * basePer1M
	sttRate := new(big.Rat).Mul(basePer1M, new(big.Rat).Quo(new(big.Rat).Mul(sttCreditsPerSec, big.NewRat(3600, 1)), big.NewRat(1_000_000, 1)))

	var models []collectors.ExtractedModel
	if kit.IsValidModelID(ttsID) {
		models = append(models, collectors.ExtractedModel{
			ModelType:       "tts",
			OfficialID:      ttsID,
			DisplayName:     ttsModelName,
			Currency:        "USD",
			ExtendedPricing: extTiers,
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    formatCartesiaRat(ttsRate, 2),
				UnitSize:  "1000000",
				Unit:      "character",
			}},
		})
	}
	if kit.IsValidModelID(sttID) {
		models = append(models, collectors.ExtractedModel{
			ModelType:       "asr",
			OfficialID:      sttID,
			DisplayName:     sttModelName,
			Currency:        "USD",
			ExtendedPricing: extTiers,
			Components: []collectors.ExtractedComponent{{
				Dimension: "input",
				Amount:    formatCartesiaRat(sttRate, 4),
				UnitSize:  "1",
				Unit:      "hour",
			}},
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Cartesia TTS/STT models extracted")
	}
	return models, nil
}
