package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func siteMappingFixture(t *testing.T) (*App, *Object, *int) {
	a := testApp(t)
	channel := Object{"id": 2, "status": 1, "name": "Channel", "models": "site-old,other", "model_mapping": encoded(Object{"site-old": "provider/model", "other": "different"})}
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			respond(w, 200, Object{"success": true, "data": channel})
			return
		}
		writes++
		var d Object
		json.NewDecoder(r.Body).Decode(&d)
		for k, v := range d {
			channel[k] = v
		}
		respond(w, 200, Object{"success": true})
	}))
	t.Cleanup(server.Close)
	a.store.SaveSecret("pat", "test-value")
	put(t, a, "instances", "i", Object{"base_url": server.URL, "admin_secret_ref": "pat", "allow_legacy_writes": true})
	put(t, a, "offerings", "o", Object{"instance_id": "i", "channel_id": "2", "downstream_model": "site-old", "upstream_model": "provider/model", "enabled_in_channel": true})
	return a, &channel, &writes
}
func mappingSpec() Object {
	return Object{"instance_id": "i", "keep_original": false, "expected_versions": Object{"o": 1}, "routes": []Object{{"offering_id": "o", "downstream_model": "unified", "upstream_model": "provider/model"}}}
}

func TestSiteMappingPreviewApplyAndRollback(t *testing.T) {
	a, channel, writes := siteMappingFixture(t)
	response := request(t, a, "POST", "/api/v1/catalog/site-mapping-preview", mappingSpec(), "")
	if response.Code != 200 {
		t.Fatal(response.Code, response.Body.String())
	}
	var plan Resource
	json.Unmarshal(response.Body.Bytes(), &plan)
	if *writes != 0 || len(array(plan.Data, "operations")) != 3 || len(array(object(plan.Data, "site_mapping"), "rows")) != 1 {
		t.Fatal(plan, writes)
	}
	if _, e := a.applyChange(context.Background(), "apply", plan.ID, false); e != nil {
		t.Fatal(e)
	}
	mapping, _ := parseChannelMapping((*channel)["model_mapping"])
	if str(mapping, "unified") != "provider/model" || strings.Contains(str(*channel, "models"), "site-old") || str(mapping, "other") != "different" {
		t.Fatal(channel)
	}
	if _, e := a.applyChange(context.Background(), "rollback", plan.ID, true); e != nil {
		t.Fatal(e)
	}
	mapping, _ = parseChannelMapping((*channel)["model_mapping"])
	if str(mapping, "unified") != "" || !strings.Contains(str(*channel, "models"), "site-old") || strings.Contains(str(*channel, "models"), "unified") {
		t.Fatal(channel)
	}
}
func TestSiteMappingExplicitSameNameWhenUnmapped(t *testing.T) {
	a, channel, _ := siteMappingFixture(t)
	(*channel)["models"] = "deepseek-flash"
	(*channel)["model_mapping"] = ""
	offer, _ := a.store.Get("offerings", "o")
	offer.Data["downstream_model"] = "deepseek-flash"
	offer.Data["upstream_model"] = "deepseek-flash"
	updated, e := a.store.Put(offer.Kind, offer.ID, offer.Data, offer.Version)
	if e != nil {
		t.Fatal(e)
	}
	spec := Object{
		"instance_id":       "i",
		"keep_original":     false,
		"expected_versions": Object{"o": updated.Version},
		"routes":            []Object{{"offering_id": "o", "downstream_model": "deepseek-flash", "upstream_model": "deepseek-flash"}},
	}
	plan, e := a.previewSiteMapping(context.Background(), spec)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := a.applyChange(context.Background(), "apply", plan.ID, false); e != nil {
		t.Fatal(e)
	}
	mapping, _ := parseChannelMapping((*channel)["model_mapping"])
	if str(mapping, "deepseek-flash") != "deepseek-flash" {
		t.Fatal("expected explicit mapping to be persisted", channel)
	}
}
func TestSiteMappingRejectsWrongScopeAndConflicts(t *testing.T) {
	for _, kind := range []string{"other-site", "discovered", "version", "remote-drift", "occupied"} {
		t.Run(kind, func(t *testing.T) {
			a, channel, writes := siteMappingFixture(t)
			spec := mappingSpec()
			offer, _ := a.store.Get("offerings", "o")
			switch kind {
			case "other-site":
				offer.Data["instance_id"] = "another"
			case "discovered":
				offer.Data["enabled_in_channel"] = false
			case "version":
				object(spec, "expected_versions")["o"] = 100
			case "remote-drift":
				(*channel)["model_mapping"] = encoded(Object{"site-old": "changed"})
			case "occupied":
				spec["routes"] = []Object{{"offering_id": "o", "downstream_model": "other", "upstream_model": "provider/model"}}
			}
			if kind == "other-site" || kind == "discovered" {
				updated, e := a.store.Put(offer.Kind, offer.ID, offer.Data, offer.Version)
				if e != nil {
					t.Fatal(e)
				}
				object(spec, "expected_versions")["o"] = updated.Version
			}
			if _, e := a.previewSiteMapping(context.Background(), spec); e == nil {
				t.Fatal("invalid plan accepted", kind)
			}
			if *writes != 0 {
				t.Fatal("preview wrote to remote")
			}
		})
	}
}
func TestMatchConfiguredSiteModelsOnly(t *testing.T) {
	a := testApp(t)
	put(t, a, "models", "m", Object{"publisher_id": "author", "official_id": "provider/model"})
	put(t, a, "channels", "c", Object{"instance_id": "i", "id": 2, "models": "live", "present_remotely": true})
	for n, name := range []string{"live", "scan", "deleted", "other-site"} {
		instance := "i"
		if name == "other-site" {
			instance = "elsewhere"
		}
		put(t, a, "offerings", fmt.Sprint(n), Object{"instance_id": instance, "channel_id": "2", "downstream_model": name, "upstream_model": "provider/model", "enabled_in_channel": name != "scan"})
	}
	result, e := a.matchOfferings(Object{"instance_id": "i", "configured_only": true, "apply_exact": true})
	if e != nil {
		t.Fatal(e)
	}
	if len(array(result.(Object), "items")) != 1 {
		t.Fatal(result)
	}
	for _, id := range []string{"1", "2", "3"} {
		o, _ := a.store.Get("offerings", id)
		if str(o.Data, "model_id") != "" {
			t.Fatal("changed non-site offering", o)
		}
	}
}

func TestSiteMappingAllowsAndMigratesAgentConfigsOnApplyAndRollback(t *testing.T) {
	a, _, _ := siteMappingFixture(t)
	put(t, a, "agent-configs", "cfg-pro", Object{
		"name":        "Channel · site-old",
		"instance_id": "i",
		"channel_id":  "2",
		"model":       "site-old",
	})
	put(t, a, "agent-configs", "cfg-other", Object{
		"name":        "Channel · other",
		"instance_id": "i",
		"channel_id":  "2",
		"model":       "other",
	})

	plan, e := a.previewSiteMapping(context.Background(), mappingSpec())
	if e != nil {
		t.Fatalf("expected previewSiteMapping to allow model referenced by agent-configs, got: %v", e)
	}

	// Before apply, agent-config still points to site-old
	cfgBefore, _ := a.store.Get("agent-configs", "cfg-pro")
	if str(cfgBefore.Data, "model") != "site-old" {
		t.Fatalf("expected site-old before apply, got %v", cfgBefore.Data)
	}

	// Apply migrates cfg-pro in place (keeping ID "cfg-pro") and leaves cfg-other untouched
	if _, e := a.applyChange(context.Background(), "apply-job", plan.ID, false); e != nil {
		t.Fatalf("applyChange failed: %v", e)
	}
	cfgApplied, _ := a.store.Get("agent-configs", "cfg-pro")
	if str(cfgApplied.Data, "model") != "unified" || str(cfgApplied.Data, "name") != "Channel · unified" {
		t.Fatalf("expected agent-config to migrate to unified, got %v", cfgApplied.Data)
	}
	cfgOther, _ := a.store.Get("agent-configs", "cfg-other")
	if str(cfgOther.Data, "model") != "other" {
		t.Fatalf("unexpected change to unrelated agent-config: %v", cfgOther.Data)
	}

	// Rollback restores cfg-pro back to site-old
	if _, e := a.applyChange(context.Background(), "rollback-job", plan.ID, true); e != nil {
		t.Fatalf("rollback failed: %v", e)
	}
	cfgRolledBack, _ := a.store.Get("agent-configs", "cfg-pro")
	if str(cfgRolledBack.Data, "model") != "site-old" || str(cfgRolledBack.Data, "name") != "Channel · site-old" {
		t.Fatalf("expected agent-config to restore back to site-old on rollback, got %v", cfgRolledBack.Data)
	}
}
