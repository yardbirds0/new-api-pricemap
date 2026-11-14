package app

import "testing"

func salesFixture(t *testing.T) *App {
	a := testApp(t)
	put(t, a, "instances", "i", Object{"base_url": "https://example.invalid"})
	put(t, a, "models", "m", Object{"official_id": "model-v2", "publisher_id": "author", "source_id": "author"})
	price := testPrice()
	price["provider_id"] = "author"
	put(t, a, "prices", "p", price)
	for _, cid := range []string{"1", "2"} {
		put(t, a, "channels", "i:"+cid, Object{"id": cid, "instance_id": "i", "status": 1, "models": "service", "model_mapping": "{\"service\":\"author/model-v2\"}", "present_remotely": true})
		put(t, a, "offerings", "o"+cid, Object{"instance_id": "i", "channel_id": cid, "downstream_model": "service", "upstream_model": "author/model-v2", "model_id": "m", "enabled_in_channel": true, "status": "mapped"})
	}
	return a
}
func planSpec() Object {
	return Object{"instance_id": "i", "default": Object{"mode": "markup", "multiplier": "1"}}
}
func planRow(t *testing.T, p Object, id string) Object {
	t.Helper()
	for _, r := range array(p, "rows") {
		o := Object(r.(map[string]any))
		if str(o, "offering_id") == id {
			return o
		}
	}
	t.Fatal("row missing")
	return nil
}

func TestSalesPlanPremiumChannelUsesOwnAlias(t *testing.T) {
	a := salesFixture(t)
	spec := planSpec()
	spec["rules"] = []Object{{"channel_id": "2", "mode": "markup", "multiplier": "1.5"}}
	p, e := a.buildSalesPlan(spec)
	if e != nil {
		t.Fatal(e)
	}
	normal, premium := planRow(t, p, "o1"), planRow(t, p, "o2")
	if str(normal, "alias") != "service" || str(premium, "alias") != "service--ch2" {
		t.Fatal(p)
	}
	if str(object(normal, "pricing"), "ModelRatio") != "1" || str(object(premium, "pricing"), "ModelRatio") != "1.5" {
		t.Fatal(p)
	}
	if str(object(premium, "pricing"), "CompletionRatio") != "4" || str(object(premium, "pricing"), "CacheRatio") != "0.1" {
		t.Fatal(premium)
	}
	if len(array(p, "operations")) != 4 {
		t.Fatal(p)
	}
	found := false
	for _, r := range array(p, "operations") {
		op := Object(r.(map[string]any))
		if str(op, "target") == "channel_models" && str(op, "channel_id") == "2" && op["value"] == false {
			found = true
		}
	}
	if !found {
		t.Fatal("premium channel still serves old cheaper alias")
	}
}
func TestSalesPlanRetainsExcludedPeerPrice(t *testing.T) {
	for _, mode := range []string{"keep", "exclude"} {
		t.Run(mode, func(t *testing.T) {
			a := salesFixture(t)
			spec := planSpec()
			spec["rules"] = []Object{{"channel_id": "2", "mode": mode}}
			p, e := a.buildSalesPlan(spec)
			if e != nil {
				t.Fatal(e)
			}
			if str(planRow(t, p, "o1"), "alias") != "service--ch1" || str(planRow(t, p, "o2"), "status") != "skipped" {
				t.Fatal(p)
			}
			for _, r := range array(p, "operations") {
				op := Object(r.(map[string]any))
				if str(op, "target") == "model_pricing" && str(op, "model") == "service" {
					t.Fatal("overwrites retained global price")
				}
			}
		})
	}
}
func TestSalesPlanFixedUnknownAndDisabled(t *testing.T) {
	a := salesFixture(t)
	o, _ := a.store.Get("offerings", "o1")
	delete(o.Data, "model_id")
	a.store.Put(o.Kind, o.ID, o.Data, o.Version)
	c, _ := a.store.Get("channels", "i:2")
	c.Data["status"] = 2
	a.store.Put(c.Kind, c.ID, c.Data, c.Version)
	spec := planSpec()
	spec["rules"] = []Object{{"channel_id": "1", "mode": "fixed", "input_usd": "0.123456789012", "output_usd": "0"}}
	p, e := a.buildSalesPlan(spec)
	if e != nil {
		t.Fatal(e)
	}
	if integer(p, "ready") != 1 || integer(p, "skipped") != 1 || str(object(planRow(t, p, "o1"), "pricing"), "ModelRatio") != "0.061728394506" {
		t.Fatal(p)
	}
	spec["rules"] = []Object{}
	p, e = a.buildSalesPlan(spec)
	if e != nil || integer(p, "blocked") != 1 {
		t.Fatal(p, e)
	}
}
func TestSalesRulePrecedenceAndConflicts(t *testing.T) {
	spec := Object{"default": Object{"mode": "keep"}, "rules": []Object{
		{"channel_id": "1", "mode": "exclude"}, {"model_id": "m", "mode": "fixed"}, {"channel_id": "1", "model_id": "m", "mode": "markup"},
	}}
	r, _, e := salesRule(spec, Object{"channel_id": "1", "model_id": "m"})
	if e != nil || str(r, "mode") != "markup" {
		t.Fatal(r, e)
	}
	spec["rules"] = []Object{{"channel_id": "1", "mode": "keep"}, {"channel_id": "1", "mode": "exclude"}}
	_, _, e = salesRule(spec, Object{"channel_id": "1"})
	if e == nil {
		t.Fatal("conflicting rules accepted")
	}
}
func TestSalesPlanVersionProtectsSources(t *testing.T) {
	a := salesFixture(t)
	p, e := a.buildSalesPlan(planSpec())
	if e != nil {
		t.Fatal(e)
	}
	price, _ := a.store.Get("prices", "p")
	a.store.Put(price.Kind, price.ID, price.Data, price.Version)
	if e := a.checkPriceVersion(p); e != ErrConflict {
		t.Fatal(e)
	}
}
func TestSalesPlanUnknownCurrencyNeedsExplicitFX(t *testing.T) {
	a := salesFixture(t)
	price, _ := a.store.Get("prices", "p")
	price.Data["currency"] = "CNY"
	a.store.Put(price.Kind, price.ID, price.Data, price.Version)
	spec := planSpec()
	p, e := a.buildSalesPlan(spec)
	if e != nil || integer(p, "blocked") != 2 {
		t.Fatal(p, e)
	}
	spec["default"] = Object{"mode": "markup", "multiplier": "1.5", "usd_per_currency": "0.14"}
	p, e = a.buildSalesPlan(spec)
	if e != nil || integer(p, "ready") != 2 || str(object(planRow(t, p, "o1"), "pricing"), "ModelRatio") != "0.21" {
		t.Fatal(p, e)
	}
}

func TestSalesPlanInactivePeersDoNotForceAlias(t *testing.T) {
	a := salesFixture(t)
	// Channel 2 is disabled (status=2)
	c2, _ := a.store.Get("channels", "i:2")
	c2.Data["status"] = 2
	a.store.Put(c2.Kind, c2.ID, c2.Data, c2.Version)
	// Channel 8 was deleted remotely (present_remotely=false) while its locked offering remained enabled_in_channel=true
	put(t, a, "channels", "i:8", Object{"id": "8", "instance_id": "i", "status": 1, "models": "service", "present_remotely": false})
	put(t, a, "offerings", "o8", Object{"instance_id": "i", "channel_id": "8", "downstream_model": "service", "upstream_model": "author/model-v2", "model_id": "m", "enabled_in_channel": true, "locked": true, "status": "mapped"})

	p, e := a.buildSalesPlan(planSpec())
	if e != nil {
		t.Fatal(e)
	}
	r1 := planRow(t, p, "o1")
	if str(r1, "status") != "ready" || str(r1, "alias") != "service" {
		t.Fatalf("expected active channel 1 to keep plain alias 'service', got %v", r1)
	}
	if len(array(p, "operations")) != 1 {
		t.Fatalf("expected only 1 model_pricing op without channel rename ops, got %v", p["operations"])
	}
}
