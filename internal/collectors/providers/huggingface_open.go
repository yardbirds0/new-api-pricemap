package providers

import (
	"encoding/json"
	"fmt"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// HuggingFaceOpenProvider dynamically discovers official open-weight and on-device
// LLM, ASR, and TTS models from the public Hugging Face Hub API and Open ASR Leaderboard.
// Models are recorded with pricing unit "open_weights" (no fabricated $0 cloud API price)
// and attributed to their true upstream author organization.
type HuggingFaceOpenProvider struct{}

func init() {
	collectors.Register(&HuggingFaceOpenProvider{})
}

func (p *HuggingFaceOpenProvider) ID() string   { return "huggingface-open" }
func (p *HuggingFaceOpenProvider) Name() string { return "Hugging Face 开源模型库" }

func (p *HuggingFaceOpenProvider) DefaultURLs() []string {
	return []string{
		"https://huggingface.co/api/models?pipeline_tag=automatic-speech-recognition&sort=trendingScore&direction=-1&limit=45",
		"https://huggingface.co/api/models?pipeline_tag=automatic-speech-recognition&sort=likes&direction=-1&limit=50",
		"https://huggingface.co/api/models?pipeline_tag=text-to-speech&sort=trendingScore&direction=-1&limit=35",
		"https://huggingface.co/api/models?pipeline_tag=text-to-speech&sort=likes&direction=-1&limit=40",
		"https://huggingface.co/api/models?pipeline_tag=text-generation&sort=trendingScore&direction=-1&limit=50",
		"https://huggingface.co/api/models?pipeline_tag=text-generation&sort=likes&direction=-1&limit=60",
		"https://huggingface.co/api/datasets/hf-audio/open-asr-leaderboard/leaderboard",
	}
}

func (p *HuggingFaceOpenProvider) AllowedHosts() []string {
	return []string{"huggingface.co"}
}

// recognizedHFOpenOrgs lists known first-party research labs and model authors on Hugging Face.
// Official releases from these orgs are admitted immediately when trending/listed; unknown orgs
// can still enter automatically once they reach strong community adoption (>= 400 likes) without
// being a quantization or fine-tune fork.
var recognizedHFOpenOrgs = map[string]bool{
	"telegrammessenger": true,
	"openai":            true,
	"meta-llama":        true,
	"facebook":          true,
	"google":            true,
	"microsoft":         true,
	"nvidia":            true,
	"qwen":              true,
	"funaudiollm":       true,
	"deepseek-ai":       true,
	"zai-org":           true,
	"thudm":             true,
	"mistralai":         true,
	"coherelabs":        true,
	"moonshotai":        true,
	"minimaxai":         true,
	"bytedance-seed":    true,
	"bytedance":         true,
	"stepfun-ai":        true,
	"inclusionai":       true,
	"xiaomimimo":        true,
	"baidu":             true,
	"tencent":           true,
	"ibm-granite":       true,
	"allenai":           true,
	"huggingfacetb":     true,
	"liquidai":          true,
	"sakanaai":          true,
	"arcee-ai":          true,
	"upstage":           true,
	"ai21labs":          true,
	"nousresearch":      true,
	"apple":             true,
	"usefulsensors":     true,
	"ai-sage":           true,
	"espnet":            true,
	"kyutai":            true,
	"hexgrad":           true,
	"canopylabs":        true,
	"resembleai":        true,
	"nari-labs":         true,
	"sesame":            true,
	"coqui":             true,
	"fishaudio":         true,
	"swivid":            true,
	"zyphra":            true,
	"openbmb":           true,
	"k2-fsa":            true,
	"supertone":         true,
	"neuphonic":         true,
	"maya-research":     true,
	"ai4bharat":         true,
	"suno":              true,
	"sparkaudio":        true,
	"openmoss-team":     true,
	"edge0":             true,
	"bigscience":        true,
	"01-ai":             true,
	"internlm":          true,
	"baai":              true,
	"servicenow-ai":     true,
	"tiiuae":            true,
	"lgai-exaone":       true,
	"naver-hyperclovax": true,
	"fermionresearch":   true,
	"amazon-fmr":        true,
	"moondream":         true,
	"breezeblue":        true,
}

var hfNoiseRepoSubstrings = []string{
	"-gguf", "_gguf", ".gguf",
	"-gptq", "_gptq",
	"-awq", "_awq",
	"-exl2", "_exl2",
	"-mlx", "_mlx",
	"-fp8", "_fp8",
	"-fp4", "_fp4",
	"-nvfp4", "_nvfp4",
	"-bnb-", "-4bit", "-8bit",
	"-onnx", "_onnx",
	"-bf16", "_bf16",
	"-fp16", "_fp16",
	"whisper.cpp",
	"uncensored",
	"abliterated",
	"obliterated",
	"roleplay",
	"-lora", "_lora", "lora-kit",
	"-adapter",
	"-heretic",
	"speaker-diarization",
	"diarization-community",
	"segmentation-3",
	"voice-activity",
	"-vad", "_vad",
	"__", // mirrored community re-uploads like User/Org__Model
}

var hfNoiseOrgs = map[string]bool{
	"pyannote":         true,
	"ggerganov":        true,
	"hf-audio":         true,
	"openai-community": true,
	"amx-community":    true,
	"bartowski":        true,
	"unsloth":          true,
	"lmstudio-community": true,
	"mlx-community":    true,
	"thebloke":         true,
	"mradermacher":     true,
	"obliteratus":      true,
}

func isHFNoiseRepo(org, repo string) bool {
	lowOrg := strings.ToLower(strings.TrimSpace(org))
	lowRepo := strings.ToLower(strings.TrimSpace(repo))
	if lowOrg == "" || lowRepo == "" || hfNoiseOrgs[lowOrg] {
		return true
	}
	full := lowOrg + "/" + lowRepo
	for _, kw := range hfNoiseRepoSubstrings {
		if strings.Contains(full, kw) {
			return true
		}
	}
	// Skip legacy pre-2022 research baselines that clutter LLM tables (e.g. gpt2, bloom)
	if lowRepo == "gpt2" || lowRepo == "bloom" || lowRepo == "phi-2" || strings.HasPrefix(lowRepo, "llama-2-") {
		return true
	}
	return false
}

func extractHFLicense(tags []string) string {
	for _, tg := range tags {
		lt := strings.ToLower(strings.TrimSpace(tg))
		if strings.HasPrefix(lt, "license:") {
			val := strings.TrimSpace(strings.TrimPrefix(tg, "license:"))
			if val != "" && !strings.EqualFold(val, "other") && !strings.EqualFold(val, "unknown") {
				return val
			}
		}
	}
	return ""
}

func inferHFDeployment(repo string, tags []string) (deployment string, streaming bool, langCount int) {
	lowRepo := strings.ToLower(repo)
	isOnDevice := strings.Contains(lowRepo, "tinyasr") ||
		strings.Contains(lowRepo, "moonshine") ||
		strings.Contains(lowRepo, "-edge") ||
		strings.Contains(lowRepo, "on-device")
	for _, tg := range tags {
		lt := strings.ToLower(strings.TrimSpace(tg))
		switch lt {
		case "on-device", "mobile", "edge":
			isOnDevice = true
		case "streaming", "realtime", "real-time":
			streaming = true
		}
		if len(lt) == 2 && lt[0] >= 'a' && lt[0] <= 'z' && lt[1] >= 'a' && lt[1] <= 'z' {
			langCount++
		}
	}
	if strings.Contains(lowRepo, "streaming") || strings.Contains(lowRepo, "realtime") || strings.Contains(lowRepo, "live") || strings.Contains(lowRepo, "tinyasr") {
		streaming = true
	}
	if isOnDevice {
		return "on_device", streaming, langCount
	}
	return "open_weights", streaming, langCount
}

func buildHFOpenModel(fullID, modelType, createdAt, license, deployment string, streaming bool, likes, langCount int) (collectors.ExtractedModel, bool) {
	slash := strings.IndexByte(fullID, '/')
	if slash <= 0 || slash >= len(fullID)-1 {
		return collectors.ExtractedModel{}, false
	}
	org := strings.TrimSpace(fullID[:slash])
	repo := strings.TrimSpace(fullID[slash+1:])
	if isHFNoiseRepo(org, repo) || !kit.IsValidModelID(repo) {
		return collectors.ExtractedModel{}, false
	}

	releasedAt := ""
	if len(createdAt) >= 10 {
		releasedAt = kit.NormalizeReleaseDate(createdAt[:10])
	}

	noteZh := "开源权重 · 免费本地/自部署（无官方云端 API）"
	noteEn := "Open weights · Free self-hosted / local (no official cloud API)"
	if deployment == "on_device" {
		noteZh = "开源端侧本地模型 · 免费自部署（无官方云端 API）"
		noteEn = "Open-weight on-device · Free local deployment (no official cloud API)"
	}

	ext := map[string]any{
		"deployment": deployment,
		"hf_repo":    fullID,
		"repo_url":   "https://huggingface.co/" + fullID,
		"note":       noteZh,
		"note_en":    noteEn,
	}
	if license != "" {
		ext["license"] = license
	}
	if streaming {
		ext["streaming"] = true
	}
	if likes > 0 {
		ext["hf_likes"] = likes
	}
	if langCount >= 5 {
		ext["languages_count"] = langCount
	}

	return collectors.ExtractedModel{
		ProviderModelID: fullID,
		ModelType:       modelType,
		OfficialID:      repo,
		DisplayName:     repo,
		ReleasedAt:      releasedAt,
		Currency:        "NONE",
		ExtendedPricing: ext,
		Components: []collectors.ExtractedComponent{{
			Dimension: "input",
			Amount:    "0",
			UnitSize:  "1",
			Unit:      "open_weights",
		}},
	}, true
}

type hfHubModelItem struct {
	ID            string   `json:"id"`
	PipelineTag   string   `json:"pipeline_tag"`
	Tags          []string `json:"tags"`
	Likes         int      `json:"likes"`
	TrendingScore float64  `json:"trendingScore"`
	CreatedAt     string   `json:"createdAt"`
	Private       bool     `json:"private"`
	Disabled      bool     `json:"disabled"`
}

type hfOpenASRItem struct {
	Rank    int     `json:"rank"`
	ModelID string  `json:"modelId"`
	Value   float64 `json:"value"`
}

func (p *HuggingFaceOpenProvider) Parse(body, rawURL string) ([]collectors.ExtractedModel, error) {
	lowerURL := strings.ToLower(rawURL)

	// 1. Hugging Face Open ASR Leaderboard JSON
	if strings.Contains(lowerURL, "open-asr-leaderboard") {
		var rows []hfOpenASRItem
		if err := json.Unmarshal([]byte(body), &rows); err != nil {
			return nil, collectors.FormatError(p.ID(), "invalid HF Open ASR JSON: "+err.Error())
		}
		var out []collectors.ExtractedModel
		seen := map[string]bool{}
		for _, r := range rows {
			mid := strings.TrimSpace(r.ModelID)
			if mid == "" || seen[strings.ToLower(mid)] {
				continue
			}
			slash := strings.IndexByte(mid, '/')
			if slash <= 0 {
				continue
			}
			org := strings.ToLower(strings.TrimSpace(mid[:slash]))
			repo := strings.TrimSpace(mid[slash+1:])
			if !recognizedHFOpenOrgs[org] {
				continue
			}
			dep, streaming, _ := inferHFDeployment(repo, nil)
			em, ok := buildHFOpenModel(mid, "asr", "", "", dep, streaming, 0, 0)
			if !ok {
				continue
			}
			seen[strings.ToLower(mid)] = true
			out = append(out, em)
		}
		if len(out) == 0 {
			return nil, collectors.FormatError(p.ID(), "no recognized open ASR models parsed from leaderboard")
		}
		return out, nil
	}

	// 2. Hugging Face Hub /api/models JSON
	var items []hfHubModelItem
	if err := json.Unmarshal([]byte(body), &items); err != nil {
		return nil, collectors.FormatError(p.ID(), "invalid HF Hub API JSON: "+err.Error())
	}

	defaultType := ""
	switch {
	case strings.Contains(lowerURL, "automatic-speech-recognition"):
		defaultType = "asr"
	case strings.Contains(lowerURL, "text-to-speech"):
		defaultType = "tts"
	}

	var out []collectors.ExtractedModel
	seen := map[string]bool{}
	for _, it := range items {
		if it.Private || it.Disabled {
			continue
		}
		fullID := strings.TrimSpace(it.ID)
		slash := strings.IndexByte(fullID, '/')
		if slash <= 0 || slash >= len(fullID)-1 {
			continue
		}
		org := strings.ToLower(strings.TrimSpace(fullID[:slash]))
		repo := strings.TrimSpace(fullID[slash+1:])

		// Quality gate: recognized first-party/research orgs OR breakout community models (>= 400 likes)
		isRecognized := recognizedHFOpenOrgs[org]
		if !isRecognized && it.Likes < 400 {
			continue
		}
		// For text-generation LLMs, require recognized org OR very high community signal (>= 1000 likes)
		// to avoid personal fine-tune clutter.
		mt := defaultType
		if mt == "" {
			switch strings.ToLower(strings.TrimSpace(it.PipelineTag)) {
			case "automatic-speech-recognition":
				mt = "asr"
			case "text-to-speech":
				mt = "tts"
			}
		}
		if mt == "" && !isRecognized && it.Likes < 1000 {
			continue
		}

		license := extractHFLicense(it.Tags)
		dep, streaming, langCount := inferHFDeployment(repo, it.Tags)
		em, ok := buildHFOpenModel(fullID, mt, it.CreatedAt, license, dep, streaming, it.Likes, langCount)
		if !ok {
			continue
		}
		key := strings.ToLower(fullID)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, em)
	}
	if len(out) == 0 {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("no open-weight models extracted from %s", rawURL))
	}
	return out, nil
}
