<div align="center">

<img src="web/public/favicon.svg" width="84" height="84" alt="PriceMap Logo" />

# PriceMap (`new-api-pricemap`)

**Model ID Mapping, Official Pricing Sync, and Billing Ratio Writeback Console for New API**

Fetches per-model pricing and release dates directly from 29 first-party vendor docs with Markdown snapshots,<br/>maps upstream channel model names to canonical official IDs, computes FX conversions, New API billing ratios, and time-of-use expressions, and writes verified diffs back to New API.

<p>
  <a href="./README.md">简体中文</a> · <strong>English</strong>
</p>

<p>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/React-19-087EA4?style=flat-square&logo=react&logoColor=white" alt="React 19" />
  <img src="https://img.shields.io/badge/SQLite-Pure_Go_(Zero_CGO)-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Pure Go" />
  <img src="https://img.shields.io/badge/New_API-Compatible-0284C7?style=flat-square" alt="New API Compatible" />
  <img src="https://img.shields.io/badge/Docker-amd64_%7C_arm64-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Multi-Arch" />
  <img src="https://img.shields.io/badge/GOMEMLIMIT-256MiB-10B981?style=flat-square" alt="GOMEMLIMIT 256MiB" />
</p>

<p>
  <a href="#core-features">Core Features</a> ·
  <a href="#feature-details--ui-preview">UI Preview</a> ·
  <a href="#deployment">Deployment</a> ·
  <a href="#workflow">Workflow</a> ·
  <a href="#new-api-upstream-price-source">Upstream Price Source</a>
</p>

</div>

---

## Core Features

1. **First-Party Pricing Collection & Source Snapshots**
   Includes **29 first-party model vendors** (OpenAI, Anthropic, Google Gemini, Meta Muse, DeepSeek, xAI, Amazon Nova, Alibaba Bailian / Qwen, Zhipu GLM, Moonshot Kimi, MiniMax, Volcengine Ark, Tencent Hunyuan, Baidu Qianfan, Mistral, Perplexity, Inception, Writer, Cohere, and more) covering **590+ canonical official models**. Each vendor supports separate pricing URL and release-notes URL configurations, retains timestamped fetch history and Markdown snapshots, preserves legacy/retired official models, and isolates aggregator quotes as reference-only data.

2. **Official Model Catalog & Sorting**
   Displays input, output, cache-read, and cache-write unit prices alongside model release dates, automatically expanding off-peak tiers when applicable. Defaults to sorting by vendor priority first and release date descending (newest models first within each vendor), with ascending/descending sorting by model name, release date, or any price field.

3. **Channel Model Mapping & Outbound Aggregation**
   Syncs channels and configured models from New API and probes upstream `/v1/models` endpoints to discover newly added models. Strips aggregator prefixes and date suffixes to recommend canonical official IDs by name similarity, updates channel `model_mapping` rules, and aggregates all serving channels per outbound model.

4. **Ratio Conversion, Time-of-Use Billing & Rollback**
   Converts official prices to New API ratios under the `$2 / 1M tokens = 1.0` baseline across input (`ModelRatio`), output (`CompletionRatio`), cache read (`CacheRatio`), and cache write (`CreateCacheRatio`). Converts CNY-denominated models using live USD/CNY exchange rates, supports per-model price multipliers (e.g. `1.0x`, `0.8x`, `1.2x`) and multi-window time-of-use rules (compiled to `billing_setting.billing_expr`), backs up remote values before every writeback, and supports one-click per-change rollback.

5. **Agent Workspace & Request Records**
   Reuses your New API inference key (`sk-...`) to run catalog lookups, mapping audits, and pricing previews with any model connected to your gateway. Remote modifications always generate a diff preview card requiring explicit confirmation before execution. The **Request Records** view logs channel, reasoning effort, latency, TTFT, TPS, input/output tokens, and cache hit rate for each call.

---

## Feature Details & UI Preview

### 1. Ratio Conversion, Time-of-Use Billing & Rollback

- **Ratio & FX Calculation**: Computes input, output, cache-read, and cache-write ratios with live or manual USD/CNY exchange rates and per-model multipliers.
- **Time-of-Use Expression Compiler**: Configure multiple time windows (timezone, start/end time, and tier rates) and compile them directly into New API `billing_setting.billing_expr` expressions.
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

- **Dual URLs for Pricing & Release Dates**: Configure both a pricing document URL and a release-notes URL per vendor to sync unit prices and release dates together, with rendered Markdown, raw source view, and fetch history in the detail drawer.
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
| `MANAGER_API_TOKEN` | — | *(empty)* | Optional `Bearer` token for external scripts calling `/api/v1/*` |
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

Open **Pricing & Sources → Official Sources**. The built-in catalog works out of the box for mapping and ratio calculation; when a vendor releases new models or updates pricing, click **Fetch Prices** on a single vendor (or **Sync All Prices**) to pull the latest pricing doc and release dates while archiving snapshots.

### 4. Normalize Channel Model Mappings

Open **Gateway → Site Models & Mapping**, filter unmapped entries, and pick the recommended canonical official model (or click **Auto-Fill Unmapped** to apply high-similarity matches in bulk). Save to update channel `model_mapping` rules, then verify outbound coverage under **Mapping Results**.

### 5. Verify Diffs & Write Back Ratios

Open **Gateway → Ratio Writeback** to review target unit prices, live exchange rates, and time-of-use windows. Click **Confirm Writeback** on individual rows or **Write Back All Changes** in the top bar. To revert any previous update, open **History & Rollback** and restore the corresponding change record.

---

## New API Upstream Price Source

If you only need a clean first-party official pricing feed directly inside New API without deploying the PriceMap console, you can point New API to the static upstream endpoints hosted by this repository (updated daily via GitHub Actions):

- **Upstream Base URL**: `https://yardbirds0.github.io/new-api-pricemap`

In New API Admin (**Fetch Upstream Pricing → Select Price Source**), choose any of the following endpoints:

| Sync Mode | Endpoint / Full URL | Description |
| :--- | :--- | :--- |
| **Standard `ratio_config`** | Base URL: `https://yardbirds0.github.io/new-api-pricemap`, Endpoint: `ratio_config` | Standard ratio configuration endpoint (`/api/ratio_config`) |
| **Standard `pricing`** | Base URL: `https://yardbirds0.github.io/new-api-pricemap`, Endpoint: `pricing` | Standard model pricing list endpoint (`/api/pricing`) |
| **Custom `custom` (v1 Recommended)** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-v1-base.json` | First-party input/output/cache ratios and time-of-use `billing_expr` (includes legacy models) |
| **Custom `custom` (Active Only)** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-v1-active.json` | Currently active first-party official models only |
| **Custom `custom` (Numeric Ratios)** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-ratio.json` | Classic numeric ratios (`model_ratio` / `completion_ratio` / `cache_ratio` / `create_cache_ratio`) |
