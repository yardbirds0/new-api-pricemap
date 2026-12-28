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
- **实测性能**：当仓库配置了 Secret `ARTIFICIAL_ANALYSIS_API_KEY` 时，自动写入 Artificial Analysis Methodology v3.0 指标（`output_tps`、`first_token_seconds`、`first_answer_token_seconds`、`median_e2e_seconds`）。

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

> 说明：`speech_performance` 仅出现在 TTS / ASR 模型上，自动同步自 **Artificial Analysis 语音榜**（TTS 首字音频延迟 TTFA / 生成速度 `chars_per_second` / Speech Arena `elo`；ASR 离线 `wer_percent` / `speed_factor`；ASR 流式 `ttfp_ms` / `final_latency_ms` / `streaming_wer_percent`）与 **Coval 真实网络语音延迟榜**（免 Key 持续探针实测，独立保留在 `coval` 子对象并标明 `latency_source`，不混算）。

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
- **可选 Secret**：在仓库 `Settings → Secrets and variables → Actions` 配置 `ARTIFICIAL_ANALYSIS_API_KEY` 后，每日构建会自动同步 Artificial Analysis v3 性能数据；未配置时自动跳过。构建结束前会执行凭据扫描门禁，确保密钥绝不进入任何公开文件。
- **数据分支**：构建产物除部署到 GitHub Pages 外，还会自动提交到独立的 `data` 分支，不污染 `main` 分支的代码提交历史。
