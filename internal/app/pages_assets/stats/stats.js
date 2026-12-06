(() => {
  'use strict';

  const FEED_META = {
    open_data: { label: '开放数据 (/api/v1/*)', short: '开放数据', pill: 'open', color: '#1d5fbf', seg: 'seg-open' },
    new_api: { label: 'New API 同步', short: 'New API', pill: 'teal', color: '#0f766e', seg: 'seg-newapi' },
    landing: { label: '索引落地页 (/)', short: '落地页', pill: '', color: '#64748b', seg: 'seg-landing' },
    markdown: { label: 'Markdown 文档', short: 'Markdown', pill: '', color: '#94a3b8', seg: 'seg-other' },
    catalog: { label: '目录元数据', short: '目录', pill: '', color: '#94a3b8', seg: 'seg-other' },
    probe: { label: '扫描与探测噪音', short: '扫描探测', pill: 'neg', color: '#dc2626', seg: 'seg-other' },
    other: { label: '其他路径', short: '其他', pill: '', color: '#cbd5e1', seg: 'seg-other' },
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
    '24h': { label: '过去 24 小时', prevLabel: '前 24 小时', days: 1, sqlInterval: "INTERVAL '24' HOUR" },
    '7d': { label: '过去 7 天', prevLabel: '前 7 天', days: 7, sqlInterval: "INTERVAL '7' DAY" },
    '30d': { label: '过去 30 天', prevLabel: '前 30 天', days: 30, sqlInterval: "INTERVAL '30' DAY" },
    '90d': { label: '过去 90 天', prevLabel: null, days: 90, sqlInterval: "INTERVAL '90' DAY" },
  };

  const VIEW_TITLES = {
    overview: 'PriceMap 访问遥测',
    endpoints: '接口路径明细',
    clients: '全球与客户端分析',
    source: '数据源与离线导出',
  };

  const DOW_LABELS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
  const HEAT_PALETTE = ['#eef2f7', '#c7ddf9', '#83b2ef', '#3678d5', '#15499c'];

  let regionNames = null;
  try {
    regionNames = new Intl.DisplayNames(['zh-CN'], { type: 'region' });
  } catch {
    regionNames = null;
  }

  const fmtInt = (n) => new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 0 }).format(Math.round(n || 0));
  const fmtPct = (ratio) => `${((ratio || 0) * 100).toFixed(1)}%`;
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
  const pad2 = (n) => String(n).padStart(2, '0'); // taste-skill-ignore: clock timestamp formatting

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
    return FEED_META[key] || { label: key || '其他', short: key || '其他', pill: '', color: '#cbd5e1', seg: 'seg-other' };
  }

  function clientLabel(key) {
    return CLIENT_META[key] || key || '其他';
  }

  function heatColor(val, maxVal) {
    if (!val || val <= 0 || !maxVal) return HEAT_PALETTE[0];
    const ratio = Math.log1p(val) / Math.log1p(maxVal);
    if (ratio >= 0.82) return HEAT_PALETTE[4];
    if (ratio >= 0.55) return HEAT_PALETTE[3];
    if (ratio >= 0.28) return HEAT_PALETTE[2];
    return HEAT_PALETTE[1];
  }

  const NET_TYPE_META = {
    isp: { label: '宽带 / ISP', pill: 'pos', cls: 'net-isp' },
    cloud: { label: '云机房', pill: 'open', cls: 'net-cloud' },
    scanner: { label: '已知扫描器', pill: 'neg', cls: 'net-scanner' },
    unknown: { label: '未知网络', pill: '', cls: 'net-legacy' },
    legacy: { label: '升级前历史', pill: '', cls: 'net-legacy' },
  };

  function netTypeInfo(key) {
    return NET_TYPE_META[key] || NET_TYPE_META.unknown;
  }

  function formatOrgName(org) {
    if (!org || org === '__legacy__') return '升级前历史记录（未采集 ASN）';
    if (org === 'Unknown') return '未识别运营商';
    return org;
  }

  const state = {
    view: 'overview',
    range: '7d',
    onlyOk: true,
    excludeDay1: true,
    chartMode: 'line',
    seriesKey: 'all',
    compare: false,
    topFileMode: 'data',
    endpointQuery: '',
    endpointFeed: 'all',
    data: null,
    worldMap: null,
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
    return `${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
  }

  function formatBucketLabel(iso, range) {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    if (range === '24h') return `${pad2(d.getHours())}:00`;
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
      if (btn.dataset.view === view) btn.setAttribute('aria-current', 'page');
      else btn.removeAttribute('aria-current');
    });
    document.querySelectorAll('.view').forEach((v) => {
      v.hidden = v.id !== `view-${view}`;
    });
    if (state.data) renderActiveView();
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  function buildSQLPreview(range, onlyOk, excludeDay1) {
    const meta = RANGE_META[range] || RANGE_META['7d'];
    const lines = [
      'SELECT',
      '  blob1 AS path,',
      '  blob2 AS feed,',
      '  blob4 AS client,',
      '  blob3 AS country,',
      '  blob6 AS asn_org,',
      '  blob7 AS net_type,',
      '  blob5 AS status,',
      '  SUM(_sample_interval) AS requests',
      'FROM pricemap_requests',
      `WHERE timestamp >= NOW() - ${meta.sqlInterval}`,
      "  AND blob1 NOT IN ('/api/stats', '/stats', '/stats/', '/stats/index.html')",
    ];
    if (excludeDay1) {
      lines.push("  AND timestamp >= toDateTime('2026-12-06 00:00:00')");
    }
    if (onlyOk) {
      lines.push("  AND blob5 IN ('200', '201', '204', '206', '301', '302', '304', '307', '308')");
      lines.push("  AND blob2 NOT IN ('probe', 'other')");
      lines.push("  AND blob1 NOT LIKE '/api/v1/guest/%'");
    }
    lines.push('GROUP BY path, feed, client, country, asn_org, net_type, status', 'ORDER BY requests DESC', 'LIMIT 100');
    return lines.join('\n');
  }

  function computeFinding(data) {
    const meta = RANGE_META[data.range] || RANGE_META['7d'];
    const scopeNote = data.exclude_day1 ? '（12/6 起，已排除 12/5 首日）' : '';
    const total = data.summary.total_requests || 0;
    if (total === 0) {
      return `${meta.label}${scopeNote}暂无有效访问记录；当有脚本、New API 或访客访问后将自动展示。`;
    }
    const topDataFile = (data.endpoints || []).find((e) => e.feed === 'open_data' || e.feed === 'new_api' || e.feed === 'markdown');
    const dataTotal = data.summary.data_requests || 0;
    const parts = [`${meta.label}${scopeNote}共 ${fmtInt(total)} 次访问（${fmtInt(data.summary.unique_countries)} 地区）`];
    if (topDataFile) {
      parts.push(`最热门文件 ${topDataFile.path}（${fmtInt(topDataFile.requests)} 次）`);
    }
    parts.push(`模型数据拉取 ${fmtInt(dataTotal)} 次（${fmtPct(dataTotal / total)}）`);
    return `${parts.join('；')}。`;
  }

  function renderDeltaHTML(current, previous, prevLabel, excludeDay1) {
    if (excludeDay1 && previous == null) return '已排除 12/5 首日突发流量';
    if (!prevLabel || previous == null) return '90 天保留上限';
    const diff = Math.round((current || 0) - (previous || 0));
    if (previous === 0 && current > 0) return `+${fmtInt(current)}（${esc(prevLabel)}为 0）`;
    if (diff === 0) return `0（与${esc(prevLabel)}持平）`;
    const pct = previous > 0 ? Math.round((Math.abs(diff) / previous) * 100) : null;
    const cls = diff > 0 ? 'pos' : 'neg';
    const sign = diff > 0 ? '+' : '\u2212';
    const pctText = pct != null ? ` (${sign}${pct}%)` : '';
    return `<span class="${cls}">${sign}${fmtInt(Math.abs(diff))}${pctText}</span> 对比${esc(prevLabel)}`;
  }

  /* ---------- Row 1: Executive KPI Deck ---------- */
  function renderKPIs(data) {
    const s = data.summary;
    const total = s.total_requests || 0;
    const dataReqs = s.data_requests || (s.open_data_requests + s.new_api_requests + (s.markdown_requests || 0));
    const meta = RANGE_META[data.range] || RANGE_META['7d'];

    const setVal = (id, html, isZero) => {
      const el = $(id);
      el.innerHTML = html;
      el.classList.toggle('zero', Boolean(isZero));
    };

    setVal('kpi-total', fmtInt(total), total === 0);
    $('kpi-total-sub').innerHTML = renderDeltaHTML(total, s.previous_total_requests, meta.prevLabel, data.exclude_day1);
    const okPct = total > 0 ? s.ok_rate * 100 : 0;
    const okPill = $('kpi-ok-pill');
    okPill.textContent = total > 0 ? `2xx ${okPct.toFixed(1)}%` : '2xx —';
    okPill.className = okPct >= 90 ? 'pill pos' : okPct > 0 ? 'pill warn' : 'pill';
    $('meter-total').innerHTML =
      total > 0
        ? `<div class="kpi-meter-fill ok" style="width:${okPct.toFixed(1)}%"></div><div class="kpi-meter-fill warn" style="width:${Math.max(0, 100 - okPct).toFixed(1)}%"></div>`
        : '<div class="kpi-meter-fill" style="width:0%"></div>';

    setVal('kpi-data', fmtInt(dataReqs), dataReqs === 0);
    $('kpi-data-share').textContent = total > 0 ? fmtPct(dataReqs / total) : '0.0%';
    $('kpi-data-sub').textContent = `开放 ${fmtInt(s.open_data_requests)} · New API ${fmtInt(s.new_api_requests)} · MD ${fmtInt(s.markdown_requests || 0)}`;
    if (total > 0 && dataReqs > 0) {
      const openW = ((s.open_data_requests / total) * 100).toFixed(1);
      const naW = ((s.new_api_requests / total) * 100).toFixed(1);
      $('meter-data').innerHTML = `<div class="kpi-meter-fill" style="width:${openW}%"></div><div class="kpi-meter-fill teal" style="width:${naW}%"></div>`;
    } else {
      $('meter-data').innerHTML = '';
    }

    setVal('kpi-open', fmtInt(s.open_data_requests), s.open_data_requests === 0);
    const openShare = total > 0 ? (s.open_data_requests / total) * 100 : 0;
    $('kpi-open-share').textContent = `${openShare.toFixed(1)}%`;
    $('meter-open').style.width = `${openShare.toFixed(1)}%`;

    setVal('kpi-newapi', fmtInt(s.new_api_requests), s.new_api_requests === 0);
    const naShare = total > 0 ? (s.new_api_requests / total) * 100 : 0;
    $('kpi-newapi-share').textContent = `${naShare.toFixed(1)}%`;
    $('meter-newapi').style.width = `${naShare.toFixed(1)}%`;

    setVal('kpi-regions', `${fmtInt(s.unique_countries)}<small>地区</small>`, s.unique_countries === 0);
    $('kpi-regions-sub').textContent = `${fmtInt(s.unique_paths)} 条活跃路径 · 主力 ${s.top_client ? clientLabel(s.top_client) : '—'}`;
    $('kpi-top-country').textContent = s.top_country ? countryLabel(s.top_country).split(' · ')[0] : '—';
    $('meter-regions').style.width = `${Math.min(100, (s.unique_countries / 30) * 100).toFixed(1)}%`;
  }

  /* ---------- Row 2: Dual-Mode Trend Chart (Line + Stacked Feed Columns) ---------- */
  let stackedResizeObserver = null;

  function drawStackedTrend(el, buckets, range) {
    if (stackedResizeObserver) {
      stackedResizeObserver.disconnect();
      stackedResizeObserver = null;
    }

    const keys = [
      { key: 'open_data', label: '开放数据', color: '#1d5fbf' },
      { key: 'new_api', label: 'New API', color: '#0f766e' },
      { key: 'landing', label: '落地页', color: '#64748b' },
      { key: 'other', label: 'Markdown / 其它', color: '#cbd5e1' },
    ];

    const render = () => {
      el.innerHTML = '';
      const w = Math.max(280, el.clientWidth || 720);
      const h = 224;
      const NS = 'http://www.w3.org/2000/svg';
      const svgEl = (tag, attrs, parent) => {
        const n = document.createElementNS(NS, tag);
        for (const [k, v] of Object.entries(attrs || {})) if (v != null) n.setAttribute(k, v);
        if (parent) parent.appendChild(n);
        return n;
      };

      const rows = buckets.map((b) => {
        const bf = b.by_feed || {};
        const open = bf.open_data || 0;
        const na = bf.new_api || 0;
        const land = bf.landing || 0;
        const other = Math.max(0, (b.total || 0) - open - na - land);
        return {
          label: formatBucketLabel(b.bucket, range),
          total: b.total || 0,
          open_data: open,
          new_api: na,
          landing: land,
          other,
        };
      });

      const maxVal = Math.max(4, ...rows.map((r) => r.total));
      const rawStep = maxVal / 4;
      const mag = 10 ** Math.floor(Math.log10(rawStep));
      const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= rawStep) || 10 * mag;
      const top = Math.ceil(maxVal / step) * step;
      const yTicks = [];
      for (let v = 0; v <= top + step * 0.1; v += step) yTicks.push(Math.round(v));

      const padL = 42;
      const padR = 10;
      const padT = 10;
      const padB = 26;
      const plotW = w - padL - padR;
      const plotH = h - padT - padB;
      const y = (v) => padT + plotH * (1 - v / yTicks[yTicks.length - 1]);

      const s = svgEl('svg', { viewBox: `0 0 ${w} ${h}`, width: '100%', height: h, role: 'img', 'aria-label': '按接口分类的请求堆叠柱状图', style: 'display:block;overflow:visible;font-variant-numeric:tabular-nums' }, el);

      // Horizontal gridlines & Y ticks
      for (const v of yTicks) {
        const yy = y(v);
        svgEl('line', { x1: padL, x2: w - padR, y1: yy, y2: yy, stroke: '#eaedf3', 'stroke-width': 1, 'shape-rendering': 'crispEdges' }, s);
        const t = svgEl('text', { x: padL - 8, y: yy + 4, 'text-anchor': 'end', 'font-size': 12, fill: '#555f6e' }, s);
        t.textContent = fmtInt(v);
      }

      const n = rows.length;
      const band = plotW / Math.max(1, n);
      const bw = Math.max(4, Math.min(44, band * 0.6));

      const tip = document.createElement('div');
      tip.className = 'map-tooltip';
      el.appendChild(tip);

      // X ticks spacing
      const maxXLabels = Math.max(3, Math.min(10, Math.floor(plotW / 62)));
      const xStep = Math.max(1, Math.ceil(n / maxXLabels));

      rows.forEach((r, i) => {
        const cx = padL + band * i + band / 2;
        const x0 = cx - bw / 2;
        let acc = 0;

        for (const k of keys) {
          const v = r[k.key];
          if (!v) continue;
          const y1 = y(acc + v);
          const y0 = y(acc);
          const segH = Math.max(1, y0 - y1 - (acc > 0 ? 1 : 0));
          svgEl('rect', {
            x: x0.toFixed(1),
            y: y1.toFixed(1),
            width: bw.toFixed(1),
            height: segH.toFixed(1),
            fill: k.color,
            'shape-rendering': 'crispEdges',
          }, s);
          acc += v;
        }

        // Invisible hit zone for rich hover tooltip
        const hit = svgEl('rect', {
          x: (padL + band * i).toFixed(1),
          y: padT,
          width: band.toFixed(1),
          height: plotH,
          fill: 'transparent',
          style: 'cursor:pointer',
        }, s);

        hit.addEventListener('pointerenter', () => {
          hit.setAttribute('fill', 'rgba(29, 95, 191, 0.05)');
          const lines = keys
            .filter((k) => r[k.key] > 0)
            .map((k) => `<div><span style="display:inline-block;width:7px;height:7px;border-radius:2px;background:${k.color};margin-right:6px"></span>${esc(k.label)}：<strong class="num">${fmtInt(r[k.key])}</strong></div>`)
            .join('');
          tip.innerHTML = `<div class="tt-title">${esc(r.label)} · 合计 <span class="num">${fmtInt(r.total)}</span> 次</div>${lines ? `<div class="tt-meta">${lines}</div>` : '<div class="tt-meta">无请求</div>'}`;
          tip.classList.add('show');
          const rect = el.getBoundingClientRect();
          const left = Math.min(Math.max(8, cx + 10), Math.max(8, rect.width - tip.offsetWidth - 10));
          tip.style.left = `${left}px`;
          tip.style.top = '8px';
        });
        hit.addEventListener('pointerleave', () => {
          hit.setAttribute('fill', 'transparent');
          tip.classList.remove('show');
        });

        if (i % xStep === 0 || i === n - 1) {
          const xl = svgEl('text', { x: cx.toFixed(1), y: h - padB + 18, 'text-anchor': 'middle', 'font-size': 12, fill: '#555f6e' }, s);
          xl.textContent = r.label;
        }
      });
    };

    render();
    if (window.ResizeObserver) {
      stackedResizeObserver = new ResizeObserver(render);
      stackedResizeObserver.observe(el);
    }
  }

  function renderTrendChart(data) {
    const isStacked = state.chartMode === 'stacked';
    const buckets = data.series?.current || [];
    const prevBuckets = data.series?.previous || [];
    const canCompare = !isStacked && Boolean(prevBuckets.length && RANGE_META[data.range]?.prevLabel);

    $('series-tabs').hidden = isStacked;
    const compareBtn = $('compare-btn');
    compareBtn.hidden = !canCompare;
    if (!canCompare && state.compare) state.compare = false;
    compareBtn.setAttribute('aria-pressed', String(state.compare));

    // Peak callout
    let peak = null;
    for (const b of buckets) {
      if (!peak || (b.total || 0) > (peak.total || 0)) peak = b;
    }
    const peakPill = $('trend-peak-pill');
    if (peak && peak.total > 0) {
      peakPill.textContent = `峰值 ${formatBucketLabel(peak.bucket, data.range)} · ${fmtInt(peak.total)} 次`;
    } else {
      peakPill.textContent = '峰值 0 次';
    }

    const legendHost = $('trend-legend');
    const metaRow = $('trend-meta-row');
    const chartEl = $('trend-chart');
    legendHost.innerHTML = '';

    if (buckets.length === 0) {
      metaRow.classList.add('is-empty');
      chartEl.innerHTML = '<div class="empty-box">该时间范围内暂无时序数据。</div>';
      return;
    }

    if (isStacked) {
      metaRow.classList.remove('is-empty');
      legendHost.innerHTML = `<div class="stacked-legend">
        <span class="legend-item"><span class="legend-swatch" style="background:#1d5fbf"></span>开放数据</span>
        <span class="legend-item"><span class="legend-swatch" style="background:#0f766e"></span>New API</span>
        <span class="legend-item"><span class="legend-swatch" style="background:#64748b"></span>落地页</span>
        <span class="legend-item"><span class="legend-swatch" style="background:#cbd5e1"></span>Markdown / 其它</span>
      </div>`;
      drawStackedTrend(chartEl, buckets, data.range);
      return;
    }

    if (stackedResizeObserver) {
      stackedResizeObserver.disconnect();
      stackedResizeObserver = null;
    }

    const labels = buckets.map((b) => formatBucketLabel(b.bucket, data.range));
    const pickValue = (b) => {
      if (!b) return 0;
      if (state.seriesKey === 'all') return b.total || 0;
      return (b.by_feed && b.by_feed[state.seriesKey]) || 0;
    };

    const currentValues = buckets.map(pickValue);
    const lineColor = state.seriesKey === 'new_api' ? '#0f766e' : '#1d5fbf';
    const seriesLabel = state.seriesKey === 'all' ? '当前周期' : `${feedInfo(state.seriesKey).short}（当前）`;
    const series = [{ name: seriesLabel, values: currentValues, colour: lineColor }];

    if (state.compare && canCompare) {
      series.push({
        name: RANGE_META[data.range].prevLabel,
        values: buckets.map((_, i) => pickValue(prevBuckets[i])),
        colour: '#8a94a3',
        dash: true,
      });
    }

    const annotations = [];
    if (data.range === '24h') {
      const syncIdx = labels.findIndex((l) => l === '03:00');
      if (syncIdx >= 0) annotations.push({ at: syncIdx, label: '03:23 每日同步', short: '同步' });
    }

    metaRow.classList.toggle('is-empty', series.length <= 1);
    const maxVal = Math.max(0, ...series.flatMap((sr) => sr.values));

    window.Charts.line(chartEl, {
      labels,
      series,
      height: 224,
      fill: true,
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
      { label: 'New API', count: newapi, cls: 'seg-newapi', color: '#0f766e' },
      { label: '落地页', count: landing, cls: 'seg-landing', color: '#64748b' },
      { label: 'Markdown / 其它', count: other, cls: 'seg-other', color: '#cbd5e1' },
    ];

    $('feed-split-legend').innerHTML = groups
      .map((g) => {
        const pct = total > 0 ? fmtPct(g.count / total) : '0.0%';
        return `<span class="feed-split-item"><span class="feed-dot" style="background:${g.color}"></span>${esc(g.label)} <strong class="num">${fmtInt(g.count)}</strong> (${pct})</span>`;
      })
      .join('');

    const track = $('feed-split-track');
    if (total === 0) {
      track.innerHTML = '<div class="split-seg seg-other" style="width:100%;opacity:0.4"></div>';
      return;
    }
    track.innerHTML = groups
      .filter((g) => g.count > 0)
      .map((g) => `<div class="split-seg ${g.cls}" style="width:${((g.count / total) * 100).toFixed(2)}%" title="${esc(g.label)}: ${fmtInt(g.count)} (${fmtPct(g.count / total)})"></div>`)
      .join('');
  }

  /* ---------- Row 3: Flagship Natural Earth World Choropleth Map ---------- */
  async function ensureWorldMap() {
    if (state.worldMap) return state.worldMap;
    try {
      const resp = await fetch('./world-map.json');
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      state.worldMap = await resp.json();
      return state.worldMap;
    } catch {
      return null;
    }
  }

  function highlightCountry(code) {
    document.querySelectorAll('.country-path.is-active, .hub-pin.is-active, .share-row.is-active').forEach((el) => {
      el.classList.remove('is-active');
    });
    if (!code) return;
    document.querySelectorAll(`[data-cc="${code}"], [data-country="${code}"]`).forEach((el) => {
      el.classList.add('is-active');
    });
  }

  async function renderWorldMap(data) {
    const stage = $('world-map-stage');
    const tip = $('map-tooltip');
    const total = data.summary.total_requests || 0;
    const countryMap = new Map((data.countries || []).map((c) => [c.country.toUpperCase(), c.requests]));
    const maxHits = Math.max(0, ...countryMap.values());

    $('map-max-label').textContent = maxHits > 0 ? `峰值 ${fmtInt(maxHits)} 次` : '0 次';

    // Top 8 countries list on the right (hover-linked to map!)
    const topCountries = (data.countries || []).slice(0, 8).map((c) => ({
      label: countryLabel(c.country),
      value: c.requests,
      countryCode: c.country.toUpperCase(),
    }));
    renderShareList('share-countries', topCountries, total, {
      accentFirst: true,
      emptyText: '当前时间范围内暂无地区访问记录。',
    });
    $('country-total-note').textContent = `共 ${fmtInt(data.countries.length)} 个国家 / 地区`;

    const mapData = await ensureWorldMap();
    const oldSvg = stage.querySelector('svg.world-svg');
    if (oldSvg) oldSvg.remove();
    const placeholder = $('map-loading-placeholder');

    if (!mapData || !mapData.countries) {
      if (placeholder) {
        placeholder.hidden = false;
        placeholder.textContent = '世界地图几何数据加载失败，请刷新重试。';
      }
      return;
    }
    if (placeholder) placeholder.hidden = true;

    const NS = 'http://www.w3.org/2000/svg';
    const svgEl = (tag, attrs, parent) => {
      const n = document.createElementNS(NS, tag);
      for (const [k, v] of Object.entries(attrs || {})) if (v != null) n.setAttribute(k, v);
      if (parent) parent.appendChild(n);
      return n;
    };

    const svg = svgEl('svg', {
      class: 'world-svg',
      viewBox: mapData.viewBox || '0 0 960 455',
      role: 'img',
      'aria-label': `全球访问热力地图，覆盖 ${data.countries.length} 个国家与地区`,
    });

    // Subtle latitude guide lines (equator & +/-30, +60) for cartographic depth
    for (const yy of [72, 168, 263, 358]) {
      svgEl('line', { class: 'graticule', x1: 12, x2: 948, y1: yy, y2: yy }, svg);
    }

    const landGroup = svgEl('g', {}, svg);
    const pinGroup = svgEl('g', {}, svg);

    const showMapTip = (cc, ev) => {
      const count = countryMap.get(cc) || 0;
      const share = total > 0 ? fmtPct(count / total) : '0.0%';
      tip.innerHTML = `<div class="tt-title">${esc(countryLabel(cc))}</div><div class="tt-meta">${count > 0 ? `<strong class="num" style="color:var(--text)">${fmtInt(count)}</strong> 次请求 · 占 ${share}` : '当前时间窗口无访问'}</div>`;
      tip.classList.add('show');
      const rect = stage.getBoundingClientRect();
      if (ev) {
        const px = ev.clientX - rect.left;
        const py = ev.clientY - rect.top;
        const left = px + 14 + tip.offsetWidth > rect.width ? Math.max(8, px - tip.offsetWidth - 14) : px + 14;
        const top = py + 14 + tip.offsetHeight > rect.height ? Math.max(8, py - tip.offsetHeight - 10) : py + 12;
        tip.style.left = `${left}px`;
        tip.style.top = `${top}px`;
      } else {
        tip.style.left = '14px';
        tip.style.top = '14px';
      }
    };

    for (const [cc, d] of Object.entries(mapData.countries)) {
      const count = countryMap.get(cc) || 0;
      const fill = count > 0 ? heatColor(count, maxHits) : 'var(--map-land)';
      const p = svgEl('path', {
        class: 'country-path',
        d,
        fill,
        'data-cc': cc,
      }, landGroup);

      p.addEventListener('pointermove', (ev) => {
        highlightCountry(cc);
        showMapTip(cc, ev);
      });
      p.addEventListener('pointerleave', () => {
        highlightCountry(null);
        tip.classList.remove('show');
      });
    }

    // Small territory / hub pins (e.g. SG, HK, TW, MO, LU) whenever they have hits
    for (const [cc, [cx, cy]] of Object.entries(mapData.pins || {})) {
      const count = countryMap.get(cc) || 0;
      if (count <= 0) continue;
      const r = 4.5 + Math.min(4, (Math.log1p(count) / Math.log1p(Math.max(maxHits, 1))) * 4);
      const circle = svgEl('circle', {
        class: 'hub-pin',
        cx,
        cy,
        r: r.toFixed(1),
        fill: heatColor(count, maxHits),
        'data-cc': cc,
      }, pinGroup);

      circle.addEventListener('pointermove', (ev) => {
        highlightCountry(cc);
        showMapTip(cc, ev);
      });
      circle.addEventListener('pointerleave', () => {
        highlightCountry(null);
        tip.classList.remove('show');
      });
    }

    stage.insertBefore(svg, tip);

    // Bidirectional linking: hovering right-hand country rows highlights map!
    const listEl = $('share-countries');
    listEl.querySelectorAll('.share-row[data-country]').forEach((row) => {
      const cc = row.getAttribute('data-country');
      row.addEventListener('pointerenter', () => {
        highlightCountry(cc);
        showMapTip(cc, null);
      });
      row.addEventListener('pointerleave', () => {
        highlightCountry(null);
        tip.classList.remove('show');
      });
    });
  }

  /* ---------- Row 4 Left: Multi-Segment Thin Ring + HTTP Status Health ---------- */
  function renderFeedDonut(data) {
    const total = data.summary.total_requests || 0;
    const feeds = data.feeds || [];
    $('feed-total-note').textContent = feeds.length ? `${feeds.length} 个接口分类` : '';

    const stage = $('feed-donut');
    const legend = $('feed-donut-legend');
    const size = 164;
    const r = 64;
    const stroke = 13;
    const circ = 2 * Math.PI * r;

    const NS = 'http://www.w3.org/2000/svg';
    stage.innerHTML = '';
    const svg = document.createElementNS(NS, 'svg');
    svg.setAttribute('viewBox', `0 0 ${size} ${size}`);
    svg.setAttribute('width', String(size));
    svg.setAttribute('height', String(size));
    svg.setAttribute('role', 'img');
    svg.setAttribute('aria-label', `接口分类占比环图，共 ${fmtInt(total)} 次请求`);

    const bg = document.createElementNS(NS, 'circle');
    bg.setAttribute('cx', String(size / 2));
    bg.setAttribute('cy', String(size / 2));
    bg.setAttribute('r', String(r));
    bg.setAttribute('fill', 'none');
    bg.setAttribute('stroke', '#eef2f7');
    bg.setAttribute('stroke-width', String(stroke));
    svg.appendChild(bg);

    const center = document.createElement('div');
    center.className = 'donut-center';
    center.innerHTML = `<div class="donut-center-val num" id="donut-val">${fmtInt(total)}</div><div class="donut-center-lbl" id="donut-lbl">总请求数</div>`;

    const setCenter = (valText, lblText, activeFeed) => {
      const vEl = center.querySelector('#donut-val');
      const lEl = center.querySelector('#donut-lbl');
      if (vEl) vEl.textContent = valText;
      if (lEl) lEl.textContent = lblText;
      svg.querySelectorAll('.donut-arc').forEach((arc) => {
        arc.style.opacity = !activeFeed || arc.dataset.feed === activeFeed ? '1' : '0.35';
      });
      legend.querySelectorAll('.donut-row').forEach((row) => {
        row.classList.toggle('is-active', Boolean(activeFeed && row.dataset.feed === activeFeed));
      });
    };

    let offset = 0;
    const gap = feeds.length > 1 ? 2.5 : 0;
    const arcs = [];

    if (total > 0) {
      for (const f of feeds) {
        const fi = feedInfo(f.feed);
        const frac = f.requests / total;
        const len = Math.max(2, frac * circ - gap);
        const circle = document.createElementNS(NS, 'circle');
        circle.setAttribute('class', 'donut-arc');
        circle.setAttribute('cx', String(size / 2));
        circle.setAttribute('cy', String(size / 2));
        circle.setAttribute('r', String(r));
        circle.setAttribute('fill', 'none');
        circle.setAttribute('stroke', fi.color);
        circle.setAttribute('stroke-width', String(stroke));
        circle.setAttribute('stroke-dasharray', `${len.toFixed(2)} ${(circ - len).toFixed(2)}`);
        circle.setAttribute('stroke-dashoffset', (-offset).toFixed(2));
        circle.setAttribute('transform', `rotate(-90 ${size / 2} ${size / 2})`);
        circle.dataset.feed = f.feed;

        circle.addEventListener('pointerenter', () => setCenter(fmtInt(f.requests), `${fi.short} · ${fmtPct(frac)}`, f.feed));
        circle.addEventListener('pointerleave', () => setCenter(fmtInt(total), '总请求数', null));

        svg.appendChild(circle);
        arcs.push({ f, fi, frac });
        offset += frac * circ;
      }
    }

    stage.append(svg, center);

    if (arcs.length === 0) {
      legend.innerHTML = '<div class="empty-box">当前时间范围内暂无接口请求。</div>';
    } else {
      legend.innerHTML = arcs
        .map(({ f, fi, frac }) => `<div class="donut-row" data-feed="${esc(f.feed)}">
          <span class="feed-dot" style="background:${fi.color}"></span>
          <span>${esc(fi.label)}</span>
          <span class="r p num">${fmtPct(frac)}</span>
          <span class="r c num">${fmtInt(f.requests)}</span>
        </div>`)
        .join('');

      legend.querySelectorAll('.donut-row').forEach((row) => {
        const feedKey = row.dataset.feed;
        const hit = arcs.find((a) => a.f.feed === feedKey);
        if (!hit) return;
        row.addEventListener('pointerenter', () => setCenter(fmtInt(hit.f.requests), `${hit.fi.short} · ${fmtPct(hit.frac)}`, feedKey));
        row.addEventListener('pointerleave', () => setCenter(fmtInt(total), '总请求数', null));
      });
    }

    // HTTP Status Health Bar
    const st = data.statuses || { s2xx: Math.round(total * (data.summary.ok_rate || 0)), s3xx: 0, s4xx: 0, s5xx: 0 };
    const sTotal = st.s2xx + st.s3xx + st.s4xx + st.s5xx + (st.other || 0);
    const items = [
      { key: '2xx 成功', count: st.s2xx, cls: 'st-2xx', color: 'var(--positive)' },
      { key: '3xx 重定向', count: st.s3xx, cls: 'st-3xx', color: 'var(--accent)' },
      { key: '4xx 探测/缺失', count: st.s4xx, cls: 'st-4xx', color: 'var(--warning)' },
      { key: '5xx 异常', count: st.s5xx, cls: 'st-5xx', color: 'var(--negative)' },
    ];
    $('status-ok-summary').textContent = sTotal > 0 ? `正常率 ${fmtPct((st.s2xx + st.s3xx) / sTotal)}` : '暂无记录';
    $('status-bar').innerHTML =
      sTotal > 0
        ? items.filter((i) => i.count > 0).map((i) => `<div class="${i.cls}" style="width:${((i.count / sTotal) * 100).toFixed(2)}%" title="${i.key}: ${fmtInt(i.count)}"></div>`).join('')
        : '<div style="width:100%;background:var(--raised)"></div>';
    $('status-cells').innerHTML = items
      .map((i) => `<div class="status-cell">
        <div class="status-cell-k"><span class="feed-dot" style="background:${i.color}"></span>${i.key}</div>
        <div class="status-cell-v num">${fmtInt(i.count)}<small>${sTotal > 0 ? fmtPct(i.count / sTotal) : '0.0%'}</small></div>
      </div>`)
      .join('');
  }

  /* ---------- Row 4 Right: 24 x 7 Local-Time Rhythm Heatmap ---------- */
  function renderRhythmHeatmap(data) {
    const grid = Array.from({ length: 7 }, () => Array(24).fill(0));
    const hourly = data.hourly || [];
    let totalHourly = 0;

    for (const [iso, count] of hourly) {
      const d = new Date(iso);
      if (Number.isNaN(d.getTime())) continue;
      const dow = (d.getDay() + 6) % 7; // Monday=0 ... Sunday=6
      const hr = d.getHours();
      grid[dow][hr] += count;
      totalHourly += count;
    }

    let maxCell = 0;
    let peakDow = 0;
    let peakHr = 0;
    let activeCells = 0;
    for (let r = 0; r < 7; r++) {
      for (let c = 0; c < 24; c++) {
        if (grid[r][c] > 0) activeCells++;
        if (grid[r][c] > maxCell) {
          maxCell = grid[r][c];
          peakDow = r;
          peakHr = c;
        }
      }
    }

    $('rhythm-peak-pill').textContent = maxCell > 0 ? `峰值 ${DOW_LABELS[peakDow]} ${pad2(peakHr)}:00 · ${fmtInt(maxCell)} 次` : '峰值 0 次';

    const hoursEl = $('rhythm-hours');
    hoursEl.innerHTML =
      '<span></span>' +
      Array.from({ length: 24 }, (_, h) => {
        const show = h % 3 === 0;
        const cls = h === 3 ? 'rhythm-hour-lbl sync-col' : 'rhythm-hour-lbl';
        return `<span class="${cls}" title="${h === 3 ? '每日 03:23 UTC+8 自动同步' : `${pad2(h)}:00`}">${show ? pad2(h) : ''}</span>`;
      }).join('');

    const gridEl = $('rhythm-grid');
    gridEl.innerHTML = DOW_LABELS.map((dowLabel, r) => {
      const cells = grid[r]
        .map((v, h) => {
          const bg = heatColor(v, maxCell);
          const syncCls = h === 3 ? ' sync-col' : '';
          return `<div class="rhythm-cell${syncCls}" style="background:${bg}" data-dow="${r}" data-hr="${h}" data-val="${v}"></div>`;
        })
        .join('');
      return `<div class="rhythm-row"><span class="rhythm-dow">${dowLabel}</span>${cells}</div>`;
    }).join('');

    const wrap = $('rhythm-wrap');
    const tip = $('rhythm-tooltip');
    gridEl.querySelectorAll('.rhythm-cell').forEach((cell) => {
      cell.addEventListener('pointerenter', (ev) => {
        const r = Number(cell.dataset.dow);
        const h = Number(cell.dataset.hr);
        const v = Number(cell.dataset.val);
        const syncNote = h === 3 ? ' · 含 03:23 每日同步' : '';
        tip.innerHTML = `<div class="tt-title">${DOW_LABELS[r]} ${pad2(h)}:00–${pad2((h + 1) % 24)}:00</div><div class="tt-meta"><strong class="num" style="color:var(--text)">${fmtInt(v)}</strong> 次请求${syncNote}</div>`;
        tip.classList.add('show');
        const wRect = wrap.getBoundingClientRect();
        const cRect = cell.getBoundingClientRect();
        const left = Math.min(Math.max(4, cRect.left - wRect.left - 30), Math.max(4, wRect.width - tip.offsetWidth - 4));
        const top = Math.max(4, cRect.top - wRect.top - tip.offsetHeight - 8);
        tip.style.left = `${left}px`;
        tip.style.top = `${top}px`;
      });
      cell.addEventListener('pointerleave', () => tip.classList.remove('show'));
    });

    const days = RANGE_META[data.range]?.days || 7;
    const avgPerDay = days > 0 ? Math.round((data.summary.total_requests || totalHourly) / days) : 0;
    $('rhythm-avg').textContent = `${fmtInt(avgPerDay)} 次/天`;
    $('rhythm-top-slot').textContent = maxCell > 0 ? `${DOW_LABELS[peakDow]} ${pad2(peakHr)}:00` : '—';
    $('rhythm-active-hrs').textContent = `${activeCells} / 168 格`;

    const dayparts = [
      { label: '深夜 00–05', sum: 0 },
      { label: '上午 06–11', sum: 0 },
      { label: '下午 12–17', sum: 0 },
      { label: '晚间 18–23', sum: 0 },
    ];
    for (let r = 0; r < 7; r++) {
      for (let h = 0; h < 24; h++) {
        dayparts[Math.floor(h / 6)].sum += grid[r][h];
      }
    }
    $('rhythm-dayparts').innerHTML = dayparts
      .map((dp) => `<div class="daypart-cell">
        <div class="daypart-k">${dp.label}</div>
        <div class="daypart-v num">${fmtInt(dp.sum)}<small>${totalHourly > 0 ? fmtPct(dp.sum / totalHourly) : '0.0%'}</small></div>
      </div>`)
      .join('');
  }

  /* ---------- Row 5: Top Data Files + Client Waffle Mosaic ---------- */
  function renderTopEndpoints(data) {
    const total = data.summary.total_requests || 0;
    const allEps = data.endpoints || [];
    const dataOnly = allEps.filter((e) => e.feed === 'open_data' || e.feed === 'new_api' || e.feed === 'markdown' || e.feed === 'catalog');
    const source = state.topFileMode === 'data' && dataOnly.length > 0 ? dataOnly : allEps;
    const denom = state.topFileMode === 'data' && dataOnly.length > 0 ? dataOnly.reduce((a, b) => a + b.requests, 0) : total;

    const topRows = source.slice(0, 7).map((e) => {
      const fi = feedInfo(e.feed);
      return {
        label: e.path,
        tag: fi.short,
        tagClass: fi.pill,
        value: e.requests,
        mono: true,
        copyPath: e.path,
        hasErr: e.err_requests > 0,
      };
    });

    renderShareList('share-endpoints', topRows, denom, {
      accentFirst: true,
      showStatusDot: true,
      emptyText: '当前时间范围内暂无文件访问记录。',
    });

    $('goto-endpoints-btn').textContent = `查看全部 (${allEps.length})`;

    const vStrip = $('vendor-strip');
    const vendors = data.vendors || [];
    if (vendors.length > 0) {
      vStrip.hidden = false;
      vStrip.innerHTML =
        '<span class="stamp">单厂商分片热度：</span>' +
        vendors
          .slice(0, 8)
          .map((v) => `<span class="vendor-chip mono">${esc(v.vendor)} <span class="num">${fmtInt(v.requests)}</span></span>`)
          .join('');
    } else {
      vStrip.hidden = true;
    }
  }

  function apportion100(items) {
    const sum = items.reduce((a, b) => a + b.count, 0);
    if (sum <= 0) return items.map(() => 0);
    const exact = items.map((it) => (it.count / sum) * 100);
    const floors = exact.map((v) => Math.floor(v));
    let rem = 100 - floors.reduce((a, b) => a + b, 0);
    const order = exact
      .map((v, i) => ({ i, frac: v - floors[i] }))
      .sort((a, b) => b.frac - a.frac);
    for (let k = 0; k < rem; k++) {
      floors[order[k % order.length].i]++;
    }
    return floors;
  }

  function renderClientWaffle(data) {
    const total = data.summary.total_requests || 0;
    const map = new Map((data.clients || []).map((c) => [c.client, c.requests]));
    const progCount = (map.get('python') || 0) + (map.get('curl') || 0) + (map.get('js_runtime') || 0) + (map.get('go') || 0) + (map.get('other') || 0);
    const newApiCount = map.get('new_api') || 0;
    const browserCount = map.get('browser') || 0;
    const botCount = (map.get('bot') || 0) + (map.get('unknown') || 0);

    const archetypes = [
      { label: '程序 / 脚本', count: progCount, cls: 'wf-prog', color: '#1d5fbf' },
      { label: 'New API', count: newApiCount, cls: 'wf-newapi', color: '#0f766e' },
      { label: '浏览器', count: browserCount, cls: 'wf-browser', color: '#475569' },
      { label: '爬虫 / 未知', count: botCount, cls: 'wf-bot', color: '#cbd5e1' },
    ];

    $('waffle-legend').innerHTML = archetypes
      .map((a) => `<span class="feed-split-item"><span class="feed-dot" style="background:${a.color}"></span>${a.label} <strong class="num">${total > 0 ? fmtPct(a.count / total) : '0.0%'}</strong></span>`)
      .join('');

    const gridEl = $('waffle-grid');
    if (total === 0) {
      gridEl.innerHTML = Array.from({ length: 100 }, () => '<div class="waffle-cell"></div>').join('');
    } else {
      const counts = apportion100(archetypes);
      const cells = [];
      archetypes.forEach((a, idx) => {
        for (let k = 0; k < counts[idx]; k++) {
          cells.push(`<div class="waffle-cell ${a.cls}" title="${a.label}: ${fmtInt(a.count)} 次 (${fmtPct(a.count / total)})"></div>`);
        }
      });
      gridEl.innerHTML = cells.join('');
    }

    const clientRows = (data.clients || []).slice(0, 6).map((c) => ({
      label: clientLabel(c.client),
      value: c.requests,
    }));
    renderShareList('share-clients', clientRows, total, {
      accentFirst: true,
      emptyText: '当前时间范围内暂无客户端访问记录。',
    });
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
        const copyAttr = r.copyPath ? `data-copy-path="${esc(r.copyPath)}" title="点击复制 ${esc(originBase() + r.copyPath)}"` : '';
        const ccAttr = r.countryCode ? `data-country="${esc(r.countryCode)}"` : '';
        const nameCls = r.mono ? 'share-name mono' : 'share-name';
        const dot = opts.showStatusDot ? `<span class="status-dot${r.hasErr ? ' warn' : ''}" title="${r.hasErr ? '含异常状态响应' : '全部 2xx 成功'}"></span>` : '';
        const tag = r.tag ? `<span class="share-tag ${r.tagClass || ''}">${esc(r.tag)}</span>` : '';
        return `<div class="share-row ${barClass} ${clickClass}" ${copyAttr} ${ccAttr}>
          <div class="share-bar" style="width:${barPct}%"></div>
          <div class="share-ident">${dot}<span class="${nameCls}">${esc(r.label)}</span>${tag}</div>
          <span class="share-pct">${sharePct}</span>
          <span class="share-count">${fmtInt(r.value)}</span>
        </div>`;
      })
      .join('');
  }

  function renderNetworksOverview(data) {
    const total = data.summary.total_requests || 0;
    const ns = data.network_summary || { isp: 0, cloud: 0, scanner: 0, unknown: 0, legacy: 0 };
    const nets = data.networks || [];
    const legacyOther = (ns.legacy || 0) + (ns.unknown || 0);

    const groups = [
      { key: 'isp', label: '宽带 / ISP', count: ns.isp || 0, pill: 'pos', cls: 'net-isp' },
      { key: 'cloud', label: '云机房', count: ns.cloud || 0, pill: 'open', cls: 'net-cloud' },
      { key: 'scanner', label: '已知扫描器', count: ns.scanner || 0, pill: 'neg', cls: 'net-scanner' },
      { key: 'legacy', label: '未采集/未知', count: legacyOther, pill: '', cls: 'net-legacy' },
    ];

    $('network-summary-pills').innerHTML = groups
      .filter((g) => g.count > 0 || g.key !== 'legacy')
      .map((g) => `<span class="pill ${g.pill}">${g.label} ${fmtInt(g.count)}</span>`)
      .join('');

    const barEl = $('network-bar');
    if (total === 0) {
      barEl.innerHTML = '<div class="net-legacy" style="width:100%;opacity:0.4"></div>';
    } else {
      barEl.innerHTML = groups
        .filter((g) => g.count > 0)
        .map((g) => `<div class="${g.cls}" style="width:${((g.count / total) * 100).toFixed(2)}%" title="${g.label}: ${fmtInt(g.count)} (${fmtPct(g.count / total)})"></div>`)
        .join('');
    }

    const tbody = $('network-overview-tbody');
    const topNets = nets.slice(0, 8);
    if (topNets.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6"><div class="empty-box">当前时间范围内暂无运营商记录。</div></td></tr>';
    } else {
      const maxReq = Math.max(1, ...topNets.map((n) => n.requests));
      tbody.innerHTML = topNets
        .map((n) => {
          const info = netTypeInfo(n.net_type);
          const share = total > 0 ? fmtPct(n.requests / total) : '0.0%';
          const microW = Math.max(2, Math.round((n.requests / maxReq) * 100));
          return `<tr>
            <td class="path-cell">
              <span class="path-main">${esc(formatOrgName(n.org))}</span>
              <div class="path-micro-bar" style="width:${microW}%"></div>
            </td>
            <td><span class="pill ${info.pill}">${info.label}</span></td>
            <td class="r num">${fmtInt(n.data_requests || 0)}</td>
            <td class="r num">${fmtInt(n.landing_requests || 0)}</td>
            <td class="r num">${share}</td>
            <td class="r num" style="font-weight:500">${fmtInt(n.requests)}</td>
          </tr>`;
        })
        .join('');
    }

    const realOrgCount = nets.filter((n) => n.org !== '__legacy__').length;
    $('network-total-note').textContent = realOrgCount > 0 ? `共识别 ${realOrgCount} 个运营商` : '升级后新增请求将实时记录运营商 ASN';
  }

  function renderOverview(data) {
    renderKPIs(data);
    renderTrendChart(data);
    renderFeedSplit(data);
    renderWorldMap(data);
    renderFeedDonut(data);
    renderRhythmHeatmap(data);
    renderTopEndpoints(data);
    renderClientWaffle(data);
    renderNetworksOverview(data);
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
    const maxEp = Math.max(1, ...filtered.map((e) => e.requests));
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
        const microW = Math.max(2, Math.round((e.requests / maxEp) * 100));
        const errHtml = e.err_requests > 0 ? `<span class="pill neg">${fmtInt(e.err_requests)}</span>` : '<span class="stamp">0</span>';
        return `<tr>
          <td class="path-cell mono" title="${esc(e.path)}">
            <span class="path-main">${esc(e.path)}</span>
            <div class="path-micro-bar" style="width:${microW}%"></div>
          </td>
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
    const nets = data.networks || [];
    $('all-networks-total').textContent = `${nets.length} 组来源 · 共 ${fmtInt(total)} 次`;
    const netTbody = $('all-networks-tbody');
    if (nets.length === 0) {
      netTbody.innerHTML = '<tr><td colspan="7"><div class="empty-box">当前时间范围内暂无运营商记录。</div></td></tr>';
    } else {
      netTbody.innerHTML = nets
        .map((n) => {
          const info = netTypeInfo(n.net_type);
          const share = total > 0 ? fmtPct(n.requests / total) : '0.0%';
          return `<tr>
            <td>${esc(formatOrgName(n.org))}</td>
            <td><span class="pill ${info.pill}">${info.label}</span></td>
            <td class="r num">${fmtInt(n.data_requests || 0)}</td>
            <td class="r num">${fmtInt(n.landing_requests || 0)}</td>
            <td class="r num">${fmtInt(n.probe_requests || 0)}</td>
            <td class="r num">${share}</td>
            <td class="r num" style="font-weight:500">${fmtInt(n.requests)}</td>
          </tr>`;
        })
        .join('');
    }

    const rows = data.client_matrix || [];
    $('client-cross-total').textContent = `${rows.length} 类客户端 · 共 ${fmtInt(total)} 次`;

    let maxCell = 1;
    for (const r of rows) {
      const other = (r.markdown || 0) + (r.catalog || 0) + (r.other || 0);
      maxCell = Math.max(maxCell, r.open_data || 0, r.new_api || 0, r.landing || 0, other);
    }

    const heatCell = (v) => {
      if (!v) return '<span class="stamp">0</span>';
      const alpha = (0.08 + (Math.log1p(v) / Math.log1p(maxCell)) * 0.24).toFixed(2);
      return `<span class="heat-cell num" style="background:rgba(29,95,191,${alpha})">${fmtInt(v)}</span>`;
    };

    const tbody = $('client-matrix-tbody');
    if (rows.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6"><div class="empty-box">当前时间范围内暂无客户端访问记录。</div></td></tr>';
    } else {
      tbody.innerHTML = rows
        .map((r) => {
          const other = (r.markdown || 0) + (r.catalog || 0) + (r.other || 0);
          return `<tr>
            <td>${esc(clientLabel(r.client))}</td>
            <td class="r">${heatCell(r.open_data || 0)}</td>
            <td class="r">${heatCell(r.new_api || 0)}</td>
            <td class="r">${heatCell(r.landing || 0)}</td>
            <td class="r">${heatCell(other)}</td>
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
    $('src-range').textContent = state.excludeDay1 ? `${meta.label}（12/6 起）` : meta.label;
    $('src-filter').textContent = state.onlyOk ? '纯净访问（已排除 4xx/5xx 与扫描探测）' : '全量记录（含扫描与 404 探测）';
    $('src-elapsed').textContent = data.query_ms != null ? `${fmtInt(data.query_ms)} ms` : '—';
    $('sql-preview').textContent = buildSQLPreview(data.range, state.onlyOk, state.excludeDay1);
  }

  function renderActiveView() {
    const data = state.data;
    if (!data) return;

    $('finding-line').textContent = computeFinding(data);
    const cacheTag = data.cached ? ' · 缓存' : '';
    $('freshness-stamp').textContent = `更新于 ${formatStamp(data.generated_at)}${cacheTag}`;
    if (data.studio_url) $('studio-rail-link').href = data.studio_url;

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

  function emptyPayload(range) {
    return {
      ok: true,
      range,
      only_ok: state.onlyOk,
      generated_at: new Date().toISOString(),
      cached: false,
      query_ms: 0,
      summary: {
        total_requests: 0,
        previous_total_requests: range === '90d' ? null : 0,
        data_requests: 0,
        open_data_requests: 0,
        new_api_requests: 0,
        markdown_requests: 0,
        unique_paths: 0,
        unique_countries: 0,
        ok_rate: 0,
        top_client: '',
        top_country: '',
      },
      statuses: { s2xx: 0, s3xx: 0, s4xx: 0, s5xx: 0, other: 0 },
      series: { current: [], previous: [] },
      hourly: [],
      endpoints: [],
      feeds: [],
      vendors: [],
      clients: [],
      client_matrix: [],
      countries: [],
    };
  }

  async function fetchStats(forceRefresh = false) {
    if (state.loading) return;
    state.loading = true;
    const refreshBtn = $('refresh-btn');
    refreshBtn.disabled = true;

    const params = new URLSearchParams({ range: state.range });
    if (state.onlyOk) params.set('only_ok', '1');
    if (state.excludeDay1) params.set('exclude_day1', '1');
    if (forceRefresh) params.set('refresh', '1');

    try {
      const resp = await fetch(`/api/stats?${params.toString()}`, { headers: { Accept: 'application/json' } });
      const body = await resp.json().catch(() => null);

      if (!resp.ok || !body || body.ok === false) {
        if (body && body.error === 'not_configured') {
          setNotice('warn', '尚未在 Cloudflare Pages 环境变量中配置只读查询密钥（CF_ACCOUNT_ID / CF_ANALYTICS_TOKEN），配置并重新部署后即可自动展示实时数据。', true);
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
        if (!state.data) $('finding-line').textContent = '读取访问统计失败，请点击右上角重试。';
        return;
      }

      setNotice(null);
      state.data = body;
      state.lastGoodAt = body.generated_at || new Date().toISOString();
      renderActiveView();
    } catch (err) {
      const suffix = state.lastGoodAt ? `（上次成功更新：${formatStamp(state.lastGoodAt)}）` : '';
      setNotice('err', `网络请求失败：${err.message || '请检查网络连接'}${suffix}`, true);
      if (!state.data) $('finding-line').textContent = '无法连接 /api/stats，请确认页面部署在 Cloudflare Pages 环境。';
    } finally {
      state.loading = false;
      refreshBtn.disabled = false;
    }
  }

  function bindEvents() {
    document.querySelectorAll('.rail-btn[data-view]').forEach((btn) => {
      btn.addEventListener('click', () => setView(btn.dataset.view));
    });

    $('range-group').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-range]');
      if (!btn || btn.dataset.range === state.range) return;
      state.range = btn.dataset.range;
      document.querySelectorAll('#range-group button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.range === state.range)));
      fetchStats(false);
    });

    $('ok-filter-group').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-ok]');
      if (!btn) return;
      const nextOk = btn.dataset.ok === '1';
      if (nextOk === state.onlyOk) return;
      state.onlyOk = nextOk;
      document.querySelectorAll('#ok-filter-group button').forEach((b) => b.setAttribute('aria-pressed', String((b.dataset.ok === '1') === state.onlyOk)));
      fetchStats(false);
    });

    $('chart-mode-group').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-mode]');
      if (!btn || btn.dataset.mode === state.chartMode) return;
      state.chartMode = btn.dataset.mode;
      document.querySelectorAll('#chart-mode-group button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.mode === state.chartMode)));
      if (state.data) renderTrendChart(state.data);
    });

    $('top-file-mode').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-fmode]');
      if (!btn || btn.dataset.fmode === state.topFileMode) return;
      state.topFileMode = btn.dataset.fmode;
      document.querySelectorAll('#top-file-mode button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.fmode === state.topFileMode)));
      if (state.data) renderTopEndpoints(state.data);
    });

    $('refresh-btn').addEventListener('click', () => fetchStats(true));
    $('notice-retry-btn').addEventListener('click', () => fetchStats(true));

    $('series-tabs').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-series]');
      if (!btn || btn.dataset.series === state.seriesKey) return;
      state.seriesKey = btn.dataset.series;
      document.querySelectorAll('#series-tabs button').forEach((b) => b.setAttribute('aria-selected', String(b.dataset.series === state.seriesKey)));
      if (state.data) renderTrendChart(state.data);
    });

    $('compare-btn').addEventListener('click', () => {
      state.compare = !state.compare;
      if (state.data) renderTrendChart(state.data);
    });

    $('day1-btn').addEventListener('click', () => {
      state.excludeDay1 = !state.excludeDay1;
      $('day1-btn').setAttribute('aria-pressed', String(state.excludeDay1));
      fetchStats(false);
    });

    $('goto-endpoints-btn').addEventListener('click', () => setView('endpoints'));
    $('goto-clients-btn').addEventListener('click', () => setView('clients'));
    $('goto-regions-btn').addEventListener('click', () => setView('clients'));
    $('goto-networks-btn').addEventListener('click', () => setView('clients'));

    $('endpoint-search').addEventListener('input', (ev) => {
      state.endpointQuery = ev.target.value || '';
      if (state.data) renderEndpointsView(state.data);
    });

    $('endpoint-feed-filter').addEventListener('click', (ev) => {
      const btn = ev.target.closest('button[data-feed]');
      if (!btn) return;
      state.endpointFeed = btn.dataset.feed;
      document.querySelectorAll('#endpoint-feed-filter button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.feed === state.endpointFeed)));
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

    $('copy-sql-btn').addEventListener('click', () => copyText($('sql-preview').textContent, '已复制 SQL 查询语句'));
    $('export-csv-btn').addEventListener('click', exportCSV);
    $('export-json-btn').addEventListener('click', exportJSON);

    window.addEventListener('hashchange', () => {
      const hashView = location.hash.replace(/^#/, '');
      if (VIEW_TITLES[hashView] && hashView !== state.view) setView(hashView);
    });
  }

  function init() {
    $('scope-tag').textContent = `${location.host || 'price.498756.xyz'} · pricemap_requests`;
    $('sql-preview').textContent = buildSQLPreview(state.range, state.onlyOk, state.excludeDay1);
    bindEvents();
    const initialHash = location.hash.replace(/^#/, '');
    if (VIEW_TITLES[initialHash]) setView(initialHash);
    ensureWorldMap();
    fetchStats(false);
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
})();
