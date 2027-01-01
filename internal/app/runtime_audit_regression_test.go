package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewAPIExportDeduplicatesSamePublisherCaseAndIncludesQwenMTUni(t *testing.T) {
	a := testApp(t)

	// 1. Same publisher (bytedance-ark) has both stale lowercase old price (6/30 CNY)
	// and fresh Title-Case new price (3/15 CNY): New API export must emit ONLY ONE
	// entry at the fresh 3/15 CNY price.
	oldArkID := hash(Object{"publisher": "bytedance-ark", "official_id": "doubao-seed-evolving"})
	put(t, a, "models", oldArkID, Object{
		"official_id":     "doubao-seed-evolving",
		"publisher_id":    "bytedance-ark",
		"source_id":       "bytedance-ark",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
		"status":          "active",
	})
	put(t, a, "prices", hash(Object{"source": "bytedance-ark", "model": oldArkID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    oldArkID,
		"provider_id": "bytedance-ark",
		"source_id":   "bytedance-ark",
		"currency":    "CNY",
		"basis":       "official",
		"stale":       true,
		"observed_at": "2026-11-14T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "6", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "30", "unit_size": "1000000", "unit": "token"},
		},
	})

	newArkID := hash(Object{"publisher": "bytedance-ark", "official_id": "Doubao-Seed-Evolving"})
	put(t, a, "models", newArkID, Object{
		"official_id":     "Doubao-Seed-Evolving",
		"publisher_id":    "bytedance-ark",
		"source_id":       "bytedance-ark",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
		"status":          "active",
	})
	put(t, a, "prices", hash(Object{"source": "bytedance-ark", "model": newArkID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    newArkID,
		"provider_id": "bytedance-ark",
		"source_id":   "bytedance-ark",
		"currency":    "CNY",
		"basis":       "official",
		"observed_at": "2026-12-26T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "3", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "15", "unit_size": "1000000", "unit": "token"},
		},
	})

	// 2. Cross-publisher distinct-case IDs (zhipu/Embedding-2 vs upstage/embedding-2) must BOTH survive.
	zhipuEmbID := hash(Object{"publisher": "zhipu", "official_id": "Embedding-2"})
	put(t, a, "models", zhipuEmbID, Object{
		"official_id":     "Embedding-2",
		"publisher_id":    "zhipu",
		"source_id":       "zhipu",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
	})
	put(t, a, "prices", hash(Object{"source": "zhipu", "model": zhipuEmbID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    zhipuEmbID,
		"provider_id": "zhipu",
		"source_id":   "zhipu",
		"currency":    "CNY",
		"basis":       "official",
		"components": []Object{
			{"dimension": "input", "amount": "0.5", "unit_size": "1000000", "unit": "token"},
		},
	})

	upstageEmbID := hash(Object{"publisher": "upstage", "official_id": "embedding-2"})
	put(t, a, "models", upstageEmbID, Object{
		"official_id":     "embedding-2",
		"publisher_id":    "upstage",
		"source_id":       "upstage",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
	})
	put(t, a, "prices", hash(Object{"source": "upstage", "model": upstageEmbID, "basis": "official", "currency": "USD"}), Object{
		"model_id":    upstageEmbID,
		"provider_id": "upstage",
		"source_id":   "upstage",
		"currency":    "USD",
		"basis":       "official",
		"components": []Object{
			{"dimension": "input", "amount": "0.02", "unit_size": "1000000", "unit": "token"},
		},
	})

	// 3. Input-only qwen-mt-uni must be exported (with completion_ratio=0) instead of silently skipped.
	qwenMTID := hash(Object{"publisher": "alibaba-qwen", "official_id": "qwen-mt-uni"})
	put(t, a, "models", qwenMTID, Object{
		"official_id":     "qwen-mt-uni",
		"publisher_id":    "alibaba-qwen",
		"source_id":       "alibaba-qwen",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
	})
	put(t, a, "prices", hash(Object{"source": "alibaba-qwen", "model": qwenMTID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    qwenMTID,
		"provider_id": "alibaba-qwen",
		"source_id":   "alibaba-qwen",
		"currency":    "CNY",
		"basis":       "official",
		"components": []Object{
			{"dimension": "input", "amount": "65", "unit_size": "1000000", "unit": "token"},
		},
	})

	opts, err := a.resolveExportOptions("v1", "official", true, "7.2")
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := a.buildNewAPIExportBundle(opts)
	if err != nil {
		t.Fatal(err)
	}

	byName := map[string]newAPIExportEntry{}
	arkMatches := 0
	for _, e := range bundle.Entries {
		byName[e.ModelName] = e
		if strings.EqualFold(e.ModelName, "doubao-seed-evolving") {
			arkMatches++
			// Fresh 3 CNY / 7.2 = 0.416667 USD (NOT stale 6 / 7.2 = 0.833333 USD).
			if got := formatCleanRat(e.InputUSD); got != "0.416667" {
				t.Fatalf("expected fresh InputUSD=0.416667 for doubao-seed-evolving, got %s (%+v)", got, e)
			}
		}
	}
	if arkMatches != 1 {
		t.Fatalf("expected exactly 1 deduped doubao-seed-evolving entry, got %d", arkMatches)
	}
	if _, ok := byName["Embedding-2"]; !ok {
		t.Fatalf("expected zhipu Embedding-2 preserved")
	}
	if _, ok := byName["embedding-2"]; !ok {
		t.Fatalf("expected upstage embedding-2 preserved")
	}
	qmt, ok := byName["qwen-mt-uni"]
	if !ok {
		t.Fatalf("expected input-only qwen-mt-uni exported in New API bundle")
	}
	if formatCleanRat(qmt.CompletionRatio) != "0" {
		t.Fatalf("expected qwen-mt-uni completion_ratio=0, got %s", formatCleanRat(qmt.CompletionRatio))
	}
}

func TestApplyTargetCapabilitiesPrefersPricedDotModelOverUnpricedHyphenStub(t *testing.T) {
	a := testApp(t)
	put(t, a, "sources", "bytedance-ark", Object{
		"name":         "火山方舟",
		"publisher_id": "bytedance-ark",
		"enabled":      true,
	})
	// Unpriced hyphenated stub (like bundled_baseline from model-capabilities.json)
	stubID := hash(Object{"publisher": "bytedance-ark", "official_id": "doubao-seed-2-1-pro"})
	put(t, a, "models", stubID, Object{
		"official_id":     "doubao-seed-2-1-pro",
		"publisher_id":    "bytedance-ark",
		"source_id":       "bytedance-ark",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "bundled_baseline",
	})
	// Priced dot-versioned official model
	pricedID := hash(Object{"publisher": "bytedance-ark", "official_id": "doubao-seed-2.1-pro"})
	put(t, a, "models", pricedID, Object{
		"official_id":     "doubao-seed-2.1-pro",
		"publisher_id":    "bytedance-ark",
		"source_id":       "bytedance-ark",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
	})
	put(t, a, "prices", hash(Object{"source": "bytedance-ark", "model": pricedID, "basis": "official", "currency": "CNY"}), Object{
		"model_id":    pricedID,
		"provider_id": "bytedance-ark",
		"source_id":   "bytedance-ark",
		"currency":    "CNY",
		"basis":       "official",
		"components": []Object{
			{"dimension": "input", "amount": "6", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "30", "unit_size": "1000000", "unit": "token"},
		},
	})

	src, err := a.store.Get("sources", "bytedance-ark")
	if err != nil {
		t.Fatal(err)
	}
	target := Object{"id": "model-specs", "role": "capabilities", "profile": "official"}
	ev := Object{"id": "ev1", "url": "https://ark.volcengine.com/models.json", "checked_at": "2026-12-26T00:00:00Z"}
	gotID, changed, err := a.applyTargetCapabilities(src, target, capabilityRow{
		ID:     "doubao-seed-2-1-pro",
		Fields: Object{"context_window": int64(256000), "max_output_tokens": int64(32000)},
	}, ev)
	if err != nil || !changed || gotID != pricedID {
		t.Fatalf("expected specs to merge into priced dot model %s, got id=%s changed=%v err=%v", pricedID, gotID, changed, err)
	}
	m, _ := a.store.Get("models", pricedID)
	specs := mergePublicModelSpecs(m.Data)
	if integer(specs, "context_window") != 256000 || integer(specs, "max_output_tokens") != 32000 {
		t.Fatalf("expected priced model specs populated, got %+v", specs)
	}
}

func TestParseCapabilityTablePreservesPrimaryTableAndMergeSpecsGuardsBounds(t *testing.T) {
	// 1. Bailian International dual-table page: Table 1 (256k) followed by multimodal Table 2 (32k).
	body := `<html><body>
<table>
  <tr><th>Model ID</th><th>Context</th><th>Function Calling</th></tr>
  <tr><td>qwen3.5-397b-a17b</td><td>256k</td><td>Supported</td></tr>
</table>
<table>
  <tr><th>Model ID</th><th>Context</th><th>Max video duration</th></tr>
  <tr><td>qwen3.5-397b-a17b</td><td>32k</td><td>60s</td></tr>
</table>
</body></html>`
	parser := Object{
		"type":     "table",
		"id_field": "Model ID",
		"fields": Object{
			"context_window":           "Context",
			"function_calling":         "Function Calling",
			"max_video_duration_label": "Max video duration",
		},
		"boolean_fields": []any{"function_calling"},
	}
	rows := parseCapabilityTable(body, parser)
	if len(rows) != 1 {
		t.Fatalf("expected 1 merged capability row, got %d: %+v", len(rows), rows)
	}
	if integer(rows[0].Fields, "context_window") != 256000 {
		t.Fatalf("expected primary table context_window=256000 preserved over secondary 32k, got %#v", rows[0].Fields["context_window"])
	}
	if rows[0].Fields["max_video_duration_label"] != "60s" {
		t.Fatalf("expected secondary table missing field filled, got %#v", rows[0].Fields)
	}

	// 2. Cross-source spec merge guard: service:mistral (128k) + openrouter (256k/204800) + models-dev (256k/8192).
	modelData := Object{
		"capability_profiles": Object{
			"service:mistral": Object{
				"fields": Object{
					"context_window": Object{"value": float64(128000)},
				},
			},
			"openrouter": Object{
				"fields": Object{
					"context_window":    Object{"value": float64(256000)},
					"max_output_tokens": Object{"value": float64(204800)},
				},
			},
			"reference:models-dev": Object{
				"fields": Object{
					"context_window":    Object{"value": float64(256000)},
					"max_output_tokens": Object{"value": float64(8192)},
				},
			},
		},
	}
	merged := mergePublicModelSpecs(modelData)
	if integer(merged, "context_window") != 128000 {
		t.Fatalf("expected context_window=128000, got %+v", merged)
	}
	if integer(merged, "max_output_tokens") != 8192 {
		t.Fatalf("expected incompatible max_output_tokens=204800 rejected and 8192 selected, got %+v", merged)
	}
}

func TestPricingCSVFormatsLargeNumbersWithoutScientificNotation(t *testing.T) {
	csvBytes, err := renderPublicPricingCSV([]Object{
		{
			"publisher":   "openai",
			"source_id":   "openai",
			"id":          "gpt-6.3-astra",
			"released_at": "2026-12-11",
			"legacy":      false,
			"pricing": Object{
				"currency": "USD",
				"input":    "8",
				"output":   "40",
				"usd":      Object{"input": "8", "output": "40"},
			},
			"specs": Object{
				"context_window":    float64(1050000),
				"max_output_tokens": float64(1000000),
				"reasoning":         true,
				"function_calling":  true,
			},
			"performance": Object{
				"output_tps":          float64(49),
				"first_token_seconds": float64(2.19),
				"effort":              "low",
			},
		},
	})
	if err != nil {
		t.Fatalf("renderPublicPricingCSV failed: %v", err)
	}
	text := string(csvBytes)
	if strings.Contains(strings.ToLower(text), "e+0") {
		t.Fatalf("pricing.csv must not emit scientific notation: %s", text)
	}
	if !strings.Contains(text, ",1050000,1000000,") {
		t.Fatalf("expected plain integer token counts in pricing.csv, got: %s", text)
	}
}

func TestCloudflareMiddlewareMatchesLLMMetadataSubpath(t *testing.T) {
	outDir := t.TempDir()
	if err := writeCloudflarePagesFiles(outDir); err != nil {
		t.Fatalf("writeCloudflarePagesFiles failed: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(outDir, "functions", "_middleware.js"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(raw)
	if !strings.Contains(content, `/^\/llm-metadata\/(?:api\/newapi\/)?[a-z0-9_.-]+\.json$/i.test(pathname)`) {
		t.Fatalf("expected _middleware.js to match /llm-metadata/api/newapi/*.json, got:\n%s", content)
	}
	re := regexp.MustCompile(`(?i)^/llm-metadata/(?:api/newapi/)?[a-z0-9_.-]+\.json$`)
	for _, p := range []string{
		"/llm-metadata/api/newapi/ratio_config-v1-base.json",
		"/llm-metadata/ratio_config-v1-base.json",
	} {
		if !re.MatchString(p) {
			t.Fatalf("regex failed to match valid path %q", p)
		}
	}
	if re.MatchString("/llm-metadata/api/user/login") {
		t.Fatalf("regex must not match probe path")
	}
}

func TestScheduledDeprecationTransitionsToLegacyInOpenDataAndNewAPI(t *testing.T) {
	a := testApp(t)

	seedWriter := func(oid, depDate string) {
		mid := hash(Object{"publisher": "writer", "official_id": oid})
		put(t, a, "models", mid, Object{
			"official_id":     oid,
			"publisher_id":    "writer",
			"source_id":       "writer",
			"basis":           "official",
			"identity_status": "verified",
			"origin":          "collector",
			"status":          "active",
			"capability_profiles": Object{
				"official": Object{
					"scope":       "official",
					"provider_id": "writer",
					"fields": Object{
						"deprecation_scheduled_at": Object{"value": depDate, "origin": "official"},
					},
				},
			},
		})
		put(t, a, "prices", hash(Object{"source": "writer", "model": mid, "basis": "official", "currency": "USD"}), Object{
			"model_id":    mid,
			"provider_id": "writer",
			"source_id":   "writer",
			"currency":    "USD",
			"basis":       "official",
			"components": []Object{
				{"dimension": "input", "amount": "2", "unit_size": "1000000", "unit": "token"},
				{"dimension": "output", "amount": "8", "unit_size": "1000000", "unit": "token"},
			},
		})
	}
	seedWriter("palmyra-x5", "2020-01-01") // past deprecation date -> legacy
	seedWriter("palmyra-x6", "2099-01-01") // future date -> still active

	// 1. Check Open Data feed
	outDir := t.TempDir()
	summary, err := a.BuildPublicOpenDataFeed(outDir, "7.2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if summary.ActiveOfficialCount != 1 || summary.LegacyOfficialCount != 1 {
		t.Fatalf("expected 1 active + 1 legacy, got active=%d legacy=%d", summary.ActiveOfficialCount, summary.LegacyOfficialCount)
	}
	activeRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models-active.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(activeRaw), "palmyra-x5") || !strings.Contains(string(activeRaw), "palmyra-x6") {
		t.Fatalf("expected palmyra-x5 excluded from models-active.json and palmyra-x6 kept, got: %s", string(activeRaw))
	}

	// 2. Check New API active-only export
	opts, err := a.resolveExportOptions("v1", "official", false, "7.2")
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := a.buildNewAPIExportBundle(opts)
	if err != nil {
		t.Fatal(err)
	}
	if bundle.TotalModels != 1 || bundle.Entries[0].ModelName != "palmyra-x6" {
		t.Fatalf("expected only palmyra-x6 in active New API bundle, got %+v", bundle.Entries)
	}
}

func TestUpsertCollectedRetainsCompletePriceWhenOutputDrops(t *testing.T) {
	a := testApp(t)
	mid := hash(Object{"publisher": "baidu-qianfan", "official_id": "ERNIE-5.1"})
	pid := hash(Object{"source": "baidu-qianfan", "model": mid, "basis": "official", "currency": "CNY"})
	put(t, a, "models", mid, Object{
		"official_id":     "ERNIE-5.1",
		"publisher_id":    "baidu-qianfan",
		"source_id":       "baidu-qianfan",
		"basis":           "official",
		"identity_status": "verified",
		"origin":          "collector",
	})
	put(t, a, "prices", pid, Object{
		"model_id":    mid,
		"provider_id": "baidu-qianfan",
		"source_id":   "baidu-qianfan",
		"currency":    "CNY",
		"basis":       "official",
		"origin":      "collector",
		"observed_at": "2026-12-16T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "4", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "18", "unit_size": "1000000", "unit": "token"},
		},
	})

	// Simulate partial scrape returning only input without output
	err := a.upsertCollected("prices", pid, Object{
		"model_id":    mid,
		"provider_id": "baidu-qianfan",
		"source_id":   "baidu-qianfan",
		"currency":    "CNY",
		"basis":       "official",
		"origin":      "collector",
		"observed_at": "2026-12-18T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "4", "unit_size": "1000000", "unit": "token"},
		},
	})
	if err != nil {
		t.Fatalf("upsertCollected failed: %v", err)
	}
	got, err := a.store.Get("prices", pid)
	if err != nil {
		t.Fatal(err)
	}
	hasIn, hasOut := priceHasTokenDimensions(got.Data)
	if !hasIn || !hasOut || !boolean(got.Data, "stale") {
		t.Fatalf("expected complete price retained and marked stale, got %+v", got.Data)
	}
}

func TestFetchRetryOnTransient503AndOutageRestoreFromPreviousSnapshot(t *testing.T) {
	// 1. Transient 503 on first attempt, 200 on retry.
	var flakyHits atomic.Int32
	flakySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if flakyHits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"retry-ok-model","pricing":{"prompt":"0.000001","completion":"0.000004"}}]}`))
	}))
	defer flakySrv.Close()

	a := testApp(t)
	put(t, a, "sources", "flaky", Object{
		"name":         "Flaky",
		"publisher_id": "flaky",
		"enabled":      true,
		"pricing":      Object{"urls": []string{flakySrv.URL}},
		"parser": Object{
			"type":       "json_models",
			"items_path": "data",
			"id_field":   "id",
			"prices": Object{
				"input":  Object{"path": "pricing.prompt"},
				"output": Object{"path": "pricing.completion"},
			},
		},
	})
	res, err := a.refreshSource(context.Background(), "retry-job", "flaky")
	if err != nil || integer(res.(Object), "normalized_models") != 1 || flakyHits.Load() != 2 {
		t.Fatalf("expected 1 retry recovery on transient 503, hits=%d res=%+v err=%v", flakyHits.Load(), res, err)
	}

	// 2. Outage fallback from previous published catalog snapshot.
	// Build a Day-1 published catalog containing a newly launched model (coze-2.2-turbo)
	// and a repriced model (doubao-seed-evolving at 3/15 CNY), plus a healthy source with an obsolete model.
	day1 := testApp(t)
	cozeID := hash(Object{"publisher": "bytedance-ark", "official_id": "coze-2.2-turbo"})
	evID := hash(Object{"publisher": "bytedance-ark", "official_id": "doubao-seed-evolving"})
	put(t, day1, "models", cozeID, Object{
		"official_id": "coze-2.2-turbo", "publisher_id": "bytedance-ark", "source_id": "bytedance-ark",
		"basis": "official", "identity_status": "verified", "origin": "collector", "status": "active",
		"last_seen_at": "2026-12-25T23:00:00Z",
	})
	put(t, day1, "prices", hash(Object{"source": "bytedance-ark", "model": cozeID, "basis": "official", "currency": "CNY"}), Object{
		"model_id": cozeID, "provider_id": "bytedance-ark", "source_id": "bytedance-ark",
		"currency": "CNY", "basis": "official", "origin": "collector", "observed_at": "2026-12-25T23:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "3", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "15", "unit_size": "1000000", "unit": "token"},
		},
	})
	put(t, day1, "models", evID, Object{
		"official_id": "doubao-seed-evolving", "publisher_id": "bytedance-ark", "source_id": "bytedance-ark",
		"basis": "official", "identity_status": "verified", "origin": "collector", "status": "active",
		"last_seen_at": "2026-12-25T23:00:00Z",
	})
	put(t, day1, "prices", hash(Object{"source": "bytedance-ark", "model": evID, "basis": "official", "currency": "CNY"}), Object{
		"model_id": evID, "provider_id": "bytedance-ark", "source_id": "bytedance-ark",
		"currency": "CNY", "basis": "official", "origin": "collector", "observed_at": "2026-12-25T23:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "3", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "15", "unit_size": "1000000", "unit": "token"},
		},
	})
	obsoleteID := hash(Object{"publisher": "healthy-pub", "official_id": "removed-junk-model"})
	put(t, day1, "models", obsoleteID, Object{
		"official_id": "removed-junk-model", "publisher_id": "healthy-pub", "source_id": "healthy-pub",
		"basis": "official", "identity_status": "verified", "origin": "collector", "status": "active",
	})
	put(t, day1, "prices", hash(Object{"source": "healthy-pub", "model": obsoleteID, "basis": "official", "currency": "USD"}), Object{
		"model_id": obsoleteID, "provider_id": "healthy-pub", "source_id": "healthy-pub",
		"currency": "USD", "basis": "official", "origin": "collector", "observed_at": "2026-12-25T23:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "1", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "2", "unit_size": "1000000", "unit": "token"},
		},
	})

	prevPath := filepath.Join(t.TempDir(), "prev-catalog.json")
	if _, err := day1.ExportMaintainerCatalog(prevPath); err != nil {
		t.Fatal(err)
	}

	// Day-2 builder starts from older static baseline (doubao-seed-evolving at 6/30 CNY, no coze-2.2-turbo).
	downSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer downSrv.Close()
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"fresh-good-model","pricing":{"prompt":"0.000001","completion":"0.000003"}}]}`))
	}))
	defer okSrv.Close()

	day2 := testApp(t)
	day2.fxProviders = nil // avoid live FX calls
	put(t, day2, "sources", "bytedance-ark", Object{
		"name":         "火山方舟",
		"publisher_id": "bytedance-ark",
		"enabled":      true,
		"pricing":      Object{"urls": []string{downSrv.URL}},
	})
	put(t, day2, "sources", "healthy-pub", Object{
		"name":         "Healthy",
		"publisher_id": "healthy-pub",
		"enabled":      true,
		"pricing":      Object{"urls": []string{okSrv.URL}},
		"parser": Object{
			"type":       "json_models",
			"items_path": "data",
			"id_field":   "id",
			"prices": Object{
				"input":  Object{"path": "pricing.prompt"},
				"output": Object{"path": "pricing.completion"},
			},
		},
	})
	// Older static baseline price (6/30 CNY)
	put(t, day2, "models", evID, Object{
		"official_id": "doubao-seed-evolving", "publisher_id": "bytedance-ark", "source_id": "bytedance-ark",
		"basis": "official", "identity_status": "verified", "origin": "collector", "status": "active",
	})
	put(t, day2, "prices", hash(Object{"source": "bytedance-ark", "model": evID, "basis": "official", "currency": "CNY"}), Object{
		"model_id": evID, "provider_id": "bytedance-ark", "source_id": "bytedance-ark",
		"currency": "CNY", "basis": "official", "origin": "collector", "observed_at": "2026-11-14T00:00:00Z",
		"components": []Object{
			{"dimension": "input", "amount": "6", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "30", "unit_size": "1000000", "unit": "token"},
		},
	})

	if err := day2.LoadPreviousCatalogSnapshot(prevPath); err != nil {
		t.Fatal(err)
	}
	report := day2.RefreshPublicSources(context.Background())

	// 1. Failed bytedance-ark must restore coze-2.2-turbo and fresher 3/15 CNY price for doubao-seed-evolving (marked stale).
	if _, err := day2.store.Get("models", cozeID); err != nil {
		t.Fatalf("expected coze-2.2-turbo restored from prev-catalog on outage: %v", err)
	}
	evPrice, err := day2.store.Get("prices", hash(Object{"source": "bytedance-ark", "model": evID, "basis": "official", "currency": "CNY"}))
	if err != nil {
		t.Fatal(err)
	}
	if !boolean(evPrice.Data, "stale") {
		t.Fatalf("expected restored outage price marked stale: %+v", evPrice.Data)
	}
	rawComps, _ := json.Marshal(evPrice.Data["components"])
	if !strings.Contains(string(rawComps), `"amount":"3"`) {
		t.Fatalf("expected fresher 3 CNY price restored over stale 6 CNY baseline, got %s", string(rawComps))
	}
	if len(stringsFromField(report, "restored_from_previous")) == 0 {
		t.Fatalf("expected restored_from_previous recorded in refresh report: %+v", report)
	}

	// 2. Healthy source that succeeded today must NOT pull obsolete removed-junk-model from prev-catalog.
	if _, err := day2.store.Get("models", obsoleteID); err != ErrNotFound {
		t.Fatalf("healthy source must not restore obsolete model from prev-catalog, err=%v", err)
	}
}

func TestArtificialAnalysisCompoundEffortSuffixAndAnswerLatencyTieBreak(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	seed := func(src, pub, oid, dn string) string {
		mid := hash(Object{"publisher": pub, "official_id": oid})
		put(t, a, "models", mid, Object{
			"official_id": oid, "publisher_id": pub, "source_id": src,
			"display_name": dn, "basis": "official", "identity_status": "verified",
			"origin": "collector", "status": "active",
		})
		return mid
	}
	sonnetID := seed("anthropic", "anthropic", "claude-sonnet-4-6", "Claude Sonnet 4.6")
	minimaxID := seed("minimax-cn", "minimax-cn", "MiniMax-M4", "MiniMax M4")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"pagination": {"page": 1, "page_size": 50, "total_pages": 1, "has_more": false},
			"data": [
				{"slug": "claude-sonnet-4-6", "name": "Claude Sonnet 4.6 (Non-reasoning)", "model_creator": {"name": "Anthropic"}, "performance_v3": {"mean_output_tokens_per_second": 56, "mean_time_to_first_token_seconds": 1.24, "mean_time_to_first_answer_token_seconds": 1.24}},
				{"slug": "claude-sonnet-4-6-non-reasoning-low-effort", "name": "Claude Sonnet 4.6 (Non-reasoning, Low effort)", "model_creator": {"name": "Anthropic"}, "performance_v3": {"mean_output_tokens_per_second": 58, "mean_time_to_first_token_seconds": 1.15, "mean_time_to_first_answer_token_seconds": 1.15}},
				{"slug": "claude-sonnet-4-6-adaptive", "name": "Claude Sonnet 4.6 (Max)", "model_creator": {"name": "Anthropic"}, "performance_v3": {"mean_output_tokens_per_second": 62, "mean_time_to_first_token_seconds": 109.53, "mean_time_to_first_answer_token_seconds": 109.53}},
				{"slug": "minimax-m4-medium", "name": "MiniMax M4 (Medium)", "model_creator": {"name": "MiniMax"}, "performance_v3": {"mean_output_tokens_per_second": 84, "mean_time_to_first_token_seconds": 1.17, "mean_time_to_first_answer_token_seconds": 54.79}},
				{"slug": "minimax-m4", "name": "MiniMax M4 (Max)", "model_creator": {"name": "MiniMax"}, "performance_v3": {"mean_output_tokens_per_second": 86, "mean_time_to_first_token_seconds": 1.17, "mean_time_to_first_answer_token_seconds": 130.97}}
			]
		}`))
	}))
	defer srv.Close()

	if _, err := a.saveArtificialAnalysisConfig(Object{"url": srv.URL, "api_key": "test-key"}); err != nil {
		t.Fatal(err)
	}
	res, err := a.SyncArtificialAnalysisGlobal(context.Background())
	if err != nil {
		t.Fatalf("SyncArtificialAnalysisGlobal failed: %v", err)
	}
	if got := integer(res, "unmatched_tracked_count"); got != 0 {
		t.Fatalf("expected 0 unmatched tracked records, got %d (%+v)", got, res["unmatched_tracked_sample"])
	}

	sonnet, _ := a.store.Get("models", sonnetID)
	sPerf := extractPublicModelPerformance(sonnet.Data)
	efforts, _ := sPerf["efforts"].([]any)
	if len(efforts) != 3 {
		t.Fatalf("expected 3 effort tiers for claude-sonnet-4-6 (non_reasoning, low, max), got %#v", sPerf["efforts"])
	}
	if got := str(sPerf, "effort"); got != "low" {
		t.Fatalf("expected lowest-TTFT effort=low (1.15s) for claude-sonnet-4-6, got %q", got)
	}

	mm, _ := a.store.Get("models", minimaxID)
	mmPerf := extractPublicModelPerformance(mm.Data)
	if got := str(mmPerf, "effort"); got != "medium" {
		t.Fatalf("expected MiniMax-M4 tie on TTFT=1.17s to prefer lower answer latency medium (54.79s) over max (130.97s), got %q (%+v)", got, mmPerf)
	}
}

func TestGrok5CapabilityRegexSeedAndMultiDaySnapshotCarryover(t *testing.T) {
	// 1. Verify bundled xai/model-specs id_pattern matches multi-parenthetical rows like "grok-5-beta (Beta) (< 256k prompt tokens)".
	rawRecipes, err := os.ReadFile(filepath.Join("..", "..", "data", "source-recipes.json"))
	if err != nil {
		t.Fatalf("read source-recipes.json: %v", err)
	}
	var recipesDoc struct {
		Sources []Object `json:"sources"`
	}
	if err := json.Unmarshal(rawRecipes, &recipesDoc); err != nil {
		t.Fatalf("unmarshal source-recipes.json: %v", err)
	}
	var xaiSpecParser Object
	for _, s := range recipesDoc.Sources {
		if str(s, "id") != "xai" {
			continue
		}
		for _, rawT := range array(s, "targets") {
			if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" {
				xaiSpecParser = object(Object(tObj), "parser")
			}
		}
	}
	if len(xaiSpecParser) == 0 {
		t.Fatalf("xai/model-specs parser not found in source-recipes.json")
	}
	rows := parseCapabilityTable(`| Model | Context | Input / 1M tokens |
| --- | --- | --- |
| grok-5-beta (Beta) (< 256k prompt tokens) | 576k | $1.00 (list price $2.00) |
| grok-5-beta (Beta) (≥ 256k prompt tokens) | 576k | $2.00 (list price $4.00) |
| grok-4.7 (< 200k prompt tokens) | 500k | $2.00 |`, xaiSpecParser)
	gotCtx := map[string]int64{}
	for _, r := range rows {
		gotCtx[r.ID] = integer(r.Fields, "context_window")
	}
	if gotCtx["grok-5-beta"] != 576000 || gotCtx["grok-4.7"] != 500000 {
		t.Fatalf("expected grok-5-beta=576000 and grok-4.7=500000, got %+v", gotCtx)
	}

	// 2. Verify bundled model-capabilities.json seeds grok-5-beta released_at=2026-12-31 & official specs.
	a, err := New(Config{
		DataDir: t.TempDir(),
		Sources: filepath.Join("..", "..", "data", "source-recipes.json"),
	})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	t.Cleanup(a.Close)

	g5ID := hash(Object{"publisher": "xai", "official_id": "grok-5-beta"})
	g5Model, err := a.store.Get("models", g5ID)
	if err != nil {
		t.Fatalf("expected grok-5-beta seeded from model-capabilities.json: %v", err)
	}
	if got := str(g5Model.Data, "released_at"); got != "2026-12-31" {
		t.Fatalf("expected grok-5-beta released_at=2026-12-31, got %q", got)
	}
	specs := mergePublicModelSpecs(g5Model.Data)
	if integer(specs, "context_window") != 576000 || !boolean(specs, "reasoning") {
		t.Fatalf("expected grok-5-beta specs context_window=576000 & reasoning=true, got %+v", specs)
	}

	// 3. Verify restoreSourceFromPreviousSnapshot carries forward outage-restored stale prices across multi-day outages
	//    while still skipping retired/unconfirmed stale models.
	dayApp := testApp(t)
	keepModelID := hash(Object{"publisher": "deepgram", "official_id": "nova-3"})
	keepPriceID := hash(Object{"source": "deepgram", "model": keepModelID, "basis": "official", "currency": "USD"})
	retiredModelID := hash(Object{"publisher": "deepgram", "official_id": "nova-1-retired"})
	retiredPriceID := hash(Object{"source": "deepgram", "model": retiredModelID, "basis": "official", "currency": "USD"})

	// Older baseline in main (2026-12-20)
	put(t, dayApp, "models", keepModelID, Object{
		"official_id": "nova-3", "publisher_id": "deepgram", "source_id": "deepgram",
		"basis": "official", "identity_status": "verified", "origin": "collector", "model_type": "asr",
	})
	put(t, dayApp, "prices", keepPriceID, Object{
		"model_id": keepModelID, "provider_id": "deepgram", "source_id": "deepgram",
		"currency": "USD", "basis": "official", "origin": "collector", "observed_at": "2026-12-20T00:00:00Z",
		"components": []Object{{"dimension": "input", "amount": "0.0050", "unit_size": "1", "unit": "minute"}},
	})

	// Previous day snapshot was ALREADY an outage carryover (stale=true, stale_reason=prevSnapshotCarryoverReason, observed_at=2026-12-30)
	// alongside a retired stale price (stale_reason="尚未在最近一次价格源抓取中确认").
	dayApp.prevSnapshot = []Resource{
		{Kind: "models", ID: keepModelID, Data: Object{
			"official_id": "nova-3", "publisher_id": "deepgram", "source_id": "deepgram",
			"basis": "official", "identity_status": "verified", "origin": "collector", "model_type": "asr",
		}},
		{Kind: "prices", ID: keepPriceID, Data: Object{
			"model_id": keepModelID, "provider_id": "deepgram", "source_id": "deepgram",
			"currency": "USD", "basis": "official", "origin": "collector",
			"stale": true, "stale_reason": prevSnapshotCarryoverReason,
			"observed_at": "2026-12-30T03:46:22Z",
			"components":  []Object{{"dimension": "input", "amount": "0.0043", "unit_size": "1", "unit": "minute"}},
		}},
		{Kind: "models", ID: retiredModelID, Data: Object{
			"official_id": "nova-1-retired", "publisher_id": "deepgram", "source_id": "deepgram",
			"basis": "official", "identity_status": "verified", "origin": "collector", "model_type": "asr",
		}},
		{Kind: "prices", ID: retiredPriceID, Data: Object{
			"model_id": retiredModelID, "provider_id": "deepgram", "source_id": "deepgram",
			"currency": "USD", "basis": "official", "origin": "collector",
			"stale": true, "stale_reason": "尚未在最近一次价格源抓取中确认",
			"observed_at": "2026-12-30T03:46:22Z",
			"components":  []Object{{"dimension": "input", "amount": "0.009", "unit_size": "1", "unit": "minute"}},
		}},
	}

	restored := dayApp.restoreSourceFromPreviousSnapshot("deepgram")
	if restored != 1 {
		t.Fatalf("expected 1 carried-forward outage price restored on Day 2+, got %d", restored)
	}
	gotPrice, err := dayApp.store.Get("prices", keepPriceID)
	if err != nil {
		t.Fatalf("get restored price: %v", err)
	}
	if !boolean(gotPrice.Data, "stale") || str(gotPrice.Data, "observed_at") != "2026-12-30T03:46:22Z" {
		t.Fatalf("expected fresher carried-forward price preserved with stale=true, got %+v", gotPrice.Data)
	}
	if _, err := dayApp.store.Get("models", retiredModelID); err != ErrNotFound {
		t.Fatalf("retired stale model must not be resurrected by outage carryover, err=%v", err)
	}
}
