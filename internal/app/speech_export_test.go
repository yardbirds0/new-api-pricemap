package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSpeechModelsOpenDataAndExcludedFromNewAPI(t *testing.T) {
	a, err := New(Config{
		DataDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("New app failed: %v", err)
	}
	defer a.Close()

	ev := Object{"id": "ev-speech-test"}
	seed := func(sourceID, sourcePub, officialID, displayName, modelType, currency string, comps []Object) {
		if _, gErr := a.store.Get("sources", sourceID); gErr == ErrNotFound {
			_, _ = a.store.Put("sources", sourceID, Object{
				"id":           sourceID,
				"name":         sourceID,
				"publisher_id": sourcePub,
				"enabled":      true,
				"status":       "fetched",
			}, 0)
		}
		src := Resource{ID: sourceID, Data: Object{"publisher_id": sourcePub}}
		meta := Object{}
		if modelType != "" {
			meta["model_type"] = modelType
		}
		ok, err := a.upsertExtractedModelAndPrice(src, ev, officialID, displayName, currency, comps, meta)
		if err != nil || !ok {
			t.Fatalf("seed %s/%s failed: ok=%v err=%v", sourceID, officialID, ok, err)
		}
	}

	// 1. Regular LLM (must appear in BOTH Open Data AND New API)
	seed("openai", "openai", "gpt-5", "GPT-5", "", "USD", []Object{
		{"dimension": "input", "amount": "1.25", "unit_size": "1000000", "unit": "token"},
		{"dimension": "output", "amount": "10", "unit_size": "1000000", "unit": "token"},
	})
	// 2. Token-billed ASR & TTS (must appear in Open Data, MUST BE EXCLUDED from New API)
	seed("alibaba-qwen", "alibaba-qwen", "qwen-audio-3.1-asr-flash-streaming", "qwen-audio-3.1-asr-flash-streaming", "asr", "CNY", []Object{
		{"dimension": "input", "amount": "6", "unit_size": "1000000", "unit": "token"},
		{"dimension": "output", "amount": "4.5", "unit_size": "1000000", "unit": "token"},
	})
	seed("google-gemini", "google-gemini", "gemini-2.5-flash-preview-tts", "Gemini 2.5 Flash Preview TTS", "tts", "USD", []Object{
		{"dimension": "input", "amount": "0.5", "unit_size": "1000000", "unit": "token"},
		{"dimension": "output", "amount": "10", "unit_size": "1000000", "unit": "token"},
	})
	// 3. Duration-billed ASR (second, minute, hour)
	seed("alibaba-qwen", "alibaba-qwen", "paraformer-realtime-v2", "paraformer-realtime-v2", "asr", "CNY", []Object{
		{"dimension": "input", "amount": "0.00024", "unit_size": "1", "unit": "second"},
	})
	seed("openai", "openai", "whisper-1", "Whisper", "asr", "USD", []Object{
		{"dimension": "input", "amount": "0.006", "unit_size": "1", "unit": "minute"},
	})
	seed("deepgram", "deepgram", "nova-3", "Nova-3 Monolingual", "asr", "USD", []Object{
		{"dimension": "input", "amount": "0.0043", "unit_size": "1", "unit": "minute"},
	})
	// Deepgram hosted Whisper Large must be attributed to publisher=openai with basis=channel!
	seed("deepgram", "deepgram", "whisper-large", "Whisper Large", "asr", "USD", []Object{
		{"dimension": "input", "amount": "0.0048", "unit_size": "1", "unit": "minute"},
	})
	// 4. Character & UTF-8 byte billed TTS
	seed("alibaba-qwen", "alibaba-qwen", "cosyvoice-v3.5-plus", "cosyvoice-v3.5-plus", "tts", "CNY", []Object{
		{"dimension": "input", "amount": "1.5", "unit_size": "10000", "unit": "character"},
	})
	seed("elevenlabs", "elevenlabs", "eleven_v4", "Eleven v4", "tts", "USD", []Object{
		{"dimension": "input", "amount": "0.08", "unit_size": "1000", "unit": "character"},
	})
	seed("fish-audio", "fish-audio", "s3-pro", "s3-pro", "tts", "USD", []Object{
		{"dimension": "input", "amount": "15", "unit_size": "1000000", "unit": "utf8_byte"},
	})

	outDir := filepath.Join(t.TempDir(), "site")
	if _, err := a.BuildGitHubPagesSiteWithReport(outDir, "7.2", nil); err != nil {
		t.Fatalf("BuildGitHubPagesSiteWithReport failed: %v", err)
	}
	if err := ValidateGitHubPagesOutput(outDir); err != nil {
		t.Fatalf("ValidateGitHubPagesOutput failed: %v", err)
	}

	// Verify ALL New API exports exclude EVERY TTS and ASR model (even token-billed ones)
	speechIDs := []string{
		"qwen-audio-3.1-asr-flash-streaming",
		"gemini-2.5-flash-preview-tts",
		"paraformer-realtime-v2",
		"whisper-1",
		"nova-3",
		"whisper-large",
		"cosyvoice-v3.5-plus",
		"eleven_v4",
		"s3-pro",
	}
	for _, rel := range []string{
		"api/newapi/ratio_config-v1-base.json",
		"api/newapi/ratio_config-v1-active.json",
		"api/newapi/ratio_config-hybrid.json",
		"api/newapi/ratio_config-ratio.json",
		"api/newapi/pricing.json",
	} {
		raw, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		txt := string(raw)
		if !strings.Contains(txt, "gpt-5") {
			t.Errorf("%s should still contain regular LLM gpt-5", rel)
		}
		for _, sid := range speechIDs {
			if strings.Contains(txt, sid) {
				t.Errorf("%s MUST NOT contain TTS/ASR model %q", rel, sid)
			}
		}
	}

	// Verify Open Data official models.json includes all official TTS/ASR with exact units & normalized equivalents
	modelsRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models.json"))
	if err != nil {
		t.Fatalf("read models.json: %v", err)
	}
	var modelsDoc struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(modelsRaw, &modelsDoc); err != nil {
		t.Fatalf("unmarshal models.json: %v", err)
	}
	byID := map[string]map[string]any{}
	for _, m := range modelsDoc.Models {
		byID[str(m, "id")] = m
	}

	// Check paraformer-realtime-v2: 0.00024 CNY/s -> 0.864 CNY/hr -> 0.12 USD/hr at FX 7.2
	pf := byID["paraformer-realtime-v2"]
	if pf == nil || str(pf, "model_type") != "asr" {
		t.Fatalf("missing or wrong model_type for paraformer-realtime-v2: %+v", pf)
	}
	pfP := object(pf, "pricing")
	if str(pfP, "unit") != "per_second" || str(pfP, "input") != "0.00024" || str(pfP, "per_hour") != "0.864" {
		t.Fatalf("unexpected paraformer pricing: %+v", pfP)
	}
	if str(object(pfP, "usd"), "per_hour") != "0.12" {
		t.Fatalf("expected paraformer USD per_hour=0.12 at fx=7.2, got %+v", pfP["usd"])
	}

	// Check Deepgram nova-3 publisher is deepgram (NOT amazon-nova!)
	dg := byID["nova-3"]
	if dg == nil || str(dg, "publisher") != "deepgram" || str(dg, "model_type") != "asr" {
		t.Fatalf("unexpected deepgram nova-3: %+v", dg)
	}
	if str(object(dg, "pricing"), "per_hour") != "0.258" {
		t.Fatalf("expected nova-3 per_hour=0.258, got %+v", dg["pricing"])
	}

	// Check ElevenLabs eleven_v4: $0.08/1K -> $80/1M chars
	el := byID["eleven_v4"]
	if el == nil || str(el, "model_type") != "tts" || str(object(el, "pricing"), "unit") != "per_1k_chars" || str(object(el, "pricing"), "per_1m_chars") != "80" {
		t.Fatalf("unexpected eleven_v4: %+v", el)
	}

	// Check Fish Audio s3-pro: $15/1M UTF-8 bytes
	fa := byID["s3-pro"]
	if fa == nil || str(fa, "model_type") != "tts" || str(object(fa, "pricing"), "unit") != "per_1m_utf8_bytes" || str(object(fa, "pricing"), "input") != "15" {
		t.Fatalf("unexpected s3-pro: %+v", fa)
	}

	// Check Deepgram hosted whisper-large is in channels.json (NOT official models.json) with publisher=openai
	if _, inOfficial := byID["whisper-large"]; inOfficial {
		t.Fatalf("Deepgram-hosted whisper-large must be in channels.json, not official models.json")
	}
	chRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "channels.json"))
	if err != nil {
		t.Fatalf("read channels.json: %v", err)
	}
	var chDoc struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(chRaw, &chDoc); err != nil {
		t.Fatalf("unmarshal channels.json: %v", err)
	}
	foundDGWhisper := false
	for _, m := range chDoc.Models {
		if str(m, "id") == "whisper-large" && str(m, "channel_source") == "deepgram" && str(m, "publisher") == "openai" && str(m, "model_type") == "asr" {
			foundDGWhisper = true
		}
	}
	if !foundDGWhisper {
		t.Fatalf("expected whisper-large in channels.json with channel_source=deepgram publisher=openai model_type=asr, got %+v", chDoc.Models)
	}

	// Check meta.json TTS, ASR, LLM counts, endpoints, and SHA256 file entries
	metaRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "meta.json"))
	if err != nil {
		t.Fatalf("read meta.json: %v", err)
	}
	var metaDoc map[string]any
	if err := json.Unmarshal(metaRaw, &metaDoc); err != nil {
		t.Fatalf("unmarshal meta.json: %v", err)
	}
	counts := object(metaDoc, "counts")
	if integer(counts, "asr_models") != 4 || integer(counts, "tts_models") != 4 || integer(counts, "llm_models") != 1 || integer(counts, "channel_asr_models") != 1 {
		t.Fatalf("unexpected meta counts asr=%d tts=%d llm=%d ch_asr=%d",
			integer(counts, "asr_models"), integer(counts, "tts_models"), integer(counts, "llm_models"), integer(counts, "channel_asr_models"))
	}
	endpoints := object(metaDoc, "endpoints")
	filesIdx := object(metaDoc, "files")
	for key, wantPath := range map[string]string{
		"llm":        "/api/v1/llm.json",
		"llm_active": "/api/v1/llm-active.json",
		"asr":        "/api/v1/asr.json",
		"asr_active": "/api/v1/asr-active.json",
		"tts":        "/api/v1/tts.json",
		"tts_active": "/api/v1/tts-active.json",
	} {
		if str(endpoints, key) != wantPath {
			t.Errorf("meta.json endpoints[%q] = %q, want %q", key, str(endpoints, key), wantPath)
		}
		if len(object(filesIdx, wantPath)) == 0 {
			t.Errorf("meta.json files missing SHA256 entry for %s", wantPath)
		}
	}

	// Verify dedicated modality endpoints (/api/v1/llm*, /api/v1/asr*, /api/v1/tts*)
	readModalityDoc := func(rel string) struct {
		Modality     string           `json:"modality"`
		Total        int              `json:"total"`
		ChannelCount int              `json:"channel_count"`
		Models       []map[string]any `json:"models"`
		Channels     []map[string]any `json:"channels"`
	} {
		raw, rErr := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if rErr != nil {
			t.Fatalf("read %s: %v", rel, rErr)
		}
		var doc struct {
			Modality     string           `json:"modality"`
			Total        int              `json:"total"`
			ChannelCount int              `json:"channel_count"`
			Models       []map[string]any `json:"models"`
			Channels     []map[string]any `json:"channels"`
		}
		if uErr := json.Unmarshal(raw, &doc); uErr != nil {
			t.Fatalf("unmarshal %s: %v", rel, uErr)
		}
		return doc
	}

	llmDoc := readModalityDoc("api/v1/llm.json")
	if llmDoc.Modality != "llm" || llmDoc.Total != 1 || len(llmDoc.Models) != 1 || str(llmDoc.Models[0], "id") != "gpt-5" {
		t.Fatalf("unexpected llm.json: %+v", llmDoc)
	}
	llmActiveDoc := readModalityDoc("api/v1/llm-active.json")
	if llmActiveDoc.Modality != "llm" || llmActiveDoc.Total != 1 {
		t.Fatalf("unexpected llm-active.json: %+v", llmActiveDoc)
	}

	asrDoc := readModalityDoc("api/v1/asr.json")
	if asrDoc.Modality != "asr" || asrDoc.Total != 4 || len(asrDoc.Models) != 4 || asrDoc.ChannelCount != 1 || len(asrDoc.Channels) != 1 {
		t.Fatalf("unexpected asr.json: total=%d models=%d ch=%d", asrDoc.Total, len(asrDoc.Models), len(asrDoc.Channels))
	}
	for _, m := range asrDoc.Models {
		if str(m, "model_type") != "asr" || str(m, "basis") != "official" {
			t.Errorf("asr.json models entry must be official asr: %+v", m)
		}
	}
	if str(asrDoc.Channels[0], "id") != "whisper-large" || str(asrDoc.Channels[0], "basis") != "channel" {
		t.Errorf("asr.json channels[0] unexpected: %+v", asrDoc.Channels[0])
	}
	asrActiveDoc := readModalityDoc("api/v1/asr-active.json")
	if asrActiveDoc.Modality != "asr" || asrActiveDoc.Total != 4 || len(asrActiveDoc.Models) != 4 {
		t.Fatalf("unexpected asr-active.json: %+v", asrActiveDoc)
	}

	ttsDoc := readModalityDoc("api/v1/tts.json")
	if ttsDoc.Modality != "tts" || ttsDoc.Total != 4 || len(ttsDoc.Models) != 4 || ttsDoc.ChannelCount != 0 || ttsDoc.Channels == nil {
		t.Fatalf("unexpected tts.json: total=%d models=%d ch=%v", ttsDoc.Total, len(ttsDoc.Models), ttsDoc.Channels)
	}
	for _, m := range ttsDoc.Models {
		if str(m, "model_type") != "tts" || str(m, "basis") != "official" {
			t.Errorf("tts.json models entry must be official tts: %+v", m)
		}
	}
	ttsActiveDoc := readModalityDoc("api/v1/tts-active.json")
	if ttsActiveDoc.Modality != "tts" || ttsActiveDoc.Total != 4 || len(ttsActiveDoc.Models) != 4 {
		t.Fatalf("unexpected tts-active.json: %+v", ttsActiveDoc)
	}

	// Verify rendered index.html contains dedicated LLM/ASR/TTS navigation tabs, API cards, and zero unreplaced placeholders
	idxRaw, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	idxHTML := string(idxRaw)
	for _, needle := range []string{
		`id="nav-catalog"`, `id="nav-asr"`, `id="nav-tts"`, `模型价格与规格库 (LLM)`,
		`api/v1/asr-active.json`, `api/v1/asr.json`,
		`api/v1/tts-active.json`, `api/v1/tts.json`,
		`api/v1/llm-active.json`, `api/v1/llm.json`,
	} {
		if !strings.Contains(idxHTML, needle) {
			t.Errorf("index.html missing %q", needle)
		}
	}
	for _, ph := range []string{
		"__ACTIVE_LLM__", "__TOTAL_LLM__", "__ASR_COUNT__", "__TTS_COUNT__",
		"__TOTAL_ASR__", "__TOTAL_TTS__", "__CHANNEL_ASR__", "__CHANNEL_TTS__", "__SPEECH_PERF_COUNT__",
	} {
		if strings.Contains(idxHTML, ph) {
			t.Errorf("index.html has unreplaced placeholder %s", ph)
		}
	}

	// Verify Cloudflare Pages middleware classifies new speech & llm endpoints under open_data
	mwRaw, err := os.ReadFile(filepath.Join(outDir, "functions", "_middleware.js"))
	if err != nil {
		t.Fatalf("read functions/_middleware.js: %v", err)
	}
	mwJS := string(mwRaw)
	for _, ep := range []string{"/api/v1/asr.json", "/api/v1/asr-active.json", "/api/v1/tts.json", "/api/v1/tts-active.json", "/api/v1/llm.json", "/api/v1/llm-active.json"} {
		if !strings.Contains(mwJS, ep) {
			t.Errorf("functions/_middleware.js missing %s in classifyFeed", ep)
		}
	}

	// Verify project favicons are emitted at site root and linked from index.html, stats/index.html, and 404.html
	for _, iconFile := range []string{"favicon.svg", "favicon.ico", "favicon-32x32.png", "apple-touch-icon.png"} {
		info, sErr := os.Stat(filepath.Join(outDir, iconFile))
		if sErr != nil || info.Size() == 0 {
			t.Fatalf("missing or empty root favicon %s: %v", iconFile, sErr)
		}
	}
	if !strings.Contains(idxHTML, `href="./favicon.svg?v=1"`) || !strings.Contains(idxHTML, `href="./favicon.ico?v=1"`) {
		t.Errorf("index.html missing project favicon links")
	}
	statsRaw, err := os.ReadFile(filepath.Join(outDir, "stats", "index.html"))
	if err != nil {
		t.Fatalf("read stats/index.html: %v", err)
	}
	if !strings.Contains(string(statsRaw), `href="../favicon.svg?v=1"`) || !strings.Contains(string(statsRaw), `href="../favicon.ico?v=1"`) {
		t.Errorf("stats/index.html missing project favicon links")
	}
	nfRaw, err := os.ReadFile(filepath.Join(outDir, "404.html"))
	if err != nil {
		t.Fatalf("read 404.html: %v", err)
	}
	if !strings.Contains(string(nfRaw), `href="/favicon.svg?v=1"`) {
		t.Errorf("404.html missing project favicon link")
	}

	// Verify every vendor icon slug referenced by VENDOR_ICON_MAP exists as a non-empty SVG in site/icons/
	appJSRaw, err := os.ReadFile(filepath.Join(outDir, "site", "app.js"))
	if err != nil {
		t.Fatalf("read site/app.js: %v", err)
	}
	reMapBlock := regexp.MustCompile(`(?s)const VENDOR_ICON_MAP = \{(.+?)\};`)
	mapMatch := reMapBlock.FindSubmatch(appJSRaw)
	if len(mapMatch) < 2 {
		t.Fatalf("VENDOR_ICON_MAP block not found in site/app.js")
	}
	rePair := regexp.MustCompile(`"([^"]+)"\s*:\s*"([^"]+)"`)
	pairs := rePair.FindAllSubmatch(mapMatch[1], -1)
	if len(pairs) < 100 {
		t.Fatalf("expected >= 100 VENDOR_ICON_MAP entries, got %d", len(pairs))
	}
	for _, p := range pairs {
		slug := string(p[2])
		info, sErr := os.Stat(filepath.Join(outDir, "site", "icons", slug+".svg"))
		if sErr != nil || info.Size() < 50 {
			t.Errorf("VENDOR_ICON_MAP entry %q -> %q missing or empty SVG: %v", string(p[1]), slug, sErr)
		}
	}
}

func TestOptionalPricingURL429DoesNotCausePartialFailure(t *testing.T) {
	optStatus := http.StatusTooManyRequests
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "speech-services"):
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<table><tr><th>Category</th><th>Feature</th><th>Price</th></tr><tr><td>Speech to Text</td><td>Standard Transcription</td><td>MAI Transcribe-2: $0.10 per hour</td></tr></table>`))
		case strings.Contains(r.URL.Path, "retail"):
			if optStatus == http.StatusTooManyRequests {
				w.Header().Set("x-ms-ratelimit-retailPrices-retry-after", "60")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Items":[{"productName":"MAI Models","skuName":"MAI-Code-2-Flash Inp Glbl Tokens","retailPrice":0.05,"unitOfMeasure":"1M","type":"Consumption","currencyCode":"USD"},{"productName":"MAI Models","skuName":"MAI-Code-2-Flash Opt Glbl Tokens","retailPrice":0.25,"unitOfMeasure":"1M","type":"Consumption","currencyCode":"USD"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	_, err = a.store.Put("sources", "microsoft", Object{
		"id":           "microsoft",
		"name":         "Microsoft / MAI & Azure Speech",
		"publisher_id": "microsoft",
		"enabled":      true,
		"pricing": Object{
			"urls":          []any{srv.URL + "/speech-services/"},
			"optional_urls": []any{srv.URL + "/retail/prices"},
		},
	}, 0)
	if err != nil {
		t.Fatalf("put microsoft source: %v", err)
	}

	// 1. Optional URL returns 429 -> primary succeeds cleanly with ZERO errors (no partial_failure)
	res, err := a.refreshSource(context.Background(), "job-opt-429", "microsoft")
	if err != nil {
		t.Fatalf("refreshSource with 429 optional URL failed: %v", err)
	}
	resObj, _ := res.(Object)
	if errs := stringsFromField(resObj, "errors"); len(errs) != 0 {
		t.Fatalf("expected 0 errors when optional_urls returns 429, got %v", errs)
	}
	src, _ := a.store.Get("sources", "microsoft")
	if str(src.Data, "status") != "normalized" {
		t.Fatalf("expected source status=normalized, got %q", str(src.Data, "status"))
	}

	// 2. Optional URL returns 200 -> extra retail models are parsed normally
	optStatus = http.StatusOK
	res2, err := a.refreshSource(context.Background(), "job-opt-200", "microsoft")
	if err != nil {
		t.Fatalf("refreshSource with 200 optional URL failed: %v", err)
	}
	res2Obj, _ := res2.(Object)
	if errs := stringsFromField(res2Obj, "errors"); len(errs) != 0 {
		t.Fatalf("expected 0 errors on 200 optional URL, got %v", errs)
	}
	if _, err := a.store.Get("models", hash(Object{"publisher": "microsoft", "official_id": "mai-code-2-flash"})); err != nil {
		t.Fatalf("expected optional URL model mai-code-2-flash to be saved: %v", err)
	}
}

func TestGladiaPublisherAndMultiCurrencyCatalogRoundtrip(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app failed: %v", err)
	}
	defer a.Close()

	// Verify Solaria (Gladia ASR) does NOT collide with Upstage Solar LLM
	if got := inferModelPublisher("gladia", "gladia", "solaria-3", "Solaria-3"); got != "gladia" {
		t.Fatalf("solaria-3 publisher = %q, want gladia", got)
	}
	if got := inferModelPublisher("upstage", "upstage", "solar-pro", "Solar Pro"); got != "upstage" {
		t.Fatalf("solar-pro publisher = %q, want upstage", got)
	}
	// Verify streaming / dual-mode speech helpers
	if !isStreamingSpeechModelID("stt-rt-v6") {
		t.Fatalf("expected stt-rt-v6 to be recognized as streaming")
	}
	if isStreamingSpeechModelID("stt-async-v6") {
		t.Fatalf("expected stt-async-v6 not to be streaming")
	}
	for _, tc := range [][2]string{
		{"google-gemini", "chirp-3"},
		{"microsoft", "mai-transcribe-2.5"},
		{"inworld", "inworld-stt-1"},
		{"sarvam", "saaras-v4"},
	} {
		if !isDualModeSpeechModelID(tc[0], tc[1]) {
			t.Fatalf("expected %s/%s to be dual-mode", tc[0], tc[1])
		}
	}

	// Seed multi-currency FX rates + Gladia EUR & Sarvam INR models, export catalog, reload in fresh App
	if err := a.putExchangeRate(Object{
		"base":   "USD",
		"quote":  "CNY",
		"rate":   "7.00",
		"rates":  Object{"CNY": "7.00", "EUR": "0.80", "INR": "100.00"},
		"source": "test-fx",
	}); err != nil {
		t.Fatalf("putExchangeRate: %v", err)
	}

	ev := Object{"id": "ev-fx-test"}
	for _, row := range []struct {
		src, id, disp, mt, cur, amt, unitSize, unit string
	}{
		{"gladia", "solaria-3", "Solaria-3", "asr", "EUR", "0.20", "1", "hour"},
		{"sarvam", "saaras-v4", "Saaras v4", "asr", "INR", "0.50", "1", "minute"},
	} {
		_, _ = a.store.Put("sources", row.src, Object{
			"id": row.src, "name": row.src, "publisher_id": row.src, "enabled": true, "status": "fetched",
		}, 0)
		ok, uErr := a.upsertExtractedModelAndPrice(
			Resource{ID: row.src, Data: Object{"publisher_id": row.src}},
			ev, row.id, row.disp, row.cur,
			[]Object{{"dimension": "input", "amount": row.amt, "unit_size": row.unitSize, "unit": row.unit}},
			Object{"model_type": row.mt},
		)
		if uErr != nil || !ok {
			t.Fatalf("seed %s/%s failed: ok=%v err=%v", row.src, row.id, ok, uErr)
		}
	}

	catPath := filepath.Join(t.TempDir(), "catalog.json")
	if _, err := a.ExportMaintainerCatalog(catPath); err != nil {
		t.Fatalf("ExportMaintainerCatalog: %v", err)
	}

	b, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New reload app: %v", err)
	}
	defer b.Close()
	if err := b.LoadMaintainerCatalog(catPath); err != nil {
		t.Fatalf("LoadMaintainerCatalog: %v", err)
	}

	outDir := filepath.Join(t.TempDir(), "site")
	if _, err := b.BuildGitHubPagesSiteWithReport(outDir, "", nil); err != nil {
		t.Fatalf("BuildGitHubPagesSiteWithReport: %v", err)
	}
	modelsRaw, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models.json"))
	if err != nil {
		t.Fatalf("read models.json: %v", err)
	}
	var doc struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(modelsRaw, &doc); err != nil {
		t.Fatalf("unmarshal models.json: %v", err)
	}
	byID := map[string]map[string]any{}
	for _, m := range doc.Models {
		byID[str(m, "id")] = m
	}

	// Gladia: EUR 0.20 / 0.80 = USD 0.25/hr, official publisher=gladia
	gl := byID["solaria-3"]
	if gl == nil || str(gl, "publisher") != "gladia" || str(gl, "basis") != "official" {
		t.Fatalf("unexpected gladia solaria-3 in official models.json: %+v", gl)
	}
	if got := str(object(object(gl, "pricing"), "usd"), "per_hour"); got != "0.25" {
		t.Fatalf("gladia USD per_hour = %q, want 0.25", got)
	}

	// Sarvam: INR 0.50/min = INR 30/hr; at INR 100/USD => USD 0.005/min, USD 0.3/hr
	sv := byID["saaras-v4"]
	if sv == nil || str(sv, "publisher") != "sarvam" || str(sv, "basis") != "official" {
		t.Fatalf("unexpected sarvam saaras-v4: %+v", sv)
	}
	if got := str(object(object(sv, "pricing"), "usd"), "per_hour"); got != "0.3" {
		t.Fatalf("sarvam USD per_hour = %q, want 0.3", got)
	}
}

func TestOpenWeightsIncludedInOpenDataAndExcludedFromNewAPI(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	_, _ = a.store.Put("sources", "openai", Object{"id": "openai", "name": "OpenAI", "publisher_id": "openai", "enabled": true, "status": "fetched"}, 0)
	_, _ = a.store.Put("sources", "huggingface-open", Object{"id": "huggingface-open", "name": "Hugging Face 开源模型库", "publisher_id": "huggingface-open", "enabled": true, "status": "fetched"}, 0)

	ev := Object{"id": "ev-open-test"}
	// Official metered LLM (must appear in BOTH Open Data & New API)
	_, _ = a.upsertExtractedModelAndPrice(
		Resource{ID: "openai", Data: Object{"publisher_id": "openai"}}, ev,
		"gpt-5", "GPT-5", "USD",
		[]Object{
			{"dimension": "input", "amount": "1.25", "unit_size": "1000000", "unit": "token"},
			{"dimension": "output", "amount": "10", "unit_size": "1000000", "unit": "token"},
		},
	)
	// Same-ID open-weight LLM that collides with metered official gpt-5 -> metered official MUST win!
	_, _ = a.upsertExtractedModelAndPrice(
		Resource{ID: "huggingface-open", Data: Object{"publisher_id": "huggingface-open"}}, ev,
		"gpt-5", "gpt-5", "NONE",
		[]Object{{"dimension": "input", "amount": "0", "unit_size": "1", "unit": "open_weights"}},
		Object{"provider_model_id": "openai/gpt-5"},
	)
	// Pure open-weight LLM (must appear in Open Data llm.json under openai, MUST BE EXCLUDED from New API!)
	_, _ = a.upsertExtractedModelAndPrice(
		Resource{ID: "huggingface-open", Data: Object{"publisher_id": "huggingface-open"}}, ev,
		"gpt-oss-120b", "gpt-oss-120b", "NONE",
		[]Object{{"dimension": "input", "amount": "0", "unit_size": "1", "unit": "open_weights"}},
		Object{
			"provider_model_id": "openai/gpt-oss-120b",
			"released_at":       "2026-08-05",
			"extended_pricing":  Object{"deployment": "open_weights", "license": "apache-2.0", "hf_repo": "openai/gpt-oss-120b", "repo_url": "https://huggingface.co/openai/gpt-oss-120b"},
		},
	)
	// Open-weight on-device ASR (Telegram TinyASR -> must appear in asr.json under telegram, NOT channels, NOT New API)
	_, _ = a.upsertExtractedModelAndPrice(
		Resource{ID: "huggingface-open", Data: Object{"publisher_id": "huggingface-open"}}, ev,
		"TinyASR", "TinyASR", "NONE",
		[]Object{{"dimension": "input", "amount": "0", "unit_size": "1", "unit": "open_weights"}},
		Object{
			"provider_model_id": "TelegramMessenger/TinyASR",
			"model_type":        "asr",
			"released_at":       "2026-12-17",
			"extended_pricing":  Object{"deployment": "on_device", "license": "apache-2.0", "hf_repo": "TelegramMessenger/TinyASR", "repo_url": "https://huggingface.co/TelegramMessenger/TinyASR"},
		},
	)

	outDir := filepath.Join(t.TempDir(), "site")
	if _, err := a.BuildGitHubPagesSiteWithReport(outDir, "7.0", nil); err != nil {
		t.Fatalf("BuildGitHubPagesSiteWithReport: %v", err)
	}
	if err := ValidateGitHubPagesOutput(outDir); err != nil {
		t.Fatalf("ValidateGitHubPagesOutput: %v", err)
	}

	// 1. New API exports MUST exclude open-weight LLM gpt-oss-120b & TinyASR while keeping metered gpt-5
	for _, rel := range []string{
		"api/newapi/ratio_config-v1-base.json",
		"api/newapi/ratio_config-v1-active.json",
		"api/newapi/ratio_config-hybrid.json",
		"api/newapi/ratio_config-ratio.json",
		"api/newapi/pricing.json",
	} {
		raw, rErr := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if rErr != nil {
			t.Fatalf("read %s: %v", rel, rErr)
		}
		txt := string(raw)
		if !strings.Contains(txt, "gpt-5") {
			t.Errorf("%s should keep metered gpt-5", rel)
		}
		if strings.Contains(txt, "gpt-oss-120b") || strings.Contains(txt, "TinyASR") {
			t.Errorf("%s MUST exclude open-weight models gpt-oss-120b / TinyASR", rel)
		}
	}

	// 2. Open Data llm.json has BOTH metered gpt-5 (unit=per_1m_tokens) AND open-weight gpt-oss-120b (unit=open_weights, NO fake $0)
	llmRaw, _ := os.ReadFile(filepath.Join(outDir, "api", "v1", "llm.json"))
	var llmDoc struct {
		Models []map[string]any `json:"models"`
	}
	_ = json.Unmarshal(llmRaw, &llmDoc)
	llmByID := map[string]map[string]any{}
	for _, m := range llmDoc.Models {
		llmByID[str(m, "id")] = m
	}
	if len(llmDoc.Models) != 2 {
		t.Fatalf("expected 2 models in llm.json (metered gpt-5 + open gpt-oss-120b), got %d", len(llmDoc.Models))
	}
	if str(object(llmByID["gpt-5"], "pricing"), "unit") != "per_1m_tokens" {
		t.Fatalf("metered official gpt-5 must beat open-weights duplicate: %+v", llmByID["gpt-5"])
	}
	oss := llmByID["gpt-oss-120b"]
	ossP := object(oss, "pricing")
	if str(oss, "publisher") != "openai" || str(oss, "source_id") != "openai" || str(ossP, "unit") != "open_weights" || ossP["input"] != nil || ossP["usd"] != nil {
		t.Fatalf("unexpected open-weight LLM gpt-oss-120b: %+v", oss)
	}

	// 3. Open Data asr.json has Telegram TinyASR under publisher=telegram & source_id=telegram
	asrRaw, _ := os.ReadFile(filepath.Join(outDir, "api", "v1", "asr.json"))
	var asrDoc struct {
		Models []map[string]any `json:"models"`
	}
	_ = json.Unmarshal(asrRaw, &asrDoc)
	if len(asrDoc.Models) != 1 || str(asrDoc.Models[0], "id") != "TinyASR" || str(asrDoc.Models[0], "publisher") != "telegram" || str(asrDoc.Models[0], "source_id") != "telegram" {
		t.Fatalf("unexpected asr.json for TinyASR: %+v", asrDoc.Models)
	}
	if str(object(asrDoc.Models[0], "pricing"), "unit") != "open_weights" || !boolean(object(asrDoc.Models[0], "specs"), "open_weights") {
		t.Fatalf("TinyASR missing open_weights unit/spec: %+v", asrDoc.Models[0])
	}
	tinyExt := object(object(asrDoc.Models[0], "pricing"), "extended")
	if str(tinyExt, "deployment") != "on_device" || str(tinyExt, "license") != "apache-2.0" || str(tinyExt, "hf_repo") != "TelegramMessenger/TinyASR" {
		t.Fatalf("TinyASR missing extended open-weight metadata: %+v", tinyExt)
	}
}
