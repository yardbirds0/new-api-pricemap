package kit

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors"
)

// TimeWindow represents a half-open local time interval [Start, End) in HH:MM format.
type TimeWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// ScheduleSpec describes a normalized two-tier (peak / off-peak) time-of-day schedule.
type ScheduleSpec struct {
	Timezone          string
	PeakDayMode       string // "everyday", "workdays", "weekends"
	PeakWindows       []TimeWindow
	ExcludeHolidays   bool
	CalendarID        string
	DefaultMultiplier string
	PeakSummary       string
	OffpeakSummary    string
	SourceNote        string
}

const (
	// CNPublicHolidaysCalendarID is the canonical local calendar ID for Chinese statutory holidays.
	CNPublicHolidaysCalendarID = "cn-public-holidays"
)

type minuteSpan struct {
	start int
	end   int
}

// ParseHHMMMinutes parses "HH:MM" (or "H:MM") into minutes since midnight [0, 1440].
func ParseHHMMMinutes(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || h < 0 || h > 24 || m < 0 || m >= 60 {
		return 0, false
	}
	if h == 24 && m > 0 {
		return 0, false
	}
	return h*60 + m, true
}

func formatMinutesHHMM(mins int) string {
	if mins <= 0 {
		return "00:00"
	}
	if mins >= 1440 {
		return "24:00"
	}
	return fmt.Sprintf("%02d:%02d", mins/60, mins%60)
}

func normalizeWindowSpans(windows []TimeWindow) []minuteSpan {
	var spans []minuteSpan
	for _, w := range windows {
		sMin, ok1 := ParseHHMMMinutes(w.Start)
		eMin, ok2 := ParseHHMMMinutes(w.End)
		if !ok1 || !ok2 || sMin == eMin {
			continue
		}
		if sMin < eMin {
			spans = append(spans, minuteSpan{start: sMin, end: eMin})
		} else {
			// Split cross-midnight intervals cleanly into [start, 24:00) and [00:00, end)
			if sMin < 1440 {
				spans = append(spans, minuteSpan{start: sMin, end: 1440})
			}
			if eMin > 0 {
				spans = append(spans, minuteSpan{start: 0, end: eMin})
			}
		}
	}
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].start != spans[j].start {
			return spans[i].start < spans[j].start
		}
		return spans[i].end < spans[j].end
	})
	merged := []minuteSpan{spans[0]}
	for _, cur := range spans[1:] {
		last := &merged[len(merged)-1]
		if cur.start <= last.end {
			if cur.end > last.end {
				last.end = cur.end
			}
		} else {
			merged = append(merged, cur)
		}
	}
	return merged
}

// NormalizeTimeWindows validates, splits cross-midnight windows, sorts, and merges overlaps.
func NormalizeTimeWindows(windows []TimeWindow) []TimeWindow {
	spans := normalizeWindowSpans(windows)
	out := make([]TimeWindow, 0, len(spans))
	for _, sp := range spans {
		out = append(out, TimeWindow{Start: formatMinutesHHMM(sp.start), End: formatMinutesHHMM(sp.end)})
	}
	return out
}

// ComplementDailyWindows returns the exact 24-hour complement of the given time windows.
func ComplementDailyWindows(windows []TimeWindow) []TimeWindow {
	spans := normalizeWindowSpans(windows)
	if len(spans) == 0 {
		return nil
	}
	var comp []TimeWindow
	cursor := 0
	for _, sp := range spans {
		if sp.start > cursor {
			comp = append(comp, TimeWindow{Start: formatMinutesHHMM(cursor), End: formatMinutesHHMM(sp.start)})
		}
		if sp.end > cursor {
			cursor = sp.end
		}
	}
	if cursor < 1440 {
		comp = append(comp, TimeWindow{Start: formatMinutesHHMM(cursor), End: "24:00"})
	}
	return comp
}

var (
	reHHMMRange = regexp.MustCompile(`(?i)(\d{1,2})\s*[:：]\s*(\d{2})\s*(?:[-~～–—至到]|to)\s*(?:次日\s*|next\s+day\s*)?(\d{1,2})\s*[:：]\s*(\d{2})`)
	reHourRange = regexp.MustCompile(`(\d{1,2})\s*(?:点|时)(?:整)?\s*(?:[-~～–—至到])\s*(?:次日\s*)?(\d{1,2})\s*(?:点|时)(?:整)?`)
	reShortHour = regexp.MustCompile(`(?:\b|[^\d:])(\d{1,2})\s*[-~～–—至到]\s*(\d{1,2})\s*(?:点|时)`)
)

// ParseTimeWindowsFromText extracts normalized [Start, End) time intervals from Chinese or English
// schedule descriptions (e.g. "9:00 - 12:00、14:00 - 18:00", "22:00-次日8:00", "0点～2点/8点～24点", "2-8点").
func ParseTimeWindowsFromText(text string) []TimeWindow {
	var found []TimeWindow
	add := func(sh, sm, eh, em int) {
		if sh < 0 || sh > 24 || sm < 0 || sm >= 60 || eh < 0 || eh > 24 || em < 0 || em >= 60 {
			return
		}
		if (sh == 24 && sm > 0) || (eh == 24 && em > 0) {
			return
		}
		start := fmt.Sprintf("%02d:%02d", sh, sm)
		end := fmt.Sprintf("%02d:%02d", eh, em)
		if eh == 0 && em == 0 && (sh > 0 || sm > 0) {
			end = "24:00"
		}
		if start == end {
			return
		}
		found = append(found, TimeWindow{Start: start, End: end})
	}

	for _, m := range reHHMMRange.FindAllStringSubmatch(text, -1) {
		sh, _ := strconv.Atoi(m[1])
		sm, _ := strconv.Atoi(m[2])
		eh, _ := strconv.Atoi(m[3])
		em, _ := strconv.Atoi(m[4])
		add(sh, sm, eh, em)
	}
	if len(found) == 0 {
		for _, m := range reHourRange.FindAllStringSubmatch(text, -1) {
			sh, _ := strconv.Atoi(m[1])
			eh, _ := strconv.Atoi(m[2])
			add(sh, 0, eh, 0)
		}
	}
	if len(found) == 0 {
		for _, m := range reShortHour.FindAllStringSubmatch(text, -1) {
			sh, _ := strconv.Atoi(m[1])
			eh, _ := strconv.Atoi(m[2])
			add(sh, 0, eh, 0)
		}
	}
	return NormalizeTimeWindows(found)
}

// ComputeUniformOffpeakMultiplier computes the exact rational off-peak/peak ratio when all
// present peak/off-peak component pairs share the exact same multiplier. Returns "" otherwise.
func ComputeUniformOffpeakMultiplier(comps []collectors.ExtractedComponent) string {
	rates := map[string]*big.Rat{}
	for _, c := range comps {
		if c.Unit != "" && c.Unit != "token" {
			continue
		}
		amt, ok1 := new(big.Rat).SetString(strings.TrimSpace(c.Amount))
		unitSizeStr := strings.TrimSpace(c.UnitSize)
		if unitSizeStr == "" {
			unitSizeStr = "1000000"
		}
		unit, ok2 := new(big.Rat).SetString(unitSizeStr)
		if !ok1 || !ok2 || amt.Sign() < 0 || unit.Sign() <= 0 {
			continue
		}
		rates[c.Dimension] = new(big.Rat).Quo(amt, unit)
	}

	var common *big.Rat
	for _, base := range []string{"input", "output", "cache_read", "cache_write"} {
		peak := rates[base]
		off := rates[base+"_offpeak"]
		if peak == nil || off == nil || peak.Sign() <= 0 {
			continue
		}
		ratio := new(big.Rat).Quo(off, peak)
		if common == nil {
			common = ratio
		} else if common.Cmp(ratio) != 0 {
			return ""
		}
	}
	if common == nil {
		return ""
	}
	out := common.FloatString(12)
	out = strings.TrimRight(strings.TrimRight(out, "0"), ".")
	if out == "" || out == "-0" {
		return "0"
	}
	return out
}

func formatWindowListSummary(windows []TimeWindow) string {
	if len(windows) == 0 {
		return ""
	}
	// Present wrap-around daily complement cleanly as "22:00–08:00" when it is [00:00, a) + [b, 24:00)
	if len(windows) == 2 && windows[0].Start == "00:00" && windows[1].End == "24:00" {
		return windows[1].Start + "–" + windows[0].End
	}
	parts := make([]string, 0, len(windows))
	for _, w := range windows {
		parts = append(parts, w.Start+"–"+w.End)
	}
	return strings.Join(parts, ", ")
}

// BuildPeakOffpeakSchedule builds the canonical structured schedule object consumed by
// pricing quote evaluation, New API billing expression compilation, and the frontend UI.
func BuildPeakOffpeakSchedule(spec ScheduleSpec) map[string]any {
	tz := strings.TrimSpace(spec.Timezone)
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return nil
	}
	wins := NormalizeTimeWindows(spec.PeakWindows)
	if len(wins) == 0 {
		return nil
	}

	dayMode := strings.TrimSpace(spec.PeakDayMode)
	switch dayMode {
	case "everyday", "workdays", "weekends":
	default:
		dayMode = "everyday"
	}

	peakWindows := make([]map[string]string, 0, len(wins))
	periodRanges := make([][]string, 0, len(wins))
	for _, w := range wins {
		peakWindows = append(peakWindows, map[string]string{"start": w.Start, "end": w.End})
		periodRanges = append(periodRanges, []string{w.Start, w.End})
	}

	tzPrefix := ""
	if tz != "Asia/Shanghai" {
		tzPrefix = tz + " "
	}

	peakSummary := strings.TrimSpace(spec.PeakSummary)
	if peakSummary == "" {
		dayLabel := "每天 "
		if dayMode == "workdays" {
			dayLabel = "工作日 "
		} else if dayMode == "weekends" {
			dayLabel = "周末 "
		}
		peakSummary = tzPrefix + dayLabel + formatWindowListSummary(wins)
		if spec.ExcludeHolidays {
			peakSummary += "（不含法定节假日）"
		}
	}

	offpeakSummary := strings.TrimSpace(spec.OffpeakSummary)
	if offpeakSummary == "" {
		switch {
		case dayMode == "workdays" && spec.ExcludeHolidays:
			offpeakSummary = "其余时段（含周末及法定节假日全天）"
		case dayMode == "workdays":
			offpeakSummary = "其余时段（含周末全天）"
		case dayMode == "weekends":
			offpeakSummary = "其余时段（含工作日全天）"
		case spec.ExcludeHolidays:
			offpeakSummary = "其余时段（含法定节假日全天）"
		default:
			if comp := ComplementDailyWindows(wins); len(comp) > 0 {
				offpeakSummary = "其余时段 " + formatWindowListSummary(comp)
			} else {
				offpeakSummary = "其余时段"
			}
		}
	}

	period := map[string]any{
		"name":       "peak",
		"ranges":     periodRanges,
		"multiplier": "1",
	}
	if dayMode == "workdays" {
		period["weekdays"] = []int{1, 2, 3, 4, 5}
	} else if dayMode == "weekends" {
		period["weekdays"] = []int{0, 6}
	}
	if spec.ExcludeHolidays {
		period["exclude_holidays"] = true
	}

	sched := map[string]any{
		"timezone":        tz,
		"peak_summary":    peakSummary,
		"offpeak_summary": offpeakSummary,
		"peak_day_mode":   dayMode,
		"peak_windows":    peakWindows,
		"periods":         []map[string]any{period},
	}
	if spec.ExcludeHolidays {
		sched["exclude_holidays"] = true
		if calID := strings.TrimSpace(spec.CalendarID); calID != "" {
			sched["calendar_id"] = calID
		}
	}
	if mult := strings.TrimSpace(spec.DefaultMultiplier); mult != "" {
		sched["default_multiplier"] = mult
	}
	if note := strings.TrimSpace(spec.SourceNote); note != "" {
		sched["source_note"] = note
	}
	return sched
}
