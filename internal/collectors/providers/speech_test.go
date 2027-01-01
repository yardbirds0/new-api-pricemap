package providers

import (
	"testing"

	"new-api-pricemap/internal/collectors"
)

func findExtracted(models []collectors.ExtractedModel, id string) (collectors.ExtractedModel, bool) {
	for _, m := range models {
		if m.OfficialID == id {
			return m, true
		}
	}
	return collectors.ExtractedModel{}, false
}

func TestAlibabaSpeechParsing(t *testing.T) {
	html := `
<table>
  <tr><th>模型 ID（Model ID）</th><th>输入单价</th><th>输出单价</th></tr>
  <tr><td>qwen-audio-3.1-asr-flash-streaming</td><td>6元/百万 Token</td><td>4.5元/百万 Token</td></tr>
  <tr><td>qwen-audio-3.0-asr-flash-streaming</td><td>0.00033元/秒</td><td>不计费</td></tr>
</table>
<table>
  <tr><th>模型 ID（Model ID）</th><th>输入单价</th></tr>
  <tr><td>paraformer-realtime-v2</td><td>0.00024元/秒</td></tr>
</table>
<table>
  <tr><th>模型 ID（Model ID）</th><th>输入单价（每万字符）</th></tr>
  <tr><td>cosyvoice-v3.5-plus</td><td>1.5元</td></tr>
</table>
<table>
  <tr><th>模型 ID（Model ID）</th><th>输入单价（每百万 Token）</th><th>输出单价（每百万 Token）</th></tr>
  <tr><td>qwen-audio-3.1-tts-flash</td><td>1.5元</td><td>12元</td></tr>
</table>`

	p := &AlibabaQwenProvider{}
	models, err := p.Parse(html, p.DefaultURLs()[0])
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	m1, ok := findExtracted(models, "qwen-audio-3.1-asr-flash-streaming")
	if !ok || m1.ModelType != "asr" || len(m1.Components) != 2 || m1.Components[0].Unit != "token" || m1.Components[0].Amount != "6" {
		t.Fatalf("unexpected qwen-audio-3.1-asr-flash-streaming: %+v", m1)
	}
	m2, ok := findExtracted(models, "paraformer-realtime-v2")
	if !ok || m2.ModelType != "asr" || len(m2.Components) != 1 || m2.Components[0].Unit != "second" || m2.Components[0].Amount != "0.00024" {
		t.Fatalf("unexpected paraformer-realtime-v2: %+v", m2)
	}
	m3, ok := findExtracted(models, "cosyvoice-v3.5-plus")
	if !ok || m3.ModelType != "tts" || len(m3.Components) != 1 || m3.Components[0].Unit != "character" || m3.Components[0].UnitSize != "10000" || m3.Components[0].Amount != "1.5" {
		t.Fatalf("unexpected cosyvoice-v3.5-plus: %+v", m3)
	}
	m4, ok := findExtracted(models, "qwen-audio-3.1-tts-flash")
	if !ok || m4.ModelType != "tts" || len(m4.Components) != 2 || m4.Components[1].Amount != "12" {
		t.Fatalf("unexpected qwen-audio-3.1-tts-flash: %+v", m4)
	}
}

func TestByteDanceSpeechParsing(t *testing.T) {
	md := `# **推理价格**
## 按调用后付费

|商品服务 |**后付费计费项** |单价 |
|---|---|---|
|豆包语音合成模型3.0（Doubao-Seed-TTS-3.0） |推理服务-API调用 |1.5元/万字符 |
|豆包流式语音识别模型2.0 |推理服务-API调用 |1元/小时 |
|豆包录音文件识别模型2.0 |推理服务-API调用 |0.8元/小时 |

# 历史模型价格
## 按调用后付费

|商品服务 |后付费计费项/阶梯 |单价 |
|---|---|---|
|大模型语音合成 |推理服务-API调用 |5元/万字符 |
|大模型录音文件识别（标准版） |推理服务-API调用 |2.3元/小时 |`

	p := &BytedanceArkProvider{}
	models, err := p.Parse(md, "https://www.volcengine.com/docs/6561/1359370")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if m, ok := findExtracted(models, "doubao-seed-tts-3-0"); !ok || m.ModelType != "tts" || m.Legacy || m.Components[0].Amount != "1.5" || m.Components[0].Unit != "character" {
		t.Fatalf("unexpected doubao-seed-tts-3-0: %+v", m)
	}
	if m, ok := findExtracted(models, "doubao-seed-asr-2-0-streaming"); !ok || m.ModelType != "asr" || m.Legacy || m.Components[0].Amount != "1" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected doubao-seed-asr-2-0-streaming: %+v", m)
	}
	if m, ok := findExtracted(models, "ve-tts"); !ok || m.ModelType != "tts" || !m.Legacy || m.Components[0].Amount != "5" {
		t.Fatalf("unexpected ve-tts: %+v", m)
	}
	if m, ok := findExtracted(models, "seedasr-auc"); !ok || m.ModelType != "asr" || !m.Legacy || m.Components[0].Amount != "2.3" {
		t.Fatalf("unexpected seedasr-auc: %+v", m)
	}
}

func TestOpenAISpeechParsing(t *testing.T) {
	md := `| Model | Active audio | Active audio and video | Standby |
| --- | --- | --- | --- |
| gpt-live-1.2 | $0.05 / minute | $0.07 / minute | $0.02 / minute |
| gpt-live-1.1 | $0.05 / minute | - | $0.02 / minute |

| Model | Use case | Audio input | Text input | Text output | Estimated cost |
| --- | --- | --- | --- | --- | --- |
| gpt-realtime-translate | Live translation | - | - | - | $0.034 / minute |
| gpt-transcribe | Transcription | - | - | - | $0.0045 / minute |
| gpt-4o-transcribe | Transcription | $6.00 | $2.50 | $10.00 | $0.006 / minute |
| Whisper | Transcription | - | - | - | $0.006 / minute |

| Model | Modality | Input | Output | Estimated cost |
| --- | --- | --- | --- | --- |
| gpt-4o-mini-tts | Audio | - | $12.00 | - |
| gpt-4o-mini-tts | Text | $0.60 | - | - |
| tts-1 | Text | $15.00 / 1M characters | - | - |
| tts-1-hd | Text | $30.00 / 1M characters | - | - |`

	p := &OpenAIProvider{}
	models, err := p.Parse(md, p.DefaultURLs()[0])
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if m, ok := findExtracted(models, "gpt-live-1.2"); !ok || m.ModelType != "" || m.Components[0].Unit != "minute" || m.Components[0].Amount != "0.05" {
		t.Fatalf("unexpected gpt-live-1.2: %+v", m)
	}
	if m, ok := findExtracted(models, "gpt-live-1.1"); !ok || m.Components[0].Unit != "minute" || m.Components[0].Amount != "0.05" {
		t.Fatalf("unexpected gpt-live-1.1: %+v", m)
	}
	if m, ok := findExtracted(models, "gpt-realtime-translate"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "minute" || m.Components[0].Amount != "0.034" {
		t.Fatalf("unexpected gpt-realtime-translate: %+v", m)
	}
	if m, ok := findExtracted(models, "whisper-1"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "minute" || m.Components[0].Amount != "0.006" {
		t.Fatalf("unexpected whisper-1: %+v", m)
	}
	if m, ok := findExtracted(models, "gpt-4o-transcribe"); !ok || m.ModelType != "asr" || len(m.Components) != 2 || m.Components[0].Amount != "6.00" || m.Components[1].Amount != "10.00" {
		t.Fatalf("unexpected gpt-4o-transcribe: %+v", m)
	}
	if m, ok := findExtracted(models, "tts-1"); !ok || m.ModelType != "tts" || m.Components[0].Unit != "character" || m.Components[0].UnitSize != "1000000" || m.Components[0].Amount != "15.00" {
		t.Fatalf("unexpected tts-1: %+v", m)
	}
	if m, ok := findExtracted(models, "gpt-4o-mini-tts"); !ok || m.ModelType != "tts" || len(m.Components) != 2 || m.Components[0].Amount != "0.60" || m.Components[1].Amount != "12.00" {
		t.Fatalf("unexpected gpt-4o-mini-tts: %+v", m)
	}
}

func TestDedicatedSpeechProviders(t *testing.T) {
	// ElevenLabs
	elMD := `### v4

Text to Speech

$0.08

Price per 1K characters

### Scribe v3

Speech to Text

$0.20

Price per hour`
	elModels, err := (&ElevenLabsProvider{}).Parse(elMD, "https://elevenlabs.io/pricing/api")
	if err != nil {
		t.Fatalf("ElevenLabs Parse failed: %v", err)
	}
	if m, ok := findExtracted(elModels, "eleven_v4"); !ok || m.ModelType != "tts" || m.Components[0].Unit != "character" || m.Components[0].UnitSize != "1000" || m.Components[0].Amount != "0.08" {
		t.Fatalf("unexpected eleven_v4: %+v", m)
	}
	if m, ok := findExtracted(elModels, "scribe_v3"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "hour" || m.Components[0].Amount != "0.20" {
		t.Fatalf("unexpected scribe_v3: %+v", m)
	}

	// Deepgram
	dgMD := `### Speech-to-text

#### Speech-to-text (Promo pricing)

##### Streaming

| API | Pay as you go | Growth |
| --- | --- | --- |
| Flux STT English | $0.0065 (was $0.0077) / min | $0.0057 / min |
| Nova-3 Monolingual | $0.0048 (was $0.0077) / min | $0.0042 / min |

##### Pre-recorded

| API | Pay as you go | Growth |
| --- | --- | --- |
| Nova-3 Monolingual | $0.0043 / min | $0.0036 / min |
| Whisper Large | $0.0048 / min | $0.0048 / min |

### Text-to-speech

#### Text-to-speech

| API | Pay as you go | Growth |
| --- | --- | --- |
| Aura-2 | $0.030 /1k characters | $0.027 /1k characters |`
	dgModels, err := (&DeepgramProvider{}).Parse(dgMD, "https://deepgram.com/pricing")
	if err != nil {
		t.Fatalf("Deepgram Parse failed: %v", err)
	}
	if m, ok := findExtracted(dgModels, "nova-3"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.0043" || m.Components[0].Unit != "minute" {
		t.Fatalf("unexpected nova-3: %+v", m)
	}
	if m, ok := findExtracted(dgModels, "nova-3-streaming"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.0048" {
		t.Fatalf("unexpected nova-3-streaming: %+v", m)
	}
	if m, ok := findExtracted(dgModels, "aura-2"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "0.030" || m.Components[0].UnitSize != "1000" {
		t.Fatalf("unexpected aura-2: %+v", m)
	}

	// AssemblyAI
	aaMD := `## Pre-Recorded (Async) Rate Card

| Model | API value | Price |
|---|---|---|
| AssemblyAI-STT-3.7 | ` + "`assemblyai-stt-3-7`" + ` | **$0.21/hr** |
| Universal-2 | ` + "`universal-2`" + ` | **$0.15/hr** |

## Text-to-Speech API Rate Card

| Model | ` + "`model_id`" + ` | Languages | Price per 1M characters |
|---|---|---|---|
| AssemblyAI-TTS-1.1 (default, launched December 9, 2026) | ` + "`assemblyai-tts-1-1`" + ` | 25 | **$15** |`
	aaModels, err := (&AssemblyAIProvider{}).Parse(aaMD, "https://www.assemblyai.com/pricing")
	if err != nil {
		t.Fatalf("AssemblyAI Parse failed: %v", err)
	}
	if m, ok := findExtracted(aaModels, "assemblyai-stt-3-7"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.21" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected assemblyai-stt-3-7: %+v", m)
	}
	if m, ok := findExtracted(aaModels, "assemblyai-tts-1-1"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "15" || m.Components[0].Unit != "character" || m.ReleasedAt != "2026-12-09" {
		t.Fatalf("unexpected assemblyai-tts-1-1: %+v", m)
	}

	// Fish Audio
	faMD := `### Text-to-Speech (TTS) Models

| Model Name | Price (USD) |
| - | - |
| ` + "`s3-pro`" + ` (recommended) | \$15.00 / M UTF-8 bytes |
| ` + "`s1`" + ` (deprecated, retiring December 31, 2026) | \$15.00 / M UTF-8 bytes |

### Automatic Speech Recognition (ASR) Models

| Model Name | Price through December 31, 2026 (USD) | Price from January 1, 2027 (USD) |
| - | - | - |
| ` + "`transcribe-2-pro`" + ` (recommended) | \$0.06 / audio hour (launch price) | \$0.16 / audio hour |`
	faModels, err := (&FishAudioProvider{}).Parse(faMD, "https://docs.fish.audio/developer-guide/models-pricing/pricing-and-rate-limits.md")
	if err != nil {
		t.Fatalf("Fish Audio Parse failed: %v", err)
	}
	if m, ok := findExtracted(faModels, "s3-pro"); !ok || m.ModelType != "tts" || m.Components[0].Unit != "utf8_byte" || m.Components[0].Amount != "15.00" {
		t.Fatalf("unexpected s3-pro: %+v", m)
	}
	if m, ok := findExtracted(faModels, "s1"); !ok || !m.Legacy {
		t.Fatalf("expected s1 legacy=true: %+v", m)
	}
	if m, ok := findExtracted(faModels, "transcribe-2-pro"); !ok || m.ModelType != "asr" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected transcribe-2-pro: %+v", m)
	}
}

func TestDomesticAndGlobalSpeechExtra(t *testing.T) {
	// Zhipu
	zpMD := `### 语音模型

| 模型名称 | 简介 | 支持模态 | 单价 |
| - | - | - | - |
| GLM-TTS | 语音生成 | 文本 | 2 元/万字符 |
| GLM-ASR-2512 | 语音识别 | 音频 | 输入：16 元/百万 Tokens（约 0.0002 元/秒）；输出：不计费 |`
	zpModels, err := (&ZhipuProvider{}).Parse(zpMD, "https://docs.bigmodel.cn/cn/guide/start/pricing.md")
	if err != nil {
		t.Fatalf("Zhipu Parse failed: %v", err)
	}
	if m, ok := findExtracted(zpModels, "GLM-TTS"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "2" || m.Components[0].UnitSize != "10000" {
		t.Fatalf("unexpected GLM-TTS: %+v", m)
	}
	if m, ok := findExtracted(zpModels, "GLM-ASR-2512"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "16" || m.Components[0].Unit != "token" {
		t.Fatalf("unexpected GLM-ASR-2512: %+v", m)
	}

	// StepFun
	sfMD := `| Model ID | 能力 | 单价 | 说明 |
| - | - | - | - |
| ` + "`stepaudio-3-tts`" + ` | 语音合成 | 95.00 元／百万输入文本计费字符 | 说明 |
| ` + "`stepaudio-3-asr`" + ` | 语音识别 | 0.35 元／音频小时 | 说明 |`
	sfModels, err := (&StepFunProvider{}).Parse(sfMD, "https://platform.stepfun.com/docs/zh/guides/pricing/details.md")
	if err != nil {
		t.Fatalf("StepFun Parse failed: %v", err)
	}
	if m, ok := findExtracted(sfModels, "stepaudio-3-tts"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "95.00" || m.Components[0].Unit != "character" {
		t.Fatalf("unexpected stepaudio-3-tts: %+v", m)
	}
	if m, ok := findExtracted(sfModels, "stepaudio-3-asr"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.35" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected stepaudio-3-asr: %+v", m)
	}

	// Meta
	metaMD := `### Muse Voice Transcribe

| Usage | Price |
|---|---|
| Audio processed | $0.18 per hour |

| ` + "`muse-voice-transcribe-1.0`" + ` | None |`
	metaModels, err := (&MetaProvider{}).Parse(metaMD, "https://dev.meta.ai/docs/pricing-rate-limits.md")
	if err != nil {
		t.Fatalf("Meta Parse failed: %v", err)
	}
	if m, ok := findExtracted(metaModels, "muse-voice-transcribe-1.0"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.18" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected muse-voice-transcribe-1.0: %+v", m)
	}

	// xAI (including Grok 5 Beta promotional list-price note + Voice pricing)
	xaiMD := `### Text API Pricing

| Model | Context | Input / 1M tokens | Cached input / 1M tokens | Output / 1M tokens |
| --- | --- | --- | --- | --- |
| grok-5-beta (Beta) (< 256k prompt tokens) | 576k | $1.00 (list price $2.00) | $0.10 (list price $0.20) | $3.00 (list price $6.00) |
| grok-5-beta (Beta) (≥ 256k prompt tokens) | 576k | $2.00 (list price $4.00) | $0.20 (list price $0.40) | $6.00 (list price $12.00) |

### Voice Pricing

| Mode | Cost |
| --- | --- |
| Speech to Text | $0.10 / hr (REST), $0.20 / hr (Streaming) |
| Text to Speech | $15.00 / 1M chars |`
	xaiModels, err := (&XAIProvider{}).Parse(xaiMD, "https://docs.grok.com/developers/models.md")
	if err != nil {
		t.Fatalf("xAI Parse failed: %v", err)
	}
	if m, ok := findExtracted(xaiModels, "grok-5-beta"); !ok || len(m.Components) != 3 || m.Components[0].Amount != "1.00" || m.Components[1].Amount != "0.10" || m.Components[2].Amount != "3.00" || m.ExtendedPricing == nil {
		t.Fatalf("unexpected grok-5-beta: %+v", m)
	}
	if m, ok := findExtracted(xaiModels, "grok-voice-transcribe-2.0"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.10" {
		t.Fatalf("unexpected grok-voice-transcribe-2.0: %+v", m)
	}
	if m, ok := findExtracted(xaiModels, "grok-tts"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "15.00" {
		t.Fatalf("unexpected grok-tts: %+v", m)
	}

	// DeepSeek official TTS & ASR table
	dsMD := `| 模型 | deepseek-flash |
| --- | --- |
| 价格 | 百万tokens输入 / （缓存未命中） | 2元 |
| 价格 | 百万tokens输出 | 8元 |

| API | 计费单位 | 刊例价 | 限时折扣价（5 折） |
| --- | --- | --- | --- |
| [语音合成（TTS）](https://api-docs.deepseek.com/zh-cn/guides/tts.md) | 每 10,000 字符 | 3元 | 1.5元 |
| [语音识别（ASR）](https://api-docs.deepseek.com/zh-cn/guides/asr.md) | 每小时音频 | 0.78元 | 0.39元 |`
	dsModels, err := (&DeepSeekProvider{}).Parse(dsMD, "https://api-docs.deepseek.com/zh-cn/quick_start/pricing.md")
	if err != nil {
		t.Fatalf("DeepSeek Speech Parse failed: %v", err)
	}
	if m, ok := findExtracted(dsModels, "deepseek-tts"); !ok || m.ModelType != "tts" || m.Currency != "CNY" || m.Components[0].Amount != "1.5" || m.Components[0].UnitSize != "10000" || m.Components[0].Unit != "character" || m.ExtendedPricing["standard_rate"] != "¥3" {
		t.Fatalf("unexpected deepseek-tts: %+v", m)
	}
	if m, ok := findExtracted(dsModels, "deepseek-asr"); !ok || m.ModelType != "asr" || m.Currency != "CNY" || m.Components[0].Amount != "0.39" || m.Components[0].UnitSize != "1" || m.Components[0].Unit != "hour" || m.ExtendedPricing["standard_rate"] != "¥0.78" {
		t.Fatalf("unexpected deepseek-asr: %+v", m)
	}

	// Groq
	groqMD := `| MODEL ID | SPEED (T/SEC) | PRICE PER 1M TOKENS |
| --- | --- | --- |
| [Whisper](/docs/model/whisper-large-v3-turbo)whisper-large-v3-turbo | - | $0.04 per hour |
| [Orpheus](/docs/model/canopylabs/orpheus-v1-english)canopylabs/orpheus-v1-english | - | $22.00 per 1M characters |`
	groqModels, err := (&GroqProvider{}).Parse(groqMD, "https://console.groq.com/docs/models.md")
	if err != nil {
		t.Fatalf("Groq Parse failed: %v", err)
	}
	if m, ok := findExtracted(groqModels, "whisper-large-v3-turbo"); !ok || m.ModelType != "asr" || m.Components[0].Amount != "0.04" || m.Components[0].Unit != "hour" {
		t.Fatalf("unexpected whisper-large-v3-turbo: %+v", m)
	}
	if m, ok := findExtracted(groqModels, "canopylabs/orpheus-v1-english"); !ok || m.ModelType != "tts" || m.Components[0].Amount != "22.00" || m.Components[0].Unit != "character" {
		t.Fatalf("unexpected orpheus-v1-english: %+v", m)
	}
}
