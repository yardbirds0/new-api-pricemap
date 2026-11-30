package kit

import (
	"testing"

	"new-api-pricemap/internal/collectors"
)

func TestParseTimeWindowsAndComplement(t *testing.T) {
	// DeepSeek Chinese footnote
	w1 := ParseTimeWindowsFromText("北京时间周一至周五（不含中国法定节假日）9:00 - 12:00、14:00 - 18:00 为高峰时段")
	if len(w1) != 2 || w1[0] != (TimeWindow{"09:00", "12:00"}) || w1[1] != (TimeWindow{"14:00", "18:00"}) {
		t.Fatalf("unexpected DeepSeek ZH windows: %+v", w1)
	}

	// DeepSeek English footnote
	w2 := ParseTimeWindowsFromText("Peak hours are 01:00 - 04:00 and 06:00 - 10:00 UTC, Monday through Friday")
	if len(w2) != 2 || w2[0] != (TimeWindow{"01:00", "04:00"}) || w2[1] != (TimeWindow{"06:00", "10:00"}) {
		t.Fatalf("unexpected DeepSeek EN windows: %+v", w2)
	}

	// Baidu cross-midnight off-peak
	w3 := ParseTimeWindowsFromText("输入（空闲时段：22:00-次日8:00）")
	comp3 := ComplementDailyWindows(w3)
	if len(comp3) != 1 || comp3[0] != (TimeWindow{"08:00", "22:00"}) {
		t.Fatalf("unexpected Baidu complement: %+v (from %+v)", comp3, w3)
	}

	// SiliconFlow Chinese hour ranges
	w4 := ParseTimeWindowsFromText("费用发生时段: 2点～8点")
	if len(w4) != 1 || w4[0] != (TimeWindow{"02:00", "08:00"}) {
		t.Fatalf("unexpected SiliconFlow offpeak: %+v", w4)
	}
	comp4 := ComplementDailyWindows(w4)
	if len(comp4) != 2 || comp4[0] != (TimeWindow{"00:00", "02:00"}) || comp4[1] != (TimeWindow{"08:00", "24:00"}) {
		t.Fatalf("unexpected SiliconFlow peak complement: %+v", comp4)
	}

	w5 := ParseTimeWindowsFromText("费用发生时段: 0点～2点/8点～24点")
	if len(w5) != 2 || w5[0] != (TimeWindow{"00:00", "02:00"}) || w5[1] != (TimeWindow{"08:00", "24:00"}) {
		t.Fatalf("unexpected SiliconFlow peak parsed directly: %+v", w5)
	}
}

func TestBuildPeakOffpeakScheduleAndMultiplier(t *testing.T) {
	comps := []collectors.ExtractedComponent{
		{Dimension: "input", Amount: "2", UnitSize: "1000000", Unit: "token"},
		{Dimension: "input_offpeak", Amount: "1", UnitSize: "1000000", Unit: "token"},
		{Dimension: "output", Amount: "8", UnitSize: "1000000", Unit: "token"},
		{Dimension: "output_offpeak", Amount: "4", UnitSize: "1000000", Unit: "token"},
		{Dimension: "cache_read", Amount: "0.04", UnitSize: "1000000", Unit: "token"},
		{Dimension: "cache_read_offpeak", Amount: "0.02", UnitSize: "1000000", Unit: "token"},
	}
	mult := ComputeUniformOffpeakMultiplier(comps)
	if mult != "0.5" {
		t.Fatalf("want uniform multiplier 0.5, got %q", mult)
	}

	sched := BuildPeakOffpeakSchedule(ScheduleSpec{
		Timezone:          "Asia/Shanghai",
		PeakDayMode:       "workdays",
		PeakWindows:       []TimeWindow{{"09:00", "12:00"}, {"14:00", "18:00"}},
		ExcludeHolidays:   true,
		CalendarID:        CNPublicHolidaysCalendarID,
		DefaultMultiplier: mult,
		SourceNote:        "test footnote",
	})
	if sched == nil {
		t.Fatal("expected non-nil schedule")
	}
	if sched["timezone"] != "Asia/Shanghai" || sched["calendar_id"] != CNPublicHolidaysCalendarID || sched["default_multiplier"] != "0.5" || sched["exclude_holidays"] != true {
		t.Fatalf("unexpected schedule fields: %+v", sched)
	}
	periods, ok := sched["periods"].([]map[string]any)
	if !ok || len(periods) != 1 || periods[0]["exclude_holidays"] != true {
		t.Fatalf("unexpected periods: %+v", sched["periods"])
	}
}
