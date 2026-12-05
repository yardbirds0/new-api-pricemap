<div align="center">

<img src="web/public/favicon.svg" width="84" height="84" alt="PriceMap Logo" />

# PriceMap (`new-api-pricemap`)

**Daily-Updated Open AI Model Pricing, Specs & Benchmark Feed — Plus a Self-Hosted New API Pricing & Mapping Console**

Automatically syncs first-party pricing, capabilities, live FX rates, holiday time-of-use rules, and Artificial Analysis v3 benchmarks from 29 model vendors every day,<br/>serving ready-to-use Open Data endpoints (JSON / CSV / Markdown) and New API upstream feeds — with an optional self-hosted console for channel mapping, diff checks, and ratio writeback.

<p>
  <a href="./README.md">简体中文</a> · <strong>English</strong>
</p>

<p>
  <a href="https://price.498756.xyz/"><img src="https://img.shields.io/badge/Live_Pricing_Site-price.498756.xyz-F38020?style=flat-square&logo=cloudflarepages&logoColor=white" alt="PriceMap Live Site" /></a>
  <a href="https://yardbirds0.github.io/new-api-pricemap/"><img src="https://img.shields.io/badge/Mirror-GitHub_Pages-0369A1?style=flat-square&logo=githubpages&logoColor=white" alt="GitHub Pages Mirror" /></a>
  <a href="https://github.com/yardbirds0/new-api-pricemap/tree/data"><img src="https://img.shields.io/badge/Data_Branch-data_(CDN_Ready)-10B981?style=flat-square&logo=jsdelivr&logoColor=white" alt="Data Branch CDN" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/React-19-087EA4?style=flat-square&logo=react&logoColor=white" alt="React 19" />
  <img src="https://img.shields.io/badge/SQLite-Pure_Go_(Zero_CGO)-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Pure Go" />
  <img src="https://img.shields.io/badge/New_API-Compatible-0284C7?style=flat-square" alt="New API Compatible" />
  <img src="https://img.shields.io/badge/Docker-amd64_%7C_arm64-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Multi-Arch" />
</p>

<p>
  <a href="#public-pricing-specs--benchmark-feed-zero-deployment-daily-sync">Public Data Feed</a> ·
  <a href="#1-for-apps-scripts--ai-agents-general-purpose-open-data-no-new-api-fields">Non-New-API Usage</a> ·
  <a href="#2-for-new-api-operators-upstream-pricing-sync">New API Upstream Sync</a> ·
  <a href="#core-features">About the Project</a> ·
  <a href="#feature-details--ui-preview">UI Preview</a> ·
  <a href="#deployment">Deployment</a> ·
  <a href="#workflow">Workflow</a>
</p>

</div>

---

## Public Pricing, Specs & Benchmark Feed (Zero Deployment, Daily Sync)

If you just want a clean, up-to-date dataset of AI model pricing, model capabilities, and speed benchmarks, you can consume our hosted static site and `data` branch directly — **no installation or server required**.

- **Primary Site & API Origin (Cloudflare Pages Global Edge, Recommended)**: https://price.498756.xyz/
- **Mirror 1 (GitHub Pages)**: https://yardbirds0.github.io/new-api-pricemap/
- **Mirror 2 (jsDelivr CDN, `data` branch)**: `https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`
- **Mirror 3 (GitHub Raw, `data` branch)**: `https://raw.githubusercontent.com/yardbirds0/new-api-pricemap/data`

> [!TIP]
> **Automated Daily Sync**: GitHub Actions runs daily at **UTC 19:23 (03:23 Beijing Time)** to fetch **29 first-party vendor pricing docs**, **24 unauthenticated official model spec docs**, **OpenRouter key-free capability fallbacks** (with regional +10% surcharges normalized out), **live USD/CNY exchange rates**, **public holiday calendars**, and **Artificial Analysis v3 throughput & latency benchmarks**, then publishes identical file layouts to the dedicated [`data`](https://github.com/yardbirds0/new-api-pricemap/tree/data) branch (auto-deploying to Cloudflare Pages at `price.498756.xyz` within seconds) and GitHub Pages.

Two cleanly separated public feeds are hosted under the same base URL:
1. **General-Purpose Open Data (`/api/v1/*`, `PRICING.md`)**: Built for any application, billing engine, script, comparison site, or AI Agent — **strictly zero New API-specific fields**.
2. **New API Upstream Sync (`/api/newapi/*`, `/api/ratio_config`, `/api/pricing`)**: Purpose-built for New API's "Fetch Upstream Pricing" workflow.

---

### 1. For Apps, Scripts & AI Agents (General-Purpose Open Data, No New API Fields)

#### Available Endpoints

Append any path below to `https://price.498756.xyz` (or any mirror origin listed above):

| Path | Purpose | Contents |
| :--- | :--- | :--- |
| `/api/v1/meta.json` | Manifest & change detection | Build timestamp, live FX rate, vendor shard index, per-file `sha256` & byte size, sync status report |
| `/api/v1/models-active.json` | Active official models (Recommended) | Excludes retired/legacy models (410+ active first-party models), ready for production apps |
| `/api/v1/models.json` | Full official catalog | All 29 vendors / 610+ official models (including `legacy: true`), with pricing, time-of-use rules, specs, and performance |
| `/api/v1/vendors/{vendor}.json` | Per-vendor shards | Fetch only the vendor you need (e.g. `openai.json`, `anthropic.json`, `google-gemini.json`, `deepseek.json`) |
| `/api/v1/channels.json` | Aggregator / channel quotes | 870+ third-party channel listings (OpenRouter, SiliconFlow, etc., `basis: "channel"`) with specs & performance, isolated from official prices |
| `/api/v1/calendars.json` | Public holiday calendars | e.g. `cn-public-holidays` (statutory holidays & makeup workdays), paired with `schedule.exclude_holidays` |
| `/api/v1/pricing.csv` | Flat CSV table | Direct import into Excel, Pandas, DuckDB, or SQL databases |
| `/PRICING.md` | Markdown cheat sheet | Human-readable overview or ready-to-paste context for LLMs / RAG / Agents |

#### Data Conventions

- **Decimal strings for all monetary values** (e.g. `"0.75"`, `"3.75"`), normalized to `per_1m_tokens` to avoid floating-point rounding drift.
- **Native currency + live USD conversion**: CNY-priced vendors keep native `currency: "CNY"` at the top level while providing live FX-converted USD equivalents under `pricing.usd`.
- **Unknown is omitted — never `0` or `false`**: Unverified capabilities or pricing fields are omitted rather than zero-filled.
- **Official vs. channel strictly separated**: `models.json` contains only `basis: "official"` models; third-party quotes live exclusively in `channels.json` (`basis: "channel"`).
- **Traceable spec priority**: Capabilities (`specs`) merge in priority order `official > service:* > openrouter > reference:*`, recording contributing origins in `specs.sources` (`context_window`, `max_output_tokens`, `input_modalities`, `reasoning`, `reasoning_effort`, `function_calling`, `structured_outputs`, `prompt_caching`, `knowledge_cutoff`, etc.).
- **Real-world benchmarks (`performance`)**: Includes Artificial Analysis Methodology v3.0 metrics (`output_tps`, `first_token_seconds`, `median_e2e_seconds`).

#### Quick Start Snippets

**Check `meta.json` SHA-256 before fetching (`curl`):**

```bash
# 1. Inspect ~2KB manifest for generated_at and file hashes
curl -s https://price.498756.xyz/api/v1/meta.json

# 2. Fetch a single vendor shard (e.g., OpenAI)
curl -s https://price.498756.xyz/api/v1/vendors/openai.json
```

**Python (exact arithmetic with `Decimal`):**

```python
from decimal import Decimal
import json, urllib.request

url = "https://price.498756.xyz/api/v1/models-active.json"
data = json.loads(urllib.request.urlopen(url, timeout=15).read().decode("utf-8"))
by_id = {m["id"]: m for m in data["models"]}

m = by_id["gpt-6.1-sol"]
input_usd = Decimal(m["pricing"]["usd"]["input"])
output_usd = Decimal(m["pricing"]["usd"]["output"])
ctx = m.get("specs", {}).get("context_window")
tps = m.get("performance", {}).get("output_tps")
print(m["id"], input_usd, output_usd, ctx, tps)
```

**Node.js / TypeScript:**

```ts
const base = "https://price.498756.xyz";
const meta = await fetch(`${base}/api/v1/meta.json`).then((r) => r.json());
const { models } = await fetch(`${base}/api/v1/models-active.json`).then((r) => r.json());
console.log(meta.generated_at, models.length, meta.exchange_rate.rate);
```

<details>
<summary>Show sample model record (<code>/api/v1/models-active.json</code>)</summary>

```json
{
  "id": "gpt-6.1-sol",
  "display_name": "GPT-6.1 Sol",
  "publisher": "openai",
  "source_id": "openai",
  "basis": "official",
  "released_at": "2026-09-29",
  "legacy": false,
  "pricing": {
    "currency": "USD",
    "unit": "per_1m_tokens",
    "input": "2",
    "output": "10",
    "cache_read": "0.1",
    "cache_write": "2.5",
    "usd": {
      "input": "2",
      "output": "10",
      "cache_read": "0.1",
      "cache_write": "2.5"
    },
    "observed_at": "2026-11-30T13:36:00Z"
  },
  "specs": {
    "context_window": 1050000,
    "max_input_tokens": 922000,
    "max_output_tokens": 128000,
    "input_modalities": ["text", "image"],
    "output_modalities": ["text"],
    "reasoning": true,
    "reasoning_effort": ["low", "medium", "high", "xhigh", "max"],
    "function_calling": true,
    "structured_outputs": true,
    "prompt_caching": true,
    "knowledge_cutoff": "2026-04-30",
    "sources": ["official"]
  },
  "performance": {
    "source": "artificial-analysis",
    "methodology": "v3",
    "output_tps": 50.74,
    "first_token_seconds": 138.3,
    "first_answer_token_seconds": 138.3,
    "median_e2e_seconds": 316.5
  }
}
```

</details>

See [`docs/PUBLIC-DATA.md`](./docs/PUBLIC-DATA.md) for complete schema documentation and GitHub Actions automation details.

---

### 2. For New API Operators (Upstream Pricing Sync)

If you run New API and only want to sync clean first-party official ratios without deploying the PriceMap console, open **Fetch Upstream Pricing → Select Price Source** in New API Admin:

- **Option A (Recommended — select `custom` endpoint)** and paste any full URL below (you may also substitute the origin with `https://yardbirds0.github.io/new-api-pricemap` or `https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`):

| Preset | Full Sync URL | Description |
| :--- | :--- | :--- |
| **v1 Expressions (Recommended)** | `https://price.498756.xyz/api/newapi/ratio_config-v1-base.json` | All first-party models (including legacy), with off-peak & holiday `billing_expr` rules |
| **v1 Active Models Only** | `https://price.498756.xyz/api/newapi/ratio_config-v1-active.json` | Currently active first-party official models only |
| **Hybrid Mode** | `https://price.498756.xyz/api/newapi/ratio_config-hybrid.json` | Numeric ratios for flat models + `billing_expr` for time-of-use models |
| **Classic Numeric Ratios** | `https://price.498756.xyz/api/newapi/ratio_config-ratio.json` | Classic `model_ratio` / `completion_ratio` / `cache_ratio` / `create_cache_ratio` |

- **Option B (Standard Endpoint)**: Enter Base URL `https://price.498756.xyz` and select `ratio_config` or `pricing`.

---

## About the Self-Hosted PriceMap Console

If you also want to manage **multi-channel model name normalization (`model_mapping`)**, **custom per-model multipliers and time-of-use rules**, **live price diff inspection with per-change rollback**, or **Agent-assisted pricing audits** against your own New API gateway, you can self-host the full PriceMap web console below.

## Core Features

1. **First-Party Pricing, Specs & Benchmark Collection**
   Includes **29 first-party model vendors** (OpenAI, Anthropic, Google Gemini, Meta Muse, DeepSeek, xAI, Amazon Nova, Alibaba Bailian / Qwen, Zhipu GLM, Moonshot Kimi, MiniMax, Volcengine Ark, Tencent Hunyuan, Baidu Qianfan, Mistral, Perplexity, Inception, Writer, Cohere, and more) covering **610+ canonical official models**. Supports per-vendor pricing URLs, release-notes URLs, and capability spec targets, retains timestamped fetch history and Markdown snapshots, preserves legacy models, cross-checks via OpenRouter, and syncs Artificial Analysis v3 benchmarks.

2. **Official Model Catalog & Sorting**
   Displays input, output, cache-read, and cache-write unit prices alongside release dates, context windows, and throughput, automatically expanding off-peak tiers when applicable. Defaults to sorting by vendor priority first and release date descending (newest models first within each vendor), with ascending/descending sorting by name, release date, or any price field.

3. **Channel Model Mapping & Outbound Aggregation**
   Syncs channels and configured models from New API and probes upstream `/v1/models` endpoints to discover newly added models. Strips aggregator prefixes and date suffixes to recommend canonical official IDs by name similarity, updates channel `model_mapping` rules, and aggregates all serving channels per outbound model.

4. **Ratio Conversion, Time-of-Use Billing & Rollback**
   Converts official prices to New API ratios under the `$2 / 1M tokens = 1.0` baseline across input (`ModelRatio`), output (`CompletionRatio`), cache read (`CacheRatio`), and cache write (`CreateCacheRatio`). Converts CNY-denominated models using live USD/CNY exchange rates, supports per-model price multipliers (e.g. `1.0x`, `0.8x`, `1.2x`) and multi-window / holiday-aware time-of-use rules (compiled to `billing_setting.billing_expr`), backs up remote values before every writeback, and supports one-click per-change rollback.

5. **Agent Workspace & Request Records**
   Reuses your New API inference key (`sk-...`) to run catalog lookups, mapping audits, and pricing previews with any model connected to your gateway. Remote modifications always generate a diff preview card requiring explicit confirmation before execution. The **Request Records** view logs channel, reasoning effort, latency, TTFT, TPS, input/output tokens, and cache hit rate for each call.

---

## Feature Details & UI Preview

### 1. Ratio Conversion, Time-of-Use Billing & Rollback

- **Ratio & FX Calculation**: Computes input, output, cache-read, and cache-write ratios with live or manual USD/CNY exchange rates and per-model multipliers.
- **Time-of-Use Expression Compiler**: Configure multiple time windows (timezone, start/end time, holiday exclusions, and tier rates) and compile them directly into New API `billing_setting.billing_expr` expressions.
- **Price Diffs & Per-Change Rollback**: Highlights higher, lower, and newly added price fields against current live gateway settings, verifies remote state after writeback, and restores prior snapshots from the writeback history drawer when needed.

<table>
  <thead>
    <tr>
      <th align="center">Outbound Model Price Diffs, CNY FX Conversion & Time-of-Use Billing</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/02-price-writeback.png" alt="Ratio Writeback & Time-of-Use Billing" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">Writeback History & Per-Change Rollback</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/03-writeback-history.png" alt="Writeback History & Rollback" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 2. Channel Model Mapping & Outbound Routing

- **Similarity-Based Recommendations**: Matches non-standard channel model IDs (such as `Pro/zai-org/GLM-4.6`, `MiniMaxAI/MiniMax-M2.7`, or `claude-sonnet-4-5-20250929`) against canonical official models with similarity scores and official unit prices.
- **Decoupled Outbound & Upstream IDs**: Updates channel `model_mapping` to expose unified canonical IDs externally while preserving each channel's upstream forwarding model name for load balancing.
- **Outbound Coverage Summary**: Groups all active upstream channels under each canonical outbound model to inspect multi-channel redundancy and single-channel dependencies.

<table>
  <thead>
    <tr>
      <th align="center">Upstream Model Similarity Recommendations & Mapping</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/04-model-mapping.png" alt="Site Models & Mapping" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">Canonical Outbound Models & Multi-Channel Routing Summary</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/05-mapping-results.png" alt="Mapping Results Summary" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 3. Agent Workspace & Request Records

- **Gateway Model Reuse**: Connects through your gateway's inference key to inspect the local official catalog, synced channels, mapping coverage, and live gateway pricing.
- **Preview Before Writeback**: Channel updates, mapping changes, and pricing updates are staged as preview cards showing before/after values prior to applying.
- **Request Logs**: Logs total duration, TTFT, TPS, token breakdown, and cache hit ratio for each agent request.

<table>
  <thead>
    <tr>
      <th align="center">Agent Pricing Audit, Diff Preview & Confirmed Writeback</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/01-agent-workbench.png" alt="PriceMap Agent Workspace" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">Request Records (Duration / TTFT / Token Breakdown / Cache Hit Rate)</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/11-records.png" alt="Request Records" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 4. Official Price Sources & Model Catalog

- **Pricing, Release Dates & Specs Targets**: Configure pricing document URLs, release-notes URLs, and official spec targets per vendor to sync unit prices, release dates, and capabilities together, with rendered Markdown, raw source view, and fetch history in the detail drawer.
- **Filtering & Multi-Field Sorting**: Filter by source, vendor, currency, or active/legacy status; sort by vendor priority + release date (default), model name, release date, or input/output/cache-read/cache-write price.

<table>
  <thead>
    <tr>
      <th align="center" width="50%">First-Party Official Price Sources</th>
      <th align="center" width="50%">Markdown Pricing Snapshot & Fetch History</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/06-official-sources.png" alt="Official Price Sources" width="100%" />
      </td>
      <td align="center">
        <img src="docs/images/readme/07-source-markdown-doc.png" alt="Official Pricing Markdown & History" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">Official Model Catalog</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/08-official-models.png" alt="Official Model Catalog" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

---

## Deployment

Production deployments run as a single pure-Go binary (`CGO_ENABLED=0`) serving the static frontend and local SQLite database with `GOMEMLIMIT=256MiB` by default and no resident Node process (a short-lived tool worker is spawned on demand only during interactive Agent sessions).

> [!NOTE]
> **Admin Account Initialization**
> - **Server / Docker**: Set `PRICEMAP_ADMIN_USER` and `PRICEMAP_ADMIN_PASS`. If `PRICEMAP_ADMIN_PASS` is left empty, a random 16-character initial password is generated on first boot and printed to the startup logs (e.g. `docker logs new-api-pricemap`).
> - **Local Desktop (`127.0.0.1`)**: Create the admin username and password directly in the browser on first visit.

### 1. Docker Compose (Recommended for Servers)

```bash
git clone https://github.com/yardbirds0/new-api-pricemap.git
cd new-api-pricemap
cp .env.example .env
```

Edit `.env` to configure the port and admin credentials:

```dotenv
PRICEMAP_PORT=8787
PRICEMAP_ADMIN_USER=admin
PRICEMAP_ADMIN_PASS=replace_with_strong_password
TZ=Asia/Shanghai
```

Start the container:

```bash
docker compose up -d --build
```

### 2. Docker CLI

```bash
docker run -d \
  --name new-api-pricemap \
  --restart unless-stopped \
  -p 8787:8787 \
  -e TZ=Asia/Shanghai \
  -e GOMEMLIMIT=256MiB \
  -e PRICEMAP_ADMIN_USER=admin \
  -e PRICEMAP_ADMIN_PASS='replace_with_strong_password' \
  -v pricemap_data:/app/var \
  --memory=384m \
  ghcr.io/yardbirds0/new-api-pricemap:latest
```

### 3. Linux / macOS Prebuilt Archive (with `systemd`)

GitHub Releases provide prebuilt archives for `linux_amd64`, `linux_arm64`, `darwin_amd64`, `darwin_arm64`, `windows_amd64`, and `windows_arm64` bundling the compiled frontend and built-in official catalog:

```bash
curl -fsSL https://raw.githubusercontent.com/yardbirds0/new-api-pricemap/main/deploy/install.sh | \
  sudo PRICEMAP_ADMIN_USER="admin" \
       PRICEMAP_ADMIN_PASS="replace_with_strong_password" \
       bash -s -- --systemd
```

### 4. Windows Local Run

```powershell
# Option A: Download and install the prebuilt GitHub Release archive
.\deploy\install.ps1

# Option B: Build from source and run in single-process mode (http://127.0.0.1:8787)
node start.mjs --prod
```

### 5. Build from Source & Development

Requirements: Go `1.26+` and Node.js `20+`.

```bash
npm --prefix web ci
npm --prefix agent ci

# Start dev servers (Frontend on 5173 + Backend on 8787)
node start.mjs

# Run test suites
go test ./...
npm --prefix web test
```

### Environment Variables & CLI Flags

| Environment Variable | CLI Flag | Default | Description |
| :--- | :--- | :--- | :--- |
| `PRICEMAP_LISTEN` | `-listen` | `127.0.0.1:8787` | HTTP listen address (`0.0.0.0:8787` in Docker and `systemd`) |
| `PRICEMAP_DATA_DIR` | `-data` | `var` | Directory storing SQLite `manager.db` and `vault.key` |
| `PRICEMAP_WEB_DIR` | `-web` | `web/dist` | Built frontend static assets directory |
| `PRICEMAP_WEB_AUTH` | `-auth` | `true` | Enable web admin authentication |
| `PRICEMAP_ADMIN_USER` | `-admin-user` | `admin` | Web admin username |
| `PRICEMAP_ADMIN_PASS` | `-admin-pass` | *(empty)* | Web admin password; auto-generates a random initial password on server first boot if unset |
| `PRICEMAP_ALLOW_WEB_SETUP` | `-allow-web-setup` | `auto` | Allow initial admin creation from browser (`auto` / `true` / `false`) |
| `GOMEMLIMIT` | — | `256MiB` | Go runtime soft memory limit |
| `MANAGER_API_TOKEN` | — | *(empty)* | Optional `Bearer` token for external scripts calling local management APIs |
| `HTTPS_PROXY` / `HTTP_PROXY` | — | *(empty)* | Optional HTTP/HTTPS proxy for fetching vendor documentation |

---

## Workflow

```mermaid
flowchart LR
  S1["1. Sign In & Connect<br/>Configure URL & tokens"] --> S2["2. Sync Channels<br/>Pull channels & probe upstream"]
  S2 --> S3["3. Review Official Prices<br/>Refresh vendor docs on demand"]
  S3 --> S4["4. Map Channel Models<br/>Normalize to canonical IDs"]
  S4 --> S5["5. Write Back Ratios<br/>Verify diffs & time-of-use rules"]
  S5 --> S6["6. Ongoing Maintenance<br/>Agent checks & change rollback"]
```

### 1. Sign In & Connect to New API

After signing in, click **Site Settings** in the top-right header:

- **Server URL**: Root URL of your New API instance (e.g. `https://api-gateway.example.com` or `http://192.168.1.10:3000`).
- **Admin User ID & System Access Token**: Generated under **Personal Settings → Security Settings** in New API, used to read channels and write ratios.
- **Site Inference Key (Optional)**: Used by the Agent workspace to call `/v1` models. Once the admin token is saved, you can click **Auto-create PriceMap Inference Key** to provision and bind one automatically.

<table>
  <thead>
    <tr>
      <th align="center" width="50%">Admin Sign-In</th>
      <th align="center" width="50%">Site Connection Modal</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/12-auth-login.png" alt="Admin Sign-In" width="100%" />
      </td>
      <td align="center">
        <img src="docs/images/readme/10-site-settings-modal.png" alt="Site Settings Modal" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 2. Sync Channels & Probe Upstream Models

Open **Gateway → Site & Channels** and click **Sync Channels & Models** to pull all channels and configured model lists. To discover models newly added by an upstream provider, click **Probe Upstream** on the corresponding channel row to query `/v1/models` and append selected models.

<table>
  <thead>
    <tr>
      <th align="center">Site & Channels</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/09-site-channels.png" alt="Site & Channels" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 3. Refresh Official Price Sources on Demand

Open **Pricing & Sources → Official Sources**. The built-in catalog works out of the box for mapping and ratio calculation; when a vendor releases new models or updates pricing, click **Fetch Prices** on a single vendor (or **Sync All Prices**) to pull the latest pricing doc, release dates, and official specs while archiving snapshots.

### 4. Normalize Channel Model Mappings

Open **Gateway → Site Models & Mapping**, filter unmapped entries, and pick the recommended canonical official model (or click **Auto-Fill Unmapped** to apply high-similarity matches in bulk). Save to update channel `model_mapping` rules, then verify outbound coverage under **Mapping Results**.

### 5. Verify Diffs & Write Back Ratios

Open **Gateway → Ratio Writeback** to review target unit prices, live exchange rates, and time-of-use windows. Click **Confirm Writeback** on individual rows or **Write Back All Changes** in the top bar. To revert any previous update, open **History & Rollback** and restore the corresponding change record.
