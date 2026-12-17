package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestModelPricingCASAndChannelPayload(t *testing.T) {
	a := testApp(t)
	pricing := Object{"ModelRatio": 1, "CompletionRatio": 2}
	var mu sync.Mutex
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(r.URL.Path, "preview") {
			respond(w, 200, Object{"success": true, "data": Object{"effective": "ok"}})
			return
		}
		if r.Method == "GET" {
			respond(w, 200, Object{"success": true, "data": Object{"entries": []Object{{"model_name": "m", "configured": pricing, "version": hash(pricing)}}, "empty_version": hash(Object{})}})
			return
		}
		if r.Method != "PATCH" {
			t.Error("expected PATCH", r.Method)
		}
		var d Object
		_ = json.NewDecoder(r.Body).Decode(&d)
		changes := array(d, "changes")
		op := Object(changes[0].(map[string]any))
		if str(op, "expected_version") != hash(pricing) {
			w.WriteHeader(409)
			return
		}
		pricing = object(op, "pricing")
		respond(w, 200, Object{"success": true})
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "a"})
	_ = a.store.SaveSecret("a", "test-key")
	plan, e := a.previewChange(context.Background(), Object{"instance_id": "i", "operations": []Object{{"target": "model_pricing", "model": "m", "value": Object{"ModelRatio": 2, "CompletionRatio": 3}}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.applyChange(context.Background(), "job", plan.ID, false); e != nil {
		t.Fatal(e)
	}
	if _, e = a.applyChange(context.Background(), "job", plan.ID, true); e != nil {
		t.Fatal(e)
	}
	if !equivalent(pricing, Object{"ModelRatio": 1, "CompletionRatio": 2}) {
		t.Fatal(pricing)
	}
}
func TestReadbackAfterLostWriteResponse(t *testing.T) {
	a := testApp(t)
	value := 1
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			value = 2
			conn, _, e := w.(http.Hijacker).Hijack()
			if e == nil {
				_ = conn.Close()
			}
			return
		}
		respond(w, 200, Object{"success": true, "data": []Object{{"key": "ModelRatio", "value": fmt.Sprintf(`{"m":%d}`, value)}}})
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "a", "allow_legacy_writes": true})
	_ = a.store.SaveSecret("a", "token")
	plan, e := a.previewChange(context.Background(), Object{"instance_id": "i", "operations": []Object{{"target": "option", "key": "ModelRatio", "model": "m", "value": "2"}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.applyChange(context.Background(), "job", plan.ID, false); e != nil {
		t.Fatal("write succeeded but lost HTTP response must be confirmed by readback", e)
	}
	c, _ := a.store.Get("changes", plan.ID)
	if str(c.Data, "status") != "applied" {
		t.Fatal(c.Data)
	}
}
func TestRecoveryAndEncryptedPersistence(t *testing.T) {
	dir := t.TempDir()
	a, e := New(Config{DataDir: dir})
	if e != nil {
		t.Fatal(e)
	}
	put(t, a, "jobs", "j", Object{"status": "running"})
	_ = a.store.SaveSecret("k", "persisted-secret")
	a.Close()
	a, e = New(Config{DataDir: dir})
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	j, _ := a.store.Get("jobs", "j")
	if str(j.Data, "status") != "interrupted" {
		t.Fatal(j.Data)
	}
	if s, e := a.store.Secret("k"); e != nil || s != "persisted-secret" {
		t.Fatal(s, e)
	}
}
func TestSitePricingV2AndLegacyFallback(t *testing.T) {
	a := testApp(t)
	v2Enabled := true
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/option/model_pricing" {
			if !v2Enabled {
				w.WriteHeader(404)
				return
			}
			respond(w, 200, Object{
				"success": true,
				"data": Object{
					"entries": []Object{
						{"model_name": "deepseek-r1", "configured": Object{"ModelRatio": 0.287, "CompletionRatio": 3.9965, "CacheRatio": 0.5}},
					},
					"options": Object{
						"ModelRatio": `{"deepseek-r1":0.287,"extra-opt":0.5}`,
					},
				},
			})
			return
		}
		if r.URL.Path == "/api/option/" {
			respond(w, 200, Object{
				"success": true,
				"data": []Object{
					{"key": "ModelRatio", "value": `{"legacy-model":0.14}`},
					{"key": "CompletionRatio", "value": `{"legacy-model":2}`},
				},
			})
			return
		}
		w.WriteHeader(404)
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "a", "allow_legacy_writes": true})
	_ = a.store.SaveSecret("a", "token")

	resV2 := request(t, a, "GET", "/api/v1/instances/i/site-pricing", nil, "")
	if resV2.Code != 200 {
		t.Fatal(resV2.Code, resV2.Body.String())
	}
	var outV2 Object
	_ = json.Unmarshal(resV2.Body.Bytes(), &outV2)
	if str(outV2, "adapter") != "model_pricing" || !boolean(outV2, "pricing_v2") {
		t.Fatal(outV2)
	}
	modelsV2 := object(outV2, "models")
	if fmt.Sprint(object(object(modelsV2, "deepseek-r1"), "configured")["ModelRatio"]) != "0.287" {
		t.Fatal(modelsV2)
	}
	if fmt.Sprint(object(object(modelsV2, "extra-opt"), "configured")["ModelRatio"]) != "0.5" {
		t.Fatal(modelsV2)
	}

	v2Enabled = false
	resLegacy := request(t, a, "GET", "/api/v1/instances/i/site-pricing", nil, "")
	if resLegacy.Code != 200 {
		t.Fatal(resLegacy.Code, resLegacy.Body.String())
	}
	var outLegacy Object
	_ = json.Unmarshal(resLegacy.Body.Bytes(), &outLegacy)
	if str(outLegacy, "adapter") != "option" || boolean(outLegacy, "pricing_v2") {
		t.Fatal(outLegacy)
	}
	modelsLegacy := object(outLegacy, "models")
	if fmt.Sprint(object(object(modelsLegacy, "legacy-model"), "configured")["CompletionRatio"]) != "2" {
		t.Fatal(modelsLegacy)
	}
}
func TestModelPricingTieredExprAndCreateCacheRatio(t *testing.T) {
	a := testApp(t)
	pricing := Object{"ModelRatio": 0.5, "CompletionRatio": 5, "CacheRatio": 0.1, "CreateCacheRatio": 1.25}
	var mu sync.Mutex
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(r.URL.Path, "preview") {
			respond(w, 200, Object{"success": true, "data": Object{"effective": "ok"}})
			return
		}
		if r.Method == "GET" {
			respond(w, 200, Object{"success": true, "data": Object{"entries": []Object{{"model_name": "deepseek-flash", "configured": pricing, "version": hash(pricing)}}, "empty_version": hash(Object{})}})
			return
		}
		var d Object
		_ = json.NewDecoder(r.Body).Decode(&d)
		changes := array(d, "changes")
		op := Object(changes[0].(map[string]any))
		if str(op, "expected_version") != hash(pricing) {
			w.WriteHeader(409)
			return
		}
		pricing = object(op, "pricing")
		respond(w, 200, Object{"success": true})
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "a"})
	_ = a.store.SaveSecret("a", "test-key")

	expr := `weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 ? tier("peak", p * 0.277778 + c * 1.111111 + cr * 0.005556) : tier("off_peak", p * 0.138889 + c * 0.555556 + cr * 0.002778)`
	plan, e := a.previewChange(context.Background(), Object{
		"instance_id": "i",
		"operations": []Object{{
			"target": "model_pricing",
			"model":  "deepseek-flash",
			"value": Object{
				"billing_setting.billing_mode": "tiered_expr",
				"billing_setting.billing_expr": expr,
			},
		}},
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.applyChange(context.Background(), "job", plan.ID, false); e != nil {
		t.Fatal(e)
	}
	if str(pricing, "billing_setting.billing_mode") != "tiered_expr" || str(pricing, "billing_setting.billing_expr") != expr {
		t.Fatalf("unexpected tiered_expr payload: %v", pricing)
	}
	if _, e = a.applyChange(context.Background(), "job", plan.ID, true); e != nil {
		t.Fatal(e)
	}
	if !equivalent(pricing, Object{"ModelRatio": 0.5, "CompletionRatio": 5, "CacheRatio": 0.1, "CreateCacheRatio": 1.25}) {
		t.Fatalf("rollback mismatch: %v", pricing)
	}
}
func TestLiveOfficialCollectors(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") == "" {
		t.Skip("explicit live network check")
	}
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	a, e := New(Config{DataDir: t.TempDir(), Sources: filepath.Join(root, "data", "source-recipes.json")})
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	for _, id := range []string{"cerebras", "novita", "moonshot-kimi"} {
		t.Run(id, func(t *testing.T) {
			result, e := a.refreshSource(context.Background(), "live", id)
			if e != nil {
				t.Fatal(e)
			}
			d := result.(Object)
			if integer(d, "normalized_models") == 0 {
				t.Fatalf("no models normalized: %s", encoded(d))
			}
			rows, _ := a.store.List("prices")
			n := 0
			for _, r := range rows {
				if str(r.Data, "source_id") == id {
					n++
				}
			}
			if n == 0 {
				t.Fatal("no prices normalized")
			}
			t.Logf("source=%s models=%d prices=%d errors=%s", id, integer(d, "normalized_models"), n, encoded(d["errors"]))
		})
	}
}

func TestLiveGoogleGeminiPricingAndModelSpecs(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_LIVE_SOURCES=1 to verify live Google Gemini pricing and model-specs")
	}
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	a, e := New(Config{DataDir: t.TempDir(), Sources: filepath.Join(root, "data", "source-recipes.json")})
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()

	res, err := a.refreshSource(context.Background(), "live-gemini", "google-gemini")
	if err != nil {
		t.Fatalf("refreshSource(google-gemini) failed: %v", err)
	}
	d := res.(Object)
	if got := integer(d, "normalized_models"); got < 15 {
		t.Fatalf("expected >=15 live Google Gemini models, got %d (%s)", got, encoded(d))
	}
	t.Logf("pricing normalized_models=%d status=%s errors=%s", integer(d, "normalized_models"), str(d, "status"), encoded(d["errors"]))

	src, err := a.store.Get("sources", "google-gemini")
	if err != nil {
		t.Fatal(err)
	}
	var specTarget Object
	for _, rawT := range array(src.Data, "targets") {
		if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" {
			specTarget = Object(tObj)
			break
		}
	}
	if len(specTarget) == 0 {
		t.Fatal("missing google-gemini model-specs target")
	}
	specRes, err := a.runSourceTarget(context.Background(), "live-gemini-specs", src, specTarget)
	if err != nil {
		t.Fatalf("runSourceTarget(model-specs) failed: %v", err)
	}
	if status := str(specRes, "status"); status != "normalized" && status != "partial_failure" {
		t.Fatalf("unexpected model-specs status=%q (%s)", status, encoded(specRes))
	}
	if matched := integer(specRes, "records_matched"); matched < 10 {
		t.Fatalf("expected >=10 matched model-specs records, got %d (%s)", matched, encoded(specRes))
	}
	t.Logf("model-specs status=%s records_matched=%d models_updated=%d errors=%s",
		str(specRes, "status"), integer(specRes, "records_matched"), integer(specRes, "models_updated"), encoded(specRes["errors"]))

	// Verify Gemini 4 Carbon specs & pricing were extracted accurately.
	carbonID := hash(Object{"publisher": "google-gemini", "official_id": "gemini-4-carbon"})
	carbon, err := a.store.Get("models", carbonID)
	if err != nil {
		t.Fatalf("get gemini-4-carbon failed: %v", err)
	}
	specs := mergePublicModelSpecs(carbon.Data)
	t.Logf("gemini-4-carbon released_at=%s specs=%s", str(carbon.Data, "released_at"), encoded(specs))
	if integer(specs, "max_input_tokens") != 1048576 {
		t.Fatalf("expected gemini-4-carbon max_input_tokens=1048576, got %v", specs["max_input_tokens"])
	}
	efforts := stringsFromField(specs, "reasoning_effort")
	if len(efforts) < 2 || efforts[0] == "defaults" {
		t.Fatalf("unexpected gemini-4-carbon reasoning_effort=%v", efforts)
	}
}

func TestExchangeRateSyncAndManualOverride(t *testing.T) {
	a := testApp(t)
	h := a.Handler()

	// 1. Default rate before any sync
	req := httptest.NewRequest(http.MethodGet, "/api/v1/pricing/exchange-rate", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var initial Object
	_ = json.Unmarshal(rec.Body.Bytes(), &initial)
	if str(initial, "rate") != "7.20" || !boolean(initial, "is_default") {
		t.Fatalf("unexpected default exchange rate: %v", initial)
	}

	// 2. Mock primary failing and secondary FX source succeeding
	fxSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			w.WriteHeader(503)
			return
		}
		respond(w, 200, Object{"usd": Object{"cny": 7.18654}})
	}))
	defer fxSrv.Close()

	defaults := defaultFXProviders()
	a.fxProviders = []fxProvider{
		{Name: "primary-fail", URL: fxSrv.URL + "/fail", Parse: defaults[0].Parse},
		{Name: "secondary-ok", URL: fxSrv.URL + "/ok", Parse: defaults[1].Parse},
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/pricing/exchange-rate/refresh", strings.NewReader(`{}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 on refresh, got %d: %s", rec.Code, rec.Body.String())
	}
	var synced Object
	_ = json.Unmarshal(rec.Body.Bytes(), &synced)
	if str(synced, "rate") != "7.1865" || str(synced, "source") != "secondary-ok" || boolean(synced, "manual") {
		t.Fatalf("unexpected synced exchange rate: %v", synced)
	}

	// 3. Manual override via PUT
	req = httptest.NewRequest(http.MethodPut, "/api/v1/pricing/exchange-rate", strings.NewReader(`{"rate":"7.3"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 on manual PUT, got %d: %s", rec.Code, rec.Body.String())
	}
	var manual Object
	_ = json.Unmarshal(rec.Body.Bytes(), &manual)
	if str(manual, "rate") != "7.30" || !boolean(manual, "manual") {
		t.Fatalf("unexpected manual exchange rate: %v", manual)
	}

	// 4. Reject out-of-range rate
	req = httptest.NewRequest(http.MethodPut, "/api/v1/pricing/exchange-rate", strings.NewReader(`{"rate":"0"}`))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 on invalid rate, got %d", rec.Code)
	}
}
