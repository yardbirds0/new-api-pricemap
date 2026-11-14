<div align="center">

<img src="web/public/favicon.svg" width="84" height="84" alt="PriceMap Logo" />

# PriceMap (`new-api-pricemap`)

**New API 模型命名映射、官方价格同步与倍率写回管理工具**

从 29 家原厂官方文档拉取模型单价与发布日期并留存原文快照，将各上游渠道的模型名称映射为官方标准 ID，<br/>完成汇率折算、倍率换算与分时计费表达式生成，核对差价后写回 New API 后台。

<p>
  <strong>简体中文</strong> · <a href="./README.en.md">English</a>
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
  <a href="#核心功能">核心功能</a> ·
  <a href="#功能说明与界面展示">界面展示</a> ·
  <a href="#部署方式">部署方式</a> ·
  <a href="#使用流程">使用流程</a> ·
  <a href="#new-api-上游价格源">上游价格源</a>
</p>

</div>

---

## 核心功能

1. **官方价格采集与原文留档**
   内置 OpenAI、Anthropic、Google Gemini、Meta Muse、DeepSeek、xAI、Amazon Nova、阿里百炼、智谱 GLM、Moonshot Kimi、MiniMax、火山方舟、腾讯混元、百度千帆、Mistral、Perplexity、Inception、Writer、Cohere 等 **29 家原厂**价格源与 **590+ 官方标准模型**定价。每个厂商支持分别配置价格获取 URL 与发布日期 URL，按时间留存获取记录与 Markdown 原文对照，同时保留官网已下架的历史旧版模型，并提供集合商报价供比价参考。

2. **官方模型检索与排序**
   按行展示模型的输入、输出、缓存读取、缓存写入单价与发布时间，含分时优惠的模型自动展开各时段价格。列表默认按官方价格源顺序与发布时间倒序排列（同厂商内最新发布的模型置顶），支持按模型名称、发布时间或任意价格项升/降序排列。

3. **渠道模型映射与出站归并**
   拉取 New API 站点渠道与已配置模型，支持探测渠道上游 `/v1/models` 发现新增模型；自动识别渠道前缀与日期后缀，按名称相似度推荐对应的官方标准模型 ID，更新渠道 `model_mapping` 并按标准出站模型汇总承载渠道。

4. **倍率换算、分时计费与历史回退**
   按 `$2 / 1M tokens = 1 倍率` 基准换算输入（`ModelRatio`）、输出（`CompletionRatio`）、缓存读（`CacheRatio`）、缓存写（`CreateCacheRatio`）倍率；人民币计价模型自动按实时汇率折算为美元单价，支持按模型设置价格系数（如 `1.0x`、`0.8x`、`1.2x`）与多时段计费规则（自动编译 `billing_setting.billing_expr`）。每次写回前自动备份远端原值，支持在历史记录中按单回退。

5. **智能体辅助与调用记录**
   直接使用当前 New API 站点的推理 Key（`sk-...`）调用已接入模型，执行官方目录查询、映射检查与改价预览；涉及远端变更的操作均先生成预览单，确认后才执行写回。「请求记录」页按时间记录每次模型调用的渠道、推理档位、耗时、首字延迟（TTFT）、TPS、输入/输出 Token 与缓存命中率。

---

## 功能说明与界面展示

### 1. 倍率换算、分时计费与写回回退

- **倍率与汇率折算**：统一计算输入、输出、缓存读、缓存写四项倍率参数；人民币定价模型支持实时拉取或手动指定美元汇率折算，并可按模型单独调整价格系数。
- **分时计费表达式编译**：可为模型添加多个计费时段（时区、起止时间与对应单价），自动生成并写回 New API 的 `billing_setting.billing_expr` 表达式。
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

- **价格与发布日期双路径获取**：支持为各原厂配置价格文档 URL 与发布说明 URL，同步拉取单价与模型发布时间，并在抽屉中切换查看渲染视图、Markdown 原文及历史获取记录。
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
| `MANAGER_API_TOKEN` | — | 空 | 可选：外部脚本调用 `/api/v1/*` 接口的 `Bearer` 令牌 |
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

进入 **「定价与来源 → 官方价格源」**。内置价格清单可直接用于映射与算价；当原厂发布新模型或调价时，点击对应厂商的 **「获取价格」**（或顶部 **「全量同步价格」**）即可同时拉取价格文档与发布日期并留存历史版本。

### 4. 归并渠道模型映射

进入 **「网关接入 → 站点模型与映射」**，筛选「未设置映射」项，在右侧输入框中选择推荐的官方标准模型（或点击顶部 **「智能填充未映射」** 批量填入高相似度候选），确认后保存写回，并在 **「映射结果」** 页复核出站模型覆盖关系。

### 5. 核对差价并写回倍率

进入 **「网关接入 → 倍率写回」**，核对出站模型目标单价、实时汇率与分时时段设置，点击单行 **「确认写回」** 或右上角 **「确认写回变动」** 批量同步至 New API。如需撤销修改，打开右上角 **「历史记录与回退」** 选择对应变更单回退。

---

## New API 上游价格源

如果不部署管理面板、仅需在 New API 后台直接同步一份纯原厂官方倍率表，可直接使用本项目托管并每日自动更新的静态上游价格源：

- **价格源根地址**：`https://yardbirds0.github.io/new-api-pricemap`

在 New API 管理后台 **「获取上游价格 → 选择价格来源」** 中可按需选用以下端点：

| 同步方式 | 端点路径 / 完整地址 | 说明 |
| :--- | :--- | :--- |
| **标准 `ratio_config`** | API 地址填 `https://yardbirds0.github.io/new-api-pricemap`，同步端点选 `ratio_config` | 标准倍率配置接口（对应 `/api/ratio_config`） |
| **标准 `pricing`** | API 地址填 `https://yardbirds0.github.io/new-api-pricemap`，同步端点选 `pricing` | 标准模型列表定价接口（对应 `/api/pricing`） |
| **自定义 `custom`（v1 推荐）** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-v1-base.json` | 原厂模型输入/输出/缓存计费与分时表达式（含历史旧版模型） |
| **自定义 `custom`（仅现行在售）** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-v1-active.json` | 仅包含官网现行在售原厂模型 |
| **自定义 `custom`（经典数字倍率）** | `https://yardbirds0.github.io/new-api-pricemap/api/newapi/ratio_config-ratio.json` | 标准数字倍率（`model_ratio` / `completion_ratio` / `cache_ratio` / `create_cache_ratio`） |
