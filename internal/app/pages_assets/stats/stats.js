(() => {
  'use strict';

  const FEED_META = {
    open_data: { label: '开放数据 (/api/v1/*)', short: '开放数据', pill: 'open', seg: 'seg-open' },
    new_api: { label: 'New API 同步', short: 'New API', pill: '', seg: 'seg-newapi' },
    landing: { label: '索引落地页 (/)', short: '落地页', pill: '', seg: 'seg-landing' },
    markdown: { label: 'Markdown 文档', short: 'Markdown', pill: '', seg: 'seg-other' },
    catalog: { label: '目录元数据', short: '目录', pill: '', seg: 'seg-other' },
    other: { label: '其他路径', short: '其他', pill: '', seg: 'seg-other' },
  };

  const CLIENT_META = {
    new_api: 'New API / One API',
    python: 'Python 脚本',
    curl: 'curl 命令行',
    js_runtime: 'Node / Bun / Deno',
    go: 'Go HTTP 客户端',
    browser: '浏览器访问',
    bot: '爬虫 / 监测',
    other: '其他程序 / SDK',
    unknown: '未携带 UA',
  };

  const RANGE_META = {
    '24h': { label: '过去 24 小时', prevLabel: '前 24 小时', sqlInterval: "INTERVAL '24' HOUR", bucket: '小时' },
    '7d': { label: '过去 7 天', prevLabel: '前 7 天', sqlInterval: "INTERVAL '7' DAY", bucket: '天' },
    '30d': { label: '过去 30 天', prevLabel: '前 30 天', sqlInterval: "INTERVAL '30' DAY", bucket: '天' },
    '90d': { label: '过去 90 天', prevLabel: null, sqlInterval: "INTERVAL '90' DAY", bucket: '天' },
  };

  const VIEW_TITLES = {
    overview: 'PriceMap 访问遥测',
    endpoints: '接口路径明细',
    clients: '客户端与地区分布',
    source: '数据源与离线导出',
  };

  let regionNames = null;
  try {
    regionNames = new Intl.DisplayNames(['zh-CN'], { type: 'region' });
  } catch {
    regionNames = null;
  }

  const fmtInt = (n) => new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 0 }).format(Math.round(n || 0));
  const fmtPct = (ratio) => `${((ratio || 0) * 100).toFixed(1)}%`;
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);

  function countryLabel(code) {
    const c = String(code || 'XX').toUpperCase();
    if (c === 'XX' || c === '') return '未知地区 · XX';
    if (c === 'T1') return 'Tor 出口 · T1';
    let name = '';
    try {
      name = regionNames ? regionNames.of(c) : '';
    } catch {
      name = '';
    }
    return name && name !== c ? `${name} · ${c}` : c;
  }

  function feedInfo(key) {
    return FEED_META[key] || { label: key || '其他', short: key || '其他', pill: '', seg: 'seg-other' };
  }

  function clientLabel(key) {
    return CLIENT_META[key] || key || '其他';
  }

  const state = {
    view: 'overview',
    range: '7d',
    seriesKey: 'all',
    compare: false,
    endpointQuery: '',
    endpointFeed: 'all',
    data: null,
    lastGoodAt: null,
    loading: false,
  };

  const $ = (id) => document.getElementById(id);

  let toastTimer = null;
  function showToast(msg) {
    const el = $('toast');
    if (!el) return;
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 2200);
  }

  function copyText(text, successMsg) {
    if (!navigator.clipboard) {
      showToast('当前环境不支持剪贴板复制');
      return;
    }
    navigator.clipboard.writeText(text).then(
      () => showToast(successMsg || '已复制到剪贴板'),
      () => showToast('复制失败，请手动选中复制')
    );
  }

  function originBase() {
    if (location.protocol === 'http:' || location.protocol === 'https:') {
      return location.origin;
    }
    return 'https://price.498756.xyz';
  }

  function formatStamp(iso) {
    if (!iso) return '—';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '—';
    const hh = String(d.getHours()).padStart(2, '0');
    const mm = String(d.getMinutes()).padStart(2, '0');
    const ss = String(d.getSeconds()).padStart(2, '0');
    return `${hh}:${mm}:${ss}`;
  }

  function formatBucketLabel(iso, range) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    if (range === '24h') {
      return `${String(d.getHours()).padStart(2, '0')}:00`;
    }
    return `${d.getMonth() + 1}/${d.getDate()}`;
  }

  function setNotice(kind, text, showRetry) {
    const box = $('status-notice');
    if (!kind) {
      box.hidden = true;
      return;
    }
    box.hidden = false;
    box.className = `notice ${kind}`;
    $('status-notice-text').textContent = text;
    $('notice-retry-btn').hidden = !showRetry;
  }

  function setView(view) {
    if (!VIEW_TITLES[view]) view = 'overview';
    state.view = view;
    if (location.hash !== `#${view}`) {
      history.replaceState(null, '', `#${view}`);
    }
    $('page-title').textContent = VIEW_TITLES[view];
    document.querySelectorAll('.rail-btn[data-view]').forEach((btn) => {
      if (btn.dataset.view === view) {
        btn.setAttribute('aria-current', 'page');
      } else {
        btn.removeAttribute('aria-current');
      }
    });
    document.querySelectorAll('.view').forEach((v) => {
      v.hidden = v.id !== `view-${view}`;
    });
    if (state.data) {
      renderActiveView();
    }
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  function buildSQLPreview(range) {
    const meta = RANGE_META[range] || RANGE_META['7d'];
    return [
      'SELECT',
      '  blob1 AS path,',
      '  blob2 AS feed,',
      '  blob4 AS client,',
      '  blob3 AS country,',
      '  blob5 AS status,',
      '  SUM(_sample_interval) AS requests',
      'FROM pricemap_requests',
      `WHERE timestamp >= NOW() - ${meta.sqlInterval}`,
      "  AND blob1 NOT IN ('/api/stats', '/stats', '/stats/')",
      'GROUP BY path, feed, client, country, status',
      'ORDER BY requests DESC',
      'LIMIT 100',
    ].join('\n');
  }

  function computeFinding(data) {
    const meta = RANGE_META[data.range] || RANGE_META['7d'];
    const total = data.summary.total_requests || 0;
    if (total === 0) {
      return `${meta.label}暂无有效访问记录（已排除统计页自身请求）；当有脚本、New API 或访客访问后将自动展示。`;
    }
    const topDataFile = (data.endpoints || []).find((e) => e.feed === 'open_data' || e.feed === 'new_api' || e.feed === 'markdown');
    const topAny = (data.endpoints || [])[0];
    const open = data.summary.open_data_requests || 0;
    const newapi = data.summary.new_api_requests || 0;
    const parts = [`${meta.label}共 ${fmtInt(total)} 次访问`];
    if (topDataFile) {
      parts.push(`最热门数据文件 ${topDataFile.path}（${fmtInt(topDataFile.requests)} 次）`);
    } else if (topAny) {
      parts.push(`最高频路径 ${topAny.path}（${fmtInt(topAny.requests)} 次）`);
    }
    parts.push(`开放数据占 ${fmtPct(open / total)}，New API 占 ${fmtPct(newapi / total)}`);
    return `${parts.join('；')}。`;
  }

  function renderDeltaHTML(current, previous, prevLabel) {
    if (!prevLabel || previous == null) {
      return '90 天保留上限';
    }
    const diff = Math.round((current || 0) - (previous || 0));
    if (previous === 0 && current > 0) {
      return `+${fmtInt(current)}（${esc(prevLabel)}为 0）`;
    }
    if (diff === 0) {
      return `0（与${esc(prevLabel)}持平）`;
    }
    const pct = previous > 0 ? Math.round((Math.abs(diff) / previous) * 100) : null;
    const cls = diff > 0 ? 'pos' : 'neg';
    const sign = diff > 0 ? '+' : '\u2212';
    const pctText = pct != null ? ` (${sign}${pct}%)` : '';
    return `<span class="${cls}">${sign}${fmtInt(Math.abs(diff))}${pctText}</span> 对比${esc(prevLabel)}`;
  }

  function renderOverview(data) {
    const s = data.summary;
    const total = s.total_requests || 0;
    const meta = RANGE_META[data.range] || RANGE_META['7d'];

    const setVal = (id, html, isZero) => {
      const el = $(id);
      el.innerHTML = html;
      el.classList.toggle('zero', Boolean(isZero));
    };

    setVal('kpi-total', fmtInt(total), total === 0);
    $('kpi-total-sub').innerHTML = renderDeltaHTML(total, s.previous_total_requests, meta.prevLabel);

    setVal('kpi-open', fmtInt(s.open_data_requests), s.open_data_requests === 0);
    $('kpi-open-sub').textContent = total > 0 ? `占总请求 ${fmtPct(s.open_data_requests / total)} · /api/v1/*` : '0.0% · /api/v1/*';

    setVal('kpi-newapi', fmtInt(s.new_api_requests), s.new_api_requests === 0);
    $('kpi-newapi-sub').textContent = total > 0 ? `占总请求 ${fmtPct(s.new_api_requests / total)} · 倍率与定价接口` : '0.0% · 倍率与定价接口';

    setVal('kpi-paths', `${fmtInt(s.unique_paths)}<small>个</small>`, s.unique_paths === 0);
    $('kpi-paths-sub').textContent = s.top_client ? `主力客户端：${clientLabel(s.top_client)}` : '暂无活跃路径';

    setVal('kpi-regions', `${fmtInt(s.unique_countries)}<small>个</small>`, s.unique_countries === 0);
    $('kpi-regions-sub').textContent = total > 0 ? `2xx 成功率 ${fmtPct(s.ok_rate)}` : '暂无状态码记录';

    renderTrendChart(data);
    renderFeedSplit(data);
    renderShareTables(data);
  }

  function renderTrendChart(data) {
    const compareBtn = $('compare-btn');
    const canCompare = Boolean(data.series && data.series.previous && data.series.previous.length && RANGE_META[data.range]?.prevLabel);
    compareBtn.hidden = !canCompare;
    if (!canCompare && state.compare) {
      state.compare = false;
    }
    compareBtn.setAttribute('aria-pressed', String(state.compare));

    const buckets = data.series?.current || [];
    const prevBuckets = data.series?.previous || [];
    const labels = buckets.map((b) => formatBucketLabel(b.bucket, data.range));
    const pickValue = (b) => {
      if (!b) return 0;
      if (state.seriesKey === 'all') return b.total || 0;
      return (b.by_feed && b.by_feed[state.seriesKey]) || 0;
    };

    const currentValues = buckets.map(pickValue);
    const seriesLabel =
      state.seriesKey === 'all'
        ? '当前周期'
        : `${feedInfo(state.seriesKey).short}（当前）`;

    const series = [
      { name: seriesLabel, values: currentValues, colour: '#1d5fbf' },
    ];

    if (state.compare && canCompare) {
      const prevValues = buckets.map((_, i) => pickValue(prevBuckets[i]));
      series.push({
        name: RANGE_META[data.range].prevLabel,
        values: prevValues,
        colour: '#8a94a3',
        dash: true,
      });
    }

    const annotations = [];
    if (data.range === '24h') {
      const syncIdx = labels.findIndex((l) => l === '03:00');
      if (syncIdx >= 0) {
        annotations.push({ at: syncIdx, label: '03:23 每日同步', short: '同步' });
      }
    }

    const legendHost = $('trend-legend');
    const metaRow = $('trend-meta-row');
    legendHost.innerHTML = '';
    if (metaRow) metaRow.classList.toggle('is-empty', series.length <= 1);

    const chartEl = $('trend-chart');
    const allVals = series.flatMap((sr) => sr.values);
    const maxVal = Math.max(0, ...allVals);

    if (labels.length === 0) {
      chartEl.innerHTML = '<div class="empty-box">该时间范围内暂无时序数据。</div>';
      return;
    }

    window.Charts.line(chartEl, {
      labels,
      series,
      height: 214,
      min: 0,
      max: maxVal === 0 ? 4 : undefined,
      yTicks: maxVal === 0 ? [0, 1, 2, 3, 4] : null,
      format: (v) => `${fmtInt(v)} 次`,
      tickFormat: (v) => fmtInt(v),
      annotations,
      legend: series.length > 1 ? legendHost : null,
    });
  }

  function renderFeedSplit(data) {
    const total = data.summary.total_requests || 0;
    const byFeed = new Map((data.feeds || []).map((f) => [f.feed, f.requests]));
    const open = byFeed.get('open_data') || 0;
    const newapi = byFeed.get('new_api') || 0;
    const landing = byFeed.get('landing') || 0;
    const other = Math.max(0, total - open - newapi - landing);

    const groups = [
      { label: '开放数据', count: open, cls: 'seg-open', color: '#1d5fbf' },
      { label: 'New API', count: newapi, cls: 'seg-newapi', color: '#141414' },
      { label: '落地页', count: landing, cls: 'seg-landing', color: '#737b87' },
      { label: 'Markdown / 其它', count: other, cls: 'seg-other', color: '#b8c0cc' },
    ];

    const legend = $('feed-split-legend');
    const track = $('feed-split-track');

    legend.innerHTML = groups
      .map((g) => {
        const pct = total > 0 ? fmtPct(g.count / total) : '0.0%';
        return `<span class="feed-split-item"><span class="feed-dot" style="background:${g.color}"></span>${esc(g.label)} <strong class="num">${fmtInt(g.count)}</strong> (${pct})</span>`;
      })
      .join('');

    if (total === 0) {
      track.innerHTML = '<div class="split-seg seg-other" style="width:100%;opacity:0.35"></div>';
      return;
    }

    track.innerHTML = groups
      .filter((g) => g.count > 0)
      .map((g) => `<div class="split-seg ${g.cls}" style="width:${((g.count / total) * 100).toFixed(2)}%" title="${esc(g.label)}: ${fmtInt(g.count)} (${fmtPct(g.count / total)})"></div>`)
      .join('');
  }

  function renderShareList(elId, rows, total, opts = {}) {
    const el = $(elId);
    if (!rows || rows.length === 0) {
      el.innerHTML = `<div class="empty-box">${esc(opts.emptyText || '当前时间范围内暂无记录。')}</div>`;
      return;
    }
    const maxVal = Math.max(...rows.map((r) => r.value), 1);
    el.innerHTML = rows
      .map((r, idx) => {
        const barPct = ((r.value / maxVal) * 100).toFixed(2);
        const sharePct = total > 0 ? fmtPct(r.value / total) : '0.0%';
        const barClass = opts.accentFirst && idx === 0 ? 'primary-bar' : '';
        const clickClass = r.copyPath ? 'clickable' : '';
        const dataAttr = r.copyPath ? `data-copy-path="${esc(r.copyPath)}" title="点击复制 ${esc(originBase() + r.copyPath)}"` : '';
        const nameCls = r.mono ? 'share-name mono' : 'share-name';
        const tag = r.tag ? `<span class="share-tag">${esc(r.tag)}</span>` : '';
        return `<div class="share-row ${barClass} ${clickClass}" ${dataAttr}>
          <div class="share-bar" style="width:${barPct}%"></div>
          <div class="share-ident"><span class="${nameCls}">${esc(r.label)}</span>${tag}</div>
          <span class="share-pct">${sharePct}</span>
          <span class="share-count">${fmtInt(r.value)}</span>
        </div>`;
      })
      .join('');
  }

  function renderShareTables(data) {
    const total = data.summary.total_requests || 0;
    const topLimit = 6;

    const endpoints = (data.endpoints || []).slice(0, topLimit).map((e) => ({
      label: e.path,
      tag: feedInfo(e.feed).short,
      value: e.requests,
      mono: true,
      copyPath: e.path,
    }));
    renderShareList('share-endpoints', endpoints, total, {
      accentFirst: true,
      emptyText: '当前时间范围内暂无文件访问记录。',
    });
    const epBtn = $('goto-endpoints-btn');
    epBtn.textContent = data.endpoints.length > topLimit ? `查看全部 (${data.endpoints.length})` : '查看明细';

    const feeds = (data.feeds || []).map((f) => ({
      label: feedInfo(f.feed).label,
      value: f.requests,
    }));
    renderShareList('share-feeds', feeds, total, {
      accentFirst: true,
      emptyText: '当前时间范围内暂无分类访问记录。',
    });
    $('feed-total-note').textContent = feeds.length ? `${feeds.length} 个分类` : '';

    const clients = (data.clients || []).slice(0, topLimit).map((c) => ({
      label: clientLabel(c.client),
      value: c.requests,
    }));
    renderShareList('share-clients', clients, total, {
      accentFirst: false,
      emptyText: '当前时间范围内暂无客户端访问记录。',
    });

    const countries = (data.countries || []).slice(0, topLimit).map((c) => ({
      label: countryLabel(c.country),
      value: c.requests,
    }));
    renderShareList('share-countries', countries, total, {
      accentFirst: false,
      emptyText: '当前时间范围内暂无地区访问记录。',
    });
    $('country-total-note').textContent = data.countries.length ? `共 ${data.countries.length} 个地区` : '';
  }

  function renderEndpointsView(data) {
    const total = data.summary.total_requests || 0;
    const q = state.endpointQuery.trim().toLowerCase();
    const filtered = (data.endpoints || []).filter((e) => {
      if (state.endpointFeed !== 'all' && e.feed !== state.endpointFeed) return false;
      if (q && !e.path.toLowerCase().includes(q)) return false;
      return true;
    });

    const filteredSum = filtered.reduce((acc, e) => acc + e.requests, 0);
    $('endpoint-count-label').textContent = `${filtered.length} 条路径 · 合计 ${fmtInt(filteredSum)} 次`;

    const tbody = $('endpoints-tbody');
    if (filtered.length === 0) {
      tbody.innerHTML = '<tr><td colspan="7"><div class="empty-box">没有匹配当前筛选条件的文件路径。</div></td></tr>';
      return;
    }

    const base = originBase();
    tbody.innerHTML = filtered
      .map((e) => {
        const fi = feedInfo(e.feed);
        const share = total > 0 ? fmtPct(e.requests / total) : '0.0%';
        const errHtml = e.err_requests > 0 ? `<span class="pill neg">${fmtInt(e.err_requests)}</span>` : '<span class="stamp">0</span>';
        return `<tr>
          <td class="path-cell mono" title="${esc(e.path)}">${esc(e.path)}</td>
          <td><span class="pill ${fi.pill}">${esc(fi.short)}</span></td>
          <td class="r num">${fmtInt(e.ok_requests)}</td>
          <td class="r num">${errHtml}</td>
          <td class="r num">${share}</td>
          <td class="r num" style="font-weight:500">${fmtInt(e.requests)}</td>
          <td class="r">
            <div class="row-actions">
              <button type="button" class="inline-action" data-copy-path="${esc(e.path)}">复制链接</button>
              <a class="inline-action" href="${esc(base + e.path)}" target="_blank" rel="noopener">打开</a>
            </div>
          </td>
        </tr>`;
      })
      .join('');
  }

  function renderClientsView(data) {
    const total = data.summary.total_requests || 0;
    const rows = data.client_matrix || [];
    $('client-cross-total').textContent = `${rows.length} 类客户端 · 共 ${fmtInt(total)} 次`;

    const tbody = $('client-matrix-tbody');
    if (rows.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6"><div class="empty-box">当前时间范围内暂无客户端访问记录。</div></td></tr>';
    } else {
      tbody.innerHTML = rows
        .map((r) => {
          const other = (r.markdown || 0) + (r.catalog || 0) + (r.other || 0);
          return `<tr>
            <td>${esc(clientLabel(r.client))}</td>
            <td class="r num">${fmtInt(r.open_data || 0)}</td>
            <td class="r num">${fmtInt(r.new_api || 0)}</td>
            <td class="r num">${fmtInt(r.landing || 0)}</td>
            <td class="r num">${fmtInt(other)}</td>
            <td class="r num" style="font-weight:500">${fmtInt(r.total || 0)}</td>
          </tr>`;
        })
        .join('');
    }

    const allCountries = (data.countries || []).map((c) => ({
      label: countryLabel(c.country),
      value: c.requests,
    }));
    renderShareList('all-countries-list', allCountries, total, {
      accentFirst: true,
      emptyText: '当前时间范围内暂无地区访问记录。',
    });
  }

  function renderSourceView(data) {
    const meta = RANGE_META[data.range] || RANGE_META['7d'];
    $('src-host').textContent = location.host || 'price.498756.xyz';
    $('src-range').textContent = meta.label;
    $('src-elapsed').textContent = data.query_ms != null ? `${fmtInt(data.query_ms)} ms` : '—';
    $('sql-preview').textContent = buildSQLPreview(data.range);
  }

  function renderActiveView() {
    const data = state.data;
    if (!data) return;

    $('finding-line').textContent = computeFinding(data);
    const cacheTag = data.cached ? ' · 缓存' : '';
    $('freshness-stamp').textContent = `更新于 ${formatStamp(data.generated_at)}${cacheTag}`;
    if (data.studio_url) {
      $('studio-rail-link').href = data.studio_url;
    }

    if (state.view === 'overview') renderOverview(data);
    else if (state.view === 'endpoints') renderEndpointsView(data);
    else if (state.view === 'clients') renderClientsView(data);
    else if (state.view === 'source') renderSourceView(data);
  }

  function downloadFile(filename, content, mime) {
    const blob = new Blob([content], { type: mime });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function exportCSV() {
    if (!state.data) return;
    const total = state.data.summary.total_requests || 0;
    const lines = ['path,feed,ok_requests,err_requests,total_requests,share_pct'];
    for (const e of state.data.endpoints || []) {
      const share = total > 0 ? ((e.requests / total) * 100).toFixed(2) : '0.00';
      const safePath = `"${String(e.path).replace(/"/g, '""')}"`;
      lines.push(`${safePath},${e.feed},${e.ok_requests},${e.err_requests},${e.requests},${share}`);
    }
    downloadFile(`pricemap-stats-${state.range}.csv`, lines.join('\n'), 'text/csv;charset=utf-8');
    showToast('已导出 CSV 明细');
  }

  function exportJSON() {
    if (!state.data) return;
    downloadFile(
      `pricemap-stats-${state.range}.json`,
      JSON.stringify(state.data, null, 2),
      'application/json;charset=utf-8'
    );
    showToast('已导出 JSON 快照');
  }

  async function fetchStats(forceRefresh = false) {
    if (state.loading) return;
    state.loading = true;
    const refreshBtn = $('refresh-btn');
    refreshBtn.disabled = true;

    const params = new URLSearchParams({ range: state.range });
    if (forceRefresh) params.set('refresh', '1');

    const endpoint = `/api/stats?${params.toString()}`;
    try {
      const resp = await fetch(endpoint, { headers: { Accept: 'application/json' } });
      const body = await resp.json().catch(() => null);

      if (!resp.ok || !body || body.ok === false) {
        if (body && body.error === 'not_configured') {
          setNotice(
            'warn',
            '尚未在 Cloudflare Pages 环境变量中配置只读查询密钥（CF_ACCOUNT_ID / CF_ANALYTICS_TOKEN），配置并重新部署后即可自动展示实时数据。',
            true
          );
          $('finding-line').textContent = '等待绑定 Cloudflare Analytics Engine 只读查询凭据。';
          $('freshness-stamp').textContent = '未配置凭据';
          if (!state.data) {
            state.data = emptyPayload(state.range);
            renderActiveView();
          }
          return;
        }
        const detail = (body && body.message) || `HTTP ${resp.status}`;
        const suffix = state.lastGoodAt ? `（上次成功更新：${formatStamp(state.lastGoodAt)}）` : '';
        setNotice('err', `无法读取 Cloudflare 访问数据：${detail}${suffix}`, true);
        if (!state.data) {
          $('finding-line').textContent = '读取访问统计失败，请点击右上角重试。';
        }
        return;
      }

      setNotice(null);
      state.data = body;
      state.lastGoodAt = body.generated_at || new Date().toISOString();
      renderActiveView();
    } catch (err) {
      const suffix = state.lastGoodAt ? `（上次成功更新：${formatStamp(state.lastGoodAt)}）` : '';
      setNotice('err', `网络请求失败：${err.message || '请检查网络连接'}${suffix}`, true);
      if (!state.data) {
        $('finding-line').textContent = '无法连接 /api/stats，请确认页面部署在 Cloudflare Pages 环境。';
      }
    } finally {
      state.loading = false;
      refreshBtn.disabled = false;
    }
  }

  function emptyPayload(range) {
    return {
      ok: true,
      range,
      generated_at: new Date().toISOString(),
      cached: false,
      query_ms: 0,
      summary: {
        total_requests: 0,
        previous_total_requests: range === '90d' ? null : 0,
        open_data_requests: 0,
        new_api_requests: 0,
        unique_paths: 0,
        unique_countries: 0,
        ok_rate: 0,
        top_client: '',
      },
      series: { current: [], previous: [] },
      endpoints: [],
      feeds: [],
      clients: [],
      client_matrix: [],
      countries: [],
    };
  }

  function bindEvents() {
    document.querySelectorAll('.rail-btn[data-view]').forEach((btn) => {
      btn.addEventListener('click', () => setView(btn.dataset.view));
    });

    $('range-group').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-range]');
      if (!btn || btn.dataset.range === state.range) return;
      state.range = btn.dataset.range;
      document.querySelectorAll('#range-group button').forEach((b) => {
        b.setAttribute('aria-pressed', String(b.dataset.range === state.range));
      });
      fetchStats(false);
    });

    $('refresh-btn').addEventListener('click', () => fetchStats(true));
    $('notice-retry-btn').addEventListener('click', () => fetchStats(true));

    $('series-tabs').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-series]');
      if (!btn || btn.dataset.series === state.seriesKey) return;
      state.seriesKey = btn.dataset.series;
      document.querySelectorAll('#series-tabs button').forEach((b) => {
        b.setAttribute('aria-selected', String(b.dataset.series === state.seriesKey));
      });
      if (state.data) renderTrendChart(state.data);
    });

    $('compare-btn').addEventListener('click', () => {
      state.compare = !state.compare;
      if (state.data) renderTrendChart(state.data);
    });

    $('goto-endpoints-btn').addEventListener('click', () => setView('endpoints'));
    $('goto-clients-btn').addEventListener('click', () => setView('clients'));

    $('endpoint-search').addEventListener('input', (ev) => {
      state.endpointQuery = ev.target.value || '';
      if (state.data) renderEndpointsView(state.data);
    });

    $('endpoint-feed-filter').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-feed]');
      if (!btn) return;
      state.endpointFeed = btn.dataset.feed;
      document.querySelectorAll('#endpoint-feed-filter button').forEach((b) => {
        b.setAttribute('aria-pressed', String(b.dataset.feed === state.endpointFeed));
      });
      if (state.data) renderEndpointsView(state.data);
    });

    document.addEventListener('click', (ev) => {
      const copyTarget = ev.target.closest('[data-copy-path]');
      if (copyTarget) {
        const path = copyTarget.getAttribute('data-copy-path');
        const fullUrl = `${originBase()}${path}`;
        copyText(fullUrl, `已复制 ${fullUrl}`);
      }
    });

    $('copy-sql-btn').addEventListener('click', () => {
      copyText($('sql-preview').textContent, '已复制 SQL 查询语句');
    });
    $('export-csv-btn').addEventListener('click', exportCSV);
    $('export-json-btn').addEventListener('click', exportJSON);

    window.addEventListener('hashchange', () => {
      const hashView = location.hash.replace(/^#/, '');
      if (VIEW_TITLES[hashView] && hashView !== state.view) {
        setView(hashView);
      }
    });
  }

  function init() {
    $('scope-tag').textContent = `${location.host || 'price.498756.xyz'} · pricemap_requests`;
    $('sql-preview').textContent = buildSQLPreview(state.range);
    bindEvents();
    const initialHash = location.hash.replace(/^#/, '');
    if (VIEW_TITLES[initialHash]) {
      setView(initialHash);
    }
    fetchStats(false);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
