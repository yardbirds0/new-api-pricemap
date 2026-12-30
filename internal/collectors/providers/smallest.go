package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// SmallestProvider extracts Smallest.ai Pulse (STT) and Lightning (TTS) Pay-as-you-go
// API pricing from smallest.ai/pricing HTML tables.
type SmallestProvider struct{}

func init() {
	collectors.Register(&SmallestProvider{})
}

func (p *SmallestProvider) ID() string   { return "smallest" }
func (p *SmallestProvider) Name() string { return "Smallest.ai" }

func (p *SmallestProvider) DefaultURLs() []string {
	return []string{"https://smallest.ai/pricing"}
}

func (p *SmallestProvider) AllowedHosts() []string {
	return []string{"smallest.ai", "www.smallest.ai"}
}

var reSmallestPrice = regexp.MustCompile(`\$\s*([0-9]+(?:\.[0-9]+)?)`)

func (p *SmallestProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 3 {
			continue
		}
		header := table[0]
		paygCol := -1
		for idx, h := range header {
			if strings.Contains(strings.ToLower(kit.CleanTableCell(h)), "pay as you go") {
				paygCol = idx
				break
			}
		}
		if paygCol < 0 {
			continue
		}

		section := ""
		for _, row := range table[1:] {
			if len(row) == 0 {
				continue
			}
			label := strings.TrimSpace(kit.CleanTableCell(row[0]))
			low := strings.ToLower(label)
			if low == "speech to text" {
				section = "asr"
				continue
			}
			if low == "text to speech" {
				section = "tts"
				continue
			}
			if strings.Contains(low, "small language model") {
				section = ""
				continue
			}
			if section == "" || len(row) <= paygCol {
				continue
			}

			cell := kit.CleanTableCell(row[paygCol])
			pm := reSmallestPrice.FindStringSubmatch(cell)
			if pm == nil {
				continue
			}
			lc := strings.ToLower(cell)
			var unit, unitSize string
			switch {
			case strings.Contains(lc, "/minute") || strings.Contains(lc, "/ minute"):
				unit, unitSize = "minute", "1"
			case strings.Contains(lc, "/hour") || strings.Contains(lc, "/ hour"):
				unit, unitSize = "hour", "1"
			case strings.Contains(lc, "10 k char") || strings.Contains(lc, "10k char"):
				unit, unitSize = "character", "10000"
			case strings.Contains(lc, "1 k char") || strings.Contains(lc, "1k char"):
				unit, unitSize = "character", "1000"
			case strings.Contains(lc, "1 m char") || strings.Contains(lc, "1m char"):
				unit, unitSize = "character", "1000000"
			default:
				continue
			}

			var officialID string
			switch {
			case section == "asr" && strings.Contains(low, "pulse") && strings.Contains(low, "pre-recorded"):
				officialID = "pulse"
			case section == "asr" && strings.Contains(low, "pulse") && strings.Contains(low, "realtime"):
				officialID = "pulse-realtime"
			default:
				clean := strings.ReplaceAll(low, "(", " ")
				clean = strings.ReplaceAll(clean, ")", " ")
				officialID = strings.Join(strings.Fields(clean), "-")
			}
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}
			seen[officialID] = true
			models = append(models, collectors.ExtractedModel{
				ModelType:   section,
				OfficialID:  officialID,
				DisplayName: label,
				Currency:    "USD",
				Components: []collectors.ExtractedComponent{{
					Dimension: "input",
					Amount:    pm[1],
					UnitSize:  unitSize,
					Unit:      unit,
				}},
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Smallest.ai speech models extracted")
	}
	return models, nil
}
