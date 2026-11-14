package kit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reISODateFull      = regexp.MustCompile(`\b(202[0-9])-(\d{1,2})-(\d{1,2})\b`)
	reISODateYM        = regexp.MustCompile(`\b(202[0-9])-(\d{2})\b`)
	reSuffixYYYYMMDD   = regexp.MustCompile(`-(202\d)(\d{2})(\d{2})(?:$|-|:)`)
	reSuffixYYYYMMDD2  = regexp.MustCompile(`-(202\d)-(\d{2})-(\d{2})(?:$|-|:)`)
	reSuffixMMYYYY     = regexp.MustCompile(`-(0[1-9]|1[0-2])-(202\d)(?:$|-|:)`)
	reSuffixYYYYMM     = regexp.MustCompile(`-(202\d)-(0[1-9]|1[0-2])(?:$|-|:)`)
	reEnglishMDY       = regexp.MustCompile(`(?i)\b(Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:t(?:ember)?)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)\s+(\d{1,2})(?:st|nd|rd|th)?(?:,?\s+(202\d))?\b`)
	reEnglishMY        = regexp.MustCompile(`(?i)\b(Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:t(?:ember)?)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?),?\s+(202\d)\b`)
	reChineseYMD       = regexp.MustCompile(`(202\d)\s*年\s*(\d{1,2})\s*月\s*(\d{1,2})\s*日`)
	reChineseYM        = regexp.MustCompile(`(202\d)\s*年\s*(\d{1,2})\s*月`)
	reBacktickModel    = regexp.MustCompile("`([a-zA-Z0-9][a-zA-Z0-9._:-]{2,80})`")
	reMonthWordHeading = regexp.MustCompile(`(?i)^#{2,4}\s+(Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:t(?:ember)?)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)(?:\s+(\d{1,2}))?(?:,?\s+(202\d))?`)
	reChineseHeading   = regexp.MustCompile(`^(?:#{2,4}|\*\*)\s*(202\d)\s*年\s*(\d{1,2})\s*月(?:\s*(\d{1,2})\s*日)?`)
)

var monthMap = map[string]int{
	"jan": 1, "january": 1,
	"feb": 2, "february": 2,
	"mar": 3, "march": 3,
	"apr": 4, "april": 4,
	"may": 5,
	"jun": 6, "june": 6,
	"jul": 7, "july": 7,
	"aug": 8, "august": 8,
	"sep": 9, "sept": 9, "september": 9,
	"oct": 10, "october": 10,
	"nov": 11, "november": 11,
	"dec": 12, "december": 12,
}

func validYMD(y, m, d int) (string, bool) {
	if y < 2020 || y > 2035 || m < 1 || m > 12 || d < 1 || d > 31 {
		return "", false
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if t.Year() != y || int(t.Month()) != m || t.Day() != d {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d-%02d", y, m, d), true
}

func validYM(y, m int) (string, bool) {
	if y < 2020 || y > 2035 || m < 1 || m > 12 {
		return "", false
	}
	return fmt.Sprintf("%04d-%02d", y, m), true
}

// NormalizeReleaseDate converts a documented date string into YYYY-MM-DD or YYYY-MM.
// Returns empty string if the input cannot be parsed cleanly without guessing.
func NormalizeReleaseDate(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if m := reISODateFull.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(y, mo, d); ok {
			return out
		}
	}
	if m := reChineseYMD.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(y, mo, d); ok {
			return out
		}
	}
	if m := reEnglishMDY.FindStringSubmatch(s); m != nil && m[3] != "" {
		mo := monthMap[strings.ToLower(m[1])]
		d, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(y, mo, d); ok {
			return out
		}
	}
	if m := reISODateYM.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		if out, ok := validYM(y, mo); ok {
			return out
		}
	}
	if m := reChineseYM.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		if out, ok := validYM(y, mo); ok {
			return out
		}
	}
	if m := reEnglishMY.FindStringSubmatch(s); m != nil {
		mo := monthMap[strings.ToLower(m[1])]
		y, _ := strconv.Atoi(m[2])
		if out, ok := validYM(y, mo); ok {
			return out
		}
	}
	return ""
}

// ExtractDateFromModelID extracts unambiguous 4-digit year release dates embedded directly in a model ID.
// Short 4-digit codes like -0613 or -2508 are intentionally NOT guessed here because vendors conflict on MMDD vs YYMM.
func ExtractDateFromModelID(modelID string) string {
	id := strings.TrimSpace(modelID)
	if id == "" {
		return ""
	}
	if m := reSuffixYYYYMMDD2.FindStringSubmatch(id); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(y, mo, d); ok {
			return out
		}
	}
	if m := reSuffixYYYYMMDD.FindStringSubmatch(id); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(y, mo, d); ok {
			return out
		}
	}
	if m := reSuffixMMYYYY.FindStringSubmatch(id); m != nil {
		mo, _ := strconv.Atoi(m[1])
		y, _ := strconv.Atoi(m[2])
		if out, ok := validYM(y, mo); ok {
			return out
		}
	}
	if m := reSuffixYYYYMM.FindStringSubmatch(id); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		if out, ok := validYM(y, mo); ok {
			return out
		}
	}
	return ""
}

// MergeReleaseDate picks the most informative earlier release date when combining changelog findings:
// - Existing earlier YYYY-MM-DD wins over later YYYY-MM-DD (preferring initial release over later updates/deprecations).
// - Full YYYY-MM-DD refines YYYY-MM of the exact same month (e.g. 2026-06 + 2026-06-15 -> 2026-06-15).
func MergeReleaseDate(existing, candidate string) string {
	cand := NormalizeReleaseDate(candidate)
	if cand == "" {
		return strings.TrimSpace(existing)
	}
	cur := strings.TrimSpace(existing)
	if cur == "" {
		return cand
	}
	if len(cur) == 7 && len(cand) == 10 && strings.HasPrefix(cand, cur+"-") {
		return cand
	}
	if len(cand) == 7 && len(cur) == 10 && strings.HasPrefix(cur, cand+"-") {
		return cur
	}
	if cand < cur {
		return cand
	}
	return cur
}

func isDeprecationContext(text string) bool {
	l := strings.ToLower(text)
	for _, marker := range []string{
		"deprecation of", "deprecated", "shut down", "shutting down",
		"retired", "retirement", "retiring", "sunset", "will automatically route",
		"end of life", "discontinued", "下线通知", "即将下线", "停止服务",
	} {
		if strings.Contains(l, marker) {
			return true
		}
	}
	return false
}

// ParseEnglishReleaseNotes extracts model release dates from dated Markdown sections like Anthropic or Gemini changelogs.
func ParseEnglishReleaseNotes(body string, knownAliases ...map[string]string) map[string]string {
	out := map[string]string{}
	var aliasMap map[string]string
	if len(knownAliases) > 0 {
		aliasMap = knownAliases[0]
	}

	activeYear := 0
	activeDate := ""
	lines := strings.Split(body, "\n")

	var blockLines []string
	flushBlock := func() {
		if activeDate == "" || len(blockLines) == 0 {
			blockLines = nil
			return
		}
		block := strings.Join(blockLines, " ")
		if isDeprecationContext(block) && !strings.Contains(strings.ToLower(block), "released ") && !strings.Contains(strings.ToLower(block), "launched ") {
			blockLines = nil
			return
		}
		// Prefer explicit release markers or backticked model IDs inside release bullet
		for _, m := range reBacktickModel.FindAllStringSubmatch(block, -1) {
			id := strings.ToLower(strings.TrimSpace(m[1]))
			if !IsValidModelID(id) || strings.HasPrefix(id, "v1/") || strings.Contains(id, "beta") && strings.Contains(id, "header") {
				continue
			}
			// Must look like a model slug (contains digit or known family prefix) and have release/availability/GA intent
			lowerBlock := strings.ToLower(block)
			if strings.Contains(lowerBlock, "releas") || strings.Contains(lowerBlock, "launch") ||
				strings.Contains(lowerBlock, "introduc") || strings.Contains(lowerBlock, "generally available") ||
				strings.Contains(lowerBlock, "is now available") || strings.Contains(lowerBlock, "are now available") ||
				strings.Contains(lowerBlock, "available on the") || strings.Contains(lowerBlock, "model:") {
				out[id] = MergeReleaseDate(out[id], activeDate)
			}
		}
		if len(aliasMap) > 0 {
			lowerBlock := strings.ToLower(block)
			if strings.Contains(lowerBlock, "releas") || strings.Contains(lowerBlock, "launch") ||
				strings.Contains(lowerBlock, "introduc") || strings.Contains(lowerBlock, "available") {
				for phrase, id := range aliasMap {
					if strings.Contains(lowerBlock, strings.ToLower(phrase)) {
						out[id] = MergeReleaseDate(out[id], activeDate)
					}
				}
			}
		}
		blockLines = nil
	}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if m := reMonthWordHeading.FindStringSubmatch(line); m != nil {
			flushBlock()
			mo := monthMap[strings.ToLower(m[1])]
			if m[3] != "" {
				y, _ := strconv.Atoi(m[3])
				activeYear = y
				if m[2] != "" {
					d, _ := strconv.Atoi(m[2])
					if dt, ok := validYMD(y, mo, d); ok {
						activeDate = dt
					}
				} else if ym, ok := validYM(y, mo); ok {
					activeDate = ym
				}
			} else if m[2] != "" && activeYear > 0 {
				d, _ := strconv.Atoi(m[2])
				if dt, ok := validYMD(activeYear, mo, d); ok {
					activeDate = dt
				}
			} else if activeYear > 0 {
				if ym, ok := validYM(activeYear, mo); ok {
					activeDate = ym
				}
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "- ") {
			flushBlock()
		}
		if line != "" {
			blockLines = append(blockLines, line)
		}
	}
	flushBlock()
	return out
}

// ParseChineseReleaseNotes parses release-note docs with Chinese date headings (e.g., "## 2026 年 6 月 1 日" or "**2026年10月**").
func ParseChineseReleaseNotes(body string, idRegex *regexp.Regexp) map[string]string {
	out := map[string]string{}
	activeDate := ""
	lines := strings.Split(body, "\n")
	var block []string

	flush := func() {
		if activeDate == "" || len(block) == 0 {
			block = nil
			return
		}
		text := strings.Join(block, " ")
		if isDeprecationContext(text) && !strings.Contains(text, "发布") && !strings.Contains(text, "上线") {
			block = nil
			return
		}
		for _, m := range reBacktickModel.FindAllStringSubmatch(text, -1) {
			id := strings.TrimSpace(m[1])
			if IsValidModelID(id) {
				out[id] = MergeReleaseDate(out[id], activeDate)
			}
		}
		if idRegex != nil {
			for _, m := range idRegex.FindAllStringSubmatch(text, -1) {
				id := strings.TrimSpace(m[1])
				if IsValidModelID(id) {
					out[id] = MergeReleaseDate(out[id], activeDate)
				}
			}
		}
		block = nil
	}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if m := reChineseHeading.FindStringSubmatch(line); m != nil {
			flush()
			y, _ := strconv.Atoi(m[1])
			mo, _ := strconv.Atoi(m[2])
			if m[3] != "" {
				d, _ := strconv.Atoi(m[3])
				if dt, ok := validYMD(y, mo, d); ok {
					activeDate = dt
				}
			} else if ym, ok := validYM(y, mo); ok {
				activeDate = ym
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "### ") {
			flush()
		}
		if line != "" {
			block = append(block, line)
		}
	}
	flush()
	return out
}

var reGenericSectionDate = regexp.MustCompile(`(?i)(?:^|\b)(202\d-\d{1,2}-\d{1,2}|202\d\s*年\s*\d{1,2}\s*月(?:\s*\d{1,2}\s*日)?|(?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:t(?:ember)?)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)\s+\d{1,2},?\s+202\d)\b`)

// ParseChangelogForModelIDs scans structured HTML or Markdown release notes for date markers
// paired with any known model IDs for sources without a bespoke ReleaseDateProvider.
func ParseChangelogForModelIDs(body string, knownModelIDs []string) map[string]string {
	out := map[string]string{}
	if len(knownModelIDs) == 0 {
		return out
	}
	text := body
	if strings.Contains(body, "<html") || strings.Contains(body, "<h2") || strings.Contains(body, "<p>") {
		text = ReadableText(body)
	}
	lowerIDs := make([]string, 0, len(knownModelIDs))
	seenID := map[string]bool{}
	for _, id := range knownModelIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed != "" && !seenID[strings.ToLower(trimmed)] {
			seenID[strings.ToLower(trimmed)] = true
			lowerIDs = append(lowerIDs, strings.ToLower(trimmed))
		}
	}

	locs := reGenericSectionDate.FindAllStringSubmatchIndex(text, -1)
	for i, loc := range locs {
		dt := NormalizeReleaseDate(text[loc[2]:loc[3]])
		if dt == "" {
			continue
		}
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		if end-loc[1] > 4000 {
			end = loc[1] + 4000
		}
		chunk := strings.ToLower(text[loc[1]:end])
		if isDeprecationContext(chunk) && !strings.Contains(chunk, "releas") && !strings.Contains(chunk, "发布") && !strings.Contains(chunk, "上线") {
			continue
		}
		for _, id := range lowerIDs {
			if strings.Contains(chunk, id) {
				out[id] = MergeReleaseDate(out[id], dt)
			}
		}
	}
	return out
}
