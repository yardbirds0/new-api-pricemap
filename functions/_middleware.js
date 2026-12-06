function classifyFeed(pathname) {
  if (pathname.startsWith("/api/v1/")) return "open_data";
  if (
    pathname.startsWith("/api/newapi/") ||
    pathname.startsWith("/llm-metadata/") ||
    pathname === "/api/ratio_config" ||
    pathname === "/api/ratio_config.json" ||
    pathname === "/api/pricing" ||
    pathname === "/api/pricing.json"
  ) {
    return "new_api";
  }
  if (pathname.startsWith("/api/catalog/")) return "catalog";
  if (pathname === "/PRICING.md") return "markdown";
  if (pathname === "/" || pathname === "/index.html") return "landing";
  return "other";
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

  const feed = classifyFeed(path);
  const client = classifyClient(request.headers.get("user-agent"));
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
