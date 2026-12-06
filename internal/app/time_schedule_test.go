package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func doJSON(t *testing.T, a *App, method, path string, body any, wantCode int) Object {
	t.Helper()
	var buf *bytes.Buffer
	if body == nil {
		buf = bytes.NewBuffer(nil)
	} else {
		buf = bytes.NewBufferString(encoded(body))
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, req)
	if w.Code != wantCode {
		t.Fatalf("%s %s: expected HTTP %d, got %d: %s", method, path, wantCode, w.Code, w.Body.String())
	}
	out := Object{}
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}
	return out
}

func TestOpenRouterCrossCheckAndFallbackWorkflow(t *testing.T) {
	a := testApp(t)

	// Seed official sources and models/prices for OpenAI, Anthropic, Google, xAI, and DeepSeek.
	for _, src := range []struct {
		id  string
		pub string
	}{
		{"openai", "openai"},
		{"anthropic", "anthropic"},
		{"google-gemini", "google-gemini"},
		{"xai", "xai"},
		{"deepseek", "deepseek"},
	} {
		put(t, a, "sources", src.id, Object{
			"name":         src.id,
			"publisher_id": src.pub,
			"enabled":      true,
		})
	}

	putOfficial := func(src, oid, inAmt, outAmt string) (string, string) {
		mid := hash(Object{"publisher": src, "official_id": oid})
		put(t, a, "models", mid, Object{
			"official_id":  oid,
			"publisher_id": src,
			"source_id":    src,
			"basis":        "official",
			"origin":       "collector",
			"status":       "active",
		})
		pid := hash(Object{"source": src, "model": mid, "basis": "official", "currency": "USD"})
		put(t, a, "prices", pid, Object{
			"model_id":    mid,
			"provider_id": src,
			"source_id":   src,
			"currency":    "USD",
			"basis":       "official",
			"origin":      "collector",
			"components": []Object{
				{"dimension": "input", "amount": inAmt, "unit": "tokens", "unit_size": "1000000"},
				{"dimension": "output", "amount": outAmt, "unit": "tokens", "unit_size": "1000000"},
			},
		})
		return mid, pid
	}

	_, _ = putOfficial("openai", "gpt-5.4", "2.5", "15")
	_, _ = putOfficial("openai", "gpt-5-official-only", "5", "20")
	claudeMid, claudeOfficialPid := putOfficial("anthropic", "claude-sonnet-4-5", "3", "15")
	_, _ = putOfficial("anthropic", "claude-haiku-4-5", "1", "5")
	_, _ = putOfficial("xai", "grok-3", "3", "15")

	// Seed OpenRouter channel models via mock OpenRouter API.
	orPayload := `{
		"data": [
			{"id": "openai/gpt-5.4", "name": "OpenAI: GPT-5.4", "pricing": {"prompt": "0.0000025", "completion": "0.000015"}},
			{"id": "openai/gpt-5.9-new", "name": "OpenAI: GPT-5.9 New", "pricing": {"prompt": "0.000004", "completion": "0.000016"}},
			{"id": "openai/gpt-oss-120b", "name": "OpenAI: gpt-oss-120b (open weight)", "pricing": {"prompt": "0.0000002", "completion": "0.0000008"}},
			{"id": "anthropic/claude-sonnet-4.5", "name": "Anthropic: Claude Sonnet 4.5", "pricing": {"prompt": "0.000003", "completion": "0.000015", "input_cache_read": "0.0000003"}},
			{"id": "anthropic/claude-haiku-4.5", "name": "Anthropic: Claude Haiku 4.5", "pricing": {"prompt": "0.0000012", "completion": "0.000005"}},
			{"id": "google/gemma-3-27b-it", "name": "Google: Gemma 3 27B (open weight)", "pricing": {"prompt": "0.0000001", "completion": "0.0000002"}},
			{"id": "x-ai/grok-3", "name": "xAI: Grok 3", "pricing": {"prompt": "0.000003", "completion": "0.000015"}}
		]
	}`
	orSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(orPayload))
	}))
	defer orSrv.Close()
	put(t, a, "sources", "openrouter", Object{
		"name":         "OpenRouter",
		"publisher_id": "openrouter",
		"enabled":      true,
		"pricing":      Object{"urls": []string{orSrv.URL}},
	})
	if _, err := a.refreshSource(context.Background(), "job-or-seed", "openrouter"); err != nil {
		t.Fatalf("refresh openrouter failed: %v", err)
	}

	// 1. GET /api/v1/pricing/openrouter-crosscheck (all 4 global closed-source vendors).
	res := doJSON(t, a, "GET", "/api/v1/pricing/openrouter-crosscheck", nil, 200)
	summary := object(res, "summary")
	// Matched: openai/gpt-5.4, anthropic/claude-sonnet-4.5 (normalized), x-ai/grok-3 => 3
	// Drift: anthropic/claude-haiku-4.5 (1.2 vs 1.0) => 1
	// Official only: openai/gpt-5-official-only => 1
	// OpenRouter only: openai/gpt-5.9-new => 1 (gpt-oss-120b and gemma-3-27b-it MUST be excluded!)
	if int(integer(summary, "matched")) != 3 || int(integer(summary, "drift")) != 1 || int(integer(summary, "official_only")) != 1 || int(integer(summary, "openrouter_only")) != 1 {
		t.Fatalf("unexpected crosscheck summary: %+v (full: %+v)", summary, res)
	}

	// Unsupported vendor (Chinese/open-weight) must be rejected with 400.
	doJSON(t, a, "GET", "/api/v1/pricing/openrouter-crosscheck?source_id=deepseek", nil, 400)

	// 2. Official scrape failure on Anthropic attaches openrouter_fallback signal and preserves previous official price.
	brokenAnthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("upstream broken"))
	}))
	defer brokenAnthropicSrv.Close()
	anthSrc, err := a.store.Get("sources", "anthropic")
	if err != nil {
		t.Fatalf("get anthropic source: %v", err)
	}
	anthSrc.Data["pricing"] = Object{"urls": []string{brokenAnthropicSrv.URL}}
	anthSrc.Data["release_dates"] = Object{"urls": []string{}}
	if _, err := a.store.Put("sources", "anthropic", anthSrc.Data, anthSrc.Version); err != nil {
		t.Fatalf("update anthropic source: %v", err)
	}
	refreshRes, refreshErr := a.refreshSource(context.Background(), "job-anth-fail", "anthropic")
	if refreshErr == nil {
		t.Fatalf("expected error when official anthropic endpoint returns 500")
	}
	fbSignal := object(refreshRes.(Object), "openrouter_fallback")
	if !boolean(fbSignal, "available") || !boolean(fbSignal, "active") || !boolean(fbSignal, "auto_applied") || int(integer(fbSignal, "matched_models")) != 2 || int(integer(fbSignal, "applied_count")) != 2 || !boolean(fbSignal, "openrouter_cache_reused") || str(fbSignal, "fallback_basis") != "channel" {
		t.Fatalf("expected automatic openrouter_fallback on official scrape failure, got %+v", fbSignal)
	}
	// Verify source resource persisted openrouter_fallback.active = true immediately.
	anthAfterFail, _ := a.store.Get("sources", "anthropic")
	if !boolean(object(anthAfterFail.Data, "openrouter_fallback"), "active") {
		t.Fatalf("expected source.data.openrouter_fallback.active=true, got %+v", anthAfterFail.Data["openrouter_fallback"])
	}

	// 3. Reject fallback on non-closed-source vendor (deepseek).
	doJSON(t, a, "POST", "/api/v1/sources/deepseek/openrouter-fallback", Object{"apply": false}, 400)

	// 4. Preview fallback on Anthropic (apply: false) does not write prices yet.
	previewRes := doJSON(t, a, "POST", "/api/v1/sources/anthropic/openrouter-fallback", Object{"apply": false}, 200)
	if int(integer(previewRes, "matched_count")) != 2 || int(integer(previewRes, "applied_count")) != 0 {
		t.Fatalf("unexpected fallback preview: %+v", previewRes)
	}

	// 5. Apply fallback on Anthropic (apply: true) creates basis=channel prices without touching basis=official!
	applyRes := doJSON(t, a, "POST", "/api/v1/sources/anthropic/openrouter-fallback", Object{"apply": true}, 200)
	if int(integer(applyRes, "applied_count")) != 2 || str(applyRes, "basis") != "channel" {
		t.Fatalf("unexpected fallback apply result: %+v", applyRes)
	}

	// Verify original official price still exists and still has basis=official (never overwritten!).
	officialPrice, err := a.store.Get("prices", claudeOfficialPid)
	if err != nil {
		t.Fatalf("official price should still exist: %v", err)
	}
	if str(officialPrice.Data, "basis") != "official" || str(officialPrice.Data, "source_id") != "anthropic" {
		t.Fatalf("official price was corrupted: %+v", officialPrice.Data)
	}

	// Verify created fallback price has basis=channel, provider_id=openrouter, model_id=claudeMid.
	fbPid := hash(Object{
		"source":       "openrouter",
		"model":        claudeMid,
		"basis":        "channel",
		"currency":     "USD",
		"fallback_for": "anthropic",
	})
	fbPrice, err := a.store.Get("prices", fbPid)
	if err != nil {
		t.Fatalf("expected fallback channel price %s to exist: %v", fbPid, err)
	}
	if str(fbPrice.Data, "basis") != "channel" || str(fbPrice.Data, "provider_id") != "openrouter" || str(fbPrice.Data, "fallback_for_source") != "anthropic" || str(fbPrice.Data, "model_id") != claudeMid {
		t.Fatalf("unexpected fallback price metadata: %+v", fbPrice.Data)
	}

	// Verify salesPrice enforces official vs channel isolation:
	// Official mode MUST NOT pick the OpenRouter fallback channel price (since official price is stale after 500 failure).
	modelsMap := map[string]Resource{}
	allModels, _ := a.store.List("models")
	for _, m := range allModels {
		modelsMap[m.ID] = m
	}
	allPrices, _ := a.store.List("prices")
	idMap := map[string]string{claudeMid: claudeMid}
	offer := Resource{ID: "off-1", Data: Object{"model_id": claudeMid, "channel_id": "ch-1", "status": "mapped"}}
	if _, _, err := a.salesPrice(Object{"mode": "markup", "multiplier": "1", "basis": "official"}, offer, modelsMap, idMap, allPrices); err == nil {
		t.Fatalf("expected official salesPrice to reject stale official model instead of silently using OpenRouter channel fallback")
	}
	// Channel mode with provider_id=openrouter DOES use the fallback channel price cleanly!
	vals, chosen, err := a.salesPrice(Object{"mode": "markup", "multiplier": "1", "basis": "channel", "provider_id": "openrouter"}, offer, modelsMap, idMap, allPrices)
	if err != nil || chosen == nil || chosen.ID != fbPid || str(vals, "ModelRatio") != "1.5" {
		t.Fatalf("expected channel salesPrice to use OpenRouter fallback price, got vals=%+v chosen=%+v err=%v", vals, chosen, err)
	}

	// Lock fallback price and re-apply: verify locked price is skipped.
	fbPrice.Data["locked"] = true
	if _, err := a.store.Put("prices", fbPid, fbPrice.Data, fbPrice.Version); err != nil {
		t.Fatalf("lock fallback price: %v", err)
	}
	reapplyRes := doJSON(t, a, "POST", "/api/v1/sources/anthropic/openrouter-fallback", Object{"apply": true}, 200)
	if int(integer(reapplyRes, "skipped_locked_count")) != 1 || int(integer(reapplyRes, "applied_count")) != 1 {
		t.Fatalf("expected 1 skipped_locked and 1 updated on reapply, got %+v", reapplyRes)
	}

	// 6. Official scrape recovery on Anthropic automatically runs OpenRouter cross-check (reusing cache) and resolves active fallback!
	okAnthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Write([]byte("# Claude Pricing\n| Model | Base Input Tokens | Output Tokens |\n| --- | --- | --- |\n| Claude Sonnet 4.5 (`claude-sonnet-4-5`) | $3 / MTok | $15 / MTok |\n| Claude Haiku 4.5 (`claude-haiku-4-5`) | $1 / MTok | $5 / MTok |\n"))
	}))
	defer okAnthropicSrv.Close()
	anthCur, _ := a.store.Get("sources", "anthropic")
	anthCur.Data["pricing"] = Object{"urls": []string{okAnthropicSrv.URL}}
	anthCur.Data["release_dates"] = Object{"urls": []string{}}
	if _, err := a.store.Put("sources", "anthropic", anthCur.Data, anthCur.Version); err != nil {
		t.Fatalf("update anthropic recovery url: %v", err)
	}
	recRes, recErr := a.refreshSource(context.Background(), "job-anth-ok", "anthropic")
	if recErr != nil {
		t.Fatalf("expected anthropic recovery refresh to succeed, got %v", recErr)
	}
	cc := object(recRes.(Object), "openrouter_crosscheck")
	if int(integer(cc, "matched")) < 1 || !boolean(cc, "openrouter_cache_reused") {
		t.Fatalf("expected automatic openrouter_crosscheck with cache reuse on official recovery, got %+v", cc)
	}
	anthRecovered, _ := a.store.Get("sources", "anthropic")
	if boolean(object(anthRecovered.Data, "openrouter_fallback"), "active") || str(object(anthRecovered.Data, "openrouter_fallback"), "resolved_at") == "" {
		t.Fatalf("expected openrouter_fallback to resolve after official recovery, got %+v", anthRecovered.Data["openrouter_fallback"])
	}
}

func TestTimeScheduleCalendarSeedingRefreshQuoteAndExport(t *testing.T) {
	a, err := New(Config{
		DataDir: t.TempDir(),
		Sources: filepath.Join("..", "..", "data", "source-recipes.json"),
		Origins: "http://localhost:5173",
	})
	if err != nil {
		t.Fatalf("New app with bundled sources failed: %v", err)
	}
	t.Cleanup(a.Close)

	// 1. Startup seeding should load cn-public-holidays from data/calendars.json (covering 2026-2027).
	calRes, err := a.store.Get("calendars", "cn-public-holidays")
	if err != nil {
		t.Fatalf("expected bundled cn-public-holidays calendar to be seeded at startup: %v", err)
	}
	if str(calRes.Data, "timezone") != "Asia/Shanghai" {
		t.Fatalf("unexpected calendar timezone: %+v", calRes.Data)
	}
	if str(calRes.Data, "coverage_from") != "2026-01-01" || str(calRes.Data, "coverage_to") != "2027-12-31" {
		t.Fatalf("unexpected calendar coverage: %s..%s", str(calRes.Data, "coverage_from"), str(calRes.Data, "coverage_to"))
	}
	holidays := stringsFromField(calRes.Data, "holidays")
	makeup := stringsFromField(calRes.Data, "makeup_workdays")
	if len(holidays) < 50 || len(makeup) < 5 {
		t.Fatalf("expected 2026-2027 statutory holidays and makeup workdays, got holidays=%d makeup=%d", len(holidays), len(makeup))
	}
	hasNationalDay := false
	for _, h := range holidays {
		if h == "2026-10-01" {
			hasNationalDay = true
			break
		}
	}
	if !hasNationalDay {
		t.Fatalf("expected 2026-10-01 in bundled cn-public-holidays")
	}

	// 2. DeepSeek ZH refresh -> quote across Peak workday, Lunch off-peak, Weekend, and Weekday Statutory Holiday (2026-10-01)!
	dsDocZH := `# 模型 & 价格

| 模型 | | deepseek-chat | deepseek-reasoner |
| --- | --- | --- | --- |
| 百万tokens输入（缓存命中） | 高峰时段 | 0.2元 | 0.2元 |
| | 空闲时段 | 0.1元 | 0.1元 |
| 百万tokens输入（缓存未命中） | 高峰时段 | 2元 | 2元 |
| | 空闲时段 | 1元 | 1元 |
| 百万tokens输出 | 高峰时段 | 3元 | 3元 |
| | 空闲时段 | 1.5元 | 1.5元 |

(2) 高峰时段为北京时间周一至周五（不含中国法定节假日）9:00 - 12:00、14:00 - 18:00；其余时段（含周末及中国法定节假日）为空闲时段。`

	dsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Write([]byte(dsDocZH))
	}))
	defer dsSrv.Close()

	dsSrc, err := a.store.Get("sources", "deepseek")
	if err != nil {
		t.Fatalf("expected seeded deepseek source: %v", err)
	}
	dsSrc.Data["pricing"] = Object{"urls": []string{dsSrv.URL}}
	dsSrc.Data["release_dates"] = Object{"urls": []string{}}
	if _, err := a.store.Put("sources", "deepseek", dsSrc.Data, dsSrc.Version); err != nil {
		t.Fatalf("update deepseek source: %v", err)
	}
	if _, err := a.refreshSource(context.Background(), "job-ds-zh", "deepseek"); err != nil {
		t.Fatalf("refresh deepseek failed: %v", err)
	}
	dsSrcAfter, _ := a.store.Get("sources", "deepseek")
	calSt := object(dsSrcAfter.Data, "calendar_status")
	if str(calSt, "calendar_id") != "cn-public-holidays" || !boolean(calSt, "covered_today") {
		t.Fatalf("expected calendar_status persisted on deepseek source after refresh, got %+v", calSt)
	}

	dsMid := hash(Object{"publisher": "deepseek", "official_id": "deepseek-chat"})
	dsPid := hash(Object{"source": "deepseek", "model": dsMid, "basis": "official", "currency": "CNY"})
	dsPrice, err := a.store.Get("prices", dsPid)
	if err != nil {
		t.Fatalf("expected deepseek-chat price: %v", err)
	}
	sch := object(dsPrice.Data, "schedule")
	if !boolean(sch, "exclude_holidays") || str(sch, "calendar_id") != "cn-public-holidays" || str(sch, "peak_day_mode") != "workdays" {
		t.Fatalf("unexpected DeepSeek schedule metadata: %+v", sch)
	}

	quoteCases := []struct {
		label      string
		at         string
		want       string
		wantPeriod string
	}{
		{"workday_peak_morning", "2026-11-09T10:00:00+08:00", "5", "peak"},             // 2 + 3
		{"workday_lunch_offpeak", "2026-11-09T12:30:00+08:00", "2.5", "default"},      // 1 + 1.5 (explicit *_offpeak, NO double discount!)
		{"workday_peak_afternoon", "2026-11-09T15:00:00+08:00", "5", "peak"},          // 2 + 3
		{"weekend_offpeak", "2026-11-08T10:00:00+08:00", "2.5", "default"},            // Sunday 10:00
		{"weekday_cn_holiday_offpeak", "2026-10-01T10:00:00+08:00", "2.5", "default"}, // Thu National Day 2026-10-01!
	}
	for _, tc := range quoteCases {
		qRes := doJSON(t, a, "POST", "/api/v1/pricing/quote", Object{
			"price_id": dsPid,
			"at":       tc.at,
			"usage":    Object{"input": "1000000", "output": "1000000"},
		}, 200)
		if str(qRes, "amount") != tc.want || str(qRes, "period") != tc.wantPeriod {
			t.Fatalf("%s (%s): want amount=%s period=%s, got %+v", tc.label, tc.at, tc.want, tc.wantPeriod, qRes)
		}
	}

	// 3. Non-uniform off-peak rates (e.g. input 0.5x, output 0.75x) must quote accurately using explicit *_offpeak without multiplier distortion!
	nonUniformPrice := Object{
		"model_id":    dsMid,
		"provider_id": "custom-vendor",
		"currency":    "CNY",
		"basis":       "official",
		"components": []Object{
			{"dimension": "input", "amount": "4", "unit": "tokens", "unit_size": "1000000"},
			{"dimension": "output", "amount": "12", "unit": "tokens", "unit_size": "1000000"},
			{"dimension": "input_offpeak", "amount": "2", "unit": "tokens", "unit_size": "1000000"},
			{"dimension": "output_offpeak", "amount": "9", "unit": "tokens", "unit_size": "1000000"},
		},
		"schedule": Object{
			"timezone":      "Asia/Shanghai",
			"peak_day_mode": "everyday",
			"peak_windows":  []Object{{"start": "08:00", "end": "22:00"}},
		},
	}
	qPeak := doJSON(t, a, "POST", "/api/v1/pricing/quote", Object{
		"price": nonUniformPrice,
		"at":    "2026-11-09T10:00:00+08:00",
		"usage": Object{"input": "1000000", "output": "1000000"},
	}, 200)
	if str(qPeak, "amount") != "16" {
		t.Fatalf("non-uniform peak: want 16, got %+v", qPeak)
	}
	qOff := doJSON(t, a, "POST", "/api/v1/pricing/quote", Object{
		"price": nonUniformPrice,
		"at":    "2026-11-09T23:00:00+08:00",
		"usage": Object{"input": "1000000", "output": "1000000"},
	}, 200)
	if str(qOff, "amount") != "11" {
		t.Fatalf("non-uniform off-peak: want 11 (2 + 9), got %+v", qOff)
	}

	// 4. New API export holiday clause compilation!
	cals := map[string]Object{"cn-public-holidays": calRes.Data}
	cond, applied := inferPeakScheduleConditionWithCalendars(dsPrice.Data, "deepseek", cals, 2026)
	if !applied {
		t.Fatalf("expected holiday calendar to be applied for 2026, got applied=%v cond=%s", applied, cond)
	}
	if !strings.Contains(cond, `(month("Asia/Shanghai") == 10 && (day("Asia/Shanghai") == 1 || day("Asia/Shanghai") == 2 || (day("Asia/Shanghai") >= 5 && day("Asia/Shanghai") <= 7)))`) {
		t.Fatalf("expected Oct 2026 weekday holiday exclusion clause in billing_expr condition, got:\n%s", cond)
	}
	// When requesting an uncovered year (e.g. 2030), must gracefully omit holiday clause without error.
	condUncovered, appliedUncovered := inferPeakScheduleConditionWithCalendars(dsPrice.Data, "deepseek", cals, 2030)
	if appliedUncovered || strings.Contains(condUncovered, `month("Asia/Shanghai")`) {
		t.Fatalf("expected uncovered year 2030 to omit holiday clause, got applied=%v cond=%s", appliedUncovered, condUncovered)
	}

	// 5. POST /api/v1/calendars/{id}/refresh (success updates calendar & records evidence; failure preserves previous calendar).
	holidaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2026.json":
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"year":2026,"papers":["https://www.gov.cn/2026"],"days":[{"name":"元旦","date":"2026-01-01","isOffDay":true},{"name":"元旦调休","date":"2026-01-04","isOffDay":false}]}`))
		case "/fail.json":
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte("bad gateway"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer holidaySrv.Close()

	put(t, a, "calendars", "test-cal", Object{
		"name":        "测试节假日",
		"timezone":    "Asia/Shanghai",
		"source_urls": []string{holidaySrv.URL + "/2026.json"},
		"holidays":    []string{"2025-10-01"},
	})
	refreshed := doJSON(t, a, "POST", "/api/v1/calendars/test-cal/refresh", nil, 200)
	if int(integer(refreshed, "holiday_count")) != 1 || int(integer(refreshed, "makeup_count")) != 1 {
		t.Fatalf("unexpected calendar refresh result: %+v", refreshed)
	}
	calUpdated, err := a.store.Get("calendars", "test-cal")
	if err != nil {
		t.Fatalf("get refreshed calendar: %v", err)
	}
	if str(calUpdated.Data, "coverage_from") != "2026-01-01" || str(calUpdated.Data, "coverage_to") != "2026-12-31" {
		t.Fatalf("expected updated coverage 2026-01-01..2026-12-31, got %+v", calUpdated.Data)
	}
	if len(stringsFromField(calUpdated.Data, "evidence_ids")) != 1 {
		t.Fatalf("expected evidence_id stored on refreshed calendar: %+v", calUpdated.Data)
	}

	// Point test-cal to failing upstream and confirm previous holidays are retained!
	calUpdated.Data["source_urls"] = []string{holidaySrv.URL + "/fail.json"}
	if _, err := a.store.Put("calendars", "test-cal", calUpdated.Data, calUpdated.Version); err != nil {
		t.Fatalf("update test-cal to fail URL: %v", err)
	}
	doJSON(t, a, "POST", "/api/v1/calendars/test-cal/refresh", nil, 502)
	calAfterFail, err := a.store.Get("calendars", "test-cal")
	if err != nil {
		t.Fatalf("get calendar after failed refresh: %v", err)
	}
	if got := stringsFromField(calAfterFail.Data, "holidays"); len(got) != 1 || got[0] != "2026-01-01" {
		t.Fatalf("expected previous holidays to be retained after refresh failure, got %+v", got)
	}
}

func TestGlobalExtensionsConflictResolutionAndLegacyTargetSync(t *testing.T) {
	a := testApp(t)

	// Seed official OpenAI (active + legacy) and Anthropic models.
	put(t, a, "sources", "openai", Object{"name": "OpenAI", "publisher_id": "openai", "enabled": true})
	put(t, a, "sources", "anthropic", Object{"name": "Anthropic", "publisher_id": "anthropic", "enabled": true})

	putOfficial := func(src, oid, inAmt, outAmt string, legacy bool) string {
		mid := hash(Object{"publisher": src, "official_id": oid})
		put(t, a, "models", mid, Object{
			"official_id":  oid,
			"publisher_id": src,
			"source_id":    src,
			"basis":        "official",
			"origin":       "collector",
			"legacy":       legacy,
			"status":       map[bool]string{true: "legacy", false: "active"}[legacy],
		})
		pid := hash(Object{"source": src, "model": mid, "basis": "official", "currency": "USD"})
		put(t, a, "prices", pid, Object{
			"model_id":    mid,
			"provider_id": src,
			"source_id":   src,
			"currency":    "USD",
			"basis":       "official",
			"origin":      "collector",
			"legacy":      legacy,
			"components": []Object{
				{"dimension": "input", "amount": inAmt, "unit": "tokens", "unit_size": "1000000"},
				{"dimension": "output", "amount": outAmt, "unit": "tokens", "unit_size": "1000000"},
			},
		})
		return mid
	}

	gpt5Mid := putOfficial("openai", "gpt-5.4", "2.5", "15", false)
	_ = putOfficial("openai", "gpt-4", "30", "60", true) // Retired legacy model!
	claudeMid := putOfficial("anthropic", "claude-sonnet-4-5", "3", "15", false)

	// Pre-populate an official context_window on gpt-5.4 to verify OpenRouter reference never overwrites official!
	m5, _ := a.store.Get("models", gpt5Mid)
	m5.Data["capability_profiles"] = Object{
		"official": Object{
			"scope":       "official",
			"provider_id": "openai",
			"conditions":  Object{},
			"fields": Object{
				"context_window": Object{"value": 400000, "origin": "official"},
			},
		},
	}
	if _, err := a.store.Put("models", gpt5Mid, m5.Data, m5.Version); err != nil {
		t.Fatal(err)
	}

	// Refresh OpenRouter with:
	// - openai/gpt-5.4 (price drift: 3.0 vs 2.5 + capabilities)
	// - openai/gpt-4 (legacy model -> MUST NOT appear in new_models!)
	// - openai/gpt-6-brand-new (truly unknown -> SHOULD appear in new_models!)
	// - anthropic/claude-sonnet-4.5 (exact match + capabilities)
	orSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"data": [
				{
					"id": "openai/gpt-5.4",
					"name": "OpenAI: GPT-5.4",
					"context_length": 1000000,
					"top_provider": {"max_completion_tokens": 128000},
					"architecture": {"input_modalities": ["text", "image", "file"], "output_modalities": ["text"]},
					"supported_parameters": ["tools", "structured_outputs", "reasoning"],
					"pricing": {"prompt": "0.000003", "completion": "0.000015"}
				},
				{
					"id": "openai/gpt-4",
					"name": "OpenAI: GPT-4",
					"context_length": 8192,
					"pricing": {"prompt": "0.00003", "completion": "0.00006"}
				},
				{
					"id": "openai/gpt-6-brand-new",
					"name": "OpenAI: GPT-6 Brand New",
					"created": 1796000000,
					"context_length": 1000000,
					"pricing": {"prompt": "0.000005", "completion": "0.00002"}
				},
				{
					"id": "anthropic/claude-sonnet-4.5",
					"name": "Anthropic: Claude Sonnet 4.5",
					"context_length": 1000000,
					"top_provider": {"max_completion_tokens": 64000},
					"architecture": {"input_modalities": ["text", "image"], "output_modalities": ["text"]},
					"supported_parameters": ["tools", "reasoning"],
					"pricing": {"prompt": "0.000003", "completion": "0.000015"}
				}
			]
		}`))
	}))
	defer orSrv.Close()

	put(t, a, "sources", "openrouter", Object{
		"name":         "OpenRouter",
		"publisher_id": "openrouter",
		"enabled":      true,
		"pricing":      Object{"urls": []string{orSrv.URL}},
	})
	if _, err := a.refreshSource(context.Background(), "job-or-cap", "openrouter"); err != nil {
		t.Fatalf("refresh openrouter failed: %v", err)
	}

	// Verify OpenRouter free capability enrichment populated capability_profiles["openrouter"] without touching official!
	m5After, _ := a.store.Get("models", gpt5Mid)
	m5Profiles := object(m5After.Data, "capability_profiles")
	if integer(object(object(object(m5Profiles, "official"), "fields"), "context_window"), "value") != 400000 {
		t.Fatalf("official capability was unexpectedly altered: %+v", m5Profiles)
	}
	orFields := object(object(m5Profiles, "openrouter"), "fields")
	if integer(object(orFields, "max_output_tokens"), "value") != 128000 || object(orFields, "function_calling")["value"] != true || object(orFields, "reasoning")["value"] != true {
		t.Fatalf("expected OpenRouter reference capabilities on gpt-5.4, got %+v", orFields)
	}
	claudeAfter, _ := a.store.Get("models", claudeMid)
	claudeORFields := object(object(object(claudeAfter.Data, "capability_profiles"), "openrouter"), "fields")
	if integer(object(claudeORFields, "context_window"), "value") != 1000000 {
		t.Fatalf("expected OpenRouter reference capabilities on normalized claude-sonnet-4-5, got %+v", claudeORFields)
	}

	// Verify legacy gpt-4 is NOT reported as a new model; only gpt-6-brand-new is!
	conf := doJSON(t, a, "GET", "/api/v1/pricing/openrouter-conflicts", nil, 200)
	if int(integer(conf, "unresolved_conflicts")) != 1 || int(integer(conf, "new_models_count")) != 1 {
		t.Fatalf("expected 1 drift conflict and 1 truly new model (excluding legacy gpt-4), got %+v", conf)
	}
	newList := array(conf, "new_models")
	if str(Object(newList[0].(map[string]any)), "openrouter_bare_id") != "gpt-6-brand-new" {
		t.Fatalf("expected only gpt-6-brand-new in new_models, got %+v", newList)
	}

	// Resolve drift conflict by keeping official -> unresolved_conflicts drops to 0!
	doJSON(t, a, "POST", "/api/v1/pricing/openrouter-conflicts/resolve", Object{
		"source_id":   "openai",
		"action":      "keep_official",
		"official_id": "gpt-5.4",
	}, 200)
	confAfterKeep := doJSON(t, a, "GET", "/api/v1/pricing/openrouter-conflicts", nil, 200)
	if int(integer(confAfterKeep, "unresolved_conflicts")) != 0 {
		t.Fatalf("expected 0 unresolved conflicts after keep_official, got %+v", confAfterKeep)
	}

	// Adopt truly new model -> creates channel-discovered model + price & clears new_models_count!
	adoptRes := doJSON(t, a, "POST", "/api/v1/pricing/openrouter-conflicts/resolve", Object{
		"source_id":           "openai",
		"action":              "adopt_new_model",
		"openrouter_bare_id":  "gpt-6-brand-new",
		"openrouter_model_id": "openai/gpt-6-brand-new",
	}, 200)
	if str(adoptRes, "basis") != "channel" || str(adoptRes, "model_id") == "" {
		t.Fatalf("unexpected adopt result: %+v", adoptRes)
	}
	adoptedModel, err := a.store.Get("models", str(adoptRes, "model_id"))
	if err != nil {
		t.Fatal(err)
	}
	adoptedORFields := object(object(object(adoptedModel.Data, "capability_profiles"), "openrouter"), "fields")
	if integer(object(adoptedORFields, "context_window"), "value") != 1000000 {
		t.Fatalf("expected adopted OpenRouter model to inherit openrouter capability_profiles, got %+v", adoptedModel.Data["capability_profiles"])
	}
	confAfterAdopt := doJSON(t, a, "GET", "/api/v1/pricing/openrouter-conflicts", nil, 200)
	if int(integer(confAfterAdopt, "new_models_count")) != 0 {
		t.Fatalf("expected 0 new_models_count after adopt, got %+v", confAfterAdopt)
	}

	// Global Artificial Analysis config & 1-shot sync across OpenAI, Anthropic (reversed family/version), Amazon Nova, and Tencent!
	put(t, a, "sources", "amazon-nova", Object{"name": "Amazon Nova", "publisher_id": "amazon-nova", "enabled": true})
	put(t, a, "sources", "tencent-hunyuan", Object{"name": "Tencent Hunyuan", "publisher_id": "tencent-hunyuan", "enabled": true})
	_ = putOfficial("amazon-nova", "amazon.nova-2-lite-v1:0", "0.3", "2.5", false)
	_ = putOfficial("tencent-hunyuan", "hy4", "1", "4", false)

	const aaSecret = "aa-secret-key-9988"
	aaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != aaSecret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			w.Write([]byte(`{"pagination":{"page":2,"page_size":3,"total_pages":2,"has_more":false},"data":[
				{"slug":"claude-4-5-sonnet","model_creator":{"name":"Anthropic"},"performance":{"median_output_tokens_per_second":null},"performance_v3":{"mean_output_tokens_per_second":88.2,"mean_time_to_first_token_seconds":0.65,"mean_time_to_first_answer_token_seconds":0.65}},
				{"slug":"nova-2-0-lite","model_creator":{"name":"Amazon"},"performance_v3":{"mean_output_tokens_per_second":112.4,"mean_time_to_first_token_seconds":0.7}},
				{"slug":"tencent-hy4","model_creator":{"name":"Tencent"},"performance_v3":{"mean_output_tokens_per_second":64.5,"mean_time_to_first_token_seconds":1.1}}
			]}`))
			return
		}
		w.Write([]byte(`{"pagination":{"page":1,"page_size":1,"total_pages":2,"has_more":true},"data":[{"slug":"gpt-5-4","model_creator":{"name":"OpenAI"},"performance":{"median_output_tokens_per_second":142.5,"median_time_to_first_token_seconds":0.42,"median_time_to_first_answer_token_seconds":0.42,"median_end_to_end_response_time_seconds":3.9},"performance_v3":{"mean_output_tokens_per_second":84.77,"mean_time_to_first_token_seconds":0.85,"mean_time_to_first_answer_token_seconds":0.85}}]}`))
	}))
	defer aaSrv.Close()

	savedCfg := doJSON(t, a, "PUT", "/api/v1/extensions/artificial-analysis", Object{
		"url":     aaSrv.URL,
		"api_key": aaSecret,
	}, 200)
	if !boolean(savedCfg, "api_key_configured") || strings.Contains(encoded(savedCfg), aaSecret) {
		t.Fatalf("expected encrypted api_key_configured without leaking secret: %+v", savedCfg)
	}
	syncAA := doJSON(t, a, "POST", "/api/v1/extensions/artificial-analysis/sync", Object{}, 200)
	if int(integer(syncAA, "pages_fetched")) != 2 || int(integer(syncAA, "records_matched")) != 4 || int(integer(syncAA, "models_updated")) != 4 {
		t.Fatalf("expected global AA paginated v2 sync to fetch 2 pages and match & update 4 models across vendors, got %+v", syncAA)
	}
	// Verify performance_v3 takes priority over legacy performance when both are present.
	m5AfterAA, err := a.store.Get("models", gpt5Mid)
	if err != nil {
		t.Fatal(err)
	}
	aaFields := object(object(object(m5AfterAA.Data, "capability_profiles"), "performance:artificial-analysis"), "fields")
	if gotTPS := object(aaFields, "output_tps")["value"]; gotTPS != 84.77 {
		t.Fatalf("expected performance_v3 output_tps=84.77 to win over legacy performance=142.5, got %v", gotTPS)
	}
	// Verify clear_api_key actually removes the encrypted secret from secrets(ref).
	clearedCfg := doJSON(t, a, "PUT", "/api/v1/extensions/artificial-analysis", Object{"clear_api_key": true}, 200)
	if boolean(clearedCfg, "api_key_configured") {
		t.Fatalf("expected api_key_configured=false after clear_api_key, got %+v", clearedCfg)
	}

	// Verify syncLegacyTargetStates populates target latest on whole-source refresh!
	targetsRes := doJSON(t, a, "GET", "/api/v1/sources/openrouter/targets", nil, 200)
	tItems := array(targetsRes, "items")
	if len(tItems) == 0 || str(object(Object(tItems[0].(map[string]any)), "latest"), "status") != "normalized" {
		t.Fatalf("expected legacy pricing target to have latest.status=normalized after whole-source refresh, got %+v", tItems)
	}
}

func TestOpenRouterRegionalEndpointReconciliationEliminatesFalseDrift(t *testing.T) {
	a := testApp(t)
	put(t, a, "sources", "google-gemini", Object{"name": "Google Gemini", "publisher_id": "google-gemini", "enabled": true})

	// Seed official Google Gemini model at true global price ($0.75 / $3.75 / $0.075)
	// plus another model with a genuine global mismatch ($2 / $10 vs OR global $3 / $15).
	seedModel := func(oid, inAmt, outAmt, crAmt string) {
		mid := hash(Object{"publisher": "google-gemini", "official_id": oid})
		put(t, a, "models", mid, Object{
			"official_id":  oid,
			"publisher_id": "google-gemini",
			"source_id":    "google-gemini",
			"basis":        "official",
			"status":       "active",
			"origin":       "collector",
		})
		comps := []Object{
			{"dimension": "input", "amount": inAmt, "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": outAmt, "unit_size": "1000000", "unit": "token"},
		}
		if crAmt != "" {
			comps = append(comps, Object{"dimension": "cache_read", "amount": crAmt, "unit_size": "1000000", "unit": "token"})
		}
		pid := hash(Object{"source": "google-gemini", "model": mid, "basis": "official", "currency": "USD"})
		put(t, a, "prices", pid, Object{
			"model_id":    mid,
			"provider_id": "google-gemini",
			"source_id":   "google-gemini",
			"currency":    "USD",
			"basis":       "official",
			"components":  comps,
			"origin":      "collector",
			"observed_at": now(),
		})
	}
	seedModel("gemini-3.8-flash", "0.75", "3.75", "0.075")
	seedModel("gemini-9-real-drift", "2", "10", "")

	// Mock OpenRouter: /api/v1/models returns +10% regional price ($0.825/$4.125/$0.0825) for gemini-3.8-flash,
	// while /api/v1/models/google/gemini-3.8-flash/endpoints exposes standard global google-ai-studio ($0.75/$3.75/$0.075).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/models":
			w.Write([]byte(`{"data":[
				{"id":"google/gemini-3.8-flash","name":"Google: Gemini 3.8 Flash","pricing":{"prompt":"0.000000825","completion":"0.000004125","input_cache_read":"0.0000000825"}},
				{"id":"google/gemini-9-real-drift","name":"Google: Gemini 9 Real Drift","pricing":{"prompt":"0.000003","completion":"0.000015"}}
			]}`))
		case "/api/v1/models/google/gemini-3.8-flash/endpoints":
			w.Write([]byte(`{"data":{"id":"google/gemini-3.8-flash","endpoints":[
				{"provider_name":"Google AI Studio","tag":"google-ai-studio/flex","pricing":{"prompt":"0.000000375","completion":"0.000001875","input_cache_read":"0.0000000375"}},
				{"provider_name":"Google AI Studio","tag":"google-ai-studio","pricing":{"prompt":"0.00000075","completion":"0.00000375","input_cache_read":"0.000000075"}},
				{"provider_name":"Google","tag":"google-vertex/global","pricing":{"prompt":"0.00000075","completion":"0.00000375","input_cache_read":"0.000000075"}},
				{"provider_name":"Google AI Studio","tag":"google-ai-studio/priority","pricing":{"prompt":"0.00000135","completion":"0.00000675","input_cache_read":"0.000000135"}}
			]}}`))
		case "/api/v1/models/google/gemini-9-real-drift/endpoints":
			w.Write([]byte(`{"data":{"id":"google/gemini-9-real-drift","endpoints":[
				{"provider_name":"Google AI Studio","tag":"google-ai-studio","pricing":{"prompt":"0.000003","completion":"0.000015"}}
			]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	put(t, a, "sources", "openrouter", Object{
		"name":         "OpenRouter",
		"publisher_id": "openrouter",
		"enabled":      true,
		"pricing":      Object{"urls": []string{srv.URL + "/api/v1/models"}, "method": "http_get"},
	})

	if _, err := a.refreshSource(context.Background(), "", "openrouter"); err != nil {
		t.Fatalf("refresh openrouter failed: %v", err)
	}

	// Verify stored OpenRouter price for gemini-3.8-flash was normalized to $0.75 / $3.75 / $0.075
	prices, err := a.store.List("prices")
	if err != nil {
		t.Fatal(err)
	}
	models, err := a.store.List("models")
	if err != nil {
		t.Fatal(err)
	}
	var flashORModelID string
	for _, m := range models {
		if str(m.Data, "source_id") == "openrouter" && str(m.Data, "official_id") == "google/gemini-3.8-flash" {
			flashORModelID = m.ID
			break
		}
	}
	if flashORModelID == "" {
		t.Fatal("missing openrouter google/gemini-3.8-flash model")
	}
	var foundNormalized bool
	for _, p := range prices {
		if str(p.Data, "source_id") == "openrouter" && str(p.Data, "model_id") == flashORModelID {
			rates, ok := extractUSDPer1MComponents(p.Data)
			if !ok {
				t.Fatalf("failed to extract normalized rates: %+v", p.Data)
			}
			formatted := formatUSDPer1MMap(rates)
			if formatted["input"] != "0.75" || formatted["output"] != "3.75" || formatted["cache_read"] != "0.075" {
				t.Fatalf("expected normalized 0.75/3.75/0.075, got %+v", formatted)
			}
			if !boolean(p.Data, "endpoint_normalized") || str(p.Data, "endpoint_tag") != "google-ai-studio" {
				t.Fatalf("expected endpoint provenance metadata, got %+v", p.Data)
			}
			foundNormalized = true
		}
	}
	if !foundNormalized {
		t.Fatal("normalized OpenRouter price for google/gemini-3.8-flash not found")
	}

	// Verify conflicts: gemini-3.8-flash has ZERO conflict, while gemini-9-real-drift STILL reports a real conflict!
	confRes := doJSON(t, a, "GET", "/api/v1/pricing/openrouter-conflicts?source_id=google-gemini", nil, 200)
	if int(integer(confRes, "unresolved_conflicts")) != 1 {
		t.Fatalf("expected exactly 1 genuine conflict (gemini-9-real-drift), got %+v", confRes)
	}
	cList := array(confRes, "conflicts")
	c0 := Object(cList[0].(map[string]any))
	if str(c0, "official_id") != "gemini-9-real-drift" {
		t.Fatalf("expected conflict on gemini-9-real-drift, got %+v", c0)
	}
}

func TestBuildPublicOpenDataFeedAndGuardrails(t *testing.T) {
	a := testApp(t)
	put(t, a, "sources", "openai", Object{
		"name":         "OpenAI",
		"publisher_id": "openai",
		"enabled":      true,
		"targets": []Object{{
			"id":     "model-specs",
			"role":   "capabilities",
			"url":    "https://developers.openai.com/api/docs/models/all.md",
			"parser": Object{"type": "index"},
		}},
	})
	put(t, a, "sources", "deepseek", Object{"name": "DeepSeek", "publisher_id": "deepseek", "enabled": true})
	put(t, a, "sources", "openrouter", Object{"name": "OpenRouter", "publisher_id": "openrouter", "enabled": true, "source_role": "aggregator"})

	// 1. Official USD model with official + openrouter specs + AA v3 performance
	gptMid := hash(Object{"publisher": "openai", "official_id": "gpt-6.1-sol"})
	put(t, a, "models", gptMid, Object{
		"official_id":  "gpt-6.1-sol",
		"display_name": "GPT-6.1 Sol",
		"publisher_id": "openai",
		"source_id":    "openai",
		"basis":        "official",
		"released_at":  "2026-09-29",
		"status":       "active",
		"origin":       "collector",
		"capability_profiles": Object{
			"official": Object{
				"scope": "official",
				"fields": Object{
					"context_window": Object{"value": 1050000, "origin": "official"},
				},
			},
			"openrouter": Object{
				"scope": "openrouter",
				"fields": Object{
					"context_window":    Object{"value": 999999, "origin": "reference"},
					"max_output_tokens": Object{"value": 128000, "origin": "reference"},
					"reasoning":         Object{"value": true, "origin": "reference"},
				},
			},
			"performance:artificial-analysis": Object{
				"scope": "performance:artificial-analysis",
				"fields": Object{
					"output_tps":          Object{"value": 50.74, "origin": "benchmark"},
					"first_token_seconds": Object{"value": 36.07, "origin": "benchmark"},
				},
			},
		},
	})
	put(t, a, "prices", hash(Object{"source": "openai", "model": gptMid, "basis": "official", "currency": "USD"}), Object{
		"model_id":    gptMid,
		"provider_id": "openai",
		"source_id":   "openai",
		"currency":    "USD",
		"basis":       "official",
		"origin":      "collector",
		"observed_at": now(),
		"components": []Object{
			{"dimension": "input", "amount": "2", "unit": "token", "unit_size": "1000000"},
			{"dimension": "output", "amount": "10", "unit": "token", "unit_size": "1000000"},
			{"dimension": "cache_read", "amount": "0.1", "unit": "token", "unit_size": "1000000"},
		},
	})

	// 2. Official CNY model with off-peak & holiday exclusion schedule
	dsMid := hash(Object{"publisher": "deepseek", "official_id": "deepseek-chat"})
	put(t, a, "models", dsMid, Object{
		"official_id":  "deepseek-chat",
		"publisher_id": "deepseek",
		"source_id":    "deepseek",
		"basis":        "official",
		"status":       "active",
		"origin":       "collector",
	})
	put(t, a, "prices", hash(Object{"source": "deepseek", "model": dsMid, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    dsMid,
		"provider_id": "deepseek",
		"source_id":   "deepseek",
		"currency":    "CNY",
		"basis":       "official",
		"origin":      "collector",
		"observed_at": now(),
		"schedule": Object{
			"timezone":            "Asia/Shanghai",
			"peak_day_mode":       "workdays",
			"peak_windows":        []Object{{"start": "09:00", "end": "18:00"}},
			"exclude_holidays":    true,
			"holiday_calendar_id": "cn-public-holidays",
		},
		"components": []Object{
			{"dimension": "input", "amount": "7.2", "unit": "token", "unit_size": "1000000"},
			{"dimension": "output", "amount": "14.4", "unit": "token", "unit_size": "1000000"},
			{"dimension": "input_offpeak", "amount": "3.6", "unit": "token", "unit_size": "1000000"},
			{"dimension": "output_offpeak", "amount": "7.2", "unit": "token", "unit_size": "1000000"},
		},
	})

	// 3. Channel model on OpenRouter (must appear in channels.json, NOT models.json!)
	orMid := hash(Object{"publisher": "openai", "official_id": "openai/gpt-6.1-sol"})
	put(t, a, "models", orMid, Object{
		"official_id":  "openai/gpt-6.1-sol",
		"publisher_id": "openai",
		"source_id":    "openrouter",
		"basis":        "channel",
		"status":       "active",
		"origin":       "collector",
		"capability_profiles": Object{
			"performance:artificial-analysis": Object{
				"scope": "performance:artificial-analysis",
				"fields": Object{
					"output_tps": Object{"value": 50.74, "origin": "benchmark"},
				},
			},
		},
	})
	put(t, a, "prices", hash(Object{"source": "openrouter", "model": orMid, "basis": "channel", "currency": "USD"}), Object{
		"model_id":    orMid,
		"provider_id": "openrouter",
		"source_id":   "openrouter",
		"currency":    "USD",
		"basis":       "channel",
		"origin":      "collector",
		"observed_at": now(),
		"components": []Object{
			{"dimension": "input", "amount": "2", "unit": "token", "unit_size": "1000000"},
			{"dimension": "output", "amount": "10", "unit": "token", "unit_size": "1000000"},
		},
	})

	outDir := filepath.Join(t.TempDir(), "gh-pages-dist")
	if _, err := a.BuildGitHubPagesSiteWithReport(outDir, "7.2", Object{"succeeded": 3}); err != nil {
		t.Fatalf("BuildGitHubPagesSiteWithReport failed: %v", err)
	}
	if err := ValidateGitHubPagesOutput(outDir, "aa-top-secret-token-7788"); err != nil {
		t.Fatalf("ValidateGitHubPagesOutput failed: %v", err)
	}

	// Verify /api/v1/models.json content & strict absence of New API fields
	modelsRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(modelsRaw), "model_ratio") || strings.Contains(string(modelsRaw), "billing_expr") {
		t.Fatalf("general-purpose models.json must not contain New API fields: %s", string(modelsRaw))
	}
	var modelsDoc Object
	if err := json.Unmarshal(modelsRaw, &modelsDoc); err != nil {
		t.Fatal(err)
	}
	if integer(modelsDoc, "total") != 2 {
		t.Fatalf("expected 2 official models in models.json, got %+v", modelsDoc["total"])
	}
	byID := map[string]Object{}
	for _, raw := range array(modelsDoc, "models") {
		m := Object(raw.(map[string]any))
		byID[str(m, "id")] = m
	}

	// Check OpenAI model: official context_window=1050000 beats openrouter=999999, reasoning filled from openrouter, AA perf present.
	gpt := byID["gpt-6.1-sol"]
	gptSpecs := object(gpt, "specs")
	if integer(gptSpecs, "context_window") != 1050000 || integer(gptSpecs, "max_output_tokens") != 128000 || !boolean(gptSpecs, "reasoning") {
		t.Fatalf("unexpected merged specs on gpt-6.1-sol: %+v", gptSpecs)
	}
	gptPerf := object(gpt, "performance")
	if gptPerf["output_tps"] != 50.74 || str(gptPerf, "methodology") != "v3" {
		t.Fatalf("unexpected performance on gpt-6.1-sol: %+v", gptPerf)
	}

	// Check DeepSeek CNY model: exact USD conversion (7.2 / 7.2 = "1") + offpeak + exclude_holidays.
	ds := byID["deepseek-chat"]
	dsPrice := object(ds, "pricing")
	if str(dsPrice, "currency") != "CNY" || str(dsPrice, "input") != "7.2" || str(object(dsPrice, "usd"), "input") != "1" {
		t.Fatalf("unexpected CNY/USD pricing on deepseek-chat: %+v", dsPrice)
	}
	if str(object(dsPrice, "offpeak"), "input") != "3.6" || !boolean(object(dsPrice, "schedule"), "exclude_holidays") {
		t.Fatalf("expected offpeak + exclude_holidays schedule on deepseek-chat: %+v", dsPrice)
	}

	// Verify channels.json contains the OpenRouter channel model
	chRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "channels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var chDoc Object
	if err := json.Unmarshal(chRaw, &chDoc); err != nil {
		t.Fatal(err)
	}
	if integer(chDoc, "total") != 1 {
		t.Fatalf("expected 1 channel model in channels.json, got %+v", chDoc)
	}
	ch0 := Object(array(chDoc, "models")[0].(map[string]any))
	if object(ch0, "performance")["output_tps"] != 50.74 {
		t.Fatalf("expected AA performance on channel model in channels.json, got %+v", ch0)
	}

	// Verify vendor shard, Cloudflare Pages files, & meta.json sha256 index
	if _, err := os.Stat(filepath.Join(outDir, "api", "v1", "vendors", "openai.json")); err != nil {
		t.Fatalf("missing vendor shard openai.json: %v", err)
	}
	for _, cfFile := range []string{
		"index.html",
		"404.html",
		"_headers",
		"_routes.json",
		filepath.Join("site", "app.css"),
		filepath.Join("site", "app.js"),
		filepath.Join("site", "icons", "openai.svg"),
		filepath.Join("site", "icons", "deepseek.svg"),
		filepath.Join("functions", "_middleware.js"),
		filepath.Join("functions", "api", "stats.js"),
		filepath.Join("stats", "index.html"),
		filepath.Join("stats", "app.css"),
		filepath.Join("stats", "charts.js"),
		filepath.Join("stats", "stats.js"),
		filepath.Join("stats", "world-map.json"),
	} {
		if info, err := os.Stat(filepath.Join(outDir, cfFile)); err != nil || info.Size() == 0 {
			t.Fatalf("missing or empty Cloudflare Pages file %s: %v", cfFile, err)
		}
	}
	indexRaw, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(indexRaw), "__FX_RATE__") || strings.Contains(string(indexRaw), "__ACTIVE_OFFICIAL__") {
		t.Fatalf("unreplaced placeholders found in index.html")
	}
	metaRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var metaDoc Object
	if err := json.Unmarshal(metaRaw, &metaDoc); err != nil {
		t.Fatal(err)
	}
	if str(object(object(metaDoc, "files"), "/api/v1/models.json"), "sha256") == "" {
		t.Fatalf("expected sha256 entry for /api/v1/models.json in meta.json: %+v", metaDoc)
	}

	// Verify credential leak guardrail catches any injected secret!
	if err := os.WriteFile(filepath.Join(outDir, "leak-test.txt"), []byte("oops aa-top-secret-token-7788 leaked"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateGitHubPagesOutput(outDir, "aa-top-secret-token-7788"); err == nil {
		t.Fatal("expected ValidateGitHubPagesOutput to fail on credential leak")
	}

	// Verify LoadMaintainerCatalog preserves existing bundled capability_profiles AND source targets when catalog.json omits them!
	openaiSrcBefore, err := a.store.Get("sources", "openai")
	if err != nil {
		t.Fatal(err)
	}
	openaiBareData := clone(openaiSrcBefore.Data)
	delete(openaiBareData, "targets")
	catPath := filepath.Join(t.TempDir(), "bare-catalog.json")
	bareDoc := Object{
		"schema_version": "1",
		"resources": []Resource{
			{
				ID:      "openai",
				Kind:    "sources",
				Version: 1,
				Data:    openaiBareData,
			},
			{
				ID:      gptMid,
				Kind:    "models",
				Version: 1,
				Data: Object{
					"official_id":  "gpt-6.1-sol",
					"publisher_id": "openai",
					"source_id":    "openai",
					"basis":        "official",
					"status":       "active",
					"origin":       "collector",
				},
			},
		},
	}
	if err := writeFormattedJSONFile(catPath, bareDoc); err != nil {
		t.Fatal(err)
	}
	if err := a.LoadMaintainerCatalog(catPath); err != nil {
		t.Fatalf("LoadMaintainerCatalog failed: %v", err)
	}
	openaiSrcAfter, err := a.store.Get("sources", "openai")
	if err != nil {
		t.Fatal(err)
	}
	hasCapTarget := false
	for _, rawT := range array(openaiSrcAfter.Data, "targets") {
		if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "role") == "capabilities" && str(Object(tObj), "url") != "" {
			hasCapTarget = true
			break
		}
	}
	if !hasCapTarget {
		t.Fatalf("LoadMaintainerCatalog wiped bundled capability targets on openai source: %+v", openaiSrcAfter.Data["targets"])
	}
	afterReload, err := a.store.Get("models", gptMid)
	if err != nil {
		t.Fatal(err)
	}
	reloadedSpecs := mergePublicModelSpecs(afterReload.Data)
	if integer(reloadedSpecs, "context_window") != 1050000 {
		t.Fatalf("LoadMaintainerCatalog wiped existing capability_profiles: %+v", afterReload.Data["capability_profiles"])
	}
}

func TestTencentSpacedHeadersByteDanceDotMatchAndHonestSyncReport(t *testing.T) {
	// 1. Tencent Hunyuan spaced table headers ("上下文窗口 （Token）") + features_label normalization
	tencentHTML := `<table><tr><th>模型名称</th><th>model（调用参数）</th><th>能力支持</th><th>上下文窗口 （Token）</th><th>最大输入 （Token）</th><th>最大输出 （Token）</th></tr>` +
		`<tr><td>Hy4</td><td>hy4</td><td>深度思考（保留式思考） 结构化输出 Function Calling Cache 缓存 图片理解</td><td>1M</td><td>960k</td><td>64k</td></tr></table>`
	parser := Object{
		"type":     "table",
		"id_field": "model（调用参数）",
		"fields": Object{
			"context_window":    "上下文窗口（Token）",
			"max_input_tokens":  "最大输入（Token）",
			"max_output_tokens": "最大输出（Token）",
			"features_label":    "能力支持",
		},
	}
	rows := parseCapabilityTable(tencentHTML, parser)
	if len(rows) != 1 || rows[0].ID != "hy4" {
		t.Fatalf("expected 1 hy4 row from spaced Tencent header, got %+v", rows)
	}
	if rows[0].Fields["context_window"] != int64(1000000) || rows[0].Fields["max_output_tokens"] != int64(64000) {
		t.Fatalf("unexpected Tencent token limits: %+v", rows[0].Fields)
	}
	if rows[0].Fields["reasoning"] != true || rows[0].Fields["function_calling"] != true || rows[0].Fields["structured_outputs"] != true || rows[0].Fields["prompt_caching"] != true || rows[0].Fields["image_input"] != true {
		t.Fatalf("expected derived feature flags from features_label, got %+v", rows[0].Fields)
	}

	// 2. ByteDance Ark hyphenated spec ID (doubao-seed-2-1-lite) merges into dot-versioned priced model (doubao-seed-2.1-lite)
	a := testApp(t)
	put(t, a, "sources", "bytedance-ark", Object{"name": "火山方舟", "publisher_id": "bytedance-ark", "enabled": true})
	arkDotID := hash(Object{"publisher": "bytedance-ark", "official_id": "doubao-seed-2.1-lite"})
	put(t, a, "models", arkDotID, Object{
		"official_id":     "doubao-seed-2.1-lite",
		"publisher_id":    "bytedance-ark",
		"source_id":       "bytedance-ark",
		"basis":           "official",
		"identity_status": "verified",
		"status":          "active",
		"origin":          "collector",
	})
	arkSrc, _ := a.store.Get("sources", "bytedance-ark")
	appliedID, changed, err := a.applyTargetCapabilities(arkSrc, Object{"id": "model-specs", "role": "capabilities"}, capabilityRow{
		ID:     "doubao-seed-2-1-lite",
		Fields: Object{"context_window": int64(1000000)},
	}, Object{"id": "ev-ark", "url": "https://ark.volcengine.com/models/doubao-seed-2-1-lite.md", "checked_at": now()})
	if err != nil || !changed || appliedID != arkDotID {
		t.Fatalf("expected hyphenated doubao-seed-2-1-lite to merge onto dot-versioned model %s, got id=%s changed=%v err=%v", arkDotID, appliedID, changed, err)
	}

	// 3. Stale active model is flagged stale=true in Open Data & counted in meta.json
	put(t, a, "prices", hash(Object{"source": "bytedance-ark", "model": arkDotID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    arkDotID,
		"provider_id": "bytedance-ark",
		"source_id":   "bytedance-ark",
		"currency":    "CNY",
		"basis":       "official",
		"stale":       true,
		"origin":      "collector",
		"observed_at": "2026-11-14T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "0.8", "unit": "token", "unit_size": "1000000"},
			{"dimension": "output", "amount": "2.7", "unit": "token", "unit_size": "1000000"},
		},
	})
	outDir := filepath.Join(t.TempDir(), "stale-check")
	summary, err := a.BuildPublicOpenDataFeed(outDir, "7.0", nil)
	if err != nil {
		t.Fatalf("BuildPublicOpenDataFeed failed: %v", err)
	}
	if summary.StaleOfficialCount != 1 {
		t.Fatalf("expected StaleOfficialCount=1, got %d", summary.StaleOfficialCount)
	}
	activeRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models-active.json"))
	if err != nil {
		t.Fatal(err)
	}
	var activeDoc Object
	if err := json.Unmarshal(activeRaw, &activeDoc); err != nil {
		t.Fatal(err)
	}
	m0 := Object(array(activeDoc, "models")[0].(map[string]any))
	if !boolean(m0, "stale") || !boolean(object(m0, "pricing"), "stale") {
		t.Fatalf("expected stale:true on model and pricing in models-active.json, got %+v", m0)
	}

	// 4. RefreshPublicSources must NOT falsely count a partial_failure (0 models parsed) as succeeded!
	emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body><h1>Empty pricing page without tables</h1></body></html>"))
	}))
	defer emptySrv.Close()
	put(t, a, "sources", "mistral", Object{
		"name":         "Mistral AI",
		"publisher_id": "mistral",
		"enabled":      true,
		"pricing":      Object{"urls": []string{emptySrv.URL}},
	})
	// Disable bytedance-ark and stub FX provider so test stays 100% offline against local test server
	arkSrc.Data["enabled"] = false
	_, _ = a.store.Put("sources", "bytedance-ark", arkSrc.Data, arkSrc.Version)
	fxSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":"success","rates":{"CNY":7.0}}`))
	}))
	defer fxSrv.Close()
	a.fxProviders = []fxProvider{{
		Name:  "mock-fx",
		URL:   fxSrv.URL,
		Parse: func([]byte) (string, error) { return "7.0", nil },
	}}
	report := a.RefreshPublicSources(context.Background())
	if integer(report, "succeeded") != 0 || len(stringsFromField(report, "failed")) != 1 {
		t.Fatalf("expected empty mistral page to be reported in failed (succeeded=0), got %+v", report)
	}
}
