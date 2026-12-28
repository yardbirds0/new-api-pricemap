package providers

import (
	"regexp"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type FishAudioProvider struct{}

func init() {
	collectors.Register(&FishAudioProvider{})
}

func (p *FishAudioProvider) ID() string   { return "fish-audio" }
func (p *FishAudioProvider) Name() string { return "Fish Audio" }

func (p *FishAudioProvider) DefaultURLs() []string {
	return []string{"https://docs.fish.audio/developer-guide/models-pricing/pricing-and-rate-limits.md"}
}

func (p *FishAudioProvider) AllowedHosts() []string {
	return []string{"docs.fish.audio", "fish.audio"}
}

var (
	reFishModelID   = regexp.MustCompile(`^([a-z0-9][a-z0-9._-]+)`)
	reFishThroughDt = regexp.MustCompile(`(?i)through\s+([A-Za-z]+\s+\d{1,2},\s+202\d)`)
)

func (p *FishAudioProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	section := ""
	var tableLines []string
	todayUTC := time.Now().UTC().Format("2006-01-02")

	flushTable := func() {
		if len(tableLines) < 3 {
			tableLines = nil
			return
		}
		tables := kit.ExtractMarkdownTables(strings.Join(tableLines, "\n"))
		tableLines = nil
		if section != "tts" && section != "asr" {
			return
		}
		for _, t := range tables {
			if len(t) < 2 {
				continue
			}
			header := t[0]
			if len(header) < 2 || !strings.Contains(strings.ToLower(kit.CleanTableCell(header[0])), "model") {
				continue
			}

			activePriceCol := 1
			standardPriceCol := -1
			promoUntil := ""
			if len(header) >= 3 {
				h1 := kit.CleanTableCell(header[1])
				if m := reFishThroughDt.FindStringSubmatch(h1); m != nil {
					if cutoff := kit.NormalizeReleaseDate(m[1]); cutoff != "" {
						promoUntil = cutoff
						if todayUTC > cutoff {
							activePriceCol = 2
						} else {
							activePriceCol = 1
							standardPriceCol = 2
						}
					}
				}
			}

			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= activePriceCol {
					continue
				}
				rawModel := kit.CleanTableCell(row[0])
				lowerRaw := strings.ToLower(rawModel)
				if strings.Contains(lowerRaw, "add-on") || strings.Contains(lowerRaw, "diarization") {
					continue
				}
				mID := reFishModelID.FindStringSubmatch(lowerRaw)
				if mID == nil {
					continue
				}
				officialID := strings.TrimSpace(mID[1])
				if !kit.IsValidModelID(officialID) || seen[officialID] || strings.HasSuffix(officialID, "-free") {
					continue
				}

				priceCell := strings.ReplaceAll(kit.CleanTableCell(row[activePriceCol]), `\$`, "$")
				isLegacy := strings.Contains(lowerRaw, "deprecated") || strings.Contains(lowerRaw, "retiring") ||
					strings.Contains(strings.ToLower(priceCell), "retired")
				if strings.Contains(strings.ToLower(priceCell), "retired") && activePriceCol == 2 && len(row) > 1 {
					priceCell = strings.ReplaceAll(kit.CleanTableCell(row[1]), `\$`, "$")
				}
				amt, okAmt := kit.ExtractAnyPriceAmount(priceCell)
				if !okAmt {
					continue
				}

				lc := strings.ToLower(priceCell)
				var unit, unitSize string
				switch {
				case strings.Contains(lc, "utf-8 byte"):
					unit, unitSize = "utf8_byte", "1000000"
				case strings.Contains(lc, "hour"):
					unit, unitSize = "hour", "1"
				case strings.Contains(lc, "minute") || strings.Contains(lc, "/ min"):
					unit, unitSize = "minute", "1"
				default:
					continue
				}

				var ext map[string]any
				if standardPriceCol >= 0 && standardPriceCol < len(row) {
					stdCell := strings.ReplaceAll(kit.CleanTableCell(row[standardPriceCol]), `\$`, "$")
					if strings.Contains(strings.ToLower(stdCell), "retired") {
						isLegacy = true
					} else if stdAmt, okStd := kit.ExtractAnyPriceAmount(stdCell); okStd && stdAmt != amt {
						ext = map[string]any{
							"standard_rate": stdCell,
						}
						if promoUntil != "" {
							ext["launch_price_until"] = promoUntil
						}
					}
				}

				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					ModelType:       section,
					OfficialID:      officialID,
					DisplayName:     officialID,
					Currency:        "USD",
					Legacy:          isLegacy,
					ExtendedPricing: ext,
					Components: []collectors.ExtractedComponent{{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  unitSize,
						Unit:      unit,
					}},
				})
			}
		}
	}

	for _, rawLine := range strings.Split(body, "\n") {
		tr := strings.TrimSpace(rawLine)
		if strings.HasPrefix(tr, "### ") {
			flushTable()
			hl := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(tr, "### ")))
			switch {
			case strings.Contains(hl, "text-to-speech"):
				section = "tts"
			case strings.Contains(hl, "automatic speech recognition") || strings.Contains(hl, "speech-to-text"):
				section = "asr"
			default:
				section = ""
			}
			continue
		}
		if strings.HasPrefix(tr, "|") {
			tableLines = append(tableLines, tr)
		} else if len(tableLines) > 0 {
			flushTable()
		}
	}
	flushTable()

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Fish Audio TTS/ASR models extracted from pricing page")
	}
	return models, nil
}
