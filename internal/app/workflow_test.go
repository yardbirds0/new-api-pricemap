package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeneratedAliasKeepsIdentityAndSavedRule(t *testing.T) {
	a := salesFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"data":{"items":[{"id":2,"name":"Premium","status":1,"models":"service--ch2","model_mapping":"{\"service--ch2\":\"author/model-v2\"}"}],"total":1}}`))
	}))
	defer server.Close()
	i, _ := a.store.Get("instances", "i")
	i.Data["base_url"] = server.URL
	i.Data["admin_secret_ref"] = "pat"
	a.store.Put(i.Kind, i.ID, i.Data, i.Version)
	a.store.SaveSecret("pat", "fake")
	put(t, a, "changes", "applied", Object{"instance_id": "i", "status": "applied", "sales_plan": Object{"rows": []Object{{"channel_id": "2", "status": "ready", "alias": "service--ch2", "downstream_model": "service", "offering_id": "o2"}}}})
	if _, e := a.syncChannels(context.Background(), "test-sync", "i"); e != nil {
		t.Fatal(e)
	}
	offers, _ := a.store.List("offerings")
	var generated Resource
	for _, o := range offers {
		if str(o.Data, "downstream_model") == "service--ch2" {
			generated = o
		}
	}
	if str(generated.Data, "model_id") != "m" || str(generated.Data, "pricing_origin_model") != "service" {
		t.Fatal(generated)
	}
	spec := Object{"instance_id": "i", "default": Object{"mode": "keep"}, "rules": []Object{{"channel_id": "2", "downstream_model": "service", "mode": "markup", "multiplier": "1.5"}}}
	p, e := a.buildSalesPlan(spec)
	if e != nil || integer(p, "ready") != 1 {
		t.Fatal(p, e)
	}
	if str(planRow(t, p, generated.ID), "alias") != "service--ch2" {
		t.Fatal("second calculation changed alias", p)
	}
}

func TestAgentRejectsWrongFrontendContract(t *testing.T) {
	a := testApp(t)
	w := request(t, a, "POST", "/api/v1/jobs", Object{"type": "agent", "input": Object{"agent_config_id": "x", "prompt": "hello"}}, "")
	if w.Code != 400 || !strings.Contains(w.Body.String(), "config_id") {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestMatchingDeduplicatesSourcesAndPreservesManualChoice(t *testing.T) {
	a := testApp(t)
	put(t, a, "models", "a", Object{"official_id": "model-v2", "publisher_id": "author", "source_id": "reseller"})
	put(t, a, "models", "b", Object{"official_id": "model-v2", "publisher_id": "author", "source_id": "author"})
	put(t, a, "models", "other", Object{"official_id": "other", "publisher_id": "author"})
	put(t, a, "offerings", "o", Object{"upstream_model": "model-v2", "downstream_model": "expensive"})
	put(t, a, "offerings", "manual", Object{"upstream_model": "model-v2", "model_id": "other", "mapping_origin": "manual"})
	put(t, a, "offerings", "suffix", Object{"upstream_model": "model-v2-preview"})
	if _, e := a.matchOfferings(Object{"apply_exact": true}); e != nil {
		t.Fatal(e)
	}
	o, _ := a.store.Get("offerings", "o")
	if str(o.Data, "model_id") != "b" {
		t.Fatal(o)
	}
	m, _ := a.store.Get("offerings", "manual")
	if str(m.Data, "model_id") != "other" {
		t.Fatal(m)
	}
	s, _ := a.store.Get("offerings", "suffix")
	if str(s.Data, "model_id") != "" {
		t.Fatal(s)
	}
}

func TestExplicitProviderNameConnectsSourceIdentities(t *testing.T) {
	a := testApp(t)
	put(t, a, "models", "catalog", Object{"publisher_id": "author", "official_id": "author/model-v2", "source_id": "reseller-b"})
	put(t, a, "models", "sku", Object{"publisher_id": "author", "official_id": "author/sku-2026", "provider_model_id": "author/model-v2", "source_id": "reseller-a"})
	put(t, a, "models", "version", Object{"publisher_id": "author", "official_id": "author/model-v2-preview", "source_id": "reseller-a"})
	put(t, a, "models", "unconfirmed", Object{"publisher_id": "author", "official_id": "author/model-v2", "identity_status": "provider_id_only"})
	put(t, a, "offerings", "o", Object{"upstream_model": "author/model-v2"})
	r, e := a.matchOfferings(Object{"apply_exact": true})
	if e != nil {
		t.Fatal(e)
	}
	items := array(r.(Object), "items")
	if str(Object(items[0].(map[string]any)), "status") != "exact_unique" {
		t.Fatal(r)
	}
	models, _ := a.store.List("models")
	canonical, _ := canonicalModels(models)
	if len(canonical) != 3 {
		t.Fatal("unproven version or provider identity merged", canonical)
	}
}

func TestChannelSyncRetainsDownstreamAndActualTarget(t *testing.T) {
	a := testApp(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, Object{"success": true, "data": Object{"items": []Object{{"id": 2, "status": 1, "models": "premium,plain", "model_mapping": "{\"premium\":\"author/model-v2\"}"}}, "total": 1}})
	}))
	defer server.Close()
	key := "test-admin"
	e := a.store.SaveSecret(key, "test-value")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a, "instances", "i", Object{"base_url": server.URL, "admin_secret_ref": key})
	_, e = a.syncChannels(context.Background(), "", "i")
	if e != nil {
		t.Fatal(e)
	}
	o, _ := a.store.Get("offerings", hash(Object{"instance": "i", "channel": "2", "model": "premium"}))
	if str(o.Data, "downstream_model") != "premium" || str(o.Data, "upstream_model") != "author/model-v2" || !boolean(o.Data, "enabled_in_channel") {
		t.Fatal(o)
	}
}
