const RANGE_CONFIG = {
  "24h": {
    count: 24,
    stepMs: 3600 * 1000,
    bucketExpr: "toStartOfInterval(timestamp, INTERVAL '1' HOUR)",
    currentCutoff: "toStartOfInterval(NOW() - INTERVAL '23' HOUR, INTERVAL '1' HOUR)",
    seriesCutoff: "toStartOfInterval(NOW() - INTERVAL '47' HOUR, INTERVAL '1' HOUR)",
    hasPrevious: true,
  },
  "7d": {
    count: 7,
    stepMs: 86400 * 1000,
    bucketExpr: "toStartOfInterval(timestamp, INTERVAL '1' DAY)",
    currentCutoff: "toStartOfInterval(NOW() - INTERVAL '6' DAY, INTERVAL '1' DAY)",
    seriesCutoff: "toStartOfInterval(NOW() - INTERVAL '13' DAY, INTERVAL '1' DAY)",
    hasPrevious: true,
  },
  "30d": {
    count: 30,
    stepMs: 86400 * 1000,
    bucketExpr: "toStartOfInterval(timestamp, INTERVAL '1' DAY)",
    currentCutoff: "toStartOfInterval(NOW() - INTERVAL '29' DAY, INTERVAL '1' DAY)",
    seriesCutoff: "toStartOfInterval(NOW() - INTERVAL '59' DAY, INTERVAL '1' DAY)",
    hasPrevious: true,
  },
  "90d": {
    count: 90,
    stepMs: 86400 * 1000,
    bucketExpr: "toStartOfInterval(timestamp, INTERVAL '1' DAY)",
    currentCutoff: "toStartOfInterval(NOW() - INTERVAL '89' DAY, INTERVAL '1' DAY)",
    seriesCutoff: "toStartOfInterval(NOW() - INTERVAL '89' DAY, INTERVAL '1' DAY)",
    hasPrevious: false,
  },
};

const EXCLUDE_SELF = "blob1 NOT IN ('/api/stats', '/stats', '/stats/', '/stats/index.html')";
const CLEAN_FILTER = "blob5 IN ('200', '201', '204', '206', '301', '302', '304', '307', '308') AND blob2 NOT IN ('probe', 'other') AND blob1 NOT LIKE '/api/v1/guest/%'";
const LAUNCH_DAY_CUTOFF_SQL = "toDateTime('2026-12-06 00:00:00')";
const LAUNCH_DAY_CUTOFF_MS = Date.UTC(2026, 11, 6, 0, 0, 0);

function jsonResponse(body, status = 200, cacheControl = "no-store") {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json; charset=utf-8",
      "Cache-Control": cacheControl,
      "X-Robots-Tag": "noindex, nofollow",
      "X-Content-Type-Options": "nosniff",
    },
  });
}

function normalizeUTCTimestamp(raw) {
  const s = String(raw || "").trim();
  if (!s) return "";
  if (s.includes("T") && (s.endsWith("Z") || s.includes("+"))) {
    return new Date(s).toISOString();
  }
  return new Date(s.replace(" ", "T") + "Z").toISOString();
}

async function runAEQuery(accountId, token, sql) {
  const endpoint = `https://api.cloudflare.com/client/v4/accounts/${accountId}/analytics_engine/sql`;
  const resp = await fetch(endpoint, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "text/plain; charset=utf-8",
    },
    body: sql,
  });
  const text = await resp.text();
  if (!resp.ok) {
    let detail = text.slice(0, 240);
    try {
      const parsed = JSON.parse(text);
      if (parsed?.errors?.[0]?.message) detail = parsed.errors[0].message;
    } catch {
      // keep raw detail snippet
    }
    throw new Error(`Cloudflare SQL API (${resp.status}): ${detail}`);
  }
  const data = JSON.parse(text);
  return Array.isArray(data?.data) ? data.data : [];
}

function buildBuckets(cfg, nowMs, seriesRows) {
  const endMs = Math.floor(nowMs / cfg.stepMs) * cfg.stepMs;
  const current = [];
  const previous = [];
  const bucketMap = new Map();

  for (let i = cfg.count - 1; i >= 0; i--) {
    const iso = new Date(endMs - i * cfg.stepMs).toISOString();
    const item = { bucket: iso, total: 0, by_feed: {} };
    current.push(item);
    bucketMap.set(iso, item);
  }

  if (cfg.hasPrevious) {
    for (let i = cfg.count * 2 - 1; i >= cfg.count; i--) {
      const iso = new Date(endMs - i * cfg.stepMs).toISOString();
      const item = { bucket: iso, total: 0, by_feed: {} };
      previous.push(item);
      bucketMap.set(iso, item);
    }
  }

  for (const row of seriesRows) {
    const iso = normalizeUTCTimestamp(row.bucket);
    const slot = bucketMap.get(iso);
    if (!slot) continue;
    const count = Math.round(Number(row.requests) || 0);
    const feed = String(row.feed || "other");
    slot.total += count;
    slot.by_feed[feed] = (slot.by_feed[feed] || 0) + count;
  }

  return { current, previous };
}

export async function onRequestGet(context) {
  const { request, env } = context;
  const url = new URL(request.url);
  const rawRange = (url.searchParams.get("range") || "7d").toLowerCase();
  const range = RANGE_CONFIG[rawRange] ? rawRange : "7d";
  const onlyOk = url.searchParams.get("clean") === "1" || url.searchParams.get("only_ok") === "1";
  const excludeDay1 = url.searchParams.get("exclude_day1") === "1";
  const forceRefresh = url.searchParams.get("refresh") === "1";

  const accountId = (env?.CF_ACCOUNT_ID || "").trim();
  const token = (env?.CF_ANALYTICS_TOKEN || "").trim();
  if (!accountId || !token) {
    return jsonResponse(
      {
        ok: false,
        error: "not_configured",
        message: "CF_ACCOUNT_ID or CF_ANALYTICS_TOKEN secret is not configured in Cloudflare Pages.",
      },
      503,
      "no-store"
    );
  }

  const cache = caches.default;
  const cacheKey = new Request(
    `${url.origin}/api/stats?range=${range}&only_ok=${onlyOk ? "1" : "0"}&exclude_day1=${excludeDay1 ? "1" : "0"}`,
    { method: "GET" }
  );
  if (!forceRefresh) {
    const cached = await cache.match(cacheKey);
    if (cached) {
      const data = await cached.json();
      data.cached = true;
      return jsonResponse(data, 200, "public, max-age=60");
    }
  }

  const cfg = RANGE_CONFIG[range];
  const started = Date.now();
  const extraFilter = onlyOk ? `AND ${CLEAN_FILTER}` : "";
  const day1Filter = excludeDay1 ? `AND timestamp >= ${LAUNCH_DAY_CUTOFF_SQL}` : "";

  const sqlSeries = `
    SELECT
      ${cfg.bucketExpr} AS bucket,
      blob2 AS feed,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.seriesCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY bucket, feed
    ORDER BY bucket ASC
    LIMIT 2000
  `;

  const sqlEndpoints = `
    SELECT
      blob1 AS path,
      blob2 AS feed,
      blob5 AS status,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.currentCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY path, feed, status
    ORDER BY requests DESC
    LIMIT 400
  `;

  const sqlClients = `
    SELECT
      blob4 AS client,
      blob2 AS feed,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.currentCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY client, feed
    ORDER BY requests DESC
    LIMIT 200
  `;

  const sqlCountries = `
    SELECT
      blob3 AS country,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.currentCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY country
    ORDER BY requests DESC
    LIMIT 200
  `;

  const sqlHourly = `
    SELECT
      toStartOfInterval(timestamp, INTERVAL '1' HOUR) AS hr_bucket,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.currentCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY hr_bucket
    ORDER BY hr_bucket ASC
    LIMIT 2500
  `;

  const sqlNetworks = `
    SELECT
      blob6 AS org,
      blob7 AS net_type,
      blob2 AS feed,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.currentCutoff}
      ${day1Filter}
      AND ${EXCLUDE_SELF}
      ${extraFilter}
    GROUP BY org, net_type, feed
    ORDER BY requests DESC
    LIMIT 300
  `;

  try {
    const [seriesRows, endpointRows, clientRows, countryRows, hourlyRows, networkRows] = await Promise.all([
      runAEQuery(accountId, token, sqlSeries),
      runAEQuery(accountId, token, sqlEndpoints),
      runAEQuery(accountId, token, sqlClients),
      runAEQuery(accountId, token, sqlCountries),
      runAEQuery(accountId, token, sqlHourly),
      runAEQuery(accountId, token, sqlNetworks),
    ]);

    const nowMs = Date.now();
    const series = buildBuckets(cfg, nowMs, seriesRows);

    const epMap = new Map();
    const feedMap = new Map();
    const vendorMap = new Map();
    const statuses = { s2xx: 0, s3xx: 0, s4xx: 0, s5xx: 0, other: 0 };
    let totalRequests = 0;
    let okRequests = 0;

    for (const row of endpointRows) {
      const path = String(row.path || "/");
      const feed = String(row.feed || "other");
      const statusNum = parseInt(String(row.status || "200"), 10);
      const count = Math.round(Number(row.requests) || 0);
      if (count <= 0) continue;

      totalRequests += count;
      if (statusNum >= 200 && statusNum < 300) {
        statuses.s2xx += count;
        okRequests += count;
      } else if (statusNum >= 300 && statusNum < 400) {
        statuses.s3xx += count;
        okRequests += count;
      } else if (statusNum >= 400 && statusNum < 500) {
        statuses.s4xx += count;
      } else if (statusNum >= 500 && statusNum < 600) {
        statuses.s5xx += count;
      } else {
        statuses.other += count;
      }

      feedMap.set(feed, (feedMap.get(feed) || 0) + count);

      const vendorMatch = path.match(/^\/api\/v1\/vendors\/([a-z0-9-]+)\.json$/i);
      if (vendorMatch) {
        const v = vendorMatch[1].toLowerCase();
        vendorMap.set(v, (vendorMap.get(v) || 0) + count);
      }

      const key = `${path}::${feed}`;
      let entry = epMap.get(key);
      if (!entry) {
        entry = { path, feed, requests: 0, ok_requests: 0, err_requests: 0 };
        epMap.set(key, entry);
      }
      entry.requests += count;
      if (statusNum >= 200 && statusNum < 400) entry.ok_requests += count;
      else entry.err_requests += count;
    }

    const endpoints = [...epMap.values()].sort((a, b) => b.requests - a.requests || a.path.localeCompare(b.path));
    const feeds = [...feedMap.entries()]
      .map(([feed, requests]) => ({ feed, requests }))
      .sort((a, b) => b.requests - a.requests);
    const vendors = [...vendorMap.entries()]
      .map(([vendor, requests]) => ({ vendor, requests }))
      .sort((a, b) => b.requests - a.requests);

    const clientTotals = new Map();
    const matrixMap = new Map();
    for (const row of clientRows) {
      const client = String(row.client || "unknown");
      const feed = String(row.feed || "other");
      const count = Math.round(Number(row.requests) || 0);
      if (count <= 0) continue;

      clientTotals.set(client, (clientTotals.get(client) || 0) + count);

      let m = matrixMap.get(client);
      if (!m) {
        m = { client, open_data: 0, new_api: 0, landing: 0, markdown: 0, catalog: 0, other: 0, total: 0 };
        matrixMap.set(client, m);
      }
      if (feed in m) m[feed] += count;
      else m.other += count;
      m.total += count;
    }

    const clients = [...clientTotals.entries()]
      .map(([client, requests]) => ({ client, requests }))
      .sort((a, b) => b.requests - a.requests);

    const clientMatrix = [...matrixMap.values()].sort((a, b) => b.total - a.total);

    const countries = countryRows
      .map((row) => ({
        country: String(row.country || "XX").toUpperCase(),
        requests: Math.round(Number(row.requests) || 0),
      }))
      .filter((c) => c.requests > 0)
      .sort((a, b) => b.requests - a.requests);

    const hourly = hourlyRows
      .map((row) => [normalizeUTCTimestamp(row.hr_bucket), Math.round(Number(row.requests) || 0)])
      .filter(([iso, n]) => Boolean(iso) && n > 0);

    const netMap = new Map();
    const netSummary = { isp: 0, cloud: 0, scanner: 0, unknown: 0, legacy: 0 };
    for (const row of networkRows) {
      const count = Math.round(Number(row.requests) || 0);
      if (count <= 0) continue;
      const rawOrg = String(row.org || "").trim();
      const rawType = String(row.net_type || "").trim().toLowerCase();
      const org = rawOrg || "__legacy__";
      const netType = rawOrg ? (rawType || "unknown") : "legacy";
      const feed = String(row.feed || "other");

      if (netType in netSummary) netSummary[netType] += count;
      else netSummary.unknown += count;

      const key = `${org}::${netType}`;
      let entry = netMap.get(key);
      if (!entry) {
        entry = { org, net_type: netType, requests: 0, data_requests: 0, landing_requests: 0, probe_requests: 0 };
        netMap.set(key, entry);
      }
      entry.requests += count;
      if (feed === "open_data" || feed === "new_api" || feed === "markdown" || feed === "catalog") {
        entry.data_requests += count;
      } else if (feed === "landing") {
        entry.landing_requests += count;
      } else {
        entry.probe_requests += count;
      }
    }
    const networks = [...netMap.values()].sort((a, b) => b.requests - a.requests || a.org.localeCompare(b.org));

    const prevCovered = cfg.hasPrevious && (!excludeDay1 || (nowMs - cfg.count * cfg.stepMs >= LAUNCH_DAY_CUTOFF_MS));
    const previousTotal = prevCovered
      ? series.previous.reduce((sum, b) => sum + b.total, 0)
      : null;

    const openCount = feedMap.get("open_data") || 0;
    const newApiCount = feedMap.get("new_api") || 0;
    const mdCount = feedMap.get("markdown") || 0;

    const payload = {
      ok: true,
      range,
      only_ok: onlyOk,
      exclude_day1: excludeDay1,
      generated_at: new Date(nowMs).toISOString(),
      cached: false,
      query_ms: Date.now() - started,
      studio_url: "https://dash.cloudflare.com/?to=/:account/workers/analytics-engine/studio",
      summary: {
        total_requests: totalRequests,
        previous_total_requests: previousTotal,
        data_requests: openCount + newApiCount + mdCount,
        open_data_requests: openCount,
        new_api_requests: newApiCount,
        markdown_requests: mdCount,
        unique_paths: endpoints.length,
        unique_countries: countries.length,
        ok_rate: totalRequests > 0 ? okRequests / totalRequests : 0,
        top_client: clients[0]?.client || "",
        top_country: countries[0]?.country || "",
      },
      statuses,
      network_summary: netSummary,
      networks,
      series,
      hourly,
      endpoints,
      feeds,
      vendors,
      clients,
      client_matrix: clientMatrix,
      countries,
    };

    const resp = jsonResponse(payload, 200, "public, max-age=60");
    context.waitUntil(cache.put(cacheKey, resp.clone()));
    return resp;
  } catch (err) {
    return jsonResponse(
      {
        ok: false,
        error: "query_failed",
        message: err?.message || "Failed to query Cloudflare Analytics Engine",
      },
      502,
      "no-store"
    );
  }
}
