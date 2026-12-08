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
      "nav.catalog": "模型价格与规格库",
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
      "sheet.catalogTitle": "公开模型价格与规格库",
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
      "kpi.vendors": "覆盖原厂厂商",
      "kpi.specs": "含规格与能力",
      "kpi.perf": "AA v3 实测性能",
      "kpi.channels": "渠道参考模型",
      "kpi.offpeak": "峰谷分时模型",
      "api.sec1Title": "一、通用开放数据接口（Open Data）",
      "api.sec1Desc": "金额均为每 1M tokens 十进制字符串，同时含原币种与 USD 折算价；未知字段严格省略不填 0；原厂官方价与第三方渠道价分文件隔离。",
      "ep.meta.name": "元数据与 SHA256 校验索引",
      "ep.meta.desc": "构建时间、汇率、{n} 家厂商分片目录及各文件 SHA256 校验和。",
      "tag.recommended": "推荐",
      "ep.active.name": "仅在售官方模型（models-active.json）",
      "ep.active.desc": "共 {n} 个在售原厂模型，排除已下架历史旧模型，适合生产拉取。",
      "ep.full.name": "全部官方模型总表（models.json）",
      "ep.full.desc": "共 {n} 个原厂官方模型，含历史归档、分时规则与 AA v3 实测。",
      "ep.channels.name": "第三方渠道参考价（channels.json）",
      "ep.channels.desc": "共 {n} 条聚合商/渠道报价（OpenRouter、DeepInfra、SiliconFlow 等）。",
      "ep.shard.name": "按原厂分片（vendors/{vendor}.json）",
      "ep.shard.desc": "按需仅拉取单个原厂的轻量 JSON 分片（全部 {n} 家厂商可选）。",
      "aria.vendorShard": "选择原厂分片",
      "ep.cal.name": "法定节假日日历（calendars.json）",
      "ep.cal.desc": "用于解析分时定价中的 exclude_holidays 节假日豁免规则。",
      "ep.export.name": "表格与可读文档（CSV / Markdown）",
      "ep.export.desc": "适合 Excel 直接分析，或直接投喂 AI Agent / RAG 知识库。",
      "btn.open": "打开",
      "btn.download": "下载",
      "btn.copy": "复制",
      "btn.copied": "已复制",
      "aria.codeLang": "拉取示例语言",
      "btn.copyCode": "复制代码",
      "api.sec2Title": "二、New API「获取上游价格 → 选择价格来源」专用接口",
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
      "nav.catalog": "Model Pricing & Specs",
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
      "sheet.catalogTitle": "Public Model Pricing & Specs",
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
      "kpi.vendors": "Official Vendors",
      "kpi.specs": "With Specs",
      "kpi.perf": "AA v3 Bench",
      "kpi.channels": "Channel Quotes",
      "kpi.offpeak": "Off-Peak Models",
      "api.sec1Title": "1. Open Data Endpoints",
      "api.sec1Desc": "All prices are decimal strings per 1M tokens in both native currency and USD; unknown fields are omitted (never zero); official and third-party channel prices are strictly isolated.",
      "ep.meta.name": "Metadata & SHA256 Index",
      "ep.meta.desc": "Build timestamp, FX rate, {n} vendor shards directory, and SHA256 checksums.",
      "tag.recommended": "POPULAR",
      "ep.active.name": "Active Official Models (models-active.json)",
      "ep.active.desc": "{n} active official models, excluding retired legacy entries — ideal for production sync.",
      "ep.full.name": "Full Official Catalog (models.json)",
      "ep.full.desc": "{n} official models including legacy archives, off-peak rules, and AA v3 benchmarks.",
      "ep.channels.name": "Channel Reference Quotes (channels.json)",
      "ep.channels.desc": "{n} aggregator/channel quotes (OpenRouter, DeepInfra, SiliconFlow, etc.).",
      "ep.shard.name": "Per-Vendor Shards (vendors/{vendor}.json)",
      "ep.shard.desc": "Lightweight JSON shard for any single vendor ({n} official vendors available).",
      "aria.vendorShard": "Select vendor shard",
      "ep.cal.name": "Holiday Calendars (calendars.json)",
      "ep.cal.desc": "Public holiday dates used to evaluate exclude_holidays off-peak pricing rules.",
      "ep.export.name": "Spreadsheets & Docs (CSV / Markdown)",
      "ep.export.desc": "Ready for Excel analysis or direct ingestion by AI Agents and RAG pipelines.",
      "btn.open": "Open",
      "btn.download": "Download",
      "btn.copy": "Copy",
      "btn.copied": "Copied",
      "aria.codeLang": "Code snippet language",
      "btn.copyCode": "Copy Code",
      "api.sec2Title": "2. New API Upstream Pricing Endpoints",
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

  const SORT_OPTIONS_BY_LANG = {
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
  };

  const CAP_KEYS = ["reasoning", "vision", "tools", "structured", "cache", "offpeak", "perf"];

  const ROW_CAP_LABELS = {
    zh: { reasoning: "推理", vision: "视觉", audio: "音频", tools: "工具", structured: "结构化", doc: "文档" },
    en: { reasoning: "Reason", vision: "Vision", audio: "Audio", tools: "Tools", structured: "JSON", doc: "Docs" },
  };

  const MODALITY_LABELS = {
    zh: { text: "文本", image: "图像", audio: "音频", video: "视频", doc: "文档" },
    en: { text: "Text", image: "Image", audio: "Audio", video: "Video", doc: "Doc" },
  };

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
    "yi": "yi",
    "reflection": "reflection",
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
    navApi: $("#nav-api"),
    navCatalogCount: $("#nav-catalog-count"),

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
    ctxPills: $("#ctx-pills"),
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

  function getSortOptions() {
    return SORT_OPTIONS_BY_LANG[state.lang] || SORT_OPTIONS_BY_LANG.zh;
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
      el.textContent = t(key).replace("{n}", n);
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
    const specs = raw.specs || {};
    const perf = raw.performance || null;

    const inputMods = normalizeModalities(specs.input_modalities);
    const outputMods = normalizeModalities(specs.output_modalities);

    const hasVision = inputMods.includes("image") || inputMods.includes("video");
    const hasReasoning = Boolean(specs.reasoning);
    const hasTools = Boolean(specs.function_calling);
    const hasStructured = Boolean(specs.structured_outputs);
    const hasCache = hasPrice(pricing.cache_read) || hasPrice(pricing.cache_write)
      || Boolean(pricing.usd && (hasPrice(pricing.usd.cache_read) || hasPrice(pricing.usd.cache_write)));
    const hasOffpeak = Boolean(pricing.offpeak && (hasPrice(pricing.offpeak.input) || hasPrice(pricing.offpeak.output)));
    const hasPerf = Boolean(perf && typeof perf.output_tps === "number" && perf.output_tps > 0);

    const inputUsd = resolvePriceField(pricing, "input", "USD").usdNum;
    const outputUsd = resolvePriceField(pricing, "output", "USD").usdNum;
    const cacheReadUsd = resolvePriceField(pricing, "cache_read", "USD").usdNum;

    const key = `${basis}:${sourceKey}:${modelId}`;
    const capsList = [];
    if (hasReasoning) capsList.push("reasoning");
    if (hasVision) capsList.push("vision");
    if (inputMods.includes("audio")) capsList.push("audio");
    if (hasTools) capsList.push("tools");
    if (hasStructured) capsList.push("structured");
    if (inputMods.includes("doc")) capsList.push("doc");

    const releaseDate = raw.released_at || specs.release_date || "";

    const searchBlob = [
      modelId,
      raw.display_name,
      ...(Array.isArray(raw.aliases) ? raw.aliases : []),
      sourceKey,
      sourceNameZh,
      sourceNameEn,
      raw.publisher,
      ...inputMods.map((k) => `${MODALITY_LABELS.zh[k] || ""} ${MODALITY_LABELS.en[k] || ""}`),
      ...capsList.map((k) => `${ROW_CAP_LABELS.zh[k] || ""} ${ROW_CAP_LABELS.en[k] || ""}`),
      specs.open_weights ? "开源 open weights" : "",
      hasOffpeak ? "峰谷 分时 offpeak off-peak" : "",
      hasCache ? "缓存 cache" : "",
      hasPerf ? "aa 实测 吞吐 speed bench" : "",
    ].filter(Boolean).join(" ").toLowerCase();

    return {
      key,
      basis,
      raw,
      modelId,
      displayName: raw.display_name || "",
      sourceKey,
      sourceName: sourceNameZh,
      publisher: raw.publisher || "",
      isLegacy: Boolean(raw.legacy ?? raw.is_legacy),
      isStale: Boolean(raw.stale ?? raw.is_stale),
      pricing,
      specs,
      perf,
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
      },
      inputUsd,
      outputUsd,
      cacheReadUsd,
      contextWindow: Number(specs.context_window) || 0,
      maxOutput: Number(specs.max_output_tokens) || 0,
      tps: hasPerf ? perf.output_tps : null,
      ttft: perf && typeof perf.first_token_seconds === "number" ? perf.first_token_seconds : null,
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

  function updateStaticCountsFromData() {
    const activeCount = state.officialModels.filter((m) => !m.isLegacy).length;
    const legacyCount = state.officialModels.length - activeCount;
    const offpeakCount = state.officialModels.filter((m) => m.flags.offpeak).length;
    const perfCount = state.officialModels.filter((m) => m.flags.perf).length;
    const channelCount = state.meta && state.meta.counts ? state.meta.counts.channel_models : null;
    const vendorCount = state.meta && state.meta.counts ? state.meta.counts.vendors : Object.keys(state.vendorMap).length;

    els.navCatalogCount.textContent = String(activeCount);
    els.cntLegacy.textContent = String(legacyCount);

    const setPresetCnt = (name, val) => {
      const el = $(`[data-preset-cnt="${name}"]`);
      if (el && val !== null && val !== undefined) el.textContent = String(val);
    };
    setPresetCnt("active_official", activeCount);
    setPresetCnt("all_official", state.officialModels.length);
    if (channelCount !== null) setPresetCnt("channel", channelCount);
    setPresetCnt("offpeak", offpeakCount);
    setPresetCnt("perf", perfCount);

    const syncLabel = state.meta && state.meta.generated_at ? formatSyncStamp(state.meta.generated_at) : "";
    if (isEn()) {
      els.catalogSub.textContent =
        `${activeCount} active / ${state.officialModels.length} official models · ${vendorCount} vendors` +
        (channelCount !== null ? ` · ${channelCount} channel quotes` : "") +
        (syncLabel ? ` · Synced ${syncLabel}` : "");
      if (els.apiSub && state.meta) {
        const fxStr = (state.meta.exchange_rate && state.meta.exchange_rate.rate) || String(state.fxRate);
        els.apiSub.textContent =
          `Auto-synced daily from official vendor pricing & metadata · Base FX 1 USD = ${fxStr} CNY` +
          (syncLabel ? ` · Built ${syncLabel}` : "");
      }
    } else {
      els.catalogSub.textContent =
        `在售 ${activeCount} / 共 ${state.officialModels.length} 个原厂官方模型 · ${vendorCount} 家原厂` +
        (channelCount !== null ? ` · 另含 ${channelCount} 条渠道参考报价` : "") +
        (syncLabel ? ` · 同步于 ${syncLabel}` : "");
      if (els.apiSub && state.meta) {
        const fxStr = (state.meta.exchange_rate && state.meta.exchange_rate.rate) || String(state.fxRate);
        els.apiSub.textContent =
          `每日自动从原厂定价页与公开元数据同步构建 · 基准汇率 1 USD = ${fxStr} CNY` +
          (syncLabel ? ` · 最近构建 ${syncLabel}` : "");
      }
    }
  }

  /* ---------- Filtering & Sorting (Default: Newest Release Date First) ---------- */

  function getBaseDataset() {
    if (state.basis === "channel") return state.channelModels || [];
    if (state.includeLegacy) return state.officialModels;
    return state.officialModels.filter((m) => !m.isLegacy);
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
          return cmpNumAsc(a.inputUsd, b.inputUsd) || a.modelId.localeCompare(b.modelId);
        case "input_desc":
          return cmpNumDesc(a.inputUsd, b.inputUsd) || a.modelId.localeCompare(b.modelId);
        case "output_asc":
          return cmpNumAsc(a.outputUsd, b.outputUsd) || a.modelId.localeCompare(b.modelId);
        case "output_desc":
          return cmpNumDesc(a.outputUsd, b.outputUsd) || a.modelId.localeCompare(b.modelId);
        case "ctx_desc":
          return (b.contextWindow - a.contextWindow) || cmpNumAsc(a.inputUsd, b.inputUsd) || a.modelId.localeCompare(b.modelId);
        case "tps_desc":
          return cmpNumDesc(a.tps, b.tps) || a.modelId.localeCompare(b.modelId);
        case "id_asc":
          return a.modelId.localeCompare(b.modelId);
        case "id_desc":
          return b.modelId.localeCompare(a.modelId);
        case "release_desc":
        default: {
          // Newest release date first; models without release date placed after dated models;
          // tie-break same release day by data richness (AA v3 + specs + offpeak) then model ID.
          const ra = a.releaseDate || "";
          const rb = b.releaseDate || "";
          if (Boolean(ra) !== Boolean(rb)) return ra ? -1 : 1;
          if (ra !== rb) return rb.localeCompare(ra);
          if (a.isLegacy !== b.isLegacy) return a.isLegacy ? 1 : -1;
          const scoreA = (a.flags.perf ? 3 : 0) + (a.contextWindow > 0 ? 2 : 0) + (a.flags.offpeak ? 1 : 0);
          const scoreB = (b.flags.perf ? 3 : 0) + (b.contextWindow > 0 ? 2 : 0) + (b.flags.offpeak ? 1 : 0);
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

  function applyAndRender() {
    syncControlsUI();

    if (state.basis === "channel" && state.channelModels === null) {
      if (!state.channelLoading && !state.channelError) ensureChannelData();
      return;
    }

    const base = getBaseDataset();

    const capBase = base.filter((m) => {
      if (state.selectedVendors.size > 0 && !state.selectedVendors.has(m.sourceKey)) return false;
      if (state.minContext > 0 && m.contextWindow < state.minContext) return false;
      if (state.search) {
        const tokens = state.search.toLowerCase().trim().split(/\s+/).filter(Boolean);
        for (const tok of tokens) {
          if (!m.searchBlob.includes(tok)) return false;
        }
      }
      return true;
    });
    for (const cap of CAP_KEYS) {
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
    const isCatalog = state.view === "catalog";
    els.viewCatalog.hidden = !isCatalog;
    els.viewApi.hidden = isCatalog;
    els.sidebarFilters.hidden = !isCatalog;
    els.sheetInner.classList.toggle("api-narrow", !isCatalog);
    els.sheetTitle.textContent = isCatalog ? t("sheet.catalogTitle") : t("sheet.apiTitle");
    els.catalogSub.hidden = !isCatalog;
    els.apiSub.hidden = isCatalog;
    els.catalogHeadActions.hidden = !isCatalog;
    els.apiHeadActions.hidden = isCatalog;
    els.navCatalog.setAttribute("aria-current", isCatalog ? "page" : "false");
    els.navApi.setAttribute("aria-current", isCatalog ? "false" : "page");
    els.btnViewSwitch.setAttribute("data-target", isCatalog ? "api" : "catalog");
    els.btnViewSwitchLabel.textContent = isCatalog ? t("btn.switchToApi") : t("btn.switchToCatalog");
    if (els.iconSwitchApi) els.iconSwitchApi.toggleAttribute("hidden", !isCatalog);
    if (els.iconSwitchCatalog) els.iconSwitchCatalog.toggleAttribute("hidden", isCatalog);

    // Basis segmented
    $$("[data-basis]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-basis") === state.basis ? "true" : "false");
    });
    els.legacyToggleRow.hidden = state.basis === "channel";
    els.chkIncludeLegacy.checked = state.includeLegacy;
    els.vendorSectionTitle.textContent = state.basis === "channel" ? t("sb.vendorsChannel") : t("sb.vendorsOfficial");

    // Capability pills
    $$("#cap-chips .filter-chip").forEach((btn) => {
      const cap = btn.getAttribute("data-cap");
      btn.setAttribute("aria-pressed", state.caps.has(cap) ? "true" : "false");
    });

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
      release_desc: ["release", "↓"],
    };
    const activeArrow = arrowMap[state.sort] || [null, ""];
    $$("[data-arrow]").forEach((sp) => {
      sp.textContent = sp.getAttribute("data-arrow") === activeArrow[0] ? activeArrow[1] : "";
    });

    // Scope underline tabs
    let activePreset = "";
    if (state.basis === "channel") {
      activePreset = "channel";
    } else if (state.caps.size === 1 && state.caps.has("offpeak")) {
      activePreset = "offpeak";
    } else if (state.caps.size === 1 && state.caps.has("perf")) {
      activePreset = "perf";
    } else if (state.includeLegacy) {
      activePreset = "all_official";
    } else if (state.caps.size === 0) {
      activePreset = "active_official";
    }
    $$("#scope-tabs .utab").forEach((tab) => {
      tab.setAttribute("aria-selected", tab.getAttribute("data-preset") === activePreset ? "true" : "false");
    });

    // Column visibility headers
    for (const [col, visible] of Object.entries(state.columns)) {
      $$(`th[data-col-cell="${col}"]`).forEach((th) => {
        th.hidden = !visible;
      });
    }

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
    const resolved = resolvePriceField(m.pricing, field, state.currency);
    if (!resolved.text) return `${DASH_HTML}`;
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

  function renderTable() {
    const total = state.filtered.length;
    if (isEn()) {
      const basisName = state.basis === "channel" ? "channel models" : (state.includeLegacy ? "official models (incl. legacy)" : "active official models");
      els.resultSummary.innerHTML = `<strong>${total}</strong> ${basisName} matched`;
    } else {
      const basisName = state.basis === "channel" ? "第三方渠道模型" : (state.includeLegacy ? "官方模型（含已下架）" : "在售官方模型");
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

      const ctxMain = formatContext(m.contextWindow);
      const maxOut = formatContext(m.maxOutput);
      const ctxHtml = ctxMain
        ? `<div class="ctx-main mono">${escHtml(ctxMain)}</div>${maxOut ? `<div class="ctx-sub mono">${outPrefix} ${escHtml(maxOut)}</div>` : ""}`
        : `${DASH_HTML}`;

      const capsHtml = m.capsList.length
        ? `<div class="caps-wrap">${m.capsList.slice(0, 4).map((c) => `<span class="cap-tag${c === "reasoning" ? " hl" : ""}">${escHtml(formatRowCap(c))}</span>`).join("")}</div>`
        : `${DASH_HTML}`;

      let perfHtml = `${DASH_HTML}`;
      if (m.tps) {
        const pct = Math.max(12, Math.min(100, Math.round((Math.sqrt(m.tps) / Math.sqrt(400)) * 100)));
        const ttftStr = m.ttft !== null ? `<div class="price-sub mono">TTFT ${trimDecimal(m.ttft.toFixed(2))}s</div>` : "";
        perfHtml = `
          <div class="perf-wrap">
            <div class="price-main mono">${trimDecimal(m.tps.toFixed(1))} tok/s</div>
            <div class="perf-bar-track"><div class="perf-bar-fill" style="width:${pct}%"></div></div>
            ${ttftStr}
          </div>`;
      }

      const relHtml = m.releaseDate
        ? `<span class="mono" style="font-size:13px;color:var(--muted);">${escHtml(formatDateShort(m.releaseDate))}</span>`
        : `${DASH_HTML}`;

      return `
        <tr data-model-key="${escHtml(m.key)}" class="${selected ? "is-selected" : ""}">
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
          </td>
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
      `<span class="cap-tag${m.basis === "official" ? " hl" : ""}">${m.basis === "official" ? (isEn() ? "Official" : "原厂官方价") : (isEn() ? "Channel Quote" : "第三方渠道参考价")}</span>`,
    ];
    if (m.publisher && m.publisher !== m.sourceKey) subBits.push(`<span>${isEn() ? "Author: " : "模型作者："}${escHtml(m.publisher)}</span>`);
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
    if (m.inputUsd !== null || m.outputUsd !== null) {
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
    kvRows.push([isEn() ? "Context Window" : "上下文窗口", formatContext(m.contextWindow) ? `${formatContext(m.contextWindow)} (${m.contextWindow.toLocaleString()} tokens)` : DASH]);
    kvRows.push([isEn() ? "Max Output" : "最大输出", formatContext(m.maxOutput) ? `${formatContext(m.maxOutput)} (${m.maxOutput.toLocaleString()} tokens)` : DASH]);
    kvRows.push([isEn() ? "Input Modalities" : "输入模态", inModStr || DASH]);
    kvRows.push([isEn() ? "Output Modalities" : "输出模态", outModStr || DASH]);
    kvRows.push([isEn() ? "Capabilities" : "核心能力", capStr || DASH]);
    if (m.specs.open_weights) kvRows.push([isEn() ? "Weights" : "权重开放", isEn() ? "Open Weights" : "开源权重 (Open Weights)"]);
    if (m.specs.reasoning_mode) kvRows.push([isEn() ? "Reasoning Mode" : "思考模式", String(m.specs.reasoning_mode)]);
    if (Array.isArray(m.specs.reasoning_effort) && m.specs.reasoning_effort.length) {
      kvRows.push([isEn() ? "Reasoning Effort" : "推理强度档位", m.specs.reasoning_effort.join(" / ")]);
    }
    kvRows.push([isEn() ? "Native Currency" : "原币种", m.pricing.currency || DASH]);
    if (m.releaseDate) kvRows.push([isEn() ? "Release Date" : "发布日期", formatDateShort(m.releaseDate)]);
    if (m.specs.knowledge_cutoff) kvRows.push([isEn() ? "Knowledge Cutoff" : "知识截止", String(m.specs.knowledge_cutoff)]);
    if (m.pricing.observed_at) kvRows.push([isEn() ? "Price Observed" : "价格核验时间", formatSyncStamp(m.pricing.observed_at)]);
    if (Array.isArray(m.specs.sources) && m.specs.sources.length) kvRows.push([isEn() ? "Spec Sources" : "规格数据来源", m.specs.sources.join(" / ")]);

    let perfSection = "";
    if (m.perf) {
      const pCards = [];
      if (typeof m.perf.output_tps === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Output Speed" : "输出吞吐速度"}</div><div class="detail-v mono">${trimDecimal(m.perf.output_tps.toFixed(1))}<small>tok/s</small></div></div>`);
      }
      if (typeof m.perf.first_token_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Time to First Token (TTFT)" : "首 Token 延迟 (TTFT)"}</div><div class="detail-v mono">${trimDecimal(m.perf.first_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (typeof m.perf.first_answer_token_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "First Answer Token" : "首答案 Token 延迟"}</div><div class="detail-v mono">${trimDecimal(m.perf.first_answer_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (typeof m.perf.median_e2e_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">${isEn() ? "Median E2E Latency" : "中位端到端耗时"}</div><div class="detail-v mono">${trimDecimal(m.perf.median_e2e_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (pCards.length) {
        perfSection = `
          <div class="drawer-section">
            <h3>${isEn() ? "Artificial Analysis v3 Benchmarks" : "Artificial Analysis v3 实测性能"}</h3>
            <div class="detail-grid">${pCards.join("")}</div>
            ${m.perf.checked_at ? `<div style="margin-top:6px;font-size:12px;color:var(--faint);">${isEn() ? "Source: " : "来源："}${escHtml(m.perf.source || "artificial-analysis")} · ${isEn() ? "Sampled " : "采样于 "}${escHtml(formatSyncStamp(m.perf.checked_at))}</div>` : ""}
          </div>`;
      }
    }

    const curTag = state.currency === "native" ? t("currency.native") : state.currency;
    const pricingTitle = m.flags.offpeak
      ? (isEn() ? `Pricing (per 1M tokens · ${curTag} · Peak / Off-Peak)` : `定价（每 1M tokens · ${curTag} · 含峰谷分时）`)
      : (isEn() ? `Standard Pricing (per 1M tokens · ${curTag})` : `标准定价（每 1M tokens · ${curTag}）`);
    els.drawerBody.innerHTML = `
      <div class="drawer-section">
        <h3>${pricingTitle}</h3>
        <div class="detail-grid">
          ${priceCard(isEn() ? "Input" : "输入价格", pIn, opIn)}
          ${priceCard(isEn() ? "Output" : "输出价格", pOut, opOut)}
          ${priceCard(isEn() ? "Cache Read" : "提示词缓存读取", pCR, opCR)}
          ${priceCard(isEn() ? "Cache Write" : "提示词缓存写入", pCW, opCW)}
        </div>
        ${scheduleFootnoteHtml}
      </div>
      ${calcHtml}
      ${perfSection}
      <div class="drawer-section">
        <h3>${isEn() ? "Specs & Provenance" : "规格与溯源信息"}</h3>
        <div class="kv-list">
          ${kvRows.map(([k, v]) => `<div class="kv-item"><span>${escHtml(k)}</span><span class="num">${escHtml(v)}</span></div>`).join("")}
        </div>
      </div>
    `;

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

    els.drawerCopyId.onclick = () => copyText(m.modelId, isEn() ? `Copied Model ID: ${m.modelId}` : `已复制模型 ID：${m.modelId}`);
    syncDrawerCompareButton(m);
    els.drawerCompareToggle.onclick = () => {
      toggleCompare(m.key);
      syncDrawerCompareButton(m);
    };

    if (m.basis === "official" && state.vendorMap[m.sourceKey] && state.vendorMap[m.sourceKey].path) {
      const relPath = state.vendorMap[m.sourceKey].path.replace(/^\/+/, "");
      els.drawerJsonLink.href = `./${relPath}`;
      els.drawerJsonLink.textContent = isEn() ? `${m.sourceKey}.json Raw →` : `${m.sourceKey}.json 原始数据 →`;
    } else {
      els.drawerJsonLink.href = m.basis === "channel" ? "./api/v1/channels.json" : "./api/v1/models.json";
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
    els.compareTray.classList.toggle("open", n > 0 && state.view === "catalog");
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

    const minIn = bestMin((m) => m.inputUsd);
    const minOut = bestMin((m) => m.outputUsd);
    const minCr = bestMin((m) => m.cacheReadUsd);
    const maxCtx = bestMax((m) => m.contextWindow);
    const maxOutTok = bestMax((m) => m.maxOutput);
    const maxTps = bestMax((m) => m.tps);
    const minTtft = bestMin((m) => m.ttft);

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
      const r = resolvePriceField(m.pricing, field, cur);
      return r.text ? `<span class="mono">${escHtml(r.text)}</span>` : `${DASH_HTML}`;
    };

    els.compareModalBody.innerHTML = `
      <table class="cmp-table">
        <thead><tr><th>${isEn() ? "Metric" : "对比维度"}</th>${colHead}</tr></thead>
        <tbody>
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
          ${makeRow(isEn() ? "AA v3 Speed" : "AA v3 吞吐", (m) => m.tps ? `<span class="mono">${trimDecimal(m.tps.toFixed(1))} tok/s</span>` : `${DASH_HTML}`, (m) => maxTps !== null && m.tps === maxTps)}
          ${makeRow(isEn() ? "TTFT" : "首 Token 延迟", (m) => m.ttft !== null ? `<span class="mono">${trimDecimal(m.ttft.toFixed(2))} s</span>` : `${DASH_HTML}`, (m) => minTtft !== null && m.ttft === minTtft)}
          ${makeRow(isEn() ? "Input Modalities" : "输入模态", (m) => m.inputMods.length ? escHtml(formatModalityList(m.inputMods).join(" / ")) : `${DASH_HTML}`)}
          ${makeRow(isEn() ? "Capabilities" : "核心能力", (m) => m.capsList.length ? escHtml(m.capsList.map(formatRowCap).join(" · ")) : `${DASH_HTML}`)}
          ${makeRow(isEn() ? "Release Date" : "发布日期", (m) => m.releaseDate ? `<span class="mono">${escHtml(formatDateShort(m.releaseDate))}</span>` : `${DASH_HTML}`)}
        </tbody>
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
      "model_id", "basis", "source", "publisher", "currency",
      "input_per_1m", "output_per_1m", "cache_read_per_1m", "cache_write_per_1m",
      "input_usd_per_1m", "output_usd_per_1m", "context_window", "max_output_tokens",
      "capabilities", "aa_output_tps", "aa_ttft_seconds", "release_date", "is_legacy",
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
        m.modelId, m.basis, m.sourceKey, m.publisher, p.currency || "",
        p.input || "", p.output || "", p.cache_read || "", p.cache_write || "",
        usd.input || (p.currency === "USD" ? (p.input || "") : ""),
        usd.output || (p.currency === "USD" ? (p.output || "") : ""),
        m.contextWindow || "", m.maxOutput || "", m.capsList.map(formatRowCap).join("|"),
        m.tps !== null ? m.tps : "", m.ttft !== null ? m.ttft : "",
        m.releaseDate, m.isLegacy ? "true" : "false",
      ].map(csvCell).join(","));
    }

    const blob = new Blob(["\uFEFF" + lines.join("\r\n")], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `pricemap-${state.basis}-${new Date().toISOString().slice(0, 10)}.csv`;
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
      ? "# Fetch active official model pricing, specs & AA v3 benchmarks"
      : "# 拉取在售原厂模型价格、规格与 AA v3 实测吞吐";
    const cdnComment = isEn()
      ? "# Fetch globally via jsDelivr CDN (auto-synced daily from data branch)"
      : "# 通过 jsDelivr CDN 全球边缘拉取（与主站同源 data 分支每日自动同步）";
    const snippets = {
      curl: `${curlComment}
curl -s "${base}/api/v1/models-active.json" | jq '.models[0]'`,
      python: `import urllib.request, json

url = "${base}/api/v1/models-active.json"
data = json.loads(urllib.request.urlopen(url).read())
for m in data["models"][:5]:
    p = m["pricing"]
    print(m["id"], p.get("currency"), p.get("input"), "/", p.get("output"))`,
      node: `const res = await fetch("${base}/api/v1/models-active.json");
const { models, exchange_rate } = await res.json();
console.log("FX:", exchange_rate.rate, "Models:", models.length);
console.log(models[0]);`,
      cdn: `${cdnComment}
curl -s "https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data/api/v1/models-active.json" | jq '.models[0]'`,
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
    state.view = viewName === "api" ? "api" : "catalog";
    closeMobileSidebar();
    closeAllSelects();
    syncControlsUI();
    syncCompareTray();
    syncAnimatedIndicators();
    if (updateHash) {
      const targetHash = state.view === "api" ? "#api" : "#catalog";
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
    els.navApi.addEventListener("click", () => setView("api"));

    let searchDebounce = null;
    const handleSearchInput = (val) => {
      state.search = val;
      if (els.globalSearch.value !== val) els.globalSearch.value = val;
      if (els.mobileSearch.value !== val) els.mobileSearch.value = val;
      if (state.view !== "catalog") setView("catalog");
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

    $$("table.catalog-table thead th.sortable").forEach((th) => {
      th.addEventListener("click", () => {
        const baseSort = th.getAttribute("data-sort");
        if (baseSort === "input_asc") state.sort = state.sort === "input_asc" ? "input_desc" : "input_asc";
        else if (baseSort === "output_asc") state.sort = state.sort === "output_asc" ? "output_desc" : "output_asc";
        else if (baseSort === "id_asc") state.sort = state.sort === "id_asc" ? "id_desc" : "id_asc";
        else state.sort = state.sort === baseSort ? "release_desc" : baseSort;
        applyAndRender();
      });
    });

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
        if (state.view !== "catalog") setView("catalog");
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
    window.addEventListener("hashchange", () => {
      if (window.location.hash === "#api") setView("api", false);
      else setView("catalog", false);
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
    const initialHash = window.location.hash === "#api" ? "api" : "catalog";
    setView(initialHash, false);
    loadInitialData();
  }

  init();
})();
