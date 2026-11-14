package providers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

type MoonshotKimiProvider struct{}

func init() {
	collectors.Register(&MoonshotKimiProvider{})
}

func (p *MoonshotKimiProvider) ID() string   { return "moonshot-kimi" }
func (p *MoonshotKimiProvider) Name() string { return "Moonshot / Kimi" }

func (p *MoonshotKimiProvider) DefaultURLs() []string {
	return []string{"https://platform.kimi.com/docs/pricing/chat"}
}

func (p *MoonshotKimiProvider) AllowedHosts() []string {
	return []string{"platform.kimi.com", "api.moonshot.cn"}
}

var kimiAmount = regexp.MustCompile(`^\s*[$¥￥]?\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*MTok\s*$`)

func (p *MoonshotKimiProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables, err := parseKimiTables(body)
	if err != nil {
		return nil, collectors.FormatError(p.ID(), err.Error())
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, t := range tables {
		modelCol := -1
		inputCol := -1
		outputCol := -1
		cacheReadCol := -1
		cacheWriteCol := -1
		for idx, c := range t.Columns {
			lower := strings.ToLower(strings.TrimSpace(c))
			switch {
			case strings.Contains(lower, "1h") || strings.Contains(lower, "1小时"):
				// Skip 1h cache write column so standard/5m cache write takes precedence
			case strings.Contains(lower, "write") || strings.Contains(lower, "写入") || strings.Contains(lower, "创建") || strings.Contains(lower, "5m") || strings.Contains(lower, "5分钟"):
				if cacheWriteCol < 0 {
					cacheWriteCol = idx
				}
			case strings.Contains(lower, "命中") || strings.Contains(lower, "cached") || strings.Contains(lower, "cache") || strings.Contains(lower, "缓存"):
				if cacheReadCol < 0 {
					cacheReadCol = idx
				}
			case strings.Contains(lower, "model") || strings.Contains(lower, "模型"):
				if modelCol < 0 {
					modelCol = idx
				}
			case strings.Contains(lower, "input") || strings.Contains(lower, "输入"):
				if inputCol < 0 {
					inputCol = idx
				}
			case strings.Contains(lower, "output") || strings.Contains(lower, "输出"):
				if outputCol < 0 {
					outputCol = idx
				}
			}
		}
		if modelCol < 0 || inputCol < 0 || outputCol < 0 {
			continue
		}
		for _, row := range t.Rows {
			id := strings.TrimSpace(row[modelCol])
			if id == "" || seen[id] {
				continue
			}
			inM := kimiAmount.FindStringSubmatch(row[inputCol])
			outM := kimiAmount.FindStringSubmatch(row[outputCol])
			if inM == nil || outM == nil {
				continue
			}
			currency := "CNY"
			if strings.Contains(row[inputCol], "$") || strings.Contains(url, "platform.kimi.ai") {
				currency = "USD"
			}
			seen[id] = true
			comps := []collectors.ExtractedComponent{
				{Dimension: "input", Amount: inM[1], UnitSize: "1000000", Unit: "token"},
				{Dimension: "output", Amount: outM[1], UnitSize: "1000000", Unit: "token"},
			}
			if cacheReadCol >= 0 && cacheReadCol < len(row) {
				if m := kimiAmount.FindStringSubmatch(row[cacheReadCol]); m != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_read",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if cacheWriteCol >= 0 && cacheWriteCol < len(row) {
				if m := kimiAmount.FindStringSubmatch(row[cacheWriteCol]); m != nil {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "cache_write",
						Amount:    m[1],
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: id,
				Currency:    currency,
				Components:  comps,
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Kimi models parsed")
	}
	return models, nil
}

type kimiTable struct {
	Columns []string
	Rows    [][]string
}

func parseKimiTables(body string) ([]kimiTable, error) {
	compiled := regexp.MustCompile(`"compiledSource"\s*:\s*`)
	var tables []kimiTable
	for _, loc := range compiled.FindAllStringIndex(body, -1) {
		var source string
		if e := json.NewDecoder(strings.NewReader(body[loc[1]:])).Decode(&source); e != nil {
			continue
		}
		for _, loc := range regexp.MustCompile(`_jsxs?\(DocTable,\s*\{`).FindAllStringIndex(source, -1) {
			start := loc[1] - 1
			end, e := balancedEnd(source, start)
			if e != nil {
				return nil, e
			}
			props := source[start:end]
			cols, e := staticProperty(props, "columns")
			if e != nil {
				return nil, e
			}
			rowExpr, e := staticProperty(props, "rows")
			if e != nil {
				return nil, e
			}
			parts, e := splitStatic(cols[1 : len(cols)-1])
			if e != nil {
				return nil, e
			}
			t := kimiTable{}
			for _, col := range parts {
				title, e := staticProperty(col, "title")
				if e != nil {
					return nil, e
				}
				text, e := staticText(title, 0)
				if e != nil {
					return nil, e
				}
				t.Columns = append(t.Columns, text)
			}
			rows, e := splitStatic(rowExpr[1 : len(rowExpr)-1])
			if e != nil {
				return nil, e
			}
			for _, row := range rows {
				if !strings.HasPrefix(row, "[") {
					return nil, fmt.Errorf("non-static Kimi table row")
				}
				cells, e := splitStatic(row[1 : len(row)-1])
				if e != nil {
					return nil, e
				}
				var out []string
				for _, cell := range cells {
					text, e := staticText(cell, 0)
					if e != nil {
						return nil, e
					}
					out = append(out, text)
				}
				if len(out) != len(t.Columns) {
					return nil, fmt.Errorf("Kimi table width changed")
				}
				t.Rows = append(t.Rows, out)
			}
			tables = append(tables, t)
		}
	}
	if len(tables) == 0 {
		return nil, fmt.Errorf("no static Kimi price tables in source")
	}
	return tables, nil
}

func quoteEnd(s string, start int) (int, error) {
	q := s[start]
	for i := start + 1; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == q {
			return i + 1, nil
		}
	}
	return 0, fmt.Errorf("unterminated static source string")
}

func balancedEnd(s string, start int) (int, error) {
	pairs := map[byte]byte{'[': ']', '{': '}', '(': ')'}
	stack := []byte{pairs[s[start]]}
	for i := start + 1; i < len(s); i++ {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			end, e := quoteEnd(s, i)
			if e != nil {
				return 0, e
			}
			i = end - 1
			continue
		}
		if close, ok := pairs[c]; ok {
			stack = append(stack, close)
		} else if strings.ContainsRune("]})", rune(c)) {
			if len(stack) == 0 || stack[len(stack)-1] != c {
				return 0, fmt.Errorf("unbalanced static source")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i + 1, nil
			}
		}
	}
	return 0, fmt.Errorf("unterminated static source expression")
}

func splitStatic(s string) ([]string, error) {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' || s[i] == '"' || s[i] == '`' {
			end, e := quoteEnd(s, i)
			if e != nil {
				return nil, e
			}
			i = end - 1
			continue
		}
		if strings.ContainsRune("[{(", rune(s[i])) {
			end, e := balancedEnd(s, i)
			if e != nil {
				return nil, e
			}
			i = end - 1
			continue
		}
		if s[i] == ',' {
			if v := strings.TrimSpace(s[start:i]); v != "" {
				out = append(out, v)
			}
			start = i + 1
		}
	}
	if v := strings.TrimSpace(s[start:]); v != "" {
		out = append(out, v)
	}
	return out, nil
}

func staticProperty(s, key string) (string, error) {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(key) + `\s*:\s*`)
	loc := re.FindStringIndex(s)
	if loc == nil {
		return "", fmt.Errorf("missing static property %s", key)
	}
	tail := s[loc[1]:]
	if tail == "" {
		return "", fmt.Errorf("empty static property")
	}
	var end int
	var e error
	switch tail[0] {
	case '\'', '"', '`':
		end, e = quoteEnd(tail, 0)
	case '[', '{', '(':
		end, e = balancedEnd(tail, 0)
	default:
		if regexp.MustCompile(`^_jsxs?\(`).MatchString(tail) {
			open := strings.IndexByte(tail, '(')
			end, e = balancedEnd(tail, open)
		} else {
			return "", fmt.Errorf("dynamic source property is not executable by collector")
		}
	}
	if e != nil {
		return "", e
	}
	return tail[:end], nil
}

func staticText(s string, depth int) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || depth > 12 {
		return "", fmt.Errorf("invalid static cell")
	}
	if strings.ContainsRune("\"'`", rune(s[0])) {
		end, e := quoteEnd(s, 0)
		if e != nil || end != len(s) {
			return "", fmt.Errorf("cell is not one static string")
		}
		if s[0] == '"' {
			var out string
			e = json.Unmarshal([]byte(s), &out)
			return out, e
		}
		if strings.Contains(s, "${") {
			return "", fmt.Errorf("dynamic template is not a static cell")
		}
		return strings.ReplaceAll(s[1:len(s)-1], `\n`, "\n"), nil
	}
	child, e := staticProperty(s, "children")
	if e != nil {
		return "", e
	}
	return staticText(child, depth+1)
}

var (
	reKimiIDMention    = regexp.MustCompile(`(?i)\b(kimi-[a-z0-9._-]+|moonshot-v[0-9a-z.-]+)\b`)
	reKimiTitleVariant = regexp.MustCompile(`(?i)\bKimi\s+K(\d+(?:\.\d+)?)(?:\s+(Code|Thinking|Pro|Turbo))?\b`)
)

func (p *MoonshotKimiProvider) DefaultReleaseURLs() []string {
	return []string{"https://platform.kimi.com/docs/changelog/index.md"}
}

func (p *MoonshotKimiProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := kit.ParseChineseReleaseNotes(body, reKimiIDMention)
	activeDate := ""
	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if d := kit.NormalizeReleaseDate(line); strings.HasPrefix(line, "**") && d != "" {
			activeDate = d
			continue
		}
		if activeDate == "" || line == "" {
			continue
		}
		if strings.Contains(line, "上线") || strings.Contains(line, "发布") {
			for _, m := range reKimiTitleVariant.FindAllStringSubmatch(line, -1) {
				id := "kimi-k" + strings.ToLower(m[1])
				if m[2] != "" {
					id += "-" + strings.ToLower(m[2])
				}
				out[id] = kit.MergeReleaseDate(out[id], activeDate)
			}
		}
	}
	return out, nil
}
