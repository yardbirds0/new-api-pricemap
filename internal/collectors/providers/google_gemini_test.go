package providers

import (
	"testing"

	"new-api-pricemap/internal/collectors"
)

func TestGoogleGeminiParseHTMLTableAndLegacyMarkdoc(t *testing.T) {
	p := &GoogleGeminiProvider{}

	htmlDoc := `# Gemini Developer API pricing

## Gemini 4 Carbon {#gemini-4-carbon}

*` + "[`gemini-4-carbon`](/docs/models/gemini-4-carbon)" + `*

Standard

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Not available</th><th>$4.00</th></tr>
<tr><td>Output price (including thinking tokens)</td><td>Not available</td><td>$20.00</td></tr>
<tr><td>Context caching price</td><td>Not available</td><td>$0.20
Implicit caching only (explicit caching is not supported).</td></tr>
</tbody>
</table>

Batch

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Not available</th><th>$2.00</th></tr>
<tr><td>Output price (including thinking tokens)</td><td>Not available</td><td>$10.00</td></tr>
</tbody>
</table>

## Gemini 3.8 Flash {#gemini-3.8-flash}

*` + "[`gemini-3.8-flash`](/docs/models/gemini-3.8-flash)" + `*

Standard

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Free of charge</th><th>$0.75 through December 31, 2026.
$1.50 starting January 1, 2027.</th></tr>
<tr><td>Output price (including thinking tokens)</td><td>Free of charge</td><td>$3.75 through December 31, 2026.
$7.50 starting January 1, 2027.</td></tr>
<tr><td>Context caching price</td><td>Free of charge</td><td>$0.075 through December 31, 2026.
$0.15 starting January 1, 2027.
$0.50 / 1,000,000 tokens per hour (storage price) through December 31, 2026.</td></tr>
</tbody>
</table>

## Gemini 3.1 Pro Preview {#gemini-3.1-pro-preview}

*` + "[`gemini-3.1-pro-preview`](/docs/models/gemini-3.1-pro-preview) and\n[`gemini-3.1-pro-preview-customtools`](/docs/models/gemini-3.1-pro-preview#gemini-31-pro-preview-customtools)" + `*

Standard

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Not available</th><th>$2.00, prompts <= 200k tokens
$4.00, prompts > 200k tokens</th></tr>
<tr><td>Output price (including thinking tokens)</td><td>Not available</td><td>$12.00, prompts <= 200k tokens
$18.00, prompts > 200k</td></tr>
<tr><td>Context caching price</td><td>Not available</td><td>$0.20, prompts <= 200k tokens
$4.50 / 1,000,000 tokens per hour (storage price)</td></tr>
</tbody>
</table>

## Gemini Live Duplex 1 {#gemini-live-duplex-1}

*` + "[`gemini-live-duplex-1`](/docs/models/gemini-live-duplex-1)" + `*

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, in USD</th></tr>
</thead>
<tbody>
<tr><th>Session time: audio</th><th>Free of charge</th><th>$0.09 per minute, billed per second*</th></tr>
<tr><td>Context caching (thinking input)</td><td>Free of charge</td><td>$0.075 per 1M tokens</td></tr>
</tbody>
</table>

## Gemini 4 Live Translate {#gemini-4-live-translate}

*` + "[`gemini-4-live-translate`](/docs/models/gemini-4-live-translate)" + `*

Standard

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Free of charge</th><th>$3.50 or $0.0053/min* (audio)</th></tr>
<tr><td>Output price</td><td>Free of charge</td><td>$21.00 or $0.0315/min* (audio)</td></tr>
</tbody>
</table>

## Gemini Robotics ER 2 Preview {#gemini-robotics-er-2}

*` + "[`gemini-robotics-er-2-preview`](/docs/models/gemini-robotics-er-2-preview)" + `*

Standard

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Free of charge</th><th>$1.00 (text / image / video / audio) through December 31, 2026. \\ $2.00 starting January 1, 2027.</th></tr>
<tr><td>Output price</td><td>Free of charge</td><td>$5.00 through December 31, 2026. \\ $10.00 starting January 1, 2027.</td></tr>
<tr><td>Context caching price</td><td>Not available</td><td>$0.10 through December 31, 2026. \\ $0.50 / 1,000,000 tokens per hour (storage price)</td></tr>
</tbody>
</table>

## [Gemma 4](https://gemma.ai/models/gemma-4/model-card/) {#gemma-4}

<table>
<thead>
<tr><th>Feature</th><th>Free Tier</th><th>Paid Tier, per 1M tokens in USD</th></tr>
</thead>
<tbody>
<tr><th>Input price</th><th>Free of charge</th><th>Not available</th></tr>
</tbody>
</table>
`

	models, err := p.Parse(htmlDoc, "https://aistudio.google.com/docs/pricing.md")
	if err != nil {
		t.Fatalf("Parse(htmlDoc) failed: %v", err)
	}

	byID := map[string]collectors.ExtractedModel{}
	for _, m := range models {
		byID[m.OfficialID] = m
	}

	assertPrices := func(id, wantIn, wantOut, wantCache string) {
		t.Helper()
		m, ok := byID[id]
		if !ok {
			t.Fatalf("missing expected model %q in %v", id, byID)
		}
		got := map[string]string{}
		for _, c := range m.Components {
			got[c.Dimension] = c.Amount
		}
		if got["input"] != wantIn || got["output"] != wantOut || got["cache_read"] != wantCache {
			t.Fatalf("%s prices mismatch: got in=%q out=%q cache=%q, want in=%q out=%q cache=%q",
				id, got["input"], got["output"], got["cache_read"], wantIn, wantOut, wantCache)
		}
	}

	assertPrices("gemini-4-carbon", "4.00", "20.00", "0.20")
	assertPrices("gemini-3.8-flash", "0.75", "3.75", "0.075")
	assertPrices("gemini-3.1-pro-preview", "2.00", "12.00", "0.20")
	assertPrices("gemini-3.1-pro-preview-customtools", "2.00", "12.00", "0.20")
	assertPrices("gemini-robotics-er-2-preview", "1.00", "5.00", "0.10")
	assertPrices("gemini-4-live-translate", "3.50", "21.00", "")

	duplex, ok := byID["gemini-live-duplex-1"]
	if !ok {
		t.Fatalf("expected gemini-live-duplex-1 session-time model extracted")
	}
	if len(duplex.Components) != 1 || duplex.Components[0].Dimension != "input" || duplex.Components[0].Amount != "0.09" || duplex.Components[0].Unit != "minute" {
		t.Fatalf("expected gemini-live-duplex-1 clean per-minute pricing (no cache-only mix), got %+v", duplex)
	}
	if _, ok := byID["gemma-4"]; ok {
		t.Fatalf("gemma-4 (Paid Tier Not available) must not emit row")
	}

	// Verify legacy Markdoc syntax remains backward compatible.
	legacyDoc := `## Gemini 2.5 Flash {% id="gemini-2.5-flash" %}

*` + "[`gemini-2.5-flash`](/docs/models/gemini-2.5-flash)" + `*

{% tabs %}
{% tab title="Standard" %}
{% table %}
* Input price
* Free of charge
* $0.30 (text / image / video)
---
* Output price
* Free of charge
* $2.50
---
* Context caching price
* Free of charge
* $0.03
{% /table %}
{% /tab %}
{% tab title="Batch" %}
* Input price
* Not available
* $0.15
{% /tab %}
{% /tabs %}
`
	legacyModels, err := p.Parse(legacyDoc, "https://aistudio.google.com/docs/pricing.md")
	if err != nil {
		t.Fatalf("Parse(legacyDoc) failed: %v", err)
	}
	if len(legacyModels) != 1 || legacyModels[0].OfficialID != "gemini-2.5-flash" {
		t.Fatalf("unexpected legacy models: %+v", legacyModels)
	}
}

func TestGoogleGeminiParseReleaseDatesHashAnchor(t *testing.T) {
	p := &GoogleGeminiProvider{}
	body := `## December 16, 2026 {#12-16-2026}

* Released ` + "`gemini-live-1`" + ` for production real-time audio and video.
`
	dates, err := p.ParseReleaseDates(body, "https://aistudio.google.com/docs/changelog.md")
	if err != nil {
		t.Fatalf("ParseReleaseDates failed: %v", err)
	}
	if got := dates["gemini-live-1"]; got != "2026-12-16" {
		t.Fatalf("expected gemini-live-1=2026-12-16, got %q", got)
	}
}
