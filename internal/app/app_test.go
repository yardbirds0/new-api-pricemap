package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testApp(t *testing.T) *App {
	t.Helper()
	a, e := New(Config{DataDir: t.TempDir(), Origins: "http://localhost:5173"})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(a.Close)
	return a
}
func put(t *testing.T, a *App, kind, id string, d Object) Resource {
	t.Helper()
	r, e := a.store.Put(kind, id, d, 0)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func request(t *testing.T, a *App, method, path string, body any, version string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewBufferString(encoded(body)))
	r.Header.Set("Content-Type", "application/json")
	if version != "" {
		r.Header.Set("If-Match", version)
	}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	return w
}
func testPrice() Object {
	return Object{"model_id": "m", "provider_id": "official", "currency": "USD", "basis": "official", "components": []any{map[string]any{"dimension": "input", "amount": "2", "unit_size": "1000000", "unit": "token"}, map[string]any{"dimension": "output", "amount": "8", "unit_size": "1000000", "unit": "token"}, map[string]any{"dimension": "cache_read", "amount": "0.2", "unit_size": "1000000", "unit": "token"}}}
}
func TestResourceVersionsLocksAndSecrets(t *testing.T) {
	a := testApp(t)
	w := request(t, a, "POST", "/api/v1/instances", Object{"id": "i", "base_url": "http://127.0.0.1:9999", "admin_token": "secret-admin-token", "inference_token": "sk-secretinfer"}, "")
	if w.Code != 201 || strings.Contains(w.Body.String(), "secret-admin-token") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	r, e := a.store.Get("instances", "i")
	if e != nil {
		t.Fatal(e)
	}
	if token, e := a.store.Secret(str(r.Data, "admin_secret_ref")); e != nil || token != "secret-admin-token" {
		t.Fatal("secret roundtrip failed", e)
	}
	raw, e := os.ReadFile(a.localPath("manager.db"))
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(raw, []byte("secret-admin-token")) {
		t.Fatal("plaintext credential in database")
	}
	w = request(t, a, "PUT", "/api/v1/instances/i", Object{"base_url": "http://localhost:9998"}, "9")
	if w.Code != 409 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = request(t, a, "PUT", "/api/v1/instances/i", Object{"base_url": "http://localhost:9998", "locked": true}, "1")
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	w = request(t, a, "DELETE", "/api/v1/instances/i", nil, "2")
	if w.Code != 423 {
		t.Fatal(w.Code)
	}
	w = request(t, a, "PUT", "/api/v1/instances/i", Object{"base_url": "http://localhost:9998"}, "")
	if w.Code != 428 {
		t.Fatal(w.Code)
	}
	ev, e := a.store.Event("j", "tool", Object{"secret": "secret-admin-token"})
	if e != nil || strings.Contains(encoded(ev), "secret-admin-token") {
		t.Fatal("event leaked secret", e)
	}
}
func TestQuoteCacheTimeAndCalendar(t *testing.T) {
	a := testApp(t)
	price := testPrice()
	put(t, a, "calendars", "cn", Object{"timezone": "Asia/Shanghai", "coverage_from": "2026-01-01", "coverage_to": "2026-12-31", "holidays": []string{"2026-11-10"}})
	price["schedule"] = Object{"timezone": "Asia/Shanghai", "calendar_id": "cn", "default_multiplier": "0.5", "periods": []Object{{"name": "peak", "weekdays": []any{1, 2, 3, 4, 5}, "exclude_holidays": true, "ranges": []any{[]any{"09:00", "12:00"}, []any{"14:00", "18:00"}}, "multiplier": "1"}}}
	for _, tc := range []struct{ at, want string }{{"2026-11-09T09:00:00+08:00", "2.3"}, {"2026-11-09T12:00:00+08:00", "1.15"}, {"2026-11-10T10:00:00+08:00", "1.15"}, {"2026-11-08T10:00:00+08:00", "1.15"}} {
		t.Run(tc.at, func(t *testing.T) {
			v, e := a.quote(Object{"price": price, "usage": Object{"input": "1000000", "cache_read": "500000", "output": "150000"}, "input_includes_cache": true, "at": tc.at})
			if e != nil {
				t.Fatal(e)
			}
			if got := str(v.(Object), "amount"); got != tc.want {
				t.Fatalf("%s != %s", got, tc.want)
			}
		})
	}
	if _, e := a.quote(Object{"price": price, "usage": Object{"input": "1"}, "at": "2027-01-01T10:00:00+08:00"}); e == nil {
		t.Fatal("calendar coverage silently ignored")
	}
	if _, e := a.quote(Object{"price": testPrice(), "usage": Object{"unknown": "1"}}); e == nil {
		t.Fatal("unknown price dimension treated as zero")
	}
	if _, e := a.quote(Object{"price": testPrice(), "usage": Object{"input": "5", "cache_read": "6"}, "input_includes_cache": true}); e == nil {
		t.Fatal("invalid cache accounting accepted")
	}
}
func TestImportAtomicAndDynamicCatalog(t *testing.T) {
	a := testApp(t)
	put(t, a, "models", "locked", Object{"official_id": "Exact-Case", "publisher_id": "p", "locked": true})
	_, e := a.importCatalog([]Resource{{ID: "new", Kind: "models", Data: Object{"official_id": "new-release", "publisher_id": "p"}}, {ID: "locked", Kind: "models", Version: 1, Data: Object{"official_id": "changed", "publisher_id": "p"}}}, true, false)
	if e == nil {
		t.Fatal("locked import succeeded")
	}
	if _, e = a.store.Get("models", "new"); e != ErrNotFound {
		t.Fatal("failed import was partial")
	}
	put(t, a, "offerings", "o", Object{"upstream_model": "Exact-Case-extra"})
	v, e := a.matchOfferings(Object{"apply_exact": true})
	if e != nil {
		t.Fatal(e)
	}
	if str(Object(array(v.(Object), "items")[0].(map[string]any)), "status") != "needs_agent" {
		t.Fatal("suffix stripped automatically")
	}
}
func TestSourceFetchAndFailureRetention(t *testing.T) {
	a := testApp(t)
	fail := false
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			http.Error(w, "maintenance", 503)
			return
		}
		respond(w, 200, Object{"data": []Object{{"id": "brand-new-model", "pricing": Object{"prompt": "0.000002", "completion": "0.000008"}}}})
	}))
	defer up.Close()
	put(t, a, "sources", "s", Object{"name": "S", "publisher_id": "p", "enabled": true, "identity": Object{"urls": []string{up.URL}}, "pricing": Object{"urls": []string{up.URL}}, "parser": Object{"type": "json_models", "items_path": "data", "id_field": "id", "prices": Object{"input": Object{"path": "pricing.prompt"}, "output": Object{"path": "pricing.completion"}}}})
	v, e := a.refreshSource(context.Background(), "job", "s")
	if e != nil || integer(v.(Object), "normalized_models") != 1 {
		t.Fatal(v, e)
	}
	models, _ := a.store.List("models")
	prices, _ := a.store.List("prices")
	if len(models) != 1 || len(prices) != 1 || str(models[0].Data, "official_id") != "brand-new-model" {
		t.Fatal("new model not discovered")
	}
	fail = true
	if _, e = a.refreshSource(context.Background(), "job", "s"); e == nil {
		t.Fatal("outage reported as success")
	}
	prices, _ = a.store.List("prices")
	if len(prices) != 1 {
		t.Fatal("outage erased old price")
	}
	if !boolean(prices[0].Data, "stale") {
		t.Fatal("retained outage price was not marked stale")
	}
}
func TestSSEReplayAndOriginPolicy(t *testing.T) {
	a := testApp(t)
	put(t, a, "jobs", "j", Object{"status": "completed"})
	first, _ := a.store.Event("j", "message.delta", Object{"text": "hello"})
	second, _ := a.store.Event("j", "job.completed", Object{})
	w := request(t, a, "GET", fmt.Sprintf("/api/v1/jobs/j/events?format=json&after=%d", first.Sequence), nil, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "hello") || !strings.Contains(w.Body.String(), fmt.Sprint(second.Sequence)) {
		t.Fatal(w.Body.String())
	}
	r := httptest.NewRequest("POST", "/api/v1/models", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://hostile.example")
	w = httptest.NewRecorder()
	a.Handler().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestLegacyReadbackRollbackPreservesOtherFields(t *testing.T) {
	a := testApp(t)
	fields := Object{"target": 1, "untouched": 9}
	var mu sync.Mutex
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "GET" {
			respond(w, 200, Object{"success": true, "data": []Object{{"key": "ModelRatio", "value": encoded(fields)}}})
			return
		}
		var d Object
		_ = json.NewDecoder(r.Body).Decode(&d)
		_ = json.Unmarshal([]byte(str(d, "value")), &fields)
		respond(w, 200, Object{"success": true})
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "admin", "allow_legacy_writes": true})
	_ = a.store.SaveSecret("admin", "test-token")
	plan, e := a.previewChange(context.Background(), Object{"instance_id": "i", "operations": []Object{{"target": "option", "key": "ModelRatio", "model": "target", "value": "2"}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.applyChange(context.Background(), "j", plan.ID, false); e != nil {
		t.Fatal(e)
	}
	mu.Lock()
	fields["untouched"] = 10
	mu.Unlock()
	if _, e = a.applyChange(context.Background(), "j", plan.ID, true); e != nil {
		t.Fatal(e)
	}
	if !equivalent(fields["target"], 1) || !equivalent(fields["untouched"], 10) {
		t.Fatal(fields)
	}
}
func TestRemoteConflictDoesNotOverwrite(t *testing.T) {
	a := testApp(t)
	value := "1"
	writes := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writes++
		}
		respond(w, 200, Object{"success": true, "data": []Object{{"key": "ModelRatio", "value": `{"m":` + value + `}`}}})
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "admin_secret_ref": "admin", "allow_legacy_writes": true})
	_ = a.store.SaveSecret("admin", "test-token")
	plan, e := a.previewChange(context.Background(), Object{"instance_id": "i", "operations": []Object{{"target": "option", "key": "ModelRatio", "model": "m", "value": "2"}}})
	if e != nil {
		t.Fatal(e)
	}
	value = "3"
	if _, e = a.applyChange(context.Background(), "j", plan.ID, false); e != ErrConflict {
		t.Fatal(e)
	}
	if writes != 0 {
		t.Fatal("conflicting remote record overwritten")
	}
}
func TestKimiStaticTablesRejectDynamicCode(t *testing.T) {
	source := `_jsx(DocTable, {columns:[{title:"Model"},{title:_jsx(Tooltip,{children:"Input"})}],rows:[[_jsx(A,{children:"future-model"}),"$2.00 / MTok"]]})`
	body := `{"compiledSource":` + strconvQuote(source) + `}`
	tables, e := parseKimiTables(body)
	if e != nil || len(tables) != 1 || tables[0].Rows[0][0] != "future-model" {
		t.Fatal(tables, e)
	}
	badBody := `{"compiledSource":` + strconvQuote(`_jsx(DocTable,{columns:[{title:"Model"}],rows:loadRemoteCode()})`) + `}`
	if _, e = parseKimiTables(badBody); e == nil {
		t.Fatal("dynamic expression accepted")
	}
}
func strconvQuote(s string) string { return encoded(s) }
func TestDocumentPriceParsers(t *testing.T) {
	a := testApp(t)
	openAIMD := `
| Model | Input | Cached input | Output |
| --- | --- | --- | --- |
| gpt-5.4 | $2.50 | $0.25 | $15.00 |
| gpt-5.4-mini | $0.75 | $0.075 | $4.50 |
`
	s1 := put(t, a, "sources", "openai", Object{"name": "OpenAI", "publisher_id": "openai", "enabled": true})
	n1, _ := a.parseDocumentPrices(s1, Object{"id": "ev1"}, openAIMD, map[string]bool{})
	if n1 != 2 {
		t.Fatalf("expected 2 OpenAI models, got %d", n1)
	}
	deepSeekMD := `
> | MODEL | deepseek-chat | deepseek-reasoner |
> | --- | --- | --- |
> | 1M TOKENS INPUT (CACHE HIT) | $0.028 | $0.028 |
> | 1M TOKENS INPUT (CACHE MISS) | $0.28 | $0.28 |
> | 1M TOKENS OUTPUT | $0.42 | $0.42 |
`
	s2 := put(t, a, "sources", "deepseek", Object{"name": "DeepSeek", "publisher_id": "deepseek", "enabled": true})
	n2, _ := a.parseDocumentPrices(s2, Object{"id": "ev2"}, deepSeekMD, map[string]bool{})
	if n2 != 2 {
		t.Fatalf("expected 2 DeepSeek models, got %d", n2)
	}
	anthropicHTML := `<div><h3 class="card-pricing_model_title">Sonnet 4.6</h3><div><span>Input</span><span>$3 / MTok</span></div><div><span>Output</span><span>$15 / MTok</span></div><div><span>Prompt caching</span><span>$3.75 / MTok write</span><span>$0.30 / MTok read</span></div></div>`
	s3 := put(t, a, "sources", "anthropic", Object{"name": "Anthropic", "publisher_id": "anthropic", "enabled": true})
	n3, _ := a.parseDocumentPrices(s3, Object{"id": "ev3"}, anthropicHTML, map[string]bool{})
	if n3 != 1 {
		t.Fatalf("expected 1 Anthropic model, got %d", n3)
	}
}
func TestPiRPCWithMockModel(t *testing.T) {
	if os.Getenv("TEST_PI") == "" {
		t.Skip("set TEST_PI=1 to exercise installed Pi with a local mock model; no external model or footprint measurement")
	}
	a := testApp(t)
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	a.cfg.PiCommand = filepath.Join(root, "agent", "node_modules", "@earendil-works", "pi-coding-agent", "dist", "bundle", "cli.js")
	a.cfg.NodeCommand = "node"
	a.cfg.Extension = filepath.Join(root, "agent", "manager-tools.ts")
	requests := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Header.Get("Authorization") != "Bearer sk-fakekey-7" {
			t.Errorf("routing key %q", r.Header.Get("Authorization"))
		}
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("wrong endpoint: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if requests == 3 && !strings.Contains(string(body), "Done using the catalog tool.") {
			t.Error("follow-up lost previous assistant response")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if requests == 1 {
			fmt.Fprint(w, "data: "+encoded(Object{"id": "c1", "object": "chat.completion.chunk", "created": 1, "model": "mock-model", "choices": []Object{{"index": 0, "delta": Object{"role": "assistant", "tool_calls": []Object{{"index": 0, "id": "tc1", "type": "function", "function": Object{"name": "manager", "arguments": `{"action":"catalog.list","params":{"kind":"models"}}`}}}}, "finish_reason": nil}}})+"\n\n")
			fmt.Fprint(w, "data: "+encoded(Object{"id": "c1", "choices": []Object{{"index": 0, "delta": Object{}, "finish_reason": "tool_calls"}}})+"\n\n")
		} else {
			fmt.Fprint(w, "data: "+encoded(Object{"id": "c2", "choices": []Object{{"index": 0, "delta": Object{"role": "assistant", "content": "Done using the catalog tool."}, "finish_reason": nil}}})+"\n\n")
			fmt.Fprint(w, "data: "+encoded(Object{"id": "c2", "choices": []Object{{"index": 0, "delta": Object{}, "finish_reason": "stop"}}})+"\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer up.Close()
	put(t, a, "instances", "i", Object{"base_url": up.URL, "inference_secret_ref": "infer"})
	_ = a.store.SaveSecret("infer", "sk-fakekey")
	put(t, a, "agent-configs", "cfg", Object{"instance_id": "i", "channel_id": "7", "model": "mock-model"})
	put(t, a, "jobs", "test-session", Object{"status": "running"})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	_, e = a.runAgent(ctx, "test-session", Object{"config_id": "cfg", "message": "List models with the manager tool and finish."})
	if e != nil {
		events, _ := a.store.Events("test-session", 0, 1000)
		t.Fatalf("%v\n%s", e, encoded(events))
	}
	events, _ := a.store.Events("test-session", 0, 1000)
	if requests != 2 || !strings.Contains(encoded(events), "tool.completed") || !strings.Contains(encoded(events), "agent_settled") {
		t.Fatalf("Pi tool lifecycle not completed: requests=%d %s", requests, encoded(events))
	}
	put(t, a, "jobs", "test-followup", Object{"status": "running"})
	_, e = a.runAgent(ctx, "test-followup", Object{"config_id": "cfg", "message": "Continue our previous conversation.", "session_id": "test-session"})
	if e != nil || requests != 3 {
		t.Fatalf("Pi followup failed: requests=%d error=%v", requests, e)
	}
}

func TestProvisionInferenceTokenAndAuthErrors(t *testing.T) {
	a := testApp(t)
	createdTokens := 0
	const generatedRawKey = "pmAutoKey9876543210abcdef"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer admin-pat-xyz" || r.Header.Get("New-Api-User") != "1" {
			respond(w, 401, Object{"success": false, "message": "unauthorized"})
			return
		}
		switch {
		case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/token/"):
			if createdTokens == 0 {
				respond(w, 200, Object{"success": true, "data": Object{"items": []Object{}, "total": 0}})
				return
			}
			respond(w, 200, Object{"success": true, "data": Object{"items": []Object{{"id": 42, "name": "PriceMap", "status": 1, "unlimited_quota": true, "expired_time": -1, "key": "pmAuto****cdef"}}, "total": 1}})
		case r.Method == "POST" && r.URL.Path == "/api/token/":
			createdTokens++
			respond(w, 200, Object{"success": true, "message": ""})
		case r.Method == "POST" && r.URL.Path == "/api/token/42/key":
			respond(w, 200, Object{"success": true, "data": Object{"key": generatedRawKey}})
		default:
			respond(w, 404, Object{"success": false, "message": "not found"})
		}
	}))
	defer up.Close()

	w := request(t, a, "POST", "/api/v1/instances", Object{"id": "site1", "name": "Demo Site", "base_url": up.URL, "user_id": 1, "admin_token": "admin-pat-xyz"}, "")
	if w.Code != 201 {
		t.Fatalf("create instance failed: %d %s", w.Code, w.Body.String())
	}
	put(t, a, "agent-configs", "cfg1", Object{"instance_id": "site1", "channel_id": "5", "model": "deepseek-v4.1-flash"})

	// Missing inference token must return inference_token_required
	if _, _, err := a.agentEndpoint(context.Background(), "cfg1"); err == nil {
		t.Fatal("expected missing inference token error")
	} else if !strings.Contains(encoded(err), "inference_token_required") && !strings.Contains(err.Error(), "推理 Key") {
		t.Fatalf("unexpected error: %v", err)
	}

	// Auto-create PriceMap inference token via admin authorization
	w = request(t, a, "POST", "/api/v1/instances/site1/inference-token", Object{"name": "PriceMap"}, "")
	if w.Code != 200 {
		t.Fatalf("provision failed: %d %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), generatedRawKey) {
		t.Fatal("provision response leaked plaintext inference key")
	}
	_, pinnedKey, err := a.agentEndpoint(context.Background(), "cfg1")
	if err != nil {
		t.Fatalf("agentEndpoint after provision failed: %v", err)
	}
	if pinnedKey != "sk-"+generatedRawKey+"-5" {
		t.Fatalf("unexpected pinned key format")
	}
	if createdTokens != 1 {
		t.Fatalf("expected 1 remote token creation, got %d", createdTokens)
	}

	// Second call without force_new reuses existing valid PriceMap token
	w = request(t, a, "POST", "/api/v1/instances/site1/inference-token", Object{"name": "PriceMap"}, "")
	if w.Code != 200 || createdTokens != 1 {
		t.Fatalf("expected reuse without second POST, code=%d created=%d body=%s", w.Code, createdTokens, w.Body.String())
	}

	// Verify auth error detection and secret redaction
	if !isInferenceAuthError(`401: {"code":"","message":"Invalid token (request id: 123)","type":"new_api_error"}`) {
		t.Fatal("expected 401 Invalid token to be recognized as inference auth error")
	}
	redacted := redactInlineSecrets("bad key sk-abcdef1234567890 rejected")
	if strings.Contains(redacted, "abcdef1234567890") {
		t.Fatalf("inline secret not redacted: %s", redacted)
	}
}
