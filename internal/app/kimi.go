package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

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
	return 0, bad("静态源码字符串未闭合")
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
				return 0, bad("静态源码括号不匹配")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i + 1, nil
			}
		}
	}
	return 0, bad("静态源码表达式未闭合")
}
func splitStatic(s string) ([]string, error) {
	out := []string{}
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
		return "", bad("缺少静态属性：" + key)
	}
	tail := s[loc[1]:]
	if tail == "" {
		return "", bad("静态属性内容为空")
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
			return "", bad("采集器拒绝执行动态源码属性")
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
		return "", bad("静态单元格内容无效")
	}
	if strings.ContainsRune("\"'`", rune(s[0])) {
		end, e := quoteEnd(s, 0)
		if e != nil || end != len(s) {
			return "", bad("单元格不是单一静态字符串")
		}
		if s[0] == '"' {
			var out string
			e = json.Unmarshal([]byte(s), &out)
			return out, e
		}
		if strings.Contains(s, "${") {
			return "", bad("采集器拒绝动态模板单元格")
		}
		return strings.ReplaceAll(s[1:len(s)-1], `\n`, "\n"), nil
	}
	child, e := staticProperty(s, "children")
	if e != nil {
		return "", e
	}
	return staticText(child, depth+1)
}

type kimiTable struct {
	Columns []string
	Rows    [][]string
}

func parseKimiTables(body string) ([]kimiTable, error) {
	compiled := regexp.MustCompile(`"compiledSource"\s*:\s*`)
	tables := []kimiTable{}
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
					return nil, bad("Kimi 定价表行不是静态数组")
				}
				cells, e := splitStatic(row[1 : len(row)-1])
				if e != nil {
					return nil, e
				}
				out := []string{}
				for _, cell := range cells {
					text, e := staticText(cell, 0)
					if e != nil {
						return nil, e
					}
					out = append(out, text)
				}
				if len(out) != len(t.Columns) {
					return nil, bad("Kimi 定价表列数发生变化")
				}
				t.Rows = append(t.Rows, out)
			}
			tables = append(tables, t)
		}
	}
	if len(tables) == 0 {
		return nil, bad("未在页面源码中找到静态 Kimi 定价表")
	}
	return tables, nil
}

var kimiAmount = regexp.MustCompile(`^\s*[$¥￥]?\s*([0-9]+(?:\.[0-9]+)?)\s*/\s*MTok\s*$`)

func kimiDimension(label string) string {
	lower := strings.ToLower(label)
	switch {
	case strings.Contains(lower, "1h") || strings.Contains(lower, "1小时"):
		return "cache_write_1h"
	case strings.Contains(lower, "5m") || strings.Contains(lower, "5分钟"):
		return "cache_write"
	case strings.Contains(lower, "命中") || strings.Contains(lower, "cached"):
		return "cache_read"
	case strings.Contains(lower, "输出") || strings.Contains(lower, "output"):
		return "output"
	case strings.Contains(lower, "输入") || strings.Contains(lower, "input"):
		return "input"
	}
	return ""
}
func (a *App) parseKimi(ctx context.Context, source Resource, ev Object, body string) (int, error) {
	rawURL := str(ev, "url")
	if !strings.HasSuffix(rawURL, "/pricing/chat") {
		return 0, nil
	}
	u, _ := url.Parse(rawURL)
	region, currency := "global", "USD"
	if u.Host == "platform.kimi.com" {
		region, currency = "cn", "CNY"
	}
	identityURL := u.Scheme + "://" + u.Host + "/docs/models.md"
	identity, e := a.fetchEvidence(ctx, source, identityURL)
	if e != nil {
		return 0, e
	}
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\|\\s*`([^`]+)`\\s*\\|").FindAllStringSubmatch(str(identity, "body"), -1) {
		ids[m[1]] = true
	}
	tables, e := parseKimiTables(body)
	if e != nil {
		return 0, e
	}
	count := 0
	for _, table := range tables {
		for _, row := range table.Rows {
			id := row[0]
			if !ids[id] {
				return count, fmt.Errorf("Kimi 定价标识未出现在官方模型目录中：%s", id)
			}
			mid := hash(Object{"publisher": source.ID, "official_id": id})
			model := Object{"official_id": id, "publisher_id": source.ID, "source_id": source.ID, "identity_status": "verified", "origin": "collector", "evidence_ids": []string{str(identity, "id")}, "last_seen_at": now()}
			if e = a.upsertCollected("models", mid, model); e != nil {
				return count, e
			}
			components := []Object{}
			unknown := false
			for i := 1; i < len(row); i++ {
				m := kimiAmount.FindStringSubmatch(row[i])
				dim := kimiDimension(table.Columns[i])
				if m == nil || dim == "" {
					unknown = true
					break
				}
				components = append(components, Object{"dimension": dim, "amount": m[1], "unit_size": "1000000", "unit": "token", "source_label": table.Columns[i]})
			}
			if unknown {
				return count, bad("发现未识别的 Kimi 计费列或单位，需人工核验")
			}
			price := Object{"model_id": mid, "provider_id": source.ID, "source_id": source.ID, "currency": currency, "basis": "official", "components": components, "conditions": Object{"region": region}, "origin": "collector", "status": "verified_structured", "evidence_ids": []string{str(ev, "id"), str(identity, "id")}, "observed_at": now()}
			pid := hash(Object{"source": source.ID, "model": mid, "region": region, "currency": currency})
			if e = a.upsertCollected("prices", pid, price); e != nil {
				return count, e
			}
			count++
		}
	}
	return count, nil
}
