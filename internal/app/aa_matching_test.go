package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArtificialAnalysisMatchingDisplayNamesAndVendorSlugs(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	seedModel := func(sourceID, publisherID, officialID, displayName string) string {
		mid := hash(Object{"publisher": publisherID, "official_id": officialID})
		doc := Object{
			"official_id":     officialID,
			"publisher_id":    publisherID,
			"source_id":       sourceID,
			"basis":           "official",
			"identity_status": "verified",
			"origin":          "collector",
			"status":          "active",
		}
		if displayName != "" {
			doc["display_name"] = displayName
		}
		if _, err := a.store.Put("models", mid, doc, 0); err != nil {
			t.Fatalf("seed model %s failed: %v", officialID, err)
		}
		return mid
	}

	dsFlashID := seedModel("deepseek", "deepseek", "deepseek-flash", "DeepSeek-V4.1-Flash-1017")
	// Simulate a non-aggregator third-party platform (Mistral) hosting DeepSeek-V4.1-Flash-1017
	// under its canonical official_id — this must NOT shadow DeepSeek's own official deepseek-flash!
	mistralHostedDSID := hash(Object{"publisher": "mistral", "official_id": "deepseek-v4-1-flash-1017"})
	if _, err := a.store.Put("models", mistralHostedDSID, Object{
		"official_id":     "deepseek-v4-1-flash-1017",
		"publisher_id":    "deepseek",
		"source_id":       "mistral",
		"basis":           "channel",
		"identity_status": "verified",
		"origin":          "collector",
		"status":          "active",
	}, 0); err != nil {
		t.Fatal(err)
	}
	dsLegacyChatID := seedModel("deepseek", "deepseek", "deepseek-chat", "DeepSeek-Chat (Legacy Alias)")
	ergoID := seedModel("amazon-nova", "amazon-nova", "amazon.ergo-1.0", "Amazon Ergo 1.0")
	emberID := seedModel("meta", "meta", "muse-ember-1.0", "")
	solarPro4ID := seedModel("upstage", "upstage", "solar-pro-4", "Solar Pro 4")
	solarMini4ID := seedModel("upstage", "upstage", "solar-mini-4", "Solar Mini 4")
	solarMini45ID := seedModel("upstage", "upstage", "solar-mini-4.5", "Solar Mini 4.5")
	lfm3ID := seedModel("liquid", "liquid", "lfm3-1.7b", "LFM3-1.7B")
	ernieID := seedModel("baidu-qianfan", "baidu-qianfan", "ERNIE-5.5-Flash-Preview", "ERNIE-5.5-Flash")
	mistralSmallID := seedModel("mistral", "mistral", "mistral-small-2603", "Mistral Small 4")
	ministral14ID := seedModel("mistral", "mistral", "ministral-14b-2512", "Ministral 3 14B")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"pagination": {"page": 1, "page_size": 50, "total_pages": 1, "has_more": false},
			"data": [
				{"slug": "deepseek-v4-1-flash-1017", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 205.8, "mean_time_to_first_token_seconds": 0.88}},
				{"slug": "amazon-ergo", "model_creator": {"name": "Amazon"}, "performance_v3": {"mean_output_tokens_per_second": 338.2, "mean_time_to_first_token_seconds": 16.36}},
				{"slug": "muse-ember", "model_creator": {"name": "Meta"}, "performance_v3": {"mean_output_tokens_per_second": 345.7, "mean_time_to_first_token_seconds": 7.79}},
				{"slug": "upstage-solar-pro-4", "model_creator": {"name": "Upstage"}, "performance_v3": {"mean_output_tokens_per_second": 142.1, "mean_time_to_first_token_seconds": 2.45}},
				{"slug": "solar-mini4", "model_creator": {"name": "Upstage"}, "performance_v3": {"mean_output_tokens_per_second": 210.5, "mean_time_to_first_token_seconds": 1.12}},
				{"slug": "lfm3-1-7b", "model_creator": {"name": "Liquid AI"}, "performance_v3": {"mean_output_tokens_per_second": 321.3, "mean_time_to_first_token_seconds": 0.55}},
				{"slug": "ernie-5-5-flash", "model_creator": {"name": "Baidu"}, "performance_v3": {"mean_output_tokens_per_second": 178.8, "mean_time_to_first_token_seconds": 5.58}},
				{"slug": "mistral-small-4", "model_creator": {"name": "Mistral"}, "performance_v3": {"mean_output_tokens_per_second": 139.7, "mean_time_to_first_token_seconds": 1.85}},
				{"slug": "ministral-3-14b", "model_creator": {"name": "Mistral"}, "performance_v3": {"mean_output_tokens_per_second": 180.0, "mean_time_to_first_token_seconds": 0.90}},
				{"slug": "unmatched-future-model", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 99.0}}
			]
		}`))
	}))
	defer srv.Close()

	if _, err := a.saveArtificialAnalysisConfig(Object{"url": srv.URL, "api_key": "test-aa-key"}); err != nil {
		t.Fatal(err)
	}
	res, err := a.SyncArtificialAnalysisGlobal(context.Background())
	if err != nil {
		t.Fatalf("SyncArtificialAnalysisGlobal failed: %v", err)
	}

	assertTPS := func(mid, label string, want float64) {
		t.Helper()
		m, err := a.store.Get("models", mid)
		if err != nil {
			t.Fatalf("get %s failed: %v", label, err)
		}
		profiles := object(m.Data, "capability_profiles")
		aa := object(profiles, "performance:artificial-analysis")
		fields := object(aa, "fields")
		got := numberOrNil(object(fields, "output_tps")["value"])
		if got == nil {
			t.Fatalf("%s expected output_tps=%v, got nil", label, want)
		}
		if f, ok := got.(float64); !ok || f != want {
			t.Fatalf("%s expected output_tps=%v, got %#v", label, want, got)
		}
	}

	assertTPS(dsFlashID, "deepseek-flash", 205.8)
	assertTPS(mistralHostedDSID, "mistral/deepseek-v4-1-flash-1017", 205.8)
	assertTPS(ergoID, "amazon.ergo-1.0", 338.2)
	assertTPS(emberID, "muse-ember-1.0", 345.7)
	assertTPS(solarPro4ID, "solar-pro-4", 142.1)
	assertTPS(solarMini4ID, "solar-mini-4", 210.5)
	assertTPS(lfm3ID, "lfm3-1.7b", 321.3)
	assertTPS(ernieID, "ERNIE-5.5-Flash-Preview", 178.8)
	assertTPS(mistralSmallID, "mistral-small-2603", 139.7)
	assertTPS(ministral14ID, "ministral-14b-2512", 180.0)

	// Verify solar-mini-4.5 did NOT falsely match solar-mini4, and legacy noisy display_name was ignored.
	for _, check := range []struct{ id, label string }{
		{solarMini45ID, "solar-mini-4.5"},
		{dsLegacyChatID, "deepseek-chat"},
	} {
		m, _ := a.store.Get("models", check.id)
		if aa := object(object(m.Data, "capability_profiles"), "performance:artificial-analysis"); len(aa) > 0 {
			t.Fatalf("%s must not have falsely matched AA benchmark: %+v", check.label, aa)
		}
	}

	if got := integer(res, "unmatched_tracked_count"); got != 1 {
		t.Fatalf("expected unmatched_tracked_count=1, got %d (%+v)", got, res["unmatched_tracked_sample"])
	}
}
