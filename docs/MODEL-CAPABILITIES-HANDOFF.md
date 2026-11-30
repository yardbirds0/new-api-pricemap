# PriceMap 模型规格与性能｜前端交接

## 厂商采集配置

所有路径以 `/api/v1` 开头。每个来源可以配置多条采集入口，每条入口有自己的用途、URL、刷新按钮和最新结果。同一用途可以有多条入口，例如官方规格总表、官方 Models API 和功能支持矩阵。

| 操作 | 请求 | 返回或行为 |
| --- | --- | --- |
| 读取入口 | `GET /sources/{id}/targets` | `{source_id, version, enabled, items}` |
| 新增、编辑、移除入口 | `PUT /sources/{id}` | 先读取来源，再提交完整的 `source.data` 和 `If-Match: version` |
| 刷新单条 | `POST /sources/{id}/targets/{target_id}/refresh` | 返回 Job Resource，读 `id` 以跟踪任务 |
| 保存入口的 API Key | `POST /sources/{id}/targets/{target_id}/credential` | 提交 `{"api_key":"…"}`，成功返回 `{"credential_configured":true}` |
| 刷新整个来源 | `POST /sources/{id}/refresh` | 沿用现有任务接口，处理已启用且可请求的入口 |
| 读取任务或证据 | `GET /jobs/{id}`、`GET /jobs/{id}/events` | 查询任务状态和结果，或通过现有 SSE 观察进度 |

一条可编辑的 `source.data.targets` 配置示例。

```json
{
  "id": "model-specs",
  "label": "官方规格",
  "role": "capabilities",
  "enabled": true,
  "url": "https://vendor.example/models.json",
  "parser": {
    "type": "json",
    "items_path": "models",
    "id_field": "id",
    "fields": {
      "context_window": "limits.context",
      "max_output_tokens": "limits.output",
      "function_calling": "features.tools",
      "reasoning_effort": "features.reasoning_efforts"
    }
  }
}
```

- `role` 支持 `pricing`（价格）、`release_dates`（发布日期）、`capabilities`（模型规格与能力）、`performance`（性能）。`id` 在厂商内唯一且稳定。`url` 为空字符串时显示「未配置」，禁用刷新。历史配置可能省略 `enabled`，此时入口默认启用。
- `GET /sources/{id}/targets` 的 `latest`、`credential_configured`、`legacy` 是服务端派生字段。保存时用原始 `source.data.targets` 为基础修改。编辑预置来源时保留 `parser`、`profile`、`conditions` 等高级设置。请求未带 `targets` 时，旧客户端的更新会保留现有入口。显式传 `[]` 清除显式入口。
- `legacy: true` 的行来自现有 `source.data.pricing.urls`、`source.data.release_dates.urls` 或内置厂商规则。它们也有单条刷新按钮。编辑时更新原字段，或者通过 `targets` 显式配置该用途的全部入口。只要有一条该用途的显式配置，就会由它们接管该用途的旧入口。
- 有鉴权的规格或性能配置附带 `auth: {"type":"bearer"}`、`x-api-key` 或 `x-goog-api-key`。凭据单独提交，配置、列表和任务结果中均只读取状态。URL 不能带 Key。更改 URL 或鉴权类型后重新保存 Key。凭据未配置时提示用户保存 Key，整厂刷新会跳过这些入口。
- `409` 时重新读取来源再编辑。单条刷新 POST 只启动任务。任务运行时按 `source_id + target_id` 管理该行的运行状态，终态后重新读取入口和目录。

## 刷新结果

`GET /jobs/{id}` 通过 `data.status` 返回 `queued`、`running`、`completed`、`failed`、`cancelled` 等任务状态。一次抓取的业务结果位于 `data.result`，也会保存在对应入口的 `latest`。取消的任务以任务状态为准。

| `latest.status` | 前端可显示 |
| --- | --- |
| `normalized` | 已同步。模型入口可显示 `records_matched`、`models_updated` |
| `fetched_requires_extraction` | 已获取网页，未识别可入库的新数据 |
| `partial_failure` | 部分成功，展开 `errors` 查看失败详情 |
| `failed` | 刷新失败，展开 `errors` 查看原因 |
| `latest` 缺失 | 尚未刷新 |

刷新单条入口会更新识别到的字段，保留旧值和其余入口的数据。换 URL 或解析规则后新配置独立记录刷新状态。响应中 `evidence` 是此次抓取的来源列表，单条规格或性能采集事件 `source.fetched` 和 `source.fetch.failed` 含 `target_id`。

## 模型详情

用 `GET /models/{id}` 或分页 `GET /models` 读取原始模型的 `data.capability_profiles`，也可从 `GET /catalog/groups` 的 `items[].model.data.capability_profiles` 读取聚合后的规格。模型作者读 `publisher_id`，该组数据的提供方读 `provider_id`。

```json
{
  "official": {
    "scope": "official",
    "provider_id": "anthropic",
    "conditions": {},
    "fields": {
      "context_window": {
        "value": 1000000,
        "origin": "official",
        "url": "https://platform.claude.com/docs/en/about-claude/models/overview",
        "checked_at": "2026-11-19T00:00:00Z"
      }
    }
  }
}
```

| 展示项 | 字段 |
| --- | --- |
| Token 限额 | `context_window`、`max_input_tokens`、`max_output_tokens`、`max_reasoning_tokens`、`max_batch_output_tokens` |
| 模态和文件 | `input_modalities`、`output_modalities`、`image_input`、`audio_input`、`pdf_input`、`file_uploads`、`document_formats`、`image_formats`、`image_limits`、`pdf_limits` |
| 推理 | `reasoning`、`reasoning_parameter`、`reasoning_effort`、`reasoning_default`、`reasoning_can_disable`、`reasoning_disable_efforts`、`reasoning_budget_tokens` |
| 工具和输出 | `function_calling`、`tool_choice`、`parallel_tool_calls`、`built_in_tools`、`web_search`、`file_search`、`structured_outputs`、`json_mode`、`streaming` |
| API 与生命周期 | `endpoints`、`batch`、`prompt_caching`、`cache_retention`、`fine_tuning`、`lifecycle`、`knowledge_cutoff`。发布日期仍用模型 `data.released_at` |
| 性能 | `output_tps`、`first_answer_token_seconds`、`official_output_tps_up_to`、`output_tps_multiplier_up_to`、图片生成耗时等 |

每个字段独立保存 `value`、`origin`、出处 `url` 和 `checked_at`，实时入库还可能有 `evidence_id`。`value` 支持数值、布尔、字符串、数组和对象，表格型来源也可能保留原文。字段缺失代表未知，显式 `false` 才代表不支持。思考档位按来源实际参数和值展示，保留厂商拼写、默认档和禁用档。可把已知常用字段展开为列，为附加字段提供通用详情展示。

`official` 是作者侧公开规格。诸如 `service:…` 的组描述具体服务的限制，`reference:…` 来自第三方目录，`performance:…` 代表一个独立的性能来源或模式。性能展示应同时带指标、来源与 `conditions` 中的端点、推理档位或测试口径。官方峰值、相对倍率和第三方实测速度分开显示。若在本地维护某个字段，保留它的出处并将该字段的 `origin` 设为 `local`，后续自动刷新会保留此项。

## 采集规则和初始数据

- `data/source-recipes.json` 是厂商的本地初始配置。尽量用官方总表、结构化列表 API 或官方索引。新增模型沿用同一张表或出现在索引时即可入库。索引读取真实详情链接，或从官方列表取 ID 后代入确有公开规则的详情地址。第三方别名需精确对应厂商的模型 ID。
- 规格规则支持 `json`、`table`、`document`、`index`、`id_list`。字段映射分别指 JSON 路径、列名或带捕获组的正则。`evidence` 只保存网页快照。价格沿用原厂商解析器，额外的结构化价格入口可配置 `json_models`。任意排版的页面需对应解析规则。规则示例以 `data/source-recipes.json` 中实际配置为准。
- `data/model-capabilities.json` 包含已核实的初始数据，启动时补齐缺失字段。没有稳定自动入口时可以让采集 URL 为空，同时保留已经核实的字段及其出处。发布前端时可直接依赖上述 API。
- 2026-11-19 初始数据覆盖 29 个原厂来源、440 个模型 ID 与 3,974 项字段记录。新增配置共有 23 条公开 URL、13 条需凭据的 URL 和 50 个空入口。现有价格、发布日期入口照常加载。
- 公开入口已通过实际 HTTP 刷新入库。鉴权流程通过模拟 HTTPS 验证，带真实厂商 Key 的返回仍需联调。没有可核实出处的规格、档位或速度字段保持缺失。手工补录数据的 `checked_at` 可按日期展示。
