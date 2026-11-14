package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type MiniMaxProvider struct{}

func init() {
	collectors.Register(&MiniMaxProvider{})
}

func (p *MiniMaxProvider) ID() string   { return "minimax-cn" }
func (p *MiniMaxProvider) Name() string { return "MiniMax" }

func (p *MiniMaxProvider) DefaultURLs() []string {
	return []string{"https://platform.minimax.cn/docs/pricing/overview.md"}
}

func (p *MiniMaxProvider) AllowedHosts() []string {
	return []string{"platform.minimax.cn", "api.minimax.chat"}
}

func (p *MiniMaxProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		headerLine := strings.ToLower(strings.Join(header, " "))
		if !strings.Contains(headerLine, "token") {
			continue
		}

		modelCol := -1
		inputCol := -1
		cacheCol := -1
		cacheWriteCol := -1
		outputCol := -1

		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case modelCol == -1 && (strings.Contains(hl, "模型") || strings.Contains(hl, "model")):
				modelCol = idx
			case cacheWriteCol == -1 && (strings.Contains(hl, "缓存写入") || strings.Contains(hl, "缓存创建") || strings.Contains(hl, "cache write")):
				cacheWriteCol = idx
			case cacheCol == -1 && (strings.Contains(hl, "缓存读取") || strings.Contains(hl, "缓存命中") || strings.Contains(hl, "cache read") || strings.Contains(hl, "cached")):
				cacheCol = idx
			case inputCol == -1 && (strings.Contains(hl, "输入") || strings.Contains(hl, "input")) && !strings.Contains(hl, "模态") && !strings.Contains(hl, "长度") && !strings.Contains(hl, "缓存") && !strings.Contains(hl, "cache"):
				inputCol = idx
			case outputCol == -1 && (strings.Contains(hl, "输出") || strings.Contains(hl, "output")) && !strings.Contains(hl, "模态") && !strings.Contains(hl, "长度"):
				outputCol = idx
			}
		}

		// Require both input and output token columns (or embedding model explicitly)
		if modelCol == -1 || inputCol == -1 {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= modelCol {
				continue
			}
			rawModel := kit.CleanTableCell(row[modelCol])
			if rawModel == "" || strings.Contains(rawModel, "模型") {
				continue
			}
			for _, sep := range []string{"(", "（", "≤", ">", "<", "*"} {
				if idx := strings.Index(rawModel, sep); idx > 0 {
					rawModel = strings.TrimSpace(rawModel[:idx])
				}
			}
			if fields := strings.Fields(rawModel); len(fields) > 0 {
				rawModel = fields[0]
			}
			officialID := strings.TrimSpace(rawModel)
			lowerID := strings.ToLower(officialID)
			if !kit.IsValidModelID(officialID) || seen[officialID] ||
				strings.Contains(lowerID, "image") || strings.Contains(lowerID, "video") ||
				strings.Contains(lowerID, "speech") || strings.Contains(lowerID, "music") ||
				strings.Contains(lowerID, "tts") || strings.Contains(lowerID, "vlm") ||
				strings.Contains(lowerID, "regeneration") {
				continue
			}
			if outputCol == -1 && !strings.Contains(lowerID, "embo") && !strings.Contains(lowerID, "embed") {
				continue
			}

			currency := "CNY"
			var comps []collectors.ExtractedComponent

			if inputCol >= 0 && inputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[cacheWriteCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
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
			if outputCol >= 0 && outputCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outputCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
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
					Currency:    currency,
					Components:  comps,
				})
			}
		}
	}

	return models, nil
}

var (
	reMiniMaxIDMention = regexp.MustCompile(`\b(MiniMax-[A-Za-z0-9.-]+|M\d+(?:\.\d+)?(?:-highspeed)?|abab[0-9.a-z-]+)\b`)
	reMiniMaxHeading   = regexp.MustCompile(`\bMiniMax\s+(M\d+(?:\.\d+)?)(?:\s+(Flash|Highspeed))?\b`)
)

func (p *MiniMaxProvider) DefaultReleaseURLs() []string {
	return []string{"https://platform.minimax.cn/docs/release-notes/models.md"}
}

func (p *MiniMaxProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseChineseReleaseNotes(body, reMiniMaxIDMention)
	activeDate := ""
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "## ") {
			if d := kit.NormalizeReleaseDate(strings.TrimPrefix(line, "## ")); d != "" {
				activeDate = d
			}
			continue
		}
		if activeDate == "" || line == "" {
			continue
		}
		for _, m := range reMiniMaxIDMention.FindAllStringSubmatch(line, -1) {
			id := m[1]
			if !strings.HasPrefix(id, "MiniMax-") && strings.HasPrefix(id, "M") {
				id = "MiniMax-" + id
			}
			if kit.IsValidModelID(id) {
				out[id] = kit.MergeReleaseDate(out[id], activeDate)
			}
		}
		for _, m := range reMiniMaxHeading.FindAllStringSubmatch(line, -1) {
			id := "MiniMax-" + m[1]
			if m[2] != "" {
				id += "-" + m[2]
			}
			out[id] = kit.MergeReleaseDate(out[id], activeDate)
		}
	}
	return out, nil
}
