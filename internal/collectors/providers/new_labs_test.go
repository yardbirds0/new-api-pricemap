package providers

import (
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"new-api-pricemap/internal/collectors"
)

func TestThinkingMachinesParse(t *testing.T) {
	p := &ThinkingMachinesProvider{}

	serverlessJSON := `[
		{"name":"Inkling-Small","tinker_id":"thinkingmachines/Inkling-Small:peft:262144:sampling-nvfp4","input":"$0.30","cached_input":"$0.06","output":"$1.20"},
		{"name":"Inkling","tinker_id":"thinkingmachines/Inkling:peft:262144:sampling-nvfp4","input":"$1.00","cached_input":"$0.17","output":"$4.05"}
	]`
	m1, err := p.Parse(serverlessJSON, "https://tinker-docs.thinkingmachines.ai/tinker/serverless.json")
	if err != nil {
		t.Fatalf("serverless parse failed: %v", err)
	}
	if len(m1) != 2 || m1[0].OfficialID != "Inkling-Small" || m1[1].OfficialID != "Inkling" {
		t.Fatalf("unexpected serverless models: %+v", m1)
	}

	modelsJSON := `[
		{"name":"Inkling 2 Mini (free)","tinker_id":"thinkingmachines/Inkling-2-Mini:peft:65536:free","prefill":"$0.00","cached_prefill":"$0.00","sample":"$0.00"},
		{"name":"Inkling 2 Mini (64K train / 1M sample)","tinker_id":"thinkingmachines/Inkling-2-Mini","prefill":"$0.15","cached_prefill":"$0.015","sample":"$0.50"},
		{"name":"Inkling 2 Mini (256K train / 1M sample)","tinker_id":"thinkingmachines/Inkling-2-Mini:peft:262144","prefill":"$0.15","cached_prefill":"$0.015","sample":"$0.50"},
		{"name":"Inkling 2 Small (64K train / 1M sample)","tinker_id":"thinkingmachines/Inkling-2-Small","prefill":"$0.30","cached_prefill":"$0.03","sample":"$1.00"},
		{"name":"Qwen3-32B","tinker_id":"Qwen/Qwen3-32B","prefill":"$0.10","sample":"$0.30"}
	]`
	m2, err := p.Parse(modelsJSON, "https://tinker-docs.thinkingmachines.ai/tinker/models.json")
	if err != nil {
		t.Fatalf("models parse failed: %v", err)
	}
	if len(m2) != 2 {
		t.Fatalf("expected 2 first-party non-free models, got %d: %+v", len(m2), m2)
	}
	if m2[0].OfficialID != "Inkling-2-Mini" || m2[0].Components[0].Amount != "0.15" || m2[0].Components[1].Amount != "0.50" {
		t.Fatalf("unexpected Inkling-2-Mini: %+v", m2[0])
	}
}

func TestSakanaParse(t *testing.T) {
	p := &SakanaProvider{}
	html := `
	<h4>Fugu</h4>
	<p>Fixed rates. Applies to <code>fugu</code> only.</p>
	<table><thead><tr><th>Token type</th><th>Input context below 272K</th><th>Input context 272K or above</th></tr></thead>
	<tbody><tr><th>Input</th><td>$5.00</td><td>$7.00</td></tr><tr><th>Cached input</th><td>$0.25</td><td>$0.35</td></tr><tr><th>Output</th><td>$25.00</td><td>$35.00</td></tr></tbody></table>
	<h4>Fugu Ultra</h4>
	<p>Fixed pricing for <code>fugu-ultra-v2.0</code> per 1M tokens.</p>
	<table><thead><tr><th>Token type</th><th>Standard price</th><th>Context &gt; 272K</th></tr></thead>
	<tbody><tr><th>Input</th><td>$5</td><td>$10</td></tr><tr><th>Output</th><td>$30</td><td>$45</td></tr><tr><th>Cached input</th><td>$0.50</td><td>$1.00</td></tr></tbody></table>
	<h4>Fugu Max</h4>
	<p>Fixed pricing for <code>fugu-max-v1.0</code> per 1M tokens.</p>
	<table><thead><tr><th>Token type</th><th>Price</th></tr></thead>
	<tbody><tr><th>Input</th><td>$2</td></tr><tr><th>Output</th><td>$6</td></tr><tr><th>Cached input</th><td>$0.25</td></tr></tbody></table>
	<h4>sakana-namazu-v1.0</h4>
	<table><thead><tr><th>Token type</th><th>Price</th></tr></thead>
	<tbody><tr><th>Input</th><td>$1.90</td></tr><tr><th>Output</th><td>$6.00</td></tr><tr><th>Cached input</th><td>$0.30</td></tr></tbody></table>
	<h3>Subscription Plan</h3>
	<table><thead><tr><th>Plan</th><th>Price</th></tr></thead><tbody><tr><td>Standard</td><td>$20/month</td></tr></tbody></table>
	`
	models, err := p.Parse(html, "https://console.sakana.ai/pricing")
	if err != nil {
		t.Fatalf("sakana parse failed: %v", err)
	}
	if len(models) != 4 {
		t.Fatalf("expected 4 sakana models, got %d: %+v", len(models), models)
	}
	byID := map[string]map[string]string{}
	for _, m := range models {
		byID[m.OfficialID] = map[string]string{}
		for _, c := range m.Components {
			byID[m.OfficialID][c.Dimension] = c.Amount
		}
	}
	if byID["fugu-ultra-v2.0"]["input"] != "5" || byID["fugu-ultra-v2.0"]["output"] != "30" || byID["fugu-ultra-v2.0"]["cache_read"] != "0.50" {
		t.Fatalf("unexpected fugu-ultra-v2.0: %+v", byID["fugu-ultra-v2.0"])
	}
	if byID["sakana-namazu-v1.0"]["input"] != "1.90" || byID["sakana-namazu-v1.0"]["output"] != "6.00" {
		t.Fatalf("unexpected sakana-namazu-v1.0: %+v", byID["sakana-namazu-v1.0"])
	}
}

func TestLiquidParse(t *testing.T) {
	p := &LiquidProvider{}
	html := `<div>Hosted API</div><div>Pay per token</div>
	<div>d1.1</div><div>Input</div><div>$0.02</div><div>/ MTok</div><div>Output</div><div>$0.00</div><div>/ MTok</div>
	<div>d1.2</div><div>Input</div><div>$0.02</div><div>/ MTok</div><div>Output</div><div>$0.00</div><div>/ MTok</div>
	<div>LFM3-1.7B</div><div>Input</div><div>$0.08</div><div>/ MTok</div><div>cached</div><div>$0.02</div><div>Output</div><div>$0.20</div><div>/ MTok</div>
	<div>LFM3-Audio-2B</div><div>Text</div><div>Input</div><div>$0.10</div><div>cached</div><div>$0.02</div><div>Output</div><div>$1.00</div><div>Audio</div><div>Input</div><div>$2.00</div><div>Output</div><div>$10.00</div>
	<div>The price is the same wherever you call our models from.</div>`
	models, err := p.Parse(html, "https://www.liquid.ai/pricing")
	if err != nil {
		t.Fatalf("liquid parse failed: %v", err)
	}
	if len(models) != 4 {
		t.Fatalf("expected 4 liquid models, got %d: %+v", len(models), models)
	}
	if !models[0].Legacy || models[0].OfficialID != "d1.1" {
		t.Fatalf("expected d1.1 legacy=true, got %+v", models[0])
	}
	if models[1].Legacy || models[1].OfficialID != "d1.2" {
		t.Fatalf("expected d1.2 active, got %+v", models[1])
	}
	if models[3].OfficialID != "lfm3-audio-2b" || models[3].Components[0].Amount != "0.10" || models[3].Components[1].Amount != "1.00" {
		t.Fatalf("expected lfm3-audio-2b primary text rates 0.10/1.00, got %+v", models[3])
	}
}

func TestAmazonErgoParse(t *testing.T) {
	p := &AmazonNovaProvider{}
	body := `{
		"products": {
			"SKU1": {"attributes": {"model": "Amazon Ergo 1.0", "usagetype": "USE1-amazon.ergo-1.0-mantle-input-tokens-global-standard"}},
			"SKU2": {"attributes": {"model": "Amazon Ergo 1.0", "usagetype": "USE1-amazon.ergo-1.0-mantle-output-tokens-global-standard"}},
			"SKU3": {"attributes": {"model": "Amazon Ergo 1.0", "usagetype": "USE1-amazon.ergo-1.0-mantle-cache-read-tokens-global-standard"}},
			"SKU4": {"attributes": {"model": "Amazon Ergo 1.0", "usagetype": "USE1-amazon.ergo-1.0-mantle-cache-write-tokens-30m-global-standard"}},
			"SKU5": {"attributes": {"model": "Amazon Ergo 1.0", "usagetype": "USE1-amazon.ergo-1.0-mantle-input-tokens-standard"}}
		},
		"terms": {
			"OnDemand": {
				"SKU1": {"O1": {"priceDimensions": {"D1": {"unit": "1K tokens", "pricePerUnit": {"USD": "0.0010000000"}}}}},
				"SKU2": {"O2": {"priceDimensions": {"D2": {"unit": "1K tokens", "pricePerUnit": {"USD": "0.0030000000"}}}}},
				"SKU3": {"O3": {"priceDimensions": {"D3": {"unit": "1K tokens", "pricePerUnit": {"USD": "0.0000300000"}}}}},
				"SKU4": {"O4": {"priceDimensions": {"D4": {"unit": "1K tokens", "pricePerUnit": {"USD": "0.0012500000"}}}}},
				"SKU5": {"O5": {"priceDimensions": {"D5": {"unit": "1K tokens", "pricePerUnit": {"USD": "0.0011000000"}}}}}
			}
		}
	}`
	models, err := p.Parse(body, "https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonBedrock/current/us-east-1/index.json")
	if err != nil {
		t.Fatalf("amazon ergo parse failed: %v", err)
	}
	if len(models) != 1 || models[0].OfficialID != "amazon.ergo-1.0" {
		t.Fatalf("expected amazon.ergo-1.0, got %+v", models)
	}
	got := map[string]string{}
	for _, c := range models[0].Components {
		got[c.Dimension] = c.Amount
	}
	if got["input"] != "1" || got["output"] != "3" || got["cache_read"] != "0.03" || got["cache_write"] != "1.25" {
		t.Fatalf("unexpected amazon.ergo-1.0 rates: %+v", got)
	}
}

func TestNewLabsLiveSources(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_LIVE_SOURCES=1 to verify live official pages")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	fetch := func(u string) string {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("GET %s failed: %v", u, err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s status=%d", u, resp.StatusCode)
		}
		return string(b)
	}

	checks := []struct {
		p       collectors.Provider
		minWant int
	}{
		{&ThinkingMachinesProvider{}, 4},
		{&SakanaProvider{}, 4},
		{&LiquidProvider{}, 7},
		{&AmazonNovaProvider{}, 11},
	}
	for _, tc := range checks {
		seen := map[string]collectors.ExtractedModel{}
		for _, u := range tc.p.DefaultURLs() {
			body := fetch(u)
			ms, err := tc.p.Parse(body, u)
			if err != nil {
				t.Fatalf("%s (%s) parse error: %v", tc.p.ID(), u, err)
			}
			for _, m := range ms {
				if _, ok := seen[m.OfficialID]; !ok {
					seen[m.OfficialID] = m
				}
			}
		}
		t.Logf("[%s] live extracted %d unique models:", tc.p.ID(), len(seen))
		for id, m := range seen {
			t.Logf("  %s (legacy=%v) comps=%+v", id, m.Legacy, m.Components)
		}
		if len(seen) < tc.minWant {
			t.Fatalf("[%s] expected >= %d models, got %d", tc.p.ID(), tc.minWant, len(seen))
		}
		if tc.p.ID() == "amazon-nova" {
			if _, ok := seen["amazon.ergo-1.0"]; !ok {
				t.Fatalf("[amazon-nova] expected live amazon.ergo-1.0 to be extracted")
			}
		}
	}
}
