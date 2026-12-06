(() => {
  "use strict";

  const PAGE_SIZE = 60;
  const MAX_COMPARE = 4;
  const DASH = "\u2014";
  const DASH_HTML = `<span class="dash">${DASH}</span>`;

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

  const FLAGSHIP_VENDOR_TIER = {
    "openai": 1,
    "anthropic": 1,
    "google-gemini": 1,
    "deepseek": 1,
    "xai": 1,
    "alibaba-qwen": 1,
    "bytedance-ark": 1,
    "zhipu-glm": 1,
    "moonshot-kimi": 1,
    "minimax": 1,
    "mistral": 2,
    "cohere": 2,
    "amazon-bedrock": 2,
    "tencent-hunyuan": 2,
    "baidu-qianfan": 2,
    "openrouter": 1,
    "siliconflow": 1,
    "deepinfra": 1,
    "together-ai": 2,
    "fireworks-ai": 2,
    "novita": 2,
  };

  const CAP_LABELS = {
    reasoning: "深度推理",
    vision: "视觉 / 图像",
    tools: "工具调用",
    structured: "结构化输出",
    cache: "提示词缓存",
    offpeak: "峰谷分时",
    perf: "AA v3 实测",
  };

  const state = {
    view: "catalog", // "catalog" | "api"
    meta: null,
    fxRate: 7.0,
    vendorMap: {}, // source_id -> { id, name, path, count }
    officialModels: [],
    channelModels: null, // lazy-loaded
    channelLoading: false,
    channelError: null,
    officialError: null,

    // Filters
    basis: "official", // "official" | "channel"
    includeLegacy: false,
    search: "",
    caps: new Set(),
    minContext: 0,
    selectedVendors: new Set(),
    vendorSearch: "",

    // Presentation
    currency: "native", // "native" | "USD" | "CNY"
    sort: "default",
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
    compareMap: new Map(), // uniqueKey -> normalized model record
    codeLang: "curl",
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
    fxStamp: $("#fx-stamp"),
    sheetTitle: $("#sheet-title"),
    catalogHeadActions: $("#catalog-head-actions"),
    apiHeadActions: $("#api-head-actions"),
    apiSub: $("#api-sub"),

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
    sortSelect: $("#sort-select"),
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

    apiVendorSelect: $("#api-vendor-select"),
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
      showToast("复制失败，请手动选中复制");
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
    if (tokens >= 1024 && tokens % 1024 === 0) {
      return `${tokens / 1024}K`;
    }
    if (tokens >= 1000) {
      const k = Math.round(tokens / 1000);
      return `${k}K`;
    }
    return String(tokens);
  }

  function formatDateShort(iso) {
    if (!iso) return "";
    const s = String(iso);
    if (s.length >= 10) return s.slice(0, 10);
    return s;
  }

  function formatSyncStamp(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    const pad = (x) => String(x).padStart(2, "0"); // taste-skill-ignore: ISO clock date padding
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function normalizeModalities(arr) {
    if (!Array.isArray(arr) || !arr.length) return [];
    const seen = new Set();
    const out = [];
    const add = (label) => {
      if (!seen.has(label)) {
        seen.add(label);
        out.push(label);
      }
    };
    for (const raw of arr) {
      const t = String(raw || "").toLowerCase();
      if (!t) continue;
      if (t.includes("text")) add("文本");
      if (t.includes("image") || t.includes("vision") || t.includes("photo")) add("图像");
      if (t.includes("audio") || t.includes("speech") || t.includes("voice")) add("音频");
      if (t.includes("video")) add("视频");
      if (t.includes("pdf") || t.includes("doc") || t.includes("file") || t.includes("office")) add("文档");
    }
    return out;
  }

  /* ---------- Pricing Conversion & Display ---------- */

  // Resolves a single pricing field ("input" | "output" | "cache_read" | "cache_write")
  // strictly honoring AGENTS.md: unknown is null (never 0), native strings preserved.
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
        let sub = null;
        if (nativeCur !== "USD" && hasPrice(usdRaw)) {
          sub = `≈ $${trimDecimal(usdRaw)}`;
        }
        return { text: display, sub, usdNum };
      }
      if (hasPrice(usdRaw)) {
        return { text: `$${trimDecimal(usdRaw)}`, sub: null, usdNum };
      }
      return { text: null, sub: null, usdNum: null };
    }

    if (targetCurrency === "USD") {
      if (hasPrice(usdRaw)) {
        const sub = nativeCur !== "USD" && hasPrice(nativeRaw)
          ? `原价 ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}`
          : null;
        return { text: `$${trimDecimal(usdRaw)}`, sub, usdNum };
      }
      if (usdNum !== null) {
        return {
          text: `$${formatFloat(usdNum)}`,
          sub: nativeCur !== "USD" && hasPrice(nativeRaw) ? `原价 ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}` : null,
          usdNum,
        };
      }
      return { text: null, sub: null, usdNum: null };
    }

    // targetCurrency === "CNY"
    if (nativeCur === "CNY" && hasPrice(nativeRaw)) {
      return { text: `¥${trimDecimal(nativeRaw)}`, sub: null, usdNum };
    }
    if (usdNum !== null) {
      const cnyVal = usdNum * state.fxRate;
      const sub = hasPrice(nativeRaw) ? `原价 ${currencySymbol(nativeCur)}${trimDecimal(nativeRaw)}` : null;
      return { text: `¥${formatFloat(cnyVal)}`, sub, usdNum };
    }
    return { text: null, sub: null, usdNum: null };
  }

  function resolveOffpeakPrice(pricingObj, field, targetCurrency) {
    if (!pricingObj || !pricingObj.offpeak) return null;
    const op = pricingObj.offpeak;
    const wrapped = {
      currency: pricingObj.currency || "USD",
      [field]: op[field],
      usd: op.usd || null,
    };
    return resolvePriceField(wrapped, field, targetCurrency).text;
  }

  /* ---------- Normalization of Raw JSON Models ---------- */

  function normalizeModel(raw, basis) {
    const modelId = raw.id || raw.model_id || "";
    const sourceKey = basis === "channel"
      ? (raw.channel_source || raw.source_id || "unknown")
      : (raw.source_id || "unknown");

    const sourceName = basis === "channel"
      ? (CHANNEL_NAMES[sourceKey] || sourceKey)
      : ((state.vendorMap[sourceKey] && state.vendorMap[sourceKey].name) || sourceKey);

    const pricing = raw.pricing || {};
    const specs = raw.specs || {};
    const perf = raw.performance || null;

    const inputMods = normalizeModalities(specs.input_modalities);
    const outputMods = normalizeModalities(specs.output_modalities);

    const hasVision = inputMods.includes("图像") || inputMods.includes("视频");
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
    if (hasReasoning) capsList.push("推理");
    if (hasVision) capsList.push("视觉");
    if (inputMods.includes("音频")) capsList.push("音频");
    if (hasTools) capsList.push("工具");
    if (hasStructured) capsList.push("结构化");
    if (inputMods.includes("文档")) capsList.push("文档");

    const releaseDate = raw.released_at || specs.release_date || "";

    const searchBlob = [
      modelId,
      raw.display_name,
      ...(Array.isArray(raw.aliases) ? raw.aliases : []),
      sourceKey,
      sourceName,
      raw.publisher,
      ...inputMods,
      ...capsList,
      specs.open_weights ? "开源 open weights" : "",
      hasOffpeak ? "峰谷 分时 offpeak" : "",
      hasCache ? "缓存 cache" : "",
      hasPerf ? "aa 实测 吞吐" : "",
    ].filter(Boolean).join(" ").toLowerCase();

    return {
      key,
      basis,
      raw,
      modelId,
      displayName: raw.display_name || "",
      sourceKey,
      sourceName,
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
        els.fxStamp.textContent = `1 USD = ${meta.exchange_rate.rate} CNY`;
      }

      state.vendorMap = {};
      if (Array.isArray(meta.vendors)) {
        for (const v of meta.vendors) {
          state.vendorMap[v.id] = v;
        }
        populateApiVendorPicker(meta.vendors);
      }

      const rawList = Array.isArray(modelsDoc.models) ? modelsDoc.models : [];
      state.officialModels = rawList.map((m) => normalizeModel(m, "official"));

      updateStaticCountsFromData();
      applyAndRender();
    } catch (err) {
      state.officialError = err.message || "网络异常";
      els.resultSummary.textContent = `公开数据加载失败：${state.officialError}`;
      els.catalogTbody.innerHTML = "";
      els.emptyMsg.textContent = `无法加载 ./api/v1/models.json（${state.officialError}），请刷新重试。`;
      els.emptyState.hidden = false;
    }
  }

  async function ensureChannelData() {
    if (state.channelModels !== null || state.channelLoading) return;
    state.channelLoading = true;
    state.channelError = null;
    els.resultSummary.textContent = "正在加载第三方渠道参考报价（channels.json）…";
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
      state.channelError = err.message || "网络异常";
      showToast(`渠道数据加载失败：${state.channelError}`);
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

  /* ---------- Filtering, Facet Counts & Sorting ---------- */

  function getBaseDataset() {
    if (state.basis === "channel") {
      return state.channelModels || [];
    }
    if (state.includeLegacy) {
      return state.officialModels;
    }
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
    if (state.minContext > 0 && m.contextWindow < state.minContext) {
      return false;
    }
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
        case "release_desc": {
          const ra = a.releaseDate || "";
          const rb = b.releaseDate || "";
          if (ra !== rb) return rb.localeCompare(ra);
          return a.modelId.localeCompare(b.modelId);
        }
        case "id_asc":
          return a.modelId.localeCompare(b.modelId);
        case "id_desc":
          return b.modelId.localeCompare(a.modelId);
        case "default":
        default: {
          // Flagship editorial order: active first -> vendor tier (top labs interleaved!) -> richness (AA v3 + specs + offpeak) -> newest release -> model ID
          if (a.isLegacy !== b.isLegacy) return a.isLegacy ? 1 : -1;
          const tierA = FLAGSHIP_VENDOR_TIER[a.sourceKey] || 3;
          const tierB = FLAGSHIP_VENDOR_TIER[b.sourceKey] || 3;
          if (tierA !== tierB) return tierA - tierB;
          const scoreA = (a.flags.perf ? 4 : 0) + (a.contextWindow > 0 ? 2 : 0) + (a.flags.offpeak ? 2 : 0);
          const scoreB = (b.flags.perf ? 4 : 0) + (b.contextWindow > 0 ? 2 : 0) + (b.flags.offpeak ? 2 : 0);
          if (scoreA !== scoreB) return scoreB - scoreA;
          const ra = a.releaseDate || "";
          const rb = b.releaseDate || "";
          if (ra !== rb) return rb.localeCompare(ra);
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
      if (!state.channelLoading && !state.channelError) {
        ensureChannelData();
      }
      return;
    }

    const base = getBaseDataset();

    // Update capability chip counts against base + search + minContext + selectedVendors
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
    for (const cap of Object.keys(CAP_LABELS)) {
      const cntEl = $(`[data-cap-cnt="${cap}"]`);
      if (cntEl) {
        let c = 0;
        for (const m of capBase) if (m.flags[cap]) c++;
        cntEl.textContent = String(c);
      }
    }

    // Build vendor facet counts after non-vendor filters
    const nonVendorMatches = base.filter(matchesNonVendorFilters);
    const vendorCounts = new Map();
    const vendorNames = new Map();
    for (const m of base) {
      if (!vendorNames.has(m.sourceKey)) vendorNames.set(m.sourceKey, m.sourceName);
    }
    for (const m of nonVendorMatches) {
      vendorCounts.set(m.sourceKey, (vendorCounts.get(m.sourceKey) || 0) + 1);
    }
    renderVendorList(vendorNames, vendorCounts);

    // Final filtered + sorted list
    const filtered = state.selectedVendors.size > 0
      ? nonVendorMatches.filter((m) => state.selectedVendors.has(m.sourceKey))
      : nonVendorMatches;

    state.filtered = sortModels(filtered);

    renderActiveChips();
    renderTable();
  }

  /* ---------- UI Rendering ---------- */

  function syncControlsUI() {
    // View panels & buttons
    const isCatalog = state.view === "catalog";
    els.viewCatalog.hidden = !isCatalog;
    els.viewApi.hidden = isCatalog;
    els.sidebarFilters.hidden = !isCatalog;
    els.sheetTitle.textContent = isCatalog ? "公开模型价格与规格库" : "开放数据接口 & New API 上游价格源";
    els.catalogSub.hidden = !isCatalog;
    els.apiSub.hidden = isCatalog;
    els.catalogHeadActions.hidden = !isCatalog;
    els.apiHeadActions.hidden = isCatalog;
    els.navCatalog.setAttribute("aria-current", isCatalog ? "page" : "false");
    els.navApi.setAttribute("aria-current", isCatalog ? "false" : "page");
    els.btnViewSwitch.setAttribute("data-target", isCatalog ? "api" : "catalog");
    els.btnViewSwitchLabel.textContent = isCatalog ? "API 与 New API 接入" : "浏览模型价格库";
    if (els.iconSwitchApi) els.iconSwitchApi.toggleAttribute("hidden", !isCatalog);
    if (els.iconSwitchCatalog) els.iconSwitchCatalog.toggleAttribute("hidden", isCatalog);

    // Basis controls
    $$("[data-basis]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-basis") === state.basis ? "true" : "false");
    });
    els.legacyToggleRow.hidden = state.basis === "channel";
    els.chkIncludeLegacy.checked = state.includeLegacy;
    els.vendorSectionTitle.textContent = state.basis === "channel" ? "第三方渠道来源" : "原厂厂商";

    // Capability chips
    $$("#cap-chips .filter-chip").forEach((btn) => {
      const cap = btn.getAttribute("data-cap");
      btn.setAttribute("aria-pressed", state.caps.has(cap) ? "true" : "false");
    });

    // Context pills
    $$("#ctx-pills .ctx-pill").forEach((btn) => {
      const v = Number(btn.getAttribute("data-ctx")) || 0;
      btn.setAttribute("aria-pressed", v === state.minContext ? "true" : "false");
    });

    // Currency segmented
    $$("[data-currency]").forEach((btn) => {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-currency") === state.currency ? "true" : "false");
    });

    // Sort select & table header arrows
    if (els.sortSelect.value !== state.sort) {
      const hasOption = Array.from(els.sortSelect.options).some((o) => o.value === state.sort);
      els.sortSelect.value = hasOption ? state.sort : "default";
    }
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

    // Reset & badge counts
    const activeCount = countActiveFilters();
    els.btnResetFilters.hidden = activeCount === 0;
    els.btnVendorsClear.hidden = state.selectedVendors.size === 0;
    els.reopenFilterBadge.hidden = activeCount === 0;
    els.reopenFilterBadge.textContent = String(activeCount);

    // Search clear toggle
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
      els.vendorList.innerHTML = `<div style="padding:8px 6px;font-size:12.5px;color:var(--faint);">无匹配来源</div>`;
      return;
    }

    els.vendorList.innerHTML = filtered.map((v) => `
      <label class="check-row" style="${v.count === 0 && !v.checked ? "opacity:0.5;" : ""}">
        <span class="check-row-left">
          <input type="checkbox" data-vendor-id="${escHtml(v.id)}" ${v.checked ? "checked" : ""} />
          <span class="lbl" title="${escHtml(v.name)}">${escHtml(v.name)}</span>
        </span>
        <span class="cnt num">${v.count}</span>
      </label>
    `).join("");
  }

  function renderActiveChips() {
    const chips = [];
    if (state.search.trim()) {
      chips.push({ label: `搜索：${state.search.trim()}`, action: "clear_search" });
    }
    if (state.basis === "channel") {
      chips.push({ label: "口径：第三方渠道价", action: "clear_basis" });
    } else if (state.includeLegacy) {
      chips.push({ label: "包含已下架历史模型", action: "clear_legacy" });
    }
    for (const cap of state.caps) {
      chips.push({ label: `能力：${CAP_LABELS[cap] || cap}`, action: `cap:${cap}` });
    }
    if (state.minContext > 0) {
      chips.push({ label: `上下文 ≥ ${formatContext(state.minContext)}`, action: "clear_ctx" });
    }
    for (const vid of state.selectedVendors) {
      const label = state.basis === "channel"
        ? (CHANNEL_NAMES[vid] || vid)
        : ((state.vendorMap[vid] && state.vendorMap[vid].name) || vid);
      chips.push({ label: `${state.basis === "channel" ? "渠道" : "厂商"}：${label}`, action: `vendor:${vid}` });
    }

    if (!chips.length) {
      els.activeChips.hidden = true;
      els.activeChips.innerHTML = "";
      return;
    }

    els.activeChips.hidden = false;
    els.activeChips.innerHTML = chips.map((c) => `
      <span class="active-chip">
        <span>${escHtml(c.label)}</span>
        <button type="button" data-chip-rm="${escHtml(c.action)}" aria-label="移除筛选 ${escHtml(c.label)}">×</button>
      </span>
    `).join("") + `<button type="button" class="sb-reset" data-chip-rm="all" style="margin-left:4px;">清除全部</button>`;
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
    if (!resolved.text) {
      return `${DASH_HTML}`;
    }
    const offpeakText = resolveOffpeakPrice(m.pricing, field, state.currency);
    let subHtml = "";
    if (offpeakText) {
      subHtml = `<div class="price-sub offpeak mono">谷时 ${escHtml(offpeakText)}</div>`;
    } else if (resolved.sub) {
      subHtml = `<div class="price-sub mono">${escHtml(resolved.sub)}</div>`;
    }
    return `<div class="price-main mono">${escHtml(resolved.text)}</div>${subHtml}`;
  }

  function renderCacheCell(m) {
    const cr = resolvePriceField(m.pricing, "cache_read", state.currency).text;
    const cw = resolvePriceField(m.pricing, "cache_write", state.currency).text;
    if (!cr && !cw) return `${DASH_HTML}`;
    const readHtml = cr ? `<div class="price-main mono">读 ${escHtml(cr)}</div>` : `<div class="price-main dash">读 ${DASH}</div>`;
    const writeHtml = cw ? `<div class="price-sub mono">写 ${escHtml(cw)}</div>` : "";
    return `${readHtml}${writeHtml}`;
  }

  function renderTable() {
    const total = state.filtered.length;
    const basisName = state.basis === "channel" ? "第三方渠道模型" : (state.includeLegacy ? "官方模型（含已下架）" : "在售官方模型");
    els.resultSummary.innerHTML = `共匹配 <strong>${total}</strong> 个${basisName}`;

    if (total === 0) {
      els.catalogTbody.innerHTML = "";
      els.emptyMsg.textContent = "当前筛选条件下暂无匹配模型，可放宽条件或切换至第三方渠道视图。";
      els.emptyState.hidden = false;
      els.listFooter.hidden = true;
      return;
    }

    els.emptyState.hidden = true;
    const visibleSlice = state.filtered.slice(0, state.limit);

    const cols = state.columns;
    const rowsHtml = visibleSlice.map((m) => {
      const checked = state.compareMap.has(m.key);
      const selected = state.activeDrawerKey === m.key;

      const metaTags = [`<span class="vendor-pill">${escHtml(m.sourceName)}</span>`];
      if (m.basis === "channel" && m.publisher) {
        metaTags.push(`<span>作者 ${escHtml(m.publisher)}</span>`);
      }
      if (m.flags.offpeak) {
        metaTags.push(`<span class="status-tag offpeak">分时优惠</span>`);
      }
      if (m.isLegacy) {
        metaTags.push(`<span class="status-tag legacy">已下架</span>`);
      } else if (m.isStale) {
        metaTags.push(`<span class="status-tag stale">待复核</span>`);
      }

      const ctxMain = formatContext(m.contextWindow);
      const maxOut = formatContext(m.maxOutput);
      const ctxHtml = ctxMain
        ? `<div class="ctx-main mono">${escHtml(ctxMain)}</div>${maxOut ? `<div class="ctx-sub mono">输出 ${escHtml(maxOut)}</div>` : ""}`
        : `${DASH_HTML}`;

      const capsHtml = m.capsList.length
        ? `<div class="caps-wrap">${m.capsList.slice(0, 4).map((c) => `<span class="cap-tag${c === "推理" ? " hl" : ""}">${escHtml(c)}</span>`).join("")}</div>`
        : `${DASH_HTML}`;

      let perfHtml = `${DASH_HTML}`;
      if (m.tps) {
        // Sqrt scale capped at 400 tok/s so typical 30-250 tok/s differences stay visually crisp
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
            <input class="cmp-box" type="checkbox" data-cmp-key="${escHtml(m.key)}" ${checked ? "checked" : ""} aria-label="加入对比 ${escHtml(m.modelId)}" />
          </td>
          <td class="model-cell">
            <div class="model-id-row">
              <span class="model-id mono" title="${escHtml(m.modelId)}">${escHtml(m.modelId)}</span>
              <button class="quick-copy" type="button" data-copy-id="${escHtml(m.modelId)}" title="复制模型 ID">复制</button>
            </div>
            <div class="model-meta">${metaTags.join("")}</div>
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
      els.listFooter.hidden = false;
      els.footerCount.textContent = `当前显示 ${visibleSlice.length} / ${total} 个模型`;
      els.btnLoadMore.textContent = `再加载 ${Math.min(PAGE_SIZE, total - visibleSlice.length)} 条`;
      els.btnLoadMore.hidden = false;
      els.btnShowAll.hidden = false;
    } else if (total > PAGE_SIZE) {
      els.listFooter.hidden = false;
      els.footerCount.textContent = `已全部显示 ${total} 个模型`;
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
    if (state.channelModels) {
      found = state.channelModels.find((m) => m.key === key);
    }
    return found || state.compareMap.get(key) || null;
  }

  function openDetailDrawer(key) {
    const m = findModelByKey(key);
    if (!m) return;
    state.activeDrawerKey = key;

    // Highlight selected row without full re-render
    $$("tr.is-selected", els.catalogTbody).forEach((tr) => tr.classList.remove("is-selected"));
    const targetTr = $(`tr[data-model-key="${CSS.escape(key)}"]`, els.catalogTbody);
    if (targetTr) targetTr.classList.add("is-selected");

    els.drawerTitle.textContent = m.modelId;

    const subBits = [
      `<span class="vendor-pill">${escHtml(m.sourceName)}</span>`,
      `<span class="cap-tag${m.basis === "official" ? " hl" : ""}">${m.basis === "official" ? "原厂官方价" : "第三方渠道参考价"}</span>`,
    ];
    if (m.publisher && m.publisher !== m.sourceKey) {
      subBits.push(`<span>模型作者：${escHtml(m.publisher)}</span>`);
    }
    if (m.isLegacy) subBits.push(`<span class="status-tag legacy">已下架</span>`);
    if (m.isStale) subBits.push(`<span class="status-tag stale">待复核</span>`);
    els.drawerSub.innerHTML = subBits.join("");

    // Pricing Cards (2x2)
    const pIn = resolvePriceField(m.pricing, "input", state.currency);
    const pOut = resolvePriceField(m.pricing, "output", state.currency);
    const pCR = resolvePriceField(m.pricing, "cache_read", state.currency);
    const pCW = resolvePriceField(m.pricing, "cache_write", state.currency);

    const priceCard = (label, res) => `
      <div class="detail-cell">
        <div class="detail-k">${label}</div>
        <div class="detail-v mono">${res.text ? escHtml(res.text) : `${DASH_HTML}`}${res.sub ? `<small>${escHtml(res.sub)}</small>` : ""}</div>
      </div>`;

    let offpeakHtml = "";
    if (m.flags.offpeak) {
      const opIn = resolveOffpeakPrice(m.pricing, "input", state.currency);
      const opOut = resolveOffpeakPrice(m.pricing, "output", state.currency);
      const opCr = resolveOffpeakPrice(m.pricing, "cache_read", state.currency);
      const sched = m.pricing.schedule || {};
      const parts = [];
      if (opIn) parts.push(`谷时输入 ${opIn}`);
      if (opOut) parts.push(`谷时输出 ${opOut}`);
      if (opCr) parts.push(`谷时缓存读 ${opCr}`);
      offpeakHtml = `
        <div class="schedule-box">
          <strong>峰谷分时优惠（每 1M tokens）</strong>
          <div class="mono" style="margin-bottom:4px;">${escHtml(parts.join(" · "))}</div>
          ${sched.summary ? `<div>${escHtml(sched.summary)}</div>` : ""}
          ${sched.timezone ? `<div style="margin-top:2px;font-size:12px;opacity:0.86;">时区：${escHtml(sched.timezone)}${sched.exclude_holidays ? " · 含法定节假日豁免" : ""}</div>` : ""}
        </div>`;
    }

    // Cost Estimator (only shown when at least input or output USD price is known)
    let calcHtml = "";
    if (m.inputUsd !== null || m.outputUsd !== null) {
      calcHtml = `
        <div class="drawer-section">
          <h3>单次调用费用试算</h3>
          <div class="calc-box">
            <div class="calc-inputs">
              <div class="calc-field">
                <label for="calc-in-k">输入 Tokens（千 / K）</label>
                <input id="calc-in-k" class="mono" type="number" min="0" step="1" value="10" />
              </div>
              <div class="calc-field">
                <label for="calc-out-k">输出 Tokens（千 / K）</label>
                <input id="calc-out-k" class="mono" type="number" min="0" step="0.5" value="2" />
              </div>
            </div>
            <div class="calc-summary">
              <div>
                <div class="calc-note">预估单次费用</div>
                <div id="calc-single" class="calc-total mono">${DASH}</div>
              </div>
              <div style="text-align:right;">
                <div class="calc-note">每 1,000 次调用</div>
                <div id="calc-1k" class="mono" style="font-size:14px;font-weight:500;">${DASH}</div>
              </div>
            </div>
          </div>
        </div>`;
    }

    // Specs KV
    const kvRows = [];
    if (m.displayName && m.displayName !== m.modelId) {
      kvRows.push(["显示名称", m.displayName]);
    }
    if (Array.isArray(m.raw.aliases) && m.raw.aliases.length) {
      kvRows.push(["模型别名", m.raw.aliases.join(", ")]);
    }
    kvRows.push(["上下文窗口", formatContext(m.contextWindow) ? `${formatContext(m.contextWindow)} (${m.contextWindow.toLocaleString()} tokens)` : DASH]);
    kvRows.push(["最大输出", formatContext(m.maxOutput) ? `${formatContext(m.maxOutput)} (${m.maxOutput.toLocaleString()} tokens)` : DASH]);
    kvRows.push(["输入模态", m.inputMods.length ? m.inputMods.join(" / ") : DASH]);
    kvRows.push(["输出模态", m.outputMods.length ? m.outputMods.join(" / ") : DASH]);
    kvRows.push(["核心能力", m.capsList.length ? m.capsList.join(" · ") : DASH]);
    if (m.specs.open_weights) kvRows.push(["权重开放", "开源权重 (Open Weights)"]);
    if (m.specs.reasoning_mode) kvRows.push(["思考模式", String(m.specs.reasoning_mode)]);
    if (Array.isArray(m.specs.reasoning_effort) && m.specs.reasoning_effort.length) {
      kvRows.push(["推理强度档位", m.specs.reasoning_effort.join(" / ")]);
    }
    kvRows.push(["原币种", m.pricing.currency || DASH]);
    if (m.releaseDate) kvRows.push(["发布日期", formatDateShort(m.releaseDate)]);
    if (m.specs.knowledge_cutoff) kvRows.push(["知识截止", String(m.specs.knowledge_cutoff)]);
    if (m.pricing.observed_at) kvRows.push(["价格核验时间", formatSyncStamp(m.pricing.observed_at)]);
    if (Array.isArray(m.specs.sources) && m.specs.sources.length) {
      kvRows.push(["规格数据来源", m.specs.sources.join(" / ")]);
    }

    // Performance Section (AA v3)
    let perfSection = "";
    if (m.perf) {
      const pCards = [];
      if (typeof m.perf.output_tps === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">输出吞吐速度</div><div class="detail-v mono">${trimDecimal(m.perf.output_tps.toFixed(1))}<small>tok/s</small></div></div>`);
      }
      if (typeof m.perf.first_token_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">首 Token 延迟 (TTFT)</div><div class="detail-v mono">${trimDecimal(m.perf.first_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (typeof m.perf.first_answer_token_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">首答案 Token 延迟</div><div class="detail-v mono">${trimDecimal(m.perf.first_answer_token_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (typeof m.perf.median_e2e_seconds === "number") {
        pCards.push(`<div class="detail-cell"><div class="detail-k">中位端到端耗时</div><div class="detail-v mono">${trimDecimal(m.perf.median_e2e_seconds.toFixed(2))}<small>s</small></div></div>`);
      }
      if (pCards.length) {
        perfSection = `
          <div class="drawer-section">
            <h3>Artificial Analysis v3 实测性能</h3>
            <div class="detail-grid">${pCards.join("")}</div>
            ${m.perf.checked_at ? `<div style="margin-top:6px;font-size:12px;color:var(--faint);">来源：${escHtml(m.perf.source || "artificial-analysis")} · 采样于 ${escHtml(formatSyncStamp(m.perf.checked_at))}</div>` : ""}
          </div>`;
      }
    }

    els.drawerBody.innerHTML = `
      <div class="drawer-section">
        <h3>标准定价（每 1M tokens · ${state.currency === "native" ? "原币种" : state.currency}）</h3>
        <div class="detail-grid">
          ${priceCard("输入价格", pIn)}
          ${priceCard("输出价格", pOut)}
          ${priceCard("提示词缓存读取", pCR)}
          ${priceCard("提示词缓存写入", pCW)}
        </div>
      </div>
      ${offpeakHtml}
      ${calcHtml}
      ${perfSection}
      <div class="drawer-section">
        <h3>规格与溯源信息</h3>
        <div class="kv-list">
          ${kvRows.map(([k, v]) => `<div class="kv-item"><span>${escHtml(k)}</span><span class="num">${escHtml(v)}</span></div>`).join("")}
        </div>
      </div>
    `;

    // Bind live cost calculator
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

    // Drawer footer buttons & JSON link
    els.drawerCopyId.onclick = () => copyText(m.modelId, `已复制模型 ID：${m.modelId}`);
    syncDrawerCompareButton(m);
    els.drawerCompareToggle.onclick = () => {
      toggleCompare(m.key);
      syncDrawerCompareButton(m);
    };

    if (m.basis === "official" && state.vendorMap[m.sourceKey] && state.vendorMap[m.sourceKey].path) {
      const relPath = state.vendorMap[m.sourceKey].path.replace(/^\/+/, "");
      els.drawerJsonLink.href = `./${relPath}`;
      els.drawerJsonLink.textContent = `${m.sourceKey}.json 原始数据 →`;
    } else {
      els.drawerJsonLink.href = m.basis === "channel" ? "./api/v1/channels.json" : "./api/v1/models.json";
      els.drawerJsonLink.textContent = "查看原始 JSON →";
    }

    // Prev/Next button availability
    const idx = state.filtered.findIndex((x) => x.key === key);
    els.drawerPrev.disabled = idx <= 0;
    els.drawerNext.disabled = idx < 0 || idx >= state.filtered.length - 1;

    els.drawer.classList.add("open");
    els.drawer.setAttribute("aria-hidden", "false");
    els.backdrop.classList.add("open");
  }

  function syncDrawerCompareButton(m) {
    const pinned = state.compareMap.has(m.key);
    els.drawerCompareToggle.textContent = pinned ? "移出对比" : "加入对比";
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
    if (nextIdx >= 0 && nextIdx < state.filtered.length) {
      openDetailDrawer(state.filtered[nextIdx].key);
    }
  }

  /* ---------- Model Comparison Tray & Modal ---------- */

  function toggleCompare(key) {
    if (state.compareMap.has(key)) {
      state.compareMap.delete(key);
    } else {
      if (state.compareMap.size >= MAX_COMPARE) {
        showToast(`最多同时横向对比 ${MAX_COMPARE} 个模型`);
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
      const k = box.getAttribute("data-cmp-key");
      box.checked = state.compareMap.has(k);
    });
  }

  function syncCompareTray() {
    const n = state.compareMap.size;
    els.compareTrayInfo.textContent = `已选 ${n} / ${MAX_COMPARE} 个模型`;
    els.btnOpenCompare.disabled = n < 2;
    els.btnOpenCompare.style.opacity = n < 2 ? "0.55" : "1";
    els.compareTray.classList.toggle("open", n > 0 && state.view === "catalog");
  }

  function openCompareModal() {
    const models = Array.from(state.compareMap.values());
    if (models.length < 2) {
      showToast("请至少勾选 2 个模型后再对比");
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

    const colHead = models.map((m) => `
      <td>
        <div class="mono" style="font-weight:600;word-break:break-all;">${escHtml(m.modelId)}</div>
        <div style="margin-top:4px;display:flex;gap:5px;flex-wrap:wrap;align-items:center;">
          <span class="vendor-pill">${escHtml(m.sourceName)}</span>
          <span class="cap-tag${m.basis === "official" ? " hl" : ""}">${m.basis === "official" ? "官方" : "渠道"}</span>
        </div>
      </td>
    `).join("");

    const makeRow = (label, renderCell, isBestFn) => `
      <tr>
        <th>${label}</th>
        ${models.map((m) => {
          const isBest = isBestFn ? isBestFn(m) : false;
          return `<td class="${isBest ? "best" : ""} num">${renderCell(m)}</td>`;
        }).join("")}
      </tr>
    `;

    const cur = state.currency === "native" ? "USD" : state.currency;
    const fmtP = (m, field) => {
      const r = resolvePriceField(m.pricing, field, cur);
      return r.text ? `<span class="mono">${escHtml(r.text)}</span>` : `${DASH_HTML}`;
    };

    els.compareModalBody.innerHTML = `
      <table class="cmp-table">
        <thead>
          <tr><th>对比维度</th>${colHead}</tr>
        </thead>
        <tbody>
          ${makeRow(`输入价格 (${cur} / 1M)`, (m) => fmtP(m, "input"), (m) => minIn !== null && m.inputUsd === minIn)}
          ${makeRow(`输出价格 (${cur} / 1M)`, (m) => fmtP(m, "output"), (m) => minOut !== null && m.outputUsd === minOut)}
          ${makeRow(`缓存读取 (${cur} / 1M)`, (m) => fmtP(m, "cache_read"), (m) => minCr !== null && m.cacheReadUsd === minCr)}
          ${makeRow("峰谷分时优惠", (m) => {
            if (!m.flags.offpeak) return `${DASH_HTML}`;
            const oi = resolveOffpeakPrice(m.pricing, "input", cur);
            const oo = resolveOffpeakPrice(m.pricing, "output", cur);
            return `<span class="mono" style="color:var(--teal);">${escHtml([oi ? `入 ${oi}` : "", oo ? `出 ${oo}` : ""].filter(Boolean).join(" / "))}</span>`;
          })}
          ${makeRow("上下文窗口", (m) => formatContext(m.contextWindow) ? `<span class="mono">${escHtml(formatContext(m.contextWindow))}</span>` : `${DASH_HTML}`, (m) => maxCtx !== null && m.contextWindow === maxCtx)}
          ${makeRow("最大输出", (m) => formatContext(m.maxOutput) ? `<span class="mono">${escHtml(formatContext(m.maxOutput))}</span>` : `${DASH_HTML}`, (m) => maxOutTok !== null && m.maxOutput === maxOutTok)}
          ${makeRow("AA v3 吞吐", (m) => m.tps ? `<span class="mono">${trimDecimal(m.tps.toFixed(1))} tok/s</span>` : `${DASH_HTML}`, (m) => maxTps !== null && m.tps === maxTps)}
          ${makeRow("首 Token 延迟", (m) => m.ttft !== null ? `<span class="mono">${trimDecimal(m.ttft.toFixed(2))} s</span>` : `${DASH_HTML}`, (m) => minTtft !== null && m.ttft === minTtft)}
          ${makeRow("输入模态", (m) => m.inputMods.length ? escHtml(m.inputMods.join(" / ")) : `${DASH_HTML}`)}
          ${makeRow("核心能力", (m) => m.capsList.length ? escHtml(m.capsList.join(" · ")) : `${DASH_HTML}`)}
          ${makeRow("发布日期", (m) => m.releaseDate ? `<span class="mono">${escHtml(formatDateShort(m.releaseDate))}</span>` : `${DASH_HTML}`)}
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
      showToast("当前列表为空，无可导出数据");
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
        m.modelId,
        m.basis,
        m.sourceKey,
        m.publisher,
        p.currency || "",
        p.input || "",
        p.output || "",
        p.cache_read || "",
        p.cache_write || "",
        usd.input || (p.currency === "USD" ? (p.input || "") : ""),
        usd.output || (p.currency === "USD" ? (p.output || "") : ""),
        m.contextWindow || "",
        m.maxOutput || "",
        m.capsList.join("|"),
        m.tps !== null ? m.tps : "",
        m.ttft !== null ? m.ttft : "",
        m.releaseDate,
        m.isLegacy ? "true" : "false",
      ].map(csvCell).join(","));
    }

    const blob = new Blob(["\uFEFF" + lines.join("\r\n")], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    const today = new Date().toISOString().slice(0, 10);
    a.download = `pricemap-${state.basis}-${today}.csv`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    showToast(`已导出 ${state.filtered.length} 条模型定价 CSV`);
  }

  /* ---------- View 2: API Directory Setup ---------- */

  function initApiDirectoryUrls() {
    const base = getBaseUrl();
    if (els.baseOrigin) els.baseOrigin.textContent = base;
    if (els.baseOrigin2) els.baseOrigin2.textContent = base;

    $$("code[data-rel]").forEach((code) => {
      const rel = code.getAttribute("data-rel");
      code.textContent = `${base}/${rel}`;
    });
    renderCodeSnippet();
  }

  function populateApiVendorPicker(vendors) {
    if (!els.apiVendorSelect || !Array.isArray(vendors) || !vendors.length) return;
    const sorted = vendors.slice().sort((a, b) => (b.total || b.active_count || 0) - (a.total || a.active_count || 0));
    els.apiVendorSelect.innerHTML = sorted.map((v) => {
      const rel = String(v.path || `/api/v1/vendors/${v.id}.json`).replace(/^\/+/, "");
      const cnt = v.total != null ? ` (${v.active_count ?? v.total}/${v.total})` : "";
      return `<option value="${escHtml(rel)}">${escHtml(v.name || v.id)}${cnt}</option>`;
    }).join("");
    updateSelectedVendorShard();
  }

  function updateSelectedVendorShard() {
    if (!els.apiVendorSelect || !els.apiVendorUrl) return;
    const rel = els.apiVendorSelect.value || "api/v1/vendors/openai.json";
    els.apiVendorUrl.setAttribute("data-rel", rel);
    els.apiVendorUrl.textContent = `${getBaseUrl()}/${rel}`;
    if (els.apiVendorOpen) els.apiVendorOpen.href = `./${rel}`;
  }

  function renderCodeSnippet() {
    const base = getBaseUrl();
    const snippets = {
      curl: `# 拉取在售原厂模型价格、规格与 AA v3 实测吞吐
curl -s "${base}/api/v1/models-active.json" | jq '.models[0]'`,
      python: `import urllib.request, json

url = "${base}/api/v1/models-active.json"
data = json.loads(urllib.request.urlopen(url).read())
for m in data["models"][:5]:
    p = m["pricing"]
    print(m["model_id"], p.get("currency"), p.get("input"), "/", p.get("output"))`,
      node: `const res = await fetch("${base}/api/v1/models-active.json");
const { models, exchange_rate } = await res.json();
console.log("FX:", exchange_rate.rate, "Models:", models.length);
console.log(models[0]);`,
      cdn: `# 通过 jsDelivr CDN 全球边缘拉取（与主站同源 data 分支每日自动同步）
curl -s "https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data/api/v1/models-active.json" | jq '.models[0]'`,
    };
    if (els.codeSnippet) {
      els.codeSnippet.textContent = snippets[state.codeLang] || snippets.curl;
    }
    $$("#code-tabs .filter-chip").forEach((btn) => {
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
    syncControlsUI();
    syncCompareTray();
    if (updateHash) {
      const targetHash = state.view === "api" ? "#api" : "#catalog";
      if (window.location.hash !== targetHash) {
        history.replaceState(null, "", targetHash);
      }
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
    // Topbar & Sidebar navigation
    els.btnSidebarToggle.addEventListener("click", toggleSidebar);
    els.btnMobileClose.addEventListener("click", closeMobileSidebar);
    els.btnReopenFilters.addEventListener("click", toggleSidebar);

    els.btnViewSwitch.addEventListener("click", () => {
      const target = els.btnViewSwitch.getAttribute("data-target");
      setView(target);
    });
    els.btnBackCatalog.addEventListener("click", () => setView("catalog"));
    els.brandHome.addEventListener("click", (e) => {
      e.preventDefault();
      setView("catalog");
    });
    els.navCatalog.addEventListener("click", () => setView("catalog"));
    els.navApi.addEventListener("click", () => setView("api"));

    // Search inputs (synced between desktop topbar & mobile input)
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

    // Basis switch
    $$("[data-basis]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const nextBasis = btn.getAttribute("data-basis");
        if (nextBasis === state.basis) return;
        state.basis = nextBasis;
        state.selectedVendors.clear();
        state.vendorSearch = "";
        els.vendorSearch.value = "";
        state.limit = PAGE_SIZE;
        if (nextBasis === "channel") {
          ensureChannelData();
        }
        applyAndRender();
      });
    });

    // Include legacy
    els.chkIncludeLegacy.addEventListener("change", (e) => {
      state.includeLegacy = e.target.checked;
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    // Capability chips
    els.capChips.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-cap]");
      if (!btn) return;
      const cap = btn.getAttribute("data-cap");
      if (state.caps.has(cap)) state.caps.delete(cap);
      else state.caps.add(cap);
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    // Context pills
    els.ctxPills.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-ctx]");
      if (!btn) return;
      state.minContext = Number(btn.getAttribute("data-ctx")) || 0;
      state.limit = PAGE_SIZE;
      applyAndRender();
    });

    // Custom display columns
    els.colToggles.addEventListener("change", (e) => {
      const cb = e.target.closest("input[data-col]");
      if (!cb) return;
      const col = cb.getAttribute("data-col");
      state.columns[col] = cb.checked;
      syncControlsUI();
      renderTable();
    });

    // Vendor search & checkboxes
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

    // Scope underline tabs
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

    // Currency segmented
    $$("[data-currency]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.currency = btn.getAttribute("data-currency");
        syncControlsUI();
        renderTable();
        if (state.activeDrawerKey) openDetailDrawer(state.activeDrawerKey);
        if (state.compareModalOpen) openCompareModal();
      });
    });

    // Sort select & sortable table headers
    els.sortSelect.addEventListener("change", (e) => {
      state.sort = e.target.value;
      applyAndRender();
    });
    $$("table.catalog-table thead th.sortable").forEach((th) => {
      th.addEventListener("click", () => {
        const baseSort = th.getAttribute("data-sort");
        if (baseSort === "input_asc") {
          state.sort = state.sort === "input_asc" ? "input_desc" : "input_asc";
        } else if (baseSort === "output_asc") {
          state.sort = state.sort === "output_asc" ? "output_desc" : "output_asc";
        } else if (baseSort === "id_asc") {
          state.sort = state.sort === "id_asc" ? "id_desc" : "id_asc";
        } else {
          state.sort = state.sort === baseSort ? "default" : baseSort;
        }
        applyAndRender();
      });
    });

    // Active chips dismissal
    els.activeChips.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-chip-rm]");
      if (!btn) return;
      const act = btn.getAttribute("data-chip-rm");
      if (act === "all") {
        resetAllFilters();
        return;
      }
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

    // Table interactions: quick-copy, compare checkbox, row click -> Detail Drawer
    els.catalogTbody.addEventListener("click", (e) => {
      const copyBtn = e.target.closest("[data-copy-id]");
      if (copyBtn) {
        e.stopPropagation();
        const id = copyBtn.getAttribute("data-copy-id");
        copyText(id, `已复制模型 ID：${id}`);
        const orig = copyBtn.textContent;
        copyBtn.textContent = "已复制";
        setTimeout(() => { copyBtn.textContent = orig; }, 1200);
        return;
      }
      const cmpBox = e.target.closest("input[data-cmp-key]");
      if (cmpBox) {
        e.stopPropagation();
        toggleCompare(cmpBox.getAttribute("data-cmp-key"));
        return;
      }
      const tr = e.target.closest("tr[data-model-key]");
      if (tr) {
        openDetailDrawer(tr.getAttribute("data-model-key"));
      }
    });

    // Pagination & Export
    els.btnLoadMore.addEventListener("click", () => {
      state.limit += PAGE_SIZE;
      renderTable();
    });
    els.btnShowAll.addEventListener("click", () => {
      state.limit = state.filtered.length;
      renderTable();
    });
    els.btnExportCsv.addEventListener("click", exportFilteredCSV);

    // Drawer & Modal controls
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

    // View 2 API interactions
    if (els.apiVendorSelect) {
      els.apiVendorSelect.addEventListener("change", updateSelectedVendorShard);
    }
    els.viewApi.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-copy-url]");
      if (!btn) return;
      const code = btn.closest(".url-join")?.querySelector("code");
      if (!code) return;
      copyText(code.textContent, "已复制完整接口 URL");
      const orig = btn.textContent;
      btn.textContent = "已复制";
      setTimeout(() => { btn.textContent = orig; }, 1400);
    });
    els.codeTabs.addEventListener("click", (e) => {
      const btn = e.target.closest("[data-lang]");
      if (!btn) return;
      state.codeLang = btn.getAttribute("data-lang");
      renderCodeSnippet();
    });
    els.btnCopySnippet.addEventListener("click", () => {
      copyText(els.codeSnippet.textContent, "已复制示例代码");
    });

    // Keyboard shortcuts
    document.addEventListener("keydown", (e) => {
      const tag = (document.activeElement && document.activeElement.tagName || "").toLowerCase();
      const inInput = tag === "input" || tag === "textarea" || tag === "select";

      if (e.key === "Escape") {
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

    window.addEventListener("hashchange", () => {
      if (window.location.hash === "#api") setView("api", false);
      else setView("catalog", false);
    });
  }

  /* ---------- Bootstrap ---------- */

  function init() {
    initApiDirectoryUrls();
    bindEvents();
    const initialHash = window.location.hash === "#api" ? "api" : "catalog";
    setView(initialHash, false);
    loadInitialData();
  }

  init();
})();
