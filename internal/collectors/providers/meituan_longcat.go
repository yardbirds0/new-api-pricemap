package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type MeituanLongCatProvider struct{}

func init() {
	collectors.Register(&MeituanLongCatProvider{})
}

func (p *MeituanLongCatProvider) ID() string   { return "meituan-longcat" }
func (p *MeituanLongCatProvider) Name() string { return "美团 / LongCat" }

func (p *MeituanLongCatProvider) DefaultURLs() []string {
	return []string{"https://longcat.ai/platform/docs/zh/pricing/longcat-2.5"}
}

func (p *MeituanLongCatProvider) AllowedHosts() []string {
	return []string{"longcat.ai"}
}

var reLongCatTitleID = regexp.MustCompile(`\b(LongCat-[0-9A-Za-z._\-]+)\b`)

func (p *MeituanLongCatProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no html tables found in longcat pricing page")
	}

	// Preserve official mixed-case ID (e.g. LongCat-2.5)
	modelID := "LongCat-2.5"
	if m := reLongCatTitleID.FindStringSubmatch(body); len(m) > 1 {
		modelID = m[1]
	} else if strings.Contains(strings.ToLower(url), "longcat-") {
		idx := strings.Index(strings.ToLower(url), "longcat-")
		suffix := strings.Trim(url[idx+len("longcat-"):], "/")
		if suffix != "" {
			modelID = "LongCat-" + suffix
		}
	}

	var inAmt, outAmt, cacheAmt string
	currency := "CNY"

	for _, table := range tables {
		for _, row := range table {
			if len(row) < 2 {
				continue
			}
			item := strings.ToLower(row[0])
			val := row[1]
			if strings.Contains(val, "$") {
				currency = "USD"
			}

			if strings.Contains(item, "未命中缓存") || (strings.Contains(item, "输入") && !strings.Contains(item, "命中")) {
				if amt, ok := kit.ExtractPriceAmount(val); ok {
					inAmt = amt
				}
			} else if strings.Contains(item, "命中缓存") {
				if amt, ok := kit.ExtractPriceAmount(val); ok {
					cacheAmt = amt
				}
			} else if strings.Contains(item, "输出") {
				if amt, ok := kit.ExtractPriceAmount(val); ok {
					outAmt = amt
				}
			}
		}
		if inAmt != "" && outAmt != "" {
			break
		}
	}

	if inAmt == "" {
		return nil, collectors.FormatError(p.ID(), "failed to extract input pricing from longcat")
	}

	comps := []collectors.ExtractedComponent{
		{
			Dimension: "input",
			Amount:    inAmt,
			UnitSize:  "1000000",
			Unit:      "token",
		},
	}

	if outAmt != "" {
		comps = append(comps, collectors.ExtractedComponent{
			Dimension: "output",
			Amount:    outAmt,
			UnitSize:  "1000000",
			Unit:      "token",
		})
	}

	if cacheAmt != "" {
		comps = append(comps, collectors.ExtractedComponent{
			Dimension: "cache_read",
			Amount:    cacheAmt,
			UnitSize:  "1000000",
			Unit:      "token",
		})
	}

	return []collectors.ExtractedModel{
		{
			OfficialID:  modelID,
			DisplayName: "LongCat 2.5",
			Currency:    currency,
			Components:  comps,
		},
	}, nil
}
