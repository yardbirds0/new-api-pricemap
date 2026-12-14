package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRefreshKeepsReferencedModelsWhenParseFails(t *testing.T) {
	a := testApp(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("changed markup without a price table")) }))
	defer server.Close()
	put(t, a, "sources", "openai", Object{"enabled": true, "pricing": Object{"urls": []string{server.URL}}, "allowed_hosts": []string{strings.TrimPrefix(server.URL, "http://")}})
	put(t, a, "models", "kept", Object{"official_id": "gpt-kept", "publisher_id": "openai", "source_id": "openai", "origin": "collector"})
	p := testPrice()
	p["source_id"] = "openai"
	p["origin"] = "collector"
	p["model_id"] = "kept"
	put(t, a, "prices", "kept-price", p)
	put(t, a, "offerings", "kept-offer", Object{"model_id": "kept"})
	result, e := a.refreshSource(context.Background(), "refresh-test", "openai")
	if e != nil {
		t.Fatal(e)
	}
	if str(result.(Object), "status") != "partial_failure" {
		t.Fatal(result)
	}
	if _, e = a.store.Get("models", "kept"); e != nil {
		t.Fatal(e)
	}
	price, e := a.store.Get("prices", "kept-price")
	if e != nil || !boolean(price.Data, "stale") {
		t.Fatal(price, e)
	}
}

func TestCollectorPreservesPriceConditionsAndProviderName(t *testing.T) {
	a := testApp(t)
	source := Resource{ID: "siliconflow", Data: Object{"publisher_id": "siliconflow"}}
	_, e := a.upsertExtractedModelAndPrice(source, Object{"id": "fixture"}, "deepseek-ai/sku-v2", "DeepSeek-V2", "USD", []Object{{"dimension": "input", "amount": "2", "unit": "token", "unit_size": "1000000"}, {"dimension": "output", "amount": "8", "unit": "token", "unit_size": "1000000"}}, Object{"provider_model_id": "deepseek-ai/DeepSeek-V2", "conditions": Object{"source_condition": "context <= 32K"}})
	if e != nil {
		t.Fatal(e)
	}
	models, _ := a.store.List("models")
	if !exactModelName(models[0], "deepseek-ai/DeepSeek-V2") || exactModelName(models[0], "deepseek-ai/deepseek-v2") {
		t.Fatal(models)
	}
	prices, _ := a.store.List("prices")
	if _, e := a.compilePrice(Object{"price_id": prices[0].ID}); e == nil || !strings.Contains(e.Error(), "阶梯") {
		t.Fatal("collector condition was flattened")
	}
}

func TestOldConditionalCollectorNeedsMetadataRefresh(t *testing.T) {
	a := testApp(t)
	price := testPrice()
	price["origin"] = "collector"
	price["source_id"] = "alibaba-qwen"
	put(t, a, "prices", "old", price)
	if _, e := a.compilePrice(Object{"price_id": "old"}); e == nil || !strings.Contains(e.Error(), "地域与上下文阶梯") {
		t.Fatal(e)
	}
}

func TestScheduleSupportsChannelSync(t *testing.T) {
	a := testApp(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"data":{"items":[],"total":0}}`))
	}))
	defer server.Close()
	a.store.SaveSecret("pat", "fake")
	put(t, a, "instances", "i", Object{"base_url": server.URL, "admin_secret_ref": "pat"})
	w := request(t, a, "POST", "/api/v1/schedules", Object{"id": "sync", "type": "sync_channels", "instance_id": "i", "interval_minutes": 60, "enabled": true}, "")
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	a.runSchedules()
	a.wg.Wait()
	jobs, e := a.store.List("jobs")
	if e != nil || len(jobs) != 1 || str(jobs[0].Data, "type") != "sync_channels" || str(jobs[0].Data, "status") != "completed" {
		t.Fatal(jobs, e)
	}
	a.runSchedules()
	jobs, _ = a.store.List("jobs")
	if len(jobs) != 1 {
		t.Fatal("schedule ran twice within interval")
	}
}

func TestOfficialIsolationExcludesAggregatorsAndHealsOfferings(t *testing.T) {
	a := testApp(t)
	put(t, a, "sources", "zhipu-glm", Object{"name": "智谱 GLM", "publisher_id": "zhipu-glm", "enabled": true})
	put(t, a, "sources", "tencent-hunyuan", Object{"name": "腾讯混元", "publisher_id": "tencent-hunyuan", "enabled": true})
	put(t, a, "sources", "siliconflow", Object{"name": "SiliconFlow", "publisher_id": "siliconflow", "enabled": true})

	put(t, a, "models", "m-zhipu-glm52", Object{
		"official_id":  "GLM-5.2",
		"display_name": "GLM-5.2",
		"publisher_id": "zhipu-glm",
		"source_id":    "zhipu-glm",
		"origin":       "collector",
	})
	pZhipu := testPrice()
	pZhipu["model_id"] = "m-zhipu-glm52"
	pZhipu["source_id"] = "zhipu-glm"
	pZhipu["provider_id"] = "zhipu-glm"
	pZhipu["basis"] = "official"
	pZhipu["origin"] = "collector"
	put(t, a, "prices", "p-zhipu-glm52", pZhipu)

	put(t, a, "models", "m-sf-glm52", Object{
		"official_id":  "zai-org/GLM-5.2",
		"display_name": "zai-org/GLM-5.2",
		"publisher_id": "zhipu-glm",
		"source_id":    "siliconflow",
		"origin":       "collector",
	})
	pSfGlm := testPrice()
	pSfGlm["model_id"] = "m-sf-glm52"
	pSfGlm["source_id"] = "siliconflow"
	pSfGlm["provider_id"] = "siliconflow"
	pSfGlm["basis"] = "channel"
	pSfGlm["origin"] = "collector"
	put(t, a, "prices", "p-sf-glm52", pSfGlm)

	put(t, a, "models", "m-sf-hy", Object{
		"official_id":  "tencent/Hunyuan-A13B-Instruct",
		"display_name": "tencent/Hunyuan-A13B-Instruct",
		"publisher_id": "tencent-hunyuan",
		"source_id":    "siliconflow",
		"origin":       "collector",
	})
	pSfHy := testPrice()
	pSfHy["model_id"] = "m-sf-hy"
	pSfHy["source_id"] = "siliconflow"
	pSfHy["provider_id"] = "siliconflow"
	pSfHy["basis"] = "channel"
	pSfHy["origin"] = "collector"
	put(t, a, "prices", "p-sf-hy", pSfHy)

	put(t, a, "channels", "ch-sf", Object{"instance_id": "default", "channel_id": 2, "name": "硅基流动", "status": 1})
	put(t, a, "offerings", "off-glm", Object{
		"instance_id":    "default",
		"channel_id":     "ch-sf",
		"name":           "glm-5.2",
		"upstream_model": "zai-org/GLM-5.2",
		"model_id":       "m-sf-glm52",
		"status":         "mapped",
	})
	put(t, a, "offerings", "off-hy", Object{
		"instance_id":    "default",
		"channel_id":     "ch-sf",
		"name":           "hunyuan-a13b",
		"upstream_model": "tencent/Hunyuan-A13B-Instruct",
		"model_id":       "m-sf-hy",
		"status":         "mapped",
	})

	a.reconcileOfficialIsolation()

	sfSrc, err := a.store.Get("sources", "siliconflow")
	if err != nil || str(sfSrc.Data, "source_role") != "aggregator" {
		t.Fatalf("expected siliconflow source_role=aggregator, got %v (%v)", sfSrc.Data, err)
	}
	zhipuSrc, err := a.store.Get("sources", "zhipu-glm")
	if err != nil || str(zhipuSrc.Data, "source_role") != "official" {
		t.Fatalf("expected zhipu-glm source_role=official, got %v (%v)", zhipuSrc.Data, err)
	}

	offGlm, _ := a.store.Get("offerings", "off-glm")
	if str(offGlm.Data, "model_id") != "m-zhipu-glm52" || str(offGlm.Data, "status") != "mapped" {
		t.Fatalf("expected off-glm healed to official m-zhipu-glm52, got %v", offGlm.Data)
	}
	offHy, _ := a.store.Get("offerings", "off-hy")
	if str(offHy.Data, "model_id") != "" || str(offHy.Data, "status") != "unmapped" {
		t.Fatalf("expected off-hy unbound from aggregator model, got %v", offHy.Data)
	}

	resModels, apiErr := a.executeTool(context.Background(), "catalog.list", Object{"kind": "models", "limit": 500})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	for _, item := range resModels.(Object)["items"].([]Resource) {
		if item.ID == "m-sf-glm52" || item.ID == "m-sf-hy" {
			t.Fatalf("channel model leaked into default catalog.list models: %v", item)
		}
	}

	resChannelModels, apiErr := a.executeTool(context.Background(), "catalog.list", Object{"kind": "models", "basis": "channel", "limit": 500})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	if len(resChannelModels.(Object)["items"].([]Resource)) != 2 {
		t.Fatalf("expected 2 channel models when basis=channel, got %v", resChannelModels)
	}

	resSources, apiErr := a.executeTool(context.Background(), "catalog.list", Object{"kind": "sources", "limit": 500})
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	for _, item := range resSources.(Object)["items"].([]Resource) {
		if item.ID == "siliconflow" {
			t.Fatalf("aggregator source siliconflow leaked into default catalog.list sources")
		}
	}

	if _, apiErr := a.reassignModels("test-req", Object{"offering_ids": []string{"off-hy"}, "model_id": "m-sf-hy"}); apiErr == nil {
		t.Fatalf("expected reassignModels to reject channel reference model")
	}
	mSfGlm, _ := a.store.Get("models", "m-sf-glm52")
	pricesList, _ := a.store.List("prices")
	fakeOffer := Resource{ID: "off-fake", Data: Object{"model_id": "m-sf-glm52", "status": "mapped", "channel_id": "ch-sf"}}
	if _, _, errSales := a.salesPrice(Object{"mode": "markup", "basis": "official", "multiplier": "1"}, fakeOffer, map[string]Resource{"m-sf-glm52": mSfGlm}, map[string]string{"ch-sf": "siliconflow"}, pricesList); errSales == nil {
		t.Fatalf("expected salesPrice(basis=official) to reject channel reference price")
	}
}

func TestDeepSeekFootnoteLegacyModelsAndAgentCatalogInclusion(t *testing.T) {
	a := testApp(t)
	md := `# 模型 & 价格

| 模型 | 模型 | 模型 | deepseek-flash(1) | deepseek-v4-pro |
| --- | --- | --- | --- | --- |
| 模型版本 | 模型版本 | 模型版本 | DeepSeek-V4.1-Flash-1017 | DeepSeek-V4-Pro-0813 |
| 价格(2) | 百万tokens输入 / （缓存命中） | 空闲时段 | 0.02元 | 0.15元 |
| 价格(2) | 百万tokens输入 / （缓存命中） | 高峰时段 | 0.04元 | 0.30元 |
| 价格(2) | 百万tokens输入 / （缓存未命中） | 空闲时段 | 1元 | 4.5元 |
| 价格(2) | 百万tokens输入 / （缓存未命中） | 高峰时段 | 2元 | 9.0元 |
| 价格(2) | 百万tokens输出 | 空闲时段 | 4元 | 13.5元 |
| 价格(2) | 百万tokens输出 | 高峰时段 | 8元 | 27.0元 |

(1) 模型名请使用 ` + "`deepseek-flash`" + `。旧模型名 ` + "`deepseek-v4-flash`" + `、` + "`deepseek-v4-flash-vision-exp`" + ` 仍可调用，但对应模型已下线，请求将由 DeepSeek-V4.1-Flash-1017 模型提供服务，并按 Flash 价格计费。
`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = w.Write([]byte(md))
	}))
	defer server.Close()

	put(t, a, "sources", "deepseek", Object{
		"name":          "DeepSeek",
		"publisher_id":  "deepseek",
		"enabled":       true,
		"pricing":       Object{"urls": []string{server.URL}},
		"allowed_hosts": []string{strings.TrimPrefix(server.URL, "http://")},
	})
	put(t, a, "offerings", "off-v4f", Object{
		"instance_id":        "default",
		"channel_id":         "2",
		"downstream_model":   "deepseek-v4-flash",
		"upstream_model":     "deepseek-ai/DeepSeek-V4-Flash",
		"enabled_in_channel": true,
		"status":             "unmapped",
	})

	if _, err := a.refreshSource(context.Background(), "ds-refresh", "deepseek"); err != nil {
		t.Fatalf("refreshSource deepseek failed: %v", err)
	}
	if err := a.reconcileOfficialIsolation(); err != nil {
		t.Fatalf("reconcileOfficialIsolation failed: %v", err)
	}

	off, err := a.store.Get("offerings", "off-v4f")
	if err != nil {
		t.Fatal(err)
	}
	if str(off.Data, "status") != "mapped" || str(off.Data, "model_id") == "" {
		t.Fatalf("expected unmapped deepseek-v4-flash offering to map onto legacy official model, got %v", off.Data)
	}
	mappedModel, err := a.store.Get("models", str(off.Data, "model_id"))
	if err != nil {
		t.Fatal(err)
	}
	if str(mappedModel.Data, "official_id") != "deepseek-v4-flash" || !boolean(mappedModel.Data, "legacy") || str(mappedModel.Data, "status") != "legacy" {
		t.Fatalf("expected legacy official deepseek-v4-flash model, got %v", mappedModel.Data)
	}

	// Even when an LLM passes status="active" to catalog.list, legacy official models must remain included by default
	listRes, err := a.executeTool(context.Background(), "catalog.list", Object{"kind": "models", "source_id": "deepseek", "status": "active", "limit": 20})
	if err != nil {
		t.Fatal(err)
	}
	items := listRes.(Object)["items"].([]Resource)
	foundV4Flash := false
	for _, item := range items {
		if str(item.Data, "official_id") == "deepseek-v4-flash" {
			foundV4Flash = true
		}
	}
	if !foundV4Flash {
		t.Fatalf("expected catalog.list(status=active) to retain legacy official deepseek-v4-flash, got %d items", len(items))
	}

	// Explicit exclude_legacy=true can still filter out legacy entries when explicitly requested
	listNoLegacy, err := a.executeTool(context.Background(), "catalog.list", Object{"kind": "models", "source_id": "deepseek", "status": "active", "exclude_legacy": true, "limit": 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range listNoLegacy.(Object)["items"].([]Resource) {
		if str(item.Data, "official_id") == "deepseek-v4-flash" {
			t.Fatalf("expected exclude_legacy=true to omit deepseek-v4-flash")
		}
	}
}

func TestUpsertCollectedUpdatesCollectorDisplayNameAndProtectsLocal(t *testing.T) {
	a := testApp(t)
	mid := hash(Object{"publisher": "deepseek", "official_id": "deepseek-flash"})

	// Seed initial baseline display_name (simulating older bundled catalog.json).
	if err := a.upsertCollected("models", mid, Object{
		"official_id":     "deepseek-flash",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"display_name":    "DeepSeek-V4.1-Flash-1017",
		"identity_status": "verified",
		"origin":          "collector",
	}); err != nil {
		t.Fatal(err)
	}

	// Live collector observes upgraded rolling checkpoint -> must update display_name.
	if err := a.upsertCollected("models", mid, Object{
		"official_id":     "deepseek-flash",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"display_name":    "DeepSeek-V4.1-Flash-1214",
		"identity_status": "verified",
		"origin":          "collector",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := a.store.Get("models", mid)
	if err != nil {
		t.Fatal(err)
	}
	if dn := str(got.Data, "display_name"); dn != "DeepSeek-V4.1-Flash-1214" {
		t.Fatalf("expected upgraded display_name DeepSeek-V4.1-Flash-1214, got %q", dn)
	}

	// Subsequent refresh omitting display_name must preserve existing display_name.
	if err := a.upsertCollected("models", mid, Object{
		"official_id":     "deepseek-flash",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"identity_status": "verified",
		"origin":          "collector",
	}); err != nil {
		t.Fatal(err)
	}
	got, _ = a.store.Get("models", mid)
	if dn := str(got.Data, "display_name"); dn != "DeepSeek-V4.1-Flash-1214" {
		t.Fatalf("expected existing display_name preserved when omitted, got %q", dn)
	}

	// Local override must never be touched by collector refresh.
	localID := hash(Object{"publisher": "deepseek", "official_id": "deepseek-custom"})
	put(t, a, "models", localID, Object{
		"official_id":     "deepseek-custom",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"display_name":    "My Local Name",
		"identity_status": "verified",
		"origin":          "local",
	})
	if err := a.upsertCollected("models", localID, Object{
		"official_id":     "deepseek-custom",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"display_name":    "Upstream Name",
		"identity_status": "verified",
		"origin":          "collector",
	}); err != nil {
		t.Fatal(err)
	}
	gotLocal, _ := a.store.Get("models", localID)
	if dn := str(gotLocal.Data, "display_name"); dn != "My Local Name" {
		t.Fatalf("local display_name must remain protected, got %q", dn)
	}
}

func TestRollingAliasActiveCheckpointReleaseDateAndOpenRouterGuard(t *testing.T) {
	a := testApp(t)

	// Seed deepseek-flash with older alias checkpoint (1017) and initial alias launch date (2026-09-10).
	mid := hash(Object{"publisher": "deepseek", "official_id": "deepseek-flash"})
	put(t, a, "models", mid, Object{
		"official_id":     "deepseek-flash",
		"publisher_id":    "deepseek",
		"source_id":       "deepseek",
		"basis":           "official",
		"display_name":    "DeepSeek-V4.1-Flash-1017",
		"released_at":     "2026-09-10",
		"identity_status": "verified",
		"origin":          "collector",
		"status":          "active",
	})

	pricingMD := `# 模型 & 价格

| 模型 | 模型 | 模型 | deepseek-flash(1) |
| --- | --- | --- | --- |
| 模型版本 | 模型版本 | 模型版本 | DeepSeek-V4.1-Flash-1214 |
| 价格(2) | 百万tokens输入 / （缓存命中） | 高峰时段 | 0.04元 |
| 价格(2) | 百万tokens输入 / （缓存未命中） | 高峰时段 | 2元 |
| 价格(2) | 百万tokens输出 | 高峰时段 | 8元 |
`
	updatesHTML := `<html><body>
<h2>Date: 2026-12-14</h2>
<p>DeepSeek-V4.1-Flash-1214 is now live via deepseek-flash, replacing DeepSeek-V4.1-Flash-1017.</p>
<h2>Date: 2026-09-10</h2>
<p>Introduced deepseek-flash route.</p>
</body></html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/updates" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(updatesHTML))
			return
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = w.Write([]byte(pricingMD))
	}))
	defer srv.Close()

	put(t, a, "sources", "deepseek", Object{
		"name":          "DeepSeek",
		"publisher_id":  "deepseek",
		"enabled":       true,
		"pricing":       Object{"urls": []string{srv.URL + "/pricing.md"}},
		"release_dates": Object{"urls": []string{srv.URL + "/updates"}},
		"allowed_hosts": []string{strings.TrimPrefix(srv.URL, "http://")},
	})

	if _, err := a.refreshSource(context.Background(), "ds-1214-check", "deepseek"); err != nil {
		t.Fatalf("refreshSource deepseek failed: %v", err)
	}

	got, err := a.store.Get("models", mid)
	if err != nil {
		t.Fatal(err)
	}
	if dn := str(got.Data, "display_name"); dn != "DeepSeek-V4.1-Flash-1214" {
		t.Fatalf("expected display_name DeepSeek-V4.1-Flash-1214, got %q", dn)
	}
	if rel := str(got.Data, "released_at"); rel != "2026-12-14" {
		t.Fatalf("expected active checkpoint released_at 2026-12-14, got %q", rel)
	}

	// Verify OpenRouter backfill with an older created timestamp does NOT regress an exact official YYYY-MM-DD date.
	orBody := `{"data":[{"id":"deepseek/deepseek-flash","created":1789021285,"context_length":1048576}]}`
	if _, err := a.enrichCapabilitiesFromOpenRouterBody(orBody, "https://openrouter.ai/api/v1/models", "ev-or"); err != nil {
		t.Fatalf("enrichCapabilitiesFromOpenRouterBody failed: %v", err)
	}
	gotAfterOR, _ := a.store.Get("models", mid)
	if rel := str(gotAfterOR.Data, "released_at"); rel != "2026-12-14" {
		t.Fatalf("expected OpenRouter backfill not to regress exact official date 2026-12-14, got %q", rel)
	}
}

func TestRollingAliasAutoArchiveAcrossMultipleGenerations(t *testing.T) {
	// Verify non-rolling display_name changes never trigger false archiving.
	if isRollingCheckpointUpgrade("claude-sonnet-5-5", "Claude Sonnet 5.5", "Claude 5.5 Sonnet") {
		t.Fatal("human-readable names with spaces must not trigger rolling archive")
	}
	if isRollingCheckpointUpgrade("ERNIE-5.5-Flash-Preview", "ERNIE-5.5-Flash", "ERNIE-5.5-Flash-2026") {
		t.Fatal("prefix truncation of official_id must not trigger rolling archive")
	}
	if !isRollingCheckpointUpgrade("deepseek-flash", "DeepSeek-V4.1-Flash-1017", "DeepSeek-V4.1-Flash-1214") {
		t.Fatal("concrete versioned checkpoint change must trigger rolling archive")
	}

	// Build a clean test app without bundled historical-prices.json so we test pure auto-archiving.
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	seedBaseline1017 := func(target *App) {
		mid := hash(Object{"publisher": "deepseek", "official_id": "deepseek-flash"})
		put(t, target, "models", mid, Object{
			"official_id":     "deepseek-flash",
			"publisher_id":    "deepseek",
			"source_id":       "deepseek",
			"basis":           "official",
			"display_name":    "DeepSeek-V4.1-Flash-1017",
			"released_at":     "2026-09-10",
			"last_seen_at":    "2026-12-06T00:00:00Z",
			"identity_status": "verified",
			"origin":          "collector",
			"status":          "active",
		})
		pid := hash(Object{"source": "deepseek", "model": mid, "basis": "official", "currency": "CNY"})
		put(t, target, "prices", pid, Object{
			"model_id":    mid,
			"provider_id": "deepseek",
			"source_id":   "deepseek",
			"currency":    "CNY",
			"basis":       "official",
			"status":      "verified_structured",
			"origin":      "collector",
			"components": []Object{
				{"dimension": "input", "amount": "2", "unit_size": "1000000", "unit": "token"},
				{"dimension": "output", "amount": "8", "unit_size": "1000000", "unit": "token"},
			},
		})
	}
	seedBaseline1017(a)

	currentVer := "DeepSeek-V4.1-Flash-1214"
	currentPriceIn := "2元"
	currentUpdates := `<html><body>
<h2>Date: 2026-12-14</h2><p>Upgraded deepseek-flash to DeepSeek-V4.1-Flash-1214.</p>
<h2>Date: 2026-10-17</h2><p>Upgraded deepseek-flash to DeepSeek-V4.1-Flash-1017.</p>
<h2>Date: 2026-09-10</h2><p>Launched deepseek-flash.</p>
</body></html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/updates" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(currentUpdates))
			return
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		md := "# 模型 & 价格\n\n| 模型 | 模型 | 模型 | deepseek-flash(1) |\n| --- | --- | --- | --- |\n| 模型版本 | 模型版本 | 模型版本 | " + currentVer + " |\n| 价格(2) | 百万tokens输入 / （缓存未命中） | 高峰时段 | " + currentPriceIn + " |\n| 价格(2) | 百万tokens输出 | 高峰时段 | 8元 |\n"
		_, _ = w.Write([]byte(md))
	}))
	defer srv.Close()

	seedSource := func(target *App) {
		put(t, target, "sources", "deepseek", Object{
			"name":          "DeepSeek",
			"publisher_id":  "deepseek",
			"enabled":       true,
			"pricing":       Object{"urls": []string{srv.URL + "/pricing.md"}},
			"release_dates": Object{"urls": []string{srv.URL + "/updates"}},
			"allowed_hosts": []string{strings.TrimPrefix(srv.URL, "http://")},
		})
	}
	seedSource(a)

	// Generation 1 upgrade: 1017 -> 1214 must auto-archive deepseek-v4.1-flash-1017 with its price and 2026-10-17 date.
	if _, err := a.refreshSource(context.Background(), "gen1", "deepseek"); err != nil {
		t.Fatalf("gen1 refresh failed: %v", err)
	}
	id1017 := hash(Object{"publisher": "deepseek", "official_id": "deepseek-v4.1-flash-1017"})
	m1017, err := a.store.Get("models", id1017)
	if err != nil {
		t.Fatalf("expected deepseek-v4.1-flash-1017 to be auto-archived, got err: %v", err)
	}
	if !boolean(m1017.Data, "legacy") || str(m1017.Data, "archived_from_alias") != "deepseek-flash" {
		t.Fatalf("unexpected archived 1017 metadata: %+v", m1017.Data)
	}
	if rel := str(m1017.Data, "released_at"); rel != "2026-10-17" {
		t.Fatalf("expected archived 1017 released_at=2026-10-17 from changelog, got %q", rel)
	}
	p1017ID := hash(Object{"source": "deepseek", "model": id1017, "basis": "official", "currency": "CNY"})
	if p1017, pErr := a.store.Get("prices", p1017ID); pErr != nil || !boolean(p1017.Data, "legacy") {
		t.Fatalf("expected archived 1017 legacy price, err=%v data=%+v", pErr, p1017.Data)
	}

	// Export Day-1 snapshot (simulating published data branch catalog.json).
	day1Catalog := t.TempDir() + "/day1-catalog.json"
	if _, err := a.ExportMaintainerCatalog(day1Catalog); err != nil {
		t.Fatalf("export day1 catalog failed: %v", err)
	}

	// Generation 2 (fresh ephemeral CI runner starting from old main catalog.json still at 1017,
	// chaining Day-1 data branch snapshot, while live vendor upgrades 1214 -> 0201 with new price 3元).
	b, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	seedBaseline1017(b)
	seedSource(b)
	if err := b.LoadPreviousCatalogSnapshot(day1Catalog); err != nil {
		t.Fatalf("LoadPreviousCatalogSnapshot failed: %v", err)
	}

	currentVer = "DeepSeek-V4.2-Flash-0201"
	currentPriceIn = "3元"
	currentUpdates = `<html><body>
<h2>Date: 2027-02-01</h2><p>Upgraded deepseek-flash to DeepSeek-V4.2-Flash-0201.</p>
<h2>Date: 2026-12-14</h2><p>Upgraded deepseek-flash to DeepSeek-V4.1-Flash-1214.</p>
<h2>Date: 2026-10-17</h2><p>Upgraded deepseek-flash to DeepSeek-V4.1-Flash-1017.</p>
</body></html>`

	if _, err := b.refreshSource(context.Background(), "gen2", "deepseek"); err != nil {
		t.Fatalf("gen2 refresh failed: %v", err)
	}

	// Verify BOTH 1017 and 1214 remain archived as legacy models, while deepseek-flash is now 0201 (2027-02-01).
	if _, err := b.store.Get("models", id1017); err != nil {
		t.Fatalf("expected 1017 preserved via prev-catalog, got %v", err)
	}
	id1214 := hash(Object{"publisher": "deepseek", "official_id": "deepseek-v4.1-flash-1214"})
	m1214, err := b.store.Get("models", id1214)
	if err != nil {
		t.Fatalf("expected 1214 auto-archived on gen2 upgrade, got %v", err)
	}
	if !boolean(m1214.Data, "legacy") || str(m1214.Data, "released_at") != "2026-12-14" {
		t.Fatalf("expected 1214 legacy with released_at=2026-12-14, got %+v", m1214.Data)
	}
	flashID := hash(Object{"publisher": "deepseek", "official_id": "deepseek-flash"})
	mFlash, _ := b.store.Get("models", flashID)
	if str(mFlash.Data, "display_name") != "DeepSeek-V4.2-Flash-0201" || str(mFlash.Data, "released_at") != "2027-02-01" {
		t.Fatalf("expected active deepseek-flash upgraded to 0201 / 2027-02-01, got %+v", mFlash.Data)
	}
}

func TestRefreshSourceDualURLsAndReleaseDatePreservation(t *testing.T) {
	a := testApp(t)
	pricingMarkdown := "| Model | Input | Output |\n| --- | --- | --- |\n| gpt-6-cyber | $2.50 | $10.00 |\n| gpt-4o-mini | $0.15 | $0.60 |\n"
	changelogMarkdown := "## November, 2026\n\n### Nov 5\nFeature · Model: gpt-6-cyber\nReleased `gpt-6-cyber`.\n"
	serveReleaseNotes := true

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pricing.md":
			_, _ = w.Write([]byte(pricingMarkdown))
		case "/changelog.md":
			if serveReleaseNotes {
				_, _ = w.Write([]byte(changelogMarkdown))
			} else {
				_, _ = w.Write([]byte("## November, 2026\n\nNo new models today.\n"))
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	put(t, a, "sources", "openai", Object{
		"name":         "OpenAI",
		"publisher_id": "openai",
		"enabled":      true,
		"pricing":      Object{"urls": []string{server.URL + "/pricing.md"}},
		"release_dates": Object{
			"urls": []string{server.URL + "/changelog.md"},
		},
		"allowed_hosts": []string{strings.TrimPrefix(server.URL, "http://")},
	})

	// Seed an existing official model with an already-known release date that is omitted from changelogMarkdown.
	put(t, a, "models", "m-gpt4o-mini", Object{
		"official_id":  "gpt-4o-mini",
		"display_name": "gpt-4o-mini",
		"publisher_id": "openai",
		"source_id":    "openai",
		"released_at":  "2024-07-18",
		"origin":       "collector",
	})

	if _, err := a.refreshSource(context.Background(), "oai-dual-1", "openai"); err != nil {
		t.Fatalf("first refreshSource failed: %v", err)
	}

	models, _ := a.store.List("models")
	datesByID := map[string]string{}
	for _, m := range models {
		datesByID[str(m.Data, "official_id")] = str(m.Data, "released_at")
	}
	if datesByID["gpt-6-cyber"] != "2026-11-05" {
		t.Fatalf("expected gpt-6-cyber released_at=2026-11-05 from changelog, got %q", datesByID["gpt-6-cyber"])
	}
	if datesByID["gpt-4o-mini"] != "2024-07-18" {
		t.Fatalf("expected pre-existing gpt-4o-mini released_at=2024-07-18 preserved, got %q", datesByID["gpt-4o-mini"])
	}

	src, err := a.store.Get("sources", "openai")
	if err != nil {
		t.Fatal(err)
	}
	roleCounts := map[string]int{}
	for _, ev := range array(src.Data, "latest_evidence") {
		if evObj, ok := ev.(map[string]any); ok {
			roleCounts[str(evObj, "role")]++
		}
	}
	if roleCounts["pricing"] == 0 || roleCounts["release_dates"] == 0 {
		t.Fatalf("expected latest_evidence for both pricing and release_dates roles, got %v", roleCounts)
	}

	// Second refresh without gpt-6-cyber in changelog must preserve gpt-6-cyber's released_at.
	serveReleaseNotes = false
	if _, err := a.refreshSource(context.Background(), "oai-dual-2", "openai"); err != nil {
		t.Fatalf("second refreshSource failed: %v", err)
	}
	modelsAfter, _ := a.store.List("models")
	for _, m := range modelsAfter {
		if str(m.Data, "official_id") == "gpt-6-cyber" && str(m.Data, "released_at") != "2026-11-05" {
			t.Fatalf("expected gpt-6-cyber released_at preserved across incremental refresh, got %q", str(m.Data, "released_at"))
		}
	}
}
