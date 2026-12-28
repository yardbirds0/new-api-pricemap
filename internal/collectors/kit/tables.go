package kit

import (
	"golang.org/x/net/html"
	"regexp"
	"strconv"
	"strings"
)

var (
	reStrikethrough  = regexp.MustCompile(`~~[^~]+~~`)
	reMarkdownLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reSupSub         = regexp.MustCompile(`(?i)<su[bp][^>]*>.*?</su[bp]>`)
	reHTMLTag        = regexp.MustCompile(`<[^>]+>`)
	reFootnoteNum    = regexp.MustCompile(`\(\d+\)$`)
	reDecimalNumber  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)`)
	reLeadingModel   = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9._:-]{1,63})`)
	reHasASCIILetter = regexp.MustCompile(`[a-zA-Z]`)
)

// CleanTableCell strips HTML, markdown links, footnotes, BOM/ZWSP, and excessive whitespaces.
func CleanTableCell(raw string) string {
	s := strings.ReplaceAll(raw, "\ufeff", "")
	s = strings.ReplaceAll(s, "\u200b", "")
	s = strings.ReplaceAll(s, "\u200c", "")
	s = strings.ReplaceAll(s, "\u200d", "")
	s = reSupSub.ReplaceAllString(s, "")
	s = reHTMLTag.ReplaceAllString(s, " ")
	s = reMarkdownLink.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, `\[`, "[")
	s = strings.ReplaceAll(s, `\]`, "]")
	s = strings.ReplaceAll(s, `\*`, "*")
	return strings.Join(strings.Fields(s), " ")
}

// IsValidModelID validates that a candidate model identifier is a real model ID and not a shifted price, tier condition, or prose cell.
func IsValidModelID(s string) bool {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "\ufeff"))
	if len(s) < 2 || len(s) > 90 {
		return false
	}
	if !reHasASCIILetter.MatchString(s) {
		return false
	}
	lower := strings.ToLower(s)
	badSubstrings := []string{
		"<token", "≤", ">= ", "% off", "元/", "/百万", "/千",
		"参见", "参考", "当前能力", "原价", "折后", "免费额度",
		"输入价格", "输出价格", "百万tokens", "上下文长度",
	}
	for _, b := range badSubstrings {
		if strings.Contains(lower, b) {
			return false
		}
	}
	return true
}

// IsSeparatorRow checks if a table row is a Markdown separator (e.g. | --- | --- |).
func IsSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return true
	}
	for _, c := range cells {
		trimmed := strings.TrimSpace(c)
		if trimmed == "" {
			continue
		}
		for _, ch := range trimmed {
			if ch != '-' && ch != ':' && ch != ' ' {
				return false
			}
		}
	}
	return true
}

// ExtractPriceAmount extracts a clean non-negative decimal string from a pricing cell.
func ExtractPriceAmount(raw string) (string, bool) {
	s := reStrikethrough.ReplaceAllString(raw, " ")
	s = CleanTableCell(s)
	lower := strings.ToLower(s)
	if s == "" || s == "-" || s == "—" || strings.Contains(lower, "不支持") || strings.Contains(lower, "n/a") {
		return "", false
	}
	// Skip pure token counts (e.g. "325 tokens") without pricing marker
	if strings.HasSuffix(lower, "tokens") &&
		!strings.Contains(lower, "$") &&
		!strings.Contains(lower, "¥") &&
		!strings.Contains(lower, "元") &&
		!strings.Contains(lower, "/") {
		return "", false
	}
	// Skip non-token units (per minute, audio hours, per image, per second, per page, etc.)
	if strings.Contains(lower, "/ minute") ||
		strings.Contains(lower, "/min") ||
		strings.Contains(lower, "characters") ||
		strings.Contains(lower, "/m chars") ||
		strings.Contains(lower, "/ 1m chars") ||
		strings.Contains(lower, "/1000 pages") ||
		strings.Contains(lower, "/ image") ||
		strings.Contains(lower, "/ sec") ||
		strings.Contains(lower, "/ video") ||
		strings.Contains(lower, "ktpm") ||
		strings.Contains(lower, "会话") ||
		strings.Contains(lower, "音频小时") ||
		strings.Contains(lower, "音色") ||
		strings.Contains(lower, "1k calls") ||
		strings.Contains(lower, "gb") ||
		strings.Contains(lower, "/张") ||
		strings.Contains(lower, "元/张") ||
		strings.Contains(lower, "元/秒") ||
		strings.Contains(lower, "/秒") ||
		strings.Contains(lower, "/次") ||
		strings.Contains(lower, "元/页") ||
		strings.Contains(lower, "元/首") ||
		strings.Contains(lower, "元/视频") ||
		strings.Contains(lower, "元/万字符") ||
		strings.Contains(lower, "tokens/秒") ||
		strings.Contains(lower, "tokens/张") ||
		strings.Contains(lower, "tokens/每万") {
		return "", false
	}
	if lower == "free" || s == "免费" {
		return "0", true
	}
	if strings.Contains(s, "限时免费") {
		return "", false
	}
	m := reDecimalNumber.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// ExtractAnyPriceAmount extracts a clean non-negative decimal string from a pricing cell
// regardless of billing unit (duration, character, UTF-8 byte, or token).
func ExtractAnyPriceAmount(raw string) (string, bool) {
	s := reStrikethrough.ReplaceAllString(raw, " ")
	s = CleanTableCell(s)
	lower := strings.ToLower(s)
	if s == "" || s == "-" || s == "—" || strings.Contains(lower, "不支持") || lower == "不计费" || strings.HasPrefix(lower, "不计费") || strings.Contains(lower, "n/a") || strings.Contains(s, "限时免费") {
		return "", false
	}
	if lower == "free" || s == "免费" {
		return "0", true
	}
	m := reDecimalNumber.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// ExtractMarkdownTables parses all Markdown pipe tables from body.
func ExtractMarkdownTables(body string) [][][]string {
	var tables [][][]string
	var currentTable [][]string

	lines := strings.Split(body, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimPrefix(trimmed, ">")
		trimmed = strings.TrimSpace(trimmed)

		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			parts := strings.Split(trimmed, "|")
			if len(parts) >= 3 {
				cells := make([]string, 0, len(parts)-2)
				for i := 1; i < len(parts)-1; i++ {
					cells = append(cells, CleanTableCell(parts[i]))
				}
				currentTable = append(currentTable, cells)
			}
		} else {
			if len(currentTable) > 0 {
				tables = append(tables, currentTable)
				currentTable = nil
			}
		}
	}
	if len(currentTable) > 0 {
		tables = append(tables, currentTable)
	}
	return tables
}

// ExtractHTMLTables parses all <table> elements into row matrices with rowspan and colspan expanded.
func ExtractHTMLTables(body string) [][][]string {
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil
	}
	var tables [][][]string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "table" {
			t := parseHTMLTableNode(n)
			if len(t) > 0 {
				tables = append(tables, t)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return tables
}

func htmlSpanAttr(n *html.Node, key string, maxSpan int) int {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			if v, err := strconv.Atoi(strings.TrimSpace(a.Val)); err == nil && v > 1 {
				if v > maxSpan {
					return maxSpan
				}
				return v
			}
		}
	}
	return 1
}

func parseHTMLTableNode(tableNode *html.Node) [][]string {
	var trNodes []*html.Node
	var walkRows func(*html.Node)
	walkRows = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			trNodes = append(trNodes, n)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "table" {
				continue
			}
			walkRows(c)
		}
	}
	walkRows(tableNode)
	if len(trNodes) == 0 {
		return nil
	}

	grid := map[int]map[int]string{}
	occupied := map[int]map[int]bool{}
	setCell := func(r, c int, val string) {
		if grid[r] == nil {
			grid[r] = map[int]string{}
		}
		if occupied[r] == nil {
			occupied[r] = map[int]bool{}
		}
		grid[r][c] = val
		occupied[r][c] = true
	}

	maxCols := 0
	maxRowUsed := -1
	for rIdx, tr := range trNodes {
		colIdx := 0
		hasTD := false
		for c := tr.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || (c.Data != "td" && c.Data != "th") {
				continue
			}
			hasTD = true
			for occupied[rIdx] != nil && occupied[rIdx][colIdx] {
				colIdx++
			}
			text := CleanTableCell(extractNodeText(c))
			rs := htmlSpanAttr(c, "rowspan", 200)
			cs := htmlSpanAttr(c, "colspan", 50)
			for dr := 0; dr < rs; dr++ {
				targetRow := rIdx + dr
				// Do not extend rowspan past actual <tr> count unless needed within trNodes
				if targetRow >= len(trNodes) && dr > 0 {
					break
				}
				for dc := 0; dc < cs; dc++ {
					setCell(targetRow, colIdx+dc, text)
				}
				if targetRow > maxRowUsed {
					maxRowUsed = targetRow
				}
			}
			colIdx += cs
			if colIdx > maxCols {
				maxCols = colIdx
			}
		}
		if hasTD && rIdx > maxRowUsed {
			maxRowUsed = rIdx
		}
	}

	if maxCols == 0 || maxRowUsed < 0 {
		return nil
	}

	var rows [][]string
	for r := 0; r <= maxRowUsed; r++ {
		if occupied[r] == nil {
			continue
		}
		rowMax := 0
		for c := 0; c < maxCols; c++ {
			if occupied[r][c] {
				rowMax = c + 1
			}
		}
		if rowMax == 0 {
			continue
		}
		row := make([]string, rowMax)
		for c := 0; c < rowMax; c++ {
			row[c] = grid[r][c]
		}
		rows = append(rows, row)
	}
	return rows
}

func extractNodeText(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && (node.Data == "script" || node.Data == "style") {
			return
		}
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
			b.WriteByte(' ')
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// ReadableText extracts readable text from an HTML string.
func ReadableText(raw string) string {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return raw
	}
	return extractNodeText(doc)
}
