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

func TestArtificialAnalysisMultiEffortMatchingLowestTTFTAndExport(t *testing.T) {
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

	astraID := seedModel("openai", "openai", "gpt-6.3-astra", "GPT-6.3 Astra")
	gpt41ID := seedModel("openai", "openai", "gpt-4.1", "GPT-4.1")
	opusID := seedModel("anthropic", "anthropic", "claude-opus-5-5", "Claude Opus 5.5")
	novaID := seedModel("amazon-nova", "amazon-nova", "amazon.nova-2-lite-v1:0", "Amazon Nova 2.0 Lite")
	qwen5ID := seedModel("alibaba-qwen", "alibaba-qwen", "qwen5", "Qwen5")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"pagination": {"page": 1, "page_size": 50, "total_pages": 1, "has_more": false},
			"data": [
				{"slug": "gpt-6-3-astra", "name": "GPT-6.3 Astra (Max)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 60.9, "mean_time_to_first_token_seconds": 133.06, "mean_time_to_first_answer_token_seconds": 133.06}},
				{"slug": "gpt-6-3-astra-persistent", "name": "GPT-6.3 Astra (Persistent)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 62.1, "mean_time_to_first_token_seconds": 258.66, "mean_time_to_first_answer_token_seconds": 258.66}},
				{"slug": "gpt-6-3-astra-xhigh", "name": "GPT-6.3 Astra (Xhigh)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 60.5, "mean_time_to_first_token_seconds": 36.56, "mean_time_to_first_answer_token_seconds": 36.56}},
				{"slug": "gpt-6-3-astra-high", "name": "GPT-6.3 Astra (High)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 60.2, "mean_time_to_first_token_seconds": 12.20, "mean_time_to_first_answer_token_seconds": 12.20}},
				{"slug": "gpt-6-3-astra-medium", "name": "GPT-6.3 Astra (Medium)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 60.1, "mean_time_to_first_token_seconds": 3.08, "mean_time_to_first_answer_token_seconds": 3.08}},
				{"slug": "gpt-6-3-astra-low", "name": "GPT-6.3 Astra (Low)", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 56.6, "mean_time_to_first_token_seconds": 2.40, "mean_time_to_first_answer_token_seconds": 2.40}},
				{"slug": "gpt-4-1", "name": "GPT-4.1", "model_creator": {"name": "OpenAI"}, "performance_v3": {"mean_output_tokens_per_second": 124.0, "mean_time_to_first_token_seconds": 1.95, "mean_time_to_first_answer_token_seconds": 1.95}},
				{"slug": "claude-opus-5-5", "name": "Claude Opus 5.5 (Max, Default Fallback)", "model_creator": {"name": "Anthropic"}, "performance_v3": {"mean_output_tokens_per_second": 115.0, "mean_time_to_first_token_seconds": 372.93, "mean_time_to_first_answer_token_seconds": 372.93}},
				{"slug": "claude-opus-5-5-low", "name": "Claude Opus 5.5 (Low, Default Fallback)", "model_creator": {"name": "Anthropic"}, "performance_v3": {"mean_output_tokens_per_second": 130.0, "mean_time_to_first_token_seconds": 4.20, "mean_time_to_first_answer_token_seconds": 4.20}},
				{"slug": "nova-2-0-lite", "name": "Nova 2.0 Lite (Non-reasoning)", "model_creator": {"name": "Amazon"}, "performance_v3": {"mean_output_tokens_per_second": 140.0, "mean_time_to_first_token_seconds": 0.65, "mean_time_to_first_answer_token_seconds": 0.65}},
				{"slug": "nova-2-0-lite-reasoning", "name": "Nova 2.0 Lite (High)", "model_creator": {"name": "Amazon"}, "performance_v3": {"mean_output_tokens_per_second": 118.0, "mean_time_to_first_token_seconds": 0.85, "mean_time_to_first_answer_token_seconds": 24.50}},
				{"slug": "nova-2-0-lite-reasoning-low", "name": "Nova 2.0 Lite (Low)", "model_creator": {"name": "Amazon"}, "performance_v3": {"mean_output_tokens_per_second": 125.0, "mean_time_to_first_token_seconds": 0.72, "mean_time_to_first_answer_token_seconds": 6.10}},
				{"slug": "qwen5-max", "name": "Qwen5 Max", "model_creator": {"name": "Alibaba"}, "performance_v3": {"mean_output_tokens_per_second": 110.0, "mean_time_to_first_token_seconds": 1.50}}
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
	if got := integer(res, "records_matched"); got != 12 {
		t.Fatalf("expected records_matched=12, got %d", got)
	}

	// Verify GPT-6.3 Astra selected lowest TTFT (Low: 2.40s) and preserved all 6 tiers in canonical order.
	astra, err := a.store.Get("models", astraID)
	if err != nil {
		t.Fatal(err)
	}
	astraPerf := extractPublicModelPerformance(astra.Data)
	if got := floatOrZero(astraPerf["first_token_seconds"]); got != 2.40 {
		t.Fatalf("gpt-6.3-astra expected lowest TTFT 2.40, got %v", got)
	}
	if got := floatOrZero(astraPerf["output_tps"]); got != 56.6 {
		t.Fatalf("gpt-6.3-astra expected headline output_tps 56.6, got %v", got)
	}
	if got := str(astraPerf, "effort"); got != "low" {
		t.Fatalf("gpt-6.3-astra expected headline effort=low, got %q", got)
	}
	if got := str(astraPerf, "effort_label"); got != "Low" {
		t.Fatalf("gpt-6.3-astra expected headline effort_label=Low, got %q", got)
	}
	rawEfforts, ok := astraPerf["efforts"].([]any)
	if !ok || len(rawEfforts) != 6 {
		t.Fatalf("gpt-6.3-astra expected 6 effort tiers, got %#v", astraPerf["efforts"])
	}
	wantOrder := []string{"low", "medium", "high", "xhigh", "max", "persistent"}
	for i, want := range wantOrder {
		tier := asCapabilityObject(rawEfforts[i])
		if got := str(tier, "effort"); got != want {
			t.Fatalf("gpt-6.3-astra tier[%d] expected %q, got %q", i, want, got)
		}
	}

	// Verify Claude Opus 5.5 parsed "(Low, Default Fallback)" and picked Low over Max.
	opus, _ := a.store.Get("models", opusID)
	opusPerf := extractPublicModelPerformance(opus.Data)
	if got := str(opusPerf, "effort"); got != "low" {
		t.Fatalf("claude-opus-5-5 expected headline effort=low, got %q", got)
	}
	if got := floatOrZero(opusPerf["first_token_seconds"]); got != 4.20 {
		t.Fatalf("claude-opus-5-5 expected headline ttft=4.20, got %v", got)
	}

	// Verify Nova 2.0 Lite merged Non-reasoning + Low + High (from "(High)" in name, overriding generic "-reasoning" suffix).
	nova, _ := a.store.Get("models", novaID)
	novaPerf := extractPublicModelPerformance(nova.Data)
	if got := str(novaPerf, "effort"); got != "non_reasoning" {
		t.Fatalf("nova-2-lite expected headline effort=non_reasoning, got %q", got)
	}
	novaTiers, _ := novaPerf["efforts"].([]any)
	if len(novaTiers) != 3 || str(asCapabilityObject(novaTiers[2]), "effort") != "high" {
		t.Fatalf("nova-2-lite expected [non_reasoning, low, high], got %#v", novaTiers)
	}

	// Verify single-mode GPT-4.1 has no effort tag or efforts list.
	gpt41, _ := a.store.Get("models", gpt41ID)
	gpt41Perf := extractPublicModelPerformance(gpt41.Data)
	if str(gpt41Perf, "effort") != "" || gpt41Perf["efforts"] != nil {
		t.Fatalf("gpt-4.1 should not have effort metadata, got %+v", gpt41Perf)
	}

	// Verify qwen5-max ("Qwen5 Max" without parenthetical effort) did NOT falsely attach to qwen5.
	qwen5, _ := a.store.Get("models", qwen5ID)
	if perf := extractPublicModelPerformance(qwen5.Data); len(perf) > 0 {
		t.Fatalf("qwen5 must not absorb separate model qwen5-max, got %+v", perf)
	}
}

func TestArtificialAnalysisReusedUnversionedSlugPrefersVersionedName(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	seedModel := func(officialID, displayName string, legacy bool, aliases []string) string {
		mid := hash(Object{"publisher": "deepseek", "official_id": officialID})
		doc := Object{
			"official_id":     officialID,
			"publisher_id":    "deepseek",
			"source_id":       "deepseek",
			"basis":           "official",
			"identity_status": "verified",
			"origin":          "collector",
			"status":          "active",
			"display_name":    displayName,
		}
		if legacy {
			doc["legacy"] = true
			doc["status"] = "legacy"
		}
		if len(aliases) > 0 {
			doc["aliases"] = aliases
		}
		if _, err := a.store.Put("models", mid, doc, 0); err != nil {
			t.Fatalf("seed %s failed: %v", officialID, err)
		}
		return mid
	}

	active1214ID := seedModel("deepseek-flash", "DeepSeek-V4.1-Flash-1214", false, nil)
	legacy1017ID := seedModel("deepseek-v4.1-flash-1017", "DeepSeek-V4.1-Flash-1017", true, nil)
	legacy0910ID := seedModel("deepseek-v4.1-flash", "DeepSeek-V4.1-Flash", true, []string{"deepseek-v4.1-flash-0910"})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"pagination": {"page": 1, "page_size": 50, "total_pages": 1, "has_more": false},
			"data": [
				{"slug": "deepseek-v4-1-flash", "name": "DeepSeek V4.1 Flash 1214 (Max)", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 231.0, "mean_time_to_first_token_seconds": 0.80, "mean_time_to_first_answer_token_seconds": 26.47}},
				{"slug": "deepseek-v4-1-flash-high", "name": "DeepSeek V4.1 Flash 1214 (High)", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 240.0, "mean_time_to_first_token_seconds": 0.85, "mean_time_to_first_answer_token_seconds": 18.20}},
				{"slug": "deepseek-v4-1-flash-0910", "name": "DeepSeek V4.1 Flash (Max)", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 230.0, "mean_time_to_first_token_seconds": 0.90, "mean_time_to_first_answer_token_seconds": 38.00}},
				{"slug": "deepseek-v4-1-flash-non-reasoning", "name": "DeepSeek V4.1 Flash (Non-reasoning)", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 274.0, "mean_time_to_first_token_seconds": 0.77, "mean_time_to_first_answer_token_seconds": 0.77}},
				{"slug": "deepseek-v4-1-flash-1017", "name": "DeepSeek V4.1 Flash 1017 (Max)", "model_creator": {"name": "DeepSeek"}, "performance_v3": {"mean_output_tokens_per_second": 245.0, "mean_time_to_first_token_seconds": 0.80, "mean_time_to_first_answer_token_seconds": 33.50}}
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
	if got := integer(res, "unmatched_tracked_count"); got != 0 {
		t.Fatalf("expected 0 unmatched records, got %d (%+v)", got, res["unmatched_tracked_sample"])
	}

	// Active deepseek-flash (DeepSeek-V4.1-Flash-1214) must receive the 1214 rows, not legacy 0910.
	m1214, _ := a.store.Get("models", active1214ID)
	p1214 := extractPublicModelPerformance(m1214.Data)
	if got := floatOrZero(p1214["output_tps"]); got != 231.0 {
		t.Fatalf("deepseek-flash (1214) expected output_tps=231, got %v (%+v)", got, p1214)
	}
	if got := str(p1214, "aa_slug"); got != "deepseek-v4-1-flash" {
		t.Fatalf("deepseek-flash (1214) expected aa_slug=deepseek-v4-1-flash, got %q", got)
	}
	efforts1214, _ := p1214["efforts"].([]any)
	if len(efforts1214) != 2 {
		t.Fatalf("deepseek-flash (1214) expected 2 efforts (high, max), got %+v", efforts1214)
	}

	// Legacy 0910 (deepseek-v4.1-flash) must receive only 0910 non-reasoning + 0910 max via alias,
	// with zero contamination from 1214's reused slug.
	m0910, _ := a.store.Get("models", legacy0910ID)
	p0910 := extractPublicModelPerformance(m0910.Data)
	if got := floatOrZero(p0910["output_tps"]); got != 274.0 {
		t.Fatalf("deepseek-v4.1-flash (0910) expected headline output_tps=274, got %v (%+v)", got, p0910)
	}
	efforts0910, _ := p0910["efforts"].([]any)
	if len(efforts0910) != 2 {
		t.Fatalf("deepseek-v4.1-flash (0910) expected 2 efforts (non_reasoning, max), got %+v", efforts0910)
	}
	if gotSlug := str(asCapabilityObject(efforts0910[1]), "slug"); gotSlug != "deepseek-v4-1-flash-0910" {
		t.Fatalf("deepseek-v4.1-flash (0910) max tier expected slug=deepseek-v4-1-flash-0910, got %q", gotSlug)
	}

	// Legacy 1017 must remain intact.
	m1017, _ := a.store.Get("models", legacy1017ID)
	p1017 := extractPublicModelPerformance(m1017.Data)
	if got := floatOrZero(p1017["output_tps"]); got != 245.0 {
		t.Fatalf("deepseek-v4.1-flash-1017 expected output_tps=245, got %v", got)
	}
}

func TestGoogleGeminiModelSpecsDocumentParserHTMLAndEscapedHTML(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir(), Sources: "../../data/source-recipes.json"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	src, err := a.store.Get("sources", "google-gemini")
	if err != nil {
		t.Fatalf("get google-gemini source: %v", err)
	}
	var detailParser Object
	for _, rawT := range array(src.Data, "targets") {
		if tObj, ok := rawT.(map[string]any); ok && str(Object(tObj), "id") == "model-specs" {
			detailParser = object(object(Object(tObj), "parser"), "detail")
			break
		}
	}
	if len(detailParser) == 0 {
		t.Fatal("missing google-gemini model-specs detail parser")
	}

	// Simulate the HTML-escaped page served by https://aistudio.google.com/docs/models/gemini-4-carbon (without .md).
	escapedHTML := `Model code

&lt;/th&gt;
&lt;th&gt;

` + "`gemini-4-carbon`" + `

&lt;/th&gt;
&lt;/tr&gt;
&lt;tr&gt;
&lt;td&gt;

Supported data types

&lt;/td&gt;
&lt;td&gt;

**Inputs**
Text, Image, Video, Audio, and PDF

**Output**
Text

&lt;/td&gt;
&lt;/tr&gt;
&lt;tr&gt;
&lt;td&gt;

Token limits

&lt;/td&gt;
&lt;td&gt;

**Context window (unified input and output token limit)**
1,048,576

**Max output**
65,536 (default synchronous) / up to 1,048,576

&lt;/td&gt;
&lt;/tr&gt;
&lt;tr&gt;
&lt;td&gt;

Capabilities

&lt;/td&gt;
&lt;td&gt;

[**Agentic video understanding**](/docs/video-understanding)

Supported (defaults to static)

[**Context caching**](/docs/caching)

Supported (Implicit only)

[**File search**](/docs/file-search)

supported

[**Function calling**](/docs/function-calling)

supported

[**Live API**](/docs/live-api)

not-supported

[**Structured outputs**](/docs/structured-output)

supported

[**Thinking**](/docs/thinking)

Supported (low, medium, high)

&lt;/td&gt;`

	rows := parseCapabilityDocument(escapedHTML, detailParser)
	if len(rows) != 1 || rows[0].ID != "gemini-4-carbon" {
		t.Fatalf("expected gemini-4-carbon row from escaped HTML, got %+v", rows)
	}
	f := rows[0].Fields
	if got := integer(f, "max_input_tokens"); got != 1048576 {
		t.Fatalf("expected max_input_tokens=1048576, got %d", got)
	}
	if got := integer(f, "max_output_tokens"); got != 65536 {
		t.Fatalf("expected max_output_tokens=65536, got %d", got)
	}
	if !boolean(f, "function_calling") || !boolean(f, "structured_outputs") || !boolean(f, "prompt_caching") || !boolean(f, "file_search") || boolean(f, "realtime") {
		t.Fatalf("unexpected support flags: %+v", f)
	}
	efforts := stringsFromField(f, "reasoning_effort")
	if len(efforts) != 3 || efforts[0] != "low" || efforts[1] != "medium" || efforts[2] != "high" {
		t.Fatalf("expected reasoning_effort=[low medium high] (not defaults/to/static), got %+v", efforts)
	}

	// Verify bundled DeepSeek 0910 alias survived seeding and catalog reload.
	ds0910ID := hash(Object{"publisher": "deepseek", "official_id": "deepseek-v4.1-flash"})
	if err := a.LoadMaintainerCatalog("../../data/catalog/catalog.json"); err != nil {
		t.Fatalf("LoadMaintainerCatalog failed: %v", err)
	}
	ds0910, err := a.store.Get("models", ds0910ID)
	if err != nil {
		t.Fatalf("get deepseek-v4.1-flash failed: %v", err)
	}
	aliases := stringsFromField(ds0910.Data, "aliases")
	if len(aliases) != 1 || aliases[0] != "deepseek-v4.1-flash-0910" {
		t.Fatalf("expected deepseek-v4.1-flash to retain alias deepseek-v4.1-flash-0910 after catalog load, got %+v", aliases)
	}
}
