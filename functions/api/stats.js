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
  const cacheKey = new Request(`${url.origin}/api/stats?range=${range}`, { method: "GET" });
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

  const sqlSeries = `
    SELECT
      ${cfg.bucketExpr} AS bucket,
      blob2 AS feed,
      SUM(_sample_interval) AS requests
    FROM pricemap_requests
    WHERE timestamp >= ${cfg.seriesCutoff}
      AND ${EXCLUDE_SELF}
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
      AND ${EXCLUDE_SELF}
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
      AND ${EXCLUDE_SELF}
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
      AND ${EXCLUDE_SELF}
    GROUP BY country
    ORDER BY requests DESC
    LIMIT 200
  `;

  try {
    const [seriesRows, endpointRows, clientRows, countryRows] = await Promise.all([
      runAEQuery(accountId, token, sqlSeries),
      runAEQuery(accountId, token, sqlEndpoints),
      runAEQuery(accountId, token, sqlClients),
      runAEQuery(accountId, token, sqlCountries),
    ]);

    const nowMs = Date.now();
    const series = buildBuckets(cfg, nowMs, seriesRows);

    // Aggregate endpoints by path + feed with 2xx vs error split
    const epMap = new Map();
    const feedMap = new Map();
    let totalRequests = 0;
    let okRequests = 0;

    for (const row of endpointRows) {
      const path = String(row.path || "/");
      const feed = String(row.feed || "other");
      const statusNum = parseInt(String(row.status || "200"), 10);
      const count = Math.round(Number(row.requests) || 0);
      if (count <= 0) continue;

      totalRequests += count;
      if (statusNum >= 200 && statusNum < 400) okRequests += count;

      feedMap.set(feed, (feedMap.get(feed) || 0) + count);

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

    // Aggregate clients + client x feed matrix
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

    const previousTotal = cfg.hasPrevious
      ? series.previous.reduce((sum, b) => sum + b.total, 0)
      : null;

    const payload = {
      ok: true,
      range,
      generated_at: new Date(nowMs).toISOString(),
      cached: false,
      query_ms: Date.now() - started,
      studio_url: "https://dash.cloudflare.com/?to=/:account/workers/analytics-engine/studio",
      summary: {
        total_requests: totalRequests,
        previous_total_requests: previousTotal,
        open_data_requests: feedMap.get("open_data") || 0,
        new_api_requests: feedMap.get("new_api") || 0,
        unique_paths: endpoints.length,
        unique_countries: countries.length,
        ok_rate: totalRequests > 0 ? okRequests / totalRequests : 0,
        top_client: clients[0]?.client || "",
      },
      series,
      endpoints,
      feeds,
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
