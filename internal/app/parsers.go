package app

import (
	"fmt"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
	_ "new-api-pricemap/internal/collectors/providers"
)

var pureAggregatorSources = map[string]bool{
	"openrouter":            true,
	"siliconflow":           true,
	"deepinfra":             true,
	"novita":                true,
	"nebius-token-factory":  true,
	"together-ai":           true,
	"fireworks-ai":          true,
	"sambanova":             true,
	"groq":                  true,
	"cerebras":              true,
	"parasail":              true,
	"cloudflare-workers-ai": true,
}

var aggregatorSources = map[string]bool{
	"openrouter":            true,
	"siliconflow":           true,
	"deepinfra":             true,
	"novita":                true,
	"nebius-token-factory":  true,
	"together-ai":           true,
	"fireworks-ai":          true,
	"sambanova":             true,
	"groq":                  true,
	"cerebras":              true,
	"parasail":              true,
	"cloudflare-workers-ai": true,
	"arcee":                 true,
}

func isPureAggregatorSource(sourceID string) bool {
	return pureAggregatorSources[strings.ToLower(strings.TrimSpace(sourceID))]
}

func buildChannelOnlyModelSet(prices []Resource) map[string]bool {
	hasOfficial := map[string]bool{}
	hasChannel := map[string]bool{}
	for _, p := range prices {
		mid := strings.TrimSpace(str(p.Data, "model_id"))
		if mid == "" {
			continue
		}
		src := str(p.Data, "source_id")
		if src == "" {
			src = str(p.Data, "provider_id")
		}
		basis := str(p.Data, "basis")
		if basis == "" {
			basis = "official"
		}
		if basis == "official" && !isPureAggregatorSource(src) {
			hasOfficial[mid] = true
		} else if basis == "channel" || isPureAggregatorSource(src) {
			hasChannel[mid] = true
		}
	}
	out := map[string]bool{}
	for mid := range hasChannel {
		if !hasOfficial[mid] {
			out[mid] = true
		}
	}
	return out
}

func isChannelReferenceModel(m Resource, channelOnly map[string]bool) bool {
	src := str(m.Data, "source_id")
	if isPureAggregatorSource(src) {
		return true
	}
	if str(m.Data, "identity_status") == "provider_id_only" {
		return true
	}
	switch str(m.Data, "basis") {
	case "channel":
		return true
	case "official":
		return false
	}
	if channelOnly != nil && channelOnly[m.ID] {
		return true
	}
	if origin := str(m.Data, "origin"); origin == "collector" || origin == "bundled_baseline" {
		pub := str(m.Data, "publisher_id")
		if src != "" && pub != "" && inferPriceBasis(src, src, pub) == "channel" {
			return true
		}
	}
	return false
}

func mapOrgNamespaceToPublisher(org string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(org)) {
	case "openai":
		return "openai", true
	case "anthropic":
		return "anthropic", true
	case "google":
		return "google-gemini", true
	case "deepseek", "deepseek-ai":
		return "deepseek", true
	case "qwen", "alibaba":
		return "alibaba-qwen", true
	case "z-ai", "zai-org", "thudm", "zhipu", "zhipu-glm", "zhipuai":
		return "zhipu", true
	case "moonshotai", "moonshot", "kimi":
		return "moonshot-kimi", true
	case "minimax", "minimaxai":
		return "minimax-cn", true
	case "mistralai", "mistral":
		return "mistral", true
	case "x-ai", "xai", "xai-org":
		return "xai", true
	case "cohere", "coherelabs":
		return "cohere", true
	case "ai21", "ai21labs":
		return "ai21", true
	case "upstage":
		return "upstage", true
	case "voyageai", "voyage":
		return "voyage-ai", true
	case "bytedance", "bytedance-seed", "seed":
		return "bytedance-ark", true
	case "baidu":
		return "baidu-qianfan", true
	case "tencent":
		return "tencent-hunyuan", true
	case "stepfun", "stepfun-ai":
		return "stepfun", true
	case "baichuan", "baichuan-inc":
		return "baichuan", true
	case "inclusionai", "antdigital":
		return "ant-ling", true
	case "xiaomi", "xiaomimimo":
		return "xiaomi-mimo", true
	case "meituan":
		return "meituan-longcat", true
	case "arcee-ai", "arcee":
		return "arcee", true
	case "meta-llama", "meta", "meta-models", "facebook":
		return "meta", true
	case "amazon", "amazon-fmr":
		return "amazon-nova", true
	case "writer":
		return "writer", true
	case "inception":
		return "inception", true
	case "perplexity":
		return "perplexity", true
	case "thinkingmachines":
		return "thinkingmachines", true
	case "sakana", "sakanaai":
		return "sakana", true
	case "liquid", "liquidai":
		return "liquid", true
	case "elevenlabs":
		return "elevenlabs", true
	case "deepgram":
		return "deepgram", true
	case "assemblyai":
		return "assemblyai", true
	case "fish-audio", "fishaudio":
		return "fish-audio", true
	case "cartesia":
		return "cartesia", true
	case "speechmatics":
		return "speechmatics", true
	case "gladia":
		return "gladia", true
	case "inworld":
		return "inworld", true
	case "soniox":
		return "soniox", true
	case "rime":
		return "rime", true
	case "gradium":
		return "gradium", true
	case "smallest", "smallestai":
		return "smallest", true
	case "revai", "rev-ai":
		return "revai", true
	case "boson", "bosonai":
		return "boson", true
	case "sarvam", "sarvamai":
		return "sarvam", true
	case "mixedbread":
		return "mixedbread", true
	case "microsoft", "microsoft-ai", "azure":
		return "microsoft", true
	case "cloudflare":
		return "cloudflare-workers-ai", true
	case "canopylabs":
		return "canopylabs", true
	case "hexgrad":
		return "hexgrad", true
	case "funaudiollm":
		return "alibaba-qwen", true
	case "telegram", "telegrammessenger":
		return "telegram", true
	case "nvidia":
		return "nvidia", true
	case "resemble", "resembleai":
		return "resemble", true
	case "nari-labs":
		return "nari-labs", true
	case "sesame":
		return "sesame", true
	case "coqui":
		return "coqui", true
	case "usefulsensors":
		return "usefulsensors", true
	case "ai-sage":
		return "ai-sage", true
	case "espnet":
		return "espnet", true
	case "kyutai":
		return "kyutai", true
	case "swivid", "f5-tts":
		return "f5-tts", true
	case "zyphra":
		return "zyphra", true
	case "openbmb":
		return "openbmb", true
	case "k2-fsa":
		return "k2-fsa", true
	case "supertone":
		return "supertone", true
	case "neuphonic":
		return "neuphonic", true
	case "maya-research":
		return "maya-research", true
	case "ai4bharat":
		return "ai4bharat", true
	case "suno":
		return "suno", true
	case "sparkaudio":
		return "sparkaudio", true
	case "openmoss", "openmoss-team":
		return "openmoss", true
	case "edge0":
		return "edge0", true
	case "allenai":
		return "allenai", true
	case "huggingfacetb", "huggingface":
		return "huggingface", true
	case "apple":
		return "apple", true
	case "fermion", "fermionresearch":
		return "fermion", true
	case "moondream":
		return "moondream", true
	case "breezeblue":
		return "breezeblue", true
	case "ibm-granite", "ibm":
		return "ibm", true
	case "internlm":
		return "internlm", true
	case "baai":
		return "baai", true
	case "nousresearch":
		return "nousresearch", true
	case "01-ai", "yi":
		return "yi", true
	case "tiiuae", "tii":
		return "tii", true
	case "lgai-exaone", "lgai":
		return "lgai", true
	case "servicenow-ai", "servicenow":
		return "servicenow", true
	case "naver-hyperclovax", "naver":
		return "naver", true
	}
	return "", false
}

func normalizePublisherKey(pub string) string {
	if p, ok := mapOrgNamespaceToPublisher(pub); ok {
		return p
	}
	return strings.ToLower(strings.TrimSpace(pub))
}

func resolveNamespacedVendorSlug(raw string) (string, string, bool) {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	switch {
	case strings.HasPrefix(lower, "accounts/fireworks/models/"):
		trimmed = trimmed[len("accounts/fireworks/models/"):]
	case strings.HasPrefix(lower, "pro/"):
		trimmed = trimmed[len("pro/"):]
	}
	slash := strings.IndexByte(trimmed, '/')
	if slash <= 0 || slash >= len(trimmed)-1 {
		return "", "", false
	}
	org := trimmed[:slash]
	rest := strings.TrimSpace(trimmed[slash+1:])
	if rest == "" || strings.Contains(rest, "/") {
		return "", "", false
	}
	pub, ok := mapOrgNamespaceToPublisher(org)
	if !ok {
		return "", "", false
	}
	return pub, rest, true
}

func inferModelPublisher(sourceID, sourcePub, officialID, displayName string) string {
	raw := strings.ToLower(strings.TrimSpace(officialID))
	// Strip Fireworks prefix so inner model family/vendor can be matched
	raw = strings.TrimPrefix(raw, "accounts/fireworks/models/")
	raw = strings.TrimPrefix(raw, "pro/")

	if slash := strings.IndexByte(raw, '/'); slash > 0 {
		org := raw[:slash]
		if pub, ok := mapOrgNamespaceToPublisher(org); ok {
			return pub
		}
		if sourceID == "huggingface-open" {
			return org
		}
		switch org {
		case "openai":
			return "openai"
		case "anthropic":
			return "anthropic"
		case "google":
			return "google-gemini"
		case "deepseek", "deepseek-ai":
			return "deepseek"
		case "qwen", "alibaba":
			return "alibaba-qwen"
		case "z-ai", "zai-org", "thudm", "zhipu", "zhipuai":
			return "zhipu"
		case "moonshotai", "moonshot", "kimi":
			return "moonshot-kimi"
		case "minimax", "minimaxai":
			return "minimax-cn"
		case "mistralai", "mistral":
			return "mistral"
		case "x-ai", "xai":
			return "xai"
		case "cohere":
			return "cohere"
		case "ai21":
			return "ai21"
		case "upstage":
			return "upstage"
		case "voyageai", "voyage":
			return "voyage-ai"
		case "bytedance", "bytedance-seed", "seed":
			return "bytedance-ark"
		case "baidu":
			return "baidu-qianfan"
		case "tencent":
			return "tencent-hunyuan"
		case "stepfun", "stepfun-ai":
			return "stepfun"
		case "baichuan", "baichuan-inc":
			return "baichuan"
		case "inclusionai", "antdigital":
			return "ant-ling"
		case "xiaomi":
			return "xiaomi-mimo"
		case "meituan":
			return "meituan-longcat"
		case "arcee-ai", "arcee":
			return "arcee"
		case "meta-llama", "meta", "meta-models":
			return "meta"
		case "nvidia":
			return "nvidia"
		case "microsoft":
			return "microsoft"
		case "amazon":
			return "amazon-nova"
		case "writer":
			return "writer"
		case "inception":
			return "inception"
		case "perplexity":
			return "perplexity"
		case "thinkingmachines":
			return "thinkingmachines"
		case "sakana":
			return "sakana"
		case "liquid":
			return "liquid"
		case "baai":
			return "baai"
		case "ibm-granite", "ibm":
			return "ibm"
		case "internlm":
			return "internlm"
		case "unisound":
			return "unisound"
		case "fireworks":
			return "fireworks-ai"
		case "together":
			return "together-ai"
		case "paddlepaddle":
			return "baidu-qianfan"
		case "elevenlabs":
			return "elevenlabs"
		case "deepgram":
			return "deepgram"
		case "assemblyai":
			return "assemblyai"
		case "fish-audio", "fishaudio":
			return "fish-audio"
		case "cartesia":
			return "cartesia"
		case "speechmatics":
			return "speechmatics"
		case "gladia":
			return "gladia"
		case "inworld":
			return "inworld"
		case "soniox":
			return "soniox"
		case "rime":
			return "rime"
		case "gradium":
			return "gradium"
		case "smallest", "smallestai":
			return "smallest"
		case "revai":
			return "revai"
		case "boson":
			return "boson"
		case "sarvam":
			return "sarvam"
		case "mixedbread":
			return "mixedbread"
		case "cloudflare":
			return "cloudflare-workers-ai"
		case "canopylabs":
			return "canopylabs"
		case "hexgrad":
			return "hexgrad"
		case "funaudiollm":
			return "alibaba-qwen"
		}
	}

	// Match bare model slug (after last '/')
	slug := raw
	if idx := strings.LastIndexByte(raw, '/'); idx >= 0 {
		slug = raw[idx+1:]
	}
	disp := strings.ToLower(displayName)

	switch {
	case strings.HasPrefix(slug, "deepseek"):
		return "deepseek"
	case strings.HasPrefix(slug, "qwen"), strings.HasPrefix(slug, "qwq"), strings.HasPrefix(slug, "qvq"), strings.HasPrefix(slug, "tongyi"),
		strings.HasPrefix(slug, "paraformer"), strings.HasPrefix(slug, "cosyvoice"), strings.HasPrefix(slug, "fun-asr"),
		strings.HasPrefix(slug, "sensevoice"), strings.HasPrefix(slug, "sambert"), strings.HasPrefix(slug, "gummy-"):
		return "alibaba-qwen"
	case strings.HasPrefix(slug, "glm"), strings.HasPrefix(slug, "zai-glm"), strings.HasPrefix(slug, "z-ai-"),
		strings.HasPrefix(slug, "codegeex"), strings.HasPrefix(slug, "cogview"), strings.HasPrefix(slug, "chatglm"):
		return "zhipu"
	case strings.HasPrefix(slug, "kimi"), strings.HasPrefix(slug, "moonshot"):
		return "moonshot-kimi"
	case strings.HasPrefix(slug, "claude"):
		return "anthropic"
	case strings.HasPrefix(slug, "gpt-"), strings.HasPrefix(slug, "chatgpt"), slug == "chat-latest",
		strings.HasPrefix(slug, "o1"), strings.HasPrefix(slug, "o3"), strings.HasPrefix(slug, "o4"),
		strings.HasPrefix(slug, "text-embedding-3-"), strings.HasPrefix(slug, "text-embedding-ada"),
		strings.HasPrefix(slug, "omni-moderation"), strings.HasPrefix(slug, "computer-use"),
		strings.HasPrefix(slug, "whisper"), slug == "tts-1", slug == "tts-1-hd":
		return "openai"
	case strings.HasPrefix(slug, "gemini"), strings.HasPrefix(slug, "gemma"),
		strings.HasPrefix(slug, "chirp-"), strings.HasPrefix(slug, "google-cloud-"), strings.HasPrefix(slug, "embeddinggemma"):
		return "google-gemini"
	case strings.HasPrefix(slug, "mistral"), strings.HasPrefix(slug, "ministral"), strings.HasPrefix(slug, "codestral"),
		strings.HasPrefix(slug, "pixtral"), strings.HasPrefix(slug, "voxtral"), strings.HasPrefix(slug, "devstral"), strings.HasPrefix(slug, "magistral"):
		return "mistral"
	case strings.HasPrefix(slug, "minimax"), strings.HasPrefix(slug, "abab"), strings.HasPrefix(slug, "embo-"),
		strings.HasPrefix(slug, "speech-2"), strings.HasPrefix(slug, "speech-0"), strings.Contains(disp, "minimax"):
		return "minimax-cn"
	case strings.HasPrefix(slug, "doubao"), strings.HasPrefix(slug, "seed-"), strings.HasPrefix(slug, "seedasr"),
		strings.HasPrefix(slug, "ve-tts"), strings.HasPrefix(slug, "skylark"):
		return "bytedance-ark"
	case strings.HasPrefix(slug, "ernie"), strings.HasPrefix(slug, "qianfan"), strings.HasPrefix(slug, "tao-"), strings.HasPrefix(slug, "paddle"):
		return "baidu-qianfan"
	case strings.HasPrefix(slug, "hunyuan"), strings.HasPrefix(slug, "hy-"), strings.HasPrefix(slug, "hy3"), strings.HasPrefix(slug, "hy4"):
		return "tencent-hunyuan"
	case strings.HasPrefix(slug, "step-"), strings.HasPrefix(slug, "stepaudio"), strings.HasPrefix(slug, "stepfun"):
		return "stepfun"
	case strings.HasPrefix(slug, "spark"):
		return "iflytek-spark"
	case strings.HasPrefix(slug, "baichuan"):
		return "baichuan"
	case strings.HasPrefix(slug, "ling-"), strings.HasPrefix(slug, "ring-"), strings.HasPrefix(slug, "ming-"):
		return "ant-ling"
	case strings.HasPrefix(slug, "mimo"):
		return "xiaomi-mimo"
	case strings.HasPrefix(slug, "longcat"):
		return "meituan-longcat"
	case strings.HasPrefix(slug, "command"), strings.HasPrefix(slug, "c4ai-aya"), strings.HasPrefix(slug, "aya-"), strings.HasPrefix(slug, "rerank-v"):
		return "cohere"
	case strings.HasPrefix(slug, "jamba"):
		return "ai21"
	case strings.HasPrefix(slug, "solaria"):
		return "gladia"
	case strings.HasPrefix(slug, "solar"):
		return "upstage"
	case strings.HasPrefix(slug, "grok"):
		return "xai"
	case strings.HasPrefix(slug, "voyage"):
		return "voyage-ai"
	case strings.HasPrefix(slug, "trinity"), strings.HasPrefix(slug, "arcee"), strings.HasPrefix(slug, "virtuoso"), strings.HasPrefix(slug, "maestro"), strings.HasPrefix(slug, "coder-large"):
		return "arcee"
	case strings.HasPrefix(slug, "llama"), strings.HasPrefix(slug, "meta-llama"), strings.HasPrefix(slug, "muse-"), strings.Contains(disp, "llama"):
		return "meta"
	case strings.HasPrefix(slug, "nemotron"), strings.HasPrefix(slug, "parakeet-"), strings.HasPrefix(slug, "nvidia"):
		return "nvidia"
	case slug == "ember-1":
		return "fireworks-ai"
	case strings.HasPrefix(slug, "phi-"), strings.HasPrefix(slug, "wizardlm"),
		strings.HasPrefix(slug, "mai-"), strings.HasPrefix(slug, "azure-speech-"), strings.HasPrefix(slug, "microsoft-"):
		return "microsoft"
	case strings.HasPrefix(slug, "eleven_"), strings.HasPrefix(slug, "scribe_"):
		return "elevenlabs"
	case sourceID == "deepgram" && (strings.HasPrefix(slug, "nova-") || strings.HasPrefix(slug, "flux-") || strings.HasPrefix(slug, "aura-")),
		strings.HasPrefix(slug, "nova-3"), strings.HasPrefix(slug, "flux-general-"), slug == "flux-tts", strings.HasPrefix(slug, "aura-"):
		return "deepgram"
	case strings.HasPrefix(slug, "assemblyai-"), strings.HasPrefix(slug, "universal-2"), strings.HasPrefix(slug, "universal-3"), strings.HasPrefix(slug, "universal-streaming"):
		return "assemblyai"
	case strings.HasPrefix(slug, "amazon.nova"), strings.HasPrefix(slug, "amazon.ergo"),
		strings.HasPrefix(slug, "polly-"), strings.HasPrefix(slug, "amazon-transcribe-"), strings.HasPrefix(slug, "nova-"):
		return "amazon-nova"
	case strings.HasPrefix(slug, "inkling"):
		return "thinkingmachines"
	case strings.HasPrefix(slug, "palmyra"):
		return "writer"
	case strings.HasPrefix(slug, "mercury"):
		return "inception"
	case strings.HasPrefix(slug, "sonar"), strings.HasPrefix(slug, "pplx-"), strings.HasPrefix(slug, "guardian-"):
		return "perplexity"
	case strings.HasPrefix(slug, "sonic-"), strings.HasPrefix(slug, "ink-"):
		return "cartesia"
	case strings.HasPrefix(slug, "speechmatics-"):
		return "speechmatics"
	case strings.HasPrefix(slug, "inworld-"):
		return "inworld"
	case strings.HasPrefix(slug, "stt-async-"), strings.HasPrefix(slug, "stt-rt-"), strings.HasPrefix(slug, "tts-rt-"):
		return "soniox"
	case strings.HasPrefix(slug, "mist-"), strings.HasPrefix(slug, "coda-"), strings.HasPrefix(slug, "rime-"):
		return "rime"
	case strings.HasPrefix(slug, "gradium-"):
		return "gradium"
	case sourceID == "smallest" && (strings.HasPrefix(slug, "pulse") || strings.HasPrefix(slug, "lightning-")):
		return "smallest"
	case strings.HasPrefix(slug, "reverb"):
		return "revai"
	case strings.HasPrefix(slug, "higgs-"):
		return "boson"
	case strings.HasPrefix(slug, "bulbul-"), strings.HasPrefix(slug, "saaras-"):
		return "sarvam"
	case strings.HasPrefix(slug, "toast-"):
		return "mixedbread"
	case strings.HasPrefix(slug, "bge-"):
		return "baai"
	case strings.HasPrefix(slug, "granite"):
		return "ibm"
	case strings.HasPrefix(slug, "internlm"):
		return "internlm"
	}

	if aggregatorSources[sourceID] || sourceID == "huggingface-open" {
		// Unidentified third-party model on an aggregator: do not falsely attribute authorship to the channel
		if slash := strings.IndexByte(raw, '/'); slash > 0 {
			return raw[:slash]
		}
		return "unknown"
	}
	return sourcePub
}

func inferPriceBasis(sourceID, sourcePub, authorPub string) string {
	if sourceID == "huggingface-open" {
		return "official"
	}
	if sourceID == "arcee" && authorPub == "arcee" {
		return "official"
	}
	if aggregatorSources[sourceID] {
		return "channel"
	}
	// Cloud platforms hosting third-party models (e.g. Bailian / Qianfan / Ark hosting DeepSeek or GLM)
	if authorPub != "" && authorPub != sourcePub && authorPub != sourceID {
		return "channel"
	}
	return "official"
}

func (a *App) parseDocumentPrices(source Resource, ev Object, body string, seenModels map[string]bool) (int, error) {
	provider, ok := collectors.Get(source.ID)
	if !ok {
		return 0, nil
	}
	rawURL := str(ev, "url")
	extracted, err := provider.Parse(body, rawURL)
	if err != nil {
		return 0, err
	}
	if len(extracted) == 0 {
		return 0, fmt.Errorf("no structured prices extracted from %s", rawURL)
	}

	count := 0
	for _, m := range extracted {
		officialID := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(m.OfficialID), "\ufeff"))
		seenKey := officialID
		if source.ID == "huggingface-open" && strings.TrimSpace(m.ProviderModelID) != "" {
			seenKey = strings.ToLower(strings.TrimSpace(m.ProviderModelID))
		}
		if !kit.IsValidModelID(officialID) || seenModels[seenKey] {
			continue
		}
		comps := make([]Object, 0, len(m.Components))
		for _, c := range m.Components {
			amt := strings.TrimSpace(c.Amount)
			if amt == "" {
				continue
			}
			comps = append(comps, Object{
				"dimension": c.Dimension,
				"amount":    amt,
				"unit_size": c.UnitSize,
				"unit":      c.Unit,
			})
		}
		if len(comps) == 0 {
			continue
		}
		ok, err := a.upsertExtractedModelAndPrice(source, ev, officialID, strings.TrimSpace(m.DisplayName), m.Currency, comps, Object{
			"provider_model_id": m.ProviderModelID,
			"model_type":        m.ModelType,
			"conditions":        m.Conditions,
			"schedule":          m.Schedule,
			"extended_pricing":  m.ExtendedPricing,
			"legacy":            m.Legacy,
			"legacy_note":       m.LegacyNote,
			"released_at":       m.ReleasedAt,
		})
		if err != nil {
			return count, err
		}
		if ok {
			seenModels[seenKey] = true
			count++
		}
	}
	return count, nil
}

func (a *App) upsertExtractedModelAndPrice(
	source Resource,
	ev Object,
	officialID string,
	displayName string,
	currency string,
	components []Object,
	metadata ...Object,
) (bool, error) {
	if officialID == "" || len(components) == 0 {
		return false, nil
	}
	sourcePub := str(source.Data, "publisher_id")
	if sourcePub == "" {
		sourcePub = source.ID
	}
	pubInputID := officialID
	if source.ID == "huggingface-open" && len(metadata) > 0 {
		if pm := strings.TrimSpace(str(metadata[0], "provider_model_id")); strings.Contains(pm, "/") {
			pubInputID = pm
		}
	}
	authorPub := inferModelPublisher(source.ID, sourcePub, pubInputID, displayName)
	basis := inferPriceBasis(source.ID, sourcePub, authorPub)

	isLegacy := len(metadata) > 0 && boolean(metadata[0], "legacy")
	legacyNote := ""
	if len(metadata) > 0 {
		legacyNote = strings.TrimSpace(str(metadata[0], "legacy_note"))
	}
	modelStatus := "active"
	priceStatus := "verified_structured"
	if isLegacy {
		modelStatus = "legacy"
		priceStatus = "historical_reference"
	}

	evID := str(ev, "id")
	midKey := Object{"publisher": sourcePub, "official_id": officialID}
	if source.ID == "huggingface-open" {
		midKey = Object{"publisher": authorPub, "source": source.ID, "official_id": officialID}
	}
	mid := hash(midKey)
	modelObj := Object{
		"official_id":     officialID,
		"publisher_id":    authorPub,
		"source_id":       source.ID,
		"basis":           basis,
		"identity_status": "verified",
		"origin":          "collector",
		"status":          modelStatus,
		"evidence_ids":    []string{evID},
		"last_seen_at":    now(),
	}
	if isLegacy {
		modelObj["legacy"] = true
		if legacyNote != "" {
			modelObj["legacy_note"] = legacyNote
		}
	}
	if displayName != "" && displayName != officialID {
		modelObj["display_name"] = displayName
	}
	if len(metadata) > 0 {
		if mt := normalizeModelType(str(metadata[0], "model_type")); mt != "" {
			modelObj["model_type"] = mt
		}
	}
	releasedAt := ""
	if len(metadata) > 0 {
		releasedAt = kit.NormalizeReleaseDate(str(metadata[0], "released_at"))
	}
	if releasedAt == "" {
		releasedAt = kit.ExtractDateFromModelID(officialID)
	}
	if releasedAt != "" {
		modelObj["released_at"] = releasedAt
	}
	if len(metadata) > 0 && kit.IsValidModelID(str(metadata[0], "provider_model_id")) {
		pm := str(metadata[0], "provider_model_id")
		modelObj["provider_model_id"] = pm
		if source.ID == "huggingface-open" && !strings.EqualFold(pm, officialID) {
			modelObj["aliases"] = []string{pm}
		}
	}
	if isOpenWeightsComponents(components) {
		checkedAt := now()
		repoURL := ""
		if len(metadata) > 0 {
			repoURL = str(object(metadata[0], "extended_pricing"), "repo_url")
		}
		modelObj["capability_profiles"] = Object{
			"open_weights": Object{
				"scope":       "open_weights",
				"provider_id": source.ID,
				"conditions":  Object{},
				"fields": Object{
					"open_weights": Object{
						"value":      true,
						"origin":     "official",
						"url":        repoURL,
						"checked_at": checkedAt,
					},
				},
			},
		}
	}
	if e := a.upsertCollected("models", mid, modelObj); e != nil {
		return false, e
	}

	priceObj := Object{
		"model_id":     mid,
		"provider_id":  source.ID,
		"source_id":    source.ID,
		"currency":     currency,
		"basis":        basis,
		"components":   components,
		"evidence_ids": []string{evID},
		"status":       priceStatus,
		"origin":       "collector",
		"observed_at":  now(),
	}
	if isLegacy {
		priceObj["legacy"] = true
		if legacyNote != "" {
			priceObj["legacy_note"] = legacyNote
		}
	}
	pid := hash(Object{"source": source.ID, "model": mid, "basis": basis, "currency": currency})
	if len(metadata) > 0 {
		priceObj["collector_metadata_version"] = 1
		if c := object(metadata[0], "conditions"); len(c) > 0 {
			priceObj["conditions"] = c
		}
		if s := object(metadata[0], "schedule"); len(s) > 0 {
			priceObj["schedule"] = s
		}
		if ep := object(metadata[0], "extended_pricing"); len(ep) > 0 {
			priceObj["extended_pricing"] = ep
		}
	}
	if e := a.upsertCollected("prices", pid, priceObj); e != nil {
		return false, e
	}
	return true, nil
}

func normalizeModelType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "tts", "text-to-speech", "text_to_speech":
		return "tts"
	case "asr", "stt", "speech-to-text", "speech_to_text":
		return "asr"
	default:
		return ""
	}
}

func isOpenWeightsComponents(components []Object) bool {
	for _, c := range components {
		u := strings.ToLower(strings.TrimSpace(str(c, "unit")))
		if u == "open_weights" || u == "local_open_weights" || u == "self_hosted" {
			return true
		}
	}
	return false
}

func isOpenWeightsPrice(priceData Object) bool {
	if priceData == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(str(priceData, "currency")), "NONE") {
		return true
	}
	for _, rawC := range array(priceData, "components") {
		c := asCapabilityObject(rawC)
		u := strings.ToLower(strings.TrimSpace(str(c, "unit")))
		if u == "open_weights" || u == "local_open_weights" || u == "self_hosted" {
			return true
		}
	}
	return false
}

func isSpeechModelType(modelData, priceData Object) bool {
	if mt := normalizeModelType(str(modelData, "model_type")); mt == "tts" || mt == "asr" {
		return true
	}
	if priceData != nil {
		hasToken := false
		hasNonTokenSpeech := false
		for _, rawC := range array(priceData, "components") {
			c := asCapabilityObject(rawC)
			u := strings.ToLower(strings.TrimSpace(str(c, "unit")))
			switch u {
			case "", "token", "tokens":
				hasToken = true
			case "second", "seconds", "minute", "minutes", "hour", "hours", "character", "characters", "char", "chars", "utf8_byte", "utf8_bytes", "byte", "bytes":
				hasNonTokenSpeech = true
			}
		}
		if hasNonTokenSpeech && !hasToken {
			return true
		}
	}
	return false
}
