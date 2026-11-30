package app

import (
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
)

func decimal(v any) (*big.Rat, error) {
	s := ""
	if v != nil {
		s = fmt.Sprint(v)
	}
	if strings.ContainsAny(s, "eE/") {
		return nil, bad("请使用普通十进制字符串（不支持科学计数法或分数）")
	}
	n, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, bad("十进制数字格式无效：" + s)
	}
	return n, nil
}
func amount(n *big.Rat) string {
	s := n.FloatString(12)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}
func validatePrice(d Object) error {
	for _, k := range []string{"model_id", "provider_id", "currency", "basis"} {
		if str(d, k) == "" {
			return bad("缺少价格必填字段：" + k)
		}
	}
	basis := str(d, "basis")
	if basis != "official" && basis != "channel" && basis != "retail" {
		return bad("价格基准 basis 必须为 official、channel 或 retail")
	}
	items := array(d, "components")
	if len(items) == 0 {
		return bad("请提供价格分项 components（未知价格不得填为 0）")
	}
	seen := map[string]bool{}
	for _, v := range items {
		m, ok := v.(map[string]any)
		if !ok {
			return bad("价格分项格式无效")
		}
		c := Object(m)
		dim := str(c, "dimension")
		if dim == "" || seen[dim] {
			return bad("计费维度 dimension 不能为空且不能重复")
		}
		seen[dim] = true
		n, e := decimal(c["amount"])
		if e != nil || n.Sign() < 0 {
			return bad("分项单价 amount 必须为非负十进制数")
		}
		u, e := decimal(c["unit_size"])
		if e != nil || u.Sign() <= 0 {
			return bad("计费步长 unit_size 必须为正数")
		}
		if str(c, "unit") == "" {
			return bad("请填写计费单位 unit")
		}
	}
	if sch := object(d, "schedule"); len(sch) > 0 {
		if _, e := time.LoadLocation(str(sch, "timezone")); e != nil {
			return bad("请填写有效的分时计费时区")
		}
		for _, v := range array(sch, "periods") {
			m, ok := v.(map[string]any)
			if !ok {
				return bad("分时时段格式无效")
			}
			p := Object(m)
			n, e := decimal(p["multiplier"])
			if e != nil || n.Sign() < 0 {
				return bad("分时折扣系数 multiplier 必须为非负十进制数")
			}
			for _, x := range array(p, "ranges") {
				pair, ok := x.([]any)
				if !ok || len(pair) != 2 {
					return bad("时段区间格式必须为 [HH:MM, HH:MM]")
				}
				start, e1 := time.Parse("15:04", fmt.Sprint(pair[0]))
				end, e2 := time.Parse("15:04", fmt.Sprint(pair[1]))
				if e1 != nil || (fmt.Sprint(pair[1]) != "24:00" && (e2 != nil || !start.Before(end))) {
					return bad("时段区间必须为有效的不跨零点时间范围")
				}
			}
		}
		for _, v := range array(sch, "peak_windows") {
			m, ok := v.(map[string]any)
			if !ok {
				return bad("高峰窗口 peak_windows 格式无效")
			}
			w := Object(m)
			startStr, endStr := str(w, "start"), str(w, "end")
			if _, e1 := time.Parse("15:04", startStr); e1 != nil {
				return bad("高峰窗口开始时间必须为 HH:MM")
			}
			if endStr != "24:00" {
				if _, e2 := time.Parse("15:04", endStr); e2 != nil {
					return bad("高峰窗口结束时间必须为 HH:MM 或 24:00")
				}
			}
		}
	}
	return nil
}
func (a *App) pricing(r *http.Request, p []string) (any, error) {
	if len(p) == 2 && p[1] == "exchange-rate" {
		if r.Method == http.MethodGet {
			return a.getExchangeRate()
		}
		if r.Method == http.MethodPut {
			var d Object
			if e := decode(r, &d); e != nil {
				return nil, e
			}
			return a.saveManualExchangeRate(d)
		}
		return nil, &APIError{405, "method_not_allowed", "仅支持 GET 或 PUT 请求", nil}
	}
	if len(p) == 3 && p[1] == "exchange-rate" && p[2] == "refresh" {
		if r.Method != http.MethodPost {
			return nil, &APIError{405, "method_not_allowed", "仅支持 POST 请求", nil}
		}
		return a.refreshExchangeRate(r.Context())
	}
	if len(p) == 2 && p[1] == "openrouter-crosscheck" {
		if r.Method != http.MethodGet {
			return nil, &APIError{405, "method_not_allowed", "仅支持 GET 请求", nil}
		}
		q := r.URL.Query()
		return a.openRouterCrossCheck(
			strings.TrimSpace(q.Get("source_id")),
			strings.EqualFold(q.Get("include_legacy"), "true") || q.Get("include_legacy") == "1",
			strings.EqualFold(q.Get("include_stale"), "true") || q.Get("include_stale") == "1",
		)
	}
	if len(p) == 2 && p[1] == "openrouter-conflicts" {
		if r.Method != http.MethodGet {
			return nil, &APIError{405, "method_not_allowed", "仅支持 GET 请求", nil}
		}
		q := r.URL.Query()
		return a.getOpenRouterConflicts(
			strings.TrimSpace(q.Get("source_id")),
			strings.EqualFold(q.Get("include_resolved"), "true") || q.Get("include_resolved") == "1",
		)
	}
	if len(p) == 3 && p[1] == "openrouter-conflicts" && p[2] == "resolve" {
		if r.Method != http.MethodPost {
			return nil, &APIError{405, "method_not_allowed", "仅支持 POST 请求", nil}
		}
		var d Object
		if e := decode(r, &d); e != nil {
			return nil, e
		}
		return a.resolveOpenRouterConflict(d)
	}
	if r.Method != "POST" || len(p) != 2 {
		return nil, ErrNotFound
	}
	var d Object
	if e := decode(r, &d); e != nil {
		return nil, e
	}
	switch p[1] {
	case "sales-plan":
		return a.buildSalesPlan(d)
	case "sales-preview":
		return a.previewSalesPlan(r.Context(), d)
	case "quote":
		return a.quote(d)
	case "new-api-config":
		return a.compilePrice(d)
	}
	return nil, ErrNotFound
}
func (a *App) quote(d Object) (any, error) {
	var price Object
	if id := str(d, "price_id"); id != "" {
		r, e := a.store.Get("prices", id)
		if e != nil {
			return nil, e
		}
		price = r.Data
	} else {
		price = object(d, "price")
	}
	if e := validatePrice(price); e != nil {
		return nil, e
	}
	at := time.Now()
	if s := str(d, "at"); s != "" {
		var e error
		at, e = time.Parse(time.RFC3339, s)
		if e != nil {
			return nil, bad("时间参数 at 必须为带时区的 RFC3339 格式")
		}
	}
	if e := priceActiveAt(price, at); e != nil {
		return nil, e
	}
	conditions := object(price, "conditions")
	for _, k := range []string{"region", "service_tier", "mode"} {
		if want := str(conditions, k); want != "" && str(d, k) != want {
			return nil, bad("试算请求需指定匹配的计费条件：" + k)
		}
	}
	usage := clone(object(d, "usage"))
	if min := integer(conditions, "context_min"); min > 0 && integer(d, "context_tokens") < min {
		return nil, bad("上下文长度低于该阶梯价目的下限")
	}
	if max := integer(conditions, "context_max"); max > 0 && integer(d, "context_tokens") > max {
		return nil, bad("上下文长度超出该阶梯价目的上限")
	}
	if boolean(d, "input_includes_cache") {
		input, e := decimal(usage["input"])
		if e != nil {
			return nil, e
		}
		for key, v := range usage {
			if strings.HasPrefix(key, "cache_") {
				n, e := decimal(v)
				if e != nil {
					return nil, e
				}
				input.Sub(input, n)
			}
		}
		if input.Sign() < 0 {
			return nil, bad("缓存用量超过了包含缓存在内的输入总用量")
		}
		usage["input"] = amount(input)
	}
	multiplier, period, e := a.scheduleMultiplier(object(price, "schedule"), at)
	if e != nil {
		return nil, e
	}
	compList := array(price, "components")
	offpeakByBase := map[string]Object{}
	for _, v := range compList {
		c := Object(v.(map[string]any))
		dim := str(c, "dimension")
		if strings.HasSuffix(dim, "_offpeak") {
			offpeakByBase[strings.TrimSuffix(dim, "_offpeak")] = c
		}
	}
	isOffpeakPeriod := len(object(price, "schedule")) > 0 && period != "peak" && period != "standard"
	dims := map[string]bool{}
	lines := []Object{}
	total := new(big.Rat)
	for _, v := range compList {
		c := Object(v.(map[string]any))
		dim := str(c, "dimension")
		if strings.HasSuffix(dim, "_offpeak") {
			continue
		}
		dims[dim] = true
		quantity := new(big.Rat)
		if raw, ok := usage[dim]; ok {
			quantity, e = decimal(raw)
			if e != nil || quantity.Sign() < 0 {
				return nil, bad("计费维度用量不能为负数：" + dim)
			}
		}
		activeComp := c
		useExplicitOffpeak := false
		if isOffpeakPeriod && !boolean(c, "schedule_exempt") {
			if offComp, ok := offpeakByBase[dim]; ok {
				activeComp = offComp
				useExplicitOffpeak = true
			}
		}
		rate, _ := decimal(activeComp["amount"])
		size, _ := decimal(activeComp["unit_size"])
		line := new(big.Rat).Quo(new(big.Rat).Mul(quantity, rate), size)
		applied := new(big.Rat).SetInt64(1)
		if !boolean(c, "schedule_exempt") && !useExplicitOffpeak {
			applied = multiplier
			line.Mul(line, applied)
		}
		total.Add(total, line)
		lines = append(lines, Object{"dimension": dim, "quantity": amount(quantity), "unit": activeComp["unit"], "rate": activeComp["amount"], "unit_size": activeComp["unit_size"], "multiplier": amount(applied), "subtotal": amount(line)})
	}
	for k, v := range usage {
		n, e := decimal(v)
		if e != nil {
			return nil, e
		}
		if n.Sign() < 0 {
			return nil, bad("用量不能为负数")
		}
		if !dims[k] && n.Sign() != 0 {
			return nil, bad("当前价目缺少对应计费维度：" + k)
		}
	}
	subtotal := amount(total)
	for _, key := range []string{"markup_multiplier", "group_multiplier"} {
		if v, ok := d[key]; ok {
			n, e := decimal(v)
			if e != nil || n.Sign() < 0 {
				return nil, bad("无效的倍率参数：" + key)
			}
			total.Mul(total, n)
		}
	}
	currency := str(price, "currency")
	if fx, ok := d["fx_rate"]; ok {
		n, e := decimal(fx)
		if e != nil || n.Sign() <= 0 || str(d, "target_currency") == "" {
			return nil, bad("请提供大于 0 的汇率 fx_rate 与目标币种 target_currency")
		}
		total.Mul(total, n)
		currency = str(d, "target_currency")
	}
	return Object{"amount": amount(total), "currency": currency, "source_amount": subtotal, "source_currency": price["currency"], "at": at.Format(time.RFC3339), "period": period, "lines": lines, "kind": "estimate", "stale": boolean(price, "stale"), "observed_at": price["observed_at"], "evidence_ids": price["evidence_ids"], "rounding": "12 decimal places; exact rational arithmetic before rendering"}, nil
}
func (a *App) scheduleMultiplier(s Object, at time.Time) (*big.Rat, string, error) {
	one := new(big.Rat).SetInt64(1)
	if len(s) == 0 {
		return one, "standard", nil
	}
	loc, e := time.LoadLocation(str(s, "timezone"))
	if e != nil {
		return nil, "", e
	}
	t := at.In(loc)
	date := t.Format("2006-01-02")
	holiday := false
	if id := str(s, "calendar_id"); id != "" {
		cal, e := a.store.Get("calendars", id)
		if e != nil {
			return nil, "", e
		}
		from, to := str(cal.Data, "coverage_from"), str(cal.Data, "coverage_to")
		if from == "" || to == "" || date < from || date > to {
			return nil, "", &APIError{422, "calendar_out_of_coverage", "节假日日历未覆盖所请求的计费日期", nil}
		}
		for _, v := range array(cal.Data, "holidays") {
			if fmt.Sprint(v) == date {
				holiday = true
			}
		}
	}
	periods := array(s, "periods")
	for _, v := range periods {
		p := Object(v.(map[string]any))
		if boolean(p, "exclude_holidays") && holiday {
			continue
		}
		if days := array(p, "weekdays"); len(days) > 0 {
			match := false
			for _, day := range days {
				if fmt.Sprint(day) == fmt.Sprint(int(t.Weekday())) {
					match = true
				}
			}
			if !match {
				continue
			}
		}
		if ranges := array(p, "ranges"); len(ranges) > 0 {
			match := false
			hm := t.Format("15:04")
			for _, r := range ranges {
				pair := r.([]any)
				if hm >= fmt.Sprint(pair[0]) && hm < fmt.Sprint(pair[1]) {
					match = true
				}
			}
			if !match {
				continue
			}
		}
		n, e := decimal(p["multiplier"])
		return n, str(p, "name"), e
	}
	// Support collector schedules that carry peak_windows / peak_day_mode without explicit periods.
	if len(periods) == 0 {
		if wins := array(s, "peak_windows"); len(wins) > 0 {
			if !(boolean(s, "exclude_holidays") && holiday) {
				dayOK := true
				wd := t.Weekday()
				switch str(s, "peak_day_mode") {
				case "workdays":
					dayOK = wd >= time.Monday && wd <= time.Friday
				case "weekends":
					dayOK = wd == time.Saturday || wd == time.Sunday
				}
				if dayOK {
					hm := t.Format("15:04")
					for _, rawW := range wins {
						if wm, ok := rawW.(map[string]any); ok {
							startStr, endStr := str(Object(wm), "start"), str(Object(wm), "end")
							if startStr < endStr {
								if hm >= startStr && hm < endStr {
									return one, "peak", nil
								}
							} else if startStr > endStr {
								if hm >= startStr || hm < endStr {
									return one, "peak", nil
								}
							}
						}
					}
				}
			}
			if v, ok := s["default_multiplier"]; ok {
				n, e := decimal(v)
				return n, "off_peak", e
			}
			return one, "off_peak", nil
		}
	}
	if v, ok := s["default_multiplier"]; ok {
		n, e := decimal(v)
		return n, "default", e
	}
	return one, "default", nil
}
func (a *App) compilePrice(d Object) (any, error) {
	pr, e := a.store.Get("prices", str(d, "price_id"))
	if e != nil {
		return nil, e
	}
	price := pr.Data
	if str(price, "origin") == "collector" && (str(price, "source_id") == "alibaba-qwen" || str(price, "source_id") == "tencent-hunyuan") && integer(price, "collector_metadata_version") < 1 {
		return nil, &APIError{422, "source_metadata_refresh_required", "请先刷新该价格源以保留地域与上下文阶梯条件，或直接设置固定售价", nil}
	}
	if e := validatePrice(price); e != nil {
		return nil, e
	}
	if e := priceActiveAt(price, time.Now()); e != nil {
		return nil, e
	}
	if boolean(price, "stale") {
		return nil, &APIError{422, "stale_price", "该保留价目尚未在最近一次价格源抓取中确认，请先刷新价格源或核定后再换算", nil}
	}
	if len(object(price, "schedule")) > 0 {
		return nil, &APIError{422, "schedule_not_representable", "含峰谷分时或节假日折扣的价目无法直接压缩为单一传统倍率，请使用计费表达式或设置固定售价", Object{"quote_supported": true, "native_holiday_calendar": false, "safe_to_write": false}}
	}
	if len(object(price, "conditions")) > 0 {
		return nil, bad("含上下文阶梯或地域条件的价目不能直接扁平化为单一倍率")
	}
	rates := map[string]*big.Rat{}
	for _, v := range array(price, "components") {
		c := Object(v.(map[string]any))
		if str(c, "unit") != "token" {
			return nil, bad("传统倍率换算仅支持按 Token 计费的价目")
		}
		rate, _ := decimal(c["amount"])
		unit, _ := decimal(c["unit_size"])
		rate.Quo(rate, unit)
		rate.Mul(rate, big.NewRat(1000000, 1))
		rates[str(c, "dimension")] = rate
	}
	fx := big.NewRat(1, 1)
	if str(price, "currency") != "USD" {
		fx, e = decimal(d["usd_per_currency"])
		if e != nil || fx.Sign() <= 0 {
			return nil, bad("非美元价目换算需显式传入汇率参数 usd_per_currency")
		}
	}
	input := rates["input"]
	output := rates["output"]
	if input == nil || output == nil || input.Sign() == 0 {
		return nil, bad("传统倍率换算需要大于 0 的输入单价与明确的输出单价（免费输入模型请使用计费表达式）")
	}
	ratio := new(big.Rat).Mul(input, fx)
	ratio.Quo(ratio, big.NewRat(2, 1))
	out := Object{"ModelRatio": amount(ratio), "CompletionRatio": amount(new(big.Rat).Quo(output, input))}
	for k, rate := range rates {
		switch k {
		case "input", "output":
		case "cache_read":
			out["CacheRatio"] = amount(new(big.Rat).Quo(rate, input))
		case "cache_write", "cache_write_5m":
			out["CreateCacheRatio"] = amount(new(big.Rat).Quo(rate, input))
		default:
			return nil, bad("传统倍率不支持该计费维度：" + k)
		}
	}
	return Object{"model": d["model"], "values": out, "adapter": "legacy-ratios-usd-2", "price_version": pr.Version, "safe_to_write": true, "warning": "站点全局分组倍率仍独立生效"}, nil
}
func priceActiveAt(price Object, at time.Time) error {
	if raw := str(price, "effective_from"); raw != "" {
		t, e := time.Parse(time.RFC3339, raw)
		if e != nil {
			return bad("生效时间 effective_from 格式无效")
		}
		if at.Before(t) {
			return &APIError{422, "price_not_effective", "该价目在所请求的时间尚未生效", nil}
		}
	}
	if raw := str(price, "effective_to"); raw != "" {
		t, e := time.Parse(time.RFC3339, raw)
		if e != nil {
			return bad("失效时间 effective_to 格式无效")
		}
		if !at.Before(t) {
			return &APIError{422, "price_expired", "该价目在所请求的时间已过期", nil}
		}
	}
	return nil
}
