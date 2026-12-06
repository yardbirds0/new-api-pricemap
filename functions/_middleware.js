function classifyFeed(pathname, method, status) {
  if (status >= 400 || (method !== "GET" && method !== "HEAD")) {
    return "probe";
  }
  if (
    pathname === "/api/v1/meta.json" ||
    pathname === "/api/v1/models.json" ||
    pathname === "/api/v1/models-active.json" ||
    pathname === "/api/v1/channels.json" ||
    pathname === "/api/v1/calendars.json" ||
    pathname === "/api/v1/pricing.csv" ||
    /^\/api\/v1\/vendors\/[a-z0-9-]+\.json$/i.test(pathname)
  ) {
    return "open_data";
  }
  if (
    pathname === "/api/ratio_config" ||
    pathname === "/api/ratio_config.json" ||
    pathname === "/api/pricing" ||
    pathname === "/api/pricing.json" ||
    /^\/api\/newapi\/[a-z0-9_.-]+\.json$/i.test(pathname) ||
    /^\/llm-metadata\/[a-z0-9_.-]+\.json$/i.test(pathname)
  ) {
    return "new_api";
  }
  if (pathname.startsWith("/api/catalog/")) return "catalog";
  if (pathname === "/PRICING.md") return "markdown";
  if (pathname === "/" || pathname === "/index.html") return "landing";
  return "probe";
}

function classifyClient(ua) {
  const s = (ua || "").toLowerCase();
  if (!s) return "unknown";
  if (s.includes("new-api") || s.includes("one-api")) return "new_api";
  if (s.includes("curl/")) return "curl";
  if (s.includes("python") || s.includes("httpx") || s.includes("aiohttp")) return "python";
  if (s.includes("node") || s.includes("undici") || s.includes("deno") || s.includes("bun")) return "js_runtime";
  if (s.includes("go-http-client")) return "go";
  if (s.includes("bot") || s.includes("spider") || s.includes("crawler")) return "bot";
  if (s.includes("mozilla/") || s.includes("chrome/") || s.includes("safari/")) return "browser";
  return "other";
}

export async function onRequest(context) {
  const { request, env, next } = context;
  if (request.method === "OPTIONS") {
    return new Response(null, {
      status: 204,
      headers: {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Methods": "GET, HEAD, OPTIONS",
        "Access-Control-Max-Age": "86400",
      },
    });
  }

  const url = new URL(request.url);
  const path = url.pathname;
  if (path === "/api/stats" || path === "/stats" || path === "/stats/" || path.startsWith("/stats/")) {
    return next();
  }
  const upstream = await next();

  const headers = new Headers(upstream.headers);
  headers.set("Access-Control-Allow-Origin", "*");
  headers.set("X-Content-Type-Options", "nosniff");
  if (path === "/api/pricing" || path === "/api/ratio_config") {
    headers.set("Content-Type", "application/json; charset=utf-8");
  } else if (path === "/PRICING.md") {
    headers.set("Content-Type", "text/markdown; charset=utf-8");
  }

  const ua = request.headers.get("user-agent") || "";
  if (ua.toLowerCase().includes("pricemap-verify")) {
    return new Response(upstream.body, {
      status: upstream.status,
      statusText: upstream.statusText,
      headers,
    });
  }

  const feed = classifyFeed(path, request.method, upstream.status);
  const client = classifyClient(ua);
  const country = request.cf?.country || "XX";
  const colo = request.cf?.colo || "";

  // Structured privacy-friendly log for Cloudflare Workers Logs (groupable by path/feed/client/country).
  console.log(
    JSON.stringify({
      event: "pricemap_request",
      path,
      feed,
      method: request.method,
      status: upstream.status,
      country,
      colo,
      client,
    })
  );

  // Optional Cloudflare Workers Analytics Engine hook if bound as PRICEMAP_ANALYTICS.
  try {
    env?.PRICEMAP_ANALYTICS?.writeDataPoint({
      blobs: [path, feed, country, client, String(upstream.status)],
      doubles: [1],
      indexes: [feed],
    });
  } catch {
    // Analytics must never break pricing responses.
  }

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers,
  });
}
