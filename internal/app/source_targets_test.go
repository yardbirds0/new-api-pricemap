package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestIndependentSourceRefreshMergesFieldsAndPreservesPrices(t *testing.T) {
	a := testApp(t)
	var hits []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
		switch r.URL.Path {
		case "/catalog":
			fmt.Fprint(w, "[New model](/card/completely-different-path.md)")
		case "/card/completely-different-path.md":
			fmt.Fprint(w, "Model ID: "+"`new-model-2026`"+"\n1,048,576 context window\n")
		case "/spec":
			fmt.Fprint(w, `{"data":[{"id":"new-model-2026","output":32768,"pdf":false}]}`)
		case "/spec-next":
			fmt.Fprint(w, `{"data":[{"id":"new-model-2026","output":null,"pdf":true}]}`)
		case "/benchmark":
			fmt.Fprint(w, `{"data":[{"id":"new-model-2026","tps":150.5},{"id":"similar-model-2026","tps":999}]}`)
		default:
			http.Error(w, "unexpected fetch", http.StatusNotFound)
		}
	}))
	defer upstream.Close()
	targets := []Object{
		{"id": "spec", "role": "capabilities", "url": upstream.URL + "/catalog", "parser": Object{"type": "index", "link_pattern": "^/card/", "detail": Object{"type": "document", "fields": Object{"context_window": `([\d,]+) context window`}}}},
		{"id": "limits", "role": "capabilities", "url": upstream.URL + "/spec", "parser": Object{"type": "json", "items_path": "data", "id_field": "id", "fields": Object{"max_output_tokens": "output", "pdf_input": "pdf"}}},
		{"id": "speed", "role": "performance", "url": "", "parser": Object{}},
	}
	src := put(t, a, "sources", "test-publisher", Object{"name": "Test", "enabled": true, "pricing": Object{"urls": []string{upstream.URL + "/prices"}}, "targets": targets})
	put(t, a, "prices", "legacy-price", Object{"source_id": src.ID, "origin": "collector"})

	run := func(target string) {
		t.Helper()
		w := request(t, a, "POST", "/api/v1/sources/test-publisher/targets/"+target+"/refresh", Object{}, "")
		if w.Code != 200 {
			t.Fatalf("refresh: %d %s", w.Code, w.Body)
		}
		a.wg.Wait()
	}
	run("spec")
	run("limits")
	if got := strings.Join(hits, ","); got != "/catalog,/card/completely-different-path.md,/spec" {
		t.Fatalf("independent target called unexpected URLs: %s", got)
	}
	mid, _ := capabilityModel(src, "new-model-2026")
	model, err := a.store.Get("models", mid)
	if err != nil {
		t.Fatal(err)
	}
	fields := object(object(object(model.Data, "capability_profiles"), "official"), "fields")
	contextFact, outputFact, pdfFact := object(fields, "context_window"), object(fields, "max_output_tokens"), object(fields, "pdf_input")
	if integer(contextFact, "value") != 1048576 || integer(outputFact, "value") != 32768 || pdfFact["value"] != false ||
		str(contextFact, "evidence_id") == str(outputFact, "evidence_id") {
		t.Fatal(fields)
	}
	price, err := a.store.Get("prices", "legacy-price")
	if err != nil || price.Version != 1 {
		t.Fatal(price, err)
	}
	targets[1]["url"] = upstream.URL + "/spec-next"
	src.Data["targets"] = targets
	if _, err := a.store.Put(src.Kind, src.ID, src.Data, src.Version); err != nil {
		t.Fatal(err)
	}
	run("limits")
	model, _ = a.store.Get("models", mid)
	fields = object(object(object(model.Data, "capability_profiles"), "official"), "fields")
	if integer(object(fields, "max_output_tokens"), "value") != 32768 || object(fields, "pdf_input")["value"] != true {
		t.Fatal(fields)
	}
	if err := a.upsertCollected("models", mid, Object{"official_id": "new-model-2026", "publisher_id": "test-publisher", "origin": "collector"}); err != nil {
		t.Fatal(err)
	}
	model, _ = a.store.Get("models", mid)
	if len(object(model.Data, "capability_profiles")) == 0 {
		t.Fatal("price-driven model replacement erased capabilities")
	}
	w := request(t, a, "POST", "/api/v1/sources/test-publisher/targets/speed/refresh", Object{}, "")
	if w.Code != 400 {
		t.Fatalf("empty URL must not queue a fetch: %d %s", w.Code, w.Body)
	}
	src, _ = a.store.Get("sources", src.ID)
	targets[2]["url"] = upstream.URL + "/benchmark"
	targets[2]["origin"] = "benchmark"
	targets[2]["provider_id"] = "benchmark-provider"
	targets[2]["parser"] = Object{"type": "json", "items_path": "data", "id_field": "id", "fields": Object{"output_tps": "tps"}}
	src.Data["targets"] = targets
	if _, err := a.store.Put(src.Kind, src.ID, src.Data, src.Version); err != nil {
		t.Fatal(err)
	}
	run("speed")
	model, _ = a.store.Get("models", mid)
	profiles := object(model.Data, "capability_profiles")
	benchmark := object(profiles, "performance:speed")
	fact := object(object(benchmark, "fields"), "output_tps")
	if fmt.Sprint(fact["value"]) != "150.5" || str(benchmark, "provider_id") != "benchmark-provider" || str(fact, "origin") != "benchmark" || len(object(profiles, "official")) == 0 {
		t.Fatal(profiles)
	}
	unmatched, _ := capabilityModel(src, "similar-model-2026")
	if _, err := a.store.Get("models", unmatched); err != ErrNotFound {
		t.Fatalf("benchmark source created an unknown model: %v", err)
	}
}

func TestSourceTargetsStartupAndBundledCapabilities(t *testing.T) {
	recipes := filepath.Join("..", "..", "data", "source-recipes.json")
	a, err := New(Config{DataDir: t.TempDir(), Sources: recipes})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	sources, err := a.store.List("sources")
	if err != nil || len(sources) == 0 {
		t.Fatal(len(sources), err)
	}
	for _, source := range sources {
		if err := validateSourceTargets(source.Data); err != nil {
			t.Fatal(source.ID, err)
		}
	}
	source, _ := a.store.Get("sources", "openai")
	id, _ := capabilityModel(source, "gpt-6.2-astra")
	model, err := a.store.Get("models", id)
	if err != nil {
		t.Fatal(err)
	}
	fields := object(object(object(model.Data, "capability_profiles"), "official"), "fields")
	if integer(object(fields, "context_window"), "value") != 1050000 || object(fields, "pdf_input")["value"] != true {
		t.Fatal(fields)
	}
	if err := a.seed(); err != nil {
		t.Fatal(err)
	}
	again, err := a.store.Get("models", id)
	if err != nil || again.Version != model.Version {
		t.Fatal(again.Version, model.Version, err)
	}
}

func TestAuthenticatedTargetDoesNotExposeCredentialOrForwardIt(t *testing.T) {
	a := testApp(t)
	const secret = "test-source-secret-value"
	foreignRequests := 0
	foreign := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { foreignRequests++ }))
	defer foreign.Close()
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != secret {
			t.Error("missing configured header")
		}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, foreign.URL, http.StatusFound)
			return
		}
		fmt.Fprintf(w, `{"data":[{"id":"secret-test-model","context":1024}],"echo":%q}`, secret)
	}))
	defer upstream.Close()
	a.client = upstream.Client()
	target := Object{"id": "auth", "role": "capabilities", "url": upstream.URL, "auth": Object{"type": "x-api-key"}, "parser": Object{"type": "json", "items_path": "data", "id_field": "id", "fields": Object{"context_window": "context"}}}
	source := put(t, a, "sources", "auth-test", Object{"enabled": true, "targets": []Object{target}, "identity": Object{"urls": []string{foreign.URL}}})
	w := request(t, a, "POST", "/api/v1/sources/auth-test/targets/auth/credential", Object{"api_key": secret}, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), secret) {
		t.Fatal(w.Code, w.Body.String())
	}
	ev, err := a.fetchSourceEvidence(context.Background(), source, upstream.URL, target)
	if err != nil || strings.Contains(encoded(ev), secret) || !strings.Contains(str(ev, "body"), "[REDACTED]") {
		t.Fatal(ev, err)
	}
	if _, err := a.fetchSourceEvidence(context.Background(), source, upstream.URL+"/redirect", target); err == nil || foreignRequests != 0 {
		t.Fatal(err, foreignRequests)
	}
	w = request(t, a, "GET", "/api/v1/catalog/export", nil, "")
	if strings.Contains(w.Body.String(), secret) {
		t.Fatal("credential exported")
	}
}
