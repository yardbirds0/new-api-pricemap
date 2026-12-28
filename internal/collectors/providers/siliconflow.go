package providers

import (
	"encoding/json"
	"math/big"
	"regexp"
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
						modelType   string
						comps       map[string]collectors.ExtractedComponent
						peakWins    []kit.TimeWindow
						offpeakWins []kit.TimeWindow
						schedNote   string
					}
					accMap := map[string]*modelAcc{}
					var order []string

					for _, item := range items {
						codeLower := strings.ToLower(strings.TrimSpace(item.ComponentCode))
						unitLower := strings.ToLower(strings.TrimSpace(item.UnitZhCnName))
						isToken := strings.Contains(unitLower, "token")
						isAudioSec := codeLower == "input-audio-seconds"
						isUTF8Bytes := codeLower == "utf8-bytes"
						if !isToken && !isAudioSec && !isUTF8Bytes {
							continue
						}
						modelID := strings.TrimSpace(item.SkuName)
						modelID = strings.TrimSuffix(modelID, ".online")
						pgName := strings.TrimSpace(item.PlaygroundName)
						if (modelID == "" || strings.Contains(strings.ToLower(modelID), "free-")) && pgName != "" {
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

						if isAudioSec || isUTF8Bytes {
							priceRat, okRat := new(big.Rat).SetString(strings.TrimSpace(item.RealTimePriceCnyUnit))
							if !okRat || priceRat.Sign() < 0 {
								continue
							}
							amtStr := priceRat.FloatString(12)
							amtStr = strings.TrimRight(strings.TrimRight(amtStr, "0"), ".")
							if amtStr == "" || amtStr == "-0" {
								amtStr = "0"
							}
							lowerID := strings.ToLower(modelID)
							if isAudioSec {
								acc.modelType = "asr"
								acc.comps["input"] = collectors.ExtractedComponent{
									Dimension: "input",
									Amount:    amtStr,
									UnitSize:  "1",
									Unit:      "second",
								}
							} else {
								if strings.Contains(lowerID, "sensevoice") || strings.Contains(lowerID, "asr") || strings.Contains(lowerID, "whisper") {
									acc.modelType = "asr"
								} else {
									acc.modelType = "tts"
								}
								uSize := "1000"
								if strings.Contains(unitLower, "百万") || strings.Contains(unitLower, "m") {
									uSize = "1000000"
								}
								acc.comps["input"] = collectors.ExtractedComponent{
									Dimension: "input",
									Amount:    amtStr,
									UnitSize:  uSize,
									Unit:      "utf8_byte",
								}
							}
							continue
						}

						coordClean := strings.Join(strings.Fields(item.CoordinateDesc), " ")
						coordWins := kit.ParseTimeWindowsFromText(coordClean)
						isNightOnlyWindow := len(coordWins) == 1 && coordWins[0].Start >= "00:00" && coordWins[0].End <= "09:00"
						isOffpeak := strings.Contains(coordClean, "2-8") ||
							strings.Contains(coordClean, "闲时") ||
							strings.Contains(coordClean, "空闲") ||
							strings.Contains(coordClean, "谷") ||
							(strings.Contains(coordClean, "时段") && isNightOnlyWindow)

						if len(coordWins) > 0 && (isOffpeak || strings.Contains(coordClean, "时段")) {
							if isOffpeak {
								acc.offpeakWins = append(acc.offpeakWins, coordWins...)
								acc.schedNote = coordClean
							} else {
								acc.peakWins = append(acc.peakWins, coordWins...)
								if acc.schedNote == "" {
									acc.schedNote = coordClean
								}
							}
						}

						var dim string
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

						priceRat, okRat := new(big.Rat).SetString(strings.TrimSpace(item.RealTimePriceCnyUnit))
						if !okRat || priceRat.Sign() < 0 {
							continue
						}
						unitSize := "1000000"
						if strings.Contains(strings.ToUpper(item.UnitZhCnName), "K") {
							priceRat.Mul(priceRat, big.NewRat(1000, 1))
						}
						amtStr := priceRat.FloatString(12)
						amtStr = strings.TrimRight(strings.TrimRight(amtStr, "0"), ".")
						if amtStr == "" || amtStr == "-0" {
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
						hasOffpeak := false
						for _, d := range dimOrder {
							if c, ok := acc.comps[d]; ok {
								if strings.HasSuffix(d, "_offpeak") {
									hasOffpeak = true
								}
								comps = append(comps, c)
							}
						}
						var sched map[string]any
						if hasOffpeak {
							peakWins := kit.NormalizeTimeWindows(acc.peakWins)
							if len(peakWins) == 0 && len(acc.offpeakWins) > 0 {
								peakWins = kit.ComplementDailyWindows(acc.offpeakWins)
							}
							if len(peakWins) > 0 {
								sched = kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
									Timezone:          "Asia/Shanghai",
									PeakDayMode:       "everyday",
									PeakWindows:       peakWins,
									DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(comps),
									SourceNote:        acc.schedNote,
								})
							}
						}
						out = append(out, collectors.ExtractedModel{
							ProviderModelID: acc.displayName,
							ModelType:       acc.modelType,
							OfficialID:      modelID,
							DisplayName:     acc.displayName,
							Currency:        "CNY",
							Schedule:        sched,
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
