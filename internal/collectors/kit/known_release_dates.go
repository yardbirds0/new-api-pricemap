package kit

import (
	"regexp"
	"strconv"
	"strings"
)

var reSuffixYYMMDD = regexp.MustCompile(`-(2[3-9])(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])(?:$|-|:)`)

// knownModelReleaseDates stores verified public announcement / API release dates
// for official models whose vendor pricing pages or public changelogs omit dates.
// Keys are lowercase canonical model IDs (without org slash prefix or :0/:batch tag).
var knownModelReleaseDates = map[string]string{
	// OpenAI
	"gpt-5-search-api":       "2026-10",
	"gpt-6-astra-law":        "2026-09",
	"gpt-5.5-cyber-preview":  "2026-05-07",
	"gpt-rosalind-discovery": "2026-04-16",
	"text-embedding-ada-002": "2022-12-15",
	"gpt-4-turbo":            "2024-04-09",
	"o1":                     "2024-12-05",
	"o1-mini":                "2024-09-12",
	"o3-mini":                "2025-01-31",

	// Anthropic
	"claude-3.7-sonnet": "2025-02-24",
	"claude-3-7-sonnet": "2025-02-24",
	"claude-3.5-sonnet": "2024-06-20",
	"claude-3.5-haiku":  "2024-10-22",
	"claude-3-opus":     "2024-02-29",
	"claude-3-haiku":    "2024-03-07",

	// Google Gemini
	"gemini-4-hydrogen":     "2026-11-12",
	"gemini-4-carbon":       "2026-11-10",
	"gemini-4-argon":        "2026-10-13",
	"gemini-decision-1":     "2026-11-11",
	"gemini-3.8-live":       "2026-09-15",
	"gemini-3.6-flash":      "2026-07-21",
	"gemini-3.5-flash-lite": "2026-07-21",
	"gemini-2.0-flash-001":  "2025-02-05",
	"gemini-1.5-pro":        "2024-02-15",
	"gemini-1.5-flash":      "2024-05-14",

	// Meta / Muse & Llama
	"muse-ember-1.0":                     "2026-11-09",
	"muse-wonder-1.0":                    "2026-10-12",
	"muse-spark-1.3":                     "2026-09-02",
	"muse-spark-1.3-contributor":         "2026-09-02",
	"muse-spark-1.2-contributor":         "2026-08-21",
	"muse-spark-1.2":                     "2026-08-05",
	"muse-spark-1.1":                     "2026-07-16",
	"llama-3.3-70b-instruct":             "2024-12-06",
	"llama-3.3-70b-instruct-turbo":       "2024-12-06",
	"meta-llama-3.1-405b-instruct":       "2024-07-23",
	"meta-llama-3.1-405b-instruct-turbo": "2024-07-23",
	"llama-3.1-405b-instruct":            "2024-07-23",
	"llama-v3p1-405b-instruct":           "2024-07-23",
	"meta-llama-3.1-70b-instruct":        "2024-07-23",
	"meta-llama-3.1-70b-instruct-turbo":  "2024-07-23",
	"llama-3.1-70b-instruct":             "2024-07-23",
	"llama-v3p1-70b-instruct":            "2024-07-23",
	"llama-v3p3-70b-instruct":            "2024-12-06",

	// xAI / Grok
	"grok-4.3":         "2026-04-30",
	"grok-code-fast-1": "2025-08-28",
	"grok-3":           "2025-02-17",
	"grok-3-mini":      "2025-02-17",
	"grok-2-1212":      "2024-12-12",

	// DeepSeek
	"deepseek-v4.1-flash-1017": "2026-10-17",
	"deepseek-v4-1-flash-1017": "2026-10-17",
	"deepseek-v4.1-flash":      "2026-09-10",
	"deepseek-v4-1-flash":      "2026-09-10",
	"deepseek-v4-pro-0813":     "2026-08-12",
	"deepseek-v4-flash-0731":   "2026-07-31",
	"deepseek-v4-pro":          "2026-04-24",
	"deepseek-v3.2":            "2025-12-01",
	"deepseek-v3.1-terminus":   "2025-09-22",
	"deepseek-r1-0528":         "2025-05-28",
	"deepseek-v3-0324":         "2025-03-24",
	"deepseek-r1":              "2025-01-20",
	"deepseek-v3":              "2024-12-26",
	"deepseek-v2.5":            "2024-09-05",

	// Inception / Mercury
	"mercury-voice":  "2026-10-29",
	"mercury-3":      "2026-10-19",
	"mercury-decide": "2026-09-30",
	"mercury-2.5":    "2026-09-08",
	"mercury-edit-2": "2026-03-30",
	"mercury-2":      "2026-02-24",

	// Writer / Palmyra
	"palmyra-x6": "2026-08-13",

	// Mistral
	"mistral-large-4":       "2026-10-06",
	"mixtral-8x7b-instruct": "2023-12-11",

	// Amazon Nova
	"nova-2.5-sonic-v1":             "2026-10-05",
	"nova-2-pro-v1":                 "2025-12-02",
	"nova-2-lite-v1":                "2025-12-02",
	"nova-2-sonic-v1":               "2025-12-02",
	"nova-2-omni-v1":                "2025-12-02",
	"nova-multimodal-embeddings-v1": "2025-10-31",
	"nova-premier-v1":               "2025-10-31",
	"nova-pro-v1":                   "2024-12-05",
	"nova-micro-v1":                 "2024-12-05",

	// Perplexity / Sonar & Embed
	"pplx-decider-v1.3":          "2026-11-12",
	"pplx-decider-flash-v1.3":    "2026-11-12",
	"pplx-decider-v1.2":          "2026-10-16",
	"pplx-decider-flash-v1.2":    "2026-10-16",
	"pplx-embed-v1-4b":           "2026-02-26",
	"pplx-embed-v1-0.6b":         "2026-02-26",
	"pplx-embed-context-v1-4b":   "2026-02-26",
	"pplx-embed-context-v1-0.6b": "2026-02-26",

	// Cohere
	"embed-english-v3.0":      "2023-11-02",
	"embed-multilingual-v3.0": "2023-11-02",
	"command":                 "2023-03",
	"command-light":           "2023-03",

	// Upstage / Solar
	"solar-pro":         "2024-11-26",
	"solar-1-mini-chat": "2024-01-25",
	"embedding-query":   "2024-05",

	// Arcee AI
	"maestro-reasoning": "2025-05-05",
	"coder-large":       "2025-05-05",
	"spotlight":         "2025-05-05",
	"virtuoso-large":    "2025-05-04",

	// Voyage AI
	"rerank-3":                "2026-09-30",
	"rerank-3-lite":           "2026-09-30",
	"voyage-code-4":           "2026-08-13",
	"voyage-context-4":        "2026-06-29",
	"voyage-4":                "2026-01-15",
	"voyage-4-large":          "2026-01-15",
	"voyage-4-lite":           "2026-01-15",
	"voyage-multimodal-3.5":   "2026-01-15",
	"rerank-2.5":              "2025-08-11",
	"rerank-2.5-lite":         "2025-08-11",
	"voyage-context-3":        "2025-07-23",
	"voyage-3.5":              "2025-05-20",
	"voyage-3.5-lite":         "2025-05-20",
	"voyage-3-large":          "2025-01-07",
	"voyage-code-3":           "2024-12-04",
	"voyage-multimodal-3":     "2024-11-12",
	"rerank-2":                "2024-09-30",
	"rerank-2-lite":           "2024-09-30",
	"voyage-3":                "2024-09-18",
	"voyage-3-lite":           "2024-09-18",
	"voyage-multilingual-2":   "2024-06-10",
	"voyage-finance-2":        "2024-06-03",
	"voyage-law-2":            "2024-04-15",
	"voyage-large-2-instruct": "2024-05-05",
	"voyage-code-2":           "2024-01-23",
	"voyage-2":                "2024-01-23",
	"voyage-large-2":          "2024-01-23",
	"rerank-1":                "2024-05-29",
	"rerank-lite-1":           "2024-03-25",
	"voyage-lite-02-instruct": "2023-12-18",
	"voyage-lite-02":          "2023-12-18",
	"voyage-02":               "2023-12-18",
	"voyage-01":               "2023-10-24",
	"voyage-lite-01":          "2023-10-24",
	"voyage-lite-01-instruct": "2023-10-24",

	// Alibaba Qwen
	"qwen3.8-omni-flash":          "2026-09-18",
	"qwen3.8-max-0902":            "2026-09-02",
	"qwen3.8-flash":               "2026-08-26",
	"qwen3.8-27b":                 "2026-08-14",
	"qwen3.8-2.4t-a95b":           "2026-08-12",
	"qwen3.8-max":                 "2026-08-03",
	"qwen3.7-flash":               "2026-07-27",
	"qwen3.7-plus":                "2026-06-03",
	"qwen3.7-max":                 "2026-05-21",
	"qwen3.7-max-preview":         "2026-05-21",
	"qwen3.6-35b-a3b":             "2026-04-27",
	"qwen3.6-27b":                 "2026-04-27",
	"qwen3.6-flash":               "2026-04-27",
	"qwen3.6-plus":                "2026-04-02",
	"qwen3.5-9b":                  "2026-03-10",
	"qwen3.5-122b-a10b":           "2026-02-25",
	"qwen3.5-35b-a3b":             "2026-02-25",
	"qwen3.5-27b":                 "2026-02-25",
	"qwen3.5-397b-a17b":           "2026-02-16",
	"qwen3.5-plus":                "2026-02-15",
	"qwen3.5-flash":               "2026-02-15",
	"qwen3-vl-plus":               "2026-01",
	"qwen3-omni-flash":            "2025-12",
	"text-embedding-v4":           "2025-12",
	"qwen3-vl-8b-instruct":        "2025-10-14",
	"qwen3-coder-flash":           "2025-09-17",
	"qwen3-next-80b-a3b-instruct": "2025-09-11",
	"qwen-flash":                  "2025-07-28",
	"qwen3-rerank":                "2025-06-05",
	"qwen3-embedding-0.6b":        "2025-06-05",
	"qwen3-30b-a3b":               "2025-04-28",
	"qwen3-14b":                   "2025-04-28",
	"qwq-32b":                     "2025-03-06",
	"qwen-plus":                   "2025-01-25",
	"qwen-plus-latest":            "2025-01-25",
	"qwen-vl-max":                 "2025-01-25",
	"qwen-vl-plus":                "2025-01-25",
	"qwen-turbo":                  "2024-09-19",
	"qwen-turbo-latest":           "2024-09-19",
	"qwen-coder-plus":             "2024-11-06",
	"qwen-coder-turbo":            "2024-09-19",
	"qwen-long":                   "2024-05-21",
	"text-embedding-v3":           "2024-09-19",
	"text-embedding-v2":           "2023-11",
	"text-embedding-v1":           "2023-08",
	"qwen2.5-72b-instruct":        "2024-09-19",
	"qwen2.5-72b-instruct-turbo":  "2024-09-19",
	"qwen2p5-72b-instruct":        "2024-09-19",
	"qwen2-72b-instruct":          "2024-06-07",

	// Zhipu / GLM
	"glm-5.3-flashx-legal":     "2026-11-02",
	"glm-5.3-prime":            "2026-09-23",
	"glm-5.3-flashx":           "2026-09-18",
	"glm-5.3-flash":            "2026-08-26",
	"zai-glm-5-3-flash":        "2026-08-26",
	"glm-5.3":                  "2026-08-18",
	"zai-glm-5-3":              "2026-08-18",
	"glm-5.2":                  "2026-06-16",
	"glm-5.1":                  "2026-04-07",
	"glm-5v-turbo":             "2026-04-01",
	"glm-5":                    "2026-02-11",
	"glm-4.7-flash":            "2026-01-19",
	"glm-4.7-flashx":           "2026-01-19",
	"glm-4.6v-flash":           "2025-12-08",
	"glm-4.6v-flashx":          "2025-12-08",
	"glm-4.5-air":              "2025-07-25",
	"glm-4.1v-thinking-flash":  "2025-07-02",
	"glm-4.1v-thinking-flashx": "2025-07-02",
	"glm-z1-air":               "2025-04-15",
	"glm-z1-airx":              "2025-04-15",
	"glm-z1-flash":             "2025-04-15",
	"glm-z1-flashx":            "2025-04-15",
	"glm-4-9b-0414":            "2025-04-14",
	"glm-4v-plus-0111":         "2025-01-11",
	"glm-4v-flash":             "2024-12-09",
	"glm-4-plus":               "2024-08-29",
	"embedding-3":              "2024-08-29",
	"codegeex-4":               "2024-07-09",
	"glm-4-9b-chat":            "2024-06-05",
	"glm-4-airx":               "2024-06-05",
	"glm-4-long":               "2024-06-05",
	"glm-4v":                   "2024-01-16",
	"embedding-2":              "2024-01-16",
	"glm-3-turbo":              "2023-10-27",

	// Moonshot / Kimi
	"kimi-k3.1-pro":            "2026-10-23",
	"kimi-k3.1-pro-highspeed":  "2026-10-23",
	"kimi-k2.8-preview":        "2026-09-11",
	"kimi-k3":                  "2026-07-16",
	"kimi-k2.7-code":           "2026-06-12",
	"kimi-k2.7-code-highspeed": "2026-06-12",
	"kimi-k2.6":                "2026-04-20",
	"kimi-k2.5":                "2026-01-27",
	"kimi-k2-turbo-preview":    "2025-07-11",

	// MiniMax
	"minimax-m3.1-flash":    "2026-10-19",
	"minimax-h3-context-ir": "2026-07-31",
	"minimax-m3":            "2026-05-31",
	"minimax-m2.7":          "2026-03-18",
	"minimax-m2.5":          "2026-02-12",
	"minimax-m2.1":          "2025-12-23",
	"abab6.5-chat":          "2024-04-17",
	"abab6.5s-chat":         "2024-04-17",
	"abab5.5-chat":          "2023-06",
	"abab5.5s-chat":         "2023-06",

	// ByteDance Doubao / Volcano Ark
	"doubao-seed-2.1-pro":   "2026-06-23",
	"doubao-seed-2.1-lite":  "2026-06-23",
	"doubao-seed-2.1-turbo": "2026-06-23",
	"doubao-seed-2.0-pro":   "2026-02-14",
	"doubao-seed-2.0-lite":  "2026-02-14",
	"doubao-seed-2.0-mini":  "2026-02-14",
	"doubao-seed-2.0-code":  "2026-02-14",
	"doubao-pro-32k":        "2024-05-15",
	"doubao-pro-4k":         "2024-05-15",
	"doubao-lite-32k":       "2024-05-15",
	"doubao-lite-4k":        "2024-05-15",

	// Tencent Hunyuan
	"hy4":                   "2026-11-04",
	"hy4-preview":           "2026-08-28",
	"hy3":                   "2026-07-06",
	"hy-mt2-pro":            "2026-05-21",
	"hy-mt2-plus":           "2026-05-21",
	"hy-mt2-lite":           "2026-05-21",
	"hunyuan-a13b":          "2025-06-27",
	"hunyuan-a13b-instruct": "2025-06-27",
	"hunyuan-large":         "2024-11-04",
	"hunyuan-turbo":         "2024-09-05",
	"hunyuan-pro":           "2024-05-17",
	"hunyuan-standard":      "2024-05-17",
	"hunyuan-standard-256k": "2024-05-17",
	"hunyuan-lite":          "2024-05-17",

	// Baidu Qianfan / ERNIE
	"ernie-5.5-flash-preview": "2026-11-11",
	"ernie-5.1":               "2026-05",
	"ernie-4.0-turbo-8k":      "2024-06-28",
	"ernie-4.0-turbo-128k":    "2024-06-28",
	"ernie-speed-128k":        "2024-03",
	"ernie-lite-8k":           "2024-03",
	"ernie-3.5-8k":            "2023-06",
	"ernie-3.5-128k":          "2023-08",

	// StepFun
	"step-5-preview":         "2026-10-08",
	"step-3.7-flash":         "2026-05-28",
	"step-audio-r1.5":        "2026-04-28",
	"stepaudio-2.5-chat":     "2026-04",
	"stepaudio-2.5-realtime": "2026-04",
	"step-3.5-flash-2603":    "2026-03",
	"step-3.5-flash":         "2026-01-29",
	"step-audio-2":           "2025-07",
	"step-1o-turbo-vision":   "2025-01",
	"step-1o-audio":          "2025-02",
	"step-1-8k":              "2024-03",
	"step-1-32k":             "2024-03",
	"step-1-128k":            "2024-03",
	"step-1-256k":            "2024-03",

	// iFlytek Spark
	"spark-x2.6":     "2026-10",
	"spark-x2.5":     "2026-09-01",
	"spark-x2-flash": "2026-09-01",
	"generalv3.5":    "2024-01-30",
	"spark-lite":     "2024-05",

	// Baichuan
	"baichuan-m3":             "2026-01-13",
	"baichuan-m3-plus":        "2026-01-13",
	"baichuan-m2":             "2025-08",
	"baichuan-m2-plus":        "2025-08",
	"baichuan4-turbo":         "2024-10",
	"baichuan4-air":           "2024-10",
	"baichuan4":               "2024-05-22",
	"baichuan3-turbo":         "2024-01-29",
	"baichuan3-turbo-128k":    "2024-01-29",
	"baichuan-text-embedding": "2023-12",
	"baichuan2-53b":           "2023-09-25",
	"baichuan2-turbo":         "2023-09-25",
	"baichuan2-turbo-192k":    "2023-10-30",

	// Ant Ling
	"ling-3.1-flash":    "2026-10-02",
	"ling-3.0-flash-vl": "2026-09-10",
	"ling-3.0-flash":    "2026-07-23",
	"ling-mini-2.0":     "2025-09",

	// Meituan LongCat
	"longcat-2.5": "2026-11-01",

	// Xiaomi MiMo & 01.AI
	"mimo-v2.6-pro":       "2026-09-21",
	"mimo-v2.6-flash":     "2026-09-21",
	"mimo-v2.5-pro":       "2026-04-22",
	"yi-1.5-34b-chat-16k": "2024-05-13",
}

var knownSourceModelReleaseDates = map[string]string{
	"upstage:embedding-2": "2024-05",
	"zhipu:embedding-2":   "2024-01-16",
}

// LookupKnownReleaseDate returns a verified fallback release date (YYYY-MM-DD or YYYY-MM)
// for a model when official changelog scraping and 4-digit year suffix extraction did not match.
func LookupKnownReleaseDate(sourceID, officialID string) string {
	raw := strings.TrimSpace(officialID)
	if raw == "" {
		return ""
	}
	low := strings.ToLower(raw)
	srcLow := strings.ToLower(strings.TrimSpace(sourceID))
	if srcLow != "" {
		if dt, ok := knownSourceModelReleaseDates[srcLow+":"+low]; ok {
			return dt
		}
	}
	if dt, ok := knownModelReleaseDates[low]; ok {
		return dt
	}

	// Normalize common vendor/aggregator prefixes and tag suffixes (e.g. "amazon.nova-pro-v1:0", "arcee-ai/coder-large").
	norm := low
	if idx := strings.LastIndex(norm, "/"); idx >= 0 {
		norm = norm[idx+1:]
	}
	norm = strings.TrimPrefix(norm, "amazon.")
	if idx := strings.Index(norm, ":"); idx >= 0 {
		norm = norm[:idx]
	}
	if dt, ok := knownModelReleaseDates[norm]; ok {
		return dt
	}

	// Check unambiguous 6-digit YYMMDD suffixes (e.g. GLM-4-Flash-250414 -> 2025-04-14).
	if m := reSuffixYYMMDD.FindStringSubmatch(raw); m != nil {
		yy, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		if out, ok := validYMD(2000+yy, mo, d); ok {
			return out
		}
	}

	return ""
}
