package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const continuationPrefix = "Continue the prior task. The service may have restarted; inspect previous tool results before repeating any operation.\n"

type parsedToolRecord struct {
	ID             string
	Name           string
	Action         string
	DisplayTitle   string
	ArgsSummary    string
	ResultSummary  string
	ResultTotal    int64
	ResultReturned int64
	ResultSamples  []string
	HasResultStats bool
	Params         Object
	Status         string
	StartedAt      time.Time
	EndedAt        time.Time
	DurationMs     int64
	Error          string
	ResultPreview  string
	Artifact       Object
}

type parsedCallRecord struct {
	ID              string
	JobID           string
	SessionID       string
	TurnIndex       int
	CallIndex       int
	Timestamp       string
	TimestampMs     int64
	Status          string
	StopReason      string
	ErrorCode       string
	ErrorMessage    string
	UpstreamStatus  int
	InstanceID      string
	InstanceName    string
	ChannelID       string
	ChannelName     string
	ConfigID        string
	Model           string
	Endpoint        string
	ReasoningEffort string
	LatencyMs       int64
	TTFTMs          int64
	HasTTFT         bool
	IsRetry         bool
	InputTokens     int64
	OutputTokens    int64
	CacheRead       int64
	CacheWrite      int64
	Reasoning       int64
	TotalTokens     int64
	UserPrompt      string
	Assistant       string
	Thinking        string
	ToolIDs         []string
}

type parsedJobTurn struct {
	Job             Resource
	SessionID       string
	ConfigID        string
	InstanceID      string
	InstanceName    string
	ChannelID       string
	ChannelName     string
	Model           string
	Endpoint        string
	ReasoningEffort string
	CreatedAt       string
	UpdatedAt       string
	Status          string
	ErrorCode       string
	Error           string
	UpstreamStatus  int
	UserText        string
	Assistant       string
	Thinking        string
	LatencyMs       int64
	InputTokens     int64
	OutputTokens    int64
	CacheRead       int64
	CacheWrite      int64
	Reasoning       int64
	TotalTokens     int64
	Calls           []parsedCallRecord
	Tools           []parsedToolRecord
	ToolByID        map[string]parsedToolRecord
	Artifacts       []Object
}

func parseEventTime(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t
	}
	return time.Time{}
}

func truncateUTF8(s string, maxChars int) string {
	if maxChars <= 0 || len(s) <= maxChars {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars]) + "…"
}

type toolNameLookups struct {
	modelNameByID   map[string]string
	offeringLabelID map[string]string
	sourceNameByID  map[string]string
	channelNameKey  map[string]string
	channelByID     map[string]string
	instNameByID    map[string]string
}

var builtinSourceNames = map[string]string{
	"openai":               "OpenAI",
	"anthropic":            "Anthropic (Claude)",
	"claude":               "Anthropic (Claude)",
	"google-gemini":        "Google Gemini",
	"gemini":               "Google Gemini",
	"google":               "Google Gemini",
	"deepseek":             "DeepSeek",
	"minimax-cn":           "MiniMax",
	"minimax":              "MiniMax",
	"hailuo":               "MiniMax",
	"siliconflow":          "硅基流动",
	"alibaba-qwen":         "阿里百炼",
	"qwen":                 "阿里百炼",
	"dashscope":            "阿里百炼",
	"bytedance-ark":        "火山方舟",
	"ark":                  "火山方舟",
	"doubao":               "火山方舟",
	"zhipu":                "智谱 GLM",
	"glm":                  "智谱 GLM",
	"moonshot-kimi":        "月之暗面 Kimi",
	"kimi":                 "月之暗面 Kimi",
	"tencent-hunyuan":      "腾讯混元",
	"hunyuan":              "腾讯混元",
	"baidu-qianfan":        "百度千帆",
	"qianfan":              "百度千帆",
	"baichuan":             "百川智能",
	"iflytek-spark":        "讯飞星火",
	"spark":                "讯飞星火",
	"ant-ling":             "蚂蚁百灵",
	"xiaomi-mimo":          "小米 MiMo",
	"meituan-longcat":      "美团 LongCat",
	"lingyiwanwu":          "零一万物",
	"01-ai":                "零一万物",
	"yi":                   "零一万物",
	"sensenova":            "商汤日日新",
	"stepfun":              "阶跃星辰",
	"baai":                 "智源 BAAI",
	"internlm":             "书生浦语",
	"xai":                  "xAI (Grok)",
	"mistral":              "Mistral",
	"cohere":               "Cohere",
	"ai21":                 "AI21 Labs",
	"upstage":              "Upstage",
	"voyage-ai":            "Voyage AI",
	"jina-ai":              "Jina AI",
	"arcee":                "Arcee AI",
	"meta":                 "Meta / Muse",
	"nvidia":               "NVIDIA",
	"microsoft":             "Microsoft / MAI & Azure",
	"amazon":                "Amazon / AWS",
	"amazon-nova":           "Amazon / AWS",
	"writer":                "Writer / Palmyra",
	"inception":             "Inception / Mercury",
	"perplexity":            "Perplexity",
	"thinkingmachines":      "Thinking Machines Lab",
	"sakana":                "Sakana AI",
	"liquid":                "Liquid AI",
	"elevenlabs":            "ElevenLabs",
	"deepgram":              "Deepgram",
	"assemblyai":            "AssemblyAI",
	"fish-audio":            "Fish Audio",
	"cartesia":              "Cartesia",
	"speechmatics":          "Speechmatics",
	"gladia":                "Gladia",
	"inworld":               "Inworld AI",
	"soniox":                "Soniox",
	"rime":                  "Rime",
	"gradium":               "Gradium",
	"smallest":              "Smallest.ai",
	"revai":                 "Rev AI",
	"boson":                 "Boson AI",
	"sarvam":                "Sarvam AI",
	"mixedbread":            "Mixedbread",
	"canopylabs":            "Canopy Labs",
	"ibm":                   "IBM Granite",
	"openrouter":            "OpenRouter",
	"together-ai":           "Together AI",
	"fireworks-ai":          "Fireworks AI",
	"deepinfra":             "DeepInfra",
	"novita":                "Novita AI",
	"sambanova":             "SambaNova",
	"cerebras":              "Cerebras",
	"groq":                  "Groq",
	"parasail":              "Parasail",
	"cloudflare-workers-ai": "Cloudflare Workers AI",
	"nebius-token-factory":  "Nebius",
	"huggingface-open":      "Hugging Face 开源模型库",
	"telegram":              "Telegram",
	"hexgrad":               "Hexgrad (Kokoro)",
	"resemble":              "Resemble AI",
	"nari-labs":             "Nari Labs",
	"sesame":                "Sesame",
	"coqui":                 "Coqui",
	"usefulsensors":         "Useful Sensors (Moonshine)",
	"ai-sage":               "Salute / GigaAM",
	"espnet":                "ESPnet",
	"kyutai":                "Kyutai",
	"f5-tts":                "F5-TTS",
	"zyphra":                "Zyphra",
	"openbmb":               "OpenBMB",
	"k2-fsa":                "k2-fsa / Sherpa",
	"supertone":             "Supertone",
	"neuphonic":             "Neuphonic",
	"maya-research":         "Maya Research",
	"ai4bharat":             "AI4Bharat",
	"suno":                  "Suno",
	"sparkaudio":            "SparkAudio",
	"openmoss":              "OpenMOSS",
	"edge0":                 "Edge0",
	"allenai":               "AllenAI (OLMo)",
	"huggingface":           "Hugging Face",
	"apple":                 "Apple",
	"fermion":               "Fermion Research",
	"moondream":             "Moondream",
	"breezeblue":            "BreezeBlue",
	"tii":                   "TII (Falcon)",
	"lgai":                  "LG AI Research",
	"servicenow":            "ServiceNow",
	"naver":                 "Naver",
}

func resolveHumanSourceName(raw string, custom map[string]string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if custom != nil {
		if n := custom[s]; n != "" {
			return n
		}
		if n := custom[strings.ToLower(s)]; n != "" {
			return n
		}
	}
	if n := builtinSourceNames[strings.ToLower(s)]; n != "" {
		return n
	}
	return s
}

func isHexHashLike(s string) bool {
	if len(s) < 20 {
		return false
	}
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func humanizeCatalogStatus(st string) string {
	switch strings.ToLower(strings.TrimSpace(st)) {
	case "active":
		return "在售"
	case "legacy":
		return "历史旧版"
	case "mapped":
		return "已映射"
	case "unmapped":
		return "未映射"
	case "needs_agent":
		return "待识别"
	case "pending":
		return "待确认"
	case "approved":
		return "已确认"
	case "rejected":
		return "已驳回"
	case "previewed":
		return "待应用"
	case "applied":
		return "已应用"
	case "reconciled":
		return "已对账"
	case "verified_structured", "verified":
		return "已核验"
	default:
		return strings.TrimSpace(st)
	}
}

func defaultCatalogScopeLabel(kind string) string {
	switch kind {
	case "channels":
		return "全部渠道"
	case "offerings":
		return "全部渠道模型"
	case "models":
		return "全部标准模型"
	case "prices":
		return "全部价目"
	case "sources":
		return "全部价格源"
	case "mappings":
		return "全部映射记录"
	case "agent-configs":
		return "全部智能体配置"
	case "schedules":
		return "全部定时任务"
	case "calendars":
		return "全部节假日日历"
	case "decisions":
		return "全部核定记录"
	case "settings":
		return "全部系统设置"
	case "reviews":
		return "全部待确认单"
	case "changes":
		return "全部写回记录"
	case "instances":
		return "全部接入站点"
	default:
		return "全部记录"
	}
}

func humanizeToolCall(action string, params Object, lk toolNameLookups) (title string, summary string) {
	kind := str(params, "kind")
	resolveModel := func(mid string) string {
		if mid == "" {
			return ""
		}
		if lk.modelNameByID != nil {
			if n := lk.modelNameByID[mid]; n != "" {
				return n
			}
		}
		if isHexHashLike(mid) {
			return ""
		}
		return mid
	}
	resolveOffering := func(oid string) string {
		if oid == "" {
			return ""
		}
		if lk.offeringLabelID != nil {
			if n := lk.offeringLabelID[oid]; n != "" {
				return n
			}
		}
		if isHexHashLike(oid) {
			return ""
		}
		return oid
	}
	resolveChannel := func(instID, cid string) string {
		cid = strings.TrimSpace(cid)
		if cid == "" || cid == "<nil>" {
			return ""
		}
		if instID != "" && lk.channelNameKey != nil {
			if n := lk.channelNameKey[instID+":"+cid]; n != "" {
				return n
			}
		}
		if lk.channelByID != nil {
			if n := lk.channelByID[cid]; n != "" {
				return n
			}
		}
		return "#" + cid
	}
	resolveInst := func(instID string) string {
		instID = strings.TrimSpace(instID)
		if instID == "" {
			return ""
		}
		if lk.instNameByID != nil {
			if n := lk.instNameByID[instID]; n != "" {
				return n
			}
		}
		if instID == "default" {
			return ""
		}
		return instID
	}

	switch action {
	case "pricing.exchange_rate":
		if boolean(params, "refresh") {
			return "同步实时汇率", "USD ⇄ CNY"
		}
		return "获取实时汇率", "USD ⇄ CNY"
	case "site.pricing":
		if m := str(params, "model"); m != "" {
			return "读取站点当前定价", m
		}
		if q := str(params, "q"); q != "" {
			return "读取站点当前定价", "筛选：" + truncateUTF8(q, 24)
		}
		if inst := resolveInst(str(params, "instance_id")); inst != "" {
			return "读取站点当前定价", inst
		}
		return "读取站点当前定价", "全部模型定价"
	case "site.sync":
		if inst := resolveInst(str(params, "instance_id")); inst != "" {
			return "同步站点渠道与模型", inst
		}
		return "同步站点渠道与模型", "当前站点"
	case "site.probe":
		if params["channel_id"] != nil {
			if cid := fmt.Sprint(params["channel_id"]); cid != "" {
				return "检测站点渠道连通", "渠道：" + resolveChannel(str(params, "instance_id"), cid)
			}
		}
		if inst := resolveInst(str(params, "instance_id")); inst != "" {
			return "检测站点连接状态", inst
		}
		return "检测站点连接状态", "当前站点"
	case "source.refresh":
		return "抓取官方价格源", resolveHumanSourceName(str(params, "source_id"), lk.sourceNameByID)
	case "source.discover":
		return "发现价格源网页", resolveHumanSourceName(str(params, "source_id"), lk.sourceNameByID)
	case "source.fetch":
		src := resolveHumanSourceName(str(params, "source_id"), lk.sourceNameByID)
		return "读取官方价格网页", src
	case "evidence.read":
		if eid := str(params, "id"); eid != "" {
			return "核验价格网页内容", truncateUTF8(eid, 12)
		}
		return "核验价格网页内容", ""
	case "web.search":
		return "搜索公开网页信息", truncateUTF8(str(params, "query"), 32)
	case "catalog.list":
		parts := []string{}
		rawPub := strings.TrimSpace(str(params, "publisher_id"))
		rawSrc := strings.TrimSpace(str(params, "source_id"))
		rawPrv := strings.TrimSpace(str(params, "provider_id"))
		if rawPub != "" {
			parts = append(parts, "厂商："+resolveHumanSourceName(rawPub, lk.sourceNameByID))
		}
		if rawSrc != "" && !strings.EqualFold(rawSrc, rawPub) {
			parts = append(parts, "来源："+resolveHumanSourceName(rawSrc, lk.sourceNameByID))
		}
		if rawPrv != "" && !strings.EqualFold(rawPrv, rawPub) && !strings.EqualFold(rawPrv, rawSrc) {
			parts = append(parts, "提供方："+resolveHumanSourceName(rawPrv, lk.sourceNameByID))
		}
		if params["channel_id"] != nil {
			if ch := resolveChannel(str(params, "instance_id"), fmt.Sprint(params["channel_id"])); ch != "" {
				parts = append(parts, "渠道："+ch)
			}
		}
		if m := resolveModel(str(params, "model_id")); m != "" {
			parts = append(parts, m)
		}
		if oid := str(params, "official_id"); oid != "" {
			parts = append(parts, oid)
		}
		if st := humanizeCatalogStatus(str(params, "status")); st != "" {
			parts = append(parts, st)
		}
		if b := str(params, "basis"); b == "official" {
			parts = append(parts, "官方价")
		} else if b == "channel" {
			parts = append(parts, "渠道价")
		} else if b == "retail" {
			parts = append(parts, "零售价")
		}
		if cur := strings.ToUpper(strings.TrimSpace(str(params, "currency"))); cur != "" {
			parts = append(parts, cur)
		}
		if boolean(params, "configured_only") {
			parts = append(parts, "仅在用模型")
		}
		if _, hasEnabled := params["enabled_in_channel"]; hasEnabled && !boolean(params, "configured_only") {
			if boolean(params, "enabled_in_channel") {
				parts = append(parts, "已启用")
			} else {
				parts = append(parts, "未启用")
			}
		}
		if boolean(params, "include_stale") {
			parts = append(parts, "含待刷新")
		}
		if boolean(params, "include_missing") {
			parts = append(parts, "含远端缺失")
		}
		if q := str(params, "q"); q != "" {
			parts = append(parts, "搜索："+truncateUTF8(q, 24))
		}
		offset := int(integer(params, "offset"))
		limit := int(integer(params, "limit"))
		if offset > 0 {
			if limit > 0 {
				parts = append(parts, fmt.Sprintf("第 %d–%d 条", offset+1, offset+limit))
			} else {
				parts = append(parts, fmt.Sprintf("偏移 %d", offset))
			}
		} else if limit > 0 && limit != 50 && len(parts) > 0 {
			parts = append(parts, fmt.Sprintf("前 %d 条", limit))
		}
		if len(parts) == 0 {
			scope := defaultCatalogScopeLabel(kind)
			if limit > 0 && limit != 50 {
				parts = append(parts, fmt.Sprintf("%s · 前 %d 条", scope, limit))
			} else {
				parts = append(parts, scope)
			}
		}
		pill := strings.Join(parts, " · ")
		switch kind {
		case "sources":
			return "查询价格源目录", pill
		case "models":
			return "查询标准模型列表", pill
		case "prices":
			return "查询模型价格记录", pill
		case "offerings":
			return "查询站点渠道模型", pill
		case "channels":
			return "查询站点渠道列表", pill
		case "mappings":
			return "查询手动模型映射", pill
		case "agent-configs":
			return "查询智能体配置", pill
		case "schedules":
			return "查询定时同步任务", pill
		case "calendars":
			return "查询节假日日历", pill
		case "decisions":
			return "查询人工核定记录", pill
		case "settings":
			return "查询系统策略设置", pill
		case "reviews":
			return "查询待确认变更", pill
		case "changes":
			return "查询站点写回记录", pill
		case "instances":
			return "查询接入站点", pill
		default:
			if kind != "" {
				return "查询目录（" + kind + "）", pill
			}
			return "查询本地目录", pill
		}
	case "catalog.read":
		id := str(params, "id")
		switch kind {
		case "sources":
			return "读取价格源信息", resolveHumanSourceName(id, lk.sourceNameByID)
		case "models":
			return "读取模型详情", resolveModel(id)
		case "offerings":
			return "读取渠道模型详情", resolveOffering(id)
		case "prices":
			return "读取价格详情", truncateUTF8(id, 16)
		case "channels":
			return "读取站点渠道详情", resolveChannel(str(params, "instance_id"), id)
		case "mappings":
			return "读取手动映射详情", resolveOffering(id)
		case "agent-configs":
			return "读取智能体配置", id
		case "schedules":
			return "读取定时同步任务", id
		case "reviews":
			return "读取待确认单详情", truncateUTF8(id, 12)
		case "changes":
			return "读取写回记录详情", truncateUTF8(id, 12)
		case "instances":
			return "读取接入站点详情", resolveInst(id)
		default:
			return "读取目录记录", truncateUTF8(id, 16)
		}
	case "catalog.match":
		cnt := len(array(params, "offering_ids"))
		suffix := ""
		if cnt > 0 {
			suffix = fmt.Sprintf("%d 个渠道模型", cnt)
		}
		if boolean(params, "apply_exact") {
			return "自动对齐精确模型映射", suffix
		}
		return "匹配站点渠道模型", suffix
	case "catalog.propose":
		pType := str(params, "type")
		if pType == "mapping" {
			off := resolveOffering(str(params, "offering_id"))
			mdl := resolveModel(str(params, "model_id"))
			if off != "" && mdl != "" {
				return "生成模型关联确认单", off + " → " + mdl
			}
			return "生成模型关联确认单", off
		}
		if pType == "catalog_upsert" {
			if k := str(params, "kind"); k != "" {
				return "生成目录价格补充确认单", k
			}
			return "生成目录价格补充确认单", ""
		}
		return "生成变更确认单", ""
	case "catalog.site_mapping_preview":
		routes := array(params, "routes")
		if len(routes) > 0 {
			mode := "替换原名"
			if boolean(params, "keep_original") {
				mode = "保留原名"
			}
			if rm, ok := routes[0].(map[string]any); ok {
				firstAlias := str(Object(rm), "downstream_model")
				if len(routes) == 1 && firstAlias != "" {
					return "生成站点路由变更预览", fmt.Sprintf("→ %s · %s", firstAlias, mode)
				}
				if firstAlias != "" {
					return "生成站点路由变更预览", fmt.Sprintf("%d 项路由变更（%s 等 · %s）", len(routes), truncateUTF8(firstAlias, 22), mode)
				}
			}
			return "生成站点路由变更预览", fmt.Sprintf("%d 项路由变更 · %s", len(routes), mode)
		}
		return "生成站点路由变更预览", ""
	case "pricing.compile":
		if m := str(params, "model"); m != "" {
			return "换算站点计费参数", m
		}
		if pid := str(params, "price_id"); pid != "" {
			return "换算站点计费参数", truncateUTF8(pid, 12)
		}
		return "换算站点计费参数", ""
	case "pricing.quote":
		if m := resolveModel(str(params, "model_id")); m != "" {
			return "试算模型调用费用", m
		}
		return "试算模型调用费用", ""
	case "pricing.sales_policy":
		return "读取站点定价规则", ""
	case "pricing.sales_plan":
		rules := array(params, "rules")
		if len(rules) > 0 {
			return "测算目标价格方案", fmt.Sprintf("%d 条定价规则", len(rules))
		}
		return "测算目标价格方案", "默认加价方案"
	case "pricing.sales_preview":
		rules := array(params, "rules")
		if len(rules) > 0 {
			return "生成站点价格变更预览", fmt.Sprintf("%d 条定价规则", len(rules))
		}
		return "生成站点价格变更预览", "默认加价方案"
	case "changes.preview":
		ops := array(params, "operations")
		if len(ops) > 0 {
			return "生成站点配置变更预览", fmt.Sprintf("%d 项变更", len(ops))
		}
		return "生成站点配置变更预览", ""
	default:
		if action != "" {
			return "执行内部操作", action
		}
		return "数据处理", ""
	}
}

func summarizeToolParams(action string, params Object) string {
	_, s := humanizeToolCall(action, params, toolNameLookups{})
	return s
}

func summarizeToolResultDetails(action string, params Object, rawResult string, lookups toolNameLookups) (summary string, total int64, returned int64, samples []string, hasStats bool) {
	if strings.TrimSpace(rawResult) == "" {
		return "", 0, 0, nil, false
	}
	var env Object
	if err := json.Unmarshal([]byte(rawResult), &env); err != nil {
		return "", 0, 0, nil, false
	}
	res := object(env, "result")
	if len(res) == 0 {
		return "", 0, 0, nil, false
	}
	switch action {
	case "catalog.list":
		items := array(res, "items")
		returned = int64(len(items))
		total = returned
		if res["total"] != nil {
			total = integer(res, "total")
		}
		hasStats = true
		if returned > 0 && returned < total {
			summary = fmt.Sprintf("匹配 %d 条（返回 %d 条）", total, returned)
		} else {
			summary = fmt.Sprintf("共 %d 条", total)
		}
		kind := str(params, "kind")
		for _, raw := range items {
			if len(samples) >= 5 {
				break
			}
			m, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			obj := Object(m)
			d := object(obj, "data")
			if len(d) == 0 {
				d = obj
			}
			id := str(obj, "id")
			var label string
			switch kind {
			case "channels":
				nm := str(d, "name")
				cid := str(d, "id")
				if cid == "" {
					cid = id
				}
				if nm != "" {
					label = fmt.Sprintf("%s (#%s)", nm, cid)
				} else if cid != "" {
					label = "#" + cid
				}
			case "offerings":
				dm := str(d, "downstream_model")
				if dm == "" {
					dm = str(d, "upstream_model")
				}
				cn := str(d, "channel_name")
				if cn == "" && lookups.channelByID != nil {
					cid := str(d, "channel_id")
					inst := str(d, "instance_id")
					if inst == "" {
						inst = "default"
					}
					cn = lookups.channelByID[inst+":"+cid]
					if cn == "" {
						cn = lookups.channelByID[cid]
					}
				}
				if cn != "" && dm != "" {
					label = cn + " · " + dm
				} else {
					label = dm
				}
			case "models":
				label = str(d, "official_id")
				if label == "" {
					label = str(d, "display_name")
				}
				if label == "" {
					label = id
				}
			case "prices":
				mid := str(d, "model_id")
				if lookups.modelNameByID != nil && lookups.modelNameByID[mid] != "" {
					mid = lookups.modelNameByID[mid]
				}
				cur := strings.ToUpper(str(d, "currency"))
				if mid != "" && cur != "" {
					label = mid + " (" + cur + ")"
				} else {
					label = mid
				}
			case "mappings":
				from := str(d, "downstream_model")
				if from == "" {
					from = str(d, "offering_id")
				}
				to := str(d, "model_official_id")
				if to == "" {
					mid := str(d, "model_id")
					if lookups.modelNameByID != nil && lookups.modelNameByID[mid] != "" {
						to = lookups.modelNameByID[mid]
					} else {
						to = mid
					}
				}
				if from != "" && to != "" {
					label = from + " → " + to
				} else {
					label = from
				}
			case "agent-configs":
				label = str(d, "name")
				if label == "" {
					label = str(d, "model")
				}
			case "sources", "instances":
				label = str(d, "name")
				if label == "" {
					label = id
				}
			default:
				label = str(d, "name")
				if label == "" {
					label = id
				}
			}
			if label != "" {
				samples = append(samples, label)
			}
		}
		return summary, total, returned, samples, hasStats
	case "site.pricing":
		if res["total_models"] != nil {
			cnt := integer(res, "total_models")
			return fmt.Sprintf("共 %d 个模型", cnt), cnt, cnt, nil, true
		}
		if items := array(res, "items"); len(items) > 0 {
			return fmt.Sprintf("共 %d 个模型", len(items)), int64(len(items)), int64(len(items)), nil, true
		}
		if models := object(res, "models"); len(models) > 0 {
			return fmt.Sprintf("共 %d 个模型", len(models)), int64(len(models)), int64(len(models)), nil, true
		}
	case "catalog.site_mapping_preview", "changes.preview", "pricing.sales_preview":
		data := object(res, "data")
		if rows := array(object(data, "site_mapping"), "rows"); len(rows) > 0 {
			return fmt.Sprintf("已生成 %d 项名称映射", len(rows)), int64(len(rows)), int64(len(rows)), nil, true
		}
		if ops := array(data, "operations"); len(ops) > 0 {
			return fmt.Sprintf("已生成 %d 项变更", len(ops)), int64(len(ops)), int64(len(ops)), nil, true
		}
	case "pricing.sales_plan":
		if rows := array(res, "items"); len(rows) > 0 {
			return fmt.Sprintf("覆盖 %d 个模型", len(rows)), int64(len(rows)), int64(len(rows)), nil, true
		}
	case "catalog.propose":
		return "已生成确认单", 1, 1, nil, false
	}
	return "", 0, 0, nil, false
}

func normalizeToolError(raw string) string {
	s := redactInlineSecrets(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "{") {
		var obj Object
		if err := json.Unmarshal([]byte(s), &obj); err == nil {
			if errObj := object(obj, "error"); len(errObj) > 0 {
				if msg := strings.TrimSpace(str(errObj, "message")); msg != "" {
					s = msg
				}
			} else if msg := strings.TrimSpace(str(obj, "message")); msg != "" {
				s = msg
			}
		}
	}
	lower := strings.ToLower(s)
	switch {
	case strings.Contains(lower, "this alias is used by an agent configuration"):
		return "目标路由包含当前智能体正在使用的模型，请先切换智能体模型（或保留原模型名）后再修改该路由"
	case strings.Contains(lower, "task bridge is not configured"):
		return "内部工具桥接未初始化"
	case strings.Contains(lower, "route mapping did not change"):
		return "映射没有变化"
	case strings.Contains(lower, "only configured models on this site can be changed"):
		return "只能修改当前站点已配置的模型"
	case strings.Contains(lower, "site mapping changed; sync site models first"):
		return "站点映射已变化，请先同步站点模型"
	case strings.Contains(lower, "resource modified; refresh and retry"):
		return "数据版本已变更，请重新读取最新状态后重试"
	case strings.Contains(lower, "resource not found"):
		return "未找到目标记录"
	}
	return s
}

func extractMessageContent(msg Object) (text string, thinking string, toolCalls []Object) {
	var textParts []string
	var thinkParts []string
	for _, raw := range array(msg, "content") {
		block, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		b := Object(block)
		switch str(b, "type") {
		case "text":
			if t := str(b, "text"); t != "" {
				textParts = append(textParts, t)
			}
		case "thinking":
			if th := str(b, "thinking"); th != "" {
				thinkParts = append(thinkParts, th)
			}
		case "toolCall":
			toolCalls = append(toolCalls, b)
		}
	}
	return strings.TrimSpace(strings.Join(textParts, "\n\n")), strings.TrimSpace(strings.Join(thinkParts, "\n\n")), toolCalls
}

func cleanUserPrompt(raw string) string {
	s := strings.TrimPrefix(raw, continuationPrefix)
	return strings.TrimSpace(s)
}

func (a *App) extractToolArtifact(action, rawResult string) (string, Object) {
	if rawResult == "" {
		return "", nil
	}
	preview := truncateUTF8(rawResult, 4000)
	var envelope Object
	if err := json.Unmarshal([]byte(rawResult), &envelope); err != nil {
		return preview, nil
	}
	resObj := object(envelope, "result")
	if len(resObj) == 0 {
		return preview, nil
	}
	kind := str(resObj, "kind")
	id := str(resObj, "id")
	data := object(resObj, "data")
	if kind == "reviews" && id != "" {
		status := str(data, "status")
		version := integer(resObj, "version")
		if live, err := a.store.Get("reviews", id); err == nil {
			status = str(live.Data, "status")
			version = live.Version
			data = live.Data
		}
		proposalType := str(data, "type")
		label := fmt.Sprintf("本地提案 (%s)", proposalType)
		if proposalType == "mapping" {
			label = fmt.Sprintf("模型映射提案 · %s", truncateUTF8(str(data, "offering_id"), 12))
			if offer, err := a.store.Get("offerings", str(data, "offering_id")); err == nil {
				label = fmt.Sprintf("模型映射提案 · %s → 标准模型", str(offer.Data, "downstream_model"))
			}
		} else if proposalType == "catalog_upsert" {
			label = fmt.Sprintf("目录补充提案 · %s", str(data, "kind"))
		} else if proposalType == "remote_change" {
			label = fmt.Sprintf("远端写回提案 · %s", truncateUTF8(str(data, "change_id"), 10))
		}
		return preview, Object{
			"kind":          "review",
			"id":            id,
			"version":       version,
			"proposal_type": proposalType,
			"status":        status,
			"offering_id":   str(data, "offering_id"),
			"model_id":      str(data, "model_id"),
			"change_id":     str(data, "change_id"),
			"label":         label,
		}
	}
	if kind == "changes" && id != "" {
		status := str(data, "status")
		version := integer(resObj, "version")
		if live, err := a.store.Get("changes", id); err == nil {
			status = str(live.Data, "status")
			version = live.Version
			data = live.Data
		}
		opsCount := len(array(data, "operations"))
		changeKind := "writeback"
		label := fmt.Sprintf("写回预览 · %d 项变更", opsCount)
		if len(object(data, "site_mapping")) > 0 {
			changeKind = "site_mapping"
			if rows := array(object(data, "site_mapping"), "rows"); len(rows) > 0 {
				opsCount = len(rows)
			}
			label = fmt.Sprintf("站点映射写回预览 · %d 项名称映射", opsCount)
		} else if len(object(data, "sales_plan")) > 0 {
			changeKind = "sales_plan"
			label = fmt.Sprintf("站点价格写回预览 · %d 项操作", opsCount)
		}
		return preview, Object{
			"kind":             "change",
			"id":               id,
			"version":          version,
			"change_type":      changeKind,
			"status":           status,
			"operations_count": opsCount,
			"label":            label,
		}
	}
	return preview, nil
}

func (a *App) loadAgentRecordsData() ([]parsedJobTurn, error) {
	jobs, err := a.store.List("jobs")
	if err != nil {
		return nil, err
	}
	agentJobs := []Resource{}
	for _, j := range jobs {
		if str(j.Data, "type") == "agent" {
			agentJobs = append(agentJobs, j)
		}
	}
	if len(agentJobs) == 0 {
		return []parsedJobTurn{}, nil
	}

	configs, _ := a.store.List("agent-configs")
	cfgByID := map[string]Resource{}
	for _, c := range configs {
		cfgByID[c.ID] = c
	}
	instances, _ := a.store.List("instances")
	instByID := map[string]Resource{}
	for _, inst := range instances {
		instByID[inst.ID] = inst
	}
	channels, _ := a.store.List("channels")
	chanByKey := map[string]Resource{}
	chanNameKey := map[string]string{}
	chanByID := map[string]string{}
	for _, ch := range channels {
		instID := str(ch.Data, "instance_id")
		cid := fmt.Sprint(ch.Data["id"])
		chName := str(ch.Data, "name")
		chanByKey[instID+":"+cid] = ch
		chanNameKey[instID+":"+cid] = chName
		if chName != "" && chanByID[cid] == "" {
			chanByID[cid] = chName
		}
	}
	modelsList, _ := a.store.List("models")
	modelNameByID := map[string]string{}
	for _, m := range modelsList {
		label := str(m.Data, "display_name")
		if label == "" {
			label = str(m.Data, "official_id")
		}
		if label != "" {
			modelNameByID[m.ID] = label
		}
	}
	sourcesList, _ := a.store.List("sources")
	sourceNameByID := map[string]string{}
	for _, s := range sourcesList {
		if n := str(s.Data, "name"); n != "" {
			sourceNameByID[s.ID] = n
		}
	}
	offeringsList, _ := a.store.List("offerings")
	offeringLabelID := map[string]string{}
	for _, o := range offeringsList {
		dm := str(o.Data, "downstream_model")
		if dm == "" {
			dm = str(o.Data, "upstream_model")
		}
		chName := chanNameKey[str(o.Data, "instance_id")+":"+fmt.Sprint(o.Data["channel_id"])]
		if chName != "" && dm != "" {
			offeringLabelID[o.ID] = chName + " · " + dm
		} else if dm != "" {
			offeringLabelID[o.ID] = dm
		}
	}
	instNameByID := map[string]string{}
	for _, inst := range instances {
		if n := str(inst.Data, "name"); n != "" {
			instNameByID[inst.ID] = n
		}
	}
	lookups := toolNameLookups{
		modelNameByID:   modelNameByID,
		offeringLabelID: offeringLabelID,
		sourceNameByID:  sourceNameByID,
		channelNameKey:  chanNameKey,
		channelByID:     chanByID,
		instNameByID:    instNameByID,
	}

	type rawEvt struct {
		seq   int64
		typ   string
		timeS string
		raw   string
	}
	eventsByJob := map[string][]rawEvt{}
	placeholders := make([]string, len(agentJobs))
	args := make([]any, len(agentJobs))
	runningJob := map[string]bool{}
	for i, j := range agentJobs {
		placeholders[i] = "?"
		args[i] = j.ID
		st := str(j.Data, "status")
		if st == "running" || st == "queued" || st == "cancelling" {
			runningJob[j.ID] = true
		}
	}
	query := "SELECT seq, job_id, type, time, data FROM events WHERE job_id IN (" + strings.Join(placeholders, ",") + ") ORDER BY seq"
	rows, err := a.store.db.Query(query, args...)
	if err == nil {
		for rows.Next() {
			var seq int64
			var jobID, typ, timeS, dataRaw string
			if scanErr := rows.Scan(&seq, &jobID, &typ, &timeS, &dataRaw); scanErr == nil {
				eventsByJob[jobID] = append(eventsByJob[jobID], rawEvt{seq: seq, typ: typ, timeS: timeS, raw: dataRaw})
			}
		}
		_ = rows.Close()
	}

	// Sort jobs chronologically first so TurnIndex within each session is exact
	sort.Slice(agentJobs, func(i, j int) bool {
		ti := parseEventTime(str(agentJobs[i].Data, "created_at"))
		tj := parseEventTime(str(agentJobs[j].Data, "created_at"))
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return agentJobs[i].ID < agentJobs[j].ID
	})

	sessionTurnSeq := map[string]int{}
	out := make([]parsedJobTurn, 0, len(agentJobs))

	for _, j := range agentJobs {
		input := object(j.Data, "input")
		sessionID := str(input, "session_id")
		if sessionID == "" {
			sessionID = j.ID
		}
		sessionTurnSeq[sessionID]++
		turnIdx := sessionTurnSeq[sessionID]

		cfgID := str(input, "config_id")
		cfg, hasCfg := cfgByID[cfgID]
		instID := ""
		chanID := ""
		modelName := ""
		if hasCfg {
			instID = str(cfg.Data, "instance_id")
			chanID = fmt.Sprint(cfg.Data["channel_id"])
			modelName = str(cfg.Data, "model")
		}
		if instID == "" {
			instID = a.resolveInstanceID("")
		}
		instName := instID
		if inst, ok := instByID[instID]; ok && str(inst.Data, "name") != "" {
			instName = str(inst.Data, "name")
		}
		chanName := ""
		if ch, ok := chanByKey[instID+":"+chanID]; ok {
			chanName = str(ch.Data, "name")
		}
		if chanName == "" && chanID != "" {
			chanName = "渠道 #" + chanID
		}

		createdAt := str(j.Data, "created_at")
		if createdAt == "" {
			createdAt = j.UpdatedAt
		}
		statusAt := str(j.Data, "status_at")
		if statusAt == "" {
			statusAt = j.UpdatedAt
		}
		jobStatus := str(j.Data, "status")
		jobError := str(j.Data, "error")
		userPrompt := cleanUserPrompt(str(input, "message"))
		isActiveJob := runningJob[j.ID]
		endpoint := strings.ToLower(strings.TrimSpace(str(input, "endpoint")))
		if endpoint == "openai-responses" || endpoint == "responses" {
			endpoint = "responses"
		} else {
			endpoint = "chat"
		}
		reasoningEffort := strings.ToLower(strings.TrimSpace(str(input, "reasoning_effort")))
		if reasoningEffort == "off" {
			reasoningEffort = "none"
		}

		turn := parsedJobTurn{
			Job:             j,
			SessionID:       sessionID,
			ConfigID:        cfgID,
			InstanceID:      instID,
			InstanceName:    instName,
			ChannelID:       chanID,
			ChannelName:     chanName,
			Model:           modelName,
			Endpoint:        endpoint,
			ReasoningEffort: reasoningEffort,
			CreatedAt:       createdAt,
			UpdatedAt:       statusAt,
			Status:          jobStatus,
			Error:           jobError,
			UserText:        userPrompt,
			ToolByID:        map[string]parsedToolRecord{},
		}

		var (
			activeStart      time.Time
			activeStartStr   string
			activeFirstDelta time.Time
			activeStreamText string
			activeStreamThk  string
			pendingRetry     bool
			callSeq          int
			lastCallRawErr   string
			jobStartedAt     = parseEventTime(createdAt)
			jobEndedAt       = parseEventTime(statusAt)
			toolOrder        []string
			seenArtifacts    = map[string]bool{}
		)

		for _, ev := range eventsByJob[j.ID] {
			evTime := parseEventTime(ev.timeS)
			// Fast path for non-active jobs: avoid unmarshaling repetitive message_update deltas once TTFT is captured
			if ev.typ == "pi.message_update" && !isActiveJob {
				if !activeStart.IsZero() && activeFirstDelta.IsZero() && !evTime.IsZero() {
					activeFirstDelta = evTime
				}
				continue
			}

			var data Object
			_ = json.Unmarshal([]byte(ev.raw), &data)

			switch ev.typ {
			case "job.started":
				if !evTime.IsZero() {
					jobStartedAt = evTime
				}
			case "message.user":
				if txt := cleanUserPrompt(str(data, "text")); txt != "" && turn.UserText == "" {
					turn.UserText = txt
				}
			case "pi.auto_retry_start":
				pendingRetry = true
			case "pi.message_start":
				msg := object(data, "message")
				if str(msg, "role") == "assistant" {
					activeStart = evTime
					activeStartStr = ev.timeS
					activeFirstDelta = time.Time{}
					activeStreamText = ""
					activeStreamThk = ""
					if m := str(msg, "model"); m != "" && turn.Model == "" {
						turn.Model = m
					}
				}
			case "pi.message_update":
				if !activeStart.IsZero() && activeFirstDelta.IsZero() && !evTime.IsZero() {
					activeFirstDelta = evTime
				}
				if isActiveJob {
					msg := object(data, "message")
					if str(msg, "role") == "assistant" {
						txt, thk, _ := extractMessageContent(msg)
						if txt != "" {
							activeStreamText = txt
						}
						if thk != "" {
							activeStreamThk = thk
						}
					}
				}
			case "pi.message_end":
				msg := object(data, "message")
				if str(msg, "role") != "assistant" {
					continue
				}
				callSeq++
				mName := str(msg, "model")
				if mName == "" {
					mName = turn.Model
				} else if turn.Model == "" {
					turn.Model = mName
				}
				startT := activeStart
				startStr := activeStartStr
				if startT.IsZero() {
					startT = jobStartedAt
					startStr = createdAt
				}
				if startStr == "" {
					startStr = ev.timeS
				}
				var latencyMs int64
				if !startT.IsZero() && !evTime.IsZero() && evTime.After(startT) {
					latencyMs = evTime.Sub(startT).Milliseconds()
				}
				var ttftMs int64
				hasTTFT := false
				if !startT.IsZero() && !activeFirstDelta.IsZero() && !activeFirstDelta.Before(startT) {
					ttftMs = activeFirstDelta.Sub(startT).Milliseconds()
					hasTTFT = true
				}
				stopReason := str(msg, "stopReason")
				errMsg := redactInlineSecrets(strings.TrimSpace(str(msg, "errorMessage")))
				callStatus := "success"
				callErrCode := ""
				callErrText := ""
				callUpStatus := 0
				if stopReason == "error" || stopReason == "aborted" || errMsg != "" {
					if stopReason == "aborted" && (jobStatus == "cancelled" || strings.Contains(strings.ToLower(errMsg), "abort") || strings.Contains(strings.ToLower(errMsg), "cancel")) {
						callStatus = "cancelled"
						callErrCode = "cancelled"
						callErrText = ""
					} else {
						callStatus = "failed"
						if errMsg != "" {
							lastCallRawErr = errMsg
							callErrCode, callErrText, callUpStatus = classifyModelRunError(errMsg)
						} else {
							callErrCode = "stream_incomplete"
							callErrText = "模型响应流意外中断，请重新发送。"
						}
					}
				}

				usage := object(msg, "usage")
				inTok := integer(usage, "input")
				outTok := integer(usage, "output")
				cRead := integer(usage, "cacheRead")
				cWrite := integer(usage, "cacheWrite")
				rTok := integer(usage, "reasoning")
				if rTok == 0 {
					rTok = integer(usage, "reasoningTokens")
				}
				totTok := integer(usage, "totalTokens")
				if totTok <= 0 {
					totTok = inTok + outTok + cRead + cWrite + rTok
				}

				txt, thk, tcBlocks := extractMessageContent(msg)
				tcIDs := []string{}
				for _, tc := range tcBlocks {
					tcID := str(tc, "id")
					if tcID == "" {
						tcID = fmt.Sprintf("%s-tc-%d", j.ID, len(toolOrder)+1)
					}
					tcIDs = append(tcIDs, tcID)
					argsObj := object(tc, "arguments")
					act := str(argsObj, "action")
					pObj := object(argsObj, "params")
					existing, exists := turn.ToolByID[tcID]
					if !exists {
						toolOrder = append(toolOrder, tcID)
						existing = parsedToolRecord{
							ID:          tcID,
							Name:        str(tc, "name"),
							Action:      act,
							Params:      pObj,
							ArgsSummary: summarizeToolParams(act, pObj),
							Status:      "running",
						}
					} else {
						if existing.Action == "" && act != "" {
							existing.Action = act
						}
						if len(existing.Params) == 0 && len(pObj) > 0 {
							existing.Params = pObj
							existing.ArgsSummary = summarizeToolParams(existing.Action, pObj)
						}
					}
					turn.ToolByID[tcID] = existing
				}

				if txt != "" {
					turn.Assistant = txt
				}
				if thk != "" {
					turn.Thinking = thk
				}
				turn.InputTokens += inTok
				turn.OutputTokens += outTok
				turn.CacheRead += cRead
				turn.CacheWrite += cWrite
				turn.Reasoning += rTok
				turn.TotalTokens += totTok

				rec := parsedCallRecord{
					ID:              fmt.Sprintf("%s:%d", j.ID, callSeq),
					JobID:           j.ID,
					SessionID:       sessionID,
					TurnIndex:       turnIdx,
					CallIndex:       callSeq,
					Timestamp:       startStr,
					TimestampMs:     startT.UnixMilli(),
					Status:          callStatus,
					StopReason:      stopReason,
					ErrorCode:       callErrCode,
					ErrorMessage:    callErrText,
					UpstreamStatus:  callUpStatus,
					InstanceID:      instID,
					InstanceName:    instName,
					ChannelID:       chanID,
					ChannelName:     chanName,
					ConfigID:        cfgID,
					Model:           mName,
					Endpoint:        endpoint,
					ReasoningEffort: reasoningEffort,
					LatencyMs:       latencyMs,
					TTFTMs:          ttftMs,
					HasTTFT:         hasTTFT,
					IsRetry:         pendingRetry,
					InputTokens:     inTok,
					OutputTokens:    outTok,
					CacheRead:       cRead,
					CacheWrite:      cWrite,
					Reasoning:       rTok,
					TotalTokens:     totTok,
					UserPrompt:      turn.UserText,
					Assistant:       txt,
					Thinking:        thk,
					ToolIDs:         tcIDs,
				}
				turn.Calls = append(turn.Calls, rec)
				activeStart = time.Time{}
				activeStartStr = ""
				activeFirstDelta = time.Time{}
				pendingRetry = false

			case "tool.started":
				tcID := str(data, "call_id")
				if tcID == "" {
					continue
				}
				act := str(data, "name")
				pObj := object(data, "params")
				rec, exists := turn.ToolByID[tcID]
				if !exists {
					toolOrder = append(toolOrder, tcID)
					rec = parsedToolRecord{ID: tcID, Name: "manager", Status: "running"}
				}
				if act != "" {
					rec.Action = act
				}
				if len(pObj) > 0 {
					rec.Params = pObj
					rec.ArgsSummary = summarizeToolParams(rec.Action, pObj)
				}
				rec.StartedAt = evTime
				turn.ToolByID[tcID] = rec

			case "tool.completed":
				tcID := str(data, "call_id")
				if tcID == "" {
					continue
				}
				rec, exists := turn.ToolByID[tcID]
				if !exists {
					toolOrder = append(toolOrder, tcID)
					rec = parsedToolRecord{ID: tcID, Name: "manager", Action: str(data, "name")}
				}
				rec.Status = "completed"
				rec.EndedAt = evTime
				if !rec.StartedAt.IsZero() && !evTime.IsZero() && evTime.After(rec.StartedAt) {
					rec.DurationMs = evTime.Sub(rec.StartedAt).Milliseconds()
				}
				turn.ToolByID[tcID] = rec

			case "tool.failed":
				tcID := str(data, "call_id")
				if tcID == "" {
					continue
				}
				rec, exists := turn.ToolByID[tcID]
				if !exists {
					toolOrder = append(toolOrder, tcID)
					rec = parsedToolRecord{ID: tcID, Name: "manager", Action: str(data, "name")}
				}
				rec.Status = "failed"
				rec.Error = normalizeToolError(str(data, "error"))
				rec.EndedAt = evTime
				if !rec.StartedAt.IsZero() && !evTime.IsZero() && evTime.After(rec.StartedAt) {
					rec.DurationMs = evTime.Sub(rec.StartedAt).Milliseconds()
				}
				turn.ToolByID[tcID] = rec

			case "pi.tool_execution_end":
				tcID := str(data, "toolCallId")
				if tcID == "" {
					continue
				}
				rec, exists := turn.ToolByID[tcID]
				if !exists {
					toolOrder = append(toolOrder, tcID)
					rec = parsedToolRecord{ID: tcID, Name: str(data, "toolName")}
				}
				if boolean(data, "isError") {
					rec.Status = "failed"
				} else if rec.Status == "" || rec.Status == "running" {
					rec.Status = "completed"
				}
				if rec.EndedAt.IsZero() && !evTime.IsZero() {
					rec.EndedAt = evTime
					if !rec.StartedAt.IsZero() && evTime.After(rec.StartedAt) {
						rec.DurationMs = evTime.Sub(rec.StartedAt).Milliseconds()
					}
				}
				resObj := object(data, "result")
				var rawTexts []string
				for _, c := range array(resObj, "content") {
					if cm, ok := c.(map[string]any); ok && str(Object(cm), "text") != "" {
						rawTexts = append(rawTexts, str(Object(cm), "text"))
					}
				}
				joined := strings.Join(rawTexts, "\n")
				preview, artifact := a.extractToolArtifact(rec.Action, joined)
				rec.ResultPreview = preview
				if rec.Status == "completed" {
					rec.ResultSummary, rec.ResultTotal, rec.ResultReturned, rec.ResultSamples, rec.HasResultStats = summarizeToolResultDetails(rec.Action, rec.Params, joined, lookups)
				}
				if artifact != nil {
					rec.Artifact = artifact
					artKey := str(artifact, "kind") + ":" + str(artifact, "id")
					if !seenArtifacts[artKey] {
						seenArtifacts[artKey] = true
						turn.Artifacts = append(turn.Artifacts, artifact)
					}
				}
				if rec.Status == "failed" && rec.Error == "" && preview != "" {
					rec.Error = normalizeToolError(truncateUTF8(preview, 320))
				}
				turn.ToolByID[tcID] = rec
			}
		}

		explicitCode := strings.TrimSpace(str(j.Data, "error_code"))
		errDetails := object(j.Data, "error_details")
		explicitUp := int(integer(errDetails, "upstream_status"))
		if jobStatus == "cancelled" || explicitCode == "cancelled" || strings.Contains(strings.ToLower(jobError), "task cancelled") {
			turn.Status = "cancelled"
			turn.ErrorCode = "cancelled"
			turn.Error = ""
		} else if jobStatus == "interrupted" || explicitCode == "interrupted" {
			turn.Status = "interrupted"
			turn.ErrorCode = "interrupted"
			turn.Error = "服务重启导致任务中断，请检查状态后重试。"
		} else if jobStatus == "failed" {
			rawForClassify := jobError
			if lastCallRawErr != "" && (rawForClassify == "" || strings.Contains(rawForClassify, "model run ended with an error") || strings.Contains(rawForClassify, "Pi exited before agent_settled")) {
				rawForClassify = lastCallRawErr
			}
			cCode, cMsg, cUp := classifyModelRunError(rawForClassify)
			if explicitCode != "" && (cCode == "" || cCode == "upstream_rejected") {
				cCode = explicitCode
				if rawForClassify != "" && !strings.Contains(rawForClassify, "{") && !strings.Contains(strings.ToLower(rawForClassify), "model run ended") && !strings.Contains(strings.ToLower(rawForClassify), "pi exited") {
					cMsg = rawForClassify
				}
			}
			if explicitUp > 0 && cUp == 0 {
				cUp = explicitUp
			}
			if cUp == 0 && len(turn.Calls) > 0 {
				cUp = turn.Calls[len(turn.Calls)-1].UpstreamStatus
			}
			turn.ErrorCode = cCode
			turn.Error = cMsg
			turn.UpstreamStatus = cUp
		}

		// Handle in-flight active call or pre-message failed job
		if isActiveJob && (!activeStart.IsZero() || len(turn.Calls) == 0) {
			callSeq++
			startT := activeStart
			startStr := activeStartStr
			if startT.IsZero() {
				startT = jobStartedAt
				startStr = createdAt
			}
			var latMs int64
			if !startT.IsZero() {
				latMs = time.Since(startT).Milliseconds()
			}
			var ttftMs int64
			hasTTFT := false
			if !startT.IsZero() && !activeFirstDelta.IsZero() && !activeFirstDelta.Before(startT) {
				ttftMs = activeFirstDelta.Sub(startT).Milliseconds()
				hasTTFT = true
			}
			if activeStreamText != "" && turn.Assistant == "" {
				turn.Assistant = activeStreamText
			}
			if activeStreamThk != "" && turn.Thinking == "" {
				turn.Thinking = activeStreamThk
			}
			turn.Calls = append(turn.Calls, parsedCallRecord{
				ID:              fmt.Sprintf("%s:%d", j.ID, callSeq),
				JobID:           j.ID,
				SessionID:       sessionID,
				TurnIndex:       turnIdx,
				CallIndex:       callSeq,
				Timestamp:       startStr,
				TimestampMs:     startT.UnixMilli(),
				Status:          "running",
				StopReason:      "streaming",
				InstanceID:      instID,
				InstanceName:    instName,
				ChannelID:       chanID,
				ChannelName:     chanName,
				ConfigID:        cfgID,
				Model:           turn.Model,
				Endpoint:        endpoint,
				ReasoningEffort: reasoningEffort,
				LatencyMs:       latMs,
				TTFTMs:          ttftMs,
				HasTTFT:         hasTTFT,
				UserPrompt:      turn.UserText,
				Assistant:       activeStreamText,
				Thinking:        activeStreamThk,
			})
		} else if len(turn.Calls) == 0 && (turn.Status == "failed" || turn.Status == "cancelled" || turn.Status == "interrupted") {
			var latMs int64
			if !jobStartedAt.IsZero() && !jobEndedAt.IsZero() && jobEndedAt.After(jobStartedAt) {
				latMs = jobEndedAt.Sub(jobStartedAt).Milliseconds()
			}
			synthStatus := "failed"
			if turn.Status == "cancelled" {
				synthStatus = "cancelled"
			}
			turn.Calls = append(turn.Calls, parsedCallRecord{
				ID:              j.ID + ":1",
				JobID:           j.ID,
				SessionID:       sessionID,
				TurnIndex:       turnIdx,
				CallIndex:       1,
				Timestamp:       createdAt,
				TimestampMs:     jobStartedAt.UnixMilli(),
				Status:          synthStatus,
				StopReason:      turn.Status,
				ErrorCode:       turn.ErrorCode,
				ErrorMessage:    turn.Error,
				UpstreamStatus:  turn.UpstreamStatus,
				InstanceID:      instID,
				InstanceName:    instName,
				ChannelID:       chanID,
				ChannelName:     chanName,
				ConfigID:        cfgID,
				Model:           turn.Model,
				Endpoint:        endpoint,
				ReasoningEffort: reasoningEffort,
				LatencyMs:       latMs,
				UserPrompt:      turn.UserText,
			})
		}

		for _, id := range toolOrder {
			tRec := turn.ToolByID[id]
			if !isActiveJob && tRec.Status == "running" {
				if turn.Status == "completed" {
					tRec.Status = "completed"
				} else if turn.Status == "cancelled" {
					tRec.Status = "cancelled"
				} else {
					tRec.Status = "failed"
				}
			}
			tRec.DisplayTitle, tRec.ArgsSummary = humanizeToolCall(tRec.Action, tRec.Params, lookups)
			if tRec.Error != "" {
				tRec.Error = normalizeToolError(tRec.Error)
			}
			turn.ToolByID[id] = tRec
			turn.Tools = append(turn.Tools, tRec)
		}
		if !jobStartedAt.IsZero() && !jobEndedAt.IsZero() && jobEndedAt.After(jobStartedAt) {
			turn.LatencyMs = jobEndedAt.Sub(jobStartedAt).Milliseconds()
		} else {
			for _, c := range turn.Calls {
				turn.LatencyMs += c.LatencyMs
			}
		}

		out = append(out, turn)
	}

	return out, nil
}

func serializeToolRecord(t parsedToolRecord, includeFull bool) Object {
	preview := t.ResultPreview
	if !includeFull {
		preview = truncateUTF8(preview, 600)
	}
	title := t.DisplayTitle
	if title == "" {
		title, _ = humanizeToolCall(t.Action, t.Params, toolNameLookups{})
	}
	out := Object{
		"id":             t.ID,
		"name":           t.Name,
		"action":         t.Action,
		"display_title":  title,
		"args_summary":   t.ArgsSummary,
		"result_summary": t.ResultSummary,
		"status":         t.Status,
		"duration_ms":    t.DurationMs,
		"error":          t.Error,
		"result_preview": preview,
	}
	if t.HasResultStats {
		out["result_total"] = t.ResultTotal
		out["result_returned"] = t.ResultReturned
		if len(t.ResultSamples) > 0 {
			out["result_samples"] = t.ResultSamples
		}
	}
	if includeFull {
		out["params"] = t.Params
	}
	if t.Artifact != nil {
		out["artifact"] = t.Artifact
	}
	return out
}

func serializeCallRecord(c parsedCallRecord, toolByID map[string]parsedToolRecord, includeFull bool) Object {
	tools := []Object{}
	for _, tid := range c.ToolIDs {
		if tr, ok := toolByID[tid]; ok {
			tools = append(tools, serializeToolRecord(tr, includeFull))
		}
	}
	var tps float64
	if c.LatencyMs > 0 && c.OutputTokens > 0 {
		tps = float64(c.OutputTokens) / (float64(c.LatencyMs) / 1000.0)
	}
	var cacheHitRate float64
	denom := c.InputTokens + c.CacheRead + c.CacheWrite
	if denom > 0 && c.CacheRead > 0 {
		cacheHitRate = (float64(c.CacheRead) / float64(denom)) * 100.0
	}
	assistantPreview := c.Assistant
	thinkingPreview := c.Thinking
	if !includeFull {
		assistantPreview = truncateUTF8(assistantPreview, 500)
		thinkingPreview = truncateUTF8(thinkingPreview, 300)
	}
	out := Object{
		"id":               c.ID,
		"job_id":           c.JobID,
		"session_id":       c.SessionID,
		"turn_index":       c.TurnIndex,
		"call_index":       c.CallIndex,
		"timestamp":        c.Timestamp,
		"timestamp_ms":     c.TimestampMs,
		"status":           c.Status,
		"stop_reason":      c.StopReason,
		"error_code":       c.ErrorCode,
		"error_message":    c.ErrorMessage,
		"instance_id":      c.InstanceID,
		"instance_name":    c.InstanceName,
		"channel_id":       c.ChannelID,
		"channel_name":     c.ChannelName,
		"config_id":        c.ConfigID,
		"model":            c.Model,
		"endpoint":         c.Endpoint,
		"reasoning_effort": c.ReasoningEffort,
		"latency_ms":       c.LatencyMs,
		"has_ttft":         c.HasTTFT,
		"ttft_ms":          c.TTFTMs,
		"tps":              tps,
		"is_retry":         c.IsRetry,
		"cache_hit_rate":   cacheHitRate,
		"tokens": Object{
			"input":       c.InputTokens,
			"output":      c.OutputTokens,
			"cache_read":  c.CacheRead,
			"cache_write": c.CacheWrite,
			"reasoning":   c.Reasoning,
			"total":       c.TotalTokens,
		},
		"user_prompt":    c.UserPrompt,
		"assistant_text": assistantPreview,
		"thinking_text":  thinkingPreview,
		"tool_count":     len(tools),
		"tool_calls":     tools,
	}
	if c.UpstreamStatus > 0 {
		out["upstream_status"] = c.UpstreamStatus
	}
	return out
}

func buildConversationSummaries(turns []parsedJobTurn) []Object {
	bySession := map[string][]parsedJobTurn{}
	order := []string{}
	for _, t := range turns {
		if _, ok := bySession[t.SessionID]; !ok {
			order = append(order, t.SessionID)
		}
		bySession[t.SessionID] = append(bySession[t.SessionID], t)
	}
	summaries := make([]Object, 0, len(order))
	for _, sid := range order {
		group := bySession[sid]
		first := group[0]
		last := group[len(group)-1]
		latestCompletedID := ""
		callCount := 0
		toolCount := 0
		var totalTokens int64
		for _, g := range group {
			if g.Status == "completed" {
				latestCompletedID = g.Job.ID
			}
			callCount += len(g.Calls)
			toolCount += len(g.Tools)
			totalTokens += g.TotalTokens
		}
		title := truncateUTF8(first.UserText, 48)
		if title == "" {
			title = "智能体对话"
		}
		summaries = append(summaries, Object{
			"session_id":              sid,
			"latest_job_id":           last.Job.ID,
			"latest_completed_job_id": latestCompletedID,
			"config_id":               last.ConfigID,
			"instance_id":             last.InstanceID,
			"instance_name":           last.InstanceName,
			"channel_id":              last.ChannelID,
			"channel_name":            last.ChannelName,
			"model":                   last.Model,
			"title":                   title,
			"status":                  last.Status,
			"created_at":              first.CreatedAt,
			"updated_at":              last.UpdatedAt,
			"turn_count":              len(group),
			"call_count":              callCount,
			"tool_count":              toolCount,
			"total_tokens":            totalTokens,
		})
	}
	sort.Slice(summaries, func(i, j int) bool {
		ti := parseEventTime(str(summaries[i], "updated_at"))
		tj := parseEventTime(str(summaries[j], "updated_at"))
		return ti.After(tj)
	})
	return summaries
}

func (a *App) agentRecordsRoute(r *http.Request, p []string) (any, error) {
	if r.Method != http.MethodGet {
		return nil, &APIError{405, "method_not_allowed", "仅支持 GET 请求", nil}
	}
	turns, err := a.loadAgentRecordsData()
	if err != nil {
		return nil, err
	}

	// GET /api/v1/agent-records/session/{session_or_job_id}
	if len(p) == 3 && p[1] == "session" {
		target := strings.TrimSpace(p[2])
		resolvedSession := ""
		for _, t := range turns {
			if t.SessionID == target || t.Job.ID == target {
				resolvedSession = t.SessionID
				break
			}
		}
		if resolvedSession == "" {
			return nil, ErrNotFound
		}
		sessionTurns := []Object{}
		var first, last parsedJobTurn
		latestCompletedID := ""
		for _, t := range turns {
			if t.SessionID != resolvedSession {
				continue
			}
			if first.SessionID == "" {
				first = t
			}
			last = t
			if t.Status == "completed" {
				latestCompletedID = t.Job.ID
			}
			toolsOut := make([]Object, 0, len(t.Tools))
			for _, tr := range t.Tools {
				toolsOut = append(toolsOut, serializeToolRecord(tr, true))
			}
			callsOut := make([]Object, 0, len(t.Calls))
			for _, cr := range t.Calls {
				callsOut = append(callsOut, serializeCallRecord(cr, t.ToolByID, false))
			}
			turnObj := Object{
				"job_id":         t.Job.ID,
				"status":         t.Status,
				"error_code":     t.ErrorCode,
				"error":          t.Error,
				"created_at":     t.CreatedAt,
				"updated_at":     t.UpdatedAt,
				"user_text":      t.UserText,
				"assistant_text": t.Assistant,
				"thinking_text":  t.Thinking,
				"latency_ms":     t.LatencyMs,
				"call_count":     len(t.Calls),
				"tokens": Object{
					"input":       t.InputTokens,
					"output":      t.OutputTokens,
					"cache_read":  t.CacheRead,
					"cache_write": t.CacheWrite,
					"reasoning":   t.Reasoning,
					"total":       t.TotalTokens,
				},
				"tool_calls": toolsOut,
				"calls":      callsOut,
				"artifacts":  t.Artifacts,
			}
			if t.UpstreamStatus > 0 {
				turnObj["upstream_status"] = t.UpstreamStatus
			}
			sessionTurns = append(sessionTurns, turnObj)
		}
		return Object{
			"session_id":              resolvedSession,
			"latest_job_id":           last.Job.ID,
			"latest_completed_job_id": latestCompletedID,
			"config_id":               last.ConfigID,
			"instance_id":             last.InstanceID,
			"instance_name":           last.InstanceName,
			"channel_id":              last.ChannelID,
			"channel_name":            last.ChannelName,
			"model":                   last.Model,
			"status":                  last.Status,
			"created_at":              first.CreatedAt,
			"updated_at":              last.UpdatedAt,
			"turns":                   sessionTurns,
		}, nil
	}

	// GET /api/v1/agent-records/{record_id}
	if len(p) == 2 {
		wantID := strings.TrimSpace(p[1])
		for _, t := range turns {
			for _, c := range t.Calls {
				if c.ID == wantID {
					detail := serializeCallRecord(c, t.ToolByID, true)
					detail["job_status"] = t.Status
					detail["job_error_code"] = t.ErrorCode
					detail["job_error"] = t.Error
					if t.UpstreamStatus > 0 {
						detail["job_upstream_status"] = t.UpstreamStatus
					}
					detail["artifacts"] = t.Artifacts
					return detail, nil
				}
			}
		}
		return nil, ErrNotFound
	}

	if len(p) != 1 {
		return nil, ErrNotFound
	}

	// GET /api/v1/agent-records (list + facets + conversations)
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	wantSession := strings.TrimSpace(r.URL.Query().Get("session_id"))
	wantJob := strings.TrimSpace(r.URL.Query().Get("job_id"))
	wantStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	wantModel := strings.TrimSpace(r.URL.Query().Get("model"))
	wantChannel := strings.TrimSpace(r.URL.Query().Get("channel_id"))
	window := strings.TrimSpace(r.URL.Query().Get("window"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 1000 {
		limit = 300
	}

	var cutoff time.Time
	switch window {
	case "15m":
		cutoff = time.Now().Add(-15 * time.Minute)
	case "1h":
		cutoff = time.Now().Add(-1 * time.Hour)
	case "6h":
		cutoff = time.Now().Add(-6 * time.Hour)
	case "24h":
		cutoff = time.Now().Add(-24 * time.Hour)
	case "7d":
		cutoff = time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		cutoff = time.Now().Add(-30 * 24 * time.Hour)
	case "90d":
		cutoff = time.Now().Add(-90 * 24 * time.Hour)
	}
	fromMs, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("from")), 10, 64)
	toMs, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("to")), 10, 64)

	type callWithMap struct {
		rec      parsedCallRecord
		toolByID map[string]parsedToolRecord
	}
	allCalls := []callWithMap{}
	modelCounts := map[string]int{}
	channelCounts := map[string]int{}
	channelNames := map[string]string{}
	effortCounts := map[string]int{}
	var (
		totalSuccess int
		totalFailed  int
		sumIn        int64
		sumOut       int64
		sumCacheRead int64
		sumCacheWrt  int64
		sumReasoning int64
		sumTotal     int64
		sumTools     int
	)

	for _, t := range turns {
		for _, c := range t.Calls {
			if c.Status == "running" {
				continue
			}
			if fromMs > 0 {
				if c.TimestampMs > 0 && c.TimestampMs < fromMs {
					continue
				}
			} else if !cutoff.IsZero() && c.TimestampMs > 0 && c.TimestampMs < cutoff.UnixMilli() {
				continue
			}
			if toMs > 0 && c.TimestampMs > 0 && c.TimestampMs > toMs {
				continue
			}
			if c.Model != "" {
				modelCounts[c.Model]++
			}
			if c.ChannelID != "" {
				channelCounts[c.ChannelID]++
				channelNames[c.ChannelID] = c.ChannelName
			}
			effKey := c.ReasoningEffort
			if effKey == "" {
				effKey = "default"
			}
			effortCounts[effKey]++
			switch c.Status {
			case "success":
				totalSuccess++
			case "failed":
				totalFailed++
			}
			sumIn += c.InputTokens
			sumOut += c.OutputTokens
			sumCacheRead += c.CacheRead
			sumCacheWrt += c.CacheWrite
			sumReasoning += c.Reasoning
			sumTotal += c.TotalTokens
			sumTools += len(c.ToolIDs)

			if wantSession != "" && c.SessionID != wantSession {
				continue
			}
			if wantJob != "" && c.JobID != wantJob {
				continue
			}
			if wantStatus != "" && wantStatus != "all" && c.Status != wantStatus {
				continue
			}
			if wantModel != "" && c.Model != wantModel {
				continue
			}
			if wantChannel != "" && c.ChannelID != wantChannel {
				continue
			}
			if q != "" {
				haystack := strings.ToLower(strings.Join([]string{
					c.ID, c.JobID, c.SessionID, c.Model, c.ChannelName, c.ChannelID, c.UserPrompt, c.Assistant, c.ErrorMessage,
				}, " "))
				matched := strings.Contains(haystack, q)
				if !matched {
					for _, tid := range c.ToolIDs {
						if tr, ok := t.ToolByID[tid]; ok {
							if strings.Contains(strings.ToLower(tr.Action+" "+tr.ArgsSummary), q) {
								matched = true
								break
							}
						}
					}
				}
				if !matched {
					continue
				}
			}
			allCalls = append(allCalls, callWithMap{rec: c, toolByID: t.ToolByID})
		}
	}

	sort.Slice(allCalls, func(i, j int) bool {
		if allCalls[i].rec.TimestampMs != allCalls[j].rec.TimestampMs {
			return allCalls[i].rec.TimestampMs > allCalls[j].rec.TimestampMs
		}
		if allCalls[i].rec.JobID != allCalls[j].rec.JobID {
			return allCalls[i].rec.JobID > allCalls[j].rec.JobID
		}
		return allCalls[i].rec.CallIndex > allCalls[j].rec.CallIndex
	})

	totalFiltered := len(allCalls)
	if len(allCalls) > limit {
		allCalls = allCalls[:limit]
	}
	items := make([]Object, 0, len(allCalls))
	for _, item := range allCalls {
		items = append(items, serializeCallRecord(item.rec, item.toolByID, false))
	}

	modelFacets := make([]Object, 0, len(modelCounts))
	for m, cnt := range modelCounts {
		modelFacets = append(modelFacets, Object{"model": m, "count": cnt})
	}
	sort.Slice(modelFacets, func(i, j int) bool {
		ci, cj := integer(modelFacets[i], "count"), integer(modelFacets[j], "count")
		if ci != cj {
			return ci > cj
		}
		return str(modelFacets[i], "model") < str(modelFacets[j], "model")
	})

	channelFacets := make([]Object, 0, len(channelCounts))
	for cid, cnt := range channelCounts {
		channelFacets = append(channelFacets, Object{"channel_id": cid, "channel_name": channelNames[cid], "count": cnt})
	}
	sort.Slice(channelFacets, func(i, j int) bool {
		ci, cj := integer(channelFacets[i], "count"), integer(channelFacets[j], "count")
		if ci != cj {
			return ci > cj
		}
		return str(channelFacets[i], "channel_id") < str(channelFacets[j], "channel_id")
	})

	effortFacets := make([]Object, 0, len(effortCounts))
	for eff, cnt := range effortCounts {
		effortFacets = append(effortFacets, Object{"effort": eff, "count": cnt})
	}
	sort.Slice(effortFacets, func(i, j int) bool {
		return integer(effortFacets[i], "count") > integer(effortFacets[j], "count")
	})

	return Object{
		"items":         items,
		"total":         totalFiltered,
		"conversations": buildConversationSummaries(turns),
		"facets": Object{
			"models":   modelFacets,
			"channels": channelFacets,
			"efforts":  effortFacets,
			"totals": Object{
				"calls":              totalSuccess + totalFailed,
				"success":            totalSuccess,
				"failed":             totalFailed,
				"running":            0,
				"input_tokens":       sumIn,
				"output_tokens":      sumOut,
				"cache_read_tokens":  sumCacheRead,
				"cache_write_tokens": sumCacheWrt,
				"reasoning_tokens":   sumReasoning,
				"total_tokens":       sumTotal,
				"tool_calls":         sumTools,
			},
		},
	}, nil
}
