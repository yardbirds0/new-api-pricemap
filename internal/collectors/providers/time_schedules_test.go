package providers

import (
	"testing"

	"new-api-pricemap/internal/collectors/kit"
)

func TestDeepSeekParseScheduleZHAndENFootnotes(t *testing.T) {
	zhDoc := `# 模型 & 价格

| 模型 | 模型 | 模型 | deepseek-flash(1) | deepseek-v4-pro |
| --- | --- | --- | --- | --- |
| 模型版本 | 模型版本 | 模型版本 | DeepSeek-V4.1-Flash-1017 | DeepSeek-V4-Pro-0813 |
| 价格(2) | 百万tokens输入 / （缓存命中） | 空闲时段 | 0.02元 | 0.15元 |
| 价格(2) | 百万tokens输入 / （缓存命中） | 高峰时段 | 0.04元 | 0.30元 |
| 价格(2) | 百万tokens输入 / （缓存未命中） | 空闲时段 | 1元 | 4.5元 |
| 价格(2) | 百万tokens输入 / （缓存未命中） | 高峰时段 | 2元 | 9.0元 |
| 价格(2) | 百万tokens输出 | 空闲时段 | 4元 | 13.5元 |
| 价格(2) | 百万tokens输出 | 高峰时段 | 8元 | 27.0元 |

(2) 空闲时段价格为高峰时段价格的一半。北京时间周一至周五（不含中国法定节假日）9:00 - 12:00、14:00 - 18:00 为高峰时段；其余时段，包括周末及中国法定节假日全天均为空闲时段。
`
	p := &DeepSeekProvider{}
	models, err := p.Parse(zhDoc, "https://api-docs.deepseek.com/zh-cn/quick_start/pricing.md")
	if err != nil || len(models) != 2 {
		t.Fatalf("ZH parse failed: len=%d err=%v", len(models), err)
	}
	sched := models[0].Schedule
	if sched == nil {
		t.Fatal("expected parsed ZH schedule")
	}
	if sched["timezone"] != "Asia/Shanghai" || sched["peak_day_mode"] != "workdays" || sched["exclude_holidays"] != true || sched["calendar_id"] != kit.CNPublicHolidaysCalendarID || sched["default_multiplier"] != "0.5" {
		t.Fatalf("unexpected ZH schedule: %+v", sched)
	}
	wins, _ := sched["peak_windows"].([]map[string]string)
	if len(wins) != 2 || wins[0]["start"] != "09:00" || wins[0]["end"] != "12:00" || wins[1]["start"] != "14:00" || wins[1]["end"] != "18:00" {
		t.Fatalf("unexpected ZH windows: %+v", wins)
	}

	enDoc := `# Models & Pricing

| MODEL | MODEL | MODEL | deepseek-flash |
| --- | --- | --- | --- |
| PRICING(2) | 1M INPUT TOKENS / (CACHE HIT) | OFF-PEAK | $0.003 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE HIT) | PEAK | $0.006 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | OFF-PEAK | $0.15 |
| PRICING(2) | 1M INPUT TOKENS / (CACHE MISS) | PEAK | $0.3 |
| PRICING(2) | 1M OUTPUT TOKENS | OFF-PEAK | $0.6 |
| PRICING(2) | 1M OUTPUT TOKENS | PEAK | $1.2 |

(2) Off-peak rates are half of the peak rates. Peak hours are 01:00 - 04:00 and 06:00 - 10:00 UTC, Monday through Friday, excluding Chinese public holidays. All other hours are off-peak, including weekends and Chinese public holidays in full.
`
	enModels, err := p.Parse(enDoc, "https://api-docs.deepseek.com/quick_start/pricing.md")
	if err != nil || len(enModels) != 1 {
		t.Fatalf("EN parse failed: len=%d err=%v", len(enModels), err)
	}
	enSched := enModels[0].Schedule
	if enSched == nil || enSched["timezone"] != "UTC" || enSched["peak_day_mode"] != "workdays" || enSched["exclude_holidays"] != true || enSched["calendar_id"] != kit.CNPublicHolidaysCalendarID || enSched["default_multiplier"] != "0.5" {
		t.Fatalf("unexpected EN schedule: %+v", enSched)
	}
	enWins, _ := enSched["peak_windows"].([]map[string]string)
	if len(enWins) != 2 || enWins[0]["start"] != "01:00" || enWins[0]["end"] != "04:00" || enWins[1]["start"] != "06:00" || enWins[1]["end"] != "10:00" {
		t.Fatalf("unexpected EN windows: %+v", enWins)
	}
}

func TestBaiduSiliconFlowBaichuanTencentDynamicSchedules(t *testing.T) {
	// 1. Baidu Qianfan parses time window from subItem cell
	baiduHTML := `<table>
		<tr><th>模型名称</th><th>版本名称</th><th>计费项</th><th>在线推理单价(元/百万tokens)</th></tr>
		<tr><td>DeepSeek-V4</td><td>deepseek-v4</td><td>输入（高峰时段：8:00-22:00）</td><td>2</td></tr>
		<tr><td>DeepSeek-V4</td><td>deepseek-v4</td><td>输入（空闲时段：22:00-次日8:00）</td><td>1</td></tr>
		<tr><td>DeepSeek-V4</td><td>deepseek-v4</td><td>输出（高峰时段：8:00-22:00）</td><td>8</td></tr>
		<tr><td>DeepSeek-V4</td><td>deepseek-v4</td><td>输出（空闲时段：22:00-次日8:00）</td><td>4</td></tr>
	</table>`
	bm, err := (&BaiduQianfanProvider{}).Parse(baiduHTML, "https://cloud.baidu.com/doc/qianfan/s/wmh4sv6ya")
	if err != nil || len(bm) != 1 || bm[0].Schedule == nil {
		t.Fatalf("Baidu parse failed: %+v %v", bm, err)
	}
	if bm[0].Schedule["default_multiplier"] != "0.5" || bm[0].Schedule["peak_day_mode"] != "everyday" {
		t.Fatalf("unexpected Baidu schedule: %+v", bm[0].Schedule)
	}
	bw, _ := bm[0].Schedule["peak_windows"].([]map[string]string)
	if len(bw) != 1 || bw[0]["start"] != "08:00" || bw[0]["end"] != "22:00" {
		t.Fatalf("unexpected Baidu windows: %+v", bw)
	}

	// 2. SiliconFlow parses Chinese "2点～8点" and "0点～2点/8点～24点"
	sfBody := `pricingApiItems:[
		{"playgroundName":"deepseek-ai/DeepSeek-V4","skuName":"deepseek-ai/DeepSeek-V4","componentCode":"input","coordinateDesc":"费用发生时段: 0点～2点/8点～24点","realTimePriceCnyUnit":"2","unitZhCnName":"百万Token"},
		{"playgroundName":"deepseek-ai/DeepSeek-V4","skuName":"deepseek-ai/DeepSeek-V4","componentCode":"input","coordinateDesc":"费用发生时段: 2点～8点","realTimePriceCnyUnit":"1","unitZhCnName":"百万Token"},
		{"playgroundName":"deepseek-ai/DeepSeek-V4","skuName":"deepseek-ai/DeepSeek-V4","componentCode":"output","coordinateDesc":"费用发生时段: 0点～2点/8点～24点","realTimePriceCnyUnit":"8","unitZhCnName":"百万Token"},
		{"playgroundName":"deepseek-ai/DeepSeek-V4","skuName":"deepseek-ai/DeepSeek-V4","componentCode":"output","coordinateDesc":"费用发生时段: 2点～8点","realTimePriceCnyUnit":"4","unitZhCnName":"百万Token"}
	]`
	sm, err := (&SiliconFlowProvider{}).Parse(sfBody, "https://www.siliconflow.cn/pricing")
	if err != nil || len(sm) != 1 || sm[0].Schedule == nil {
		t.Fatalf("SiliconFlow parse failed: %+v %v", sm, err)
	}
	if sm[0].Schedule["default_multiplier"] != "0.5" {
		t.Fatalf("unexpected SiliconFlow schedule: %+v", sm[0].Schedule)
	}
	sw, _ := sm[0].Schedule["peak_windows"].([]map[string]string)
	if len(sw) != 2 || sw[0]["start"] != "00:00" || sw[0]["end"] != "02:00" || sw[1]["start"] != "08:00" || sw[1]["end"] != "24:00" {
		t.Fatalf("unexpected SiliconFlow windows: %+v", sw)
	}

	// 3. Baichuan parses 00:00-08:00 offpeak and 08:00-24:00 peak
	bcHTML := `<table>
		<tr><th>模型</th><th>单价</th></tr>
		<tr><td>Baichuan4-Turbo</td><td>00:00-08:00 0.005元/千tokens；08:00-24:00 0.015元/千tokens</td></tr>
	</table>`
	bcm, err := (&BaichuanProvider{}).Parse(bcHTML, "https://platform.baichuan-ai.com/prices")
	if err != nil || len(bcm) != 1 || bcm[0].Schedule == nil {
		t.Fatalf("Baichuan parse failed: %+v %v", bcm, err)
	}
	bcw, _ := bcm[0].Schedule["peak_windows"].([]map[string]string)
	if len(bcw) != 1 || bcw[0]["start"] != "08:00" || bcw[0]["end"] != "24:00" {
		t.Fatalf("unexpected Baichuan windows: %+v", bcw)
	}

	// 4. Tencent Hunyuan parses off-peak cell time windows into Schedule
	tcHTML := `<table>
		<tr><th>模型名称</th><th>调用参数</th><th>时段</th><th>输入单价(元/百万tokens)</th><th>输出单价(元/百万tokens)</th></tr>
		<tr><td>混元 4</td><td>hy4</td><td>高峰时段（08:00-24:00）</td><td>6</td><td>18</td></tr>
		<tr><td>混元 4</td><td>hy4</td><td>空闲时段（00:00-08:00）</td><td>3</td><td>9</td></tr>
	</table>`
	tcm, err := (&TencentHunyuanProvider{}).Parse(tcHTML, "https://cloud.tencent.com/document/product/1823/130055")
	if err != nil || len(tcm) != 1 || tcm[0].Schedule == nil {
		t.Fatalf("Tencent parse failed: %+v %v", tcm, err)
	}
	if tcm[0].Schedule["default_multiplier"] != "0.5" {
		t.Fatalf("unexpected Tencent schedule: %+v", tcm[0].Schedule)
	}
	tcw, _ := tcm[0].Schedule["peak_windows"].([]map[string]string)
	if len(tcw) != 1 || tcw[0]["start"] != "08:00" || tcw[0]["end"] != "24:00" {
		t.Fatalf("unexpected Tencent windows: %+v", tcw)
	}
}
