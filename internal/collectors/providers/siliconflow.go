package providers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type SiliconFlowProvider struct{}

func init() {
	collectors.Register(&SiliconFlowProvider{})
}

func (p *SiliconFlowProvider) ID() string   { return "siliconflow" }
func (p *SiliconFlowProvider) Name() string { return "SiliconFlow" }

func (p *SiliconFlowProvider) DefaultURLs() []string {
	return []string{"https://www.siliconflow.cn/pricing"}
}

func (p *SiliconFlowProvider) AllowedHosts() []string {
	return []string{"www.siliconflow.cn", "docs.siliconflow.cn", "api.siliconflow.cn"}
}

type siliconPricingItem struct {
	PlaygroundName       string `json:"playgroundName"`
	SkuName              string `json:"skuName"`
	ComponentCode        string `json:"componentCode"`
	ComponentZhCnName    string `json:"componentZhCnName"`
	CoordinateDesc       string `json:"coordinateDesc"`
	RealTimePriceCnyUnit string `json:"realTimePriceCnyUnit"`
	UnitZhCnName         string `json:"unitZhCnName"`
}

var (
	reSiliconRow   = regexp.MustCompile(`title="([a-zA-Z0-9_\-\./]+)">([^<]+)</a>([\s\S]{0,800}?)(?:title="[a-zA-Z0-9_\-\./]+">|$)`)
	reSiliconPrice = regexp.MustCompile(`[¥￥]\s*([0-9]+(?:\.[0-9]+)?)`)
)

func (p *SiliconFlowProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	// 1. Try embedded pricingApiItems JSON
	if idx := strings.Index(body, "pricingApiItems"); idx != -1 {
		start := strings.Index(body[idx:], "[")
		if start != -1 {
			start = idx + start
			end := strings.Index(body[start:], "]")
			if end != -1 {
				end = start + end + 1
				rawArray := body[start:end]
				rawArray = strings.ReplaceAll(rawArray, `\"`, `"`)
				rawArray = strings.ReplaceAll(rawArray, `\\`, `\`)

				var items []siliconPricingItem
				if err := json.Unmarshal([]byte(rawArray), &items); err == nil && len(items) > 0 {
					type modelAcc struct {
						displayName string
						comps       map[string]collectors.ExtractedComponent
					}
					accMap := map[string]*modelAcc{}
					var order []string

					for _, item := range items {
						if !strings.Contains(strings.ToLower(item.UnitZhCnName), "token") {
							continue
						}
						modelID := strings.TrimSpace(item.SkuName)
						modelID = strings.TrimSuffix(modelID, ".online")
						pgName := strings.TrimSpace(item.PlaygroundName)
						if strings.Contains(strings.ToLower(modelID), "free-") && pgName != "" {
							modelID = pgName
						}
						if !kit.IsValidModelID(modelID) || !strings.Contains(modelID, "/") {
							continue
						}
						acc, ok := accMap[modelID]
						if !ok {
							dName := pgName
							if dName == "" {
								dName = modelID
							}
							acc = &modelAcc{
								displayName: dName,
								comps:       map[string]collectors.ExtractedComponent{},
							}
							accMap[modelID] = acc
							order = append(order, modelID)
						}

						isOffpeak := strings.Contains(item.CoordinateDesc, "2-8") ||
							strings.Contains(item.CoordinateDesc, "闲时") ||
							strings.Contains(item.CoordinateDesc, "空闲") ||
							strings.Contains(item.CoordinateDesc, "谷")

						var dim string
						codeLower := strings.ToLower(item.ComponentCode)
						switch {
						case strings.Contains(codeLower, "write") || strings.Contains(codeLower, "create"):
							dim = "cache_write"
						case strings.Contains(codeLower, "cached") || strings.Contains(codeLower, "cache"):
							if isOffpeak {
								dim = "cache_read_offpeak"
							} else {
								dim = "cache_read"
							}
						case strings.Contains(codeLower, "input"):
							if isOffpeak {
								dim = "input_offpeak"
							} else {
								dim = "input"
							}
						case strings.Contains(codeLower, "output"):
							if isOffpeak {
								dim = "output_offpeak"
							} else {
								dim = "output"
							}
						default:
							continue
						}

						if _, exists := acc.comps[dim]; exists {
							continue
						}

						priceVal, err := strconv.ParseFloat(item.RealTimePriceCnyUnit, 64)
						if err != nil {
							continue
						}
						unitSize := "1000000"
						if strings.Contains(strings.ToUpper(item.UnitZhCnName), "K") {
							priceVal *= 1000.0
						}
						amtStr := fmt.Sprintf("%.6f", priceVal)
						amtStr = strings.TrimRight(strings.TrimRight(amtStr, "0"), ".")
						if amtStr == "" {
							amtStr = "0"
						}

						acc.comps[dim] = collectors.ExtractedComponent{
							Dimension: dim,
							Amount:    amtStr,
							UnitSize:  unitSize,
							Unit:      "token",
						}
					}

					dimOrder := []string{"input", "input_offpeak", "cache_write", "cache_read", "cache_read_offpeak", "output", "output_offpeak"}
					var out []collectors.ExtractedModel
					for _, modelID := range order {
						acc := accMap[modelID]
						if len(acc.comps) == 0 {
							continue
						}
						var comps []collectors.ExtractedComponent
						for _, d := range dimOrder {
							if c, ok := acc.comps[d]; ok {
								comps = append(comps, c)
							}
						}
						out = append(out, collectors.ExtractedModel{
							ProviderModelID: acc.displayName,
							OfficialID:      modelID,
							DisplayName:     acc.displayName,
							Currency:        "CNY",
							Components:      comps,
						})
					}
					if len(out) > 0 {
						return out, nil
					}
				}
			}
		}
	}

	// 2. Fallback to DOM row parsing
	matches := reSiliconRow.FindAllStringSubmatch(body, -1)
	if len(matches) > 0 {
		seen := map[string]bool{}
		var models []collectors.ExtractedModel

		for _, m := range matches {
			modelID := strings.TrimSpace(m[1])
			displayName := strings.TrimSpace(m[2])
			if modelID == "" || seen[modelID] {
				continue
			}

			priceMatches := reSiliconPrice.FindAllStringSubmatch(m[3], -1)
			if len(priceMatches) == 0 {
				continue
			}

			var comps []collectors.ExtractedComponent
			if len(priceMatches) >= 1 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "input",
					Amount:    priceMatches[0][1],
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			if len(priceMatches) >= 2 {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    priceMatches[1][1],
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}

			seen[modelID] = true
			models = append(models, collectors.ExtractedModel{
				OfficialID:  modelID,
				DisplayName: displayName,
				Currency:    "CNY",
				Components:  comps,
			})
		}
		if len(models) > 0 {
			return models, nil
		}
	}

	// 3. Fallback to generic tables
	tables := kit.ExtractHTMLTables(body)
	for _, t := range tables {
		for _, row := range t {
			if len(row) < 3 {
				continue
			}
			modelID := kit.CleanTableCell(row[0])
			inAmt, _ := kit.ExtractPriceAmount(row[1])
			outAmt, _ := kit.ExtractPriceAmount(row[2])
			if modelID == "" || inAmt == "" {
				continue
			}
			comps := []collectors.ExtractedComponent{
				{Dimension: "input", Amount: inAmt, UnitSize: "1000000", Unit: "token"},
			}
			if outAmt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: "output",
					Amount:    outAmt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
			return []collectors.ExtractedModel{
				{
					OfficialID:  modelID,
					DisplayName: modelID,
					Currency:    "CNY",
					Components:  comps,
				},
			}, nil
		}
	}

	return nil, nil
}
