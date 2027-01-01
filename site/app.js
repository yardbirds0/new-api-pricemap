(() => {
  "use strict";

  const PAGE_SIZE = 60;
  const MAX_COMPARE = 4;
  const DASH = "\u2014";
  const DASH_HTML = `<span class="dash">${DASH}</span>`;

  const LANG_STORAGE_KEY = "pricemap_lang";

  const EMBLEM_ZH_SVG = `<svg class="lang-emblem" viewBox="0 0 22 22" width="20" height="20" aria-hidden="true"><rect x="1" y="1" width="20" height="20" rx="5.5" fill="#141923"/><rect x="6.1" y="7.7" width="9.8" height="5.4" rx="1.1" fill="none" stroke="#FFFFFF" stroke-width="1.65" stroke-linejoin="round"/><path d="M11 4.7V17.3" fill="none" stroke="#FFFFFF" stroke-width="1.65" stroke-linecap="round"/></svg>`;

  const EMBLEM_EN_SVG = `<svg class="lang-emblem" viewBox="0 0 22 22" width="20" height="20" aria-hidden="true"><rect x="1" y="1" width="20" height="20" rx="5.5" fill="#1d5fbf"/><path d="M9.6 7.2H5.2V14.8H9.6M5.2 11H8.9M12.1 14.8V7.2L16.7 14.8V7.2" fill="none" stroke="#FFFFFF" stroke-width="1.55" stroke-linecap="round" stroke-linejoin="round"/></svg>`;

  const LANG_META = {
    zh: { label: "简体中文", htmlLang: "zh-CN", svg: EMBLEM_ZH_SVG },
    en: { label: "English", htmlLang: "en", svg: EMBLEM_EN_SVG },
  };

  const CHANNEL_NAMES = {
    "openrouter": "OpenRouter",
    "deepinfra": "DeepInfra",
    "novita": "Novita AI",
    "siliconflow": "SiliconFlow",
    "alibaba-qwen": "阿里百炼 (渠道)",
    "iflytek-spark": "讯飞星火",
    "together-ai": "Together AI",
    "nebius-token-factory": "Nebius",
    "baidu-qianfan": "百度千帆",
    "fireworks-ai": "Fireworks AI",
    "tencent-hunyuan": "腾讯混元",
    "bytedance-ark": "火山方舟",
    "sambanova": "SambaNova",
    "groq": "Groq",
    "deepgram": "Deepgram (渠道)",
    "arcee": "Arcee AI",
    "mistral": "Mistral (渠道)",
  };

  const CHANNEL_NAMES_EN = {
    "openrouter": "OpenRouter",
    "deepinfra": "DeepInfra",
    "novita": "Novita AI",
    "siliconflow": "SiliconFlow",
    "alibaba-qwen": "Alibaba Cloud (Channel)",
    "iflytek-spark": "iFlytek Spark",
    "together-ai": "Together AI",
    "nebius-token-factory": "Nebius",
    "baidu-qianfan": "Baidu Qianfan",
    "fireworks-ai": "Fireworks AI",
    "tencent-hunyuan": "Tencent Hunyuan",
    "bytedance-ark": "ByteDance Ark",
    "sambanova": "SambaNova",
    "groq": "Groq",
    "deepgram": "Deepgram (Channel)",
    "arcee": "Arcee AI",
    "mistral": "Mistral (Channel)",
  };

  const VENDOR_NAMES_EN = {
    "alibaba-qwen": "Alibaba Cloud / Qwen",
    "zhipu": "Zhipu AI / GLM",
    "minimax-cn": "MiniMax (CN)",
    "bytedance-ark": "ByteDance Ark / Doubao Seed",
    "tencent-hunyuan": "Tencent Hunyuan",
    "stepfun": "StepFun",
    "baidu-qianfan": "Baidu Qianfan / ERNIE",
    "iflytek-spark": "iFlytek Spark",
    "baichuan": "Baichuan",
    "ant-ling": "Ant Group / inclusionAI Ling",
    "xiaomi-mimo": "Xiaomi / MiMo",
    "meituan-longcat": "Meituan / LongCat",
    "siliconflow": "SiliconFlow",
  };

  const I18N = {
    zh: {
      "doc.title": "PriceMap · 公开模型价格与规格库 · Open Data & New API 上游源",
      "doc.desc": "每日自动同步全球主流 AI 原厂官方定价、上下文规格、能力标签、峰谷分时优惠与 Artificial Analysis v3 实测吞吐，同时提供开放 JSON/CSV 与 New API 上游价格源。",
      "aria.toggleSidebar": "展开或收起筛选侧边栏",
      "title.toggleSidebar": "收起 / 展开侧边栏 ( [ )",
      "brand.sub": "公开模型价格与规格库",
      "search.placeholder": "搜索模型 ID、原厂厂商、渠道或能力…",
      "search.aria": "搜索模型",
      "search.clear": "清空搜索",
      "fx.title": "数据每日自动同步；点击币种切换可按此汇率实时折算",
      "github.aria": "在 GitHub 查看原项目仓库",
      "github.title": "GitHub 开源仓库 (yardbirds0/new-api-pricemap)",
      "lang.aria": "切换语言（当前：简体中文）",
      "lang.title": "切换语言：简体中文 / English",
      "lang.menuAria": "选择语言",
      "aria.sidebar": "视图与筛选侧边栏",
      "sb.mobileHead": "导航与条件筛选",
      "aria.closeSidebar": "关闭侧边栏",
      "sb.views": "工作视图",
      "aria.mainNav": "主导航",
      "nav.catalog": "模型价格与规格库 (LLM)",
      "nav.asr": "语音识别 (ASR)",
      "nav.tts": "语音合成 (TTS)",
      "nav.api": "开放接口 & New API",
      "sb.basis": "定价口径",
      "sb.resetAll": "重置全部",
      "basis.official": "原厂官方",
      "basis.channel": "第三方渠道",
      "sb.includeLegacy": "含已下架旧模型",
      "sb.capabilities": "能力与特征",
      "cap.reasoning": "深度推理",
      "cap.vision": "视觉图像",
      "cap.tools": "工具调用",
      "cap.structured": "结构化输出",
      "cap.cache": "提示词缓存",
      "cap.offpeak": "峰谷分时",
      "cap.perf": "AA v3 实测",
      "cap.streaming": "实时流式",
      "cap.offline": "离线转写",
      "cap.progressive": "流式首包",
      "cap.speech_lat": "含延迟 / 倍速",
      "cap.speech_wer": "含 WER 准确率",
      "cap.speech_elo": "含 Elo 音质分",
      "cap.speech_bench": "含语音实测",
      "cap.bill_duration": "按时长计费",
      "cap.bill_chars": "按字符计费",
      "cap.bill_bytes": "按字节计费",
      "cap.bill_token": "按 Token 计费",
      "cap.open_weights": "开源本地 / 自部署",
      "sb.minContext": "最小上下文窗口",
      "ctx.any": "不限",
      "sb.columns": "自定义展示列",
      "col.cache": "缓存读 / 写价",
      "col.context": "上下文 / 最大输出",
      "col.caps": "核心能力标签",
      "col.perf": "AA v3 吞吐速度",
      "col.release": "独立发布日期列",
      "sb.vendorsOfficial": "原厂厂商",
      "sb.vendorsChannel": "第三方渠道来源",
      "sb.clearSelected": "清空已选",
      "sb.vendorSearchPlaceholder": "筛选厂商或渠道…",
      "aria.vendorList": "厂商或渠道筛选",
      "sb.noVendorMatch": "无匹配来源",
      "sheet.catalogTitle": "公开模型价格与规格库 (LLM)",
      "sheet.asrTitle": "语音识别价格与延迟库 (ASR)",
      "sheet.ttsTitle": "语音合成价格与延迟库 (TTS)",
      "sheet.apiTitle": "开放数据接口 & New API 上游价格源",
      "btn.switchToApi": "API 与 New API 接入",
      "btn.switchToCatalog": "浏览模型价格库",
      "action.filters": "筛选",
      "aria.currency": "计价币种",
      "currency.native": "原币种",
      "aria.sort": "排序方式",
      "action.exportCsv": "导出 CSV",
      "action.exportCsvTitle": "将当前筛选结果导出为 UTF-8 CSV 表格",
      "action.backCatalog": "← 返回模型价格与规格库",
      "aria.catalogSection": "模型价格与规格列表",
      "aria.scopeTabs": "数据范围快捷视图",
      "tab.activeOfficial": "在售官方模型",
      "tab.allOfficial": "全部官方含归档",
      "tab.asr": "语音识别 ASR",
      "tab.tts": "语音合成 TTS",
      "tab.channel": "第三方渠道参考价",
      "tab.offpeak": "峰谷分时优惠",
      "tab.perf": "含 AA v3 实测",
      "status.loading": "正在加载公开定价数据…",
      "status.loadingChannels": "正在加载第三方渠道参考报价（channels.json）…",
      "catalog.hint": "按发布时间最新优先 · 点击任意行查看详情与费用试算 · 勾选最多 4 项横向对比",
      "aria.catalogTable": "模型定价与规格明细表",
      "aria.selectCompare": "勾选对比",
      "th.model": "模型与来源",
      "th.input": "输入 / 1M",
      "th.output": "输出 / 1M",
      "th.cache": "缓存读 / 写",
      "th.context": "上下文 / 输出",
      "th.caps": "核心能力",
      "th.perf": "AA v3 速度",
      "th.release": "发布日期",
      "empty.default": "当前筛选条件下暂无匹配模型，可放宽条件或切换至第三方渠道视图。",
      "empty.resetBtn": "重置所有筛选条件",
      "footer.showAll": "显示全部",
      "aria.apiSection": "开放数据接口与 New API 接入",
      "kpi.official": "在售 / 全部官方",
      "kpi.speech": "在售 ASR / TTS",
      "kpi.speechPerf": "语音基准实测",
      "kpi.vendors": "覆盖原厂厂商",
      "kpi.specs": "含规格与能力",
      "kpi.perf": "AA v3 实测性能",
      "kpi.channels": "渠道参考模型",
      "kpi.offpeak": "峰谷分时模型",
      "api.sec1Title": "一、通用开放数据接口（Open Data）",
      "api.sec1Desc": "金额均为十进制字符串并同时提供原币种与 USD 折算价（LLM 按每 1M tokens，ASR/TTS 按原厂真实时长/字符/字节/Token 口径并附小时或百万字符折算价）；未知字段严格省略不填 0；原厂官方价与第三方渠道价分字段或分文件严格隔离。",
      "ep.meta.name": "元数据与 SHA256 校验索引",
      "ep.meta.desc": "构建时间、汇率、{n} 家厂商分片目录及各文件 SHA256 校验和。",
      "tag.recommended": "推荐",
      "ep.active.name": "仅在售官方模型（models-active.json）",
      "ep.active.desc": "共 {n} 个在售原厂模型（含 LLM + ASR + TTS），排除历史旧模型，适合全量生产拉取。",
      "ep.asr.name": "语音识别专用接口（asr-active / asr.json）",
      "ep.asr.desc": "在售 {n} / 全部 {n2} 个官方 ASR，asr.json 另附 {n3} 条渠道价（独立 channels 字段）及延迟/WER 实测。",
      "ep.tts.name": "语音合成专用接口（tts-active / tts.json）",
      "ep.tts.desc": "在售 {n} / 全部 {n2} 个官方 TTS，tts.json 另附 {n3} 条渠道价（独立 channels 字段）及 TTFA/Elo 实测。",
      "ep.llm.name": "纯大模型专用接口（llm-active / llm.json）",
      "ep.llm.desc": "在售 {n} / 全部 {n2} 个纯 LLM 官方条目（已排除 ASR / TTS），免过滤直接消费。",
      "ep.full.name": "全部官方模型总表（models.json）",
      "ep.full.desc": "共 {n} 个原厂官方模型（含 LLM + ASR + TTS、历史归档与 AA/Coval 实测）。",
      "ep.channels.name": "第三方渠道参考价（channels.json）",
      "ep.channels.desc": "共 {n} 条聚合商/渠道报价（OpenRouter、DeepInfra、SiliconFlow、Together 等）。",
      "ep.shard.name": "按原厂分片（vendors/{vendor}.json）",
      "ep.shard.desc": "按需仅拉取单个原厂的轻量 JSON 分片（全部 {n} 家厂商可选，含 ElevenLabs、Deepgram、AssemblyAI 等）。",
      "aria.vendorShard": "选择原厂分片",
      "ep.cal.name": "法定节假日日历（calendars.json）",
      "ep.cal.desc": "用于解析分时定价中的 exclude_holidays 节假日豁免规则。",
      "ep.export.name": "表格与可读文档（CSV / Markdown）",
      "ep.export.desc": "含全部模态价格、规格与语音实测列，适合 Excel 分析或直接投喂 AI Agent / RAG。",
      "btn.open": "打开",
      "btn.download": "下载",
      "btn.copy": "复制",
      "btn.copied": "已复制",
      "aria.codeLang": "拉取示例语言",
      "btn.copyCode": "复制代码",
      "api.sec2Title": "二、New API「获取上游价格 → 选择价格来源」专用接口",
      "api.sec2Desc": "仅导出 LLM 大模型倍率与分时表达式（已自动排除全部 TTS / ASR 语音模型）；语音识别与语音合成数据请从上方 /api/v1/asr*.json 与 /api/v1/tts*.json 拉取。",
      "tag.recV1": "推荐 V1",
      "ep.v1base.name": "纯原厂 v1 计费表达式预设",
      "ep.v1base.desc": "共 {n} 个原厂模型，完整支持峰谷分时与节假日规则。",
      "ep.v1active.name": "仅现行在售原厂模型 v1 预设",
      "ep.v1active.desc": "共 {n} 个在售原厂模型，不含已下架历史条目。",
      "ep.hybrid.name": "混合兼容预设",
      "ep.hybrid.desc": "共 {n} 个模型（常规数字倍率 + 分时表达式混合）。",
      "ep.classic.name": "经典数字倍率预设",
      "ep.classic.desc": "共 {n} 个模型（model_ratio / completion_ratio / cache_ratio）。",
      "ep.std.name": "标准 /api/pricing 端点",
      "ep.std.desc": "共 {n} 个模型（适配 New API 标准 pricing 同步）",
      "drawer.prevTitle": "上一个模型 (↑)",
      "drawer.prevAria": "上一个模型",
      "drawer.nextTitle": "下一个模型 (↓)",
      "drawer.nextAria": "下一个模型",
      "drawer.closeTitle": "关闭 (Esc)",
      "drawer.closeAria": "关闭详情",
      "drawer.copyId": "复制模型 ID",
      "drawer.addCompare": "加入对比",
      "drawer.removeCompare": "移出对比",
      "drawer.viewJson": "查看原始 JSON →",
      "aria.compareTray": "模型对比栏",
      "compare.open": "横向对比",
      "compare.clear": "清空",
      "compare.title": "模型横向对比",
      "compare.sub": "高亮项代表当前对比组中更低价格、更大上下文或更快实测吞吐",
      "aria.closeCompare": "关闭对比弹窗",
      "toast.copyFail": "复制失败，请手动选中复制",
      "toast.copiedUrl": "已复制完整接口 URL",
      "toast.copiedSnippet": "已复制示例代码",
      "toast.emptyCsv": "当前列表为空，无可导出数据",
      "toast.need2Compare": "请至少勾选 2 个模型后再对比",
    },
    en: {
      "doc.title": "PriceMap · Public AI Model Pricing & Specs · Open Data & New API",
      "doc.desc": "Daily auto-synced official AI model pricing, context windows, capabilities, off-peak schedules, and Artificial Analysis v3 benchmarks — with Open Data JSON/CSV and New API upstream feeds.",
      "aria.toggleSidebar": "Toggle filter sidebar",
      "title.toggleSidebar": "Collapse / expand sidebar ( [ )",
      "brand.sub": "Public Model Pricing & Specs",
      "search.placeholder": "Search model ID, vendor, channel, or capability…",
      "search.aria": "Search models",
      "search.clear": "Clear search",
      "fx.title": "Synced daily; switch currency below to convert using this FX rate",
      "github.aria": "View source repository on GitHub",
      "github.title": "GitHub Repository (yardbirds0/new-api-pricemap)",
      "lang.aria": "Switch language (Current: English)",
      "lang.title": "Switch Language: English / 简体中文",
      "lang.menuAria": "Select language",
      "aria.sidebar": "Navigation and filter sidebar",
      "sb.mobileHead": "Navigation & Filters",
      "aria.closeSidebar": "Close sidebar",
      "sb.views": "Views",
      "aria.mainNav": "Primary navigation",
      "nav.catalog": "Model Pricing & Specs (LLM)",
      "nav.asr": "Speech-to-Text (ASR)",
      "nav.tts": "Text-to-Speech (TTS)",
      "nav.api": "Open Data & New API",
      "sb.basis": "Pricing Basis",
      "sb.resetAll": "Reset all",
      "basis.official": "Official",
      "basis.channel": "Channels",
      "sb.includeLegacy": "Include legacy models",
      "sb.capabilities": "Capabilities",
      "cap.reasoning": "Reasoning",
      "cap.vision": "Vision",
      "cap.tools": "Tool Use",
      "cap.structured": "Structured",
      "cap.cache": "Prompt Cache",
      "cap.offpeak": "Off-Peak",
      "cap.perf": "AA v3 Bench",
      "cap.streaming": "Real-Time Streaming",
      "cap.offline": "Batch / Offline",
      "cap.progressive": "Streaming Audio",
      "cap.speech_lat": "Has Latency / Speed",
      "cap.speech_wer": "Has WER Score",
      "cap.speech_elo": "Has Elo Score",
      "cap.speech_bench": "Has Speech Bench",
      "cap.bill_duration": "Duration-Billed",
      "cap.bill_chars": "Char-Billed",
      "cap.bill_bytes": "Byte-Billed",
      "cap.bill_token": "Token-Billed",
      "cap.open_weights": "Open Weights / Local",
      "sb.minContext": "Min Context Window",
      "ctx.any": "Any",
      "sb.columns": "Visible Columns",
      "col.cache": "Cache Read / Write",
      "col.context": "Context / Max Out",
      "col.caps": "Capabilities",
      "col.perf": "AA v3 Speed",
      "col.release": "Release Date Column",
      "sb.vendorsOfficial": "Official Vendors",
      "sb.vendorsChannel": "Channel Providers",
      "sb.clearSelected": "Clear",
      "sb.vendorSearchPlaceholder": "Filter vendors or channels…",
      "aria.vendorList": "Filter by vendor or channel",
      "sb.noVendorMatch": "No matching sources",
      "sheet.catalogTitle": "Public Model Pricing & Specs (LLM)",
      "sheet.asrTitle": "Speech-to-Text Pricing & Latency (ASR)",
      "sheet.ttsTitle": "Text-to-Speech Pricing & Latency (TTS)",
      "sheet.apiTitle": "Open Data Feeds & New API Upstream",
      "btn.switchToApi": "API & New API",
      "btn.switchToCatalog": "Model Catalog",
      "action.filters": "Filters",
      "aria.currency": "Display currency",
      "currency.native": "Native",
      "aria.sort": "Sort order",
      "action.exportCsv": "Export CSV",
      "action.exportCsvTitle": "Export current filtered list as UTF-8 CSV",
      "action.backCatalog": "← Back to Model Catalog",
      "aria.catalogSection": "Model pricing and specs list",
      "aria.scopeTabs": "Quick dataset scope tabs",
      "tab.activeOfficial": "Active Official",
      "tab.allOfficial": "All Official",
      "tab.asr": "ASR (Speech-to-Text)",
      "tab.tts": "TTS (Text-to-Speech)",
      "tab.channel": "Channel Quotes",
      "tab.offpeak": "Off-Peak Pricing",
      "tab.perf": "AA v3 Bench",
      "status.loading": "Loading public pricing catalog…",
      "status.loadingChannels": "Loading third-party channel quotes (channels.json)…",
      "catalog.hint": "Newest first · Click any row for details & cost calculator · Check up to 4 to compare",
      "aria.catalogTable": "Model pricing and specifications table",
      "aria.selectCompare": "Select to compare",
      "th.model": "Model & Source",
      "th.input": "Input / 1M",
      "th.output": "Output / 1M",
      "th.cache": "Cache R / W",
      "th.context": "Context / Out",
      "th.caps": "Capabilities",
      "th.perf": "AA v3 Speed",
      "th.release": "Released",
      "empty.default": "No matching models found. Try broadening filters or switching to Channel Quotes.",
      "empty.resetBtn": "Reset all filters",
      "footer.showAll": "Show all",
      "aria.apiSection": "Open Data APIs and New API integration",
      "kpi.official": "Active / Official",
      "kpi.speech": "Active ASR / TTS",
      "kpi.speechPerf": "Speech Benchmarks",
      "kpi.vendors": "Official Vendors",
      "kpi.specs": "With Specs",
      "kpi.perf": "AA v3 Bench",
      "kpi.channels": "Channel Quotes",
      "kpi.offpeak": "Off-Peak Models",
      "api.sec1Title": "1. Open Data Endpoints",
      "api.sec1Desc": "All prices are decimal strings in both native currency and USD (per 1M tokens for LLMs; native duration/char/byte/token units plus normalized per-hour or per-1M-char rates for ASR/TTS); unknown fields are omitted (never zero); official and third-party channel quotes are strictly isolated.",
      "ep.meta.name": "Metadata & SHA256 Index",
      "ep.meta.desc": "Build timestamp, FX rate, {n} vendor shards directory, and SHA256 checksums.",
      "tag.recommended": "POPULAR",
      "ep.active.name": "Active Official Models (models-active.json)",
      "ep.active.desc": "{n} active official models (LLM + ASR + TTS), excluding legacy entries — ideal for full production sync.",
      "ep.asr.name": "Speech-to-Text ASR (asr-active / asr.json)",
      "ep.asr.desc": "{n} active / {n2} total official ASR models; asr.json also includes {n3} isolated channel quotes & latency/WER benchmarks.",
      "ep.tts.name": "Text-to-Speech TTS (tts-active / tts.json)",
      "ep.tts.desc": "{n} active / {n2} total official TTS models; tts.json also includes {n3} isolated channel quotes & TTFA/Elo benchmarks.",
      "ep.llm.name": "LLM-Only Feed (llm-active / llm.json)",
      "ep.llm.desc": "{n} active / {n2} total pure LLM official models (excludes ASR & TTS) for zero-filtering consumption.",
      "ep.full.name": "Full Official Catalog (models.json)",
      "ep.full.desc": "{n} official models (LLM + ASR + TTS) including legacy archives, off-peak rules, and AA/Coval benchmarks.",
      "ep.channels.name": "Channel Reference Quotes (channels.json)",
      "ep.channels.desc": "{n} aggregator/channel quotes (OpenRouter, DeepInfra, SiliconFlow, Together, etc.).",
      "ep.shard.name": "Per-Vendor Shards (vendors/{vendor}.json)",
      "ep.shard.desc": "Lightweight JSON shard for any single vendor ({n} official vendors incl. ElevenLabs, Deepgram, AssemblyAI).",
      "aria.vendorShard": "Select vendor shard",
      "ep.cal.name": "Holiday Calendars (calendars.json)",
      "ep.cal.desc": "Public holiday dates used to evaluate exclude_holidays off-peak pricing rules.",
      "ep.export.name": "Spreadsheets & Docs (CSV / Markdown)",
      "ep.export.desc": "Includes all modalities, specs, and speech benchmarks — ready for Excel or AI Agents / RAG.",
      "btn.open": "Open",
      "btn.download": "Download",
      "btn.copy": "Copy",
      "btn.copied": "Copied",
      "aria.codeLang": "Code snippet language",
      "btn.copyCode": "Copy Code",
      "api.sec2Title": "2. New API Upstream Pricing Endpoints",
      "api.sec2Desc": "Exports LLM ratios and off-peak expressions only (all TTS / ASR speech models are strictly excluded); consume speech pricing & benchmarks via /api/v1/asr*.json and /api/v1/tts*.json above.",
      "tag.recV1": "RECOMMENDED",
      "ep.v1base.name": "Official v1 Billing Expressions",
      "ep.v1base.desc": "{n} official models with full off-peak schedule and holiday rule expressions.",
      "ep.v1active.name": "Active-Only Official v1 Preset",
      "ep.v1active.desc": "{n} active official models, excluding retired legacy entries.",
      "ep.hybrid.name": "Hybrid Compatibility Preset",
      "ep.hybrid.desc": "{n} models combining classic numeric ratios with off-peak expressions.",
      "ep.classic.name": "Classic Numeric Ratios Preset",
      "ep.classic.desc": "{n} models (model_ratio / completion_ratio / cache_ratio).",
      "ep.std.name": "Standard /api/pricing Endpoint",
      "ep.std.desc": "{n} models (compatible with standard New API pricing sync)",
      "drawer.prevTitle": "Previous model (↑)",
      "drawer.prevAria": "Previous model",
      "drawer.nextTitle": "Next model (↓)",
      "drawer.nextAria": "Next model",
      "drawer.closeTitle": "Close (Esc)",
      "drawer.closeAria": "Close details",
      "drawer.copyId": "Copy Model ID",
      "drawer.addCompare": "Compare",
      "drawer.removeCompare": "Remove",
      "drawer.viewJson": "View Raw JSON →",
      "aria.compareTray": "Model comparison tray",
      "compare.open": "Compare",
      "compare.clear": "Clear",
      "compare.title": "Model Comparison",
      "compare.sub": "Highlighted cells mark the lowest price, largest context, or fastest measured speed",
      "aria.closeCompare": "Close comparison dialog",
      "toast.copyFail": "Copy failed — please select and copy manually",
      "toast.copiedUrl": "Copied full endpoint URL",
      "toast.copiedSnippet": "Copied code snippet",
      "toast.emptyCsv": "No rows to export with current filters",
      "toast.need2Compare": "Select at least 2 models to compare",
    },
  };

  const SORT_OPTIONS_BY_VIEW = {
    catalog: {
      zh: [
        { value: "release_desc", label: "发布时间：最新优先" },
        { value: "input_asc", label: "输入价格：从低到高" },
        { value: "input_desc", label: "输入价格：从高到低" },
        { value: "output_asc", label: "输出价格：从低到高" },
        { value: "output_desc", label: "输出价格：从高到低" },
        { value: "ctx_desc", label: "上下文窗口：从大到小" },
        { value: "tps_desc", label: "AA v3 速度：最快优先" },
        { value: "id_asc", label: "模型 ID：A → Z" },
      ],
      en: [
        { value: "release_desc", label: "Release Date: Newest" },
        { value: "input_asc", label: "Input Price: Low → High" },
        { value: "input_desc", label: "Input Price: High → Low" },
        { value: "output_asc", label: "Output Price: Low → High" },
        { value: "output_desc", label: "Output Price: High → Low" },
        { value: "ctx_desc", label: "Context: Largest First" },
        { value: "tps_desc", label: "AA v3 Speed: Fastest" },
        { value: "id_asc", label: "Model ID: A → Z" },
      ],
    },
    asr: {
      zh: [
        { value: "release_desc", label: "发布时间：最新优先" },
        { value: "input_asc", label: "折合小时价：从低到高" },
        { value: "input_desc", label: "折合小时价：从高到低" },
        { value: "ttfp_asc", label: "流式首字延迟：最低优先" },
        { value: "sf_desc", label: "离线处理倍速：最快优先" },
        { value: "wer_asc", label: "词错误率 WER：最低优先" },
        { value: "id_asc", label: "模型 ID：A → Z" },
      ],
      en: [
        { value: "release_desc", label: "Release Date: Newest" },
        { value: "input_asc", label: "Hourly Equiv: Low → High" },
        { value: "input_desc", label: "Hourly Equiv: High → Low" },
        { value: "ttfp_asc", label: "Streaming Latency: Lowest" },
        { value: "sf_desc", label: "Batch Speed Factor: Fastest" },
        { value: "wer_asc", label: "WER Accuracy: Lowest" },
        { value: "id_asc", label: "Model ID: A → Z" },
      ],
    },
    tts: {
      zh: [
        { value: "release_desc", label: "发布时间：最新优先" },
        { value: "input_asc", label: "折合百万字价：从低到高" },
        { value: "input_desc", label: "折合百万字价：从高到低" },
        { value: "ttfa_asc", label: "TTFA 首字延迟：最低优先" },
        { value: "elo_desc", label: "音质 Elo 评分：最高优先" },
        { value: "cps_desc", label: "生成速度 (char/s)：最快" },
        { value: "id_asc", label: "模型 ID：A → Z" },
      ],
      en: [
        { value: "release_desc", label: "Release Date: Newest" },
        { value: "input_asc", label: "Per 1M Chars: Low → High" },
        { value: "input_desc", label: "Per 1M Chars: High → Low" },
        { value: "ttfa_asc", label: "TTFA Latency: Lowest" },
        { value: "elo_desc", label: "Speech Arena Elo: Highest" },
        { value: "cps_desc", label: "Generation Speed: Fastest" },
        { value: "id_asc", label: "Model ID: A → Z" },
      ],
    },
  };

  const CAP_KEYS_BY_VIEW = {
    catalog: ["reasoning", "vision", "tools", "structured", "cache", "offpeak", "perf", "open_weights"],
    asr: ["streaming", "offline", "speech_lat", "speech_wer", "bill_duration", "bill_token", "open_weights"],
    tts: ["progressive", "speech_lat", "speech_elo", "bill_chars", "bill_bytes", "bill_token", "open_weights"],
  };

  const ROW_CAP_LABELS = {
    zh: { reasoning: "推理", vision: "视觉", audio: "音频", tools: "工具", structured: "结构化", doc: "文档" },
    en: { reasoning: "Reason", vision: "Vision", audio: "Audio", tools: "Tools", structured: "JSON", doc: "Docs" },
  };

  const MODALITY_LABELS = {
    zh: { text: "文本", image: "图像", audio: "音频", video: "视频", doc: "文档" },
    en: { text: "Text", image: "Image", audio: "Audio", video: "Video", doc: "Doc" },
  };

  const EFFORT_RAW_NAMES = {
    default: "default",
    non_reasoning: "non-reasoning",
    minimal: "minimal",
    low: "low",
    medium: "medium",
    adaptive: "adaptive",
    reasoning: "reasoning",
    high: "high",
    xhigh: "xhigh",
    max: "max",
    persistent: "persistent",
  };

  function formatEffortLabel(key, fallback) {
    const k = String(key || "").trim().toLowerCase();
    if (k && EFFORT_RAW_NAMES[k]) return EFFORT_RAW_NAMES[k];
    const fb = String(fallback || k || "").trim().toLowerCase();
    return fb.replace(/_/g, "-");
  }

  function effortToneClass(key) {
    switch (String(key || "").trim().toLowerCase()) {
      case "non_reasoning":
      case "minimal":
      case "low":
        return "is-light";
      case "medium":
      case "adaptive":
      case "default":
        return "is-mid";
      case "high":
      case "xhigh":
      case "max":
      case "persistent":
      case "reasoning":
        return "is-heavy";
      default:
        return "is-mid";
    }
  }

  function pickLowestTtftPerf(perf) {
    if (!perf || typeof perf !== "object") {
      return {
        tps: null,
        ttft: null,
        ttfat: null,
        e2e: null,
        effort: "",
        effortLabel: "",
        aaSlug: "",
        efforts: [],
        headlineIndex: -1,
      };
    }
    const rawEfforts = Array.isArray(perf.efforts) ? perf.efforts : [];
    const efforts = rawEfforts
      .filter((e) => e && typeof e === "object" && (
        (typeof e.output_tps === "number" && e.output_tps > 0) ||
        (typeof e.first_token_seconds === "number" && e.first_token_seconds > 0)
      ))
      .map((e) => ({
        effort: String(e.effort || "").trim().toLowerCase(),
        label: String(e.label || "").trim(),
        slug: String(e.slug || "").trim(),
        output_tps: typeof e.output_tps === "number" && e.output_tps > 0 ? e.output_tps : null,
        first_token_seconds: typeof e.first_token_seconds === "number" && e.first_token_seconds > 0 ? e.first_token_seconds : null,
        first_answer_token_seconds: typeof e.first_answer_token_seconds === "number" && e.first_answer_token_seconds > 0 ? e.first_answer_token_seconds : null,
        median_e2e_seconds: typeof e.median_e2e_seconds === "number" && e.median_e2e_seconds > 0 ? e.median_e2e_seconds : null,
      }));

    if (efforts.length >= 2) {
      let bestIdx = 0;
      for (let i = 1; i < efforts.length; i++) {
        const cur = efforts[i];
        const best = efforts[bestIdx];
        const curT = cur.first_token_seconds;
        const bestT = best.first_token_seconds;
        if (curT !== null && (bestT === null || curT < bestT)) {
          bestIdx = i;
        } else if (curT === bestT && (cur.output_tps || 0) > (best.output_tps || 0)) {
          bestIdx = i;
        }
      }
      const best = efforts[bestIdx];
      return {
        tps: best.output_tps,
        ttft: best.first_token_seconds,
        ttfat: best.first_answer_token_seconds,
        e2e: best.median_e2e_seconds,
        effort: best.effort,
        effortLabel: best.label,
        aaSlug: best.slug,
        efforts,
        headlineIndex: bestIdx,
      };
    }

    const tps = typeof perf.output_tps === "number" && perf.output_tps > 0 ? perf.output_tps : null;
    const ttft = typeof perf.first_token_seconds === "number" && perf.first_token_seconds > 0 ? perf.first_token_seconds : null;
    const ttfat = typeof perf.first_answer_token_seconds === "number" && perf.first_answer_token_seconds > 0 ? perf.first_answer_token_seconds : null;
    const e2e = typeof perf.median_e2e_seconds === "number" && perf.median_e2e_seconds > 0 ? perf.median_e2e_seconds : null;
    return {
      tps,
      ttft,
      ttfat,
      e2e,
      effort: String(perf.effort || "").trim().toLowerCase(),
      effortLabel: String(perf.effort_label || "").trim(),
      aaSlug: String(perf.aa_slug || "").trim(),
      efforts,
      headlineIndex: -1,
    };
  }

  function formatSecondsCompact(sec) {
    if (sec === null || !Number.isFinite(sec)) return "";
    return `${trimDecimal(sec.toFixed(2))}s`;
  }

  // Self-hosted official MIT vendor brand SVG icons in ./site/icons/{slug}.svg
  const VENDOR_ICON_MAP = {
    "openai": "openai",
    "anthropic": "anthropic",
    "google": "google-gemini",
    "google-gemini": "google-gemini",
    "deepseek": "deepseek",
    "xai": "xai",
    "alibaba-qwen": "alibaba-qwen",
    "qwen": "alibaba-qwen",
    "zhipu": "zhipu",
    "zhipu-glm": "zhipu",
    "moonshot": "moonshot-kimi",
    "moonshot-kimi": "moonshot-kimi",
    "minimax": "minimax-cn",
    "minimax-cn": "minimax-cn",
    "bytedance-ark": "bytedance-ark",
    "volcengine": "bytedance-ark",
    "mistral": "mistral",
    "meta": "meta",
    "amazon-nova": "amazon-nova",
    "amazon-bedrock": "amazon-nova",
    "tencent-hunyuan": "tencent-hunyuan",
    "stepfun": "stepfun",
    "baidu-qianfan": "baidu-qianfan",
    "cohere": "cohere",
    "perplexity": "perplexity",
    "inception": "inception",
    "upstage": "upstage",
    "xiaomi-mimo": "xiaomi-mimo",
    "meituan-longcat": "meituan-longcat",
    "ant-ling": "ant-ling",
    "baichuan": "baichuan",
    "iflytek-spark": "iflytek-spark",
    "voyage": "voyage-ai",
    "voyage-ai": "voyage-ai",
    "ai21": "ai21",
    "arcee": "arcee",
    "openrouter": "openrouter",
    "deepinfra": "deepinfra",
    "novita": "novita",
    "siliconflow": "siliconflow",
    "together-ai": "together-ai",
    "nebius-token-factory": "nebius-token-factory",
    "fireworks-ai": "fireworks-ai",
    "sambanova": "sambanova",
    "nvidia": "nvidia",
    "microsoft": "microsoft",
    "internlm": "internlm",
    "baai": "baai",
    "nousresearch": "nousresearch",
    "sakana": "sakana",
    "liquid": "liquid",
    "elevenlabs": "elevenlabs",
    "deepgram": "deepgram",
    "assemblyai": "assemblyai",
    "fish-audio": "fish-audio",
    "groq": "groq",
    "yi": "yi",
    "reflection": "reflection",
    "telegram": "telegram",
    "cartesia": "cartesia",
    "speechmatics": "speechmatics",
    "gladia": "gladia",
    "inworld": "inworld",
    "soniox": "soniox",
    "rime": "rime",
    "gradium": "gradium",
    "smallest": "smallest",
    "revai": "revai",
    "boson": "boson",
    "sarvam": "sarvam",
    "mixedbread": "mixedbread",
    "cerebras": "cerebras",
    "cloudflare": "cloudflare-workers-ai",
    "cloudflare-workers-ai": "cloudflare-workers-ai",
    "parasail": "parasail",
    "writer": "writer",
    "thinkingmachines": "thinkingmachines",
    "ibm": "ibm",
    "ibm-granite": "ibm",
    "huggingface": "huggingface",
    "huggingfaceh4": "huggingface",
    "apple": "apple",
    "allenai": "allenai",
    "tii": "tii",
    "reka": "reka",
    "rekaai": "reka",
    "suno": "suno",
    "openbmb": "openbmb",
    "openmoss": "openmoss",
    "fnlp": "openmoss",
    "hexgrad": "hexgrad",
    "resemble": "resemble",
    "nari-labs": "nari-labs",
    "sesame": "sesame",
    "coqui": "coqui",
    "ai-sage": "ai-sage",
    "kyutai": "kyutai",
    "ai4bharat": "ai4bharat",
    "bigcode": "bigcode",
    "breezeblue": "breezeblue",
    "cactus-compute": "cactus-compute",
    "canopylabs": "canopylabs",
    "distil-whisper": "distil-whisper",
    "edge0": "edge0",
    "espnet": "espnet",
    "f5-tts": "f5-tts",
    "fermion": "fermion",
    "hkustaudio": "hkustaudio",
    "indexteam": "indexteam",
    "jonatasgrosman": "jonatasgrosman",
    "k2-fsa": "k2-fsa",
    "kingnish": "kingnish",
    "loyalai": "loyalai",
    "maya-research": "maya-research",
    "metavoiceio": "metavoiceio",
    "moondream": "moondream",
    "naklecha": "naklecha",
    "nanbeige": "nanbeige",
    "netease-youdao": "netease-youdao",
    "neuphonic": "neuphonic",
    "sparkaudio": "sparkaudio",
    "strata-engine": "strata-engine",
    "supertone": "supertone",
    "systran": "systran",
    "tinyllama": "tinyllama",
    "usefulsensors": "usefulsensors",
    "zyphra": "zyphra",
    "aion-labs": "aion-labs",
    "anthracite-org": "anthracite-org",
    "cognitivecomputations": "cognitivecomputations",
    "daily-co": "daily-co",
    "gryphe": "gryphe",
    "inference-net": "inference-net",
    "morph": "morph",
    "motif-technologies": "motif-technologies",
    "myshell-ai": "myshell-ai",
    "nex-agi": "nex-agi",
    "perceptron": "perceptron",
    "pfnet": "pfnet",
    "prime-intellect": "prime-intellect",
    "prism-ml": "prism-ml",
    "radixark": "radixark",
    "relace": "relace",
    "sao10k": "sao10k",
    "thedrummer": "thedrummer",
    "undi95": "undi95",
    "unisound": "unisound",
  };

  // Fallback monogram + restrained architectural tone index (0..4) for long-tail vendors
  const VENDOR_BADGES = {
    "openai": ["OA", 2],
    "anthropic": ["CL", 4],
    "google-gemini": ["GE", 0],
    "deepseek": ["DS", 0],
    "alibaba-qwen": ["QW", 3],
    "zhipu": ["GL", 0],
    "zhipu-glm": ["GL", 0],
    "minimax": ["MM", 4],
    "minimax-cn": ["MM", 4],
    "moonshot": ["KM", 2],
    "moonshot-kimi": ["KM", 2],
    "xai": ["xA", 2],
    "bytedance-ark": ["DB", 1],
    "volcengine": ["DB", 1],
    "baidu-qianfan": ["BD", 0],
    "tencent-hunyuan": ["TX", 0],
    "mistral": ["MS", 4],
    "cohere": ["CO", 1],
    "amazon-bedrock": ["AW", 4],
    "voyage": ["VY", 1],
    "stepfun": ["SF", 3],
    "yi": ["YI", 2],
    "baichuan": ["BC", 4],
    "iflytek-spark": ["XF", 0],
    "openrouter": ["OR", 3],
    "siliconflow": ["SF", 3],
    "deepinfra": ["DI", 0],
    "together-ai": ["TG", 1],
    "fireworks-ai": ["FW", 4],
    "novita": ["NV", 3],
    "nebius-token-factory": ["NB", 2],
    "sambanova": ["SN", 4],
    "arcee": ["AC", 1],
    "thinkingmachines": ["TM", 2],
    "sakana": ["SK", 4],
    "liquid": ["LQ", 1],
    "elevenlabs": ["EL", 2],
    "deepgram": ["DG", 0],
    "assemblyai": ["AA", 0],
    "fish-audio": ["FA", 3],
    "groq": ["GQ", 4],
    "cartesia": ["CT", 1],
    "microsoft": ["MS", 0],
    "speechmatics": ["SM", 2],
    "gladia": ["GL", 3],
    "inworld": ["IW", 1],
    "soniox": ["SX", 0],
    "rime": ["RM", 4],
    "gradium": ["GR", 2],
    "smallest": ["SL", 3],
    "revai": ["RV", 0],
    "boson": ["BS", 1],
    "sarvam": ["SV", 4],
    "mixedbread": ["MB", 2],
    "cerebras": ["CB", 4],
    "parasail": ["PS", 0],
    "cloudflare-workers-ai": ["CF", 4],
    "telegram": ["TG", 0],
    "hexgrad": ["KK", 3],
    "resemble": ["RS", 1],
    "nari-labs": ["NL", 2],
    "sesame": ["SS", 3],
    "coqui": ["CQ", 4],
    "usefulsensors": ["MS", 1],
    "ai-sage": ["GA", 0],
    "espnet": ["ES", 2],
    "kyutai": ["KT", 3],
    "f5-tts": ["F5", 1],
    "zyphra": ["ZP", 4],
    "openbmb": ["OB", 0],
    "k2-fsa": ["K2", 2],
    "supertone": ["ST", 3],
    "neuphonic": ["NP", 1],
    "maya-research": ["MY", 4],
    "ai4bharat": ["A4", 2],
    "suno": ["SN", 3],
    "sparkaudio": ["SP", 1],
    "openmoss": ["OM", 0],
    "edge0": ["E0", 2],
    "allenai": ["AI", 1],
    "huggingface": ["HF", 4],
    "apple": ["AP", 2],
    "fermion": ["FM", 3],
    "moondream": ["MD", 0],
  };

  const state = {
    lang: "zh",
    view: "catalog",
    meta: null,
    fxRate: 7.0,
    vendorMap: {},
    officialModels: [],
    channelModels: null,
    channelLoading: false,
    channelError: null,
    officialError: null,

    // Filters
    basis: "official",
    includeLegacy: false,
    search: "",
    caps: new Set(),
    minContext: 0,
    selectedVendors: new Set(),
    vendorSearch: "",

    // Presentation (default sort: newest release date first!)
    currency: "native",
    sort: "release_desc",
    columns: {
      cache: true,
      context: true,
      caps: true,
      perf: true,
      release: false,
    },
    limit: PAGE_SIZE,

    // Interactive overlays
    filtered: [],
    activeDrawerKey: null,
    compareMap: new Map(),
    codeLang: "curl",
    selectedVendorShard: "api/v1/vendors/openai.json",
    vendorShardOptions: [{ value: "api/v1/vendors/openai.json", label: "OpenAI" }],
    sidebarCollapsed: false,
    mobileDrawerOpen: false,
    compareModalOpen: false,
  };

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

  const els = {
    workspace: $("#workspace"),
    sidebar: $("#sidebar"),
    sidebarFilters: $("#sidebar-filters"),
    sheetInner: $("#sheet-inner"),
    backdrop: $("#backdrop"),

    btnSidebarToggle: $("#btn-sidebar-toggle"),
    btnMobileClose: $("#btn-mobile-close"),
    btnReopenFilters: $("#btn-reopen-filters"),
    reopenFilterBadge: $("#reopen-filter-badge"),
    btnViewSwitch: $("#btn-view-switch"),
    btnViewSwitchLabel: $("#btn-view-switch-label"),
    iconSwitchApi: $("#icon-switch-api"),
    iconSwitchCatalog: $("#icon-switch-catalog"),
    btnBackCatalog: $("#btn-back-catalog"),
    brandHome: $("#brand-home"),
    langCselect: $("#lang-cselect"),
    langTrigger: $("#lang-trigger"),
    langFlagWrap: $("#lang-flag-wrap"),
    langMenu: $("#lang-menu"),
    fxStampText: $("#fx-stamp-text"),
    sheetTitle: $("#sheet-title"),
    catalogHeadActions: $("#catalog-head-actions"),
    apiHeadActions: $("#api-head-actions"),
    apiSub: $("#api-sub"),
    guideStep1: $("#guide-step-1"),
    guideStep2: $("#guide-step-2"),
    guideStep3: $("#guide-step-3"),

    navCatalog: $("#nav-catalog"),
    navAsr: $("#nav-asr"),
    navTts: $("#nav-tts"),
    navApi: $("#nav-api"),
    navCatalogCount: $("#nav-catalog-count"),
    navAsrCount: $("#nav-asr-count"),
    navTtsCount: $("#nav-tts-count"),

    globalSearch: $("#global-search"),
    mobileSearch: $("#mobile-search"),
    searchKbd: $("#search-kbd"),
    searchClear: $("#search-clear"),

    viewCatalog: $("#view-catalog"),
    viewApi: $("#view-api"),
    catalogSub: $("#catalog-sub"),

    segBasis: $("#seg-basis"),
    segCurrency: $("#seg-currency"),
    btnResetFilters: $("#btn-reset-filters"),
    chkIncludeLegacy: $("#chk-include-legacy"),
    legacyToggleRow: $("#legacy-toggle-row"),
    cntLegacy: $("#cnt-legacy"),
    capChips: $("#cap-chips"),
    sbMinContext: $("#sb-min-context"),
    ctxPills: $("#ctx-pills"),
    sbColToggles: $("#sb-col-toggles"),
    colToggles: $("#col-toggles"),
    vendorSectionTitle: $("#vendor-section-title"),
    btnVendorsClear: $("#btn-vendors-clear"),
    vendorSearch: $("#vendor-search"),
    vendorList: $("#vendor-list"),

    scopeTabs: $("#scope-tabs"),
    utabsInk: $("#utabs-ink"),
    sortCselect: $("#sort-cselect"),
    sortTrigger: $("#sort-trigger"),
    sortTriggerText: $("#sort-trigger-text"),
    sortMenu: $("#sort-menu"),
    btnExportCsv: $("#btn-export-csv"),
    resultSummary: $("#result-summary"),
    activeChips: $("#active-chips"),
    catalogTable: $("#catalog-table"),
    catalogThead: $("#catalog-thead"),
    catalogTbody: $("#catalog-tbody"),
    emptyState: $("#empty-state"),
    emptyMsg: $("#empty-msg"),
    btnEmptyReset: $("#btn-empty-reset"),
    listFooter: $("#list-footer"),
    footerCount: $("#footer-count"),
    btnLoadMore: $("#btn-load-more"),
    btnShowAll: $("#btn-show-all"),

    drawer: $("#detail-drawer"),
    drawerIcon: $("#drawer-icon"),
    drawerTitle: $("#drawer-title"),
    drawerSub: $("#drawer-sub"),
    drawerBody: $("#drawer-body"),
    drawerPrev: $("#drawer-prev"),
    drawerNext: $("#drawer-next"),
    drawerClose: $("#drawer-close"),
    drawerCopyId: $("#drawer-copy-id"),
    drawerCompareToggle: $("#drawer-compare-toggle"),
    drawerJsonLink: $("#drawer-json-link"),

    compareTray: $("#compare-tray"),
    compareTrayInfo: $("#compare-tray-info"),
    btnOpenCompare: $("#btn-open-compare"),
    btnClearCompare: $("#btn-clear-compare"),
    compareModal: $("#compare-modal"),
    compareModalBody: $("#compare-modal-body"),
    compareModalClose: $("#compare-modal-close"),

    vendorCselect: $("#vendor-cselect"),
    vendorTrigger: $("#vendor-trigger"),
    vendorTriggerText: $("#vendor-trigger-text"),
    vendorMenu: $("#vendor-menu"),
    apiVendorUrl: $("#api-vendor-url"),
    apiVendorOpen: $("#api-vendor-open"),
    codeTabs: $("#code-tabs"),
    codeSnippet: $("#code-snippet"),
    btnCopySnippet: $("#btn-copy-snippet"),
    baseOrigin: $("#base-origin"),
    baseOrigin2: $("#base-origin-2"),

    toast: $("#toast"),
  };

  let toastTimer = null;

  /* ---------- i18n Helpers ---------- */

  function isEn() {
    return state.lang === "en";
  }

  function t(key) {
    const dict = I18N[state.lang] || I18N.zh;
    return dict[key] !== undefined ? dict[key] : (I18N.zh[key] || key);
  }

  function isCatalogView() {
    return state.view === "catalog" || state.view === "asr" || state.view === "tts";
  }

  function isSpeechView() {
    return state.view === "asr" || state.view === "tts";
  }

  function getSortOptions() {
    const bucket = SORT_OPTIONS_BY_VIEW[state.view] || SORT_OPTIONS_BY_VIEW.catalog;
    return bucket[state.lang] || bucket.zh;
  }

  function getViewCapKeys() {
    return CAP_KEYS_BY_VIEW[state.view] || CAP_KEYS_BY_VIEW.catalog;
  }

  function formatMsCompact(ms) {
    if (ms === null || ms === undefined || !Number.isFinite(ms)) return "";
    if (ms >= 1000) return `${trimDecimal((ms / 1000).toFixed(2))}s`;
    return `${Math.round(ms)}ms`;
  }

  function renderBenchSourcePill(src) {
    if (!src) return "";
    if (src === "coval") {
      return `<span class="bench-src-pill coval" title="${isEn() ? "Measured continuously by Coval voice benchmark" : "来源：Coval 真实网络语音延迟探针"}">Coval</span>`;
    }
    if (src === "cekura") {
      return `<span class="bench-src-pill cekura" title="${isEn() ? "Measured by Cekura Voice Agent Benchmarks" : "来源：Cekura 语音 Agent 基准测试"}">Cekura</span>`;
    }
    if (src === "hf-open-asr") {
      return `<span class="bench-src-pill hf" title="${isEn() ? "Hugging Face Open ASR Leaderboard (standardized multi-dataset WER)" : "来源：Hugging Face Open ASR 多数据集标准 WER 榜"}">HF ASR</span>`;
    }
    if (src === "tts-arena-v2") {
      return `<span class="bench-src-pill arena" title="${isEn() ? "Hugging Face TTS Arena V2 blind human-preference Elo (separate scale from AA)" : "来源：Hugging Face TTS Arena V2 盲测 Elo（独立分制，勿与 AA Elo 直接混比）"}">TTS Arena</span>`;
    }
    if (src === "artificial-analysis-providers") {
      return `<span class="bench-src-pill aa" title="${isEn() ? "Artificial Analysis per-provider host benchmark" : "来源：Artificial Analysis 按推理商 Host 实测"}">AA Host</span>`;
    }
    if (src === "openrouter") {
      return `<span class="bench-src-pill or" title="${isEn() ? "OpenRouter live 30-minute rolling endpoint telemetry (P50)" : "来源：OpenRouter 线上 30 分钟实时路由遥测 (P50)"}">OR</span>`;
    }
    return `<span class="bench-src-pill aa" title="${isEn() ? "Measured by Artificial Analysis Benchmark" : "来源：Artificial Analysis 独立实测榜"}">AA</span>`;
  }

  function getSourceDisplayName(sourceKey, basis) {
    if (basis === "channel") {
      return isEn()
        ? (CHANNEL_NAMES_EN[sourceKey] || CHANNEL_NAMES[sourceKey] || sourceKey)
        : (CHANNEL_NAMES[sourceKey] || sourceKey);
    }
    if (isEn() && VENDOR_NAMES_EN[sourceKey]) return VENDOR_NAMES_EN[sourceKey];
    return (state.vendorMap[sourceKey] && state.vendorMap[sourceKey].name) || sourceKey;
  }

  function formatModalityList(keys) {
    const map = MODALITY_LABELS[state.lang] || MODALITY_LABELS.zh;
    return keys.map((k) => map[k] || k);
  }

  function formatRowCap(key) {
    const map = ROW_CAP_LABELS[state.lang] || ROW_CAP_LABELS.zh;
    return map[key] || key;
  }

  function resolveInitialLang() {
    try {
      const params = new URLSearchParams(window.location.search);
      const q = (params.get("lang") || "").toLowerCase();
      if (q === "en" || q === "zh") return q;
    } catch { /* ignore */ }
    try {
      const saved = localStorage.getItem(LANG_STORAGE_KEY);
      if (saved === "en" || saved === "zh") return saved;
    } catch { /* ignore */ }
    return "zh";
  }

  function renderLangSwitcher(animate = false) {
    const meta = LANG_META[state.lang] || LANG_META.zh;
    if (els.langFlagWrap) {
      els.langFlagWrap.innerHTML = meta.svg;
      if (animate) {
        els.langFlagWrap.classList.remove("pop");
        void els.langFlagWrap.offsetWidth;
        els.langFlagWrap.classList.add("pop");
      }
    }
    if (els.langTrigger) {
      els.langTrigger.setAttribute("aria-label", t("lang.aria"));
      els.langTrigger.setAttribute("title", t("lang.title"));
    }
    if (els.langMenu) {
      els.langMenu.setAttribute("aria-label", t("lang.menuAria"));
      els.langMenu.innerHTML = ["zh", "en"].map((code) => {
        const m = LANG_META[code];
        return `
          <button class="cselect-opt" type="button" role="option" data-val="${code}" aria-selected="${code === state.lang ? "true" : "false"}">
            <span class="lang-opt-left">
              ${m.svg}
              <span>${escHtml(m.label)}</span>
            </span>
            ${CHECK_SVG}
          </button>
        `;
      }).join("");
    }
  }

  function applyStaticI18n() {
    const meta = LANG_META[state.lang] || LANG_META.zh;
    document.documentElement.lang = meta.htmlLang;
    document.title = t("doc.title");
    const descMeta = $('meta[name="description"]');
    if (descMeta) descMeta.setAttribute("content", t("doc.desc"));

    $$("[data-i18n]").forEach((el) => {
      el.textContent = t(el.getAttribute("data-i18n"));
    });
    $$("[data-i18n-placeholder]").forEach((el) => {
      el.setAttribute("placeholder", t(el.getAttribute("data-i18n-placeholder")));
    });
    $$("[data-i18n-title]").forEach((el) => {
      el.setAttribute("title", t(el.getAttribute("data-i18n-title")));
    });
    $$("[data-i18n-aria]").forEach((el) => {
      el.setAttribute("aria-label", t(el.getAttribute("data-i18n-aria")));
    });
    $$("[data-i18n-tpl]").forEach((el) => {
      const key = el.getAttribute("data-i18n-tpl");
      const n = el.getAttribute("data-count") || "";
      const n2 = el.getAttribute("data-count2") || "";
      const n3 = el.getAttribute("data-count3") || "";
      el.textContent = t(key).replace("{n}", n).replace("{n2}", n2).replace("{n3}", n3);
    });

    const base = getBaseUrl();
    if (els.guideStep1) {
      els.guideStep1.innerHTML = isEn()
        ? `Open <strong>Fetch Upstream Pricing → Select Price Source</strong> in the New API Admin Panel.`
        : `打开 New API 管理后台的<strong>「获取上游价格 → 选择价格来源」</strong>弹窗。`;
    }
    if (els.guideStep2) {
      els.guideStep2.innerHTML = isEn()
        ? `<strong>Option A (custom preset, recommended):</strong> Choose <code class="inline-code mono">custom</code> and paste any full URL below (or set host to <code class="inline-code mono" id="base-origin">${escHtml(base)}</code> and path to <code class="inline-code mono">/api/newapi/ratio_config-v1-base.json</code>).`
        : `<strong>方式 A（custom 预设，推荐）：</strong>同步端点选 <code class="inline-code mono">custom</code>，直接粘贴下方完整 URL（或左侧填 <code class="inline-code mono" id="base-origin">${escHtml(base)}</code>，右侧填 <code class="inline-code mono">/api/newapi/ratio_config-v1-base.json</code>）。`;
      els.baseOrigin = $("#base-origin");
    }
    if (els.guideStep3) {
      els.guideStep3.innerHTML = isEn()
        ? `<strong>Option B (standard endpoint):</strong> Set host to <code class="inline-code mono" id="base-origin-2">${escHtml(base)}</code> and choose <code class="inline-code mono">ratio_config</code> or <code class="inline-code mono">pricing</code>.`
        : `<strong>方式 B（标准端点）：</strong>左侧填 <code class="inline-code mono" id="base-origin-2">${escHtml(base)}</code>，同步端点选 <code class="inline-code mono">ratio_config</code> 或 <code class="inline-code mono">pricing</code>。`;
      els.baseOrigin2 = $("#base-origin-2");
    }
  }

  function setLang(nextLang, animate = true) {
    const normalized = nextLang === "en" ? "en" : "zh";
    const changed = normalized !== state.lang;
    state.lang = normalized;
    try {
      localStorage.setItem(LANG_STORAGE_KEY, normalized);
    } catch { /* ignore */ }

    renderLangSwitcher(animate && changed);
    applyStaticI18n();
    if (state.meta && Array.isArray(state.meta.vendors)) {
      populateApiVendorPicker(state.meta.vendors, true);
    }
    if (state.meta || state.officialModels.length) {
      updateStaticCountsFromData();
    }
    renderCodeSnippet();
    if (state.officialModels.length || state.channelModels !== null) {
      applyAndRender();
    } else {
      syncControlsUI();
      syncAnimatedIndicators();
    }
    syncCompareTray();
    if (state.activeDrawerKey) openDetailDrawer(state.activeDrawerKey);
    if (state.compareModalOpen) openCompareModal();
  }

  /* ---------- Utilities ---------- */

  function escHtml(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function showToast(msg) {
    if (!els.toast) return;
    els.toast.textContent = msg;
    els.toast.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      els.toast.classList.remove("show");
    }, 2000);
  }

  async function copyText(text, successMsg) {
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(text);
      } else {
        const ta = document.createElement("textarea");
        ta.value = text;
        ta.style.position = "fixed";
        ta.style.opacity = "0";
        document.body.appendChild(ta);
        ta.select();
        document.execCommand("copy");
        document.body.removeChild(ta);
      }
      if (successMsg) showToast(successMsg);
      return true;
    } catch {
      showToast(t("toast.copyFail"));
      return false;
    }
  }

  function getBaseUrl() {
    return window.location.origin + window.location.pathname.replace(/\/index\.html$/, "").replace(/\/+$/, "");
  }

  function hasPrice(val) {
    return val !== undefined && val !== null && String(val).trim() !== "";
  }

  function trimDecimal(str) {
    const s = String(str).trim();
    if (!s.includes(".")) return s;
    const cleaned = s.replace(/(\.\d*?[1-9])0+$/, "$1").replace(/\.0+$/, "");
    return cleaned === "-0" ? "0" : cleaned;
  }

  function parseNum(val) {
    if (!hasPrice(val)) return null;
    const n = Number(val);
    return Number.isFinite(n) ? n : null;
  }

  function formatFloat(n, maxDecimals = 4) {
    if (n === null || !Number.isFinite(n)) return null;
    if (n === 0) return "0";
    const abs = Math.abs(n);
    const digits = abs < 0.01 ? 5 : abs < 1 ? Math.min(maxDecimals, 4) : Math.min(maxDecimals, 3);
    return trimDecimal(n.toFixed(digits));
  }

  function currencySymbol(cur) {
    if (cur === "CNY") return "¥";
    if (cur === "EUR") return "€";
    if (cur === "INR") return "₹";
    if (cur === "USD") return "$";
    return cur ? `${cur} ` : "$";
  }

  function formatContext(tokens) {
    if (!tokens || tokens <= 0) return null;
    if (tokens >= 1000000) {
      if (tokens % 1048576 === 0) return `${tokens / 1048576}M`;
      return `${trimDecimal((tokens / 1000000).toFixed(2))}M`;
    }
    if (tokens >= 1024 && tokens % 1024 === 0) return `${tokens / 1024}K`;
    if (tokens >= 1000) return `${Math.round(tokens / 1000)}K`;
    return String(tokens);
  }

  function formatDateShort(iso) {
    if (!iso) return "";
    const s = String(iso);
    return s.length >= 10 ? s.slice(0, 10) : s;
  }

  function formatSyncStamp(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    const pad = (x) => String(x).padStart(2, "0"); // taste-skill-ignore: ISO clock date padding
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function getVendorIconSlug(sourceKey, publisher) {
    if (publisher && VENDOR_ICON_MAP[publisher]) return VENDOR_ICON_MAP[publisher];
    if (sourceKey && VENDOR_ICON_MAP[sourceKey]) return VENDOR_ICON_MAP[sourceKey];
    return null;
  }

  function renderVendorBadgeHtml(sourceKey, sourceName, publisher, basis) {
    const iconSlug = basis === "channel"
      ? getVendorIconSlug(sourceKey, publisher)
      : getVendorIconSlug(sourceKey, null);
    if (iconSlug) {
      return `<span class="v-badge has-icon" aria-hidden="true"><img class="v-logo" src="./site/icons/${escHtml(iconSlug)}.svg" alt="" width="22" height="22" /></span>`;
    }
    const [abbr, tone] = getVendorBadge(sourceKey, sourceName);
    return `<span class="v-badge v-tone-${tone} mono" aria-hidden="true">${escHtml(abbr)}</span>`;
  }

  function getVendorBadge(sourceKey, sourceName) {
    if (VENDOR_BADGES[sourceKey]) return VENDOR_BADGES[sourceKey];
    const clean = String(sourceName || sourceKey || "AI").replace(/[^A-Za-z0-9\u4e00-\u9fa5]/g, "");
    const abbr = clean.slice(0, 2).toUpperCase() || "AI";
    let h = 0;
    for (let i = 0; i < sourceKey.length; i++) h = (h * 31 + sourceKey.charCodeAt(i)) % 5;
    return [abbr, Math.abs(h) % 5];
  }

  function normalizeModalities(arr) {
    if (!Array.isArray(arr) || !arr.length) return [];
    const seen = new Set();
    const out = [];
    const add = (key) => {
      if (!seen.has(key)) {
        seen.add(key);
        out.push(key);
      }
    };
    for (const raw of arr) {
      const tStr = String(raw || "").toLowerCase();
      if (!tStr) continue;
      if (tStr.includes("text")) add("text");
      if (tStr.includes("image") || tStr.includes("vision") || tStr.includes("photo")) add("image");
      if (tStr.includes("audio") || tStr.includes("speech") || tStr.includes("voice")) add("audio");
      if (tStr.includes("video")) add("video");
      if (tStr.includes("pdf") || tStr.includes("doc") || tStr.includes("file") || tStr.includes("office")) add("doc");
    }
    return out;
  }

  /* ---------- Sliding Pill & Gliding Underline Animators ---------- */

  function positionSegThumb(segEl) {
    if (!segEl) return;
    const thumb = $(".seg-thumb", segEl);
    const active = $('button[aria-pressed="true"]', segEl);
    if (!thumb || !active || active.offsetWidth === 0) return;
    thumb.style.width = `${active.offsetWidth}px`;
    thumb.style.transform = `translateX(${active.offsetLeft - 3}px)`;
  }

  function positionTabInk() {
    if (!els.scopeTabs || !els.utabsInk) return;
    const active = $('.utab[aria-selected="true"]', els.scopeTabs);
    if (!active || active.offsetWidth === 0) {
      els.utabsInk.style.width = "0px";
      return;
    }
    els.utabsInk.style.width = `${active.offsetWidth}px`;
    els.utabsInk.style.transform = `translateX(${active.offsetLeft}px)`;
  }

  function syncAnimatedIndicators() {
    requestAnimationFrame(() => {
      positionSegThumb(els.segBasis);
      positionSegThumb(els.segCurrency);
      positionTabInk();
    });
  }

  /* ---------- Custom Popover Select Menu ---------- */

  const CHECK_SVG = `<svg class="cselect-opt-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>`;

  function closeAllSelects(exceptEl = null) {
    $$(".cselect.open").forEach((cs) => {
      if (cs !== exceptEl) {
        cs.classList.remove("open");
        const trig = $(".cselect-trigger", cs);
        if (trig) trig.setAttribute("aria-expanded", "false");
      }
    });
  }

  function renderSelectMenu(menuEl, triggerTextEl, options, currentVal) {
    if (!menuEl) return;
    const activeOpt = options.find((o) => o.value === currentVal) || options[0];
    if (triggerTextEl && activeOpt) {
      triggerTextEl.textContent = activeOpt.label;
    }
    menuEl.innerHTML = options.map((o) => `
      <button class="cselect-opt" type="button" role="option" data-val="${escHtml(o.value)}" aria-selected="${o.value === currentVal ? "true" : "false"}">
        <span>${escHtml(o.label)}</span>
        ${CHECK_SVG}
      </button>
    `).join("");
  }

  function bindCustomSelect(containerEl, triggerEl, menuEl, onPick) {
    if (!containerEl || !triggerEl || !menuEl) return;
    triggerEl.addEventListener("click", (e) => {
      e.stopPropagation();
      const willOpen = !containerEl.classList.contains("open");
      closeAllSelects(containerEl);
      containerEl.classList.toggle("open", willOpen);
      triggerEl.setAttribute("aria-expanded", willOpen ? "true" : "false");
    });
    menuEl.addEventListener("click", (e) => {
      const opt = e.target.closest(".cselect-opt");
      if (!opt) return;
      const val = opt.getAttribute("data-val");
      closeAllSelects();
      onPick(val);
    });
  }

  /* ---------- Pricing Conversion & Display ---------- */

  function formatUnitShort(unit) {
    switch (unit) {
      case "per_second": return isEn() ? "/s" : "/秒";
      case "per_minute": return isEn() ? "/min" : "/分钟";
      case "per_hour": return isEn() ? "/hr" : "/小时";
      case "per_1k_chars": return isEn() ? "/1K chars" : "/千字符";
      case "per_10k_chars": return isEn() ? "/10K chars" : "/万字符";
      case "per_1m_chars": return isEn() ? "/1M chars" : "/百万字符";
      case "per_1k_utf8_bytes": return isEn() ? "/1K B" : "/千UTF-8字节";
      case "per_1m_utf8_bytes": return isEn() ? "/1M B" : "/1M UTF-8字节";
      case "open_weights": return isEn() ? "Open Weights" : "开源本地";
      default: return "";
    }
  }

  function formatUnitLong(unit) {
    switch (unit) {
      case "per_second": return isEn() ? "per second" : "按秒计费";
      case "per_minute": return isEn() ? "per minute" : "按分钟计费";
      case "per_hour": return isEn() ? "per hour" : "按小时计费";
      case "per_1k_chars": return isEn() ? "per 1K characters" : "每千字符";
      case "per_10k_chars": return isEn() ? "per 10K characters" : "每万字符";
      case "per_1m_chars": return isEn() ? "per 1M characters" : "每百万字符";
      case "per_1k_utf8_bytes": return isEn() ? "per 1K UTF-8 bytes" : "每千 UTF-8 字节";
      case "per_1m_utf8_bytes": return isEn() ? "per 1M UTF-8 bytes" : "每百万 UTF-8 字节";
      case "open_weights": return isEn() ? "Open weights · Local / self-hosted (no official cloud API)" : "开源本地 / 自部署（无官方云端 API）";
      default: return isEn() ? "per 1M tokens" : "每 1M tokens";
    }
  }

  function formatOpenWeightsLabel(m) {
    const dep = m.pricing && m.pricing.extended && m.pricing.extended.deployment;
    if (dep === "on_device") return isEn() ? "On-Device" : "开源端侧";
    return isEn() ? "Open Weights" : "开源本地";
  }

  function formatOpenWeightsLicense(m) {
    const lic = m.pricing && m.pricing.extended && m.pricing.extended.license;
    if (!lic) return "";
    return String(lic).toUpperCase().replace(/^APACHE-2\.0$/, "Apache 2.0").replace(/^GPL-3\.0.*$/, "GPL-3.0").replace(/^CC-BY-4\.0$/, "CC-BY-4.0");
  }

  function resolvePriceField(pricingObj, field, targetCurrency) {
    if (!pricingObj) return { text: null, sub: null, usdNum: null };
    const nativeCur = pricingObj.currency || "USD";
    const nativeRaw = pricingObj[field];
    const usdRaw = pricingObj.usd ? pricingObj.usd[field] : (nativeCur === "USD" ? nativeRaw : null);

    if (!hasPrice(nativeRaw) && !hasPrice(usdRaw)) {
      return { text: null, sub: null, usdNum: null };
    }

    const nativeNum = parseNum(nativeRaw);
    const usdNum = hasPrice(usdRaw)
      ? parseNum(usdRaw)
      : (nativeCur === "CNY" && nativeNum !== null ? nativeNum / state.fxRate : nativeNum);

    if (targetCurrency === "native") {
      if (hasPrice(nativeRaw)) {
        const display = `${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}`;
        const sub = nativeCur !== "USD" && usdNum !== null ? `≈ $${formatFloat(usdNum, 3)}` : null;
        return { text: display, sub, usdNum };
      }
      if (hasPrice(usdRaw)) return { text: `$${trimDecimal(usdRaw)}`, sub: null, usdNum };
      return { text: null, sub: null, usdNum: null };
    }

    if (targetCurrency === "USD") {
      const nativePrefix = isEn() ? "Native" : "原价";
      if (hasPrice(usdRaw)) {
        const sub = nativeCur !== "USD" && hasPrice(nativeRaw) ? `${nativePrefix} ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}` : null;
        return { text: `$${trimDecimal(usdRaw)}`, sub, usdNum };
      }
      if (usdNum !== null) {
        return {
          text: `$${formatFloat(usdNum)}`,
          sub: nativeCur !== "USD" && hasPrice(nativeRaw) ? `${nativePrefix} ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}` : null,
          usdNum,
        };
      }
      return { text: null, sub: null, usdNum: null };
    }

    if (nativeCur === "CNY" && hasPrice(nativeRaw)) {
      return { text: `¥${trimDecimal(nativeRaw)}`, sub: null, usdNum };
    }
    if (usdNum !== null) {
      const cnyVal = usdNum * state.fxRate;
      const nativePrefix = isEn() ? "Native" : "原价";
      const sub = hasPrice(nativeRaw) ? `${nativePrefix} ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}` : null;
      return { text: `¥${formatFloat(cnyVal)}`, sub, usdNum };
    }
    return { text: null, sub: null, usdNum: null };
  }

  function resolveOffpeakPriceField(pricingObj, field, targetCurrency) {
    if (!pricingObj || !pricingObj.offpeak) return { text: null, sub: null, usdNum: null };
    const op = pricingObj.offpeak;
    return resolvePriceField({
      currency: pricingObj.currency || "USD",
      [field]: op[field],
      usd: op.usd || null,
    }, field, targetCurrency);
  }

  function resolveOffpeakPrice(pricingObj, field, targetCurrency) {
    return resolveOffpeakPriceField(pricingObj, field, targetCurrency).text;
  }

  /* ---------- Normalization of Raw JSON Models ---------- */

  function normalizeModel(raw, basis) {
    const modelId = raw.id || raw.model_id || "";
    const sourceKey = basis === "channel"
      ? (raw.channel_source || raw.source_id || "unknown")
      : (raw.source_id || "unknown");

    const sourceNameZh = basis === "channel"
      ? (CHANNEL_NAMES[sourceKey] || sourceKey)
      : ((state.vendorMap[sourceKey] && state.vendorMap[sourceKey].name) || sourceKey);
    const sourceNameEn = basis === "channel"
      ? (CHANNEL_NAMES_EN[sourceKey] || sourceNameZh)
      : (VENDOR_NAMES_EN[sourceKey] || sourceNameZh);

    const pricing = raw.pricing || {};
    const pricingUnit = pricing.unit || "per_1m_tokens";
    const isOpenWeights = pricingUnit === "open_weights";
    const isNonToken = pricingUnit !== "per_1m_tokens";
    const modelType = String(raw.model_type || "").toLowerCase();
    const specs = raw.specs || {};
    const perf = raw.performance || null;
    const perfPicked = pickLowestTtftPerf(perf);
    const speechPerf = raw.speech_performance && typeof raw.speech_performance === "object" ? raw.speech_performance : null;

    const spNum = (k) => (speechPerf && typeof speechPerf[k] === "number" && Number.isFinite(speechPerf[k]) ? speechPerf[k] : null);
    const ttfaMs = spNum("ttfa_ms");
    const ttfaP90Ms = spNum("ttfa_p90_ms");
    const charsPerSec = spNum("chars_per_second");
    const speechElo = spNum("elo");
    const speechWer = spNum("wer_percent") ?? spNum("streaming_wer_percent");
    const speedFactor = spNum("speed_factor");
    const ttfpMs = spNum("ttfp_ms");
    const finalLatencyMs = spNum("final_latency_ms");
    const progressiveAudio = Boolean(speechPerf && speechPerf.progressive_audio);
    const speechPerfSource = speechPerf ? String(speechPerf.source || "") : "";
    const speechLatencySource = speechPerf ? String(speechPerf.latency_source || speechPerf.source || "") : "";
    const speechWerSource = speechPerf ? String(speechPerf.wer_source || speechPerf.source || "") : "";
    const speechEloSource = speechPerf ? String(speechPerf.elo_source || (speechElo !== null ? speechPerf.source : "") || "") : "";
    const perfSource = perf ? String(perf.source || "artificial-analysis") : "";
    const lowerModelId = modelId.toLowerCase();
    const isStreamingSpeech = Boolean(
      (speechPerf && speechPerf.mode === "streaming") ||
      (pricing.extended && pricing.extended.streaming) ||
      ttfpMs !== null ||
      lowerModelId.includes("realtime") ||
      lowerModelId.includes("streaming") ||
      lowerModelId.includes("stream") ||
      lowerModelId.includes("-live") ||
      lowerModelId.includes("_live") ||
      lowerModelId.includes("-rt-") ||
      lowerModelId.includes("tinyasr") ||
      lowerModelId.startsWith("flux-general") ||
      lowerModelId.startsWith("gpt-live-")
    );

    const inputMods = normalizeModalities(specs.input_modalities);
    const outputMods = normalizeModalities(specs.output_modalities);

    const hasVision = inputMods.includes("image") || inputMods.includes("video");
    const hasReasoning = Boolean(specs.reasoning);
    const hasTools = Boolean(specs.function_calling);
    const hasStructured = Boolean(specs.structured_outputs);
    const hasCache = hasPrice(pricing.cache_read) || hasPrice(pricing.cache_write)
      || Boolean(pricing.usd && (hasPrice(pricing.usd.cache_read) || hasPrice(pricing.usd.cache_write)));
    const hasOffpeak = Boolean(pricing.offpeak && (hasPrice(pricing.offpeak.input) || hasPrice(pricing.offpeak.output)));
    const hasPerf = perfPicked.tps !== null || perfPicked.ttft !== null;
    const hasSpeechLat = ttfaMs !== null || ttfpMs !== null || finalLatencyMs !== null || speedFactor !== null;
    const isDurationBilled = pricingUnit === "per_second" || pricingUnit === "per_minute" || pricingUnit === "per_hour";
    const isCharsBilled = pricingUnit === "per_1k_chars" || pricingUnit === "per_10k_chars" || pricingUnit === "per_1m_chars";
    const isBytesBilled = pricingUnit === "per_1k_utf8_bytes" || pricingUnit === "per_1m_utf8_bytes";

    const inputUsd = resolvePriceField(pricing, "input", "USD").usdNum;
    const outputUsd = resolvePriceField(pricing, "output", "USD").usdNum;
    const cacheReadUsd = resolvePriceField(pricing, "cache_read", "USD").usdNum;
    let sortPriceUsd = inputUsd;
    if (isDurationBilled) {
      sortPriceUsd = resolvePriceField(pricing, "per_hour", "USD").usdNum ?? inputUsd;
    } else if (isCharsBilled) {
      sortPriceUsd = resolvePriceField(pricing, "per_1m_chars", "USD").usdNum ?? inputUsd;
    } else if (isBytesBilled) {
      sortPriceUsd = resolvePriceField(pricing, "per_1m_utf8_bytes", "USD").usdNum ?? inputUsd;
    }

    const key = `${basis}:${sourceKey}:${modelId}`;
    const capsList = [];
    if (hasReasoning) capsList.push("reasoning");
    if (hasVision) capsList.push("vision");
    if (inputMods.includes("audio") || modelType === "asr" || modelType === "tts") capsList.push("audio");
    if (hasTools) capsList.push("tools");
    if (hasStructured) capsList.push("structured");
    if (inputMods.includes("doc")) capsList.push("doc");

    const releaseDate = raw.released_at || specs.release_date || "";

    const searchBlob = [
      modelId,
      modelId.replace(/[-_\s]+/g, ""),
      modelId.replace(/[-_.:/]+/g, " "),
      raw.display_name,
      ...(Array.isArray(raw.aliases) ? raw.aliases : []),
      sourceKey,
      sourceNameZh,
      sourceNameEn,
      raw.publisher,
      modelType === "asr" ? "asr stt 语音识别 语音转文字 speech-to-text transcribe" : "",
      modelType === "tts" ? "tts 语音合成 文字转语音 text-to-speech speech" : "",
      isStreamingSpeech ? "realtime streaming live 实时 流式" : "",
      ...inputMods.map((k) => `${MODALITY_LABELS.zh[k] || ""} ${MODALITY_LABELS.en[k] || ""}`),
      ...capsList.map((k) => `${ROW_CAP_LABELS.zh[k] || ""} ${ROW_CAP_LABELS.en[k] || ""}`),
      (specs.open_weights || isOpenWeights) ? "开源 本地 自部署 端侧 open weights local on-device self-hosted huggingface" : "",
      (pricing.extended && pricing.extended.hf_repo) ? String(pricing.extended.hf_repo) : "",
      (pricing.extended && pricing.extended.license) ? String(pricing.extended.license) : "",
      hasOffpeak ? "峰谷 分时 offpeak off-peak" : "",
      hasCache ? "缓存 cache" : "",
      hasPerf ? "aa 实测 吞吐 speed bench" : "",
      speechPerf ? `aa coval ttfa ttfp wer elo ${speechPerfSource}` : "",
    ].filter(Boolean).join(" ").toLowerCase();

    return {
      key,
      basis,
      raw,
      modelId,
      modelType,
      pricingUnit,
      isOpenWeights,
      isNonToken,
      isStreamingSpeech,
      displayName: raw.display_name || "",
      sourceKey,
      sourceName: sourceNameZh,
      publisher: raw.publisher || "",
      isLegacy: Boolean(raw.legacy ?? raw.is_legacy),
      isStale: Boolean(raw.stale ?? raw.is_stale),
      pricing,
      specs,
      perf,
      perfSource,
      speechPerf,
      ttfaMs,
      ttfaP90Ms,
      charsPerSec,
      speechElo,
      speechWer,
      speedFactor,
      ttfpMs,
      finalLatencyMs,
      progressiveAudio,
      speechPerfSource,
      speechLatencySource,
      speechWerSource,
      speechEloSource,
      inputMods,
      outputMods,
      capsList,
      flags: {
        reasoning: hasReasoning,
        vision: hasVision,
        tools: hasTools,
        structured: hasStructured,
        cache: hasCache,
        offpeak: hasOffpeak,
        perf: hasPerf,
        asr: modelType === "asr",
        tts: modelType === "tts",
        streaming: isStreamingSpeech,
        offline: !isStreamingSpeech,
        progressive: progressiveAudio || isStreamingSpeech,
        speech_lat: hasSpeechLat,
        speech_wer: speechWer !== null,
        speech_elo: speechElo !== null,
        speech_bench: Boolean(speechPerf),
        bill_duration: isDurationBilled,
        bill_chars: isCharsBilled,
        bill_bytes: isBytesBilled,
        bill_token: !isNonToken,
        open_weights: isOpenWeights || Boolean(specs.open_weights),
      },
      inputUsd,
      sortPriceUsd,
      outputUsd,
      cacheReadUsd,
      contextWindow: Number(specs.context_window) || 0,
      maxOutput: Number(specs.max_output_tokens) || 0,
      tps: perfPicked.tps,
      ttft: perfPicked.ttft,
      ttfat: perfPicked.ttfat,
      perfEffort: perfPicked.effort,
      perfEffortLabel: perfPicked.effortLabel,
      perfEfforts: perfPicked.efforts,
      perfHeadlineIdx: perfPicked.headlineIndex,
      releaseDate,
      searchBlob,
    };
  }

  /* ---------- Data Fetching ---------- */

  async function loadInitialData() {
    try {
      const [metaRes, modelsRes] = await Promise.all([
        fetch("./api/v1/meta.json"),
        fetch("./api/v1/models.json"),
      ]);
      if (!metaRes.ok || !modelsRes.ok) {
        throw new Error(`HTTP ${metaRes.status} / ${modelsRes.status}`);
      }
      const [meta, modelsDoc] = await Promise.all([metaRes.json(), modelsRes.json()]);
      state.meta = meta;

      if (meta.exchange_rate && meta.exchange_rate.rate) {
        const fx = parseNum(meta.exchange_rate.rate);
        if (fx && fx > 0) state.fxRate = fx;
        if (els.fxStampText) els.fxStampText.textContent = `1 USD = ${meta.exchange_rate.rate} CNY`;
      }

      state.vendorMap = {};
      if (Array.isArray(meta.vendors)) {
        for (const v of meta.vendors) state.vendorMap[v.id] = v;
        populateApiVendorPicker(meta.vendors);
      }

      const rawList = Array.isArray(modelsDoc.models) ? modelsDoc.models : [];
      state.officialModels = rawList.map((m) => normalizeModel(m, "official"));

      updateStaticCountsFromData();
      applyAndRender();
    } catch (err) {
      state.officialError = err.message || (isEn() ? "Network error" : "网络异常");
      els.resultSummary.textContent = isEn()
        ? `Failed to load public catalog: ${state.officialError}`
        : `公开数据加载失败：${state.officialError}`;
      els.catalogTbody.innerHTML = "";
      els.emptyMsg.textContent = isEn()
        ? `Unable to load ./api/v1/models.json (${state.officialError}). Please refresh to retry.`
        : `无法加载 ./api/v1/models.json（${state.officialError}），请刷新重试。`;
      els.emptyState.hidden = false;
    }
  }

  async function ensureChannelData() {
    if (state.channelModels !== null || state.channelLoading) return;
    state.channelLoading = true;
    state.channelError = null;
    els.resultSummary.textContent = t("status.loadingChannels");
    renderSkeletonRows();
    try {
      const res = await fetch("./api/v1/channels.json");
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const doc = await res.json();
      const rawList = Array.isArray(doc.models) ? doc.models : [];
      state.channelModels = rawList.map((m) => normalizeModel(m, "channel"));
      const tabChannelCnt = $(`[data-preset-cnt="channel"]`);
      if (tabChannelCnt) tabChannelCnt.textContent = String(state.channelModels.length);
    } catch (err) {
      state.channelError = err.message || (isEn() ? "Network error" : "网络异常");
      showToast(isEn() ? `Failed to load channels: ${state.channelError}` : `渠道数据加载失败：${state.channelError}`);
    } finally {
      state.channelLoading = false;
      applyAndRender();
    }
  }

  function filterByViewModality(list, viewName = state.view) {
    if (viewName === "asr") return list.filter((m) => m.modelType === "asr");
    if (viewName === "tts") return list.filter((m) => m.modelType === "tts");
    return list.filter((m) => !m.modelType);
  }

  function updateStaticCountsFromData() {
    const llmAll = filterByViewModality(state.officialModels, "catalog");
    const llmActive = llmAll.filter((m) => !m.isLegacy).length;
    const asrAll = filterByViewModality(state.officialModels, "asr");
    const asrActive = asrAll.filter((m) => !m.isLegacy).length;
    const ttsAll = filterByViewModality(state.officialModels, "tts");
    const ttsActive = ttsAll.filter((m) => !m.isLegacy).length;

    const viewAll = filterByViewModality(state.officialModels, isSpeechView() ? state.view : "catalog");
    const viewActive = viewAll.filter((m) => !m.isLegacy).length;
    const viewLegacy = viewAll.length - viewActive;

    const channelCount = state.meta && state.meta.counts ? state.meta.counts.channel_models : null;
    const vendorCount = state.meta && state.meta.counts ? state.meta.counts.vendors : Object.keys(state.vendorMap).length;

    if (els.navCatalogCount) els.navCatalogCount.textContent = String(llmActive);
    if (els.navAsrCount) els.navAsrCount.textContent = String(asrActive);
    if (els.navTtsCount) els.navTtsCount.textContent = String(ttsActive);
    if (els.cntLegacy) els.cntLegacy.textContent = String(viewLegacy);

    const syncLabel = state.meta && state.meta.generated_at ? formatSyncStamp(state.meta.generated_at) : "";
    if (state.view === "asr") {
      const benchCnt = asrAll.filter((m) => m.flags.speech_bench).length;
      const streamCnt = asrAll.filter((m) => !m.isLegacy && m.flags.streaming).length;
      els.catalogSub.textContent = isEn()
        ? `${asrActive} active / ${asrAll.length} official ASR models · ${streamCnt} real-time streaming · ${benchCnt} with AA / Coval latency & WER` + (syncLabel ? ` · Synced ${syncLabel}` : "")
        : `在售 ${asrActive} / 共 ${asrAll.length} 个官方 ASR 模型 · 含 ${streamCnt} 个实时流式、${benchCnt} 个带 AA / Coval 延迟与 WER 实测` + (syncLabel ? ` · 同步于 ${syncLabel}` : "");
    } else if (state.view === "tts") {
      const benchCnt = ttsAll.filter((m) => m.flags.speech_bench).length;
      const ttfaCnt = ttsAll.filter((m) => m.ttfaMs !== null).length;
      els.catalogSub.textContent = isEn()
        ? `${ttsActive} active / ${ttsAll.length} official TTS models · ${ttfaCnt} with TTFA latency · ${benchCnt} with AA / Coval benchmarks` + (syncLabel ? ` · Synced ${syncLabel}` : "")
        : `在售 ${ttsActive} / 共 ${ttsAll.length} 个官方 TTS 模型 · 含 ${ttfaCnt} 个 TTFA 首字延迟实测、${benchCnt} 个带 AA / Coval 榜单指标` + (syncLabel ? ` · 同步于 ${syncLabel}` : "");
    } else if (isEn()) {
      els.catalogSub.textContent =
        `${llmActive} active / ${llmAll.length} official LLMs · ${vendorCount} vendors · +${asrActive} ASR & ${ttsActive} TTS` +
        (channelCount !== null ? ` · ${channelCount} channel quotes` : "") +
        (syncLabel ? ` · Synced ${syncLabel}` : "");
    } else {
      els.catalogSub.textContent =
        `在售 ${llmActive} / 共 ${llmAll.length} 个原厂官方 LLM · ${vendorCount} 家原厂 · 另含 ${asrActive} 个 ASR、${ttsActive} 个 TTS` +
        (channelCount !== null ? ` 与 ${channelCount} 条渠道报价` : "") +
        (syncLabel ? ` · 同步于 ${syncLabel}` : "");
    }

    if (els.apiSub && state.meta) {
      const fxStr = (state.meta.exchange_rate && state.meta.exchange_rate.rate) || String(state.fxRate);
      els.apiSub.textContent = isEn()
        ? `Auto-synced daily from official vendor pricing & metadata · Base FX 1 USD = ${fxStr} CNY` + (syncLabel ? ` · Built ${syncLabel}` : "")
        : `每日自动从原厂定价页与公开元数据同步构建 · 基准汇率 1 USD = ${fxStr} CNY` + (syncLabel ? ` · 最近构建 ${syncLabel}` : "");
    }
  }

  /* ---------- Filtering & Sorting (Default: Newest Release Date First) ---------- */

  function getBaseDataset() {
    if (state.basis === "channel") return filterByViewModality(state.channelModels || []);
    const scoped = filterByViewModality(state.officialModels);
    if (state.includeLegacy) return scoped;
    return scoped.filter((m) => !m.isLegacy);
  }

  function matchesNonVendorFilters(m) {
    if (state.search) {
      const tokens = state.search.toLowerCase().trim().split(/\s+/).filter(Boolean);
      for (const tok of tokens) {
        if (!m.searchBlob.includes(tok)) return false;
      }
    }
    for (const cap of state.caps) {
      if (!m.flags[cap]) return false;
    }
    if (state.minContext > 0 && m.contextWindow < state.minContext) return false;
    return true;
  }

  function sortModels(list) {
    const mode = state.sort;
    const arr = list.slice();

    const cmpNumAsc = (a, b) => {
      if (a === null && b === null) return 0;
      if (a === null) return 1;
      if (b === null) return -1;
      return a - b;
    };
    const cmpNumDesc = (a, b) => {
      if (a === null && b === null) return 0;
      if (a === null) return 1;
      if (b === null) return -1;
      return b - a;
    };

    arr.sort((a, b) => {
      switch (mode) {
        case "input_asc":
          return cmpNumAsc(a.sortPriceUsd, b.sortPriceUsd) || a.modelId.localeCompare(b.modelId);
        case "input_desc":
          return cmpNumDesc(a.sortPriceUsd, b.sortPriceUsd) || a.modelId.localeCompare(b.modelId);
        case "output_asc":
          return cmpNumAsc(a.outputUsd, b.outputUsd) || a.modelId.localeCompare(b.modelId);
        case "output_desc":
          return cmpNumDesc(a.outputUsd, b.outputUsd) || a.modelId.localeCompare(b.modelId);
        case "ctx_desc":
          return (b.contextWindow - a.contextWindow) || cmpNumAsc(a.inputUsd, b.inputUsd) || a.modelId.localeCompare(b.modelId);
        case "tps_desc":
          return cmpNumDesc(a.tps, b.tps) || a.modelId.localeCompare(b.modelId);
        case "ttfa_asc":
          return cmpNumAsc(a.ttfaMs, b.ttfaMs) || cmpNumDesc(a.speechElo, b.speechElo) || a.modelId.localeCompare(b.modelId);
        case "elo_desc":
          return cmpNumDesc(a.speechElo, b.speechElo) || cmpNumAsc(a.ttfaMs, b.ttfaMs) || a.modelId.localeCompare(b.modelId);
        case "cps_desc":
          return cmpNumDesc(a.charsPerSec, b.charsPerSec) || cmpNumAsc(a.ttfaMs, b.ttfaMs) || a.modelId.localeCompare(b.modelId);
        case "ttfp_asc": {
          const la = a.ttfpMs ?? a.finalLatencyMs;
          const lb = b.ttfpMs ?? b.finalLatencyMs;
          return cmpNumAsc(la, lb) || cmpNumDesc(a.speedFactor, b.speedFactor) || a.modelId.localeCompare(b.modelId);
        }
        case "sf_desc":
          return cmpNumDesc(a.speedFactor, b.speedFactor) || cmpNumAsc(a.ttfpMs, b.ttfpMs) || a.modelId.localeCompare(b.modelId);
        case "wer_asc":
          return cmpNumAsc(a.speechWer, b.speechWer) || a.modelId.localeCompare(b.modelId);
        case "id_asc":
          return a.modelId.localeCompare(b.modelId);
        case "id_desc":
          return b.modelId.localeCompare(a.modelId);
        case "release_desc":
        default: {
          // Newest release date first; models without release date placed after dated models;
          // tie-break same release day by data richness (AA v3 / speech benchmarks + specs) then model ID.
          const ra = a.releaseDate || "";
          const rb = b.releaseDate || "";
          if (Boolean(ra) !== Boolean(rb)) return ra ? -1 : 1;
          if (ra !== rb) return rb.localeCompare(ra);
          if (a.isLegacy !== b.isLegacy) return a.isLegacy ? 1 : -1;
          const scoreA = (a.flags.perf ? 3 : 0) + (a.flags.speech_bench ? 3 : 0) + (a.contextWindow > 0 ? 2 : 0) + (a.flags.offpeak ? 1 : 0);
          const scoreB = (b.flags.perf ? 3 : 0) + (b.flags.speech_bench ? 3 : 0) + (b.contextWindow > 0 ? 2 : 0) + (b.flags.offpeak ? 1 : 0);
          if (scoreA !== scoreB) return scoreB - scoreA;
          return a.modelId.localeCompare(b.modelId);
        }
      }
    });
    return arr;
  }

  function countActiveFilters() {
    let n = 0;
    if (state.search.trim()) n++;
    if (state.basis === "channel") n++;
    if (state.basis === "official" && state.includeLegacy) n++;
    n += state.caps.size;
    if (state.minContext > 0) n++;
    n += state.selectedVendors.size;
    return n;
  }

  function renderCapChips() {
    if (!els.capChips) return;
    const keys = getViewCapKeys();
    els.capChips.innerHTML = keys.map((cap) => `
      <button class="filter-chip" type="button" data-cap="${escHtml(cap)}" aria-pressed="${state.caps.has(cap) ? "true" : "false"}">
        <span>${escHtml(t("cap." + cap))}</span>
        <span class="chip-n num" data-cap-cnt="${escHtml(cap)}"></span>
      </button>
    `).join("");
  }

  function renderScopeTabs() {
    if (!els.scopeTabs) return;
    const viewAll = filterByViewModality(state.officialModels, isSpeechView() ? state.view : "catalog");
    const activeCnt = viewAll.filter((m) => !m.isLegacy).length;
    const chViewList = state.channelModels ? filterByViewModality(state.channelModels, isSpeechView() ? state.view : "catalog") : null;
    const chCnt = chViewList !== null
      ? chViewList.length
      : (state.view === "catalog" && state.meta && state.meta.counts ? state.meta.counts.channel_models : null);

    let tabs;
    if (state.view === "asr") {
      const streamCnt = viewAll.filter((m) => !m.isLegacy && m.flags.streaming).length;
      const benchCnt = viewAll.filter((m) => m.flags.speech_bench).length;
      tabs = [
        { preset: "active_official", label: isEn() ? "Active Official ASR" : "在售官方 ASR", count: activeCnt },
        { preset: "all_official", label: isEn() ? "All Official" : "全部官方含归档", count: viewAll.length },
        { preset: "channel", label: isEn() ? "Channel ASR" : "第三方渠道 ASR", count: chCnt },
        { preset: "streaming", label: isEn() ? "Real-Time Streaming" : "实时流式 ASR", count: streamCnt },
        { preset: "speech_bench", label: isEn() ? "With AA / Coval Bench" : "含延迟 / WER 实测", count: benchCnt },
      ];
    } else if (state.view === "tts") {
      const progCnt = viewAll.filter((m) => !m.isLegacy && m.flags.progressive).length;
      const benchCnt = viewAll.filter((m) => m.flags.speech_bench).length;
      tabs = [
        { preset: "active_official", label: isEn() ? "Active Official TTS" : "在售官方 TTS", count: activeCnt },
        { preset: "all_official", label: isEn() ? "All Official" : "全部官方含归档", count: viewAll.length },
        { preset: "channel", label: isEn() ? "Channel TTS" : "第三方渠道 TTS", count: chCnt },
        { preset: "progressive", label: isEn() ? "Streaming Audio" : "支持流式首包", count: progCnt },
        { preset: "speech_bench", label: isEn() ? "With TTFA / Elo Bench" : "含 TTFA / Elo 实测", count: benchCnt },
      ];
    } else {
      const offpeakCnt = viewAll.filter((m) => m.flags.offpeak).length;
      const perfCnt = viewAll.filter((m) => m.flags.perf).length;
      tabs = [
        { preset: "active_official", label: t("tab.activeOfficial"), count: activeCnt },
        { preset: "all_official", label: t("tab.allOfficial"), count: viewAll.length },
        { preset: "channel", label: t("tab.channel"), count: chCnt },
        { preset: "offpeak", label: t("tab.offpeak"), count: offpeakCnt },
        { preset: "perf", label: t("tab.perf"), count: perfCnt },
      ];
    }

    let activePreset = "";
    if (state.basis === "channel") {
      activePreset = "channel";
    } else if (state.view === "asr" && state.caps.size === 1 && state.caps.has("streaming")) {
      activePreset = "streaming";
    } else if (state.view === "tts" && state.caps.size === 1 && state.caps.has("progressive")) {
      activePreset = "progressive";
    } else if (isSpeechView() && state.caps.size === 1 && state.caps.has("speech_bench")) {
      activePreset = "speech_bench";
    } else if (state.view === "catalog" && state.caps.size === 1 && state.caps.has("offpeak")) {
      activePreset = "offpeak";
    } else if (state.view === "catalog" && state.caps.size === 1 && state.caps.has("perf")) {
      activePreset = "perf";
    } else if (state.includeLegacy && state.caps.size === 0) {
      activePreset = "all_official";
    } else if (!state.includeLegacy && state.caps.size === 0) {
      activePreset = "active_official";
    }

    const buttonsHtml = tabs.map((tb) => `
      <button class="utab" type="button" role="tab" data-preset="${escHtml(tb.preset)}" aria-selected="${tb.preset === activePreset ? "true" : "false"}">
        <span>${escHtml(tb.label)}</span>
        ${tb.count !== null && tb.count !== undefined ? `<span class="utab-n num" data-preset-cnt="${escHtml(tb.preset)}">${tb.count}</span>` : ""}
      </button>
    `).join("");
    els.scopeTabs.innerHTML = `<span id="utabs-ink" class="utabs-ink" aria-hidden="true"></span>${buttonsHtml}`;
    els.utabsInk = $("#utabs-ink");
  }

  function renderTableHead() {
    if (!els.catalogThead) return;
    const cols = state.columns;
    if (els.catalogTable) els.catalogTable.classList.toggle("is-speech", isSpeechView());

    if (state.view === "asr") {
      els.catalogThead.innerHTML = `
        <tr>
          <th class="col-cmp" aria-label="${escHtml(t("aria.selectCompare"))}"></th>
          <th class="sortable" data-sort="id_asc"><span>${escHtml(t("th.model"))}</span> <span class="sort-arrow" data-arrow="id"></span></th>
          <th class="r sortable" data-sort="input_asc"><span>${isEn() ? "List Price" : "官方计费单价"}</span> <span class="sort-arrow" data-arrow="input"></span></th>
          <th class="r sortable" data-sort="input_asc"><span>${isEn() ? "Hourly Equiv" : "折合小时价"}</span> <span class="sort-arrow" data-arrow="equiv"></span></th>
          <th class="r sortable" data-sort="ttfp_asc"><span>${isEn() ? "Latency / Speed" : "首字延迟 / 倍速"}</span> <span class="sort-arrow" data-arrow="speech_lat"></span></th>
          <th class="r sortable" data-sort="wer_asc"><span>${isEn() ? "WER (Lower Better)" : "词错误率 WER"}</span> <span class="sort-arrow" data-arrow="wer"></span></th>
          <th>${isEn() ? "Mode & Billing" : "模式与计费"}</th>
          <th class="r sortable" data-col-cell="release" data-sort="release_desc"${cols.release ? "" : " hidden"}><span>${escHtml(t("th.release"))}</span> <span class="sort-arrow" data-arrow="release"></span></th>
        </tr>`;
    } else if (state.view === "tts") {
      els.catalogThead.innerHTML = `
        <tr>
          <th class="col-cmp" aria-label="${escHtml(t("aria.selectCompare"))}"></th>
          <th class="sortable" data-sort="id_asc"><span>${escHtml(t("th.model"))}</span> <span class="sort-arrow" data-arrow="id"></span></th>
          <th class="r sortable" data-sort="input_asc"><span>${isEn() ? "List Price" : "官方计费单价"}</span> <span class="sort-arrow" data-arrow="input"></span></th>
          <th class="r sortable" data-sort="input_asc"><span>${isEn() ? "Per 1M Chars" : "折合百万字价"}</span> <span class="sort-arrow" data-arrow="equiv"></span></th>
          <th class="r sortable" data-sort="ttfa_asc"><span>${isEn() ? "First Audio (TTFA)" : "首字延迟 TTFA"}</span> <span class="sort-arrow" data-arrow="ttfa"></span></th>
          <th class="r sortable" data-sort="elo_desc"><span>${isEn() ? "Elo & Speed" : "音质 Elo / 速度"}</span> <span class="sort-arrow" data-arrow="elo"></span></th>
          <th>${isEn() ? "Mode & Billing" : "模式与计费"}</th>
          <th class="r sortable" data-col-cell="release" data-sort="release_desc"${cols.release ? "" : " hidden"}><span>${escHtml(t("th.release"))}</span> <span class="sort-arrow" data-arrow="release"></span></th>
        </tr>`;
    } else {
      els.catalogThead.innerHTML = `
        <tr>
          <th class="col-cmp" aria-label="${escHtml(t("aria.selectCompare"))}"></th>
          <th class="sortable" data-sort="id_asc"><span>${escHtml(t("th.model"))}</span> <span class="sort-arrow" data-arrow="id"></span></th>
          <th class="r sortable" data-sort="input_asc"><span>${escHtml(t("th.input"))}</span> <span class="sort-arrow" data-arrow="input"></span></th>
          <th class="r sortable" data-sort="output_asc"><span>${escHtml(t("th.output"))}</span> <span class="sort-arrow" data-arrow="output"></span></th>
          <th class="r" data-col-cell="cache"${cols.cache ? "" : " hidden"}>${escHtml(t("th.cache"))}</th>
          <th class="r sortable" data-col-cell="context" data-sort="ctx_desc"${cols.context ? "" : " hidden"}><span>${escHtml(t("th.context"))}</span> <span class="sort-arrow" data-arrow="ctx"></span></th>
          <th data-col-cell="caps"${cols.caps ? "" : " hidden"}>${escHtml(t("th.caps"))}</th>
          <th class="r sortable" data-col-cell="perf" data-sort="tps_desc"${cols.perf ? "" : " hidden"}><span>${escHtml(t("th.perf"))}</span> <span class="sort-arrow" data-arrow="tps"></span></th>
          <th class="r sortable" data-col-cell="release" data-sort="release_desc"${cols.release ? "" : " hidden"}><span>${escHtml(t("th.release"))}</span> <span class="sort-arrow" data-arrow="release"></span></th>
        </tr>`;
    }
  }

  function applyAndRender() {
    updateStaticCountsFromData();
    syncControlsUI();

    if (state.basis === "channel" && state.channelModels === null) {
      if (!state.channelLoading && !state.channelError) ensureChannelData();
      return;
    }

    const base = getBaseDataset();

    const capBase = base.filter((m) => {
      if (state.selectedVendors.size > 0 && !state.selectedVendors.has(m.sourceKey)) return false;
      if (state.view === "catalog" && state.minContext > 0 && m.contextWindow < state.minContext) return false;
      if (state.search) {
        const tokens = state.search.toLowerCase().trim().split(/\s+/).filter(Boolean);
        for (const tok of tokens) {
          if (!m.searchBlob.includes(tok)) return false;
        }
      }
      return true;
    });
    for (const cap of getViewCapKeys()) {
      const cntEl = $(`[data-cap-cnt="${cap}"]`);
      if (cntEl) {
        let c = 0;
        for (const m of capBase) if (m.flags[cap]) c++;
        cntEl.textContent = String(c);
      }
    }

    const nonVendorMatches = base.filter(matchesNonVendorFilters);
    const vendorCounts = new Map();
    const vendorNames = new Map();
    for (const m of base) {
      if (!vendorNames.has(m.sourceKey)) vendorNames.set(m.sourceKey, getSourceDisplayName(m.sourceKey, m.basis));
    }
    for (const m of nonVendorMatches) {
      vendorCounts.set(m.sourceKey, (vendorCounts.get(m.sourceKey) || 0) + 1);
    }
    renderVendorList(vendorNames, vendorCounts);

    const filtered = state.selectedVendors.size > 0
      ? nonVendorMatches.filter((m) => state.selectedVendors.has(m.sourceKey))
      : nonVendorMatches;

    state.filtered = sortModels(filtered);

    renderActiveChips();
    renderTable();
    syncAnimatedIndicators();
  }

  /* ---------- UI Rendering ---------- */

  function syncControlsUI() {
    const isCat = isCatalogView();
    const isSpeech = isSpeechView();
    els.viewCatalog.hidden = !isCat;
    els.viewApi.hidden = isCat;
    els.sidebarFilters.hidden = !isCat;
    els.sheetInner.classList.toggle("api-narrow", !isCat);
    if (state.view === "asr") els.sheetTitle.textContent = t("sheet.asrTitle");
    else if (state.view === "tts") els.sheetTitle.textContent = t("sheet.ttsTitle");
    else if (state.view === "api") els.sheetTitle.textContent = t("sheet.apiTitle");
    else els.sheetTitle.textContent = t("sheet.catalogTitle");

    els.catalogSub.hidden = !isCat;
    els.apiSub.hidden = isCat;
    els.catalogHeadActions.hidden = !isCat;
    els.apiHeadActions.hidden = isCat;

    els.navCatalog.setAttribute("aria-current", state.view === "catalog" ? "page" : "false");
    if (els.navAsr) els.navAsr.setAttribute("aria-current", state.view === "asr" ? "page" : "false");
    if (els.navTts) els.navTts.setAttribute("aria-current", state.view === "tts" ? "page" : "false");
    els.navApi.setAttribute("aria-current", state.view === "api" ? "page" : "false");

    els.btnViewSwitch.setAttribute("data-target", isCat ? "api" : "catalog");
    els.btnViewSwitchLabel.textContent = isCat ? t("btn.switchToApi") : t("btn.switchToCatalog");
    if (els.iconSwitchApi) els.iconSwitchApi.toggleAttribute("hidden", !isCat);
    if (els.iconSwitchCatalog) els.iconSwitchCatalog.toggleAttribute("hidden", isCat);

    // Hide LLM-only sidebar sections on ASR/TTS views
    if (els.sbMinContext) els.sbMinContext.hidden = isSpeech;
    if (els.colToggles) {
      $$("[data-col-row]", els.colToggles).forEach((row) => {
        const col = row.getAttribute("data-col-row");
        row.hidden = isSpeech && col !== "release";
      });
    }

    // Basis segmented
    $$("[data-basis]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-basis") === state.basis ? "true" : "false");
    });
    els.legacyToggleRow.hidden = state.basis === "channel";
    els.chkIncludeLegacy.checked = state.includeLegacy;
    els.vendorSectionTitle.textContent = state.basis === "channel" ? t("sb.vendorsChannel") : t("sb.vendorsOfficial");

    // View-specific capability pills, scope tabs, and table headers
    renderCapChips();
    renderScopeTabs();
    renderTableHead();

    // Context floor pills
    $$("#ctx-pills .ctx-pill").forEach((btn) => {
      const v = Number(btn.getAttribute("data-ctx")) || 0;
      btn.setAttribute("aria-pressed", v === state.minContext ? "true" : "false");
    });

    // Currency segmented
    $$("[data-currency]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-currency") === state.currency ? "true" : "false");
    });

    // Custom sort dropdown menu & table header arrows
    const sortOptions = getSortOptions();
    const sortMenuVal = sortOptions.some((o) => o.value === state.sort) ? state.sort : "release_desc";
    renderSelectMenu(els.sortMenu, els.sortTriggerText, sortOptions, sortMenuVal);
    if (state.sort === "id_desc") els.sortTriggerText.textContent = isEn() ? "Model ID: Z → A" : "模型 ID：Z → A";

    const arrowMap = {
      id_asc: ["id", "↑"],
      id_desc: ["id", "↓"],
      input_asc: ["input", "↑"],
      input_desc: ["input", "↓"],
      output_asc: ["output", "↑"],
      output_desc: ["output", "↓"],
      ctx_desc: ["ctx", "↓"],
      tps_desc: ["tps", "↓"],
      ttfa_asc: ["ttfa", "↑"],
      elo_desc: ["elo", "↓"],
      cps_desc: ["elo", "↓"],
      ttfp_asc: ["speech_lat", "↑"],
      sf_desc: ["speech_lat", "↓"],
      wer_asc: ["wer", "↑"],
      release_desc: ["release", "↓"],
    };
    const activeArrow = arrowMap[state.sort] || [null, ""];
    $$("[data-arrow]").forEach((sp) => {
      sp.textContent = sp.getAttribute("data-arrow") === activeArrow[0] ? activeArrow[1] : "";
    });

    // Reset & badges
    const activeCount = countActiveFilters();
    els.btnResetFilters.hidden = activeCount === 0;
    els.btnVendorsClear.hidden = state.selectedVendors.size === 0;
    els.reopenFilterBadge.hidden = activeCount === 0;
    els.reopenFilterBadge.textContent = String(activeCount);

    const hasSearch = Boolean(state.search);
    els.searchClear.hidden = !hasSearch;
    els.searchKbd.hidden = hasSearch;
  }

  function renderVendorList(vendorNames, vendorCounts) {
    const q = state.vendorSearch.trim().toLowerCase();
    const items = Array.from(vendorNames.entries()).map(([id, name]) => ({
      id,
      name,
      count: vendorCounts.get(id) || 0,
      checked: state.selectedVendors.has(id),
    }));

    items.sort((a, b) => {
      if (a.checked !== b.checked) return a.checked ? -1 : 1;
      if (a.count !== b.count) return b.count - a.count;
      return a.name.localeCompare(b.name);
    });

    const filtered = q
      ? items.filter((v) => v.name.toLowerCase().includes(q) || v.id.toLowerCase().includes(q))
      : items;

    if (!filtered.length) {
      els.vendorList.innerHTML = `<div style="padding:8px 6px;font-size:12.5px;color:var(--faint);">${escHtml(t("sb.noVendorMatch"))}</div>`;
      return;
    }

    els.vendorList.innerHTML = filtered.map((v) => {
      const iconSlug = VENDOR_ICON_MAP[v.id];
      const iconHtml = iconSlug
        ? `<img class="v-icon-sm" src="./site/icons/${escHtml(iconSlug)}.svg" alt="" width="16" height="16" />`
        : "";
      return `
      <label class="check-row" style="${v.count === 0 && !v.checked ? "opacity:0.48;" : ""}">
        <span class="check-row-left">
          <input class="chk" type="checkbox" data-vendor-id="${escHtml(v.id)}" ${v.checked ? "checked" : ""} />
          ${iconHtml}
          <span class="lbl" title="${escHtml(v.name)}">${escHtml(v.name)}</span>
        </span>
        <span class="cnt num">${v.count}</span>
      </label>
    `;
    }).join("");
  }

  function renderActiveChips() {
    const chips = [];
    if (state.search.trim()) chips.push({ label: isEn() ? `Search: ${state.search.trim()}` : `搜索：${state.search.trim()}`, action: "clear_search" });
    if (state.basis === "channel") chips.push({ label: isEn() ? "Basis: Channel Quotes" : "口径：第三方渠道价", action: "clear_basis" });
    else if (state.includeLegacy) chips.push({ label: t("sb.includeLegacy"), action: "clear_legacy" });
    for (const cap of state.caps) chips.push({ label: isEn() ? `Cap: ${t("cap." + cap)}` : `能力：${t("cap." + cap)}`, action: `cap:${cap}` });
    if (state.minContext > 0) chips.push({ label: isEn() ? `Context ≥ ${formatContext(state.minContext)}` : `上下文 ≥ ${formatContext(state.minContext)}`, action: "clear_ctx" });
    for (const vid of state.selectedVendors) {
      const label = getSourceDisplayName(vid, state.basis);
      const prefix = state.basis === "channel" ? (isEn() ? "Channel: " : "渠道：") : (isEn() ? "Vendor: " : "厂商：");
      chips.push({ label: `${prefix}${label}`, action: `vendor:${vid}` });
    }

    if (!chips.length) {
      els.activeChips.hidden = true;
      els.activeChips.innerHTML = "";
      return;
    }

    const rmPrefix = isEn() ? "Remove filter " : "移除筛选 ";
    const clearAllTxt = isEn() ? "Clear all" : "清除全部";
    els.activeChips.hidden = false;
    els.activeChips.innerHTML = chips.map((c) => `
      <span class="active-chip">
        <span>${escHtml(c.label)}</span>
        <button type="button" data-chip-rm="${escHtml(c.action)}" aria-label="${escHtml(rmPrefix + c.label)}">×</button>
      </span>
    `).join("") + `<button type="button" class="sb-reset" data-chip-rm="all" style="margin-left:4px;">${escHtml(clearAllTxt)}</button>`;
  }

  function renderSkeletonRows() {
    const cols = state.columns;
    els.emptyState.hidden = true;
    els.listFooter.hidden = true;
    els.catalogTbody.innerHTML = Array.from({ length: 5 }, (_, i) => `
      <tr class="skel-row">
        <td></td>
        <td><div class="skel-bar" style="width:${180 + (i % 3) * 32}px"></div></td>
        <td><div class="skel-bar" style="width:64px;margin-left:auto"></div></td>
        <td><div class="skel-bar" style="width:64px;margin-left:auto"></div></td>
        <td ${cols.cache ? "" : "hidden"}><div class="skel-bar" style="width:76px;margin-left:auto"></div></td>
        <td ${cols.context ? "" : "hidden"}><div class="skel-bar" style="width:80px;margin-left:auto"></div></td>
        <td ${cols.caps ? "" : "hidden"}><div class="skel-bar" style="width:110px"></div></td>
        <td ${cols.perf ? "" : "hidden"}><div class="skel-bar" style="width:60px;margin-left:auto"></div></td>
        <td ${cols.release ? "" : "hidden"}><div class="skel-bar" style="width:72px;margin-left:auto"></div></td>
      </tr>
    `).join("");
  }

  function renderPriceCell(m, field) {
    if (m.isOpenWeights) {
      if (field === "input") {
        const lbl = formatOpenWeightsLabel(m);
        const lic = formatOpenWeightsLicense(m);
        const sub = lic
          ? `${lic} · ${isEn() ? "Local" : "本地自部署"}`
          : (isEn() ? "Local · No cloud API" : "无云 API · 自部署");
        return `<div class="price-main" style="color:var(--accent);font-size:13px;">${escHtml(lbl)}</div><div class="price-sub">${escHtml(sub)}</div>`;
      }
      if (field === "output") {
        return `<div class="price-sub">${isEn() ? "No cloud API" : "无官方云 API"}</div>`;
      }
      return `${DASH_HTML}`;
    }
    if (m.isNonToken && field !== "input") {
      return `${DASH_HTML}`;
    }
    const resolved = resolvePriceField(m.pricing, field, state.currency);
    if (!resolved.text) return `${DASH_HTML}`;
    if (m.isNonToken && field === "input") {
      const unitShort = formatUnitShort(m.pricingUnit);
      let subText = resolved.sub || "";
      if (m.pricingUnit === "per_second" || m.pricingUnit === "per_minute") {
        const perHr = resolvePriceField(m.pricing, "per_hour", state.currency);
        if (perHr.text) subText = `≈ ${perHr.text}${isEn() ? "/hr" : "/小时"}`;
      } else if (m.pricingUnit === "per_1k_chars" || m.pricingUnit === "per_10k_chars") {
        const per1M = resolvePriceField(m.pricing, "per_1m_chars", state.currency);
        if (per1M.text) subText = `≈ ${per1M.text}${isEn() ? "/1M chars" : "/百万字"}`;
      } else if (m.pricingUnit === "per_1k_utf8_bytes") {
        const per1M = resolvePriceField(m.pricing, "per_1m_utf8_bytes", state.currency);
        if (per1M.text) subText = `≈ ${per1M.text}${isEn() ? "/1M B" : "/1M 字节"}`;
      }
      return `<div class="price-main mono">${escHtml(resolved.text)}<span class="price-unit-tag">${escHtml(unitShort)}</span></div>${subText ? `<div class="price-sub mono">${escHtml(subText)}</div>` : ""}`;
    }
    const offpeakText = resolveOffpeakPrice(m.pricing, field, state.currency);
    let subHtml = "";
    if (offpeakText) subHtml = `<div class="price-sub offpeak mono">${isEn() ? "Off-peak" : "谷时"} ${escHtml(offpeakText)}</div>`;
    else if (resolved.sub) subHtml = `<div class="price-sub mono">${escHtml(resolved.sub)}</div>`;
    return `<div class="price-main mono">${escHtml(resolved.text)}</div>${subHtml}`;
  }

  function renderCacheCell(m) {
    const cr = resolvePriceField(m.pricing, "cache_read", state.currency).text;
    const cw = resolvePriceField(m.pricing, "cache_write", state.currency).text;
    if (!cr && !cw) return `${DASH_HTML}`;
    const rLbl = isEn() ? "R" : "读";
    const wLbl = isEn() ? "W" : "写";
    const readHtml = cr ? `<div class="cache-main mono">${rLbl} ${escHtml(cr)}</div>` : `<div class="cache-main dash">${rLbl} ${DASH}</div>`;
    const writeHtml = cw ? `<div class="price-sub mono">${wLbl} ${escHtml(cw)}</div>` : "";
    return `${readHtml}${writeHtml}`;
  }

  function renderSpeechListPriceCell(m) {
    if (m.isOpenWeights) {
      const lbl = formatOpenWeightsLabel(m);
      const sub = isEn() ? "Local · No cloud API" : "无云 API · 本地自部署";
      return `<div class="price-main" style="color:var(--accent);font-size:13px;">${escHtml(lbl)}</div><div class="price-sub">${escHtml(sub)}</div>`;
    }
    if (!m.isNonToken) {
      const pIn = resolvePriceField(m.pricing, "input", state.currency);
      const pOut = resolvePriceField(m.pricing, "output", state.currency);
      if (!pIn.text && !pOut.text) return `${DASH_HTML}`;
      const inLbl = isEn() ? "In" : "入";
      const outLbl = isEn() ? "Out" : "出";
      const main = pIn.text ? `${pIn.text}${pOut.text ? ` / ${pOut.text}` : ""}` : pOut.text;
      const sub = pIn.text && pOut.text
        ? `${inLbl} / ${outLbl} · ${isEn() ? "per 1M tok" : "每 1M tok"}`
        : (isEn() ? "per 1M tok" : "每 1M tok");
      return `<div class="price-main mono">${escHtml(main)}</div><div class="price-sub mono">${escHtml(sub)}</div>`;
    }
    const resolved = resolvePriceField(m.pricing, "input", state.currency);
    if (!resolved.text) return `${DASH_HTML}`;
    const unitShort = formatUnitShort(m.pricingUnit);
    return `<div class="price-main mono">${escHtml(resolved.text)}<span class="price-unit-tag">${escHtml(unitShort)}</span></div>${resolved.sub ? `<div class="price-sub mono">${escHtml(resolved.sub)}</div>` : ""}`;
  }

  function renderSpeechEquivPriceCell(m) {
    if (m.isOpenWeights) {
      const lic = formatOpenWeightsLicense(m);
      const main = lic || (isEn() ? "Self-Hosted" : "免费权重");
      const sub = isEn() ? "Free open weights" : "开源免费自部署";
      return `<div class="price-main mono" style="font-size:12.5px;color:var(--muted);">${escHtml(main)}</div><div class="price-sub">${escHtml(sub)}</div>`;
    }
    if (!m.isNonToken) {
      const est = m.pricing && m.pricing.extended && m.pricing.extended.estimated_per_minute;
      if (est) {
        return `<div class="price-main mono" style="font-size:12.5px;color:var(--muted);">${escHtml(est)}</div><div class="price-sub">${isEn() ? "Token-billed" : "按 Token 估算"}</div>`;
      }
      return `<div class="price-sub">${isEn() ? "Token-billed" : "Token 计费"}</div>`;
    }
    if (state.view === "asr") {
      if (m.pricingUnit === "per_second" || m.pricingUnit === "per_minute" || m.pricingUnit === "per_hour") {
        const hr = resolvePriceField(m.pricing, "per_hour", state.currency);
        if (hr.text) {
          return `<div class="price-main mono">${escHtml(hr.text)}<span class="price-unit-tag">${isEn() ? "/hr" : "/小时"}</span></div>${hr.sub ? `<div class="price-sub mono">${escHtml(hr.sub)}</div>` : ""}`;
        }
      }
      if (m.pricingUnit === "per_1k_utf8_bytes" || m.pricingUnit === "per_1m_utf8_bytes") {
        const b1m = resolvePriceField(m.pricing, "per_1m_utf8_bytes", state.currency);
        if (b1m.text) {
          return `<div class="price-main mono">${escHtml(b1m.text)}<span class="price-unit-tag">${isEn() ? "/1M B" : "/1M 字节"}</span></div>`;
        }
      }
      return `${DASH_HTML}`;
    }
    // TTS normalized equivalent
    if (m.pricingUnit === "per_1k_chars" || m.pricingUnit === "per_10k_chars" || m.pricingUnit === "per_1m_chars") {
      const c1m = resolvePriceField(m.pricing, "per_1m_chars", state.currency);
      if (c1m.text) {
        return `<div class="price-main mono">${escHtml(c1m.text)}<span class="price-unit-tag">${isEn() ? "/1M ch" : "/百万字"}</span></div>${c1m.sub ? `<div class="price-sub mono">${escHtml(c1m.sub)}</div>` : ""}`;
      }
    } else if (m.pricingUnit === "per_1k_utf8_bytes" || m.pricingUnit === "per_1m_utf8_bytes") {
      const b1m = resolvePriceField(m.pricing, "per_1m_utf8_bytes", state.currency);
      if (b1m.text) {
        return `<div class="price-main mono">${escHtml(b1m.text)}<span class="price-unit-tag">${isEn() ? "/1M B" : "/1M 字节"}</span></div>${b1m.sub ? `<div class="price-sub mono">${escHtml(b1m.sub)}</div>` : ""}`;
      }
    }
    return `${DASH_HTML}`;
  }

  function renderAsrLatencyCell(m) {
    const srcPill = renderBenchSourcePill(m.speechLatencySource);
    if (m.ttfpMs !== null || m.finalLatencyMs !== null) {
      const mainMs = m.ttfpMs !== null ? formatMsCompact(m.ttfpMs) : formatMsCompact(m.finalLatencyMs);
      const mainLbl = m.ttfpMs !== null ? (isEn() ? "TTFP" : "首字") : (isEn() ? "Final" : "定稿");
      const subParts = [];
      if (m.ttfpMs !== null && m.finalLatencyMs !== null) {
        subParts.push(`${isEn() ? "Final" : "定稿"} ${formatMsCompact(m.finalLatencyMs)}`);
      }
      return `
        <div class="speech-metric-row"><span class="price-main mono">${escHtml(mainMs)}</span>${srcPill}</div>
        <div class="speech-metric-sub mono">${escHtml(subParts.length ? subParts.join(" · ") : mainLbl)}</div>`;
    }
    if (m.speedFactor !== null) {
      return `
        <div class="speech-metric-row"><span class="price-main mono">${trimDecimal(m.speedFactor.toFixed(1))}×</span>${srcPill}</div>
        <div class="speech-metric-sub">${isEn() ? "Batch Speed Factor" : "离线处理倍速"}</div>`;
    }
    return `${DASH_HTML}`;
  }

  function renderAsrWerCell(m) {
    if (m.speechWer === null) return `${DASH_HTML}`;
    const goodCls = m.speechWer <= 2.5 ? " wer-good" : "";
    const wSrc = m.speechWerSource || m.speechPerfSource;
    const srcPill = renderBenchSourcePill(wSrc);
    let subLbl = isEn() ? "AA-WER" : "离线 WER";
    if (wSrc === "hf-open-asr") {
      subLbl = isEn() ? "Open ASR Avg" : "开源 8 集平均";
    } else if (wSrc === "cekura") {
      subLbl = isEn() ? "Cekura Avg WER" : "Cekura 双集均 WER";
    } else if (m.speechPerf && m.speechPerf.streaming_wer_percent !== undefined && m.speechPerf.wer_percent === undefined) {
      subLbl = isEn() ? "Streaming WER" : "流式 WER";
    }
    return `
      <div class="speech-metric-row"><span class="price-main mono${goodCls}">${trimDecimal(m.speechWer.toFixed(2))}%</span>${srcPill}</div>
      <div class="speech-metric-sub">${escHtml(subLbl)}</div>`;
  }

  function renderTtsTtfaCell(m) {
    if (m.ttfaMs === null) return `${DASH_HTML}`;
    const srcPill = renderBenchSourcePill(m.speechLatencySource);
    const fastCls = m.ttfaMs <= 250 ? " wer-good" : "";
    let subTxt = isEn() ? "Median TTFA" : "首字中位延迟";
    if (m.ttfaP90Ms !== null) {
      subTxt = `P90 ${formatMsCompact(m.ttfaP90Ms)}`;
    } else if (m.speechLatencySource === "cekura" && m.speechPerf && m.speechPerf.latency_type === "non-streaming") {
      subTxt = isEn() ? "Non-streaming" : "非流式中位延迟";
    }
    return `
      <div class="speech-metric-row"><span class="price-main mono${fastCls}">${escHtml(formatMsCompact(m.ttfaMs))}</span>${srcPill}</div>
      <div class="speech-metric-sub mono">${escHtml(subTxt)}</div>`;
  }

  function renderTtsEloSpeedCell(m) {
    if (m.speechElo === null && m.charsPerSec === null) return `${DASH_HTML}`;
    const eloSrc = m.speechEloSource || "artificial-analysis";
    const srcPill = renderBenchSourcePill(m.speechElo !== null ? eloSrc : "artificial-analysis");
    if (m.speechElo !== null) {
      const arenaLbl = eloSrc === "tts-arena-v2" ? "TTS Arena V2" : "Speech Arena Elo";
      const subTxt = m.charsPerSec !== null ? `${Math.round(m.charsPerSec)} char/s` : arenaLbl;
      return `
        <div class="speech-metric-row"><span class="price-main speech-elo-main mono">Elo ${Math.round(m.speechElo)}</span>${srcPill}</div>
        <div class="speech-metric-sub mono">${escHtml(subTxt)}</div>`;
    }
    return `
      <div class="speech-metric-row"><span class="price-main mono">${Math.round(m.charsPerSec)} char/s</span>${srcPill}</div>
      <div class="speech-metric-sub">${isEn() ? "Throughput" : "生成速率"}</div>`;
  }

  function renderSpeechModeTags(m) {
    const tags = [];
    if (state.view === "asr") {
      if (m.isStreamingSpeech) tags.push(`<span class="cap-tag hl">${isEn() ? "Streaming" : "实时流式"}</span>`);
      else tags.push(`<span class="cap-tag">${isEn() ? "Batch" : "离线转写"}</span>`);
    } else if (state.view === "tts") {
      if (m.flags.progressive) tags.push(`<span class="cap-tag hl">${isEn() ? "Streaming" : "流式首包"}</span>`);
    }
    if (m.isOpenWeights) tags.push(`<span class="cap-tag hl">${escHtml(formatOpenWeightsLabel(m))}</span>`);
    else if (!m.isNonToken) tags.push(`<span class="cap-tag">Token</span>`);
    else if (m.flags.bill_duration) tags.push(`<span class="cap-tag">${isEn() ? "Duration" : "按时长"}</span>`);
    else if (m.flags.bill_chars) tags.push(`<span class="cap-tag">${isEn() ? "Chars" : "按字符"}</span>`);
    else if (m.flags.bill_bytes) tags.push(`<span class="cap-tag">UTF-8</span>`);
    return tags.length ? `<div class="caps-wrap">${tags.join("")}</div>` : `${DASH_HTML}`;
  }

  function renderTable() {
    const total = state.filtered.length;
    const kindWordZh = state.view === "asr" ? "ASR 模型" : (state.view === "tts" ? "TTS 模型" : "LLM 模型");
    const kindWordEn = state.view === "asr" ? "ASR models" : (state.view === "tts" ? "TTS models" : "LLM models");
    if (isEn()) {
      const basisName = state.basis === "channel" ? `channel ${kindWordEn}` : (state.includeLegacy ? `official ${kindWordEn} (incl. legacy)` : `active official ${kindWordEn}`);
      els.resultSummary.innerHTML = `<strong>${total}</strong> ${basisName} matched`;
    } else {
      const basisName = state.basis === "channel" ? `第三方渠道 ${kindWordZh}` : (state.includeLegacy ? `官方 ${kindWordZh}（含已下架）` : `在售官方 ${kindWordZh}`);
      els.resultSummary.innerHTML = `共匹配 <strong>${total}</strong> 个${basisName}`;
    }

    if (total === 0) {
      els.catalogTbody.innerHTML = "";
      els.emptyMsg.textContent = t("empty.default");
      els.emptyState.hidden = false;
      els.listFooter.hidden = true;
      return;
    }

    els.emptyState.hidden = true;
    const visibleSlice = state.filtered.slice(0, state.limit);
    const cols = state.columns;
    const copyTxt = t("btn.copy");
    const copyTitle = t("drawer.copyId");
    const outPrefix = isEn() ? "Out" : "输出";
    const authorPrefix = isEn() ? "by " : "作者 ";
    const cmpAriaPrefix = isEn() ? "Compare " : "加入对比 ";

    const rowsHtml = visibleSlice.map((m) => {
      const checked = state.compareMap.has(m.key);
      const selected = state.activeDrawerKey === m.key;
      const displaySrcName = getSourceDisplayName(m.sourceKey, m.basis);
      const badgeHtml = renderVendorBadgeHtml(m.sourceKey, displaySrcName, m.publisher, m.basis);

      const metaBits = [`<span class="vendor-name-txt">${escHtml(displaySrcName)}</span>`];
      if (m.basis === "channel" && m.publisher) {
        metaBits.push(`<span class="meta-sep">·</span><span>${escHtml(authorPrefix + m.publisher)}</span>`);
      } else if (m.displayName && m.displayName.toLowerCase() !== m.modelId.toLowerCase() && !m.displayName.toLowerCase().includes(m.modelId.toLowerCase())) {
        metaBits.push(`<span class="meta-sep">·</span><span title="${escHtml(m.displayName)}">${escHtml(m.displayName)}</span>`);
      }
      if (m.releaseDate) {
        metaBits.push(`<span class="meta-sep">·</span><span class="meta-date mono">${escHtml(formatDateShort(m.releaseDate))}</span>`);
      }
      if (m.flags.offpeak) metaBits.push(`<span class="status-tag offpeak">${isEn() ? "Off-Peak" : "分时优惠"}</span>`);
      if (m.isLegacy) metaBits.push(`<span class="status-tag legacy">${isEn() ? "Legacy" : "已下架"}</span>`);
      else if (m.isStale) metaBits.push(`<span class="status-tag stale">${isEn() ? "Stale" : "待复核"}</span>`);

      const relHtml = m.releaseDate
        ? `<span class="mono" style="font-size:13px;color:var(--muted);">${escHtml(formatDateShort(m.releaseDate))}</span>`
        : `${DASH_HTML}`;

      const modelCellHtml = `
          <td class="col-cmp">
            <input class="chk cmp-box" type="checkbox" data-cmp-key="${escHtml(m.key)}" ${checked ? "checked" : ""} aria-label="${escHtml(cmpAriaPrefix + m.modelId)}" />
          </td>
          <td class="model-cell">
            <div class="model-flex">
              ${badgeHtml}
              <div class="model-info">
                <div class="model-id-row">
                  <span class="model-id mono" title="${escHtml(m.modelId)}">${escHtml(m.modelId)}</span>
                  <button class="quick-copy" type="button" data-copy-id="${escHtml(m.modelId)}" title="${escHtml(copyTitle)}">${escHtml(copyTxt)}</button>
                </div>
                <div class="model-meta">${metaBits.join("")}</div>
              </div>
            </div>
          </td>`;

      if (state.view === "asr") {
        return `
        <tr data-model-key="${escHtml(m.key)}" class="${selected ? "is-selected" : ""}">
          ${modelCellHtml}
          <td class="r" data-col-cell="speech_price">${renderSpeechListPriceCell(m)}</td>
          <td class="r" data-col-cell="speech_equiv">${renderSpeechEquivPriceCell(m)}</td>
          <td class="r" data-col-cell="speech_latency">${renderAsrLatencyCell(m)}</td>
          <td class="r" data-col-cell="speech_quality">${renderAsrWerCell(m)}</td>
          <td data-col-cell="speech_mode">${renderSpeechModeTags(m)}</td>
          <td class="r" data-col-cell="release" ${cols.release ? "" : "hidden"}>${relHtml}</td>
        </tr>`;
      }

      if (state.view === "tts") {
        return `
        <tr data-model-key="${escHtml(m.key)}" class="${selected ? "is-selected" : ""}">
          ${modelCellHtml}
          <td class="r" data-col-cell="speech_price">${renderSpeechListPriceCell(m)}</td>
          <td class="r" data-col-cell="speech_equiv">${renderSpeechEquivPriceCell(m)}</td>
          <td class="r" data-col-cell="speech_latency">${renderTtsTtfaCell(m)}</td>
          <td class="r" data-col-cell="speech_quality">${renderTtsEloSpeedCell(m)}</td>
          <td data-col-cell="speech_mode">${renderSpeechModeTags(m)}</td>
          <td class="r" data-col-cell="release" ${cols.release ? "" : "hidden"}>${relHtml}</td>
        </tr>`;
      }

      const ctxMain = formatContext(m.contextWindow);
      const maxOut = formatContext(m.maxOutput);
      const ctxHtml = ctxMain
        ? `<div class="ctx-main mono">${escHtml(ctxMain)}</div>${maxOut ? `<div class="ctx-sub mono">${outPrefix} ${escHtml(maxOut)}</div>` : ""}`
        : `${DASH_HTML}`;

      const capsHtml = m.capsList.length
        ? `<div class="caps-wrap">${m.capsList.slice(0, 4).map((c) => `<span class="cap-tag${c === "reasoning" ? " hl" : ""}">${escHtml(formatRowCap(c))}</span>`).join("")}</div>`
        : `${DASH_HTML}`;

      let perfHtml = `${DASH_HTML}`;
      if (m.tps !== null || m.ttft !== null) {
        const pct = m.tps !== null ? Math.max(12, Math.min(100, Math.round((Math.sqrt(m.tps) / Math.sqrt(400)) * 100))) : 0;
        const effLbl = m.perfEffort ? formatEffortLabel(m.perfEffort, m.perfEffortLabel) : "";
        const tierCount = m.perfEfforts.length;
        const effTitle = effLbl
          ? (isEn()
            ? `${tierCount > 1 ? `Lowest TTFT effort: ${effLbl} (${tierCount} tiers — click for chart)` : `Measured effort: ${effLbl}`}`
            : `${tierCount > 1 ? `最低 TTFT 档位：${effLbl} · 共 ${tierCount} 个档位，点击查看图表` : `AA 实测档位：${effLbl}`}`)
          : "";
        const effPill = effLbl
          ? `<span class="effort-pill mono ${effortToneClass(m.perfEffort)}" title="${escHtml(effTitle)}">${escHtml(effLbl)}</span>`
          : "";
        const perfSrcPill = (m.perfSource && m.perfSource !== "artificial-analysis") ? renderBenchSourcePill(m.perfSource) : "";
        const ttftRow = m.ttft !== null
          ? `<div class="perf-ttft-row"><span class="price-sub mono">TTFT ${formatSecondsCompact(m.ttft)}</span>${effPill}${perfSrcPill}</div>`
          : ((effPill || perfSrcPill) ? `<div class="perf-ttft-row">${effPill}${perfSrcPill}</div>` : "");
        perfHtml = `
          <div class="perf-wrap">
            ${m.tps !== null ? `<div class="price-main mono">${trimDecimal(m.tps.toFixed(1))} tok/s</div><div class="perf-bar-track"><div class="perf-bar-fill" style="width:${pct}%"></div></div>` : ""}
            ${ttftRow}
          </div>`;
      }

      return `
        <tr data-model-key="${escHtml(m.key)}" class="${selected ? "is-selected" : ""}">
          ${modelCellHtml}
          <td class="r" data-col-cell="input">${renderPriceCell(m, "input")}</td>
          <td class="r" data-col-cell="output">${renderPriceCell(m, "output")}</td>
          <td class="r" data-col-cell="cache" ${cols.cache ? "" : "hidden"}>${renderCacheCell(m)}</td>
          <td class="r" data-col-cell="context" ${cols.context ? "" : "hidden"}>${ctxHtml}</td>
          <td data-col-cell="caps" ${cols.caps ? "" : "hidden"}>${capsHtml}</td>
          <td class="r" data-col-cell="perf" ${cols.perf ? "" : "hidden"}>${perfHtml}</td>
          <td class="r" data-col-cell="release" ${cols.release ? "" : "hidden"}>${relHtml}</td>
        </tr>
      `;
    }).join("");

    els.catalogTbody.innerHTML = rowsHtml;

    if (total > visibleSlice.length) {
      const nextChunk = Math.min(PAGE_SIZE, total - visibleSlice.length);
      els.listFooter.hidden = false;
      els.footerCount.textContent = isEn() ? `Showing ${visibleSlice.length} of ${total} models` : `当前显示 ${visibleSlice.length} / ${total} 个模型`;
      els.btnLoadMore.textContent = isEn() ? `Load ${nextChunk} more` : `再加载 ${nextChunk} 条`;
      els.btnLoadMore.hidden = false;
      els.btnShowAll.hidden = false;
    } else if (total > PAGE_SIZE) {
      els.listFooter.hidden = false;
      els.footerCount.textContent = isEn() ? `Showing all ${total} models` : `已全部显示 ${total} 个模型`;
      els.btnLoadMore.hidden = true;
      els.btnShowAll.hidden = true;
    } else {
      els.listFooter.hidden = true;
    }
  }

  /* ---------- Right-Hand Model Detail Drawer ---------- */

  function findModelByKey(key) {
    let found = state.filtered.find((m) => m.key === key);
    if (found) return found;
    found = state.officialModels.find((m) => m.key === key);
    if (found) return found;
    if (state.channelModels) found = state.channelModels.find((m) => m.key === key);
    return found || state.compareMap.get(key) || null;
  }

  function openDetailDrawer(key) {
    const m = findModelByKey(key);
    if (!m) return;
    state.activeDrawerKey = key;

    $$("tr.is-selected", els.catalogTbody).forEach((tr) => tr.classList.remove("is-selected"));
    const targetTr = $(`tr[data-model-key="${CSS.escape(key)}"]`, els.catalogTbody);
    if (targetTr) targetTr.classList.add("is-selected");

    els.drawerTitle.textContent = m.modelId;
    if (els.drawerIcon) {
      const iconSlug = m.basis === "channel"
        ? getVendorIconSlug(m.sourceKey, m.publisher)
        : getVendorIconSlug(m.sourceKey, null);
      if (iconSlug) {
        els.drawerIcon.innerHTML = `<img class="v-logo" src="./site/icons/${escHtml(iconSlug)}.svg" alt="" width="21" height="21" />`;
        els.drawerIcon.hidden = false;
      } else {
        els.drawerIcon.hidden = true;
      }
    }

    const displaySrcName = getSourceDisplayName(m.sourceKey, m.basis);
    const subBits = [
      `<span class="cap-tag">${escHtml(displaySrcName)}</span>`,
      `<span class="cap-tag${m.basis === "official" ? " hl" : ""}">${m.isOpenWeights ? (isEn() ? "Open Weights (Local)" : "开源本地权重") : (m.basis === "official" ? (isEn() ? "Official" : "原厂官方价") : (isEn() ? "Channel Quote" : "第三方渠道参考价"))}</span>`,
    ];
    if (m.publisher && m.publisher !== m.sourceKey) subBits.push(`<span>${isEn() ? "Author: " : "模型作者："}${escHtml(m.publisher)}</span>`);
    if (m.modelType === "asr") subBits.push(`<span class="status-tag asr">ASR</span>`);
    else if (m.modelType === "tts") subBits.push(`<span class="status-tag tts">TTS</span>`);
    if (m.releaseDate) subBits.push(`<span class="mono">${isEn() ? "Released " : "发布 "}${escHtml(formatDateShort(m.releaseDate))}</span>`);
    if (m.isLegacy) subBits.push(`<span class="status-tag legacy">${isEn() ? "Legacy" : "已下架"}</span>`);
    if (m.isStale) subBits.push(`<span class="status-tag stale">${isEn() ? "Stale" : "待复核"}</span>`);
    els.drawerSub.innerHTML = subBits.join("");

    const pIn = resolvePriceField(m.pricing, "input", state.currency);
    const pOut = resolvePriceField(m.pricing, "output", state.currency);
    const pCR = resolvePriceField(m.pricing, "cache_read", state.currency);
    const pCW = resolvePriceField(m.pricing, "cache_write", state.currency);

    const opIn = m.flags.offpeak ? resolveOffpeakPriceField(m.pricing, "input", state.currency) : null;
    const opOut = m.flags.offpeak ? resolveOffpeakPriceField(m.pricing, "output", state.currency) : null;
    const opCR = m.flags.offpeak ? resolveOffpeakPriceField(m.pricing, "cache_read", state.currency) : null;
    const opCW = m.flags.offpeak ? resolveOffpeakPriceField(m.pricing, "cache_write", state.currency) : null;
    const opTag = isEn() ? "Off-peak" : "谷时";

    const priceCard = (label, res, opRes) => {
      const hasOp = Boolean(opRes && opRes.text);
      const opRow = hasOp
        ? `<div class="detail-offpeak mono"><span class="detail-op-tag">${opTag}</span><span class="detail-op-val">${escHtml(opRes.text)}</span>${opRes.sub ? `<small>${escHtml(opRes.sub)}</small>` : ""}</div>`
        : "";
      return `
      <div class="detail-cell${hasOp ? " has-offpeak" : ""}">
        <div class="detail-k">${label}</div>
        <div class="detail-v mono">${res.text ? escHtml(res.text) : `${DASH_HTML}`}${res.sub ? `<small>${escHtml(res.sub)}</small>` : ""}</div>
        ${opRow}
      </div>`;
    };

    let scheduleFootnoteHtml = "";
    if (m.flags.offpeak) {
      const sched = m.pricing.schedule || {};
      let summaryText = "";
      if (isEn() && Array.isArray(sched.peak_windows) && sched.peak_windows.length) {
        const wins = sched.peak_windows.map((w) => `${w.start}–${w.end}`).join(", ");
        const day = sched.peak_day_mode === "workdays" ? "Workdays " : (sched.peak_day_mode === "everyday" ? "Daily " : "");
        const hol = sched.exclude_holidays ? " (excl. public holidays)" : "";
        summaryText = `${day}${wins}${hol}`;
      } else {
        summaryText = sched.summary || "";
      }
      const bits = [];
      if (summaryText) bits.push(summaryText);
      if (sched.timezone) bits.push(sched.timezone);
      if (sched.exclude_holidays && (!summaryText || !/节假日|holiday/i.test(summaryText))) {
        bits.push(isEn() ? "Excludes public holidays" : "含法定节假日豁免");
      }
      if (bits.length) {
        const prefix = isEn() ? "Peak hours: " : "峰时时段：";
        scheduleFootnoteHtml = `
          <div class="schedule-footnote">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <circle cx="12" cy="12" r="9" />
              <path d="M12 7v5l3 2" />
            </svg>
            <span>${escHtml(prefix + bits.join(" · "))}</span>
          </div>`;
      }
    }

    let calcHtml = "";
    if (m.isNonToken && m.inputUsd !== null) {
      const isDur = m.pricingUnit === "per_second" || m.pricingUnit === "per_minute" || m.pricingUnit === "per_hour";
      const isBytes = m.pricingUnit === "per_1k_utf8_bytes" || m.pricingUnit === "per_1m_utf8_bytes";
      const calcLabel = isDur
        ? (isEn() ? "Audio Duration (minutes)" : "音频时长（分钟）")
        : (isBytes ? (isEn() ? "Input Text Size (K UTF-8 bytes)" : "输入文本量（千 UTF-8 字节）") : (isEn() ? "Input Length (10K characters)" : "输入字数（万字符）"));
      const defaultVal = isDur ? "10" : (isBytes ? "10" : "1");
      const batchNote = isDur ? (isEn() ? "Per 10 Hours" : "每 10 小时音频") : (isBytes ? (isEn() ? "Per 1M UTF-8 Bytes" : "每 1M UTF-8 字节") : (isEn() ? "Per 1M Characters" : "每百万字符"));
      calcHtml = `
        <div class="drawer-section">
          <h3>${isEn() ? "Usage Cost Estimator" : "用量费用试算"}</h3>
          <div class="calc-box">
            <div class="calc-inputs">
              <div class="calc-field" style="grid-column:1 / -1;">
                <label for="calc-usage-qty">${calcLabel}</label>
                <input id="calc-usage-qty" class="mono" type="number" min="0" step="1" value="${defaultVal}" />
              </div>
            </div>
            <div class="calc-summary">
              <div>
                <div class="calc-note">${isEn() ? "Estimated Cost" : "预估费用"}</div>
                <div id="calc-single" class="calc-total mono">${DASH}</div>
              </div>
              <div style="text-align:right;">
                <div class="calc-note">${batchNote}</div>
                <div id="calc-1k" class="mono" style="font-size:14px;font-weight:500;">${DASH}</div>
              </div>
            </div>
          </div>
        </div>`;
    } else if (!m.isNonToken && (m.inputUsd !== null || m.outputUsd !== null)) {
      calcHtml = `
        <div class="drawer-section">
          <h3>${isEn() ? "Per-Call Cost Estimator" : "单次调用费用试算"}</h3>
          <div class="calc-box">
            <div class="calc-inputs">
              <div class="calc-field">
                <label for="calc-in-k">${isEn() ? "Input Tokens (K)" : "输入 Tokens（千 / K）"}</label>
                <input id="calc-in-k" class="mono" type="number" min="0" step="1" value="10" />
              </div>
              <div class="calc-field">
                <label for="calc-out-k">${isEn() ? "Output Tokens (K)" : "输出 Tokens（千 / K）"}</label>
                <input id="calc-out-k" class="mono" type="number" min="0" step="0.5" value="2" />
              </div>
            </div>
            <div class="calc-summary">
              <div>
                <div class="calc-note">${isEn() ? "Estimated Cost / Call" : "预估单次费用"}</div>
                <div id="calc-single" class="calc-total mono">${DASH}</div>
              </div>
              <div style="text-align:right;">
                <div class="calc-note">${isEn() ? "Per 1,000 Calls" : "每 1,000 次调用"}</div>
                <div id="calc-1k" class="mono" style="font-size:14px;font-weight:500;">${DASH}</div>
              </div>
            </div>
          </div>
        </div>`;
    }

    const inModStr = formatModalityList(m.inputMods).join(" / ");
    const outModStr = formatModalityList(m.outputMods).join(" / ");
    const capStr = m.capsList.map(formatRowCap).join(" · ");

    const kvRows = [];
    if (m.displayName && m.displayName !== m.modelId) kvRows.push([isEn() ? "Display Name" : "显示名称", m.displayName]);
    if (Array.isArray(m.raw.aliases) && m.raw.aliases.length) kvRows.push([isEn() ? "Aliases" : "模型别名", m.raw.aliases.join(", ")]);
    if (!m.modelType || m.contextWindow > 0) {
      kvRows.push([isEn() ? "Context Window" : "上下文窗口", formatContext(m.contextWindow) ? `${formatContext(m.contextWindow)} (${m.contextWindow.toLocaleString()} tokens)` : DASH]);
    }
    if (!m.modelType || m.maxOutput > 0) {
      kvRows.push([isEn() ? "Max Output" : "最大输出", formatContext(m.maxOutput) ? `${formatContext(m.maxOutput)} (${m.maxOutput.toLocaleString()} tokens)` : DASH]);
    }
    if (!m.modelType || inModStr) kvRows.push([isEn() ? "Input Modalities" : "输入模态", inModStr || DASH]);
    if (!m.modelType || outModStr) kvRows.push([isEn() ? "Output Modalities" : "输出模态", outModStr || DASH]);
    if (!m.modelType || capStr) kvRows.push([isEn() ? "Capabilities" : "核心能力", capStr || DASH]);
    if (m.specs.open_weights) kvRows.push([isEn() ? "Weights" : "权重开放", isEn() ? "Open Weights" : "开源权重 (Open Weights)"]);
    if (m.specs.reasoning_mode) kvRows.push([isEn() ? "Reasoning Mode" : "思考模式", String(m.specs.reasoning_mode)]);
    if (Array.isArray(m.specs.reasoning_effort) && m.specs.reasoning_effort.length) {
      kvRows.push([isEn() ? "Reasoning Effort" : "推理强度档位", m.specs.reasoning_effort.join(" / ")]);
    }
    kvRows.push([isEn() ? "Native Currency" : "原币种", m.pricing.currency || DASH]);
    kvRows.push([isEn() ? "Billing Unit" : "计费单位", formatUnitLong(m.pricingUnit)]);
    if (m.pricing.extended) {
      if (m.pricing.extended.license) kvRows.push([isEn() ? "License" : "开源协议", formatOpenWeightsLicense(m) || String(m.pricing.extended.license)]);
      if (m.pricing.extended.hf_repo) kvRows.push([isEn() ? "Hugging Face Repo" : "开源模型仓库", String(m.pricing.extended.hf_repo)]);
      if (m.pricing.extended.languages_count) kvRows.push([isEn() ? "Languages" : "支持语种数", `${m.pricing.extended.languages_count}+`]);
      if (m.pricing.extended.estimated_per_minute) kvRows.push([isEn() ? "Est. Per Minute" : "折算约每分钟", String(m.pricing.extended.estimated_per_minute)]);
      if (m.pricing.extended.standard_rate) kvRows.push([isEn() ? "Standard List Rate" : "标准刊例价", String(m.pricing.extended.standard_rate)]);
      if (m.pricing.extended.billing_note) kvRows.push([isEn() ? "Billing Note" : "计费说明", String(m.pricing.extended.billing_note)]);
    }
    if (m.releaseDate) kvRows.push([isEn() ? "Release Date" : "发布日期", formatDateShort(m.releaseDate)]);
    if (m.specs.knowledge_cutoff) kvRows.push([isEn() ? "Knowledge Cutoff" : "知识截止", String(m.specs.knowledge_cutoff)]);
    if (m.pricing.observed_at) kvRows.push([isEn() ? "Price Observed" : "价格核验时间", formatSyncStamp(m.pricing.observed_at)]);
    if (Array.isArray(m.specs.sources) && m.specs.sources.length) kvRows.push([isEn() ? "Spec Sources" : "规格数据来源", m.specs.sources.join(" / ")]);

    const buildPerfKpiCardsHtml = (tier) => {
      const pCards = [];
      const effText = tier.effort ? formatEffortLabel(tier.effort, tier.label) : "";
      const effTagHtml = effText
        ? `<span class="effort-pill mono ${effortToneClass(tier.effort)}">${escHtml(effText)}</span>`
        : "";
      if (typeof tier.output_tps === "number" && tier.output_tps > 0) {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Output Speed" : "输出吞吐速度"}</div><div class="detail-v mono">${trimDecimal(tier.output_tps.toFixed(1))}<small>tok/s</small></div></div>`);
      }
      if (typeof tier.first_token_seconds === "number" && tier.first_token_seconds > 0) {
        pCards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? "Time to First Token (TTFT)" : "首 Token 延迟 (TTFT)"}</span>${effTagHtml}</div><div class="detail-v mono">${trimDecimal(tier.first_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      const hasDistinctAnswer = typeof tier.first_answer_token_seconds === "number" && tier.first_answer_token_seconds > 0 && (
        typeof tier.first_token_seconds !== "number" || Math.abs(tier.first_answer_token_seconds - tier.first_token_seconds) >= 0.05
      );
      if (hasDistinctAnswer) {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "First Answer Token" : "首答案 Token 延迟"}</div><div class="detail-v mono">${trimDecimal(tier.first_answer_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (typeof tier.median_e2e_seconds === "number" && tier.median_e2e_seconds > 0) {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Median E2E Latency" : "中位端到端耗时"}</div><div class="detail-v mono">${trimDecimal(tier.median_e2e_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      return pCards.join("");
    };

    const hasHiddenCoTSignature = (tier) => {
      if (!m.flags.reasoning) return false;
      if (typeof tier.first_token_seconds !== "number" || typeof tier.first_answer_token_seconds !== "number") return false;
      if (tier.effort === "non_reasoning") return false;
      return Math.abs(tier.first_token_seconds - tier.first_answer_token_seconds) < 0.05 && tier.first_token_seconds >= 2;
    };

    const niceLinearScale = (maxVal, targetTicks = 4) => {
      if (!Number.isFinite(maxVal) || maxVal <= 0) return { max: 10, ticks: [0, 5, 10] };
      const rawStep = maxVal / targetTicks;
      const mag = Math.pow(10, Math.floor(Math.log10(rawStep)));
      const step = ([1, 2, 2.5, 5, 10].find((s) => s * mag >= rawStep) || 10) * mag;
      const top = Math.max(step, Math.ceil((maxVal * 1.12) / step) * step);
      const ticks = [];
      for (let v = 0; v <= top + step * 0.01; v += step) ticks.push(+v.toFixed(6));
      return { max: top, ticks };
    };

    const niceLogLatencyScale = (maxVal) => {
      const anchors = [0, 1, 3, 10, 30, 100, 300, 1000, 3000];
      const top = anchors.find((a) => a >= maxVal * 1.08) || Math.ceil(maxVal * 1.1);
      const ticks = anchors.filter((a) => a <= top);
      if (ticks[ticks.length - 1] < top) ticks.push(top);
      // Keep 4–6 clean non-crowded ticks
      const compact = ticks.length > 6 ? ticks.filter((v, i) => i === 0 || i === ticks.length - 1 || i % 2 === 1) : ticks;
      return { max: top, ticks: compact };
    };

    const buildMonotonePath = (pts) => {
      if (!pts.length) return "";
      if (pts.length === 1) return `M${pts[0].x.toFixed(1)},${pts[0].y.toFixed(1)}`;
      if (pts.length === 2) return `M${pts[0].x.toFixed(1)},${pts[0].y.toFixed(1)} L${pts[1].x.toFixed(1)},${pts[1].y.toFixed(1)}`;
      const n = pts.length;
      const dx = [];
      const dy = [];
      const slope = [];
      for (let i = 0; i < n - 1; i++) {
        dx.push(pts[i + 1].x - pts[i].x);
        dy.push(pts[i + 1].y - pts[i].y);
        slope.push(dy[i] / (dx[i] || 1));
      }
      const mTan = new Array(n);
      mTan[0] = slope[0];
      mTan[n - 1] = slope[n - 2];
      for (let i = 1; i < n - 1; i++) {
        if (slope[i - 1] * slope[i] <= 0) mTan[i] = 0;
        else mTan[i] = (slope[i - 1] + slope[i]) / 2;
      }
      for (let i = 0; i < n - 1; i++) {
        if (Math.abs(slope[i]) < 1e-6) {
          mTan[i] = 0;
          mTan[i + 1] = 0;
        } else {
          const a = mTan[i] / slope[i];
          const b = mTan[i + 1] / slope[i];
          const h = Math.hypot(a, b);
          if (h > 3) {
            const t = 3 / h;
            mTan[i] = t * a * slope[i];
            mTan[i + 1] = t * b * slope[i];
          }
        }
      }
      let d = `M${pts[0].x.toFixed(1)},${pts[0].y.toFixed(1)}`;
      for (let i = 0; i < n - 1; i++) {
        const c1x = pts[i].x + dx[i] / 3;
        const c1y = pts[i].y + (mTan[i] * dx[i]) / 3;
        const c2x = pts[i + 1].x - dx[i] / 3;
        const c2y = pts[i + 1].y - (mTan[i + 1] * dx[i]) / 3;
        d += ` C${c1x.toFixed(1)},${c1y.toFixed(1)} ${c2x.toFixed(1)},${c2y.toFixed(1)} ${pts[i + 1].x.toFixed(1)},${pts[i + 1].y.toFixed(1)}`;
      }
      return d;
    };

    const buildEffortChartHtml = (efforts, activeIdx, mode) => {
      const n = efforts.length;
      const tpsVals = efforts.map((e) => e.output_tps).filter((v) => v !== null && v > 0);
      const ttftVals = efforts.map((e) => e.first_token_seconds).filter((v) => v !== null && v > 0);
      const ttfatVals = efforts.map((e) => e.first_answer_token_seconds).filter((v) => v !== null && v > 0);
      const maxTps = tpsVals.length ? Math.max(...tpsVals) : 1;
      const avgTps = tpsVals.length ? tpsVals.reduce((a, b) => a + b, 0) / tpsVals.length : 0;
      const maxTtft = ttftVals.length ? Math.max(...ttftVals) : 1;
      const minTtft = ttftVals.length ? Math.min(...ttftVals) : 1;
      const hasAnyDistinctAnswer = efforts.some((e) => e.first_answer_token_seconds !== null && e.first_token_seconds !== null && e.first_answer_token_seconds > e.first_token_seconds * 1.15);
      const maxLatRaw = hasAnyDistinctAnswer && ttfatVals.length ? Math.max(maxTtft, ...ttfatVals) : maxTtft;
      const useLog = maxLatRaw / Math.max(minTtft, 0.1) >= 8;

      const tpsScale = niceLinearScale(maxTps, 3);
      const latScale = useLog ? niceLogLatencyScale(maxLatRaw) : niceLinearScale(maxLatRaw, 3);

      const W = 436;
      const H = 228;
      const padT = 34;
      const padB = 46;
      const padL = mode === "ttft" ? 44 : 40;
      const padR = mode === "tps" ? 14 : 46;
      const plotW = W - padL - padR;
      const plotH = H - padT - padB;
      const baseY = padT + plotH;
      const slotW = plotW / Math.max(n, 1);
      const barW = Math.max(18, Math.min(38, slotW * 0.44));

      const xCenter = (i) => padL + slotW * (i + 0.5);
      const yTps = (v) => baseY - Math.max(0, Math.min(1, v / tpsScale.max)) * plotH;
      const yLat = (v) => {
        if (v === null || v <= 0) return baseY;
        const frac = useLog
          ? Math.log1p(v) / Math.log1p(latScale.max)
          : v / latScale.max;
        return baseY - Math.max(0, Math.min(1, frac)) * plotH;
      };
      const fmtAxisSec = (v) => (v === 0 ? "0s" : (v >= 10 ? `${Math.round(v)}s` : `${trimDecimal(v.toFixed(1))}s`));
      const uid = `ec-${Math.random().toString(36).slice(2, 7)}`;

      const defs = `
        <defs>
          <linearGradient id="${uid}-tps" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#0d746b" stop-opacity="0.34" />
            <stop offset="100%" stop-color="#0d746b" stop-opacity="0.06" />
          </linearGradient>
          <linearGradient id="${uid}-tps-hi" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#0d746b" stop-opacity="0.56" />
            <stop offset="100%" stop-color="#0d746b" stop-opacity="0.14" />
          </linearGradient>
          <linearGradient id="${uid}-tps-solo" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#0d746b" stop-opacity="0.92" />
            <stop offset="100%" stop-color="#14968b" stop-opacity="0.62" />
          </linearGradient>
          <linearGradient id="${uid}-lat-area" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#1d5fbf" stop-opacity="0.16" />
            <stop offset="100%" stop-color="#1d5fbf" stop-opacity="0.01" />
          </linearGradient>
          <linearGradient id="${uid}-lat-bar" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#1d5fbf" stop-opacity="0.92" />
            <stop offset="100%" stop-color="#4e89e0" stop-opacity="0.62" />
          </linearGradient>
          <linearGradient id="${uid}-lat-heavy" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#d97706" stop-opacity="0.92" />
            <stop offset="100%" stop-color="#f59e0b" stop-opacity="0.58" />
          </linearGradient>
          <linearGradient id="${uid}-ans-area" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#d97706" stop-opacity="0.14" />
            <stop offset="100%" stop-color="#d97706" stop-opacity="0.01" />
          </linearGradient>
        </defs>`;

      // Gridlines & Y-axes
      let gridSvg = "";
      if (mode === "ttft") {
        gridSvg += `<text x="${padL - 6}" y="${padT - 12}" text-anchor="end" class="svg-ax-cap">${useLog ? (isEn() ? "TTFT (log)" : "延迟(对数)") : "TTFT"}</text>`;
        for (const tv of latScale.ticks) {
          const yy = yLat(tv);
          gridSvg += `<line x1="${padL}" x2="${W - padR}" y1="${yy.toFixed(1)}" y2="${yy.toFixed(1)}" class="svg-grid${tv === 0 ? " is-base" : ""}" />`;
          gridSvg += `<text x="${padL - 7}" y="${(yy + 3.5).toFixed(1)}" text-anchor="end" class="svg-ax-tick">${fmtAxisSec(tv)}</text>`;
        }
      } else {
        gridSvg += `<text x="${padL - 6}" y="${padT - 12}" text-anchor="end" class="svg-ax-cap svg-cap-tps">tok/s</text>`;
        for (const tv of tpsScale.ticks) {
          const yy = yTps(tv);
          gridSvg += `<line x1="${padL}" x2="${W - padR}" y1="${yy.toFixed(1)}" y2="${yy.toFixed(1)}" class="svg-grid${tv === 0 ? " is-base" : ""}" />`;
          gridSvg += `<text x="${padL - 7}" y="${(yy + 3.5).toFixed(1)}" text-anchor="end" class="svg-ax-tick">${Math.round(tv)}</text>`;
        }
        if (mode === "both") {
          gridSvg += `<text x="${W - 2}" y="${padT - 14}" text-anchor="end" class="svg-ax-cap svg-cap-lat">${useLog ? (isEn() ? "TTFT (log)" : "TTFT(对数)") : "TTFT"}</text>`;
          for (const tv of latScale.ticks) {
            const yy = yLat(tv);
            gridSvg += `<text x="${W - padR + 7}" y="${(yy + 3.5).toFixed(1)}" text-anchor="start" class="svg-ax-tick svg-tick-lat">${fmtAxisSec(tv)}</text>`;
          }
        }
      }

      // Active column spotlight band
      const activeBandSvg = activeIdx >= 0 && activeIdx < n
        ? `<rect x="${(padL + slotW * activeIdx + 2).toFixed(1)}" y="${padT - 4}" width="${Math.max(8, slotW - 4).toFixed(1)}" height="${(plotH + 4).toFixed(1)}" rx="7" class="svg-active-band" />`
        : "";

      let seriesSvg = "";

      if (mode === "both") {
        // 1. Background TPS columns
        for (let i = 0; i < n; i++) {
          const e = efforts[i];
          if (e.output_tps === null) continue;
          const cx = xCenter(i);
          const yTop = yTps(e.output_tps);
          const bh = Math.max(3, baseY - yTop);
          const isAct = i === activeIdx;
          seriesSvg += `<rect x="${(cx - barW / 2).toFixed(1)}" y="${yTop.toFixed(1)}" width="${barW.toFixed(1)}" height="${bh.toFixed(1)}" rx="5" fill="url(#${uid}-${isAct ? "tps-hi" : "tps"})" stroke="${isAct ? "#0d746b" : "rgba(13,116,107,0.32)"}" stroke-width="${isAct ? 1.5 : 1}" />`;
        }

        // 2. Optional First Answer Token amber dashed curve (visible-CoT models)
        if (hasAnyDistinctAnswer) {
          const ansPts = [];
          for (let i = 0; i < n; i++) {
            const v = efforts[i].first_answer_token_seconds;
            if (v !== null && v > 0) ansPts.push({ i, x: xCenter(i), y: yLat(v), v });
          }
          if (ansPts.length >= 2) {
            const dAns = buildMonotonePath(ansPts);
            const dAnsArea = `${dAns} L${ansPts[ansPts.length - 1].x.toFixed(1)},${baseY.toFixed(1)} L${ansPts[0].x.toFixed(1)},${baseY.toFixed(1)} Z`;
            seriesSvg += `<path d="${dAnsArea}" fill="url(#${uid}-ans-area)" />`;
            seriesSvg += `<path d="${dAns}" fill="none" stroke="#d97706" stroke-width="1.8" stroke-dasharray="4 3" stroke-linecap="round" />`;
          }
          for (const p of ansPts) {
            const isAct = p.i === activeIdx;
            const yLbl = Math.max(padT + 10, p.y - 8);
            seriesSvg += `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="${isAct ? 4.5 : 3.5}" fill="#fff" stroke="#d97706" stroke-width="2" />`;
            seriesSvg += `<text x="${p.x.toFixed(1)}" y="${yLbl.toFixed(1)}" text-anchor="middle" class="svg-val-ans${isAct ? " is-act" : ""}">${formatSecondsCompact(p.v)}</text>`;
          }
        }

        // 3. Foreground TTFT smooth curve + area + nodes + halo value labels
        const latPts = [];
        for (let i = 0; i < n; i++) {
          const v = efforts[i].first_token_seconds;
          if (v !== null && v > 0) latPts.push({ i, x: xCenter(i), y: yLat(v), v });
        }
        if (latPts.length >= 2) {
          const dLat = buildMonotonePath(latPts);
          const dArea = `${dLat} L${latPts[latPts.length - 1].x.toFixed(1)},${baseY.toFixed(1)} L${latPts[0].x.toFixed(1)},${baseY.toFixed(1)} Z`;
          seriesSvg += `<path d="${dArea}" fill="url(#${uid}-lat-area)" />`;
          seriesSvg += `<path d="${dLat}" fill="none" stroke="#1d5fbf" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" />`;
        }
        let labelsSvg = "";
        for (const p of latPts) {
          const isAct = p.i === activeIdx;
          const isFast = p.i === m.perfHeadlineIdx;
          const heavy = p.v >= 30 && !isFast;
          const dotColor = isFast ? "#0d746b" : (heavy ? "#d97706" : "#1d5fbf");
          if (isAct) {
            seriesSvg += `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="9.5" fill="${dotColor}" opacity="0.16" />`;
          }
          seriesSvg += `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="${isAct ? 5.2 : 4.2}" fill="${dotColor}" stroke="#ffffff" stroke-width="2" />`;
          // Place TTFT label cleanly above the dot (or below if a distinct answer node sits immediately above)
          const ansV = efforts[p.i].first_answer_token_seconds;
          const ansAbove = hasAnyDistinctAnswer && ansV !== null && ansV > p.v * 1.15 && (p.y - yLat(ansV)) < 24;
          const lblY = ansAbove ? Math.min(baseY - 4, p.y + 16) : (p.y - 11);
          labelsSvg += `<text x="${p.x.toFixed(1)}" y="${lblY.toFixed(1)}" text-anchor="middle" class="svg-val-lat${isAct ? " is-act" : ""}${heavy ? " is-heavy" : ""}">${formatSecondsCompact(p.v)}</text>`;
        }
        seriesSvg += labelsSvg;
      } else if (mode === "ttft") {
        // Dedicated Latency column chart (with translucent First Answer Token cap if distinct)
        const latPts = [];
        for (let i = 0; i < n; i++) {
          const e = efforts[i];
          const cx = xCenter(i);
          const isAct = i === activeIdx;
          const isFast = i === m.perfHeadlineIdx;
          if (hasAnyDistinctAnswer && e.first_answer_token_seconds !== null && e.first_token_seconds !== null && e.first_answer_token_seconds > e.first_token_seconds * 1.15) {
            const yAns = yLat(e.first_answer_token_seconds);
            const hAns = Math.max(3, baseY - yAns);
            seriesSvg += `<rect x="${(cx - barW / 2).toFixed(1)}" y="${yAns.toFixed(1)}" width="${barW.toFixed(1)}" height="${hAns.toFixed(1)}" rx="5" fill="rgba(217,119,6,0.22)" stroke="rgba(217,119,6,0.6)" stroke-width="1" stroke-dasharray="3 2" />`;
            seriesSvg += `<text x="${cx.toFixed(1)}" y="${Math.max(padT + 9, yAns - 5).toFixed(1)}" text-anchor="middle" class="svg-val-ans${isAct ? " is-act" : ""}">${formatSecondsCompact(e.first_answer_token_seconds)}</text>`;
          }
          if (e.first_token_seconds !== null) {
            const yTop = yLat(e.first_token_seconds);
            const bh = Math.max(4, baseY - yTop);
            const heavy = e.first_token_seconds >= 30 && !isFast;
            const fillRef = heavy ? `url(#${uid}-lat-heavy)` : (isFast ? `url(#${uid}-tps-solo)` : `url(#${uid}-lat-bar)`);
            seriesSvg += `<rect x="${(cx - barW / 2).toFixed(1)}" y="${yTop.toFixed(1)}" width="${barW.toFixed(1)}" height="${bh.toFixed(1)}" rx="5" fill="${fillRef}" opacity="${isAct ? 1 : 0.85}" />`;
            if (!hasAnyDistinctAnswer || e.first_answer_token_seconds === null || e.first_answer_token_seconds <= e.first_token_seconds * 1.15) {
              seriesSvg += `<text x="${cx.toFixed(1)}" y="${Math.max(padT + 9, yTop - 6).toFixed(1)}" text-anchor="middle" class="svg-val-lat${isAct ? " is-act" : ""}${heavy ? " is-heavy" : ""}">${formatSecondsCompact(e.first_token_seconds)}</text>`;
            }
            latPts.push({ x: cx, y: yTop });
          }
        }
      } else {
        // Dedicated Output Speed (tok/s) column chart + dashed mean line
        if (avgTps > 0 && tpsVals.length >= 2) {
          const yAvg = yTps(avgTps);
          seriesSvg += `<line x1="${padL}" x2="${W - padR}" y1="${yAvg.toFixed(1)}" y2="${yAvg.toFixed(1)}" stroke="#0d746b" stroke-width="1" stroke-dasharray="4 3" opacity="0.55" />`;
          seriesSvg += `<text x="${W - padR}" y="${(padT - 14).toFixed(1)}" text-anchor="end" class="svg-avg-lbl">${isEn() ? "mean" : "均值"} ${trimDecimal(avgTps.toFixed(1))} tok/s</text>`;
        }
        for (let i = 0; i < n; i++) {
          const e = efforts[i];
          if (e.output_tps === null) continue;
          const cx = xCenter(i);
          const yTop = yTps(e.output_tps);
          const bh = Math.max(4, baseY - yTop);
          const isAct = i === activeIdx;
          seriesSvg += `<rect x="${(cx - barW / 2).toFixed(1)}" y="${yTop.toFixed(1)}" width="${barW.toFixed(1)}" height="${bh.toFixed(1)}" rx="5" fill="url(#${uid}-tps-solo)" opacity="${isAct ? 1 : 0.78}" />`;
          seriesSvg += `<text x="${cx.toFixed(1)}" y="${Math.max(padT + 9, yTop - 6).toFixed(1)}" text-anchor="middle" class="svg-val-tps${isAct ? " is-act" : ""}">${trimDecimal(e.output_tps.toFixed(1))}</text>`;
        }
      }

      // X-axis raw effort labels + secondary metric + interactive hit columns
      let xAxisSvg = "";
      let hitsSvg = "";
      const maxNameLen = Math.max(...efforts.map((e) => formatEffortLabel(e.effort, e.label).length));
      const xFontCls = n >= 6 || maxNameLen >= 11 ? "svg-x-lbl is-sm" : "svg-x-lbl";
      for (let i = 0; i < n; i++) {
        const e = efforts[i];
        const cx = xCenter(i);
        const isAct = i === activeIdx;
        const isFast = i === m.perfHeadlineIdx;
        const rawName = formatEffortLabel(e.effort, e.label);
        xAxisSvg += `<text x="${cx.toFixed(1)}" y="${(baseY + 17).toFixed(1)}" text-anchor="middle" class="${xFontCls}${isAct ? " is-act" : ""}">${escHtml(rawName)}</text>`;
        const subText = mode === "tps"
          ? (e.first_token_seconds !== null ? formatSecondsCompact(e.first_token_seconds) : "")
          : (e.output_tps !== null ? `${trimDecimal(e.output_tps.toFixed(1))}/s` : "");
        if (subText) {
          xAxisSvg += `<text x="${cx.toFixed(1)}" y="${(baseY + 31).toFixed(1)}" text-anchor="middle" class="svg-x-sub${isFast ? " is-fast" : ""}">${escHtml(subText)}</text>`;
        }
        hitsSvg += `<rect x="${(padL + slotW * i).toFixed(1)}" y="${padT - 8}" width="${slotW.toFixed(1)}" height="${(plotH + padB).toFixed(1)}" fill="transparent" class="svg-hit-col" data-effort-idx="${i}" tabindex="0" role="button" aria-label="${escHtml(rawName)}" />`;
      }

      // Interactive effort pill selector strip underneath
      const pillsHtml = efforts.map((e, i) => {
        const rawName = formatEffortLabel(e.effort, e.label);
        const isAct = i === activeIdx;
        const isFast = i === m.perfHeadlineIdx;
        return `<button type="button" class="effort-chip mono${isAct ? " is-active" : ""}" data-effort-idx="${i}" aria-pressed="${isAct ? "true" : "false"}">${escHtml(rawName)}${isFast ? `<span class="effort-chip-dot" title="${isEn() ? "Lowest TTFT" : "最低 TTFT"}"></span>` : ""}</button>`;
      }).join("");

      const hasHeavyLat = ttftVals.some((v) => v >= 30);
      const legendBits = [];
      if (mode !== "ttft") legendBits.push(`<span class="effort-legend-item"><i class="lg-swatch sw-tps"></i>${isEn() ? "Output Speed (tok/s)" : "输出速度 tok/s"}</span>`);
      if (mode !== "tps") {
        legendBits.push(`<span class="effort-legend-item"><i class="lg-line ${hasHeavyLat ? "ln-lat-dual" : "ln-lat"}"></i>${isEn() ? "TTFT" : "首字延迟 TTFT"}</span>`);
        if (hasAnyDistinctAnswer) {
          legendBits.push(`<span class="effort-legend-item"><i class="lg-line ln-ans"></i>${isEn() ? "First Answer" : "首答案延迟"}</span>`);
        }
        if (useLog) legendBits.push(`<span class="effort-scale-note">${isEn() ? "Log scale" : "对数轴"}</span>`);
      }

      return `
        <div class="effort-svg-stage">
          <svg class="effort-svg" viewBox="0 0 ${W} ${H}" width="100%" role="img" aria-label="${isEn() ? "Multi-effort benchmark chart" : "多思考档位实测速度图表"}">
            ${defs}
            ${activeBandSvg}
            ${gridSvg}
            ${seriesSvg}
            ${xAxisSvg}
            ${hitsSvg}
          </svg>
          <div class="effort-tooltip" id="effort-tooltip" hidden></div>
        </div>
        <div class="effort-chip-strip" role="group" aria-label="${isEn() ? "Select effort tier" : "选择思考档位"}">${pillsHtml}</div>
        <div class="effort-chart-foot">
          <div class="effort-legend">${legendBits.join("")}</div>
          <span class="effort-hint">${isEn() ? "Hover or click tier" : "悬停或点击切换档位"}</span>
        </div>`;
    };

    let perfSection = "";
    if (m.perf && (m.tps !== null || m.ttft !== null || m.perfEfforts.length > 0)) {
      const initialTier = m.perfEfforts.length >= 2 && m.perfHeadlineIdx >= 0
        ? m.perfEfforts[m.perfHeadlineIdx]
        : {
          effort: m.perfEffort,
          label: m.perfEffortLabel,
          output_tps: m.tps,
          first_token_seconds: m.ttft,
          first_answer_token_seconds: m.ttfat,
          median_e2e_seconds: typeof m.perf.median_e2e_seconds === "number" ? m.perf.median_e2e_seconds : null,
        };
      const kpiHtml = buildPerfKpiCardsHtml(initialTier);
      const secBadge = m.perfEfforts.length >= 2
        ? `<span class="perf-tier-badge">${isEn() ? `${m.perfEfforts.length} effort tiers` : `共 ${m.perfEfforts.length} 个档位`}</span>`
        : (m.perfEffort ? `<span class="effort-pill mono ${effortToneClass(m.perfEffort)}">${escHtml(formatEffortLabel(m.perfEffort, m.perfEffortLabel))}</span>` : "");

      const cotNoteHtml = `
        <div id="perf-cot-note" class="perf-cot-note"${hasHiddenCoTSignature(initialTier) ? "" : " hidden"}>
          ${isEn()
            ? "Hidden chain-of-thought: TTFT equals First Answer Token (includes internal reasoning time)."
            : "隐藏思维链模型：首字延迟即首答案延迟（含完整内部思考耗时）。"}
        </div>`;

      const chartCardHtml = m.perfEfforts.length >= 2
        ? `
          <div class="effort-chart-card" id="effort-chart-card">
            <div class="effort-chart-head">
              <span class="effort-chart-title">${isEn() ? "Performance by Effort" : "各档位实测对比"}</span>
              <div class="effort-mode-tabs" role="tablist" aria-label="${isEn() ? "Chart metric" : "图表指标"}">
                <button type="button" class="effort-mode-btn is-active" data-effort-mode="both" role="tab" aria-selected="true">${isEn() ? "Combo" : "综合"}</button>
                <button type="button" class="effort-mode-btn" data-effort-mode="ttft" role="tab" aria-selected="false">TTFT</button>
                <button type="button" class="effort-mode-btn" data-effort-mode="tps" role="tab" aria-selected="false">${isEn() ? "Speed" : "吞吐"}</button>
              </div>
            </div>
            <div id="effort-chart-body">${buildEffortChartHtml(m.perfEfforts, m.perfHeadlineIdx, "both")}</div>
          </div>`
        : "";

      if (kpiHtml || chartCardHtml) {
        const perfTitle = m.perfSource === "openrouter"
          ? (isEn() ? "OpenRouter Live 30m Telemetry" : "OpenRouter 线上 30 分钟实时遥测")
          : (m.perfSource === "artificial-analysis-providers"
            ? (isEn() ? "Artificial Analysis Provider Host Benchmarks" : "Artificial Analysis 按推理商实测性能")
            : (isEn() ? "Artificial Analysis v3 Benchmarks" : "Artificial Analysis v3 实测性能"));
        const extraMetaBits = [];
        if (m.perf.host_name) extraMetaBits.push(`${isEn() ? "Host: " : "实测节点："}${m.perf.host_name}`);
        if (m.perf.provider_name) extraMetaBits.push(`${isEn() ? "Endpoint: " : "路由节点："}${m.perf.provider_name}`);
        if (typeof m.perf.uptime_30m === "number") extraMetaBits.push(`${isEn() ? "30m Uptime: " : "30分可用率："}${trimDecimal(m.perf.uptime_30m.toFixed(1))}%`);
        if (typeof m.perf.latency_p90_seconds === "number") extraMetaBits.push(`TTFT P90: ${formatSecondsCompact(m.perf.latency_p90_seconds)}`);
        perfSection = `
          <div class="drawer-section">
            <div class="perf-sec-head">
              <h3>${perfTitle}</h3>
              ${secBadge}
            </div>
            <div class="detail-grid perf-kpi-grid" id="perf-kpi-grid">${kpiHtml}</div>
            ${cotNoteHtml}
            ${chartCardHtml}
            <div style="margin-top:8px;font-size:12px;color:var(--faint);">
              ${isEn() ? "Source: " : "来源："}${escHtml(m.perf.source || "artificial-analysis")}${extraMetaBits.length ? ` · ${escHtml(extraMetaBits.join(" · "))}` : ""}${m.perf.checked_at ? ` · ${isEn() ? "Sampled " : "采样于 "}${escHtml(formatSyncStamp(m.perf.checked_at))}` : ""}
            </div>
          </div>`;
      }
    }

    const curTag = state.currency === "native" ? t("currency.native") : state.currency;
    const unitLong = formatUnitLong(m.pricingUnit);
    const pricingTitle = m.isOpenWeights
      ? (isEn() ? "Deployment & Pricing (Open Weights · Local)" : "部署与价格说明（开源本地 / 自部署）")
      : (m.flags.offpeak
        ? (isEn() ? `Pricing (${unitLong} · ${curTag} · Peak / Off-Peak)` : `定价（${unitLong} · ${curTag} · 含峰谷分时）`)
        : (isEn() ? `Standard Pricing (${unitLong} · ${curTag})` : `标准定价（${unitLong} · ${curTag}）`));

    let priceCardsHtml = "";
    if (m.isOpenWeights) {
      const ext = m.pricing.extended || {};
      const depTxt = ext.deployment === "on_device"
        ? (isEn() ? "On-Device / Local" : "开源端侧本地运行")
        : (isEn() ? "Open Weights / Self-Hosted" : "开源权重 / 本地自部署");
      const licTxt = formatOpenWeightsLicense(m) || (isEn() ? "Open Weights" : "详见模型仓协议");
      const noteTxt = isEn()
        ? (ext.note_en || "Open weights with no official metered cloud API; excluded from New API import.")
        : (ext.note || "开源权重，无官方云端按量 API（已自动排除出 New API 导入）。");
      const repoHtml = ext.repo_url
        ? `<a href="${escHtml(ext.repo_url)}" target="_blank" rel="noopener noreferrer" style="color:var(--accent);text-decoration:underline;font-size:12.5px;">${escHtml(ext.hf_repo || ext.repo_url)} ↗</a>`
        : "";
      priceCardsHtml = `
        <div class="detail-cell">
          <div class="detail-k">${isEn() ? "Pricing Status" : "计费口径"}</div>
          <div class="detail-v" style="font-size:15px;color:var(--accent);">${escHtml(depTxt)}<small>${isEn() ? "No official cloud API fee" : "无官方云端 API 费用"}</small></div>
        </div>
        <div class="detail-cell">
          <div class="detail-k">${isEn() ? "License & Weights" : "协议与权重下载"}</div>
          <div class="detail-v mono" style="font-size:15px;">${escHtml(licTxt)}${repoHtml ? `<small style="margin-top:4px;display:block;">${repoHtml}</small>` : ""}</div>
        </div>`;
      scheduleFootnoteHtml = `
        <div class="schedule-footnote">
          <span>${escHtml(noteTxt)}</span>
        </div>`;
    } else if (m.isNonToken) {
      const normField = (m.pricingUnit === "per_second" || m.pricingUnit === "per_minute" || m.pricingUnit === "per_hour")
        ? "per_hour"
        : ((m.pricingUnit === "per_1k_utf8_bytes" || m.pricingUnit === "per_1m_utf8_bytes") ? "per_1m_utf8_bytes" : "per_1m_chars");
      const normLabel = normField === "per_hour"
        ? (isEn() ? "Equivalent / Hour" : "折算每小时")
        : (normField === "per_1m_utf8_bytes" ? (isEn() ? "Equivalent / 1M UTF-8 B" : "折算每 1M UTF-8 字节") : (isEn() ? "Equivalent / 1M Chars" : "折算每百万字符"));
      const pNorm = resolvePriceField(m.pricing, normField, state.currency);
      priceCardsHtml = `
        ${priceCard(`${isEn() ? "List Price" : "官方单价"} (${formatUnitShort(m.pricingUnit)})`, pIn, null)}
        ${priceCard(normLabel, pNorm, null)}
      `;
    } else {
      priceCardsHtml = `
        ${priceCard(isEn() ? "Input" : "输入价格", pIn, opIn)}
        ${priceCard(isEn() ? "Output" : "输出价格", pOut, opOut)}
        ${priceCard(isEn() ? "Cache Read" : "提示词缓存读取", pCR, opCR)}
        ${priceCard(isEn() ? "Cache Write" : "提示词缓存写入", pCW, opCW)}
      `;
    }

    let speechPerfSection = "";
    if (m.speechPerf) {
      const sp = m.speechPerf;
      const cards = [];
      const srcNameMap = {
        "artificial-analysis": "Artificial Analysis Speech",
        "coval": "Coval Voice Benchmark",
        "cekura": "Cekura Voice Benchmark",
        "hf-open-asr": "Hugging Face Open ASR",
        "tts-arena-v2": "Hugging Face TTS Arena V2",
      };
      const srcLabel = srcNameMap[sp.source] || sp.source || "Speech Benchmarks";
      const latBadge = renderBenchSourcePill(m.speechLatencySource);
      const werBadge = renderBenchSourcePill(m.speechWerSource || sp.source);
      const eloBadge = renderBenchSourcePill(m.speechEloSource || sp.source);
      if (m.ttfaMs !== null) {
        const latSub = m.ttfaP90Ms !== null
          ? `<small>P90 ${escHtml(formatMsCompact(m.ttfaP90Ms))}</small>`
          : (sp.latency_type === "non-streaming" ? `<small>${isEn() ? "Non-streaming" : "非流式中位"}</small>` : "");
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? "Time to First Audio (TTFA)" : "首字音频延迟 (TTFA)"}</span>${latBadge}</div><div class="detail-v mono">${escHtml(formatMsCompact(m.ttfaMs))}${latSub}</div></div>`);
      }
      if (m.charsPerSec !== null) {
        cards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Generation Speed" : "合成速率"}</div><div class="detail-v mono">${trimDecimal(m.charsPerSec.toFixed(1))}<small>char/s</small></div></div>`);
      }
      if (m.speechElo !== null) {
        const arenaSub = m.speechEloSource === "tts-arena-v2" ? "TTS Arena V2" : "Speech Arena";
        const ciStr = (typeof sp.elo_ci_lower === "number" && typeof sp.elo_ci_upper === "number")
          ? `95% CI ${Math.round(sp.elo_ci_lower)}–${Math.round(sp.elo_ci_upper)}`
          : arenaSub;
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? `${arenaSub} Elo` : `音质盲测 Elo`}</span>${eloBadge}</div><div class="detail-v mono">${trimDecimal(m.speechElo.toFixed(1))}<small>${escHtml(ciStr)}</small></div></div>`);
      }
      if (m.ttfpMs !== null) {
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? "First Partial Latency (TTFP)" : "流式首字出字延迟 (TTFP)"}</span>${latBadge}</div><div class="detail-v mono">${escHtml(formatMsCompact(m.ttfpMs))}</div></div>`);
      }
      if (m.finalLatencyMs !== null) {
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? "Final Transcript Latency" : "最终定稿延迟"}</span>${latBadge}</div><div class="detail-v mono">${escHtml(formatMsCompact(m.finalLatencyMs))}</div></div>`);
      }
      if (m.speedFactor !== null) {
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${isEn() ? "Batch Speed Factor" : "离线处理倍速"}</span>${renderBenchSourcePill("artificial-analysis")}</div><div class="detail-v mono">${trimDecimal(m.speedFactor.toFixed(1))}×<small>${isEn() ? "vs real-time" : "相对实时音频"}</small></div></div>`);
      }
      if (m.speechWer !== null) {
        const werLbl = sp.streaming_wer_percent !== undefined && sp.wer_percent === undefined
          ? (isEn() ? "Streaming WER" : "流式词错误率 (WER)")
          : (isEn() ? "Word Error Rate (WER)" : "词错误率 (WER)");
        cards.push(`<div class="detail-cell"><div class="detail-k detail-k-row"><span>${werLbl}</span>${werBadge}</div><div class="detail-v mono">${trimDecimal(m.speechWer.toFixed(2))}%<small>${isEn() ? "Lower is better" : "越低越准"}</small></div></div>`);
      }
      if (typeof sp.first_audio_chunk_ms === "number" && sp.first_audio_chunk_ms > 0) {
        cards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "First Audio Chunk / Onset" : "首包音频 / 起音静音"}</div><div class="detail-v mono">${escHtml(formatMsCompact(sp.first_audio_chunk_ms))}${typeof sp.energy_onset_offset_ms === "number" ? `<small>+${Math.round(sp.energy_onset_offset_ms)}ms</small>` : ""}</div></div>`);
      }

      const subBoxes = [];
      const pushSubBox = (title, pillSrc, bits) => {
        if (!bits.length) return;
        subBoxes.push(`
          <div class="speech-coval-box">
            <div class="speech-coval-head">
              <span>${escHtml(title)}</span>
              ${renderBenchSourcePill(pillSrc)}
            </div>
            <div class="speech-coval-metrics mono">${bits.map((b) => `<span>${b}</span>`).join("")}</div>
          </div>`);
      };

      if (sp.coval && typeof sp.coval === "object") {
        const c = sp.coval;
        const cBits = [];
        if (typeof c.ttfa_ms === "number") cBits.push(`TTFA P50: <strong>${escHtml(formatMsCompact(c.ttfa_ms))}</strong>${typeof c.ttfa_p90_ms === "number" ? ` (P90 ${escHtml(formatMsCompact(c.ttfa_p90_ms))})` : ""}`);
        if (typeof c.ttfa_roundtrip_ms === "number") cBits.push(`${isEn() ? "Roundtrip" : "网络往返"}: <strong>${escHtml(formatMsCompact(c.ttfa_roundtrip_ms))}</strong>`);
        if (typeof c.ttfa_leading_silence_ms === "number") cBits.push(`${isEn() ? "Leading Silence" : "开头静音"}: <strong>${escHtml(formatMsCompact(c.ttfa_leading_silence_ms))}</strong>`);
        if (typeof c.final_latency_ms === "number") cBits.push(`TTFS: <strong>${escHtml(formatMsCompact(c.final_latency_ms))}</strong>`);
        if (typeof c.ttfp_ms === "number") cBits.push(`TTFT: <strong>${escHtml(formatMsCompact(c.ttfp_ms))}</strong>`);
        if (typeof c.wer_percent === "number") cBits.push(`WER: <strong>${trimDecimal(c.wer_percent.toFixed(2))}%</strong>`);
        if (typeof c.streaming_wer_percent === "number") cBits.push(`WER: <strong>${trimDecimal(c.streaming_wer_percent.toFixed(2))}%</strong>`);
        pushSubBox(isEn() ? "Coval Continuous Network Probe" : "Coval 真实网络探针实测（独立对照）", "coval", cBits);
      }
      if (sp.cekura && typeof sp.cekura === "object") {
        const ck = sp.cekura;
        const ckBits = [];
        if (typeof ck.ttfa_ms === "number") ckBits.push(`${ck.latency_type === "non-streaming" ? (isEn() ? "Non-streaming" : "非流式中位") : "TTFA"}: <strong>${escHtml(formatMsCompact(ck.ttfa_ms))}</strong>`);
        if (typeof ck.pipecat_wer_percent === "number") ckBits.push(`Pipecat WER: <strong>${trimDecimal(ck.pipecat_wer_percent.toFixed(2))}%</strong>`);
        if (typeof ck.ocular_wer_percent === "number") ckBits.push(`Ocular WER: <strong>${trimDecimal(ck.ocular_wer_percent.toFixed(2))}%</strong>`);
        pushSubBox(isEn() ? "Cekura Voice Agent Benchmarks" : "Cekura 语音 Agent 实测（独立对照）", "cekura", ckBits);
      }
      if (sp.hf_open_asr && typeof sp.hf_open_asr === "object") {
        const hf = sp.hf_open_asr;
        const hfBits = [];
        if (typeof hf.wer_percent === "number") hfBits.push(`Avg WER: <strong>${trimDecimal(hf.wer_percent.toFixed(2))}%</strong>`);
        if (typeof hf.hf_rank === "number") hfBits.push(`Rank: <strong>#${hf.hf_rank}</strong>`);
        if (hf.hf_model_id) hfBits.push(`Repo: <strong>${escHtml(hf.hf_model_id)}</strong>`);
        pushSubBox(isEn() ? "Hugging Face Open ASR Leaderboard" : "Hugging Face Open ASR 开源 8 集标准榜", "hf-open-asr", hfBits);
      }
      if (sp.tts_arena_v2 && typeof sp.tts_arena_v2 === "object") {
        const ar = sp.tts_arena_v2;
        const arBits = [];
        if (typeof ar.elo === "number") arBits.push(`Elo: <strong>${trimDecimal(ar.elo.toFixed(1))}</strong>`);
        if (typeof ar.win_rate_percent === "number") arBits.push(`${isEn() ? "Win Rate" : "胜率"}: <strong>${trimDecimal(ar.win_rate_percent.toFixed(1))}%</strong>`);
        if (typeof ar.sample_count === "number") arBits.push(`${isEn() ? "Votes" : "盲测票数"}: <strong>${ar.sample_count}</strong>`);
        pushSubBox(isEn() ? "Hugging Face TTS Arena V2 (Separate Elo Scale)" : "Hugging Face TTS Arena V2 盲测榜（独立分制）", "tts-arena-v2", arBits);
      }

      if (cards.length) {
        speechPerfSection = `
          <div class="drawer-section">
            <h3 class="drawer-sec-head">
              <span>${isEn() ? `Speech Benchmarks (${srcLabel})` : `语音延迟与质量实测（${srcLabel}）`}</span>
              ${sp.progressive_audio ? `<span class="cap-tag hl">${isEn() ? "Streaming Audio" : "支持流式首包"}</span>` : ""}
            </h3>
            <div class="detail-grid">${cards.join("")}</div>
            ${subBoxes.join("")}
          </div>`;
      }
    }

    els.drawerBody.innerHTML = `
      <div class="drawer-section">
        <h3>${pricingTitle}</h3>
        <div class="detail-grid">
          ${priceCardsHtml}
        </div>
        ${scheduleFootnoteHtml}
      </div>
      ${calcHtml}
      ${speechPerfSection}
      ${perfSection}
      <div class="drawer-section">
        <h3>${isEn() ? "Specs & Provenance" : "规格与溯源信息"}</h3>
        <div class="kv-list">
          ${kvRows.map(([k, v]) => `<div class="kv-item"><span>${escHtml(k)}</span><span class="num">${escHtml(v)}</span></div>`).join("")}
        </div>
      </div>
    `;

    const qtyEl = $("#calc-usage-qty", els.drawerBody);
    if (qtyEl && m.isNonToken) {
      const updateNonTokenCalc = () => {
        const qty = Math.max(0, Number(qtyEl.value) || 0);
        let usdSingle = 0;
        let usdBatch = 0;
        if (m.pricingUnit === "per_second" || m.pricingUnit === "per_minute" || m.pricingUnit === "per_hour") {
          const perHrUsd = resolvePriceField(m.pricing, "per_hour", "USD").usdNum || 0;
          usdSingle = (qty / 60) * perHrUsd;
          usdBatch = 10 * perHrUsd;
        } else if (m.pricingUnit === "per_1k_utf8_bytes" || m.pricingUnit === "per_1m_utf8_bytes") {
          const per1MUsd = resolvePriceField(m.pricing, "per_1m_utf8_bytes", "USD").usdNum || 0;
          usdSingle = (qty / 1000) * per1MUsd;
          usdBatch = per1MUsd;
        } else {
          const per1MUsd = resolvePriceField(m.pricing, "per_1m_chars", "USD").usdNum || 0;
          usdSingle = (qty / 100) * per1MUsd;
          usdBatch = per1MUsd;
        }
        const singleEl = $("#calc-single", els.drawerBody);
        const k1El = $("#calc-1k", els.drawerBody);
        if (singleEl && k1El) {
          singleEl.textContent = `$${formatFloat(usdSingle, 5)} / ¥${formatFloat(usdSingle * state.fxRate, 4)}`;
          k1El.textContent = `$${formatFloat(usdBatch, 4)} / ¥${formatFloat(usdBatch * state.fxRate, 3)}`;
        }
      };
      qtyEl.addEventListener("input", updateNonTokenCalc);
      updateNonTokenCalc();
    }

    const inEl = $("#calc-in-k", els.drawerBody);
    const outEl = $("#calc-out-k", els.drawerBody);
    if (inEl && outEl) {
      const updateCalc = () => {
        const inK = Math.max(0, Number(inEl.value) || 0);
        const outK = Math.max(0, Number(outEl.value) || 0);
        const usdPerCall = (inK / 1000) * (m.inputUsd || 0) + (outK / 1000) * (m.outputUsd || 0);
        const cnyPerCall = usdPerCall * state.fxRate;
        const singleEl = $("#calc-single", els.drawerBody);
        const k1El = $("#calc-1k", els.drawerBody);
        if (singleEl && k1El) {
          singleEl.textContent = `$${formatFloat(usdPerCall, 5)} / ¥${formatFloat(cnyPerCall, 4)}`;
          k1El.textContent = `$${formatFloat(usdPerCall * 1000, 2)} / ¥${formatFloat(cnyPerCall * 1000, 2)}`;
        }
      };
      inEl.addEventListener("input", updateCalc);
      outEl.addEventListener("input", updateCalc);
      updateCalc();
    }

    if (m.perfEfforts.length >= 2) {
      const chartCard = $("#effort-chart-card", els.drawerBody);
      const chartBody = $("#effort-chart-body", els.drawerBody);
      const kpiGrid = $("#perf-kpi-grid", els.drawerBody);
      const cotNote = $("#perf-cot-note", els.drawerBody);
      if (chartCard && chartBody && kpiGrid) {
        let activeIdx = m.perfHeadlineIdx >= 0 ? m.perfHeadlineIdx : 0;
        let activeMode = "both";
        const baselineTtft = m.perfHeadlineIdx >= 0 ? m.perfEfforts[m.perfHeadlineIdx].first_token_seconds : null;

        const showTooltip = (idx, ev) => {
          const tip = $("#effort-tooltip", chartBody);
          const stage = $(".effort-svg-stage", chartBody);
          const tier = m.perfEfforts[idx];
          if (!tip || !stage || !tier) return;
          const rawName = formatEffortLabel(tier.effort, tier.label);
          const isFast = idx === m.perfHeadlineIdx;
          const distinctAns = tier.first_answer_token_seconds !== null && tier.first_token_seconds !== null && tier.first_answer_token_seconds > tier.first_token_seconds * 1.15;
          const ratioStr = !isFast && baselineTtft && tier.first_token_seconds && tier.first_token_seconds > baselineTtft * 1.2
            ? `${trimDecimal((tier.first_token_seconds / baselineTtft).toFixed(1))}×`
            : "";
          tip.innerHTML = `
            <div class="et-head">
              <span class="mono et-name">${escHtml(rawName)}</span>
              ${isFast ? `<span class="et-badge">${isEn() ? "lowest TTFT" : "最低 TTFT"}</span>` : (ratioStr ? `<span class="et-ratio mono">${escHtml(ratioStr)}</span>` : "")}
            </div>
            <div class="et-rows">
              ${tier.output_tps !== null ? `<div class="et-row"><span>${isEn() ? "Speed" : "吞吐"}</span><strong class="mono et-tps">${trimDecimal(tier.output_tps.toFixed(1))} tok/s</strong></div>` : ""}
              ${tier.first_token_seconds !== null ? `<div class="et-row"><span>TTFT</span><strong class="mono">${formatSecondsCompact(tier.first_token_seconds)}</strong></div>` : ""}
              ${distinctAns ? `<div class="et-row"><span>${isEn() ? "First Answer" : "首答案"}</span><strong class="mono et-ans">${formatSecondsCompact(tier.first_answer_token_seconds)}</strong></div>` : ""}
            </div>`;
          tip.hidden = false;
          const rect = stage.getBoundingClientRect();
          const tipW = tip.offsetWidth || 150;
          const relX = ev ? (ev.clientX - rect.left) : (rect.width * ((idx + 0.5) / m.perfEfforts.length));
          const left = Math.max(6, Math.min(rect.width - tipW - 6, relX - tipW / 2));
          tip.style.left = `${left}px`;
          tip.style.top = "6px";
        };
        const hideTooltip = () => {
          const tip = $("#effort-tooltip", chartBody);
          if (tip) tip.hidden = true;
        };

        const rerenderChart = () => {
          chartBody.innerHTML = buildEffortChartHtml(m.perfEfforts, activeIdx, activeMode);
          const tier = m.perfEfforts[activeIdx];
          if (tier) {
            kpiGrid.innerHTML = buildPerfKpiCardsHtml(tier);
            if (cotNote) cotNote.hidden = !hasHiddenCoTSignature(tier);
          }
        };
        chartCard.addEventListener("mousemove", (ev) => {
          const hit = ev.target.closest(".svg-hit-col");
          if (!hit) {
            hideTooltip();
            return;
          }
          const idx = Number(hit.getAttribute("data-effort-idx"));
          if (Number.isInteger(idx) && idx >= 0 && idx < m.perfEfforts.length) {
            showTooltip(idx, ev);
          }
        });
        chartCard.addEventListener("mouseleave", hideTooltip);
        chartCard.addEventListener("click", (ev) => {
          const modeBtn = ev.target.closest(".effort-mode-btn");
          if (modeBtn) {
            const nextMode = modeBtn.getAttribute("data-effort-mode");
            if (nextMode && nextMode !== activeMode) {
              activeMode = nextMode;
              $$(".effort-mode-btn", chartCard).forEach((b) => {
                const on = b.getAttribute("data-effort-mode") === activeMode;
                b.classList.toggle("is-active", on);
                b.setAttribute("aria-selected", on ? "true" : "false");
              });
              rerenderChart();
            }
            return;
          }
          const target = ev.target.closest("[data-effort-idx]");
          if (target) {
            const idx = Number(target.getAttribute("data-effort-idx"));
            if (Number.isInteger(idx) && idx >= 0 && idx < m.perfEfforts.length && idx !== activeIdx) {
              activeIdx = idx;
              rerenderChart();
            }
          }
        });
      }
    }

    els.drawerCopyId.onclick = () => copyText(m.modelId, isEn() ? `Copied Model ID: ${m.modelId}` : `已复制模型 ID：${m.modelId}`);
    syncDrawerCompareButton(m);
    els.drawerCompareToggle.onclick = () => {
      toggleCompare(m.key);
      syncDrawerCompareButton(m);
    };

    if (m.modelType === "asr" || m.modelType === "tts") {
      const speechPath = `./api/v1/${m.modelType}.json`;
      els.drawerJsonLink.href = speechPath;
      els.drawerJsonLink.textContent = isEn() ? `${m.modelType}.json Raw →` : `${m.modelType}.json 原始数据 →`;
    } else if (m.basis === "official" && state.vendorMap[m.sourceKey] && state.vendorMap[m.sourceKey].path) {
      const relPath = state.vendorMap[m.sourceKey].path.replace(/^\/+/, "");
      els.drawerJsonLink.href = `./${relPath}`;
      els.drawerJsonLink.textContent = isEn() ? `${m.sourceKey}.json Raw →` : `${m.sourceKey}.json 原始数据 →`;
    } else {
      els.drawerJsonLink.href = m.basis === "channel" ? "./api/v1/channels.json" : "./api/v1/llm.json";
      els.drawerJsonLink.textContent = t("drawer.viewJson");
    }

    const idx = state.filtered.findIndex((x) => x.key === key);
    els.drawerPrev.disabled = idx <= 0;
    els.drawerNext.disabled = idx < 0 || idx >= state.filtered.length - 1;

    els.drawer.classList.add("open");
    els.drawer.setAttribute("aria-hidden", "false");
    els.backdrop.classList.add("open");
  }

  function syncDrawerCompareButton(m) {
    els.drawerCompareToggle.textContent = state.compareMap.has(m.key) ? t("drawer.removeCompare") : t("drawer.addCompare");
  }

  function closeDetailDrawer() {
    state.activeDrawerKey = null;
    els.drawer.classList.remove("open");
    els.drawer.setAttribute("aria-hidden", "true");
    $$("tr.is-selected", els.catalogTbody).forEach((tr) => tr.classList.remove("is-selected"));
    syncBackdrop();
  }

  function stepDetailDrawer(delta) {
    if (!state.activeDrawerKey || !state.filtered.length) return;
    const idx = state.filtered.findIndex((x) => x.key === state.activeDrawerKey);
    if (idx < 0) return;
    const nextIdx = idx + delta;
    if (nextIdx >= 0 && nextIdx < state.filtered.length) openDetailDrawer(state.filtered[nextIdx].key);
  }

  /* ---------- Model Comparison Tray & Modal ---------- */

  function toggleCompare(key) {
    if (state.compareMap.has(key)) {
      state.compareMap.delete(key);
    } else {
      if (state.compareMap.size >= MAX_COMPARE) {
        showToast(isEn() ? `Compare up to ${MAX_COMPARE} models at once` : `最多同时横向对比 ${MAX_COMPARE} 个模型`);
        syncCompareCheckboxes();
        return;
      }
      const m = findModelByKey(key);
      if (m) state.compareMap.set(key, m);
    }
    syncCompareTray();
    syncCompareCheckboxes();
  }

  function syncCompareCheckboxes() {
    $$("input.cmp-box", els.catalogTbody).forEach((box) => {
      box.checked = state.compareMap.has(box.getAttribute("data-cmp-key"));
    });
  }

  function syncCompareTray() {
    const n = state.compareMap.size;
    els.compareTrayInfo.textContent = isEn() ? `${n} / ${MAX_COMPARE} selected` : `已选 ${n} / ${MAX_COMPARE} 个模型`;
    els.btnOpenCompare.disabled = n < 2;
    els.btnOpenCompare.style.opacity = n < 2 ? "0.55" : "1";
    els.compareTray.classList.toggle("open", n > 0 && isCatalogView());
  }

  function openCompareModal() {
    const models = Array.from(state.compareMap.values());
    if (models.length < 2) {
      showToast(t("toast.need2Compare"));
      return;
    }

    const bestMin = (getter) => {
      const vals = models.map(getter).filter((v) => v !== null && Number.isFinite(v));
      return vals.length >= 2 ? Math.min(...vals) : null;
    };
    const bestMax = (getter) => {
      const vals = models.map(getter).filter((v) => v !== null && v > 0 && Number.isFinite(v));
      return vals.length >= 2 ? Math.max(...vals) : null;
    };

    const allAsr = models.every((m) => m.modelType === "asr");
    const allTts = models.every((m) => m.modelType === "tts");

    const minIn = bestMin((m) => m.inputUsd);
    const minSortP = bestMin((m) => m.sortPriceUsd);
    const minOut = bestMin((m) => m.outputUsd);
    const minCr = bestMin((m) => m.cacheReadUsd);
    const maxCtx = bestMax((m) => m.contextWindow);
    const maxOutTok = bestMax((m) => m.maxOutput);
    const maxTps = bestMax((m) => m.tps);
    const minTtft = bestMin((m) => m.ttft);
    const minTtfa = bestMin((m) => m.ttfaMs);
    const maxCps = bestMax((m) => m.charsPerSec);
    const maxElo = bestMax((m) => m.speechElo);
    const minTtfp = bestMin((m) => m.ttfpMs);
    const minFinal = bestMin((m) => m.finalLatencyMs);
    const maxSF = bestMax((m) => m.speedFactor);
    const minWer = bestMin((m) => m.speechWer);

    const colHead = models.map((m) => {
      const iconSlug = m.basis === "channel"
        ? getVendorIconSlug(m.sourceKey, m.publisher)
        : getVendorIconSlug(m.sourceKey, null);
      const iconHtml = iconSlug
        ? `<img class="v-icon-sm" src="./site/icons/${escHtml(iconSlug)}.svg" alt="" width="16" height="16" />`
        : "";
      return `
      <td>
        <div class="cmp-head-row">
          ${iconHtml}
          <span class="mono" style="font-weight:600;word-break:break-all;">${escHtml(m.modelId)}</span>
        </div>
        <div style="margin-top:5px;display:flex;gap:5px;flex-wrap:wrap;align-items:center;">
          <span class="cap-tag">${escHtml(getSourceDisplayName(m.sourceKey, m.basis))}</span>
          <span class="cap-tag${m.basis === "official" ? " hl" : ""}">${m.basis === "official" ? (isEn() ? "Official" : "官方") : (isEn() ? "Channel" : "渠道")}</span>
        </div>
      </td>
    `;
    }).join("");

    const makeRow = (label, renderCell, isBestFn) => `
      <tr>
        <th>${label}</th>
        ${models.map((m) => `<td class="${isBestFn && isBestFn(m) ? "best" : ""} num">${renderCell(m)}</td>`).join("")}
      </tr>
    `;

    const cur = state.currency === "native" ? "USD" : state.currency;
    const fmtP = (m, field) => {
      if (m.isOpenWeights) {
        if (field === "input") return `<span style="color:var(--accent);">${escHtml(formatOpenWeightsLabel(m))}</span>`;
        return `<span class="dash">${isEn() ? "Local only" : "无云 API"}</span>`;
      }
      if (m.isNonToken && field !== "input") return `${DASH_HTML}`;
      const r = resolvePriceField(m.pricing, field, cur);
      if (!r.text) return `${DASH_HTML}`;
      const uSuf = m.isNonToken && field === "input" ? ` ${formatUnitShort(m.pricingUnit)}` : "";
      return `<span class="mono">${escHtml(r.text + uSuf)}</span>`;
    };

    let bodyRowsHtml = "";
    if (allAsr) {
      bodyRowsHtml = `
        ${makeRow(isEn() ? `List Price (${cur})` : `官方计费单价 (${cur})`, (m) => fmtP(m, "input"))}
        ${makeRow(isEn() ? `Hourly Equiv (${cur}/hr)` : `折合小时价 (${cur}/小时)`, (m) => {
          const r = resolvePriceField(m.pricing, "per_hour", cur);
          return r.text ? `<span class="mono">${escHtml(r.text)}</span>` : `<span style="color:var(--faint);">${m.isNonToken ? DASH : (isEn() ? "Token-billed" : "Token 计费")}</span>`;
        }, (m) => minSortP !== null && m.isNonToken && m.sortPriceUsd === minSortP)}
        ${makeRow(isEn() ? "Streaming Latency (TTFP)" : "流式首字延迟 (TTFP)", (m) => m.ttfpMs !== null ? `<span class="mono">${escHtml(formatMsCompact(m.ttfpMs))}</span> ${renderBenchSourcePill(m.speechLatencySource)}` : `${DASH_HTML}`, (m) => minTtfp !== null && m.ttfpMs === minTtfp)}
        ${makeRow(isEn() ? "Final Transcript Latency" : "最终定稿延迟", (m) => m.finalLatencyMs !== null ? `<span class="mono">${escHtml(formatMsCompact(m.finalLatencyMs))}</span>` : `${DASH_HTML}`, (m) => minFinal !== null && m.finalLatencyMs === minFinal)}
        ${makeRow(isEn() ? "Batch Speed Factor" : "离线处理倍速", (m) => m.speedFactor !== null ? `<span class="mono">${trimDecimal(m.speedFactor.toFixed(1))}×</span>` : `${DASH_HTML}`, (m) => maxSF !== null && m.speedFactor === maxSF)}
        ${makeRow(isEn() ? "Word Error Rate (WER)" : "词错误率 (WER)", (m) => m.speechWer !== null ? `<span class="mono">${trimDecimal(m.speechWer.toFixed(2))}%</span> ${renderBenchSourcePill(m.speechWerSource || m.speechPerfSource)}` : `${DASH_HTML}`, (m) => minWer !== null && m.speechWer === minWer)}
        ${makeRow(isEn() ? "Mode" : "运行模式", (m) => escHtml(m.isStreamingSpeech ? (isEn() ? "Real-Time Streaming" : "实时流式") : (isEn() ? "Batch / Offline" : "离线转写")))}
        ${makeRow(isEn() ? "Release Date" : "发布日期", (m) => m.releaseDate ? `<span class="mono">${escHtml(formatDateShort(m.releaseDate))}</span>` : `${DASH_HTML}`)}
      `;
    } else if (allTts) {
      bodyRowsHtml = `
        ${makeRow(isEn() ? `List Price (${cur})` : `官方计费单价 (${cur})`, (m) => fmtP(m, "input"))}
        ${makeRow(isEn() ? `Per 1M Chars / Bytes (${cur})` : `折合百万字 / 字节价 (${cur})`, (m) => {
          const r = resolvePriceField(m.pricing, m.flags.bill_bytes ? "per_1m_utf8_bytes" : "per_1m_chars", cur);
          return r.text ? `<span class="mono">${escHtml(r.text)}${m.flags.bill_bytes ? (isEn() ? "/1M B" : "/1M字节") : (isEn() ? "/1M ch" : "/百万字")}</span>` : `<span style="color:var(--faint);">${m.isNonToken ? DASH : (isEn() ? "Token-billed" : "Token 计费")}</span>`;
        }, (m) => minSortP !== null && m.isNonToken && m.sortPriceUsd === minSortP)}
        ${makeRow(isEn() ? "First Audio Latency (TTFA)" : "首字音频延迟 (TTFA)", (m) => m.ttfaMs !== null ? `<span class="mono">${escHtml(formatMsCompact(m.ttfaMs))}</span>${m.ttfaP90Ms !== null ? ` <small class="mono">P90 ${escHtml(formatMsCompact(m.ttfaP90Ms))}</small>` : ""} ${renderBenchSourcePill(m.speechLatencySource)}` : `${DASH_HTML}`, (m) => minTtfa !== null && m.ttfaMs === minTtfa)}
        ${makeRow(isEn() ? "Speech Arena Elo" : "音质盲测 Elo", (m) => m.speechElo !== null ? `<span class="mono">${trimDecimal(m.speechElo.toFixed(1))}</span> ${renderBenchSourcePill(m.speechEloSource || "artificial-analysis")}` : `${DASH_HTML}`, (m) => maxElo !== null && m.speechElo === maxElo)}
        ${makeRow(isEn() ? "Generation Speed" : "合成速率 (char/s)", (m) => m.charsPerSec !== null ? `<span class="mono">${trimDecimal(m.charsPerSec.toFixed(1))} char/s</span>` : `${DASH_HTML}`, (m) => maxCps !== null && m.charsPerSec === maxCps)}
        ${makeRow(isEn() ? "Streaming Audio" : "流式首包", (m) => escHtml(m.flags.progressive ? (isEn() ? "Supported" : "支持") : DASH))}
        ${makeRow(isEn() ? "Release Date" : "发布日期", (m) => m.releaseDate ? `<span class="mono">${escHtml(formatDateShort(m.releaseDate))}</span>` : `${DASH_HTML}`)}
      `;
    } else {
      bodyRowsHtml = `
        ${makeRow(isEn() ? `Input (${cur} / 1M)` : `输入价格 (${cur} / 1M)`, (m) => fmtP(m, "input"), (m) => minIn !== null && m.inputUsd === minIn)}
        ${makeRow(isEn() ? `Output (${cur} / 1M)` : `输出价格 (${cur} / 1M)`, (m) => fmtP(m, "output"), (m) => minOut !== null && m.outputUsd === minOut)}
        ${makeRow(isEn() ? `Cache Read (${cur} / 1M)` : `缓存读取 (${cur} / 1M)`, (m) => fmtP(m, "cache_read"), (m) => minCr !== null && m.cacheReadUsd === minCr)}
        ${makeRow(isEn() ? "Off-Peak Pricing" : "峰谷分时优惠", (m) => {
          if (!m.flags.offpeak) return `${DASH_HTML}`;
          const oi = resolveOffpeakPrice(m.pricing, "input", cur);
          const oo = resolveOffpeakPrice(m.pricing, "output", cur);
          const inLbl = isEn() ? "In" : "入";
          const outLbl = isEn() ? "Out" : "出";
          return `<span class="mono" style="color:var(--teal);">${escHtml([oi ? `${inLbl} ${oi}` : "", oo ? `${outLbl} ${oo}` : ""].filter(Boolean).join(" / "))}</span>`;
        })}
        ${makeRow(isEn() ? "Context Window" : "上下文窗口", (m) => formatContext(m.contextWindow) ? `<span class="mono">${escHtml(formatContext(m.contextWindow))}</span>` : `${DASH_HTML}`, (m) => maxCtx !== null && m.contextWindow === maxCtx)}
        ${makeRow(isEn() ? "Max Output" : "最大输出", (m) => formatContext(m.maxOutput) ? `<span class="mono">${escHtml(formatContext(m.maxOutput))}</span>` : `${DASH_HTML}`, (m) => maxOutTok !== null && m.maxOutput === maxOutTok)}
        ${makeRow(isEn() ? "Measured Speed" : "实测吞吐", (m) => m.tps !== null ? `<span class="mono">${trimDecimal(m.tps.toFixed(1))} tok/s</span>${m.perfSource && m.perfSource !== "artificial-analysis" ? ` ${renderBenchSourcePill(m.perfSource)}` : ""}` : `${DASH_HTML}`, (m) => maxTps !== null && m.tps === maxTps)}
        ${makeRow(isEn() ? "TTFT" : "首 Token 延迟", (m) => {
          if (m.ttft === null) return `${DASH_HTML}`;
          const effPill = m.perfEffort ? ` <span class="effort-pill mono ${effortToneClass(m.perfEffort)}">${escHtml(formatEffortLabel(m.perfEffort, m.perfEffortLabel))}</span>` : "";
          return `<span class="mono">${formatSecondsCompact(m.ttft)}</span>${effPill}`;
        }, (m) => minTtft !== null && m.ttft === minTtft)}
        ${makeRow(isEn() ? "Input Modalities" : "输入模态", (m) => m.inputMods.length ? escHtml(formatModalityList(m.inputMods).join(" / ")) : `${DASH_HTML}`)}
        ${makeRow(isEn() ? "Capabilities" : "核心能力", (m) => m.capsList.length ? escHtml(m.capsList.map(formatRowCap).join(" · ")) : `${DASH_HTML}`)}
        ${makeRow(isEn() ? "Release Date" : "发布日期", (m) => m.releaseDate ? `<span class="mono">${escHtml(formatDateShort(m.releaseDate))}</span>` : `${DASH_HTML}`)}
      `;
    }

    els.compareModalBody.innerHTML = `
      <table class="cmp-table">
        <thead><tr><th>${isEn() ? "Metric" : "对比维度"}</th>${colHead}</tr></thead>
        <tbody>${bodyRowsHtml}</tbody>
      </table>
    `;

    state.compareModalOpen = true;
    els.compareModal.classList.add("open");
    els.compareModal.setAttribute("aria-hidden", "false");
    els.backdrop.classList.add("open");
  }

  function closeCompareModal() {
    state.compareModalOpen = false;
    els.compareModal.classList.remove("open");
    els.compareModal.setAttribute("aria-hidden", "true");
    syncBackdrop();
  }

  /* ---------- CSV Export ---------- */

  function exportFilteredCSV() {
    if (!state.filtered.length) {
      showToast(t("toast.emptyCsv"));
      return;
    }
    const headers = [
      "model_id", "model_type", "basis", "source", "publisher", "currency", "pricing_unit",
      "input_per_1m", "output_per_1m", "cache_read_per_1m", "cache_write_per_1m",
      "input_usd_per_1m", "output_usd_per_1m", "context_window", "max_output_tokens",
      "capabilities", "aa_output_tps", "aa_ttft_seconds", "aa_effort",
      "speech_ttfa_ms", "speech_chars_per_sec", "speech_elo", "speech_wer_percent",
      "speech_speed_factor", "speech_ttfp_ms", "speech_final_latency_ms", "speech_perf_source",
      "release_date", "is_legacy",
    ];
    const csvCell = (val) => {
      const s = val == null ? "" : String(val);
      return /[",\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
    };
    const lines = [headers.join(",")];
    for (const m of state.filtered) {
      const p = m.pricing || {};
      const usd = p.usd || {};
      lines.push([
        m.modelId, m.modelType || "", m.basis, m.sourceKey, m.publisher, p.currency || "", p.unit || "per_1m_tokens",
        p.input || "", p.output || "", p.cache_read || "", p.cache_write || "",
        usd.input || (p.currency === "USD" ? (p.input || "") : ""),
        usd.output || (p.currency === "USD" ? (p.output || "") : ""),
        m.contextWindow || "", m.maxOutput || "", m.capsList.map(formatRowCap).join("|"),
        m.tps !== null ? m.tps : "", m.ttft !== null ? m.ttft : "", m.perfEffort || "",
        m.ttfaMs !== null ? m.ttfaMs : "", m.charsPerSec !== null ? m.charsPerSec : "",
        m.speechElo !== null ? m.speechElo : "", m.speechWer !== null ? m.speechWer : "",
        m.speedFactor !== null ? m.speedFactor : "", m.ttfpMs !== null ? m.ttfpMs : "",
        m.finalLatencyMs !== null ? m.finalLatencyMs : "", m.speechPerfSource || "",
        m.releaseDate, m.isLegacy ? "true" : "false",
      ].map(csvCell).join(","));
    }

    const blob = new Blob(["\uFEFF" + lines.join("\r\n")], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    const viewSlug = state.view === "asr" ? "asr" : (state.view === "tts" ? "tts" : "llm");
    a.download = `pricemap-${viewSlug}-${state.basis}-${new Date().toISOString().slice(0, 10)}.csv`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    showToast(isEn() ? `Exported ${state.filtered.length} models to CSV` : `已导出 ${state.filtered.length} 条模型定价 CSV`);
  }

  /* ---------- View 2: API Directory ---------- */

  function initApiDirectoryUrls() {
    const base = getBaseUrl();
    if (els.baseOrigin) els.baseOrigin.textContent = base;
    if (els.baseOrigin2) els.baseOrigin2.textContent = base;

    $$("code[data-rel]").forEach((code) => {
      const full = `${base}/${code.getAttribute("data-rel")}`;
      code.textContent = full;
      code.title = full;
    });
    renderCodeSnippet();
  }

  function populateApiVendorPicker(vendors, preserveSelected = false) {
    if (!Array.isArray(vendors) || !vendors.length) return;
    const sorted = vendors.slice().sort((a, b) => (b.total || b.active_count || 0) - (a.total || a.active_count || 0));
    state.vendorShardOptions = sorted.map((v) => {
      const rel = String(v.path || `/api/v1/vendors/${v.id}.json`).replace(/^\/+/, "");
      const cnt = v.total != null ? ` (${v.active_count ?? v.total}/${v.total})` : "";
      const displayName = (isEn() && VENDOR_NAMES_EN[v.id]) ? VENDOR_NAMES_EN[v.id] : (v.name || v.id);
      return { value: rel, label: `${displayName}${cnt}` };
    });
    if (!preserveSelected || !state.vendorShardOptions.some((o) => o.value === state.selectedVendorShard)) {
      state.selectedVendorShard = state.vendorShardOptions[0].value;
    }
    updateSelectedVendorShard();
  }

  function updateSelectedVendorShard() {
    const rel = state.selectedVendorShard || "api/v1/vendors/openai.json";
    renderSelectMenu(els.vendorMenu, els.vendorTriggerText, state.vendorShardOptions, rel);
    if (els.apiVendorUrl) {
      const full = `${getBaseUrl()}/${rel}`;
      els.apiVendorUrl.setAttribute("data-rel", rel);
      els.apiVendorUrl.textContent = full;
      els.apiVendorUrl.title = full;
    }
    if (els.apiVendorOpen) els.apiVendorOpen.href = `./${rel}`;
  }

  function renderCodeSnippet() {
    const base = getBaseUrl();
    const curlComment = isEn()
      ? "# Fetch active LLMs, ASR, or TTS pricing & benchmarks"
      : "# 按模态分别拉取在售 LLM、ASR 或 TTS 价格与延迟实测";
    const pyComment = isEn()
      ? "# Switch between llm-active.json / asr.json / tts.json / models-active.json"
      : "# 可按需切换 llm-active.json / asr.json / tts.json / models-active.json";
    const cdnComment = isEn()
      ? "# Fetch globally via jsDelivr CDN (auto-synced daily from data branch)"
      : "# 通过 jsDelivr CDN 全球边缘拉取（与主站同源 data 分支每日自动同步）";
    const snippets = {
      curl: `${curlComment}
curl -s "${base}/api/v1/llm-active.json" | jq '.models[0]'
curl -s "${base}/api/v1/asr-active.json" | jq '.models[0]'
curl -s "${base}/api/v1/tts-active.json" | jq '.models[0]'`,
      python: `import urllib.request, json

${pyComment}
url = "${base}/api/v1/tts-active.json"
data = json.loads(urllib.request.urlopen(url).read())
for m in data["models"][:5]:
    p = m["pricing"]
    sp = m.get("speech_performance", {})
    print(m["id"], p.get("currency"), p.get("input"), p.get("unit"), "TTFA:", sp.get("ttfa_ms"))`,
      node: `const [llm, asr, tts] = await Promise.all([
  fetch("${base}/api/v1/llm-active.json").then((r) => r.json()),
  fetch("${base}/api/v1/asr-active.json").then((r) => r.json()),
  fetch("${base}/api/v1/tts-active.json").then((r) => r.json()),
]);
console.log({ llm: llm.total, asr: asr.total, tts: tts.total });`,
      cdn: `${cdnComment}
curl -s "https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data/api/v1/asr-active.json" | jq '.models[0]'
curl -s "https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data/api/v1/tts-active.json" | jq '.models[0]'`,
    };
    if (els.codeSnippet) els.codeSnippet.textContent = snippets[state.codeLang] || snippets.curl;
    $$("#code-tabs .code-tab").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-lang") === state.codeLang ? "true" : "false");
    });
  }

  /* ---------- Navigation, Sidebar & Backdrop ---------- */

  function isMobileViewport() {
    return window.innerWidth <= 960;
  }

  function syncBackdrop() {
    const need = Boolean(state.activeDrawerKey) || state.compareModalOpen || (state.mobileDrawerOpen && isMobileViewport());
    els.backdrop.classList.toggle("open", need);
  }

  function toggleSidebar() {
    if (isMobileViewport()) {
      state.mobileDrawerOpen = !state.mobileDrawerOpen;
      els.workspace.classList.toggle("mobile-drawer-open", state.mobileDrawerOpen);
      syncBackdrop();
    } else {
      state.sidebarCollapsed = !state.sidebarCollapsed;
      els.workspace.classList.toggle("sidebar-collapsed", state.sidebarCollapsed);
      setTimeout(syncAnimatedIndicators, 260);
    }
  }

  function closeMobileSidebar() {
    if (!state.mobileDrawerOpen) return;
    state.mobileDrawerOpen = false;
    els.workspace.classList.remove("mobile-drawer-open");
    syncBackdrop();
  }

  function setView(viewName, updateHash = true) {
    const valid = viewName === "api" || viewName === "asr" || viewName === "tts" ? viewName : "catalog";
    const changed = valid !== state.view;
    state.view = valid;
    if (changed && isCatalogView()) {
      state.basis = "official";
      state.includeLegacy = false;
      state.caps.clear();
      state.minContext = 0;
      state.selectedVendors.clear();
      state.vendorSearch = "";
      if (els.vendorSearch) els.vendorSearch.value = "";
      state.limit = PAGE_SIZE;
      const validSorts = new Set(getSortOptions().map((o) => o.value));
      if (!validSorts.has(state.sort)) state.sort = "release_desc";
    }
    closeMobileSidebar();
    closeAllSelects();
    if (isCatalogView() && (state.officialModels.length || state.channelModels !== null)) {
      applyAndRender();
    } else {
      syncControlsUI();
      syncAnimatedIndicators();
    }
    syncCompareTray();
    if (updateHash) {
      const targetHash = `#${state.view}`;
      if (window.location.hash !== targetHash) history.replaceState(null, "", targetHash);
    }
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function resetAllFilters() {
    state.basis = "official";
    state.includeLegacy = false;
    state.search = "";
    state.caps.clear();
    state.minContext = 0;
    state.selectedVendors.clear();
    state.vendorSearch = "";
    state.limit = PAGE_SIZE;
    els.globalSearch.value = "";
    els.mobileSearch.value = "";
    els.vendorSearch.value = "";
    applyAndRender();
  }

  /* ---------- Event Binding ---------- */

  function bindEvents() {
    els.btnSidebarToggle.addEventListener("click", toggleSidebar);
    els.btnMobileClose.addEventListener("click", closeMobileSidebar);
    els.btnReopenFilters.addEventListener("click", toggleSidebar);

    els.btnViewSwitch.addEventListener("click", () => setView(els.btnViewSwitch.getAttribute("data-target")));
    els.btnBackCatalog.addEventListener("click", () => setView("catalog"));
    els.brandHome.addEventListener("click", (e) => {
      e.preventDefault();
      setView("catalog");
    });
    els.navCatalog.addEventListener("click", () => setView("catalog"));
    if (els.navAsr) els.navAsr.addEventListener("click", () => setView("asr"));
    if (els.navTts) els.navTts.addEventListener("click", () => setView("tts"));
    els.navApi.addEventListener("click", () => setView("api"));

    let searchDebounce = null;
    const handleSearchInput = (val) => {
      state.search = val;
      if (els.globalSearch.value !== val) els.globalSearch.value = val;
      if (els.mobileSearch.value !== val) els.mobileSearch.value = val;
      if (!isCatalogView()) setView("catalog");
      state.limit = PAGE_SIZE;
      clearTimeout(searchDebounce);
      searchDebounce = setTimeout(applyAndRender, 80);
    };
    els.globalSearch.addEventListener("input", (e) => handleSearchInput(e.target.value));
    els.mobileSearch.addEventListener("input", (e) => handleSearchInput(e.target.value));
    els.searchClear.addEventListener("click", () => {
      handleSearchInput("");
      els.globalSearch.focus();
    });

    $$("[data-basis]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const nextBasis = btn.getAttribute("data-basis");
        if (nextBasis === state.basis) return;
        state.basis = nextBasis;
        state.selectedVendors.clear();
        state.vendorSearch = "";
        els.vendorSearch.value = "";
        state.limit = PAGE_SIZE;
        if (nextBasis === "channel") ensureChannelData();
        applyAndRender();
      });
    });

    els.chkIncludeLegacy.addEventListener("change", (e) => {
      state.includeLegacy = e.target.checked;
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    els.capChips.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-cap]");
      if (!btn) return;
      const cap = btn.getAttribute("data-cap");
      if (state.caps.has(cap)) state.caps.delete(cap);
      else state.caps.add(cap);
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    els.ctxPills.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-ctx]");
      if (!btn) return;
      state.minContext = Number(btn.getAttribute("data-ctx")) || 0;
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    els.colToggles.addEventListener("change", (e) => {
      const cb = e.target.closest("input[data-col]");
      if (!cb) return;
      state.columns[cb.getAttribute("data-col")] = cb.checked;
      syncControlsUI();
      renderTable();
    });

    els.vendorSearch.addEventListener("input", (e) => {
      state.vendorSearch = e.target.value;
      applyAndRender();
    });
    els.vendorList.addEventListener("change", (e) => {
      const cb = e.target.closest("input[data-vendor-id]");
      if (!cb) return;
      const vid = cb.getAttribute("data-vendor-id");
      if (cb.checked) state.selectedVendors.add(vid);
      else state.selectedVendors.delete(vid);
      state.limit = PAGE_SIZE;
      applyAndRender();
    });
    els.btnVendorsClear.addEventListener("click", () => {
      state.selectedVendors.clear();
      state.limit = PAGE_SIZE;
      applyAndRender();
    });
    els.btnResetFilters.addEventListener("click", resetAllFilters);
    els.btnEmptyReset.addEventListener("click", resetAllFilters);

    els.scopeTabs.addEventListener("click", (e) => {
      const tab = e.target.closest("[data-preset]");
      if (!tab) return;
      const preset = tab.getAttribute("data-preset");
      state.limit = PAGE_SIZE;
      if (preset === "active_official") {
        state.basis = "official";
        state.includeLegacy = false;
        state.caps.clear();
        state.selectedVendors.clear();
      } else if (preset === "all_official") {
        state.basis = "official";
        state.includeLegacy = true;
        state.caps.clear();
        state.selectedVendors.clear();
      } else if (preset === "streaming") {
        state.basis = "official";
        state.includeLegacy = false;
        state.caps.clear();
        state.caps.add("streaming");
        state.selectedVendors.clear();
      } else if (preset === "progressive") {
        state.basis = "official";
        state.includeLegacy = false;
        state.caps.clear();
        state.caps.add("progressive");
        state.selectedVendors.clear();
      } else if (preset === "speech_bench") {
        state.basis = "official";
        state.includeLegacy = true;
        state.caps.clear();
        state.caps.add("speech_bench");
        state.selectedVendors.clear();
      } else if (preset === "channel") {
        state.basis = "channel";
        state.caps.clear();
        state.selectedVendors.clear();
        ensureChannelData();
      } else if (preset === "offpeak") {
        state.basis = "official";
        state.includeLegacy = true;
        state.caps.clear();
        state.caps.add("offpeak");
        state.selectedVendors.clear();
      } else if (preset === "perf") {
        state.basis = "official";
        state.includeLegacy = true;
        state.caps.clear();
        state.caps.add("perf");
        state.selectedVendors.clear();
      }
      applyAndRender();
    });

    $$("[data-currency]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.currency = btn.getAttribute("data-currency");
        syncControlsUI();
        syncAnimatedIndicators();
        renderTable();
        if (state.activeDrawerKey) openDetailDrawer(state.activeDrawerKey);
        if (state.compareModalOpen) openCompareModal();
      });
    });

    bindCustomSelect(els.langCselect, els.langTrigger, els.langMenu, (val) => {
      setLang(val, true);
    });
    bindCustomSelect(els.sortCselect, els.sortTrigger, els.sortMenu, (val) => {
      state.sort = val;
      applyAndRender();
    });
    bindCustomSelect(els.vendorCselect, els.vendorTrigger, els.vendorMenu, (val) => {
      state.selectedVendorShard = val;
      updateSelectedVendorShard();
    });
    document.addEventListener("click", () => closeAllSelects());

    if (els.catalogThead) {
      els.catalogThead.addEventListener("click", (e) => {
        const th = e.target.closest("th.sortable");
        if (!th) return;
        const baseSort = th.getAttribute("data-sort");
        if (baseSort === "input_asc") state.sort = state.sort === "input_asc" ? "input_desc" : "input_asc";
        else if (baseSort === "output_asc") state.sort = state.sort === "output_asc" ? "output_desc" : "output_asc";
        else if (baseSort === "id_asc") state.sort = state.sort === "id_asc" ? "id_desc" : "id_asc";
        else if (baseSort === "ttfp_asc") state.sort = state.sort === "ttfp_asc" ? "sf_desc" : "ttfp_asc";
        else state.sort = state.sort === baseSort ? "release_desc" : baseSort;
        applyAndRender();
      });
    }

    els.activeChips.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-chip-rm]");
      if (!btn) return;
      const act = btn.getAttribute("data-chip-rm");
      if (act === "all") { resetAllFilters(); return; }
      if (act === "clear_search") {
        state.search = "";
        els.globalSearch.value = "";
        els.mobileSearch.value = "";
      } else if (act === "clear_basis") {
        state.basis = "official";
        state.selectedVendors.clear();
      } else if (act === "clear_legacy") {
        state.includeLegacy = false;
      } else if (act === "clear_ctx") {
        state.minContext = 0;
      } else if (act.startsWith("cap:")) {
        state.caps.delete(act.slice(4));
      } else if (act.startsWith("vendor:")) {
        state.selectedVendors.delete(act.slice(7));
      }
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    els.catalogTbody.addEventListener("click", (e) => {
      const copyBtn = e.target.closest("[data-copy-id]");
      if (copyBtn) {
        e.stopPropagation();
        const id = copyBtn.getAttribute("data-copy-id");
        copyText(id, isEn() ? `Copied Model ID: ${id}` : `已复制模型 ID：${id}`);
        copyBtn.textContent = t("btn.copied");
        setTimeout(() => { copyBtn.textContent = t("btn.copy"); }, 1200);
        return;
      }
      const cmpBox = e.target.closest("input[data-cmp-key]");
      if (cmpBox) {
        e.stopPropagation();
        toggleCompare(cmpBox.getAttribute("data-cmp-key"));
        return;
      }
      const tr = e.target.closest("tr[data-model-key]");
      if (tr) openDetailDrawer(tr.getAttribute("data-model-key"));
    });

    els.btnLoadMore.addEventListener("click", () => {
      state.limit += PAGE_SIZE;
      renderTable();
    });
    els.btnShowAll.addEventListener("click", () => {
      state.limit = state.filtered.length;
      renderTable();
    });
    els.btnExportCsv.addEventListener("click", exportFilteredCSV);

    els.drawerClose.addEventListener("click", closeDetailDrawer);
    els.drawerPrev.addEventListener("click", () => stepDetailDrawer(-1));
    els.drawerNext.addEventListener("click", () => stepDetailDrawer(1));

    els.btnOpenCompare.addEventListener("click", openCompareModal);
    els.btnClearCompare.addEventListener("click", () => {
      state.compareMap.clear();
      syncCompareTray();
      syncCompareCheckboxes();
    });
    els.compareModalClose.addEventListener("click", closeCompareModal);
    els.compareModal.addEventListener("click", (e) => {
      if (e.target === els.compareModal) closeCompareModal();
    });

    els.backdrop.addEventListener("click", () => {
      if (state.compareModalOpen) closeCompareModal();
      else if (state.activeDrawerKey) closeDetailDrawer();
      else if (state.mobileDrawerOpen) closeMobileSidebar();
    });

    els.viewApi.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-copy-url]");
      if (!btn) return;
      const code = btn.closest(".url-join")?.querySelector("code");
      if (!code) return;
      copyText(code.textContent, t("toast.copiedUrl"));
      btn.textContent = t("btn.copied");
      setTimeout(() => { btn.textContent = t("btn.copy"); }, 1400);
    });
    els.codeTabs.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-lang]");
      if (!btn) return;
      state.codeLang = btn.getAttribute("data-lang");
      renderCodeSnippet();
    });
    els.btnCopySnippet.addEventListener("click", () => {
      copyText(els.codeSnippet.textContent, t("toast.copiedSnippet"));
      els.btnCopySnippet.textContent = t("btn.copied");
      setTimeout(() => { els.btnCopySnippet.textContent = t("btn.copyCode"); }, 1400);
    });

    document.addEventListener("keydown", (e) => {
      const tag = (document.activeElement && document.activeElement.tagName || "").toLowerCase();
      const inInput = tag === "input" || tag === "textarea";

      if (e.key === "Escape") {
        closeAllSelects();
        if (state.compareModalOpen) closeCompareModal();
        else if (state.activeDrawerKey) closeDetailDrawer();
        else if (state.mobileDrawerOpen) closeMobileSidebar();
        else if (inInput) document.activeElement.blur();
        return;
      }

      if (inInput) return;

      if (e.key === "/") {
        e.preventDefault();
        if (!isCatalogView()) setView("catalog");
        (isMobileViewport() ? els.mobileSearch : els.globalSearch).focus();
      } else if (e.key === "[") {
        e.preventDefault();
        toggleSidebar();
      } else if (state.activeDrawerKey && e.key === "ArrowUp") {
        e.preventDefault();
        stepDetailDrawer(-1);
      } else if (state.activeDrawerKey && e.key === "ArrowDown") {
        e.preventDefault();
        stepDetailDrawer(1);
      }
    });

    window.addEventListener("resize", syncAnimatedIndicators);
    if (document.fonts && document.fonts.ready) {
      document.fonts.ready.then(syncAnimatedIndicators);
    }
    const resolveHashView = () => {
      const h = (window.location.hash || "").toLowerCase();
      if (h === "#api") return "api";
      if (h === "#asr") return "asr";
      if (h === "#tts") return "tts";
      return "catalog";
    };
    window.addEventListener("hashchange", () => {
      setView(resolveHashView(), false);
    });
  }

  /* ---------- Bootstrap ---------- */

  function init() {
    state.lang = resolveInitialLang();
    renderLangSwitcher(false);
    applyStaticI18n();
    initApiDirectoryUrls();
    renderSelectMenu(els.sortMenu, els.sortTriggerText, getSortOptions(), state.sort);
    renderSelectMenu(els.vendorMenu, els.vendorTriggerText, state.vendorShardOptions, state.selectedVendorShard);
    bindEvents();
    const h = (window.location.hash || "").toLowerCase();
    const initialHash = h === "#api" ? "api" : (h === "#asr" ? "asr" : (h === "#tts" ? "tts" : "catalog"));
    setView(initialHash, false);
    loadInitialData();
  }

  init();
})();
