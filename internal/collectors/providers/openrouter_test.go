package providers

import (
	"testing"

	"new-api-pricemap/internal/collectors"
)

func TestOpenRouterParseFiltersNormalizesAndExtractsTimeSchedule(t *testing.T) {
	payload := `{
		"data": [
			{
				"id": "openrouter/auto",
				"name": "Auto Router",
				"pricing": {"prompt": "-1", "completion": "-1"}
			},
			{
				"id": "openrouter/fusion",
				"name": "Fusion Router",
				"pricing": {"prompt": "-1", "completion": "-1"}
			},
			{
				"id": "openrouter/free",
				"name": "Free Router",
				"pricing": {"prompt": "0", "completion": "0"}
			},
			{
				"id": "~openai/gpt-astra-latest",
				"name": "Floating Alias",
				"pricing": {"prompt": "0.000002", "completion": "0.00001"}
			},
			{
				"id": "openai/gpt-alias",
				"alias_target": {"name": "OpenAI: GPT-5.4", "slug": "openai/gpt-5.4"},
				"name": "Explicit Alias",
				"pricing": {"prompt": "0.0000025", "completion": "0.000015"}
			},
			{
				"id": "openai/gpt-5.4:batch",
				"name": "OpenAI: GPT-5.4 (batch)",
				"pricing": {"prompt": "0.00000125", "completion": "0.0000075"}
			},
			{
				"id": "google/gemma-4:free",
				"name": "Google: Gemma 4 (free)",
				"pricing": {"prompt": "0", "completion": "0"}
			},
			{
				"id": "google/lyria-3-pro-preview",
				"name": "Google: Lyria 3 Pro",
				"pricing": {"prompt": "0", "completion": "0"}
			},
			{
				"id": "typesafe/jev-router",
				"name": "Jev Router",
				"pricing": {"prompt": "-1", "completion": "-1"}
			},
			{
				"id": "anthropic/claude-sonnet-4.5",
				"canonical_slug": "anthropic/claude-4.5-sonnet-20250929",
				"name": "Anthropic: Claude Sonnet 4.5",
				"created": 1759190400,
				"pricing": {
					"prompt": "0.000003",
					"completion": "0.000015",
					"input_cache_read": "3e-7",
					"input_cache_write": "0.00000375",
					"input_cache_write_1h": "0.000006",
					"overrides": [
						{
							"min_prompt_tokens": 200000,
							"prompt": "0.000006",
							"completion": "0.0000225",
							"input_cache_write_1h": "0.000012"
						}
					]
				}
			},
			{
				"id": "scaledown/summarize",
				"name": "ScaleDown Summarize",
				"created": 1760000000,
				"pricing": {
					"prompt": "0.00000004",
					"completion": "0"
				}
			},
			{
				"id": "deepseek/deepseek-v4.1-flash-1017",
				"canonical_slug": "deepseek/deepseek-v4.1-flash-20261017",
				"name": "DeepSeek: V4.1 Flash",
				"created": 1792108800,
				"pricing": {
					"prompt": "0.0000003",
					"completion": "0.0000012",
					"input_cache_read": "0.000000006",
					"overrides": [
						{"utc_days": ["saturday", "sunday"], "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 0, "utc_end": 100, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 100, "utc_end": 400, "prompt": "0.0000003", "completion": "0.0000012", "input_cache_read": "0.000000006"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 400, "utc_end": 600, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 600, "utc_end": 1000, "prompt": "0.0000003", "completion": "0.0000012", "input_cache_read": "0.000000006"},
						{"utc_days": ["monday", "tuesday", "wednesday", "thursday", "friday"], "utc_start": 1000, "utc_end": 0, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000003"}
					]
				}
			},
			{
				"id": "minimax/minimax-m3.1-flash",
				"name": "MiniMax: M3.1 Flash",
				"created": 1790000000,
				"pricing": {
					"prompt": "0.00000015",
					"completion": "0.0000006",
					"input_cache_read": "0.000000015",
					"overrides": [
						{"utc_start": 1500, "utc_end": 100, "prompt": "0.000000075", "completion": "0.0000003", "input_cache_read": "0.0000000075"},
						{"utc_start": 100, "utc_end": 1500, "prompt": "0.00000015", "completion": "0.0000006", "input_cache_read": "0.000000015"}
					]
				}
			}
		]
	}`

	p := &OpenRouterProvider{}
	models, err := p.Parse(payload, "https://openrouter.ai/api/v1/models")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if len(models) != 4 {
		t.Fatalf("expected 4 clean models, got %d: %+v", len(models), models)
	}

	byID := map[string]collectors.ExtractedModel{}
	for _, m := range models {
		byID[m.OfficialID] = m
	}

	// 1. Standard model normalized to per-1M USD (including scientific notation) and canonical_slug date
	claude, ok := byID["anthropic/claude-sonnet-4.5"]
	if !ok {
		t.Fatal("missing anthropic/claude-sonnet-4.5")
	}
	if claude.ReleasedAt != "2025-09-29" {
		t.Fatalf("expected released_at 2025-09-29 from canonical_slug, got %q", claude.ReleasedAt)
	}
	if len(claude.Schedule) != 0 {
		t.Fatalf("context-only override must not create time schedule: %+v", claude.Schedule)
	}
	if claude.ExtendedPricing == nil {
		t.Fatal("expected ExtendedPricing with cache_write_1h and context_tiers")
	}
	cw1h, _ := claude.ExtendedPricing["cache_write_1h"].(map[string]any)
	if cw1h["amount"] != "6" || cw1h["unit_size"] != "1000000" {
		t.Fatalf("unexpected cache_write_1h: %+v", cw1h)
	}
	ctxTiers, _ := claude.ExtendedPricing["context_tiers"].([]map[string]any)
	if len(ctxTiers) != 1 || ctxTiers[0]["min_prompt_tokens"] != int64(200000) || ctxTiers[0]["input"] != "6" || ctxTiers[0]["output"] != "22.5" || ctxTiers[0]["cache_write_1h"] != "12" {
		t.Fatalf("unexpected context_tiers: %+v", ctxTiers)
	}
	wantClaude := map[string]string{
		"input":       "3",
		"output":      "15",
		"cache_read":  "0.3",
		"cache_write": "3.75",
	}
	for _, c := range claude.Components {
		if c.UnitSize != "1000000" || c.Unit != "token" {
			t.Fatalf("unexpected unit on %s: %+v", c.Dimension, c)
		}
		if wantClaude[c.Dimension] != c.Amount {
			t.Fatalf("dim %s: want %q, got %q", c.Dimension, wantClaude[c.Dimension], c.Amount)
		}
		delete(wantClaude, c.Dimension)
	}
	if len(wantClaude) != 0 {
		t.Fatalf("missing claude dims: %+v", wantClaude)
	}

	// 2. Explicit zero completion when input > 0 is preserved
	sd, ok := byID["scaledown/summarize"]
	if !ok {
		t.Fatal("missing scaledown/summarize")
	}
	sdMap := map[string]string{}
	for _, c := range sd.Components {
		sdMap[c.Dimension] = c.Amount
	}
	if sdMap["input"] != "0.04" || sdMap["output"] != "0" {
		t.Fatalf("unexpected scaledown components: %+v", sdMap)
	}

	// 3. Workdays multi-window UTC time-of-day schedule (DeepSeek)
	ds, ok := byID["deepseek/deepseek-v4.1-flash-1017"]
	if !ok {
		t.Fatal("missing deepseek/deepseek-v4.1-flash-1017")
	}
	if ds.ReleasedAt != "2026-10-17" {
		t.Fatalf("expected released_at 2026-10-17, got %q", ds.ReleasedAt)
	}
	if ds.Schedule["timezone"] != "UTC" || ds.Schedule["peak_day_mode"] != "workdays" {
		t.Fatalf("unexpected deepseek schedule: %+v", ds.Schedule)
	}
	dsWins, _ := ds.Schedule["peak_windows"].([]map[string]string)
	if len(dsWins) != 2 || dsWins[0]["start"] != "01:00" || dsWins[0]["end"] != "04:00" || dsWins[1]["start"] != "06:00" || dsWins[1]["end"] != "10:00" {
		t.Fatalf("unexpected deepseek peak_windows: %+v", dsWins)
	}
	dsMap := map[string]string{}
	for _, c := range ds.Components {
		dsMap[c.Dimension] = c.Amount
	}
	if dsMap["input"] != "0.3" || dsMap["input_offpeak"] != "0.15" || dsMap["output"] != "1.2" || dsMap["output_offpeak"] != "0.6" || dsMap["cache_read"] != "0.006" || dsMap["cache_read_offpeak"] != "0.003" {
		t.Fatalf("unexpected deepseek rates: %+v", dsMap)
	}

	// 4. Everyday single-window UTC schedule (MiniMax)
	mm, ok := byID["minimax/minimax-m3.1-flash"]
	if !ok {
		t.Fatal("missing minimax/minimax-m3.1-flash")
	}
	if mm.Schedule["timezone"] != "UTC" || mm.Schedule["peak_day_mode"] != "everyday" {
		t.Fatalf("unexpected minimax schedule: %+v", mm.Schedule)
	}
	mmWins, _ := mm.Schedule["peak_windows"].([]map[string]string)
	if len(mmWins) != 1 || mmWins[0]["start"] != "01:00" || mmWins[0]["end"] != "15:00" {
		t.Fatalf("unexpected minimax peak_windows: %+v", mmWins)
	}
	mmMap := map[string]string{}
	for _, c := range mm.Components {
		mmMap[c.Dimension] = c.Amount
	}
	if mmMap["input"] != "0.15" || mmMap["input_offpeak"] != "0.075" || mmMap["output"] != "0.6" || mmMap["output_offpeak"] != "0.3" {
		t.Fatalf("unexpected minimax rates: %+v", mmMap)
	}
}

func TestFormatOpenRouterUTCHHMM(t *testing.T) {
	if s, ok := formatOpenRouterUTCHHMM(0, true, 1600); !ok || s != "24:00" {
		t.Fatalf("expected 1600->0 end to map to 24:00, got (%q, %v)", s, ok)
	}
	if s, ok := formatOpenRouterUTCHHMM(0, true, 0); !ok || s != "00:00" {
		t.Fatalf("expected 0->0 end to stay 00:00 (so start==end rejects degenerate window), got (%q, %v)", s, ok)
	}
	if _, ok := formatOpenRouterUTCHHMM(2500, true, 0); ok {
		t.Fatal("expected 2500 to be rejected")
	}
}

func TestParseOpenRouterStandardEndpointPrefersGlobalOverRegional(t *testing.T) {
	body := `{
		"data": {
			"id": "google/gemini-3.8-flash",
			"endpoints": [
				{"provider_name": "Google AI Studio", "tag": "google-ai-studio/flex", "pricing": {"prompt": "0.000000375", "completion": "0.000001875", "input_cache_read": "0.0000000375"}},
				{"provider_name": "Google", "tag": "google-vertex/europe", "pricing": {"prompt": "0.000000825", "completion": "0.000004125", "input_cache_read": "0.0000000825"}},
				{"provider_name": "Google", "tag": "google-vertex", "pricing": {"prompt": "0.000000825", "completion": "0.000004125", "input_cache_read": "0.0000000825"}},
				{"provider_name": "Google", "tag": "google-vertex/global", "pricing": {"prompt": "0.00000075", "completion": "0.00000375", "input_cache_read": "0.000000075"}},
				{"provider_name": "Google AI Studio", "tag": "google-ai-studio", "pricing": {"prompt": "0.00000075", "completion": "0.00000375", "input_cache_read": "0.000000075"}},
				{"provider_name": "Google AI Studio", "tag": "google-ai-studio/priority", "pricing": {"prompt": "0.00000135", "completion": "0.00000675", "input_cache_read": "0.000000135"}}
			]
		}
	}`
	quote, ok := ParseOpenRouterStandardEndpoint("google/gemini-3.8-flash", body)
	if !ok || quote == nil {
		t.Fatal("expected valid standard global endpoint quote")
	}
	if quote.Tag != "google-ai-studio" {
		t.Fatalf("expected google-ai-studio tag, got %q", quote.Tag)
	}
	got := map[string]string{}
	for _, c := range quote.Components {
		got[c.Dimension] = c.Amount
	}
	if got["input"] != "0.75" || got["output"] != "3.75" || got["cache_read"] != "0.075" {
		t.Fatalf("expected standard global 0.75/3.75/0.075, got %+v", got)
	}

	// Non-standard-only endpoints (flex/priority/regional) must not be selected as standard pay-as-you-go rates.
	onlySpecial := `{"data":{"id":"google/gemini-3.8-flash","endpoints":[{"tag":"google-ai-studio/flex","pricing":{"prompt":"0.000000375","completion":"0.000001875"}},{"tag":"google-vertex/eu-west1","pricing":{"prompt":"0.000000825","completion":"0.000004125"}}]}}`
	if _, ok := ParseOpenRouterStandardEndpoint("google/gemini-3.8-flash", onlySpecial); ok {
		t.Fatal("expected flex/regional-only endpoints to be rejected")
	}
}
