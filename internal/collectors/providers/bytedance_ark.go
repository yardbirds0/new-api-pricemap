package providers

import (
	"encoding/json"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type BytedanceArkProvider struct{}

func init() {
	collectors.Register(&BytedanceArkProvider{})
}

func (p *BytedanceArkProvider) ID() string   { return "bytedance-ark" }
func (p *BytedanceArkProvider) Name() string { return "火山方舟 / 豆包 Seed" }

func (p *BytedanceArkProvider) DefaultURLs() []string {
	return []string{"https://docs.volcengine.com/docs/ark/model-pricing?lang=zh"}
}

func (p *BytedanceArkProvider) AllowedHosts() []string {
	return []string{"docs.volcengine.com", "ark.cn-beijing.volces.com"}
}

// extractVolcengineRouterMDContent extracts the embedded Markdown document from
// docs.volcengine.com's window._ROUTER_DATA SSR payload, which is present even
// when Volcengine omits SSR HTML <table> elements.
func extractVolcengineRouterMDContent(body string) string {
	idx := strings.Index(body, "window._ROUTER_DATA")
	if idx < 0 {
		return ""
	}
	start := strings.IndexByte(body[idx:], '{')
	if start < 0 {
		return ""
	}
	dec := json.NewDecoder(strings.NewReader(body[idx+start:]))
	var root any
	if err := dec.Decode(&root); err != nil {
		return ""
	}
	md := findLargestMDContent(root)
	if md == "" {
		return ""
	}
	md = strings.ReplaceAll(md, `\-`, "-")
	md = strings.ReplaceAll(md, `\_`, "_")
	md = strings.ReplaceAll(md, "<br>", " ")
	md = strings.ReplaceAll(md, "<br/>", " ")
	md = strings.ReplaceAll(md, "<br />", " ")
	return md
}

func findLargestMDContent(v any) string {
	best := ""
	var walk func(any)
	walk = func(node any) {
		switch x := node.(type) {
		case map[string]any:
			if raw, ok := x["MDContent"].(string); ok && len(raw) > len(best) {
				best = raw
			}
			for _, child := range x {
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(v)
	return best
}

// filterVolcengineStandardMarkdownSections keeps standard online inference and vector
// embedding sections so low-latency, low-priority, batch, video, image, 3D, and fine-tuning
// tables cannot pollute standard token pricing.
func filterVolcengineStandardMarkdownSections(md string) string {
	var out strings.Builder
	include := true
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			heading := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			switch {
			case strings.Contains(heading, "低延迟"),
				strings.Contains(heading, "低优"),
				strings.Contains(heading, "批量推理"),
				strings.Contains(heading, "TPM"),
				strings.Contains(heading, "视频生成"),
				strings.Contains(heading, "图片生成"),
				strings.Contains(heading, "3D"),
				strings.Contains(heading, "模型精调"),
				strings.Contains(heading, "精调"),
				strings.Contains(heading, "模型单元"),
				strings.Contains(heading, "Managed Agents"),
				strings.Contains(heading, "工具及插件"),
				strings.Contains(heading, "知识库"),
				strings.Contains(heading, "版权"),
				strings.Contains(heading, "Plan"):
				include = false
			case strings.Contains(heading, "大语言模型"),
				strings.Contains(heading, "在线推理（常规）"),
				strings.Contains(heading, "在线推理(常规)"),
				strings.Contains(heading, "向量模型"):
				include = true
			}
		}
		if include {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func (p *BytedanceArkProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var tables [][][]string
	if mdContent := extractVolcengineRouterMDContent(body); mdContent != "" {
		filtered := filterVolcengineStandardMarkdownSections(mdContent)
		tables = kit.ExtractMarkdownTables(filtered)
	}
	if len(tables) == 0 {
		tables = kit.ExtractHTMLTables(body)
	}
	if len(tables) == 0 {
		tables = kit.ExtractMarkdownTables(body)
	}
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no pricing tables found")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		modelCol := -1
		condCol := -1
		inputCol := -1
		outputCol := -1
		cacheCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			isNonAudio := strings.Contains(hl, "非音频") || (!strings.Contains(hl, "音频") && !strings.Contains(hl, "图片输入"))
			if modelCol == -1 && (strings.Contains(hl, "模型") || hl == "model") && !strings.Contains(hl, "说明") && !strings.Contains(hl, "基础模型") {
				modelCol = idx
			} else if condCol == -1 && (strings.Contains(hl, "条件") || strings.Contains(hl, "区间")) {
				condCol = idx
			} else if (strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache hit")) && isNonAudio {
				if cacheCol == -1 {
					cacheCol = idx
				}
			} else if (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "条件") && !strings.Contains(hl, "模态") && !strings.Contains(hl, "token数") && !strings.Contains(hl, "区间") && !strings.Contains(hl, "图片") && !strings.Contains(hl, "存储") && isNonAudio {
				if inputCol == -1 {
					inputCol = idx
				}
			} else if (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "长度") && !strings.Contains(hl, "图片") && isNonAudio {
				if outputCol == -1 {
					outputCol = idx
				}
			}
		}

		if modelCol == -1 || (inputCol == -1 && outputCol == -1) {
			continue
		}

		lastModelIdx := -1
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			// Handle continuation rows for time-of-use (高峰时段 following 空闲时段).
			if rawModel == "" && lastModelIdx >= 0 && condCol >= 0 && condCol < len(row) {
				cond := kit.CleanTableCell(row[condCol])
				if strings.Contains(cond, "高峰") {
					// Promote standard input/output/cache_read to peak rates and move prior off-peak rates.
					prev := &models[lastModelIdx]
					var nextComps []collectors.ExtractedComponent
					for _, c := range prev.Components {
						switch c.Dimension {
						case "input":
							c.Dimension = "input_offpeak"
						case "output":
							c.Dimension = "output_offpeak"
						case "cache_read":
							c.Dimension = "cache_read_offpeak"
						}
						nextComps = append(nextComps, c)
					}
					if inputCol >= 0 && inputCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "input", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					if outputCol >= 0 && outputCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "output", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					if cacheCol >= 0 && cacheCol < len(row) {
						if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
							nextComps = append(nextComps, collectors.ExtractedComponent{Dimension: "cache_read", Amount: amt, UnitSize: "1000000", Unit: "token"})
						}
					}
					prev.Components = nextComps
				}
				continue
			}
			lastModelIdx = -1

			if rawModel == "" || strings.Contains(rawModel, "模型") || strings.Contains(rawModel, "说明") {
				continue
			}
			if idx := strings.Index(rawModel, "（"); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if idx := strings.Index(rawModel, "("); idx > 0 {
				rawModel = strings.TrimSpace(rawModel[:idx])
			}
			if fields := strings.Fields(rawModel); len(fields) > 0 {
				rawModel = fields[0]
			}
			officialID := strings.TrimSpace(rawModel)
			if !kit.IsValidModelID(officialID) || seen[officialID] {
				continue
			}
			// Skip pure image/video/3D models or empty strings
			lowerOfficial := strings.ToLower(officialID)
			if strings.Contains(officialID, "生图") || strings.Contains(officialID, "视频") ||
				strings.Contains(lowerOfficial, "seedream") || strings.Contains(lowerOfficial, "seevideo") ||
				strings.Contains(lowerOfficial, "seedance") || strings.Contains(lowerOfficial, "seed3d") ||
				strings.Contains(lowerOfficial, "image") || strings.Contains(lowerOfficial, "video") ||
				strings.Contains(lowerOfficial, "3d") || strings.Contains(lowerOfficial, "gen2") ||
				officialID == "\u200b" || officialID == "/" {
				continue
			}

			var comps []collectors.ExtractedComponent
			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					if val, _ := strconv.ParseFloat(amt, 64); val <= 100 {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "input",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					if val, _ := strconv.ParseFloat(amt, 64); val <= 100 {
						comps = append(comps, collectors.ExtractedComponent{
							Dimension: "output",
							Amount:    amt,
							UnitSize:  "1000000",
							Unit:      "token",
						})
					}
				}
			}
			if cacheCol >= 0 && cacheCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}

			if len(comps) > 0 {
				seen[officialID] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  officialID,
					DisplayName: officialID,
					Currency:    "CNY",
					Components:  comps,
				})
				if condCol >= 0 && condCol < len(row) && strings.Contains(kit.CleanTableCell(row[condCol]), "空闲") {
					lastModelIdx = len(models) - 1
				}
			}
		}
	}

	return models, nil
}
