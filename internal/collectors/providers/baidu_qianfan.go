package providers

import (
	"fmt"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type BaiduQianfanProvider struct{}

func init() {
	collectors.Register(&BaiduQianfanProvider{})
}

func (p *BaiduQianfanProvider) ID() string   { return "baidu-qianfan" }
func (p *BaiduQianfanProvider) Name() string { return "百度千帆 / ERNIE" }

func (p *BaiduQianfanProvider) DefaultURLs() []string {
	return []string{
		"https://cloud.baidu.com/doc/qianfan/s/wmh4sv6ya",
		"https://cloud.baidu.com/doc/qianfan-api/s/Dmba8k71y",
	}
}

func (p *BaiduQianfanProvider) AllowedHosts() []string {
	return []string{"cloud.baidu.com", "qianfan.baidubce.com", "aip.baidubce.com"}
}

func stripParenNote(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "（"); idx > 0 {
		s = s[:idx]
	}
	if idx := strings.Index(s, "("); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(strings.Trim(s, "）)* "))
}

func (p *BaiduQianfanProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractHTMLTables(body)
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no table rows found")
	}

	type modelAcc struct {
		displayName string
		comps       map[string]collectors.ExtractedComponent
		peakWins    []kit.TimeWindow
		offpeakWins []kit.TimeWindow
		schedNote   string
	}
	accMap := map[string]*modelAcc{}
	var order []string

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		nameCol := -1
		verCol := -1
		subCol := -1
		priceCol := -1
		unitCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case strings.Contains(hl, "模型名称") || hl == "模型":
				if nameCol == -1 {
					nameCol = idx
				}
			case strings.Contains(hl, "版本名称") || strings.Contains(hl, "调用参数") || hl == "model":
				if verCol == -1 {
					verCol = idx
				}
			case strings.Contains(hl, "子项") || strings.Contains(hl, "计费项"):
				if subCol == -1 {
					subCol = idx
				}
			case strings.Contains(hl, "在线推理") || strings.Contains(hl, "推理单价") || hl == "单价" || strings.Contains(hl, "价格"):
				if priceCol == -1 {
					priceCol = idx
				}
			case strings.Contains(hl, "单位") || strings.Contains(hl, "计费单元"):
				if unitCol == -1 {
					unitCol = idx
				}
			}
		}

		if (nameCol == -1 && verCol == -1) || subCol == -1 || priceCol == -1 {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= priceCol || len(row) <= subCol {
				continue
			}
			if unitCol >= 0 && unitCol < len(row) {
				u := strings.ToLower(row[unitCol])
				if u != "" && !strings.Contains(u, "token") {
					continue
				}
			}

			rawName := ""
			if nameCol >= 0 && nameCol < len(row) {
				rawName = stripParenNote(row[nameCol])
			}
			rawVer := ""
			if verCol >= 0 && verCol < len(row) {
				rawVer = stripParenNote(row[verCol])
			}

			if strings.Contains(rawName, "模型名称") || strings.Contains(rawVer, "版本名称") ||
				strings.Contains(rawName, "Error") || strings.Contains(rawVer, "Error") || strings.Contains(rawName, "错误") {
				continue
			}

			// If version column contains multiple space/comma separated model IDs, take the first clean ID
			modelID := rawVer
			if modelID == "" || modelID == "-" {
				modelID = rawName
			}
			if fields := strings.FieldsFunc(modelID, func(r rune) bool {
				return r == ' ' || r == ',' || r == '、' || r == '/'
			}); len(fields) > 0 && !strings.Contains(modelID, "/") {
				modelID = fields[0]
			}
			modelID = strings.TrimSpace(modelID)
			if !kit.IsValidModelID(modelID) {
				continue
			}

			amtRaw, ok := kit.ExtractPriceAmount(row[priceCol])
			if !ok {
				continue
			}
			val, err := strconv.ParseFloat(amtRaw, 64)
			if err != nil || val <= 0 {
				continue
			}

			unitIsMillion := false
			if unitCol >= 0 && unitCol < len(row) && strings.Contains(row[unitCol], "百万") {
				unitIsMillion = true
			} else if strings.Contains(header[priceCol], "百万") {
				unitIsMillion = true
			}
			if !unitIsMillion {
				val *= 1000.0
			}

			subItem := row[subCol]
			subHead := stripParenNote(subItem)
			if subHead == "" {
				subHead = subItem
			}
			isOffpeak := strings.Contains(subItem, "闲时") || strings.Contains(subItem, "空闲") || strings.Contains(subItem, "谷")
			dim := ""
			switch {
			case strings.Contains(subHead, "写入") || strings.Contains(subHead, "创建"):
				if strings.Contains(subItem, "小时") || strings.Contains(subItem, "存储") {
					continue
				}
				dim = "cache_write"
			case strings.Contains(subHead, "缓存") || strings.Contains(subHead, "命中"):
				if isOffpeak {
					dim = "cache_read_offpeak"
				} else {
					dim = "cache_read"
				}
			case strings.Contains(subHead, "输入"):
				if isOffpeak {
					dim = "input_offpeak"
				} else {
					dim = "input"
				}
			case strings.Contains(subHead, "输出"):
				if isOffpeak {
					dim = "output_offpeak"
				} else {
					dim = "output"
				}
			}
			if dim == "" {
				continue
			}

			acc, exists := accMap[modelID]
			if !exists {
				disp := rawName
				if disp == "" || disp == "-" {
					disp = modelID
				}
				acc = &modelAcc{
					displayName: disp,
					comps:       map[string]collectors.ExtractedComponent{},
				}
				accMap[modelID] = acc
				order = append(order, modelID)
			}
			if acc.comps[dim].Amount != "" {
				continue
			}

			amtStr := fmt.Sprintf("%.6f", val)
			amtStr = strings.TrimRight(strings.TrimRight(amtStr, "0"), ".")

			acc.comps[dim] = collectors.ExtractedComponent{
				Dimension: dim,
				Amount:    amtStr,
				UnitSize:  "1000000",
				Unit:      "token",
			}
			if wins := kit.ParseTimeWindowsFromText(subItem); len(wins) > 0 {
				if isOffpeak {
					acc.offpeakWins = append(acc.offpeakWins, wins...)
				} else if strings.Contains(subItem, "高峰") || strings.Contains(subItem, "峰时") {
					acc.peakWins = append(acc.peakWins, wins...)
				}
				if acc.schedNote == "" {
					acc.schedNote = kit.CleanTableCell(subItem)
				}
			}
		}
	}

	dimOrder := []string{"input", "input_offpeak", "cache_write", "cache_read", "cache_read_offpeak", "output", "output_offpeak"}
	var models []collectors.ExtractedModel
	for _, id := range order {
		acc := accMap[id]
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
		var schedule map[string]any
		if hasOffpeak {
			peakWins := kit.NormalizeTimeWindows(acc.peakWins)
			if len(peakWins) == 0 && len(acc.offpeakWins) > 0 {
				peakWins = kit.ComplementDailyWindows(acc.offpeakWins)
			}
			if len(peakWins) > 0 {
				schedule = kit.BuildPeakOffpeakSchedule(kit.ScheduleSpec{
					Timezone:          "Asia/Shanghai",
					PeakDayMode:       "everyday",
					PeakWindows:       peakWins,
					DefaultMultiplier: kit.ComputeUniformOffpeakMultiplier(comps),
					SourceNote:        acc.schedNote,
				})
			}
		}
		models = append(models, collectors.ExtractedModel{
			OfficialID:  id,
			DisplayName: acc.displayName,
			Currency:    "CNY",
			Schedule:    schedule,
			Components:  comps,
		})
	}

	return models, nil
}
