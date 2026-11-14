package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalPricesSeedAndCollectorPromotion(t *testing.T) {
	recipesPath := filepath.Join("..", "..", "data", "source-recipes.json")
	a, err := New(Config{
		DataDir: t.TempDir(),
		Origins: "http://localhost:5173",
		Sources: recipesPath,
	})
	if err != nil {
		t.Fatalf("New with real source-recipes + historical-prices failed: %v", err)
	}
	t.Cleanup(a.Close)

	sources, err := a.store.List("sources")
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 37 {
		t.Fatalf("expected 37 sources, got %d", len(sources))
	}

	models, err := a.store.List("models")
	if err != nil {
		t.Fatal(err)
	}
	prices, err := a.store.List("prices")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) < 200 || len(prices) < 200 {
		t.Fatalf("expected >=200 historical models and prices seeded, got models=%d prices=%d", len(models), len(prices))
	}

	sourceHasPrice := map[string]bool{}
	for _, p := range prices {
		sourceHasPrice[str(p.Data, "source_id")] = true
	}
	for _, s := range sources {
		if !sourceHasPrice[s.ID] {
			t.Errorf("source %s has zero seeded historical prices", s.ID)
		}
	}

	dsModelID := hash(Object{"publisher": "deepseek", "official_id": "deepseek-v3"})
	dsModel, err := a.store.Get("models", dsModelID)
	if err != nil {
		t.Fatalf("deepseek-v3 model missing: %v", err)
	}
	if !boolean(dsModel.Data, "legacy") || str(dsModel.Data, "status") != "legacy" || str(dsModel.Data, "origin") != "bundled_baseline" {
		t.Fatalf("unexpected deepseek-v3 model data: %+v", dsModel.Data)
	}
	if str(dsModel.Data, "legacy_note") == "" {
		t.Fatalf("expected non-empty legacy_note on deepseek-v3")
	}

	dsPriceID := hash(Object{"source": "deepseek", "model": dsModelID, "basis": "official", "currency": "CNY"})
	dsPrice, err := a.store.Get("prices", dsPriceID)
	if err != nil {
		t.Fatalf("deepseek-v3 price missing: %v", err)
	}
	if !boolean(dsPrice.Data, "legacy") || str(dsPrice.Data, "status") != "historical_reference" {
		t.Fatalf("unexpected deepseek-v3 price data: %+v", dsPrice.Data)
	}
	compByDim := map[string]string{}
	for _, raw := range array(dsPrice.Data, "components") {
		c := Object(raw.(map[string]any))
		compByDim[str(c, "dimension")] = str(c, "amount")
	}
	if compByDim["input"] != "2" || compByDim["cache_read"] != "0.5" || compByDim["output"] != "8" {
		t.Fatalf("unexpected deepseek-v3 components: %+v", compByDim)
	}
	if _, hasWrite := compByDim["cache_write"]; hasWrite {
		t.Fatalf("unknown cache_write must not be fabricated as zero: %+v", compByDim)
	}

	compiled, err := a.compilePrice(Object{
		"price_id":         dsPriceID,
		"usd_per_currency": "0.14",
	})
	if err != nil {
		t.Fatalf("compilePrice failed on historical deepseek-v3: %v", err)
	}
	if compiled == nil {
		t.Fatal("expected non-nil compiled output")
	}

	// Verify re-seeding is idempotent and does not bump version on unchanged records.
	if err := a.seed(); err != nil {
		t.Fatalf("second seed() failed: %v", err)
	}
	dsModelAfter, _ := a.store.Get("models", dsModelID)
	if dsModelAfter.Version != dsModel.Version {
		t.Fatalf("expected idempotent seed version %d, got %d", dsModel.Version, dsModelAfter.Version)
	}

	// Verify live collector promotion clears legacy flag and subsequent seed() preserves collector record.
	dsSource, _ := a.store.Get("sources", "deepseek")
	ok, err := a.upsertExtractedModelAndPrice(
		dsSource,
		Object{"id": "ev-live"},
		"deepseek-v3",
		"DeepSeek-V3 Live",
		"CNY",
		[]Object{
			{"dimension": "input", "amount": "1.5", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "6", "unit_size": "1000000", "unit": "token"},
		},
	)
	if err != nil || !ok {
		t.Fatalf("upsertExtractedModelAndPrice failed: ok=%v err=%v", ok, err)
	}
	promotedModel, _ := a.store.Get("models", dsModelID)
	if boolean(promotedModel.Data, "legacy") || str(promotedModel.Data, "origin") != "collector" || str(promotedModel.Data, "status") != "active" {
		t.Fatalf("expected collector promotion to clear legacy flag, got: %+v", promotedModel.Data)
	}
	if err := a.seed(); err != nil {
		t.Fatalf("seed() after collector promotion failed: %v", err)
	}
	afterReseedPrice, _ := a.store.Get("prices", dsPriceID)
	if boolean(afterReseedPrice.Data, "legacy") || str(afterReseedPrice.Data, "origin") != "collector" {
		t.Fatalf("seed() overwrote collector price back to bundled_baseline: %+v", afterReseedPrice.Data)
	}

	// Verify fresh deploy seeds bundled price-list date as the initial "(latest)" fetch-history record,
	// and each live refresh appends a new record even when page content is identical.
	wHist1 := request(t, a, "GET", "/api/v1/sources/openai/fetch-history", nil, "")
	if wHist1.Code != 200 {
		t.Fatalf("GET fetch-history failed: %d %s", wHist1.Code, wHist1.Body.String())
	}
	var histDoc1 struct {
		Items []SourceFetchRecord `json:"items"`
		Total int                 `json:"total"`
	}
	if err := json.Unmarshal(wHist1.Body.Bytes(), &histDoc1); err != nil {
		t.Fatal(err)
	}
	if len(histDoc1.Items) != 1 || histDoc1.Items[0].Origin != "bundled_baseline" || histDoc1.Items[0].CheckedAt != "2026-11-13" {
		t.Fatalf("expected 1 bundled_baseline fetch history on fresh deploy, got %+v", histDoc1.Items)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = w.Write([]byte("# OpenAI Pricing\n| Model | Input | Output |\n| --- | --- | --- |\n| gpt-5 | $1.25 | $10.00 |\n"))
	}))
	defer srv.Close()

	openaiSrc, _ := a.store.Get("sources", "openai")
	openaiSrc.Data["pricing"] = Object{"urls": []string{srv.URL + "/pricing.md"}}
	openaiSrc.Data["allowed_hosts"] = []string{strings.TrimPrefix(srv.URL, "http://")}
	if _, err := a.store.Put("sources", "openai", openaiSrc.Data, openaiSrc.Version); err != nil {
		t.Fatal(err)
	}

	if _, err := a.refreshSource(context.Background(), "job-1", "openai"); err != nil {
		t.Fatalf("first live refresh failed: %v", err)
	}
	if _, err := a.refreshSource(context.Background(), "job-2", "openai"); err != nil {
		t.Fatalf("second live refresh failed: %v", err)
	}

	wHist2 := request(t, a, "GET", "/api/v1/sources/openai/fetch-history", nil, "")
	if wHist2.Code != 200 {
		t.Fatalf("GET fetch-history after refreshes failed: %d", wHist2.Code)
	}
	var histDoc2 struct {
		Items []SourceFetchRecord `json:"items"`
		Total int                 `json:"total"`
	}
	if err := json.Unmarshal(wHist2.Body.Bytes(), &histDoc2); err != nil {
		t.Fatal(err)
	}
	if len(histDoc2.Items) != 3 {
		t.Fatalf("expected 3 history records (2 live refreshes + 1 bundled baseline), got %d: %+v", len(histDoc2.Items), histDoc2.Items)
	}
	if histDoc2.Items[0].Origin != "live_fetch" || histDoc2.Items[1].Origin != "live_fetch" || histDoc2.Items[2].Origin != "bundled_baseline" {
		t.Fatalf("unexpected ordering or origins: %+v", histDoc2.Items)
	}
}
