package providers

import (
	"testing"
)

func TestNewSpeechAndCloudProviders(t *testing.T) {
	// 1. Microsoft Azure Speech (data-amount JSON) + Foundry Models + Retail API
	azSpeechHTML := `<table>
<tr><th>Category</th><th>Features</th><th>Price</th></tr>
<tr><td>Speech to Text (per second billing)</td><td>Standard Transcription</td><td>Real-time Transcription: <span class='price-data ' data-amount='{"regional":{"us-east":1.0}}'>-</span> per hour Fast Transcription: <span class='price-data ' data-amount='{"regional":{"us-east":0.36}}'>-</span> per hour MAI Transcribe-2: <span class='price-data ' data-amount='{"regional":{"us-east":0.1}}'>-</span> per hour MAI Transcribe-1.5: <span class='price-data ' data-amount='{"regional":{"us-east":0.36}}'>-</span> per hour Batch Transcription: <span class='price-data ' data-amount='{"regional":{"us-east":0.18}}'>-</span> per hour</td></tr>
<tr><td>Text to Speech</td><td>Standard Voice</td><td>Neural/Neural HD Flash (real-time and batch): <span class='price-data ' data-amount='{"regional":{"us-east":15.0}}'>-</span> per 1M characters Neural HD (real-time, partner voices and batch): <span class='price-data ' data-amount='{"regional":{"us-east":22.0}}'>-</span> per 1M characters MAI-Voice: <span class='price-data ' data-amount='{"regional":{"us-east":22.0}}'>-</span> per 1M characters</td></tr>
</table>`
	msSpeech, err := (&MicrosoftProvider{}).Parse(azSpeechHTML, "https://azure.microsoft.com/en-us/pricing/details/cognitive-services/speech-services/")
	if err != nil {
		t.Fatalf("Microsoft Speech Parse: %v", err)
	}
	for _, want := range []struct {
		id, mt, amt, unit string
	}{
		{"mai-transcribe-2.5", "asr", "0.1", "hour"},
		{"mai-transcribe-2", "asr", "0.1", "hour"},
		{"mai-transcribe-1.5", "asr", "0.36", "hour"},
		{"azure-speech-stt-realtime", "asr", "1", "hour"},
		{"azure-speech-stt-batch", "asr", "0.18", "hour"},
		{"mai-voice-1", "tts", "22", "character"},
		{"mai-voice-2.1", "tts", "22", "character"},
		{"azure-speech-tts-neural", "tts", "15", "character"},
		{"azure-speech-tts-neural-hd", "tts", "22", "character"},
	} {
		m, ok := findExtracted(msSpeech, want.id)
		if !ok || m.ModelType != want.mt || m.Components[0].Amount != want.amt || m.Components[0].Unit != want.unit {
			t.Fatalf("Microsoft Speech %s mismatch: got %+v (ok=%v)", want.id, m, ok)
		}
	}

	azMSHTML := `<table>
<tr><th>Models</th><th>Input (Per 1M tokens)</th><th>Cached Input (Per 1M tokens)</th><th>Output (Per 1M tokens)</th></tr>
<tr><td>MAI-Thinking-1 Global</td><td><span class='price-data' data-amount='{"regional":{"us-east":2.0}}'>-</span></td><td><span class='price-data' data-amount='{"regional":{"us-east":0.2}}'>-</span></td><td><span class='price-data' data-amount='{"regional":{"us-east":8.0}}'>-</span></td></tr>
<tr><td>MAI-Image-2 Global</td><td><span class='price-data' data-amount='{"regional":{"us-east":5.0}}'>-</span></td><td>N/A</td><td><span class='price-data' data-amount='{"regional":{"us-east":33.0}}'>-</span></td></tr>
</table>
<table>
<tr><th>Models</th><th>Context</th><th>Input (Per 1M tokens)</th><th>Output (Per 1M tokens)</th></tr>
<tr><td>Phi-4</td><td>128K</td><td><span class='price-data' data-amount='{"regional":{"us-east":0.125}}'>-</span></td><td><span class='price-data' data-amount='{"regional":{"us-east":0.5}}'>-</span></td></tr>
</table>`
	msModels, err := (&MicrosoftProvider{}).Parse(azMSHTML, "https://azure.microsoft.com/en-us/pricing/details/ai-foundry-models/microsoft/")
	if err != nil {
		t.Fatalf("Microsoft Models Parse: %v", err)
	}
	if m, ok := findExtracted(msModels, "mai-thinking-1"); !ok || len(m.Components) != 3 || m.Components[0].Amount != "2" {
		t.Fatalf("unexpected mai-thinking-1: %+v", m)
	}
	if m, ok := findExtracted(msModels, "phi-4"); !ok || m.Components[0].Amount != "0.125" || m.Components[1].Amount != "0.5" {
		t.Fatalf("unexpected phi-4: %+v", m)
	}
	if _, ok := findExtracted(msModels, "mai-image-2"); ok {
		t.Fatalf("expected MAI-Image-2 to be excluded")
	}

	azRetailJSON := `{"Items":[
		{"productName":"MAI Models","skuName":"MAI-Code-2-Flash Inp glbl","retailPrice":0.05,"unitOfMeasure":"1M","type":"Consumption"},
		{"productName":"MAI Models","skuName":"MAI-Code-2-Flash Opt glbl","retailPrice":0.25,"unitOfMeasure":"1M","type":"Consumption"},
		{"productName":"MAI Models","skuName":"MAI-Code-2-Flash Cd Inp glbl","retailPrice":0.005,"unitOfMeasure":"1M","type":"Consumption"},
		{"productName":"MAI Models","skuName":"MAI code 2 flash RFT Gl","retailPrice":80,"unitOfMeasure":"1 Hour","type":"Consumption"}
	]}`
	msRetail, err := (&MicrosoftProvider{}).Parse(azRetailJSON, "https://prices.azure.com/api/retail/prices")
	if err != nil {
		t.Fatalf("Microsoft Retail JSON Parse: %v", err)
	}
	if m, ok := findExtracted(msRetail, "mai-code-2-flash"); !ok || len(m.Components) != 3 || m.Components[0].Amount != "0.05" {
		t.Fatalf("unexpected mai-code-2-flash: %+v", m)
	}

	// 2. Google Cloud Speech (Chirp 3 STT + Chirp 3 HD TTS)
	gcpSTT := `<table>
<tr><th>Category</th><th>Model</th><th>Price (USD)</th></tr>
<tr><td>Recognition (sku:3099-B70F-0949)</td><td>Standard</td><td>0 minute to 500,000 minute $0.016 / 1 minute</td></tr>
<tr><td>Dynamic Batch Recognition (sku:7700-6778-EF8E)</td><td>Standard</td><td>$0.003 / 1 minute</td></tr>
</table>`
	gSTT, err := (&GoogleGeminiProvider{}).Parse(gcpSTT, "https://cloud.google.com/speech-to-text/pricing?hl=en")
	if err != nil {
		t.Fatalf("GCP STT Parse: %v", err)
	}
	if m, ok := findExtracted(gSTT, "chirp-3"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.016" {
		t.Fatalf("unexpected chirp-3: %+v", m)
	}
	if m, ok := findExtracted(gSTT, "chirp-3-batch"); !ok || m.Components[0].Amount != "0.003" {
		t.Fatalf("unexpected chirp-3-batch: %+v", m)
	}

	gcpTTS := `<table>
<tr><th>Model</th><th>Free usage limit</th><th>Price after free usage limit is reached</th></tr>
<tr><td>Chirp 3: HD voices (sku:F977-2280-6F1B)</td><td>0 to 1 million characters</td><td>US$0.00003 per character (US$30 per 1 million characters)</td></tr>
<tr><td>Neural2 voices (sku:FEBD-04B6-769B)</td><td>0 to 1 million characters</td><td>US$0.000016 per character (US$16 per 1 million characters)</td></tr>
</table>`
	gTTS, err := (&GoogleGeminiProvider{}).Parse(gcpTTS, "https://cloud.google.com/text-to-speech/pricing?hl=en")
	if err != nil {
		t.Fatalf("GCP TTS Parse: %v", err)
	}
	if m, ok := findExtracted(gTTS, "chirp-3-hd"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "30" {
		t.Fatalf("unexpected chirp-3-hd: %+v", m)
	}

	// 3. AWS Polly & Transcribe JSON
	pollyJSON := `{"offerCode":"AmazonPolly","products":{"S1":{"attributes":{"usagetype":"USE1-SynthesizeSpeechGenerative-Characters"}}},"terms":{"OnDemand":{"S1":{"O1":{"priceDimensions":{"D1":{"pricePerUnit":{"USD":"0.00003"},"unit":"Characters"}}}}}}}`
	pollyModels, err := (&AmazonNovaProvider{}).Parse(pollyJSON, "https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonPolly/current/us-east-1/index.json")
	if err != nil {
		t.Fatalf("AWS Polly Parse: %v", err)
	}
	if m, ok := findExtracted(pollyModels, "polly-generative"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "30" {
		t.Fatalf("unexpected polly-generative: %+v", m)
	}

	trJSON := `{"offerCode":"transcribe","products":{"T1":{"attributes":{"usagetype":"USE1-StreamingAudio"}}},"terms":{"OnDemand":{"T1":{"O1":{"priceDimensions":{"D1":{"beginRange":"0","pricePerUnit":{"USD":"0.0001667"},"unit":"seconds"}}}}}}}`
	trModels, err := (&AmazonNovaProvider{}).Parse(trJSON, "https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/transcribe/current/us-east-1/index.json")
	if err != nil {
		t.Fatalf("AWS Transcribe Parse: %v", err)
	}
	if m, ok := findExtracted(trModels, "amazon-transcribe-streaming"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "second" {
		t.Fatalf("unexpected amazon-transcribe-streaming: %+v", m)
	}

	// 4. Cartesia
	cartMD := `## Plans
- **Pro** ($5/mo): 100K credits / month
- **Startup** ($49/mo): 1.25M credits / month
### Text to Speech
Sonic-3.6
- Minutes included monthly: 1 character costs 1 credit for TTS.
### Speech to Text
Ink-2
- Hours included monthly: One second of audio roughly costs 3 credits for STT.`
	cartModels, err := (&CartesiaProvider{}).Parse(cartMD, "https://www.cartesia.ai/pricing")
	if err != nil {
		t.Fatalf("Cartesia Parse: %v", err)
	}
	if m, ok := findExtracted(cartModels, "sonic-3.6"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "39.2" {
		t.Fatalf("unexpected sonic-3.6: %+v", m)
	}
	if m, ok := findExtracted(cartModels, "ink-2"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected ink-2: %+v", m)
	}

	// 5. Speechmatics & Gladia
	smMD := `| Mode | Model | Current list rate | Original rate before promotion |
| --- | --- | --- | --- |
| Pre-recorded | Melia 1 | 0.24 | — |
| Real-time | Linden 1 | 0.3 | 0.4 |`
	smModels, err := (&SpeechmaticsProvider{}).Parse(smMD, "https://www.speechmatics.com/pricing")
	if err != nil {
		t.Fatalf("Speechmatics Parse: %v", err)
	}
	if m, ok := findExtracted(smModels, "speechmatics-melia-1"); !ok || m.Components[0].Amount != "0.24" {
		t.Fatalf("unexpected speechmatics-melia-1: %+v", m)
	}
	if m, ok := findExtracted(smModels, "speechmatics-linden-1-realtime"); !ok || m.Components[0].Amount != "0.3" {
		t.Fatalf("unexpected speechmatics-linden-1-realtime: %+v", m)
	}

	glMD := `## Async volume discounts (Self-serve)
| Monthly volume | Solaria-1 | Solaria-3 |
| --- | --- | --- |
| 0 - 100 hours | 0.28€/hr | 0.17€/hr |
## Real-time volume discounts (Self-serve)
| Monthly volume | Solaria-1 | Solaria-3 |
| --- | --- | --- |
| 0 - 100 hours | 0.43€/hr | 0.35€/hr |`
	glModels, err := (&GladiaProvider{}).Parse(glMD, "https://www.gladia.io/pricing")
	if err != nil {
		t.Fatalf("Gladia Parse: %v", err)
	}
	if m, ok := findExtracted(glModels, "solaria-3"); !ok || m.Currency != "EUR" || m.Components[0].Amount != "0.17" {
		t.Fatalf("unexpected solaria-3: %+v", m)
	}
	if m, ok := findExtracted(glModels, "solaria-3-realtime"); !ok || m.Currency != "EUR" || m.Components[0].Amount != "0.35" {
		t.Fatalf("unexpected solaria-3-realtime: %+v", m)
	}

	// 6. Inworld, Soniox, Rime, Gradium, Smallest, Rev AI, Boson, Sarvam
	iwHTML := `<table><tr><th>Text-to-Speech</th><th>On-Demand</th></tr><tr><td>Realtime TTS-2</td><td>$20</td></tr><tr><td>Realtime TTS-2 Flash</td><td>$15</td></tr></table><p>STT 1 $0.10/hr</p>`
	iwModels, err := (&InworldProvider{}).Parse(iwHTML, "https://inworld.ai/pricing")
	if err != nil || len(iwModels) != 3 {
		t.Fatalf("Inworld Parse: err=%v len=%d", err, len(iwModels))
	}

	sonHTML := `<p>stt-rt-v6 Real-time streaming is $0.12/hour and async file transcription is $0.10/hour. TTS from $4 per 1M tokens. $21.50 per 1M tokens Equivalent to about $0.70/hour of generated speech.</p>`
	sonModels, err := (&SonioxProvider{}).Parse(sonHTML, "https://soniox.com/pricing")
	if err != nil || len(sonModels) != 3 {
		t.Fatalf("Soniox Parse: err=%v len=%d", err, len(sonModels))
	}

	rimeHTML := `<p>Mist v3 is $0.03 per minute, Coda v2 is $0.05 per minute, and Rime STT is free until November 19, then $0.002 per minute.</p>`
	rimeModels, err := (&RimeProvider{}).Parse(rimeHTML, "https://rime.ai/pricing")
	if err != nil || len(rimeModels) != 3 {
		t.Fatalf("Rime Parse: err=%v len=%d", err, len(rimeModels))
	}

	gradHTML := `<table><tr><th>Plan</th><th>S $33 / month</th></tr><tr><td>Usage Text-to-Speech: 1 credit / character Speech-to-Text: 2 credits / second</td><td>-</td></tr><tr><td>Credits</td><td>1M</td></tr></table>`
	gradModels, err := (&GradiumProvider{}).Parse(gradHTML, "https://gradium.ai/pricing")
	if err != nil || len(gradModels) != 2 {
		t.Fatalf("Gradium Parse: err=%v len=%d", err, len(gradModels))
	}
	if m, ok := findExtracted(gradModels, "gradium-tts"); !ok || m.Components[0].Amount != "33" {
		t.Fatalf("unexpected gradium-tts: %+v", m)
	}

	smstHTML := `<table><tr><th>Features</th><th>Pay as you go</th></tr><tr><td>Speech to text</td><td></td></tr><tr><td>Pulse (pre-recorded)</td><td>~$ 0.003 /minute</td></tr><tr><td>Pulse (realtime)</td><td>~$ 0.004 /minute</td></tr><tr><td>Text to speech</td><td></td></tr><tr><td>Lightning V3.1</td><td>~$ 0.175 / 10 K characters</td></tr></table>`
	smstModels, err := (&SmallestProvider{}).Parse(smstHTML, "https://smallest.ai/pricing")
	if err != nil || len(smstModels) != 3 {
		t.Fatalf("Smallest Parse: err=%v len=%d", err, len(smstModels))
	}

	revHTML := `<p>Reverb Transcription $0.20 per hour Reverb Foreign Language Transcription $0.30 per hour Whisper Large Transcription $0.005 per minute</p>`
	revModels, err := (&RevAIProvider{}).Parse(revHTML, "https://www.rev.ai/pricing")
	if err != nil || len(revModels) != 3 {
		t.Fatalf("Rev AI Parse: err=%v len=%d", err, len(revModels))
	}

	bosHTML := `<p>Input tokens $0.75 / 1M tokens Cached input tokens $0.25 / 1M tokens Output tokens $4.50 / 1M tokens Same price for Higgs TTS 3 and 3.1 TTS input (Chars) $0.014 / 1K chars</p>`
	bosModels, err := (&BosonProvider{}).Parse(bosHTML, "https://www.boson.ai/pricing")
	if err != nil || len(bosModels) != 3 {
		t.Fatalf("Boson Parse: err=%v len=%d", err, len(bosModels))
	}

	sarHTML := `<p>Bulbul V4 Flash, real-time per 1,000 characters ₹2.00 Bulbul V3, real-time per 1,000 characters ₹3.00 Speech to text at ₹0.49 per minute</p>`
	sarModels, err := (&SarvamProvider{}).Parse(sarHTML, "https://www.sarvam.ai/api-pricing")
	if err != nil || len(sarModels) != 3 {
		t.Fatalf("Sarvam Parse: err=%v len=%d", err, len(sarModels))
	}
	if m, ok := findExtracted(sarModels, "bulbul-v4-flash"); !ok || m.Currency != "INR" || m.Components[0].Amount != "2.00" {
		t.Fatalf("unexpected bulbul-v4-flash: %+v", m)
	}
}

func TestCerebrasCloudflareParasailMixedbreadAndRegressions(t *testing.T) {
	// Cerebras LinkDiscoverer + Markdown parser
	cer := &CerebrasProvider{}
	overview := `| [Qwen 3.8 27B](https://inference-docs.cerebras.ai/models/qwen-3.8-27b.md) | ` + "`qwen-3.8-27b`" + ` |
| [Choose](https://inference-docs.cerebras.ai/models/choose-a-model.md) | - |`
	links := cer.DiscoverPricingURLs(overview, "https://inference-docs.cerebras.ai/models/overview.md")
	if len(links) != 1 || links[0] != "https://inference-docs.cerebras.ai/models/qwen-3.8-27b.md" {
		t.Fatalf("unexpected Cerebras discovered links: %+v", links)
	}
	cerDoc := "# Qwen 3.8 27B\nModel ID: `qwen-3.8-27b`. Pricing: $0.99 per million input tokens and $1.49 per million output tokens."
	cerModels, err := cer.Parse(cerDoc, links[0])
	if err != nil || len(cerModels) != 1 || cerModels[0].OfficialID != "qwen-3.8-27b" || cerModels[0].Components[0].Amount != "0.99" {
		t.Fatalf("Cerebras Parse: err=%v models=%+v", err, cerModels)
	}

	// Cloudflare Workers AI
	cfMD := `## LLM model pricing
| Model | Price in Tokens | Price in Neurons |
| --- | --- | --- |
| @cf/deepseek-ai/deepseek-v4.1-flash-1214 | $0.300 per M input tokens <br> $0.006 per M cached input tokens <br> $1.200 per M output tokens | 27273 |
## Audio model pricing
| Model | Price in Tokens | Price in Neurons |
| --- | --- | --- |
| @cf/deepgram/nova-3 (WebSocket) | $0.0092 per audio minute input | 836 |
| @cf/deepgram/aura-2-en | $0.030 per 1k characters input | 2727 |`
	cfModels, err := (&CloudflareWorkersAIProvider{}).Parse(cfMD, "https://developers.cloudflare.com/workers-ai/platform/pricing/index.md")
	if err != nil || len(cfModels) != 3 {
		t.Fatalf("Cloudflare Parse: err=%v models=%+v", err, cfModels)
	}
	if m, ok := findExtracted(cfModels, "deepgram/nova-3-websocket"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.0092" {
		t.Fatalf("unexpected cf nova-3: %+v", m)
	}

	// Parasail
	psHTML := `<table><tr><th>Model</th><th>Input</th><th>Output</th><th>Cache read</th></tr><tr><td>deepseek-ai/DeepSeek-V4.1-Flash-1214</td><td>$0.15</td><td>$0.60</td><td>$0.003</td></tr></table>`
	psModels, err := (&ParasailProvider{}).Parse(psHTML, "https://www.parasail.io/pricing")
	if err != nil || len(psModels) != 1 || psModels[0].Components[2].Amount != "0.003" {
		t.Fatalf("Parasail Parse: err=%v models=%+v", err, psModels)
	}

	// Mixedbread
	mbMD := `### Agent
#### Toast 1
| Item | Cost / 1M LLM tokens |
| --- | --- |
| Input | $0.30 launch price ($0.50 regular price) |
| Cached input | $0.036 launch price |
| Output | $0.72 launch price |`
	mbModels, err := (&MixedbreadProvider{}).Parse(mbMD, "https://www.mixedbread.com/pricing")
	if err != nil || len(mbModels) != 1 || mbModels[0].OfficialID != "toast-1" || len(mbModels[0].Components) != 3 {
		t.Fatalf("Mixedbread Parse: err=%v models=%+v", err, mbModels)
	}

	// Regressions: Perplexity guardian-1-decider, Cohere Aya Expanse, ByteDance Seed ASR 2.5
	pplxMD := `| Model | Input | Output |
| --- | --- | --- |
| ` + "`guardian-1-decider`" + ` | $0.02 | Free |`
	pplxModels, err := (&PerplexityProvider{}).Parse(pplxMD, "https://docs.perplexity.ai/docs/getting-started/pricing.md")
	if err != nil || len(pplxModels) != 1 || pplxModels[0].OfficialID != "guardian-1-decider" {
		t.Fatalf("Perplexity guardian-1-decider failed: err=%v models=%+v", err, pplxModels)
	}

	cohHTML := `<p>Aya Expanse models (8B and 32B) on the API are charged at $0.50/1M tokens for input and $1.50/1M tokens for output.</p>`
	cohModels, err := (&CohereProvider{}).Parse(cohHTML, "https://cohere.com/pricing")
	if err != nil || len(cohModels) != 2 {
		t.Fatalf("Cohere Aya Expanse regression failed: err=%v models=%+v", err, cohModels)
	}

	volcMD := `## 按调用后付费
| 商品服务 | 计费项 | 单价 |
| --- | --- | --- |
| 豆包流式语音识别模型2.0 / 2.5 | API调用 | 0.8 元/小时 |`
	volcModels, err := (&BytedanceArkProvider{}).Parse(volcMD, "https://www.volcengine.com/docs/6561/1359370")
	if err != nil {
		t.Fatalf("Bytedance ASR 2.5 failed: %v", err)
	}
	if _, ok := findExtracted(volcModels, "doubao-seed-asr-2-5-streaming"); !ok {
		t.Fatalf("expected doubao-seed-asr-2-5-streaming in %+v", volcModels)
	}
}

func TestHuggingFaceOpenProvider(t *testing.T) {
	hf := &HuggingFaceOpenProvider{}

	// 1. ASR Hub API: keeps TelegramMessenger/TinyASR, CohereLabs; rejects pyannote diarization & GGUF repackages
	asrJSON := `[
		{"id":"TelegramMessenger/TinyASR","pipeline_tag":"automatic-speech-recognition","tags":["on-device","streaming","en","ru","zh","fr","de","es","license:apache-2.0"],"likes":2050,"createdAt":"2026-12-17T03:48:21.000Z"},
		{"id":"CohereLabs/cohere-transcribe-2.0-nano","pipeline_tag":"automatic-speech-recognition","tags":["license:apache-2.0"],"likes":753,"createdAt":"2026-12-10T00:00:00.000Z"},
		{"id":"pyannote/speaker-diarization-3.1","pipeline_tag":"automatic-speech-recognition","tags":["license:mit"],"likes":6363},
		{"id":"amx-community/TinyASR-GGUF","pipeline_tag":"automatic-speech-recognition","tags":["gguf"],"likes":500},
		{"id":"ggerganov/whisper.cpp","pipeline_tag":"automatic-speech-recognition","tags":["license:mit"],"likes":1744}
	]`
	asrModels, err := hf.Parse(asrJSON, "https://huggingface.co/api/models?pipeline_tag=automatic-speech-recognition&sort=trendingScore")
	if err != nil {
		t.Fatalf("HF ASR Parse failed: %v", err)
	}
	if len(asrModels) != 2 {
		t.Fatalf("expected 2 clean ASR models, got %d: %+v", len(asrModels), asrModels)
	}
	tiny, ok := findExtracted(asrModels, "TinyASR")
	if !ok || tiny.ModelType != "asr" || tiny.Currency != "NONE" || tiny.ProviderModelID != "TelegramMessenger/TinyASR" || tiny.ReleasedAt != "2026-12-17" {
		t.Fatalf("unexpected TinyASR: %+v", tiny)
	}
	if tiny.Components[0].Unit != "open_weights" || tiny.ExtendedPricing["deployment"] != "on_device" || tiny.ExtendedPricing["license"] != "apache-2.0" {
		t.Fatalf("unexpected TinyASR pricing metadata: %+v %+v", tiny.Components, tiny.ExtendedPricing)
	}

	// 2. LLM Hub API: keeps openai/gpt-oss-120b, rejects GGUF/uncensored/abliterated/legacy gpt2
	llmJSON := `[
		{"id":"openai/gpt-oss-120b","pipeline_tag":"text-generation","tags":["license:apache-2.0"],"likes":5553,"createdAt":"2026-08-05T00:00:00.000Z"},
		{"id":"AtomicChat/DeepSeek-V4.1-Uncensored-GGUF","pipeline_tag":"text-generation","tags":[],"likes":1228},
		{"id":"openai-community/gpt2","pipeline_tag":"text-generation","tags":["license:mit"],"likes":3837}
	]`
	llmModels, err := hf.Parse(llmJSON, "https://huggingface.co/api/models?pipeline_tag=text-generation&sort=likes")
	if err != nil || len(llmModels) != 1 || llmModels[0].OfficialID != "gpt-oss-120b" || llmModels[0].ModelType != "" {
		t.Fatalf("HF LLM Parse: err=%v models=%+v", err, llmModels)
	}

	// 3. HF Open ASR Leaderboard JSON: filters out mirrors like Allinsama/OpenMOSS-Team__...
	lbJSON := `[
		{"rank":1,"modelId":"Allinsama/OpenMOSS-Team__MOSS-Transcribe-Diarize","value":5.17},
		{"rank":2,"modelId":"CohereLabs/cohere-transcribe-03-2026","value":5.42},
		{"rank":3,"modelId":"nvidia/parakeet-tdt-0.6b-v2","value":6.05}
	]`
	lbModels, err := hf.Parse(lbJSON, "https://huggingface.co/api/datasets/hf-audio/open-asr-leaderboard/leaderboard")
	if err != nil || len(lbModels) != 2 {
		t.Fatalf("HF Open ASR leaderboard Parse: err=%v models=%+v", err, lbModels)
	}
}
