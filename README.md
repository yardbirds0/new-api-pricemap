# PriceMap 公开数据与自动同步使用文档

PriceMap 通过 GitHub Actions 每天定时（UTC 19:23 / 北京时间 03:23，支持手动触发）从各原厂官方文档与公开接口拉取最新模型、价格、汇率、法定节假日、官方模型规格与能力（辅以 OpenRouter 免 Key 补齐，已去除区域 +10% 溢价）以及可选的 Artificial Analysis v3 实测性能，并同步发布到两个路径完全一致的分发渠道：

- **主站（Cloudflare Pages 全球加速，推荐）**：`https://price.498756.xyz`
- **备用镜像 1（GitHub Pages）**：`https://yardbirds0.github.io/new-api-pricemap`
- **备用镜像 2（独立 `data` 分支 Raw / jsDelivr CDN）**：
  - `https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`
  - `https://raw.githubusercontent.com/yardbirds0/new-api-pricemap/data`

两套公开接口相互独立：
1. **通用开放数据接口（`/api/v1/*`、`PRICING.md`）**：面向任意项目、脚本、计费系统、AI Agent，**不含任何 New API 专用字段**。
2. **New API 上游同步接口（`/api/newapi/*`、`/api/ratio_config`、`/api/pricing`）**：专为 New API 后台「获取上游价格」设计。

---

## 一、给其他项目 / 脚本 / AI Agent 使用（通用开放数据，不含 New API 字段）

### 可用文件清单

| 路径 | 用途 | 说明 |
| --- | --- | --- |
| `/api/v1/meta.json` | 索引与增量校验 | 构建时间、汇率、厂商分片清单、每个文件的 `sha256` 与字节数、同步状态 |
| `/api/v1/models.json` | 全量官方模型 | 全部原厂模型（含 LLM + ASR + TTS 及 `legacy: true` 历史归档型号），含定价、分时、规格与性能 |
| `/api/v1/models-active.json` | 仅在售官方模型 | 排除已下架历史旧模型（含 LLM + ASR + TTS），适合全量系统直接消费 |
| `/api/v1/llm.json` / `/api/v1/llm-active.json` | 纯大模型 LLM 专用 | 仅包含非语音大模型（已排除 `asr` / `tts`），无需消费方再按模态过滤 |
| `/api/v1/asr.json` / `/api/v1/asr-active.json` | 语音识别 ASR 专用 | `asr-active.json` 仅含在售官方 ASR；`asr.json` 包含全量官方 ASR（`models`）与严格隔离的第三方渠道 ASR（`channels`），含 `speech_performance` |
| `/api/v1/tts.json` / `/api/v1/tts-active.json` | 语音合成 TTS 专用 | `tts-active.json` 仅含在售官方 TTS；`tts.json` 包含全量官方 TTS（`models`）与严格隔离的第三方渠道 TTS（`channels`），含 `speech_performance` |
| `/api/v1/vendors/{vendor}.json` | 按原厂分片 | 例如 `openai.json`、`anthropic.json`、`elevenlabs.json`、`deepgram.json`、`assemblyai.json` |
| `/api/v1/channels.json` | 渠道与集合商参考价 | OpenRouter、SiliconFlow、Together 等第三方渠道报价（`basis: "channel"`），与官方价严格分离 |
| `/api/v1/calendars.json` | 公开节假日日历 | 例如 `cn-public-holidays`，配合 `schedule.exclude_holidays` 使用 |
| `/api/v1/pricing.csv` | CSV 价格与规格表 | 含 LLM 与 ASR/TTS 价格、规格及语音实测列，可直接用 Excel / Pandas / SQL 导入 |
| `/PRICING.md` | Markdown 速查文档 | 适合直接阅读或喂给 LLM / RAG / Agent |

### 数据约定
- **金额一律为十进制字符串**（如 `"0.75"`、`"3.75"`），避免浮点数精度误差：
  - 文本 / 多模态大模型及按 Token 计费的语音模型：`pricing.unit` 为 `"per_1m_tokens"`（每百万 tokens）；
  - 语音识别（ASR）与语音合成（TTS）模型带有顶层字段 `"model_type": "asr"` 或 `"tts"`，并按原厂真实计量口径保留 `pricing.unit`（`per_second`、`per_minute`、`per_hour`、`per_1k_chars`、`per_10k_chars`、`per_1m_chars`、`per_1k_utf8_bytes`、`per_1m_utf8_bytes` 或 `per_1m_tokens`），同时提供精确有理数折算的 `per_hour` / `per_1m_chars` / `per_1m_utf8_bytes` 便于跨厂比价；
  - **TTS / ASR 模型仅收录于通用开放数据（`/api/v1/*`、`PRICING.md`），不同步导出到 New API 倍率接口（`/api/newapi/*`、`/api/pricing`）**。
- **原币种 + USD 双口径**：原厂按人民币计价时，顶层保留 `currency: "CNY"` 原始报价，同时在 `pricing.usd` 提供按当日汇率折算的 USD 价，方便跨厂比价。
- **未知字段直接省略，绝不填 `0` 或 `false`**。
- **官方价与渠道价分离**：`models.json` 仅含 `basis: "official"`，`channels.json` 仅含 `basis: "channel"`。
- **规格合并顺序**：`official` > `service:*` > `openrouter` > `reference:*`，并在 `specs.sources` 标明来源。
- **LLM 实测性能（`performance`）**：
  - 主源：配置 `ARTIFICIAL_ANALYSIS_API_KEY` 时同步 Artificial Analysis Methodology v3.0 指标（`source: "artificial-analysis"`）；
  - 免 Key 节点级实测：每日自动同步 Artificial Analysis Providers 榜（`source: "artificial-analysis-providers"`），按具体 Host 独立记录第三方渠道（DeepInfra、Together、Fireworks、SiliconFlow、Groq、Nebius、Novita、SambaNova 等）与原厂节点的实测吞吐与首字延迟；
  - 可选兜底：配置免费 `OPENROUTER_API_KEY` Secret 时，自动对缺少 AA 实测的模型拉取 OpenRouter 30 分钟实时路由遥测（`source: "openrouter"`，含 `output_tps`、`first_token_seconds`、`latency_p90_seconds`、`uptime_30m`）。不同来源始终显式标注 `source`，互不混算。

### 单条模型 JSON 示例（`/api/v1/models-active.json`）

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
    "observed_at": "2026-11-30T20:00:00Z"
  },
  "specs": {
    "context_window": 1050000,
    "max_output_tokens": 128000,
    "input_modalities": ["text", "image"],
    "output_modalities": ["text"],
    "reasoning": true,
    "function_calling": true,
    "structured_outputs": true,
    "sources": ["official", "openrouter"]
  },
  "performance": {
    "source": "artificial-analysis",
    "methodology": "v3",
    "output_tps": 50.74,
    "first_token_seconds": 36.07,
    "first_answer_token_seconds": 36.07
  },
  "speech_performance": {
    "source": "artificial-analysis",
    "sources": ["artificial-analysis", "coval"],
    "latency_source": "artificial-analysis",
    "ttfa_ms": 153.9,
    "ttfa_p90_ms": 177.7,
    "chars_per_second": 169.4,
    "elo": 1204.8
  }
}
```

> 说明：`speech_performance` 仅出现在 TTS / ASR 模型上，免 Key 自动同步自五类权威公开榜：**Artificial Analysis 语音榜**（TTS TTFA / `chars_per_second` / Speech Arena `elo`；ASR 离线 `wer_percent` / `speed_factor`；ASR 流式 `ttfp_ms` / `final_latency_ms` / `streaming_wer_percent`）、**Coval 真实网络探针**（`coval`）、**Cekura 语音 Agent 基准**（`cekura`，含 GPT-4o mini TTS / Transcribe、Fish Audio Stream 等）、**Hugging Face Open ASR Leaderboard**（`hf_open_asr`，开源权重标准化多数据集平均 WER）、**Hugging Face TTS Arena V2**（`tts_arena_v2`，社区盲测 Elo）。所有来源均通过 `sources`、`latency_source`、`wer_source`、`elo_source` 严格标注分立，且第三方渠道仅继承模型固有质量指标（WER / Elo），绝不把原厂延迟套用到第三方渠道。

### 快速接入示例

#### curl（先查 SHA256 再按需拉取）
```bash
# 1. 仅拉取 2KB 索引查看最新构建时间与文件哈希
curl -s https://price.498756.xyz/api/v1/meta.json

# 2. 按模态拉取：纯 LLM / 语音识别 ASR / 语音合成 TTS
curl -s https://price.498756.xyz/api/v1/llm-active.json
curl -s https://price.498756.xyz/api/v1/asr-active.json
curl -s https://price.498756.xyz/api/v1/tts-active.json

# 3. 仅拉取单厂商分片（如 OpenAI / ElevenLabs）
curl -s https://price.498756.xyz/api/v1/vendors/openai.json
curl -s https://price.498756.xyz/api/v1/vendors/elevenlabs.json
```

#### Python（使用 `Decimal` 精确计费）
```python
from decimal import Decimal
import urllib.request, json

url = "https://price.498756.xyz/api/v1/models-active.json"
data = json.loads(urllib.request.urlopen(url, timeout=15).read().decode("utf-8"))
by_id = {m["id"]: m for m in data["models"]}

m = by_id["gpt-6.1-sol"]
input_usd = Decimal(m["pricing"]["usd"]["input"])
output_usd = Decimal(m["pricing"]["usd"]["output"])
print(m["id"], input_usd, output_usd, m.get("specs", {}).get("context_window"))
```

#### Node.js / TypeScript
```ts
const base = "https://price.498756.xyz";
const meta = await fetch(`${base}/api/v1/meta.json`).then((r) => r.json());
const { models } = await fetch(`${base}/api/v1/models-active.json`).then((r) => r.json());
console.log(meta.generated_at, models.length);
```

---

## 二、给 New API 站长同步上游价格

在 New API 管理后台打开 **「获取上游价格 → 选择价格来源」**：

- **方式 A（推荐，同步端点选 `custom`）**：直接填入以下任一地址：
  - 全量原厂 v1 计费表达式（含峰谷分时与节假日规则）：
    `https://price.498756.xyz/api/newapi/ratio_config-v1-base.json`
  - 仅在售原厂 v1 表达式：
    `https://price.498756.xyz/api/newapi/ratio_config-v1-active.json`
  - 混合模式（常规模型数字倍率 + 分时表达式）：
    `https://price.498756.xyz/api/newapi/ratio_config-hybrid.json`
  - 经典数字倍率模式：
    `https://price.498756.xyz/api/newapi/ratio_config-ratio.json`
  - 备用镜像可将域名替换为 `https://yardbirds0.github.io/new-api-pricemap` 或 `https://cdn.jsdelivr.net/gh/yardbirds0/new-api-pricemap@data`。
- **方式 B（标准端点）**：左侧 API 地址填 `https://price.498756.xyz`，同步端点选 `ratio_config` 或 `pricing`。

---

## 三、维护者自动同步与 Secret 配置

工作流定义在 [`.github/workflows/publish-pricemap-pages.yml`](../.github/workflows/publish-pricemap-pages.yml)：
- **定时触发**：每日 UTC 19:23（北京时间 03:23，错峰避开整点队列拥堵）自动实时拉取公开源并发布。
- **手动触发**：在 GitHub Actions 页面点击 **Run workflow**，可勾选是否实时刷新源（默认开启）。
- **可选 Secret**：
  - `ARTIFICIAL_ANALYSIS_API_KEY`：配置后每日自动同步 Artificial Analysis v3 全球 LLM 性能（未配置时仍会自动同步免 Key 的 AA Providers 节点榜与全部语音榜）；
  - `OPENROUTER_API_KEY`（免费账号即可生成，0 费用）：配置后对缺失 AA 数据的 LLM 自动兜底拉取 OpenRouter 30 分钟实时 TTFT / TPS 遥测；未配置时自动跳过。
  - 构建结束前会执行凭据扫描门禁（`ValidateGitHubPagesOutput`），确保所有密钥绝不进入任何公开文件。
- **数据分支**：构建产物除部署到 GitHub Pages 外，还会自动提交到独立的 `data` 分支，不污染 `main` 分支的代码提交历史。
