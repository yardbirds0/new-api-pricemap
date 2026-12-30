package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalAADisplaySlugAndAliases(t *testing.T) {
	if got := canonicalAADisplaySlug("Ministral 3 (14B)"); got != "ministral-3-14b" {
		t.Fatalf("canonicalAADisplaySlug(Ministral 3 (14B)) = %q, want ministral-3-14b", got)
	}
	if got := canonicalAADisplaySlug("Ministral 3 (3B)"); got != "ministral-3-3b" {
		t.Fatalf("canonicalAADisplaySlug(Ministral 3 (3B)) = %q, want ministral-3-3b", got)
	}
	// Non-size parentheses must still be rejected cleanly
	if got := canonicalAADisplaySlug("Model (Legacy Alias)"); got != "" {
		t.Fatalf("expected non-size parenthetical display name to be rejected, got %q", got)
	}
	mistralKeys := canonicalAASlugKeys("mistral", "mistral-5-0-flash")
	found := false
	for _, k := range mistralKeys {
		if k == "mistral-5-flash" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected mistral-5-flash in canonicalAASlugKeys(mistral, mistral-5-0-flash), got %v", mistralKeys)
	}
	stepKeys := canonicalAASlugKeys("stepfun", "step-3-5-flash-0202")
	found = false
	for _, k := range stepKeys {
		if k == "step-3-5-flash" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected step-3-5-flash in canonicalAASlugKeys(stepfun, step-3-5-flash-0202), got %v", stepKeys)
	}
}

func TestSyncAAProvidersBenchmarksHostIsolation(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	seedModel := func(id, sourceID, pubID, basis, officialID, displayName string) {
		_, _ = a.store.Put("sources", sourceID, Object{"id": sourceID, "name": sourceID, "publisher_id": pubID, "enabled": true}, 0)
		_, err := a.store.Put("models", id, Object{
			"id":           id,
			"official_id":  officialID,
			"display_name": displayName,
			"source_id":    sourceID,
			"publisher_id": pubID,
			"basis":        basis,
		}, 0)
		if err != nil {
			t.Fatalf("put model %s: %v", id, err)
		}
		_, _ = a.store.Put("prices", "p-"+id, Object{
			"id":        "p-" + id,
			"model_id":  id,
			"source_id": sourceID,
			"basis":     basis,
			"currency":  "USD",
			"components": []Object{
				{"dimension": "input", "amount": "1", "unit_size": "1000000", "unit": "token"},
				{"dimension": "output", "amount": "2", "unit_size": "1000000", "unit": "token"},
			},
		}, 0)
	}

	seedModel("m-di-glm", "deepinfra", "zhipu", "channel", "zai-org/GLM-5.3-Flash", "GLM-5.3-Flash")
	seedModel("m-tg-glm", "together-ai", "zhipu", "channel", "zai-org/GLM-5.3-Flash", "GLM-5.3-Flash")
	seedModel("m-fw-glm", "fireworks-ai", "zhipu", "channel", "accounts/fireworks/models/glm-5p3-flash", "GLM-5.3-Flash")
	seedModel("m-mistral-5", "mistral", "mistral", "official", "mistral-5-flash", "Mistral 5 Flash")

	payload := []map[string]any{
		{
			"id":    "row-di",
			"label": "GLM-5.3-Flash (max) (FP8)",
			"host":  map[string]any{"slug": "deepinfra", "name": "DeepInfra"},
			"model": map[string]any{
				"release": map[string]any{"slug": "glm-5-3-flash"},
				"creator": map[string]any{"name": "Z.ai"},
			},
			"performance": map[string]any{
				"outputSpeed":            148.9,
				"timeToFirstToken":       0.85,
				"timeToFirstAnswerToken": 2.4,
				"endpointErrorRate":      0.0,
			},
		},
		{
			"id":    "row-fw-std",
			"label": "GLM-5.3-Flash (max)",
			"host":  map[string]any{"slug": "fireworks", "name": "Fireworks"},
			"model": map[string]any{
				"release": map[string]any{"slug": "glm-5-3-flash"},
				"creator": map[string]any{"name": "Z.ai"},
			},
			"performance": map[string]any{
				"outputSpeed":      125.0,
				"timeToFirstToken": 0.92,
			},
		},
		{
			// Ultrafast paid tier must NOT overwrite standard SKU
			"id":    "row-fw-fast",
			"label": "GLM-5.3-Flash (max) (Ultrafast, Preview)",
			"host":  map[string]any{"slug": "fireworks", "name": "Fireworks"},
			"model": map[string]any{
				"release": map[string]any{"slug": "glm-5-3-flash"},
				"creator": map[string]any{"name": "Z.ai"},
			},
			"performance": map[string]any{
				"outputSpeed":      462.0,
				"timeToFirstToken": 0.35,
			},
		},
		{
			"id":    "row-mistral",
			"label": "Mistral 5 Flash (max)",
			"host":  map[string]any{"slug": "mistral", "name": "Mistral"},
			"model": map[string]any{
				"release": map[string]any{"slug": "mistral-5-0-flash"},
				"creator": map[string]any{"name": "Mistral"},
			},
			"performance": map[string]any{
				"outputSpeed":      162.3,
				"timeToFirstToken": 0.62,
			},
		},
	}
	rawJSON, _ := json.Marshal(payload)
	quotedRSC, _ := json.Marshal(`5:["$","div",null,{"rows":` + string(rawJSON) + `}]`)
	html := `<script>self.__next_f.push([1,` + string(quotedRSC) + `])</script>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}))
	defer srv.Close()

	res := a.syncAAProvidersBenchmarksWithURL(context.Background(), srv.URL)
	if str(res, "status") != "ok" || integer(res, "models_updated") != 3 {
		t.Fatalf("unexpected sync result: %+v", res)
	}

	// DeepInfra got 148.9 tok/s; Together AI must stay untouched (host isolation!)
	di, _ := a.store.Get("models", "m-di-glm")
	diPerf := extractPublicModelPerformance(di.Data)
	if str(diPerf, "source") != "artificial-analysis-providers" || diPerf["output_tps"] != 148.9 {
		t.Fatalf("deepinfra perf mismatch: %+v", diPerf)
	}
	tg, _ := a.store.Get("models", "m-tg-glm")
	if extractPublicModelPerformance(tg.Data) != nil {
		t.Fatalf("together-ai MUST NOT inherit deepinfra speed!")
	}
	// Fireworks standard SKU got 125.0 (NOT 462.0 Ultrafast!)
	fw, _ := a.store.Get("models", "m-fw-glm")
	fwPerf := extractPublicModelPerformance(fw.Data)
	if fwPerf == nil || fwPerf["output_tps"] != 125.0 {
		t.Fatalf("fireworks standard SKU should get 125.0, got %+v", fwPerf)
	}
	// Mistral official matched mistral-5-0-flash -> mistral-5-flash
	ms, _ := a.store.Get("models", "m-mistral-5")
	msPerf := extractPublicModelPerformance(ms.Data)
	if msPerf == nil || msPerf["output_tps"] != 162.3 {
		t.Fatalf("mistral-5-flash perf mismatch: %+v", msPerf)
	}
}

func TestSyncOpenRouterTelemetryFallbackAndSecretSafety(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	// Empty key skips cleanly
	if skipped := a.SyncOpenRouterTelemetry(context.Background(), ""); str(skipped, "status") != "skipped" {
		t.Fatalf("expected skipped with empty key, got %+v", skipped)
	}

	const secretKey = "sk-or-v1-super-secret-test-key-99999"

	// Seed OpenRouter catalog entry + official OpenAI model (missing AA) + DeepInfra channel model
	seed := func(id, sid, pub, basis, oid string) {
		_, _ = a.store.Put("sources", sid, Object{"id": sid, "name": sid, "publisher_id": pub, "enabled": true}, 0)
		_, _ = a.store.Put("models", id, Object{
			"id": id, "official_id": oid, "source_id": sid, "publisher_id": pub, "basis": basis,
		}, 0)
		_, _ = a.store.Put("prices", "p-"+id, Object{
			"id": "p-" + id, "model_id": id, "source_id": sid, "basis": basis, "currency": "USD",
			"components": []Object{
				{"dimension": "input", "amount": "1", "unit_size": "1000000", "unit": "token"},
				{"dimension": "output", "amount": "4", "unit_size": "1000000", "unit": "token"},
			},
		}, 0)
	}
	seed("m-or", "openrouter", "openai", "channel", "openai/gpt-5.4")
	seed("m-oa", "openai", "openai", "official", "gpt-5.4")
	seed("m-di", "deepinfra", "openai", "channel", "openai/gpt-5.4")
	// Also seed a stale/delisted OpenRouter model; telemetry MUST skip it instead of hitting 404.
	_, _ = a.store.Put("models", "m-or-stale", Object{
		"id": "m-or-stale", "official_id": "openai/gpt-4-delisted", "source_id": "openrouter", "publisher_id": "openai", "basis": "channel",
	}, 0)
	_, _ = a.store.Put("prices", "p-m-or-stale", Object{
		"id": "p-m-or-stale", "model_id": "m-or-stale", "source_id": "openrouter", "basis": "channel", "currency": "USD", "stale": true,
		"components": []Object{{"dimension": "input", "amount": "1", "unit_size": "1000000", "unit": "token"}},
	}, 0)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+secretKey {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/models/openai/gpt-5.4/endpoints" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "openai/gpt-5.4",
				"endpoints": []map[string]any{
					{
						"tag":                 "azure",
						"provider_name":       "Azure",
						"status":              0,
						"uptime_last_30m":     99.9,
						"latency_last_30m":    map[string]any{"p50": 950.0, "p90": 1800.0},
						"throughput_last_30m": map[string]any{"p50": 41.0, "p90": 25.0},
					},
					{
						"tag":                 "openai",
						"provider_name":       "OpenAI",
						"status":              0,
						"uptime_last_30m":     100.0,
						"latency_last_30m":    map[string]any{"p50": 744.0, "p90": 1400.0},
						"throughput_last_30m": map[string]any{"p50": 52.5, "p90": 34.0},
					},
				},
			},
		})
	}))
	defer srv.Close()

	res := a.syncOpenRouterTelemetryWithBaseURL(context.Background(), srv.URL, secretKey, 50)
	if str(res, "status") != "ok" || integer(res, "models_updated") != 2 || integer(res, "errors") != 0 || integer(res, "slugs_queried") != 1 {
		t.Fatalf("expected 1 queried, 0 errors, 2 updated (stale OR slug skipped), got %+v", res)
	}

	oa, _ := a.store.Get("models", "m-oa")
	oaPerf := extractPublicModelPerformance(oa.Data)
	if str(oaPerf, "source") != "openrouter" || oaPerf["output_tps"] != 52.5 || oaPerf["first_token_seconds"] != 0.744 {
		t.Fatalf("unexpected openai openrouter fallback perf: %+v", oaPerf)
	}
	di, _ := a.store.Get("models", "m-di")
	if extractPublicModelPerformance(di.Data) != nil {
		t.Fatalf("deepinfra MUST NOT receive openai/azure OpenRouter stats!")
	}

	// Build full site and verify secret NEVER leaks into any generated file
	outDir := filepath.Join(t.TempDir(), "site")
	if _, err := a.BuildGitHubPagesSiteWithReport(outDir, "7.2", Object{"openrouter_telemetry": res}); err != nil {
		t.Fatalf("BuildGitHubPagesSiteWithReport: %v", err)
	}
	if err := ValidateGitHubPagesOutput(outDir, secretKey); err != nil {
		t.Fatalf("ValidateGitHubPagesOutput failed: %v", err)
	}
	modelsBytes, _ := os.ReadFile(filepath.Join(outDir, "api", "v1", "models.json"))
	if strings.Contains(string(modelsBytes), secretKey) {
		t.Fatalf("secret key leaked into models.json")
	}
}
