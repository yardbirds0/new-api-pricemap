package providers

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type BaichuanProvider struct{}

func init() {
	collectors.Register(&BaichuanProvider{})
}

func (p *BaichuanProvider) ID() string   { return "baichuan" }
func (p *BaichuanProvider) Name() string { return "百川智能 / Baichuan" }

func (p *BaichuanProvider) DefaultURLs() []string {
	return []string{
		"https://platform.baichuan-ai.com/prices",
		"https://platform.baichuan-ai.com/_next/static/chunks/pages/prices-f18e810b14b65a1e.js",
	}
}

func (p *BaichuanProvider) AllowedHosts() []string {
	return []string{"platform.baichuan-ai.com", "api.baichuan-ai.com"}
}

var (
	reBaichuanModelID = regexp.MustCompile(`\b(Baichuan[0-9a-zA-Z\-_]+)\b`)
	reBaichuanIn      = regexp.MustCompile(`输入[：:\s]*([0-9]+(?:\.[0-9]+)?)\s*元\s*/\s*千\s*tokens`)
	reBaichuanOut     = regexp.MustCompile(`输出[：:\s]*([0-9]+(?:\.[0-9]+)?)\s*元\s*/\s*千\s*tokens`)
	reBaichuanOffpeak = regexp.MustCompile(`00:00\s*[-~～–—至到]\s*0?8:00[^0-9元]{0,25}?([0-9]+(?:\.[0-9]+)?)\s*元\s*/\s*千\s*tokens`)
	reBaichuanPeak    = regexp.MustCompile(`0?8:00\s*[-~～–—至到]\s*(?:24:00|23:59|00:00)[^0-9元]{0,25}?([0-9]+(?:\.[0-9]+)?)\s*元\s*/\s*千\s*tokens`)
	reBaichuanSingle  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*元\s*/\s*千\s*tokens`)
)

func parseBaichuanPriceText(id, text string) ([]collectors.ExtractedComponent, map[string]any) {
	inM := reBaichuanIn.FindStringSubmatch(text)
	outM := reBaichuanOut.FindStringSubmatch(text)
	if inM != nil && outM != nil {
		return []collectors.ExtractedComponent{
			{Dimension: "input", Amount: inM[1], UnitSize: "1000", Unit: "token"},
			{Dimension: "output", Amount: outM[1], UnitSize: "1000", Unit: "token"},
		}, nil
	}

	offM := reBaichuanOffpeak.FindStringSubmatch(text)
	peakM := reBaichuanPeak.FindStringSubmatch(text)
	if offM != nil && peakM != nil {
		comps := []collectors.ExtractedComponent{
			{Dimension: "input", Amount: peakM[1], UnitSize: "1000", Unit: "token"},
			{Dimension: "input_offpeak", Amount: offM[1], UnitSize: "1000", Unit: "token"},
			{Dimension: "output", Amount: peakM[1], UnitSize: "1000", Unit: "token"},
			{Dimension: "output_offpeak", Amount: offM[1], UnitSize: "1000", Unit: "token"},
		}
		peakWins := kit.ParseTimeWindowsFromText(peakM[0])
		if len(peakWins) == 0 {
			if offWins := kit.ParseTimeWindowsFromText(offM[0]); len(offWins) > 0 {
				peakWins = kit.ComplementDailyWindows(offWins)
			}
		}
		if len(peakWins) == 0 {
			for _, w := range kit.ParseTimeWindowsFromText(text) {
				if w.Start != "00:00" {
					peakWins = append(peakWins, w)
				}
			}
		}
		var sched map[string]any
		if len(peakWins) > 0 {
			sched = kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
				Timezone:          "Asia/Shanghai",
				PeakDayMode:       "everyday",
				PeakWindows:       peakWins,
				DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(comps),
				SourceNote:        kit.CleanTableCell(offM[0] + "；" + peakM[0]),
			})
		}
		return comps, sched
	}

	singleM := reBaichuanSingle.FindStringSubmatch(text)
	if singleM != nil {
		amt := singleM[1]
		if strings.Contains(strings.ToLower(id), "embedding") {
			return []collectors.ExtractedComponent{
				{Dimension: "input", Amount: amt, UnitSize: "1000", Unit: "token"},
			}, nil
		}
		return []collectors.ExtractedComponent{
			{Dimension: "input", Amount: amt, UnitSize: "1000", Unit: "token"},
			{Dimension: "output", Amount: amt, UnitSize: "1000", Unit: "token"},
		}, nil
	}
	return nil, nil
}

func (p *BaichuanProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	// 1. Prefer structured HTML tables first so full price cells (input + output or peak + off-peak) stay intact
	tables := kit.ExtractHTMLTables(body)
	for _, t := range tables {
		if len(t) < 2 {
			continue
		}
		header := t[0]
		modelCol, priceCol := -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			if modelCol == -1 && (strings.Contains(hl, "模型") || strings.Contains(hl, "model")) {
				modelCol = idx
			}
			if priceCol == -1 && (strings.Contains(hl, "价格") || strings.Contains(hl, "单价") || strings.Contains(hl, "计费") || strings.Contains(hl, "price")) {
				priceCol = idx
			}
		}
		if modelCol >= 0 && priceCol >= 0 {
			for _, row := range t[1:] {
				if kit.IsSeparatorRow(row) || len(row) <= modelCol || len(row) <= priceCol {
					continue
				}
				rawID := kit.CleanTableCell(row[modelCol])
				m := reBaichuanModelID.FindStringSubmatch(rawID)
				if m == nil {
					continue
				}
				id := m[1]
				if seen[id] {
					continue
				}
				if comps, sched := parseBaichuanPriceText(id, row[priceCol]); len(comps) > 0 {
					seen[id] = true
					models = append(models, collectors.ExtractedModel{
						OfficialID:  id,
						DisplayName: id,
						Currency:    "CNY",
						Schedule:    sched,
						Components:  comps,
					})
				}
			}
		}
	}
	if len(models) > 0 {
		return models, nil
	}

	// 2. Fallback to Next.js JS chunk / text segments bounded between Baichuan model IDs
	locs := reBaichuanModelID.FindAllStringSubmatchIndex(body, -1)
	for i, loc := range locs {
		id := body[loc[2]:loc[3]]
		if seen[id] {
			continue
		}
		end := loc[1] + 260
		if i+1 < len(locs) && locs[i+1][0] < end {
			end = locs[i+1][0]
		}
		if end > len(body) {
			end = len(body)
		}
		for end > loc[1] && end < len(body) && !utf8.RuneStart(body[end]) {
			end--
		}
		snippet := kit.CleanTableCell(body[loc[1]:end])
		if comps, sched := parseBaichuanPriceText(id, snippet); len(comps) > 0 {
			seen[id] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: id,
				Currency:    "CNY",
				Schedule:    sched,
				Components:  comps,
			})
		}
	}
	if len(models) > 0 {
		return models, nil
	}

	return nil, collectors.FormatError(p.ID(), fmt.Sprintf("no Baichuan models found in %s", url))
}
