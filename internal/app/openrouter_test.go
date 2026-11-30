package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"new-api-pricemap/internal/collectors/providers"
)

func TestOpenRouterRefreshCleanCatalogAndSchedule(t *testing.T) {
	a := testApp(t)
	payload := `{
		"data": [
			{"id": "openrouter/auto", "name": "Auto", "pricing": {"prompt": "-1", "completion": "-1"}},
			{"id": "openrouter/fusion", "name": "Fusion", "pricing": {"prompt": "-1", "completion": "-1"}},
			{"id": "~openai/gpt-astra-latest", "name": "Floating", "pricing": {"prompt": "0.000002", "completion": "0.00001"}},
			{"id": "openai/gpt-5.4:batch", "name": "OpenAI: GPT-5.4 (batch)", "pricing": {"prompt": "0.00000125", "completion": "0.0000075"}},
			{"id": "google/gemma-4:free", "name": "Google: Gemma 4 (free)", "pricing": {"prompt": "0", "completion": "0"}},
			{
				"id": "anthropic/claude-sonnet-4.5",
				"canonical_slug": "anthropic/claude-4.5-sonnet-20250929",
				"name": "Anthropic: Claude Sonnet 4.5",
				"created": 1759190400,
				"pricing": {
					"prompt": "0.000003",
					"completion": "0.000015",
					"input_cache_read": "0.0000003",
					"input_cache_write": "0.00000375",
					"input_cache_write_1h": "0.000006",
					"overrides": [{"min_prompt_tokens": 200000, "prompt": "0.000006", "completion": "0.0000225", "input_cache_read": "0.0000006", "input_cache_write": "0.0000075"}]
				}
			},
			{
				"id": "deepseek/deepseek-v4.1-flash-1017",
				"canonical_slug": "deepseek/deepseek-v4.1-flash-20261017",
				"name": "DeepSeek: V4.1 Flash",
				"created": 1792108800,
				"pricing": {
					"prompt": "0.0000003",
					"completion": "0.0000012",
					"input_cache_read": "0.000000006",
					"overrides": [
						{"utc_days": ["saturday", "sunday"], "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 0, "utc_end": 100, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 100, "utc_end": 400, "prompt": "0.0000003", "completion": "0.0000012", "input_cache_read": "0.000000006"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 400, "utc_end": 600, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 600, "utc_end": 1000, "prompt": "0.0000003", "completion": "0.0000012", "input_cache_read": "0.000000006"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 1000, "utc_end": 0, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"}
					]
				}
			}
		]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(payload))
	}))
	defer server.Close()

	put(t, a, "sources", "openrouter", Object{
		"name":         "OpenRouter",
		"publisher_id": "openrouter",
		"enabled":      true,
		"pricing":      Object{"urls": []string{server.URL}},
	})

	res, err := a.refreshSource(context.Background(), "job-or", "openrouter")
	if err != nil {
		t.Fatalf("refreshSource failed: %v", err)
	}
	resObj := res.(Object)
	if int(integer(resObj, "normalized_models")) != 2 {
		t.Fatalf("expected 2 normalized models, got %+v", resObj)
	}

	models, err := a.store.List("models")
	if err != nil || len(models) != 2 {
		t.Fatalf("expected 2 models, got %d (%v)", len(models), err)
	}
	prices, err := a.store.List("prices")
	if err != nil || len(prices) != 2 {
		t.Fatalf("expected 2 prices, got %d (%v)", len(prices), err)
	}

	modelByOID := map[string]Resource{}
	for _, m := range models {
		modelByOID[str(m.Data, "official_id")] = m
	}
	priceByModelID := map[string]Resource{}
	for _, p := range prices {
		if err := validatePrice(p.Data); err != nil {
			t.Fatalf("validatePrice failed for %s: %v", p.ID, err)
		}
		if str(p.Data, "basis") != "channel" {
			t.Fatalf("expected channel basis on OpenRouter price, got %q", str(p.Data, "basis"))
		}
		priceByModelID[str(p.Data, "model_id")] = p
	}

	claudeModel := modelByOID["anthropic/claude-sonnet-4.5"]
	if str(claudeModel.Data, "publisher_id") != "anthropic" || str(claudeModel.Data, "released_at") != "2025-09-29" {
		t.Fatalf("unexpected claude model metadata: %+v", claudeModel.Data)
	}
	claudePrice := priceByModelID[claudeModel.ID]
	compiled, err := a.compilePrice(Object{"price_id": claudePrice.ID, "model": "claude-sonnet-4.5"})
	if err != nil {
		t.Fatalf("compilePrice failed for standard OpenRouter model: %v", err)
	}
	vals := object(compiled.(Object), "values")
	if str(vals, "ModelRatio") != "1.5" || str(vals, "CompletionRatio") != "5" || str(vals, "CacheRatio") != "0.1" || str(vals, "CreateCacheRatio") != "1.25" {
		t.Fatalf("unexpected compiled ratios: %+v", vals)
	}
	ext := object(claudePrice.Data, "extended_pricing")
	if len(ext) == 0 {
		t.Fatalf("expected extended_pricing to be persisted on OpenRouter price, got %+v", claudePrice.Data)
	}
	cw1h := object(ext, "cache_write_1h")
	if str(cw1h, "amount") != "6" || str(cw1h, "unit_size") != "1000000" {
		t.Fatalf("unexpected cache_write_1h in extended_pricing: %+v", cw1h)
	}
	tiers := array(ext, "context_tiers")
	if len(tiers) != 1 {
		t.Fatalf("expected 1 context_tier in extended_pricing, got %+v", tiers)
	}
	tier0 := Object(tiers[0].(map[string]any))
	if int(integer(tier0, "min_prompt_tokens")) != 200000 {
		t.Fatalf("unexpected tier0 min_prompt_tokens: %+v", tier0)
	}

	dsModel := modelByOID["deepseek/deepseek-v4.1-flash-1017"]
	dsPrice := priceByModelID[dsModel.ID]
	cond := inferPeakScheduleCondition(dsPrice.Data, "openrouter")
	wantCond := `weekday("UTC") >= 1 && weekday("UTC") <= 5 && ((hour("UTC") >= 1 && hour("UTC") < 4) || (hour("UTC") >= 6 && hour("UTC") < 10))`
	if cond != wantCond {
		t.Fatalf("unexpected peak condition:\nwant: %s\ngot:  %s", wantCond, cond)
	}
}

func TestResolveNamespacedVendorSlugCoversOpenRouterOfficialPublishers(t *testing.T) {
	cases := []struct {
		raw     string
		wantPub string
		wantID  string
	}{
		{"amazon/nova-pro-v1", "amazon-nova", "nova-pro-v1"},
		{"perplexity/sonar-pro", "perplexity", "sonar-pro"},
		{"meta/muse-wonder-1.0", "meta", "muse-wonder-1.0"},
		{"meta-llama/llama-4-scout", "meta", "llama-4-scout"},
		{"writer/palmyra-x5", "writer", "palmyra-x5"},
		{"inception/mercury-coder", "inception", "mercury-coder"},
	}
	for _, tc := range cases {
		pub, bare, ok := resolveNamespacedVendorSlug(tc.raw)
		if !ok || pub != tc.wantPub || bare != tc.wantID {
			t.Fatalf("resolveNamespacedVendorSlug(%q) = (%q, %q, %v), want (%q, %q, true)", tc.raw, pub, bare, ok, tc.wantPub, tc.wantID)
		}
	}
}

func TestLiveOpenRouterCollectorCleanOutput(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_LIVE_SOURCES=1 to verify live OpenRouter parsing")
	}
	resp, err := http.Get("https://openrouter.ai/api/v1/models")
	if err != nil {
		t.Fatalf("GET openrouter failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("unexpected status %d", resp.StatusCode)
	}
	var buf strings.Builder
	b := make([]byte, 32*1024)
	for {
		n, rerr := resp.Body.Read(b)
		if n > 0 {
			buf.Write(b[:n])
		}
		if rerr != nil {
			break
		}
	}
	p := &providers.OpenRouterProvider{}
	models, err := p.Parse(buf.String(), "https://openrouter.ai/api/v1/models")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(models) < 200 {
		t.Fatalf("expected >= 200 clean OpenRouter models, got %d", len(models))
	}
	timed := 0
	for _, m := range models {
		if strings.Contains(m.OfficialID, ":") || strings.HasPrefix(m.OfficialID, "~") || strings.HasPrefix(strings.ToLower(m.OfficialID), "openrouter/") {
			t.Fatalf("noisy model leaked into output: %s", m.OfficialID)
		}
		for _, c := range m.Components {
			if c.UnitSize != "1000000" {
				t.Fatalf("expected UnitSize 1000000 on %s/%s, got %q", m.OfficialID, c.Dimension, c.UnitSize)
			}
			if _, err := decimal(c.Amount); err != nil {
				t.Fatalf("invalid decimal amount on %s/%s: %q (%v)", m.OfficialID, c.Dimension, c.Amount, err)
			}
		}
		if len(m.Schedule) > 0 {
			timed++
		}
	}
	t.Logf("live OpenRouter parsed cleanly: %d models (%d with UTC time-of-day schedules)", len(models), timed)
}
