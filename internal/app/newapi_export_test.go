package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitHubPagesStaticBuildAndMaintainerCatalog(t *testing.T) {
	a := testApp(t)

	// Put a local instance with secrets and offerings to verify zero leakage into catalog or GitHub Pages
	wInst := request(t, a, "POST", "/api/v1/instances", Object{
		"id":              "inst1",
		"base_url":        "http://127.0.0.1:9999",
		"admin_token":     "super-secret-admin-999",
		"inference_token": "sk-super-secret-infer-999",
	}, "")
	if wInst.Code != 201 {
		t.Fatalf("create instance failed: %d %s", wInst.Code, wInst.Body.String())
	}
	put(t, a, "offerings", "local-offer-1", Object{"instance_id": "inst1", "upstream_model": "private-upstream-model"})

	// 1. Official USD model with cache_read + cache_write (must beat competing channel price)
	put(t, a, "models", "m-claude", Object{
		"official_id":  "claude-sonnet-4-6",
		"display_name": "Claude Sonnet 4.6",
		"publisher_id": "anthropic",
		"source_id":    "anthropic",
	})
	put(t, a, "prices", "p-claude-official", Object{
		"model_id":    "m-claude",
		"provider_id": "anthropic",
		"source_id":   "anthropic",
		"currency":    "USD",
		"basis":       "official",
		"components": []any{
			map[string]any{"dimension": "input", "amount": "3", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "15", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "cache_read", "amount": "0.3", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "cache_write", "amount": "3.75", "unit_size": "1000000", "unit": "token"},
		},
	})
	put(t, a, "prices", "p-claude-channel", Object{
		"model_id":    "m-claude",
		"provider_id": "openrouter",
		"source_id":   "openrouter",
		"currency":    "USD",
		"basis":       "channel",
		"components": []any{
			map[string]any{"dimension": "input", "amount": "99", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "199", "unit_size": "1000000", "unit": "token"},
		},
	})

	// 2. Channel-only model WITHOUT cache dimensions (must NOT emit cr / cc / cache_ratio / create_cache_ratio = 0)
	put(t, a, "models", "m-llama", Object{
		"official_id":  "meta-llama/Llama-3.3-70B-Instruct",
		"publisher_id": "meta",
		"source_id":    "together-ai",
	})
	put(t, a, "prices", "p-llama", Object{
		"model_id":    "m-llama",
		"provider_id": "together-ai",
		"source_id":   "together-ai",
		"currency":    "USD",
		"basis":       "channel",
		"components": []any{
			map[string]any{"dimension": "input", "amount": "0.88", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "0.88", "unit_size": "1000000", "unit": "token"},
		},
	})

	// 3. CNY Off-peak scheduled model + Legacy flag
	put(t, a, "models", "m-ds-offpeak", Object{
		"official_id":  "deepseek-v4-pro",
		"publisher_id": "deepseek",
		"source_id":    "deepseek",
		"legacy":       true,
	})
	put(t, a, "prices", "p-ds-offpeak", Object{
		"model_id":    "m-ds-offpeak",
		"provider_id": "deepseek",
		"source_id":   "deepseek",
		"currency":    "CNY",
		"basis":       "official",
		"legacy":      true,
		"components": []any{
			map[string]any{"dimension": "input", "amount": "7.2", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "input_offpeak", "amount": "3.6", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "21.6", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output_offpeak", "amount": "10.8", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "cache_read", "amount": "0.72", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "cache_read_offpeak", "amount": "0.36", "unit_size": "1000000", "unit": "token"},
		},
		"schedule": Object{
			"timezone":      "Asia/Shanghai",
			"peak_day_mode": "workdays",
			"peak_windows":  []any{map[string]any{"start": "09:00", "end": "12:00"}, map[string]any{"start": "14:00", "end": "18:00"}},
		},
	})

	// 4. Embedding model (input-only -> c * 0) vs Incomplete chat model (input-only -> skipped per 未知不是零)
	put(t, a, "models", "m-embed", Object{"official_id": "text-embedding-3-small", "publisher_id": "openai"})
	put(t, a, "prices", "p-embed", Object{
		"model_id": "m-embed", "provider_id": "openai", "source_id": "openai", "currency": "USD", "basis": "official",
		"components": []any{map[string]any{"dimension": "input", "amount": "0.02", "unit_size": "1000000", "unit": "token"}},
	})
	put(t, a, "models", "m-incomplete", Object{"official_id": "incomplete-chat-model", "publisher_id": "openai"})
	put(t, a, "prices", "p-incomplete", Object{
		"model_id": "m-incomplete", "provider_id": "openai", "source_id": "openai", "currency": "USD", "basis": "official",
		"components": []any{map[string]any{"dimension": "input", "amount": "1.5", "unit_size": "1000000", "unit": "token"}},
	})

	// 5. Base-tier source_scope note (Qwen) is included, whereas context_min > 0 surcharge tier is excluded
	put(t, a, "models", "m-qwen", Object{"official_id": "qwen-plus", "publisher_id": "alibaba-qwen"})
	put(t, a, "prices", "p-qwen-base", Object{
		"model_id": "m-qwen", "provider_id": "alibaba-qwen", "source_id": "alibaba-qwen", "currency": "CNY", "basis": "official",
		"conditions": Object{"source_scope": "首个地区/上下文档位"},
		"components": []any{
			map[string]any{"dimension": "input", "amount": "0.8", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "2.0", "unit_size": "1000000", "unit": "token"},
		},
	})
	put(t, a, "prices", "p-qwen-highctx", Object{
		"model_id": "m-qwen", "provider_id": "alibaba-qwen", "source_id": "alibaba-qwen", "currency": "CNY", "basis": "official",
		"conditions": Object{"context_min": 128000},
		"components": []any{
			map[string]any{"dimension": "input", "amount": "2.4", "unit_size": "1000000", "unit": "token"},
			map[string]any{"dimension": "output", "amount": "6.0", "unit_size": "1000000", "unit": "token"},
		},
	})

	// Export maintainer catalog -> load into a brand-new offline App -> build GitHub Pages site
	catFile := filepath.Join(t.TempDir(), "catalog.json")
	if _, err := a.ExportMaintainerCatalog(catFile); err != nil {
		t.Fatalf("ExportMaintainerCatalog failed: %v", err)
	}
	catRaw, err := os.ReadFile(catFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(catRaw), "super-secret") || strings.Contains(string(catRaw), "private-upstream-model") {
		t.Fatal("secret or local offering leaked into maintainer catalog.json")
	}

	bApp := testApp(t)
	if err := bApp.LoadMaintainerCatalog(catFile); err != nil {
		t.Fatalf("LoadMaintainerCatalog failed: %v", err)
	}

	outDir := filepath.Join(t.TempDir(), "gh-pages-dist")
	manifest, err := bApp.BuildGitHubPagesSite(outDir, "7.20")
	if err != nil {
		t.Fatalf("BuildGitHubPagesSite failed: %v", err)
	}
	counts := object(manifest, "counts")
	if integer(counts, "total_models") != 4 || integer(counts, "channel_count") != 0 {
		t.Fatalf("expected 4 official-only exported models (channel_count=0), got %v", counts)
	}

	readJSON := func(rel string) Object {
		b, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("missing generated file %s: %v", rel, err)
		}
		if strings.Contains(string(b), "super-secret") {
			t.Fatalf("secret leaked in %s", rel)
		}
		var doc Object
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("invalid JSON in %s: %v", rel, err)
		}
		return doc
	}

	// Verify .nojekyll and index.html
	if _, err := os.Stat(filepath.Join(outDir, ".nojekyll")); err != nil {
		t.Fatalf("missing .nojekyll: %v", err)
	}
	indexRaw, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil || !strings.Contains(string(indexRaw), "ratio_config-v1-base.json") {
		t.Fatalf("invalid index.html: %v", err)
	}

	// Verify all New API sync files ONLY contain official models/prices (excluding channel/aggregator models)
	for _, rel := range []string{
		"api/newapi/ratio_config-v1-base.json",
		"llm-metadata/api/newapi/ratio_config-v1-base.json",
		"api/newapi/ratio_config-v1-official.json",
		"api/ratio_config",
		"api/ratio_config.json",
	} {
		v1 := readJSON(rel)
		exprs := object(object(v1, "data"), "billing_expr")
		if got := str(exprs, "claude-sonnet-4-6"); got != `tier("standard", p * 3 + c * 15 + cr * 0.3 + cc * 3.75)` {
			t.Fatalf("%s: unexpected claude expr: %s", rel, got)
		}
		if _, hasLlama := exprs["meta-llama/Llama-3.3-70B-Instruct"]; hasLlama {
			t.Fatalf("%s: channel/aggregator model must NOT be exported in New API sync file", rel)
		}
		wantDSExpr := `weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && ((hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12) || (hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18)) ? tier("peak", p * 1 + c * 3 + cr * 0.1) : tier("off_peak", p * 0.5 + c * 1.5 + cr * 0.05)`
		if got := str(exprs, "deepseek-v4-pro"); got != wantDSExpr {
			t.Fatalf("%s: unexpected deepseek expr: %s", rel, got)
		}
		if got := str(exprs, "text-embedding-3-small"); got != `tier("standard", p * 0.02 + c * 0)` {
			t.Fatalf("%s: unexpected embedding expr: %s", rel, got)
		}
		if _, hasIncomplete := exprs["incomplete-chat-model"]; hasIncomplete {
			t.Fatalf("%s: incomplete generative model must not be exported", rel)
		}
		if _, hasQwen := exprs["qwen-plus"]; !hasQwen {
			t.Fatalf("%s: base-tier qwen-plus must be exported", rel)
		}
	}

	v1Act := readJSON("api/newapi/ratio_config-v1-active.json")
	if _, hasLegacy := object(object(v1Act, "data"), "billing_expr")["deepseek-v4-pro"]; hasLegacy {
		t.Fatal("legacy model must not appear in active-only variant")
	}

	// Verify classic ratio variant omits unknown cache dimensions and excludes channel/aggregator models
	classic := readJSON("api/newapi/ratio_config-ratio.json")
	rData := object(classic, "data")
	if _, hasLlama := object(rData, "model_ratio")["meta-llama/Llama-3.3-70B-Instruct"]; hasLlama {
		t.Fatal("channel/aggregator model must not appear in classic ratio variant")
	}
	if _, hasQwenCache := object(rData, "cache_ratio")["qwen-plus"]; hasQwenCache {
		t.Fatal("unknown cache_read must not be exported as 0 in cache_ratio")
	}
	if _, hasQwenCreate := object(rData, "create_cache_ratio")["qwen-plus"]; hasQwenCreate {
		t.Fatal("unknown cache_write must not be exported as 0 in create_cache_ratio")
	}

	// Verify /api/pricing & /api/pricing.json contain only official models
	for _, rel := range []string{"api/pricing", "api/pricing.json", "api/newapi/pricing.json"} {
		pDoc := readJSON(rel)
		items := array(pDoc, "data")
		if len(items) != 4 {
			t.Fatalf("%s: expected 4 official items, got %d", rel, len(items))
		}
		for _, item := range items {
			if m, ok := item.(map[string]any); ok && str(Object(m), "model_name") == "meta-llama/Llama-3.3-70B-Instruct" {
				t.Fatalf("%s: channel model leaked into pricing endpoint", rel)
			}
		}
	}
}
