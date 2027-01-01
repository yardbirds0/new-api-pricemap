package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSpeechBenchmarksParsingAndMatching(t *testing.T) {
	aaTTSHTML := `<script>self.__next_f.push([1,"1:[{\"id\":\"1\",\"name\":\"Eleven v4, ElevenLabs\",\"slug\":\"elevenlabs_eleven-v4\",\"pricePer1mCharacters\":80,\"isRepresentative\":true,\"host\":{\"slug\":\"elevenlabs\"},\"model\":{\"slug\":\"eleven-v4\",\"qualityElo\":1234.5,\"qualityEloCi95Lower\":1220.1,\"qualityEloCi95Upper\":1248.9,\"releaseDate\":\"2026-10-15\",\"creator\":{\"slug\":\"elevenlabs\"}},\"latencyPerformance\":{\"medianTimeToFirstAudioMs\":153.85,\"p90TimeToFirstAudioMs\":177.65,\"medianFirstAudioChunkMs\":115.4,\"medianEnergyOnsetOffsetMs\":25,\"progressiveAudio\":true,\"sampleCount\":84},\"performance\":{\"medianCharactersPerSecond\":169.42}}]\n"])</script>`
	aaSTTOfflineHTML := `<script>self.__next_f.push([1,"2:[{\"id\":\"2\",\"name\":\"Scribe v3, ElevenLabs\",\"defaultSelectedApi\":true,\"aaWerIndex\":0.018711,\"host\":{\"slug\":\"elevenlabs\"},\"model\":{\"name\":\"Scribe v3\",\"releaseDate\":\"2026-10-10\",\"creator\":{\"slug\":\"elevenlabs\"}},\"performance\":{\"medianSpeedFactor\":107.46}}]\n"])</script>`
	aaSTTStreamHTML := `<script>self.__next_f.push([1,"3:[{\"id\":\"3\",\"name\":\"Qwen Audio 3.1 ASR Flash Message Streaming\",\"aaWerStreamingIndex\":0.018709,\"timeToFirstPartialTranscriptSeconds\":0.2106,\"timeToFinalTranscriptSeconds\":0.793,\"host\":{\"slug\":\"alibaba_cloud\"},\"model\":{\"name\":\"Qwen Audio 3.1 ASR Flash Message Streaming\",\"creator\":{\"slug\":\"alibaba\"}}}]\n"])</script>`
	covalTTSHTML := `<script>self.__next_f.push([1,"{\"provider\":\"elevenlabs\",\"model\":\"eleven_v4\",\"metric_type\":\"TTFA\",\"avg_value\":241.4,\"p50\":220,\"p90\":236.2,\"sample_count\":48,\"insufficient_samples\":false}{\"provider\":\"elevenlabs\",\"model\":\"eleven_v4\",\"metric_type\":\"WER\",\"avg_value\":1.714,\"p50\":\"$NaN\",\"sample_count\":660,\"insufficient_samples\":false}{\"provider\":\"alibaba\",\"model\":\"qwen3-tts-flash-realtime\",\"metric_type\":\"TTFA\",\"avg_value\":185.2,\"p50\":180.5,\"p90\":205.1,\"sample_count\":48,\"insufficient_samples\":false}"])</script>`
	covalSTTHTML := `<script>self.__next_f.push([1,"{\"provider\":\"elevenlabs\",\"model\":\"scribe_v3_live\",\"metric_type\":\"TTFS\",\"avg_value\":0.075,\"p50\":0.088,\"p90\":0.103,\"sample_count\":48,\"insufficient_samples\":false}{\"provider\":\"elevenlabs\",\"model\":\"scribe_v3_live\",\"metric_type\":\"TTFT\",\"avg_value\":0.31,\"p50\":0.32,\"sample_count\":48,\"insufficient_samples\":false}{\"provider\":\"elevenlabs\",\"model\":\"scribe_v3_live\",\"metric_type\":\"WER\",\"avg_value\":2.65,\"p50\":\"$NaN\",\"sample_count\":1200,\"insufficient_samples\":false}"])</script>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/aa-tts":
			_, _ = w.Write([]byte(aaTTSHTML))
		case "/aa-stt":
			_, _ = w.Write([]byte(aaSTTOfflineHTML))
		case "/aa-stt-streaming":
			_, _ = w.Write([]byte(aaSTTStreamHTML))
		case "/coval-tts":
			_, _ = w.Write([]byte(covalTTSHTML))
		case "/coval-stt":
			_, _ = w.Write([]byte(covalSTTHTML))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	ev := Object{"id": "ev-bench"}
	seed := func(sourceID, officialID, modelType, currency string, comps []Object) {
		if _, gErr := a.store.Get("sources", sourceID); gErr == ErrNotFound {
			_, _ = a.store.Put("sources", sourceID, Object{
				"id": sourceID, "name": sourceID, "publisher_id": sourceID, "enabled": true, "status": "fetched",
			}, 0)
		}
		ok, err := a.upsertExtractedModelAndPrice(
			Resource{ID: sourceID, Data: Object{"publisher_id": sourceID}},
			ev, officialID, officialID, currency, comps, Object{"model_type": modelType},
		)
		if err != nil || !ok {
			t.Fatalf("seed %s/%s failed: ok=%v err=%v", sourceID, officialID, ok, err)
		}
	}

	seed("elevenlabs", "eleven_v4", "tts", "USD", []Object{{"dimension": "input", "amount": "0.08", "unit_size": "1000", "unit": "character"}})
	seed("elevenlabs", "scribe_v3", "asr", "USD", []Object{{"dimension": "input", "amount": "0.2", "unit_size": "1", "unit": "hour"}})
	seed("elevenlabs", "scribe_v3_live", "asr", "USD", []Object{{"dimension": "input", "amount": "0.22", "unit_size": "1", "unit": "hour"}})
	seed("alibaba-qwen", "qwen-audio-3.1-asr-flash-streaming", "asr", "CNY", []Object{{"dimension": "input", "amount": "6", "unit_size": "1000000", "unit": "token"}, {"dimension": "output", "amount": "4.5", "unit_size": "1000000", "unit": "token"}})
	seed("alibaba-qwen", "qwen3-tts-flash-realtime", "tts", "CNY", []Object{{"dimension": "input", "amount": "1", "unit_size": "10000", "unit": "character"}})
	// Also seed a regular LLM so ValidateGitHubPagesOutput has LLM exports
	seed("openai", "gpt-5", "", "USD", []Object{{"dimension": "input", "amount": "1.25", "unit_size": "1000000", "unit": "token"}, {"dimension": "output", "amount": "10", "unit_size": "1000000", "unit": "token"}})

	res := a.syncSpeechBenchmarksWithURLs(t.Context(), speechBenchmarkSourceURLs{
		AATTS:          srv.URL + "/aa-tts",
		AASTTOffline:   srv.URL + "/aa-stt",
		AASTTStreaming: srv.URL + "/aa-stt-streaming",
		CovalTTS:       srv.URL + "/coval-tts",
		CovalSTT:       srv.URL + "/coval-stt",
	})
	if str(res, "status") != "ok" {
		t.Fatalf("expected status=ok, got %+v", res)
	}
	if integer(res, "models_updated") != 5 {
		t.Fatalf("expected 5 speech models updated, got %+v", res)
	}

	// Verify Open Data extraction preserves AA primary & Coval supplement cleanly without mixing
	outDir := filepath.Join(t.TempDir(), "site")
	summary, err := a.BuildPublicOpenDataFeed(outDir, "7.0", nil)
	if err != nil {
		t.Fatalf("BuildPublicOpenDataFeed failed: %v", err)
	}
	if summary.ModelsWithSpeechPerf != 5 {
		t.Fatalf("expected ModelsWithSpeechPerf=5, got %d", summary.ModelsWithSpeechPerf)
	}

	rawModels, err := os.ReadFile(filepath.Join(outDir, "api", "v1", "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(rawModels, &doc); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, m := range doc.Models {
		byID[str(m, "id")] = m
	}

	// eleven_v4: primary AA (ttfa_ms=153.9, elo=1234.5) + coval subobject (ttfa_ms=220) + backfilled release date
	ev4 := byID["eleven_v4"]
	if str(ev4, "released_at") != "2026-10-15" {
		t.Fatalf("expected backfilled released_at=2026-10-15 on eleven_v4, got %+v", ev4)
	}
	ev4SP := object(ev4, "speech_performance")
	if str(ev4SP, "source") != "artificial-analysis" || str(ev4SP, "latency_source") != "artificial-analysis" {
		t.Fatalf("unexpected eleven_v4 speech_performance source: %+v", ev4SP)
	}
	if v, ok := speechFloat(ev4SP, "ttfa_ms"); !ok || v != 153.9 {
		t.Fatalf("expected eleven_v4 AA ttfa_ms=153.9, got %+v", ev4SP)
	}
	if cov := object(ev4SP, "coval"); len(cov) == 0 {
		t.Fatalf("expected coval sub-object preserved on eleven_v4: %+v", ev4SP)
	}

	// qwen3-tts-flash-realtime: Coval-only
	qTTS := object(byID["qwen3-tts-flash-realtime"], "speech_performance")
	if str(qTTS, "source") != "coval" || str(qTTS, "latency_source") != "coval" {
		t.Fatalf("expected coval source on qwen3-tts-flash-realtime, got %+v", qTTS)
	}

	// scribe_v3: AA offline (wer=1.87%, speed_factor=107.5)
	sc3 := object(byID["scribe_v3"], "speech_performance")
	if v, _ := speechFloat(sc3, "wer_percent"); v != 1.87 {
		t.Fatalf("expected scribe_v3 wer_percent=1.87, got %+v", sc3)
	}
	if v, _ := speechFloat(sc3, "speed_factor"); v != 107.5 {
		t.Fatalf("expected scribe_v3 speed_factor=107.5, got %+v", sc3)
	}

	// scribe_v3_live: Coval streaming (final_latency_ms=88, ttfp_ms=320, streaming_wer_percent=2.65)
	sc3L := object(byID["scribe_v3_live"], "speech_performance")
	if v, _ := speechFloat(sc3L, "final_latency_ms"); v != 88 {
		t.Fatalf("expected scribe_v3_live final_latency_ms=88, got %+v", sc3L)
	}

	// qwen-audio-3.1-asr-flash-streaming: AA streaming (ttfp_ms=210.6, final_latency_ms=793)
	qASR := object(byID["qwen-audio-3.1-asr-flash-streaming"], "speech_performance")
	if v, _ := speechFloat(qASR, "ttfp_ms"); v != 210.6 {
		t.Fatalf("expected qwen-audio-3.1-asr-flash-streaming ttfp_ms=210.6, got %+v", qASR)
	}
}

func TestAuditSpeechBenchmarkCoverageAgainstCatalog(t *testing.T) {
	probeDir := os.Getenv("SPEECH_BENCH_PROBE_DIR")
	if probeDir == "" {
		t.Skip("set SPEECH_BENCH_PROBE_DIR to audit live probe matching against catalog.json")
	}
	readProbe := func(name string) string {
		b, err := os.ReadFile(filepath.Join(probeDir, name))
		if err != nil {
			t.Fatalf("read probe %s: %v", name, err)
		}
		return string(b)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/aa-tts":
			_, _ = w.Write([]byte(readProbe("aa-tts.html")))
		case "/aa-stt":
			_, _ = w.Write([]byte(readProbe("aa-stt.html")))
		case "/aa-stt-streaming":
			_, _ = w.Write([]byte(readProbe("aa-stt-streaming.html")))
		case "/coval-tts":
			_, _ = w.Write([]byte(readProbe("coval-tts.html")))
		case "/coval-stt":
			_, _ = w.Write([]byte(readProbe("coval-stt.html")))
		}
	}))
	defer srv.Close()

	a, err := New(Config{DataDir: t.TempDir(), Sources: filepath.Join("..", "..", "data", "source-recipes.json")})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()

	res := a.syncSpeechBenchmarksWithURLs(t.Context(), speechBenchmarkSourceURLs{
		AATTS:          srv.URL + "/aa-tts",
		AASTTOffline:   srv.URL + "/aa-stt",
		AASTTStreaming: srv.URL + "/aa-stt-streaming",
		CovalTTS:       srv.URL + "/coval-tts",
		CovalSTT:       srv.URL + "/coval-stt",
	})
	t.Logf("SYNC SUMMARY: %+v", res)

	models, _ := a.store.List("models")
	matched, unmatched := 0, 0
	for _, m := range models {
		mt := normalizeModelType(str(m.Data, "model_type"))
		if mt != "asr" && mt != "tts" {
			continue
		}
		sp := extractPublicSpeechPerformance(m.Data)
		if len(sp) > 0 {
			matched++
			t.Logf("MATCH   [%s] %s / %s -> src=%s lat_src=%s ttfa=%v cps=%v elo=%v wer=%v swer=%v sf=%v ttfp=%v final=%v",
				mt, str(m.Data, "source_id"), str(m.Data, "official_id"),
				str(sp, "source"), str(sp, "latency_source"),
				sp["ttfa_ms"], sp["chars_per_second"], sp["elo"],
				sp["wer_percent"], sp["streaming_wer_percent"], sp["speed_factor"],
				sp["ttfp_ms"], sp["final_latency_ms"])
		} else {
			unmatched++
		}
	}
	t.Logf("TOTAL matched=%d unmatched=%d", matched, unmatched)
}

func TestSpeechBenchmarksCekuraHFOpenASRTTSArenaAndChannelIntrinsic(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	seed := func(id, sid, pub, basis, oid, mt string) {
		_, _ = a.store.Put("sources", sid, Object{"id": sid, "name": sid, "publisher_id": pub, "enabled": true}, 0)
		_, err := a.store.Put("models", id, Object{
			"id": id, "official_id": oid, "source_id": sid, "publisher_id": pub, "basis": basis, "model_type": mt,
		}, 0)
		if err != nil {
			t.Fatalf("put model %s: %v", id, err)
		}
	}

	// Official models filled by Cekura & TTS Arena V2
	seed("oa-mini-tts", "openai", "openai", "official", "gpt-4o-mini-tts", "tts")
	seed("oa-mini-asr", "openai", "openai", "official", "gpt-4o-mini-transcribe", "asr")
	seed("fish-s1", "fish-audio", "fish-audio", "official", "transcribe-stream-1", "asr")
	seed("qwen-cosy2", "alibaba-qwen", "alibaba-qwen", "official", "cosyvoice-v2", "tts")
	// Channel models filled by HF Open ASR, TTS Arena V2, and AA intrinsic-only Elo (STRICTLY NO LATENCY!)
	seed("sf-qwen3-asr", "siliconflow", "alibaba-qwen", "channel", "Qwen/Qwen3-ASR-1.7B", "asr")
	seed("tg-kokoro", "together-ai", "hexgrad", "channel", "hexgrad/Kokoro-82M", "tts")
	seed("ali-minimax-02", "alibaba-qwen", "minimax-cn", "channel", "MiniMax/speech-02-hd", "tts")

	cekuraTTS := `[{"@type":"PropertyValue","name":"Median non-streaming latency (GPT-4o mini TTS)","value":688,"unitText":"milliseconds"}]`
	cekuraSTT := `[
		{"@type":"PropertyValue","name":"Pipecat Dataset word error rate (GPT-4o Mini Transcribe)","value":2.06,"unitText":"percent"},
		{"@type":"PropertyValue","name":"Ocular Dataset word error rate (GPT-4o Mini Transcribe)","value":4.45,"unitText":"percent"},
		{"@type":"PropertyValue","name":"Pipecat Dataset word error rate (Fish Audio Transcribe Stream 1)","value":1.86,"unitText":"percent"},
		{"@type":"PropertyValue","name":"Ocular Dataset word error rate (Fish Audio Transcribe Stream 1)","value":2.78,"unitText":"percent"}
	]`
	hfOpenASR := `[{"rank":7,"modelId":"Qwen/Qwen3-ASR-1.7B","value":5.76}]`
	ttsArena := `{"rows":[
		{"rank":3,"id":"minimax-speech-02-hd","name":"MiniMax Speech 02 HD","url":"https://minimax.io/","elo":1584,"uncertainty":21,"winRate":68.2,"totalVotes":410},
		{"rank":28,"id":"kokoro-v1","name":"Kokoro v1.0","url":"","elo":1476,"uncertainty":18,"winRate":54.1,"totalVotes":520},
		{"rank":40,"id":"cosyvoice-2","name":"CosyVoice 2.0","url":"","elo":1380,"uncertainty":25,"winRate":49.0,"totalVotes":260}
	]}`
	aaTTSPayload := `[{"slug":"minimax_speech-02-hd","name":"Speech 02 HD","host":{"name":"MiniMax","slug":"minimax"},"model":{"slug":"speech-02-hd","creator":{"name":"MiniMax","slug":"minimax"},"qualityElo":1155.2,"qualityEloCi95Lower":1140,"qualityEloCi95Upper":1170},"pricePer1mCharacters":100,"latencyPerformance":{"medianTimeToFirstAudioMs":290.5},"performance":{"medianCharactersPerSecond":88.4},"isRepresentative":true}]`
	aaTTSQuoted, _ := json.Marshal(`5:["$","div",null,{"models":` + aaTTSPayload + `}]`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/aa-tts":
			_, _ = w.Write([]byte(`<script>self.__next_f.push([1,` + string(aaTTSQuoted) + `])</script>`))
		case "/cekura-tts":
			_, _ = w.Write([]byte(`<script type="application/ld+json">` + cekuraTTS + `</script>`))
		case "/cekura-stt":
			_, _ = w.Write([]byte(`<script type="application/ld+json">` + cekuraSTT + `</script>`))
		case "/hf-asr":
			_, _ = w.Write([]byte(hfOpenASR))
		case "/tts-arena":
			_, _ = w.Write([]byte(ttsArena))
		}
	}))
	defer srv.Close()

	res := a.syncSpeechBenchmarksWithURLs(t.Context(), speechBenchmarkSourceURLs{
		AATTS:      srv.URL + "/aa-tts",
		CekuraTTS:  srv.URL + "/cekura-tts",
		CekuraSTT:  srv.URL + "/cekura-stt",
		HFOpenASR:  srv.URL + "/hf-asr",
		TTSArenaV2: srv.URL + "/tts-arena",
	})
	if str(res, "status") != "ok" {
		t.Fatalf("expected status ok, got %+v", res)
	}

	// 1. Cekura TTS filled gpt-4o-mini-tts (688ms)
	m1, _ := a.store.Get("models", "oa-mini-tts")
	sp1 := extractPublicSpeechPerformance(m1.Data)
	if v, _ := speechFloat(sp1, "ttfa_ms"); v != 688 || str(sp1, "latency_source") != "cekura" {
		t.Fatalf("expected gpt-4o-mini-tts ttfa_ms=688 from cekura, got %+v", sp1)
	}

	// 2. Cekura STT filled gpt-4o-mini-transcribe (avg of 2.06 and 4.45 = 3.26) & fish transcribe-stream-1
	m2, _ := a.store.Get("models", "oa-mini-asr")
	sp2 := extractPublicSpeechPerformance(m2.Data)
	if v, _ := speechFloat(sp2, "wer_percent"); v != 3.26 || str(sp2, "wer_source") != "cekura" {
		t.Fatalf("expected gpt-4o-mini-transcribe wer_percent=3.26 from cekura, got %+v", sp2)
	}
	m3, _ := a.store.Get("models", "fish-s1")
	sp3 := extractPublicSpeechPerformance(m3.Data)
	if v, _ := speechFloat(sp3, "streaming_wer_percent"); v != 2.32 || str(sp3, "wer_source") != "cekura" {
		t.Fatalf("expected fish transcribe-stream-1 streaming_wer_percent=2.32 from cekura, got %+v", sp3)
	}

	// 3. HF Open ASR filled siliconflow Qwen/Qwen3-ASR-1.7B WER=5.76%
	m4, _ := a.store.Get("models", "sf-qwen3-asr")
	sp4 := extractPublicSpeechPerformance(m4.Data)
	if v, _ := speechFloat(sp4, "wer_percent"); v != 5.76 || str(sp4, "wer_source") != "hf-open-asr" {
		t.Fatalf("expected Qwen3-ASR-1.7B wer_percent=5.76 from hf-open-asr, got %+v", sp4)
	}

	// 4. TTS Arena V2 filled CosyVoice v2 & Kokoro-82M with elo_source=tts-arena-v2 and NO latency
	m5, _ := a.store.Get("models", "qwen-cosy2")
	sp5 := extractPublicSpeechPerformance(m5.Data)
	if v, _ := speechFloat(sp5, "elo"); v != 1380 || str(sp5, "elo_source") != "tts-arena-v2" || sp5["ttfa_ms"] != nil {
		t.Fatalf("expected cosyvoice-v2 elo=1380 from tts-arena-v2 without latency, got %+v", sp5)
	}
	m6, _ := a.store.Get("models", "tg-kokoro")
	sp6 := extractPublicSpeechPerformance(m6.Data)
	if v, _ := speechFloat(sp6, "elo"); v != 1476 || str(sp6, "elo_source") != "tts-arena-v2" || sp6["ttfa_ms"] != nil {
		t.Fatalf("expected Kokoro-82M elo=1476 from tts-arena-v2 without latency, got %+v", sp6)
	}

	// 5. Channel MiniMax/speech-02-hd on alibaba-qwen got AA Elo (1155.2, elo_source=artificial-analysis) + TTS Arena V2 sub-object,
	//    AND STRICTLY ZERO first-party latency (ttfa_ms MUST be nil!)
	m7, _ := a.store.Get("models", "ali-minimax-02")
	sp7 := extractPublicSpeechPerformance(m7.Data)
	if v, _ := speechFloat(sp7, "elo"); v != 1155.2 || str(sp7, "elo_source") != "artificial-analysis" {
		t.Fatalf("expected channel MiniMax/speech-02-hd AA Elo=1155.2, got %+v", sp7)
	}
	if sp7["ttfa_ms"] != nil || sp7["chars_per_second"] != nil {
		t.Fatalf("channel model MUST NOT inherit first-party latency/speed! got %+v", sp7)
	}
	if len(object(sp7, "tts_arena_v2")) == 0 {
		t.Fatalf("expected tts_arena_v2 sub-object on channel MiniMax/speech-02-hd, got %+v", sp7)
	}
}

func TestCekuraTTSAutoRowsSchemaAndEmptyGuard(t *testing.T) {
	a, err := New(Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("New app: %v", err)
	}
	defer a.Close()

	seed := func(id, sid, pub, basis, oid, mt string) {
		_, _ = a.store.Put("sources", sid, Object{"id": sid, "name": sid, "publisher_id": pub, "enabled": true}, 0)
		_, err := a.store.Put("models", id, Object{
			"id": id, "official_id": oid, "source_id": sid, "publisher_id": pub, "basis": basis, "model_type": mt,
		}, 0)
		if err != nil {
			t.Fatalf("put model %s: %v", id, err)
		}
	}

	seed("xai-grok-tts", "xai", "xai", "official", "grok-tts", "tts")
	seed("ms-mai-v21", "microsoft", "microsoft", "official", "mai-voice-2.1", "tts")
	seed("ali-qwen3-tts", "alibaba-qwen", "alibaba-qwen", "official", "qwen3-tts", "tts")

	cekuraRowsPayload := `[{"id":"xai-grok-tts","elo":1031,"low":1001,"high":1061,"latencyMs":376,"latencyP90Ms":474,"streamsText":true,"name":"Grok TTS","vendor":"xAI"},{"id":"mai-voice-2-1","elo":946,"low":916,"high":976,"latencyMs":1011,"latencyP90Ms":1505,"streamsText":false,"name":"MAI-Voice-2.1","vendor":"Microsoft"},{"id":"qwen3-tts-deepinfra","elo":920,"low":890,"high":950,"latencyMs":845,"latencyP90Ms":1117,"streamsText":false,"name":"Qwen3-TTS","vendor":"Alibaba Qwen (via DeepInfra)"}]`
	quoted, _ := json.Marshal(`5:["$","div",null,{"rows":` + cekuraRowsPayload + `}]`)
	cekuraHTML := `<script>self.__next_f.push([1,` + string(quoted) + `])</script>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cekura-tts":
			_, _ = w.Write([]byte(cekuraHTML))
		case "/empty-tts":
			_, _ = w.Write([]byte(`<html><body>No benchmark rows</body></html>`))
		}
	}))
	defer srv.Close()

	res := a.syncSpeechBenchmarksWithURLs(t.Context(), speechBenchmarkSourceURLs{
		CekuraTTS: srv.URL + "/cekura-tts",
	})
	if str(res, "status") != "ok" {
		t.Fatalf("expected status=ok, got %+v", res)
	}
	if integer(res, "total_records") != 3 {
		t.Fatalf("expected 3 cekura_tts records, got %+v", res)
	}

	// 1. Grok TTS receives streaming TTFA=376, P90=474, and fallback ELO=1031 from Cekura.
	mGrok, _ := a.store.Get("models", "xai-grok-tts")
	spGrok := extractPublicSpeechPerformance(mGrok.Data)
	if v, _ := speechFloat(spGrok, "ttfa_ms"); v != 376 || str(spGrok, "latency_source") != "cekura" {
		t.Fatalf("expected grok-tts ttfa_ms=376 from cekura, got %+v", spGrok)
	}
	if v, _ := speechFloat(spGrok, "ttfa_p90_ms"); v != 474 {
		t.Fatalf("expected grok-tts ttfa_p90_ms=474, got %+v", spGrok)
	}
	if v, _ := speechFloat(spGrok, "elo"); v != 1031 || str(spGrok, "elo_source") != "cekura" {
		t.Fatalf("expected grok-tts fallback elo=1031 from cekura, got %+v", spGrok)
	}

	// 2. MAI-Voice-2.1 receives non-streaming TTFA=1011 & ELO=946.
	mMAI, _ := a.store.Get("models", "ms-mai-v21")
	spMAI := extractPublicSpeechPerformance(mMAI.Data)
	if v, _ := speechFloat(spMAI, "ttfa_ms"); v != 1011 || str(spMAI, "latency_type") != "non-streaming" {
		t.Fatalf("expected mai-voice-2.1 non-streaming ttfa_ms=1011, got %+v", spMAI)
	}

	// 3. DeepInfra-hosted Qwen3-TTS MUST NOT leak latency onto Alibaba official qwen3-tts.
	mAli, _ := a.store.Get("models", "ali-qwen3-tts")
	if spAli := extractPublicSpeechPerformance(mAli.Data); len(spAli) != 0 {
		t.Fatalf("DeepInfra-hosted cekura row must not attach to alibaba-qwen official model, got %+v", spAli)
	}

	// 4. Empty parse result MUST surface status=empty + error instead of silent status=ok.
	emptyRes := a.syncSpeechBenchmarksWithURLs(t.Context(), speechBenchmarkSourceURLs{
		CekuraTTS: srv.URL + "/empty-tts",
	})
	if str(emptyRes, "status") != "failed" || len(stringsFromField(emptyRes, "errors")) == 0 {
		t.Fatalf("expected empty parse to surface error & status=failed, got %+v", emptyRes)
	}
	if srcStatus := str(object(object(emptyRes, "sources"), "cekura_tts"), "status"); srcStatus != "empty" {
		t.Fatalf("expected cekura_tts status=empty, got %+v", emptyRes["sources"])
	}
}
