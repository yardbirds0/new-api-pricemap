package app

import (
	"testing"
)

func TestOpenRouterReleaseDateBackfillAndCoverageGaps(t *testing.T) {
	a := testApp(t)

	// 1. Seed an official Qwen model missing released_at + a locked official model
	if _, err := a.store.Put("models", "m-qwen4", Object{
		"source_id":    "alibaba-qwen",
		"publisher_id": "alibaba-qwen",
		"official_id":  "qwen4-35b-a3b",
		"display_name": "qwen4-35b-a3b",
		"basis":        "official",
		"origin":       "collector",
	}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.Put("models", "m-qwen-locked", Object{
		"source_id":    "alibaba-qwen",
		"publisher_id": "alibaba-qwen",
		"official_id":  "qwen4-max",
		"display_name": "qwen4-max",
		"basis":        "official",
		"origin":       "local",
		"locked":       true,
	}, 0); err != nil {
		t.Fatal(err)
	}

	// OpenRouter payload: 2026-12-03 UTC = 1796256000
	orBody := `{
		"data": [
			{
				"id": "qwen/qwen4-35b-a3b",
				"created": 1796256000,
				"context_length": 262144,
				"supported_parameters": ["tools", "reasoning"]
			},
			{
				"id": "qwen/qwen4-max",
				"created": 1796256000,
				"context_length": 1000000
			}
		]
	}`
	updated, err := a.enrichCapabilitiesFromOpenRouterBody(orBody, "https://openrouter.ai/api/v1/models", "ev-or-1")
	if err != nil {
		t.Fatalf("enrich failed: %v", err)
	}
	if updated == 0 {
		t.Fatalf("expected updated > 0")
	}
	mQwen, err := a.store.Get("models", "m-qwen4")
	if err != nil {
		t.Fatal(err)
	}
	if got := str(mQwen.Data, "released_at"); got != "2026-12-03" {
		t.Fatalf("expected qwen4-35b-a3b released_at=2026-12-03 from OpenRouter created, got %q", got)
	}
	mLocked, err := a.store.Get("models", "m-qwen-locked")
	if err != nil {
		t.Fatal(err)
	}
	if got := str(mLocked.Data, "released_at"); got != "" {
		t.Fatalf("expected locked/local model released_at untouched, got %q", got)
	}

	// 2. Seed two OpenRouter channel models: one matched (qwen4-35b-a3b), one missing from official (qwen4-ultra-preview)
	_, _ = a.store.Put("models", "or-1", Object{
		"source_id":    "openrouter",
		"publisher_id": "alibaba-qwen",
		"official_id":  "qwen/qwen4-35b-a3b",
		"basis":        "channel",
		"released_at":  "2026-12-03",
	}, 0)
	_, _ = a.store.Put("models", "or-2", Object{
		"source_id":    "openrouter",
		"publisher_id": "alibaba-qwen",
		"official_id":  "qwen/qwen4-ultra-preview",
		"basis":        "channel",
		"released_at":  "2026-12-05",
	}, 0)

	gaps := a.summarizeOpenRouterCoverageGaps()
	if int(integer(gaps, "count")) != 1 {
		t.Fatalf("expected exactly 1 coverage gap, got %+v", gaps)
	}
	sample := stringsFromField(gaps, "sample")
	if len(sample) != 1 || sample[0] != "qwen/qwen4-ultra-preview (2026-12-05)" {
		t.Fatalf("unexpected gap sample: %+v", sample)
	}
}
