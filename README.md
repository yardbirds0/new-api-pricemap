<div align="center">

<img src="web/public/favicon.svg" width="84" height="84" alt="PriceMap Logo" />

# PriceMap (`new-api-pricemap`)

**每日自动更新的 AI 模型公开价格 / 规格 / 性能数据源，以及 New API 命名映射与倍率写回管理面板**

每日自动从 29 家原厂官方文档同步模型定价、能力规格、实时汇率、节假日分时规则与 Artificial Analysis v3 实测性能，<br/>直接提供开箱即用的开放数据接口（JSON / CSV / Markdown）与 New API 上游价格源；也支持自部署面板完成渠道映射、差价核对与倍率写回。

<p>
  <strong>简体中文</strong> · <a href="./README.en.md">English</a>
</p>

<p>
  <a href="https://price.498756.xyz/"><img src="https://img.shields.io/badge/在线公开价格站-price.498756.xyz-F38020?style=flat-square&logo=cloudflarepages&logoColor=white" alt="PriceMap Live Site" /></a>
  <a href="https://yardbirds0.github.io/new-api-pricemap/"><img src="https://img.shields.io/badge/备用镜像-GitHub_Pages-0369A1?style=flat-square&logo=githubpages&logoColor=white" alt="GitHub Pages Mirror" /></a>
  <a href="https://github.com/yardbirds0/new-api-pricemap/tree/data"><img src="https://img.shields.io/badge/数据分支-data_(CDN_直连)-10B981?style=flat-square&logo=jsdelivr&logoColor=white" alt="Data Branch CDN" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/React-19-087EA4?style=flat-square&logo=react&logoColor=white" alt="React 19" />
  <img src="https://img.shields.io/badge/SQLite-Pure_Go_(Zero_CGO)-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Pure Go" />
  <img src="https://img.shields.io/badge/New_API-Compatible-0284C7?style=flat-square" alt="New API Compatible" />
  <img src="https://img.shields.io/badge/Docker-amd64_%7C_arm64-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker Multi-Arch" />
</p>

<p>
  <a href="#在线公开价格与规格源免部署每日自动更新">公开数据源（免部署）</a> ·
  <a href="#一给其他项目--脚本--ai-agent-直接使用不含-new-api-字段">非 New API 通用接入</a> ·
  <a href="#二给-new-api-站长同步上游价格">New API 上游同步</a> ·
  <a href="#核心功能">关于本项目</a> ·
  <a href="#功能说明与界面展示">界面展示</a> ·
  <a href="#部署方式">部署方式</a> ·
  <a href="#使用流程">使用流程</a>
</p>

</div>

---

## 在线公开价格与规格源（免部署，每日自动更新）

如果你只需要一份**实时准确、免部署、开箱即用**的 AI 模型价格、规格能力与实测性能数据源，可以直接使用本项目托管并每日自动同步的静态站点与 CDN 数据分支，**无需安装或部署任何服务**。

- **主站与推荐接口地址（Cloudflare Pages 全球边缘加速，推荐）**：https://price.498756.xyz/
- **备用镜像 1（GitHub Pages）**：https://yardbirds0.github.io/new-api-pricemap/
- **备用镜像 2（jsDelivr CDN，`data` 分支）**：`https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`
- **备用镜像 3（GitHub Raw，`data` 分支）**：`https://raw.githubusercontent.com/yardbirds0/new-api-pricemap/data`

> [!TIP]
> **每日自动同步机制**：GitHub Actions 每天 **UTC 19:23（北京时间 03:23）** 自动拉取 **29 家原厂官方价格页**、**24 个官方免鉴权规格文档**、**OpenRouter 免 Key 通用规格**（已自动消除区域 +10% 溢价）、**实时 USD/CNY 汇率**、**中国法定节假日日历**及 **Artificial Analysis v3 实测吞吐与延迟**，校验无误后同时发布到 [`data`](https://github.com/yardbirds0/new-api-pricemap/tree/data) 分支（自动触发 Cloudflare Pages `price.498756.xyz` 秒级更新）与 GitHub Pages。所有镜像地址下的文件路径完全一致。

本站提供**两套完全隔离的公开接口**：
1. **通用开放数据接口（`/api/v1/*`、`PRICING.md`）**：面向任意应用、脚本、计费系统、比价站与 AI Agent，**不含任何 New API 专用字段**。
2. **New API 专用同步接口（`/api/newapi/*`、`/api/ratio_config`、`/api/pricing`）**：专为 New API 后台「获取上游价格」设计。

---

### 一、给其他项目 / 脚本 / AI Agent 直接使用（不含 New API 字段）

#### 1. 可用文件清单

将下方路径拼接到 `https://price.498756.xyz`（或任一备用镜像地址）即可直接访问：

| 路径 | 用途 | 内容说明 |
| :--- | :--- | :--- |
| `/api/v1/meta.json` | 索引与增量校验 | 最新构建时间、当日实时汇率、厂商分片清单、每个文件的 `sha256` 与字节数、同步状态报告 |
| `/api/v1/models-active.json` | 仅在售官方模型（推荐） | 排除已下架历史旧模型（410+ 在售原厂模型），适合线上系统与比价程序直接消费 |
| `/api/v1/models.json` | 全量官方模型 | 全部 29 家原厂 610+ 官方模型（含 `legacy: true` 历史归档型号），含定价、分时、规格与性能 |
| `/api/v1/vendors/{vendor}.json` | 按原厂分片 | 按需拉取单个厂商（如 `openai.json`、`anthropic.json`、`google-gemini.json`、`deepseek.json`） |
| `/api/v1/channels.json` | 第三方渠道参考价 | OpenRouter、SiliconFlow 等 870+ 条渠道报价（`basis: "channel"`），含规格与性能，与官方价严格分离 |
| `/api/v1/calendars.json` | 公开节假日日历 | 如 `cn-public-holidays`（法定节假日与调休补班日），配合分时价格的 `schedule.exclude_holidays` 使用 |
| `/api/v1/pricing.csv` | CSV 价格与规格表 | 适合直接导入 Excel、Pandas、DuckDB 或数据库 |
| `/PRICING.md` | Markdown 速查文档 | 适合人类直接查阅，或直接喂给 LLM / RAG / AI Agent 作为上下文 |

#### 2. 核心数据约定

- **金额一律采用十进制字符串**（如 `"0.75"`、`"3.75"`），单位固定为 `per_1m_tokens`（每百万 tokens），避免浮点数精度误差。
- **原币种 + USD 双口径**：人民币计价的原厂模型（如 DeepSeek、通义千问、智谱 GLM、豆包等）在顶层保留 `currency: "CNY"` 原始报价，同时在 `pricing.usd` 中提供按当日实时汇率折算的 USD 价，方便跨厂统一比价。
- **未知字段直接省略，绝不填 `0` 或 `false`**；未收录的规格或性能字段直接缺失，避免误判为免费或不支持。
- **官方价与渠道价严格分离**：`models.json` / `models-active.json` 仅包含 `basis: "official"` 原厂官方模型，第三方渠道与集合商报价统一放在 `channels.json`（`basis: "channel"`）。
- **规格合并与来源可追溯**：模型能力（`specs`）按 `official > service:* > openrouter > reference:*` 优先级合并，并在 `specs.sources` 标明实际来源；字段覆盖 `context_window`、`max_output_tokens`、`input_modalities`、`reasoning`、`reasoning_effort`、`function_calling`、`structured_outputs`、`prompt_caching`、`knowledge_cutoff` 等。
- **实测性能（`performance`）**：自动拉取 Artificial Analysis Methodology v3.0 基准，提供 `output_tps`（输出速度）、`first_token_seconds`（首字延迟）、`median_e2e_seconds`（端到端中位耗时）。

#### 3. 快速调用示例

**先查 `meta.json` 校验变更，再按需拉取（curl）：**

```bash
# 1. 拉取约 2KB 的索引文件，检查 generated_at 与目标文件 sha256
curl -s https://price.498756.xyz/api/v1/meta.json

# 2. 按需拉取单个厂商（例如 OpenAI）
curl -s https://price.498756.xyz/api/v1/vendors/openai.json
```

**Python（推荐使用 `Decimal` 精确计费）：**

```python
from decimal import Decimal
import json, urllib.request

url = "https://price.498756.xyz/api/v1/models-active.json"
data = json.loads(urllib.request.urlopen(url, timeout=15).read().decode("utf-8"))
by_id = {m["id"]: m for m in data["models"]}

m = by_id["gpt-6.1-sol"]
input_usd = Decimal(m["pricing"]["usd"]["input"])    # 每百万输入 tokens 美元价
output_usd = Decimal(m["pricing"]["usd"]["output"])  # 每百万输出 tokens 美元价
ctx = m.get("specs", {}).get("context_window")       # 上下文窗口（未知时为 None）
tps = m.get("performance", {}).get("output_tps")     # AA v3 实测输出速度（tok/s）
print(m["id"], input_usd, output_usd, ctx, tps)
```

**Node.js / TypeScript：**

```ts
const base = "https://price.498756.xyz";
const meta = await fetch(`${base}/api/v1/meta.json`).then((r) => r.json());
const { models } = await fetch(`${base}/api/v1/models-active.json`).then((r) => r.json());
console.log(`更新时间: ${meta.generated_at}, 在售模型数: ${models.length}, 汇率: ${meta.exchange_rate.rate}`);
```

<details>
<summary>点击展开单条模型 JSON 结构示例（<code>/api/v1/models-active.json</code>）</summary>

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

更完整的字段说明与维护者自动化说明见 [`docs/PUBLIC-DATA.md`](./docs/PUBLIC-DATA.md)。

---

### 二、给 New API 站长同步上游价格

如果你是 New API 站长，无需部署管理面板，直接在 New API 管理后台打开 **「获取上游价格 → 选择价格来源」** 即可一键同步纯原厂官方倍率表：

- **方式 A（推荐，同步端点选 `custom`）**：直接粘贴下表中的任意完整 URL（也可按需将域名替换为备用镜像 `https://yardbirds0.github.io/new-api-pricemap` 或 `https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`）：

| 预设类型 | 完整同步 URL | 适用场景 |
| :--- | :--- | :--- |
| **全量原厂 v1 表达式（推荐）** | `https://price.498756.xyz/api/newapi/ratio_config-v1-base.json` | 全部原厂模型（含历史旧模型），支持峰谷分时与节假日 `billing_expr` 计费表达式 |
| **仅在售原厂 v1 表达式** | `https://price.498756.xyz/api/newapi/ratio_config-v1-active.json` | 仅包含官网现行在售原厂模型 |
| **混合兼容模式** | `https://price.498756.xyz/api/newapi/ratio_config-hybrid.json` | 常规模型使用数字倍率，分时优惠模型使用 `billing_expr` 表达式 |
| **经典数字倍率** | `https://price.498756.xyz/api/newapi/ratio_config-ratio.json` | 经典 `model_ratio` / `completion_ratio` / `cache_ratio` / `create_cache_ratio` 纯数字倍率 |

- **方式 B（标准端点）**：左侧 API 地址填 `https://price.498756.xyz`，右侧同步端点选择 `ratio_config` 或 `pricing`。

---

## 关于 PriceMap 管理面板（进阶自部署）

如果你不仅需要公开价格数据，还希望在自己的 New API 站点上完成 **多渠道非标模型命名归并（`model_mapping`）**、**按模型自定义价格系数与多时段分时计费**、**写回前差价对比与按单回退**，或者使用 **内置智能体巡检价格与维护私有价格源**，可以自托管部署完整的 PriceMap Web 管理面板。

## 核心功能

1. **官方价格、规格与性能采集留档**
   内置 OpenAI、Anthropic、Google Gemini、Meta Muse、DeepSeek、xAI、Amazon Nova、阿里百炼、智谱 GLM、Moonshot Kimi、MiniMax、火山方舟、腾讯混元、百度千帆、Mistral、Perplexity、Inception、Writer、Cohere 等 **29 家原厂**价格源与 **610+ 官方标准模型**。每个厂商支持分别配置价格 URL、发布日期 URL 与官方规格入口，按时间留存抓取历史与 Markdown 原文快照，保留已下架历史旧模型，并支持接入 OpenRouter 免 Key 交叉核验与 Artificial Analysis v3 实测性能。

2. **官方模型检索、能力对照与排序**
   按行展示模型的输入、输出、缓存读取、缓存写入单价、发布时间、上下文窗口与实测吞吐，含分时优惠的模型自动展开峰谷时段价格。列表默认按厂商优先级与发布时间倒序排列（最新发布的模型置顶），支持按模型名称、发布时间或任意价格项升/降序排列。

3. **渠道模型映射与出站归并**
   拉取 New API 站点渠道与已配置模型，支持探测渠道上游 `/v1/models` 发现新增模型；自动识别渠道前缀与日期后缀，按名称相似度推荐对应的官方标准模型 ID，更新渠道 `model_mapping` 并按标准出站模型汇总承载渠道。

4. **倍率换算、分时计费与历史回退**
   按 `$2 / 1M tokens = 1 倍率` 基准换算输入（`ModelRatio`）、输出（`CompletionRatio`）、缓存读（`CacheRatio`）、缓存写（`CreateCacheRatio`）倍率；人民币计价模型自动按实时汇率折算为美元单价，支持按模型设置价格系数（如 `1.0x`、`0.8x`、`1.2x`）与多时段/节假日计费规则（自动编译 `billing_setting.billing_expr`）。每次写回前自动备份远端原值，支持在历史记录中按单回退。

5. **智能体辅助与调用记录**
   直接使用当前 New API 站点的推理 Key（`sk-...`）调用已接入模型，执行官方目录查询、映射检查与改价预览；涉及远端变更的操作均先生成预览单，确认后才执行写回。「请求记录」页按时间记录每次模型调用的渠道、推理档位、耗时、首字延迟（TTFT）、TPS、输入/输出 Token 与缓存命中率。

---

## 功能说明与界面展示

### 1. 倍率换算、分时计费与写回回退

- **倍率与汇率折算**：统一计算输入、输出、缓存读、缓存写四项倍率参数；人民币定价模型支持实时拉取或手动指定美元汇率折算，并可按模型单独调整价格系数。
- **分时计费表达式编译**：可为模型添加多个计费时段（时区、起止时间、节假日排除与对应单价），自动生成并写回 New API 的 `billing_setting.billing_expr` 表达式。
- **差价对比与按单回退**：写回前逐项标出高于现价、低于现价与新增设价字段，写回后自动回读核验；如需撤销，可在「写回历史记录与回退」中按变更单恢复原配置。

<table>
  <thead>
    <tr>
      <th align="center">出站模型单价对比、人民币汇率折算与分时计费配置</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/02-price-writeback.png" alt="倍率写回与分时计费" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">写回历史记录与按单回退</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/03-writeback-history.png" alt="写回历史记录与回退" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 2. 渠道模型映射与出站汇总

- **相似度推荐标准模型**：针对 `Pro/zai-org/GLM-4.6`、`MiniMaxAI/MiniMax-M2.7`、`claude-sonnet-4-5-20250929` 等非标渠道模型名，自动计算与官方标准模型的匹配度并展示官方单价供点选归并。
- **出站名与上游转发名解耦**：通过写入渠道 `model_mapping` 对外暴露统一标准模型 ID，保留各渠道真实上游模型名，不影响多渠道负载均衡。
- **出站路由汇总**：在「映射结果」页按标准出站模型聚合全部承载渠道，检查多渠道覆盖与单点渠道情况。

<table>
  <thead>
    <tr>
      <th align="center">渠道上游模型相似度推荐与映射配置</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/04-model-mapping.png" alt="站点模型与映射" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">站点标准出站模型与多渠道转发汇总</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/05-mapping-results.png" alt="映射结果汇总" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 3. 智能体工作台与调用记录

- **复用站点接入模型**：通过站点推理 Key 调用任意可用模型读取本地官方目录、渠道列表、映射状态与线上现价。
- **先预览后确认下发**：涉及渠道模型增删、映射修改或价格写回时，生成变更预览卡片核对修改前后数值，确认后执行写入。
- **调用记录明细**：「请求记录」页记录每次智能体请求的耗时、首字延迟、TPS、Token 用量与缓存命中率。

<table>
  <thead>
    <tr>
      <th align="center">智能体价格核查、差价预览与确认写回</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/01-agent-workbench.png" alt="PriceMap 智能体工作台" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">调用记录（耗时 / 首字延迟 / Token 明细 / 缓存命中率）</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/11-records.png" alt="调用记录" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 4. 官方价格源与官方模型列表

- **价格、发布日期与规格多入口获取**：支持为各原厂配置价格文档 URL、发布说明 URL 与官方规格入口，同步拉取单价、发布时间与能力规格，并在抽屉中切换查看渲染视图、Markdown 原文及历史获取记录。
- **筛选与排序**：支持按价格源、厂商、币种、在售/历史状态筛选；默认按厂商优先级与发布时间倒序展示，也可按模型名称、发布时间或输入、输出、缓存读、缓存写单价升/降序排列。

<table>
  <thead>
    <tr>
      <th align="center" width="50%">原厂官方价格源管理</th>
      <th align="center" width="50%">官方定价 Markdown 渲染与获取历史记录</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/06-official-sources.png" alt="官方价格源" width="100%" />
      </td>
      <td align="center">
        <img src="docs/images/readme/07-source-markdown-doc.png" alt="官方定价原文与获取历史记录" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

<table>
  <thead>
    <tr>
      <th align="center">官方模型列表</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/08-official-models.png" alt="官方模型列表" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

---

## 部署方式

生产环境采用纯 Go 单二进制（`CGO_ENABLED=0`）内嵌前端静态产物与本地 SQLite 数据库，无常驻 Node 进程，默认配置 `GOMEMLIMIT=256MiB`（仅在使用智能体对话时按需拉起短期工具进程）。

> [!NOTE]
> **管理员账号配置**
> - **服务器 / Docker 部署**：通过环境变量 `PRICEMAP_ADMIN_USER` 与 `PRICEMAP_ADMIN_PASS` 设置管理员账号和密码；若未填写密码，首次启动会自动生成 16 位随机初始密码并输出到启动日志（如 `docker logs new-api-pricemap`）。
> - **本地桌面启动（`127.0.0.1`）**：首次在浏览器打开页面时直接设置管理员账号与密码。

### 1. Docker Compose（服务器推荐）

```bash
git clone https://github.com/yardbirds0/new-api-pricemap.git
cd new-api-pricemap
cp .env.example .env
```

编辑 `.env` 设置端口与管理员凭据：

```dotenv
PRICEMAP_PORT=8787
PRICEMAP_ADMIN_USER=admin
PRICEMAP_ADMIN_PASS=请替换为强密码
TZ=Asia/Shanghai
```

启动容器：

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
  -e PRICEMAP_ADMIN_PASS='请替换为强密码' \
  -v pricemap_data:/app/var \
  --memory=384m \
  ghcr.io/yardbirds0/new-api-pricemap:latest
```

### 3. Linux / macOS 预编译包安装（支持 `systemd`）

GitHub Release 提供 `linux_amd64`、`linux_arm64`、`darwin_amd64`、`darwin_arm64`、`windows_amd64`、`windows_arm64` 预编译包，内含前端静态文件与内置价格目录：

```bash
curl -fsSL https://raw.githubusercontent.com/yardbirds0/new-api-pricemap/main/deploy/install.sh | \
  sudo PRICEMAP_ADMIN_USER="admin" \
       PRICEMAP_ADMIN_PASS="请替换为强密码" \
       bash -s -- --systemd
```

### 4. Windows 本地运行

```powershell
# 方式 A：下载预编译 Release 包安装
.\deploy\install.ps1

# 方式 B：在源码目录构建并以单进程模式运行（监听 http://127.0.0.1:8787）
node start.mjs --prod
```

### 5. 源码构建与开发调试

环境要求：Go `1.26+`、Node.js `20+`。

```bash
npm --prefix web ci
npm --prefix agent ci

# 启动开发模式（前端 5173 + 后端 8787）
node start.mjs

# 运行测试
go test ./...
npm --prefix web test
```

### 启动参数与环境变量

| 环境变量 | 命令行标志 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `PRICEMAP_LISTEN` | `-listen` | `127.0.0.1:8787` | HTTP 监听地址（Docker 与 `systemd` 默认为 `0.0.0.0:8787`） |
| `PRICEMAP_DATA_DIR` | `-data` | `var` | 本地 SQLite 数据库 `manager.db` 与密钥文件 `vault.key` 存储目录 |
| `PRICEMAP_WEB_DIR` | `-web` | `web/dist` | 前端静态资源目录 |
| `PRICEMAP_WEB_AUTH` | `-auth` | `true` | 是否启用网页管理员登录验证 |
| `PRICEMAP_ADMIN_USER` | `-admin-user` | `admin` | 管理员用户名 |
| `PRICEMAP_ADMIN_PASS` | `-admin-pass` | 空 | 管理员密码；未设置时服务器模式首次启动自动生成随机初始密码 |
| `PRICEMAP_ALLOW_WEB_SETUP` | `-allow-web-setup` | `auto` | 是否允许首次通过网页创建管理员账号（`auto` / `true` / `false`） |
| `GOMEMLIMIT` | — | `256MiB` | Go 运行时软内存上限 |
| `MANAGER_API_TOKEN` | — | 空 | 可选：外部脚本调用本地管理接口的 `Bearer` 令牌 |
| `HTTPS_PROXY` / `HTTP_PROXY` | — | 空 | 可选：拉取海外厂商官方文档时使用的网络代理 |

---

## 使用流程

```mermaid
flowchart LR
  S1["1. 登录并配置站点<br/>填写地址与访问令牌"] --> S2["2. 同步站点渠道<br/>拉取渠道与探测上游"]
  S2 --> S3["3. 核查官方价格<br/>按需拉取原厂最新定价"]
  S3 --> S4["4. 映射渠道模型<br/>归并为官方标准 ID"]
  S4 --> S5["5. 写回站点倍率<br/>核对差价与分时规则"]
  S5 --> S6["6. 日常维护<br/>智能体核查与历史回退"]
```

### 1. 登录并连接 New API 后台

登录管理界面后，点击右上角 **「站点设置」** 填写连接信息：

- **服务器地址**：New API 站点根地址（如 `https://api-gateway.example.com` 或 `http://192.168.1.10:3000`）。
- **管理员 User ID 与系统访问令牌**：在 New API 后台「个人设置 → 安全设置」生成系统访问令牌，用于同步渠道列表与写回倍率配置。
- **站点推理 Key（选填）**：供「智能体」调用 `/v1` 接口使用。保存管理员令牌后，可直接点击 **「自动创建 PriceMap 推理 Key」** 自动生成并绑定。

<table>
  <thead>
    <tr>
      <th align="center" width="50%">管理员登录页面</th>
      <th align="center" width="50%">站点连接设置弹窗</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/12-auth-login.png" alt="管理员登录页" width="100%" />
      </td>
      <td align="center">
        <img src="docs/images/readme/10-site-settings-modal.png" alt="站点设置弹窗" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 2. 同步渠道与探测上游模型

进入 **「网关接入 → 站点与渠道」**，点击 **「同步渠道与模型」** 拉取全部渠道与已配置模型。若上游新增模型尚未写入渠道配置，可点击对应渠道右侧的 **「探测上游」** 查询上游 `/v1/models` 并勾选追加。

<table>
  <thead>
    <tr>
      <th align="center">站点与渠道管理</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <img src="docs/images/readme/09-site-channels.png" alt="站点与渠道" width="100%" />
      </td>
    </tr>
  </tbody>
</table>

### 3. 按需刷新官方价格源

进入 **「定价与来源 → 官方价格源」**。内置价格清单可直接用于映射与算价；当原厂发布新模型或调价时，点击对应厂商的 **「获取价格」**（或顶部 **「全量同步价格」**）即可同时拉取价格文档、发布日期与官方规格并留存历史版本。

### 4. 归并渠道模型映射

进入 **「网关接入 → 站点模型与映射」**，筛选「未设置映射」项，在右侧输入框中选择推荐的官方标准模型（或点击顶部 **「智能填充未映射」** 批量填入高相似度候选），确认后保存写回，并在 **「映射结果」** 页复核出站模型覆盖关系。

### 5. 核对差价并写回倍率

进入 **「网关接入 → 倍率写回」**，核对出站模型目标单价、实时汇率与分时时段设置，点击单行 **「确认写回」** 或右上角 **「确认写回变动」** 批量同步至 New API。如需撤销修改，打开右上角 **「历史记录与回退」** 选择对应变更单回退。
