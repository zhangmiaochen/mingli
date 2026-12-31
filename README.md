# 综合命理与占星平台

本仓库是综合命理与占星平台的 Monorepo。**R0 工程底座已完成**：Go 模块化单体、Vue 3 用户端与独立管理后台、Wails 3 桌面端、PostgreSQL/SQLite 迁移、Cookie 会话与 CSRF、RBAC、审计、后台任务、Web Docker 镜像、Docker Compose 和 GitFlow CI 基座。当前推进 **R1 基础数据与计算底座**：已实现加密人物档案、出生信息不可变版本、家庭共享、时区/DST/农历/节气基础历法，以及基础资料中心（导入预览/回滚/审核）、规则与算法验证中心、桌面本地档案与离线历法、数据包校验；并已交付**命名用字功能预览**（240 个 A 档初稿用字 + 1,131 姓氏候选，只读 API 与 `#/naming` 页面；数据均为 `draft`，待审核，不等同 R2 验收）与**每日黄历功能预览**（R1 历法支持 1900–2100 任意日期，2025–2026 另附 LunarData 参考数据；只读 API 与 `#/almanac` 页面；黄历字段未经审核，不等同 R2 验收），以及**八字基础排盘预览**（`bazi-preview-v1`：四柱、藏干、十神、纳音、十二长生、空亡、透干、合冲刑害破/三合/三会与五行分布；只读 API 与 `#/bazi` 页面，可切换 A/B/C 与民用/平太阳/真太阳；规则包未领域审核，不判断旺衰/格局/喜用，不等同 R2 验收）。**R1 尚未整体验收**：真实授权数据、R2 规则口径与 G1 决策门仍未关闭，详见[当前进展](docs/r1-progress.md)。

> R0 页面中的“工程验证”是 `value * 3 + 7` 技术样例，只用于验证输入快照、算法版本、规则版本与历史链路，不属于命理／占星业务，也不由 AI 计算。除已开放的命名用字、每日黄历与八字排盘预览外，姓名测评、八字命局分析、紫微、占星、合盘、运势等完整业务从后续阶段按计划实现；未开放入口明确置灰，不展示伪造结果。

## 目录

```text
cmd/api/                  Go API 入口
cmd/worker/               PostgreSQL 任务表 Worker 入口
internal/admin/           管理端只读总览
internal/api/             HTTP 路由、认证、错误契约
internal/data/            嵌入式 SQLite/PostgreSQL 迁移
internal/infrastructure/  配置、数据库、HTTP、日志、构建信息
internal/modules/         identity、audit、tasks、samplecalc、profiles、datacenter 模块
internal/rules/           代码算法清单、规则版本、发布审批与验证运行
internal/ai/              可选 AI 边界（R0 不调用模型）
pkg/core/                 calendar 历法底座与 R0 技术样例（纯 Go，不依赖 AI/数据库/UI）
apps/web/                 Vue 3 用户端
apps/admin/               独立 Vue 3 管理后台
apps/desktop/             Wails 3 桌面端（独立 Go module）
packages/contracts/       前后端共享 TypeScript 契约
deploy/                   后端 / Web / 管理端 Dockerfile 与 Nginx 配置
docs/adr/                 架构决策记录
```

## 本地开发

要求：

- Go `1.26.12`（`go.mod` 固定该补丁版；低版本工具链会自动下载）
- Node.js `24+`，pnpm `12.31.0`
- Wails 3 CLI `v3.2.0`（仅桌面端需要）
- Docker + Docker Compose v2（仅容器验证需要）

安装依赖：

```powershell
pnpm install --frozen-lockfile
go mod download
```

启动本机 SQLite API（PowerShell）：

```powershell
$env:APP_ENV = "development"
$env:DB_DRIVER = "sqlite"
$env:DATABASE_DSN = ".work/mingli.db"
$env:HTTP_ADDR = "127.0.0.1:8080"
$env:BCRYPT_COST = "12"
$env:DATA_ENCRYPTION_KEY = (go run ./cmd/keygen).Trim()
$env:BOOTSTRAP_ADMIN_EMAIL = "root@example.test"
$env:BOOTSTRAP_ADMIN_PASSWORD = "替换为你自己的强密码"
go run ./cmd/api
```

`BOOTSTRAP_ADMIN_EMAIL` 与 `BOOTSTRAP_ADMIN_PASSWORD` 必须成对设置；只有邮箱不存在时才会创建第一个超级管理员，重复启动不会静默提升已有账号或覆盖密码。密码至少 12 个字符，需同时包含字母和数字，且不能包含邮箱 `@` 前账号部分（满 4 个字符时）。仓库不提供可用的默认口令。

**登录失败限流**：同一登录入口（用户端/管理端）、同一归一化邮箱与来源 IP 在窗口内累计 10 次被拒绝的登录尝试（凭据错误、账号停用或无管理角色）后，后续尝试（包括正确口令）返回 `429 too_many_attempts`、`Retry-After` 响应头与 `retryAfterSeconds` 明细；同一 IP 跨账号累计 50 次失败同样限流。成功登录会清除该“入口+账号+IP”计数，IP 桶不被成功登录清除。窗口默认 15 分钟，可用 `LOGIN_MAX_FAILURES`、`LOGIN_MAX_IP_FAILURES`、`LOGIN_FAILURE_WINDOW` 调整（见 `.env.example`）。计数位于 API 进程内存：R1 单 API 实例部署有效、重启后清零；多副本部署需改用共享存储。被限流的请求在身份校验前直接拒绝，不写登录审计，仅记录含 request_id/IP/入口/Retry-After 的结构化告警日志。

人物档案中的展示资料、出生日期时间、地点、时区和坐标采用 AES-256-GCM 加密保存。生成独立密钥：

```powershell
go run ./cmd/keygen
```

把输出设置为 `DATA_ENCRYPTION_KEY` 并妥善保管；更换密钥会导致已有加密档案无法解密，R1 尚未实现密钥轮换。未设置时 R0 工程验证仍可运行，但人物档案接口返回 `503 profile_encryption_unavailable`；生产环境必须设置，且该密钥不得提交到仓库或写入镜像。Docker Compose 从 `.env` 读取同名变量。

再开一个终端启动 Worker：

```powershell
$env:APP_ENV = "development"
$env:DB_DRIVER = "sqlite"
$env:DATABASE_DSN = ".work/mingli.db"
$env:WORKER_ID = "worker-local"
$env:WORKER_POLL_INTERVAL = "500ms"
$env:TASK_LEASE_TIMEOUT = "60s"
go run ./cmd/worker
```

启动前端：

```powershell
pnpm --filter @mingli/web dev    # http://127.0.0.1:5173
pnpm --filter @mingli/admin dev  # http://127.0.0.1:5174
```

Vite 把 `/api` 代理至 `http://127.0.0.1:8080`。用户端和后台使用不同的 HttpOnly 会话 Cookie；会话令牌不进入 `localStorage`。在管理后台创建普通用户后，可用该账号登录用户端。

## Docker

复制 `.env.example` 为 `.env`，至少替换数据库密码、引导管理员密码与桌面端无关的部署参数。然后：

```powershell
docker compose up -d --build
```

入口：

- 用户端：`http://127.0.0.1:3000`（`web` 镜像，Nginx 静态资源 + `/api` 代理）
- 管理端：`http://127.0.0.1:3001`（`admin` 镜像，独立 Nginx）
- API：`http://127.0.0.1:8080`（健康检查 `/healthz`、`/readyz`）
- 数据库：仅 Compose 内部网络暴露给 api/worker，本机不映射宿主端口

`web`、`admin` 镜像仅由 Docker 运行，不要求宿主机 Node.js，也不运行 Vite 开发服务器。`worker` 复用后端镜像并覆盖入口为 `/app/worker`。`docker compose down -v` 会删除数据库卷，仅用于本地丢弃式环境。

生产使用前必须设置 `APP_ENV=production`、`COOKIE_SECURE=true` 并配置 TLS；当前 Compose 文件只是本地/测试基线。正式密钥、域名、证书、备份和监控方案仍按 OPEN-12 确定。CI 中独立运行 PostgreSQL + 全栈容器冒烟测试，并在同一作业内执行管理端与用户端真实浏览器 E2E；Windows 桌面作业在构建前对独立 Go module 执行 `gofmt`、`go vet ./...`（含 `windowtest` 标签编译检查）、`govulncheck` 与 `go test -count=1`，构建后以 `e2e` 构建标签启动真实 Go 桥接并无头 Edge 执行桌面 E2E。真实测试环境自动部署需在目标信息确定后接入。

## Wails 3 桌面端

桌面端采用 Wails `3.2.0` + Vue 3 + TypeScript，Go 服务使用本地 SQLite，数据库默认位于系统用户配置目录的 `mingli-platform/desktop.db`，可通过 `MINGLI_DESKTOP_DB` 覆盖以做测试。R1 版本 `0.2.0` 在保留 R0 诊断样例的基础上，新增加密本地档案、离线历法只读快照、本地数据包下载/校验与离线验证；SQLite schema 为 v2，可原地升级 R0 v1 库并保留诊断数据。

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
pnpm install --frozen-lockfile
Set-Location apps/desktop
go test ./...
wails3 build
```

产物位于 `apps/desktop/bin/`，目标文件名 `mingli-desktop.exe`，当前构建版本 `0.2.0`。桌面个人数据默认使用数据库同目录自动生成的 `desktop.key`（0600，优先被 `MINGLI_DESKTOP_ENCRYPTION_KEY` 覆盖）进行 AES-256-GCM 加密；不写入仓库或日志。桌面端不进入 Docker。当前仅以本机 Windows 构建作为验证基线，正式平台矩阵、签名和升级仍在 D-07 待确认。R1 不实现账号登录、云同步或 AI；真实窗口交互通过仅测试构建启用的 `windowtest` 标签 + WebView2 CDP 验证（63/63），默认发布构建不启用调试端口；详细验证见 [桌面端 R1 验证记录](apps/desktop/docs/R1-VERIFICATION.md)。

## 验证

```powershell
gofmt -l cmd internal pkg
go vet ./...
go test ./...
govulncheck ./...

pnpm audit --registry=https://registry.npmjs.org --prod --audit-level high
pnpm --filter @mingli/web typecheck
pnpm --filter @mingli/web test
pnpm --filter @mingli/web build
pnpm --filter @mingli/admin typecheck
pnpm --filter @mingli/admin test
pnpm --filter @mingli/admin build
pnpm --filter @mingli/desktop typecheck
pnpm --filter @mingli/desktop build

# 桌面端 Go 测试与 Wails 构建
Set-Location apps/desktop; go vet .; go test -count=1 ./...; wails3 build; Set-Location ../..
Set-Location apps/desktop; govulncheck ./...; Set-Location ../..

# 桌面端无头浏览器 E2E（需要已构建的 frontend/dist；脚本自启 Go 桥接并在结束后清理进程）
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\desktop-e2e.ps1

# 桌面真实 WebView2 窗口 E2E（windowtest 测试构建，会打开可见窗口；本地补充验证，不进入 CI）
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\desktop-window-e2e.ps1

# SQLite 快照与恢复校验（生产备份方案仍待 OPEN-12 确认）
go run ./cmd/dbbackup -source .work/mingli.db -target .work/mingli-backup.db

# 轻量 HTTP 延迟采样（仅工装，不替代已确认的 SLO）
go test -bench=BenchmarkCompute -benchmem ./pkg/core/samplecalc
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\perf-smoke.ps1 -BaseUrl http://127.0.0.1:8080 -Path /healthz -Count 30

# 多场景只读 HTTP 读取延迟基线与本轮实测（D-09 测量方法工装；不是 SLO/RPO/RTO）
# 需先启动 Docker Compose 栈；管理员凭据从环境变量读取，不写入仓库或输出
$env:MINGLI_PERF_BASE_URL='http://127.0.0.1:18081'; $env:MINGLI_PERF_EMAIL='<admin email>'; $env:MINGLI_PERF_PASSWORD='<admin password>'
python scripts/perf_baseline.py --label local-docker-postgres17 --count 50 --warmup 5 --json-out docs/r1-performance-baseline.json
Remove-Item Env:MINGLI_PERF_PASSWORD -ErrorAction SilentlyContinue

# 性能工装单测与核心计算 benchmark（Windows PowerShell 用 --% 原样传递 Go 参数）
python -m unittest discover -s scripts/tests -p "test_*.py"
go test --% -bench=. -benchmem -run=^$ ./pkg/core/calendar ./pkg/core/samplecalc
```

本轮本地读取延迟结果（11 个场景各 50 样本、0 错误）与核心计算 benchmark 见 [R1 性能基线（D-09 测量方法工装）](docs/r1-performance-baseline.md)；其中数值只是本机工程快照，D-09 的正式指标、RPO/RTO 与部署规格仍待签署。

需要 PostgreSQL 的集成测试由 `POSTGRES_TEST_DSN` 开启；CI 使用独立 `mingli_test` 数据库运行该测试，并验证 PostgreSQL 方言迁移、登录、审计和任务领取。资料中心另提供 `DATACENTER_POSTGRES_TEST_DSN` 集成测试（会清理所给测试库的 public schema，仅用于丢弃式测试库）。普通 `go test ./...` 在未设置这些变量时会跳过 PostgreSQL 用例。容器冒烟需要 Docker 守护进程，CI 在本机没有 Docker 时仍是有效门禁；全栈容器冒烟同时断言未知时间 v2、本人数据导出（附件头、范围与计数、隐私排除项、未认证 401）和审计四条件筛选后的行与总数，随后安装 Playwright Chromium 并依次运行管理端主流程、记录表单、双管理员审核三组及用户端一组真实浏览器 E2E。

管理端 R1 页面已通过 **Docker Compose + PostgreSQL 17 + Chromium** 的真实后端浏览器验收，脚本与证据见 [管理端 R1 验证记录](apps/admin/docs/r1-verification.md)；这些脚本已加入 CI 的 `compose-smoke` 作业；GitHub Actions 已于 2026-12-31 修复并全绿：run `52920516705`（`291ac26`）、命名 v0.2 `52923530291`（`f613fe6`）、命名用字 MVP `52929823389`（`d1d0434`）、每日黄历 MVP `52935223654`（`baf85ba`）与八字排盘预览 `52944585959`（`04b0dfc`）的 Go checks、Vue web/admin、Wails desktop、Image api/web/admin 与 `compose-smoke` 均 **8 个作业全部成功**，记录见 [R1 进展](docs/r1-progress.md) 第四十一/四十四/四十五/四十七/四十八/五十批。Windows 桌面作业先生成 Wails bindings 与桌面前端，在 `wails3 build` 后运行 [scripts/desktop-e2e.ps1](scripts/desktop-e2e.ps1)：以 `e2e` 构建标签启动真实 Go 桥接、隔离 SQLite 数据库并使用显式测试密钥，无头 Edge 执行 63 项检查，随后上传结果 JSON 与 `r1-*.png` 截图；默认 `go test ./...` 不含桥接测试。另有本地 [scripts/desktop-window-e2e.ps1](scripts/desktop-window-e2e.ps1)：以 `windowtest` 测试构建启动真实 Wails 窗口，经 WebView2 CDP 用同一套 63 项检查验证真实运行时、内嵌生产资源与 Go 绑定，结果与截图分别写入 `apps/desktop/docs/r1-real-window-e2e-results.json` 与 `apps/desktop/docs/screenshots/real-window/`；该脚本不进入 CI。

`cmd/dbbackup` 只面向 SQLite，使用 `VACUUM INTO` 创建新快照并执行 `PRAGMA integrity_check`；目标文件必须不存在，避免覆盖已有备份。正式环境的 PostgreSQL 备份、恢复周期、RPO/RTO 和演练记录需按 OPEN-12、D-09 确认。

## GitFlow

分支：`main`、`develop`、`feature/*`、`release/*`、`hotfix/*`。

- `feature/*` 从 `develop` 创建并合并回 `develop`；
- `release/*` 从 `develop` 创建，合并到 `main` 并回合并 `develop`；
- `hotfix/*` 从 `main` 创建，合并到 `main` 并回合并 `develop`；
- 前端、后端、桌面端、数据库迁移、Docker、CI 及文档变更统一纳入 GitFlow；
- `main` 与 `develop` 应启用分支保护，要求 PR 和 CI 通过后合并（托管平台分支保护需在远仓库启用）。

CI 在 `develop`、`main` 和版本 Tag 上推送通过扫描的 GHCR 镜像；feature/hotfix 分支构建和测试但不推送。镜像命名为 `ghcr.io/<owner>/mingli-platform-{api,web,admin}`，本地 Compose 默认使用 `mingli-local/{api,web,admin}`。

## 范围边界与后续事项

- 未实现注册、找回密码、MFA、用户禁用、账号注销/删除；这些属于后续认证与隐私闭环，实施前按 D-06、D-10 确认。本人数据导出已实现（`GET /api/v1/me/export`，见下）；管理员跨用户数据导出未实现。
- 未实现 AI、提示词、模型和报告；命理／占星业务计算目前只开放命名用字、每日黄历与八字排盘预览（均为功能预览，非 R2 正式验收）。旺衰/格局/用神等命局分析，以及姓名测评、紫微、占星、合盘、运势等完整业务未实现，R2 业务入口继续禁用；不得把后续能力当作已完成。
- 八字排盘预览按用户 2026-12-31 指示交付，使用明确命名的预览规则包 `bazi-preview-v1`（立春换年、十二节换月，默认子初换日 A + 民用时间，可切换 A/B/C 与民用/平太阳/真太阳）；只读、不写库、不读取人物档案、不保存历史，不判断旺衰/格局/喜用/调候/特殊格局，当前仅支持 1900–2100 精确出生时间。该预览不改变 OPEN-01/G1/R2 状态；[OPEN-01 规范](docs/r1-open01-bazi-rule-decision-spec.md)与[黄金样例空白模板](docs/r1-open01-bazi-golden-cases-template.csv)保留为正式化/领域审核输入，BZ/CAL/PD/GOV 全部待签，不得把预览视为已签规则或唯一标准；范围、市面默认口径参考与后续优化项见 [模块说明](internal/modules/bazi/README.md)。占星 OPEN-05 暂不并行推进。
- 任务队列当前只有一个受控 `system.echo` 验证处理器；不执行后台任意代码，不允许脚本上传。
- 桌面端已具备本地档案、离线历法和数据包，但未实现账号、云同步、多端冲突或删除传播；跨设备同步按 R5。
- 本地路径 `.work/`、`node_modules/`、`dist/`、Wails `bin/` 与 `.env` 不提交。

## R1 当前已实现

- `GET/POST /api/v1/profiles`、档案详情/编辑/删除；
- `/birth-infos` 只增不改的出生信息版本历史；每次保存出生版本时，在同一事务内固化加密历法结果快照、算法版本、规则键、规则版本与数据版本（`birth_infos.calendar_*`），之后读取历史版本不再重算；升级前旧行按兼容路径计算并仅计入影响总数、不伪称已记录版本；
- `/shares` 面向已有用户的只读/可编辑分享，只有所有者可分享、撤销、删除；
- `GET /api/v1/me/export` 与档案页“导出我的数据”：导出当前账号**拥有**的档案、全部出生版本及历法快照、已授予分享和本人工程记录，写审计 `user.data_exported`；响应为 `user-data-export-v1` 附件并禁止缓存；不含共享给本人的档案、密码哈希、会话、密钥或审计日志；文件为明文 JSON，需用户自行保管；
- `POST /api/v1/calendar/convert` 公历/农历/闰月/干支/节气预览；DST 缺口或回拨重叠、非法闰月与未知时间默认值会被拒绝或明确告警；
- 档案页面、新建/详情/编辑、历法预览、版本历史和分享界面（R1 前端）。
- **命名用字功能预览（MVP）**：`GET /api/v1/naming/lexicon`（需登录）与用户端 `#/naming` 页面；支持姓氏输入/候选、用字搜索（字/拼音/意象/释义）、性别倾向筛选、最多 2 字选择与实时全名/拼音/康熙笔画合计/释义/用法预览、随机选字、清空与加载/错误重试。当前只使用 240 个 A 档 draft 用字 + 1,131 姓氏候选；页面显著标注 AI 初稿/待领域审核/不判断吉凶；无数据库写入、无用户输入持久化；数据与后续优化项见 [模块说明](internal/modules/naming/README.md)。该模块是功能预览，**不等同 R2 业务验收**，不改变 G1/G2 状态。
- **每日黄历功能预览（MVP）**：`GET /api/v1/almanac/day?date=YYYY-MM-DD`（需登录；`Cache-Control: private, no-store`）与用户端 `#/almanac` 页面；R1 历法支持 1900–2100 任意日期（Asia/Shanghai 12:00 计算），2025–2026 另附 LunarData 参考字段（值神/建除、冲煞、节气、纳音、宜忌、吉神/凶神、吉时/凶时、吉方、彭祖百忌、月相、星宿、胎神、西座、幸运色/数字与日级参考）；范围外只显示 R1 历法并明确说明原因。数据只读、不写库、不导入 R1 数据中心；页面显著标注参考数据/未经领域审核/不作择日建议，并提示 R1 月柱为日期级口径、不能直接用作 R2 八字月柱；数据来源、转换与后续优化项见 [模块说明](internal/modules/almanac/README.md)。该模块是功能预览，**不等同 R2 业务验收**，不改变 G1/G2 状态。
- **八字基础排盘预览（MVP）**：`POST /api/v1/bazi/chart`（需登录；`Cache-Control: private, no-store`；无 CSRF 要求，因为不改变服务端状态）与用户端 `#/bazi` 页面；规则包 `bazi-preview-v1`（`preview-1`，算法 `0.2.0-preview`）。年柱按立春绝对时刻、月柱按十二节绝对时刻，均使用 R1 节气交节时刻，不使用 R1 日期级 `GanZhi.Month`；日/时边界默认子初换日（A）+ 民用时间，可切换 B/C 及平太阳时/真太阳时，真太阳时只移动日/时边界钟、不移动年/月柱的交节绝对时刻。输出四柱、藏干、十神（天干与藏干）、纳音、十二长生、空亡/旬、透干、天干五合、地支六合/六冲/六害/六破/三刑/自刑/三合/三会、五行分布、日主与月令；页面提供示例资料、点击天干/地支/藏干查看术语与本盘关系、加载/错误重试，并显著标注预览规则包/未领域审核/不判断旺衰、格局、喜用/不构成命运结论。只读、不写库、不保存用户输入、不绑定档案、不写审计；当前仅精确出生时间（1900–2100）；范围、市面参考与 backlog 见 [模块说明](internal/modules/bazi/README.md)。该模块是功能预览，**不等同 R2 业务验收**，不改变 OPEN-01/G1/G2 状态。
- **基础资料中心**（`/api/v1/admin/data/**` 与管理端“基础资料”）：迁移预置 `hanzi`、`dictionary`、`classics`、`astronomy`、`astrology`、`calendar`、`knowledge` 七个**空**数据集及字段 schema；`hanzi` schema v3（18 字段；补全康熙部首、规范等级、分体系部首/部外笔画、兼容性风险，并为每条笔画来源增加 `sourceVersion`/`status`/`updatedAt` 版本、校验状态与更新时间）与 `classics` schema v2（10 字段，条目级授权说明）；`knowledge` schema v3（7 字段）新增 `relatedEntries` 声明式关联（目标数据集+key，可选关系名/备注），仅存声明、不建关系表/反向索引，目标存在性由 R2 查询/审核解析；数据来源/授权登记，标记 `authorized` 必须具备许可名称及许可链接或书面授权依据；记录新增/编辑/审核/停用/启用与不可变版本历史；记录审核人不得等于当前版本创建人或内容作者，审核通过要求来源 `authorized`；CSV/XLSX/JSON 导入预览、字段映射、行级错误、重复/缺失检查、预览摘要防过期（比较映射时不依赖 JSON 键序；跳过或改映射后必须重新预览）、跳过错误行、批次回滚（后续批次修改的记录进入冲突报告，不覆盖）、导出与审计；记录/导入变更会同时刷新数据集与来源引用计数；**导入模板**（`GET /api/v1/admin/data/datasets/{key}/import-template?format=csv|xlsx`）：仅含表头与字段说明、不预置业务数据，XLSX 另有“字段说明”工作表；只有表头的空模板预览/应用返回 `422 empty_file`，不产生空批次；**错误行/跳过行报告**：预览发现错误行或批次存在跳过行时可下载 CSV（列 `row,key,column,field,code,message`，一行错误一条记录；以 `= + - @`、Tab、CR 开头的单元格加 `'` 前缀防公式注入；在浏览器内由已加载数据生成，不新增 API 请求或审计）；**数据集影响分析**（`GET /api/v1/admin/data/datasets/{key}/impact` 与资料记录页“变更前影响分析”）：按 `dataRefs` 精确匹配规则版本（全部状态、另计已发布数），展示受影响模块/字段、`autoRecompute=false` 与 R1 历史结果引用不可统计的边界，变更不会自动改写历史；**导入预览**响应同样携带 `dataImpact` 并在确认导入前面板展示；管理端浏览器 E2E 真实执行模板下载/空模板拒绝、上传并预览 CSV/JSON/XLSX、错误行/跳过/映射失效重预览→确认导入→回滚，下载并校验预览错误行报告与批次跳过行报告，校验 CSV/JSON/XLSX 导出仅含启用记录，并覆盖来源授权门禁/创建/编辑与记录停用/启用。完整契约见 [基础资料中心 README](internal/modules/datacenter/README.md)。
- **规则与验证中心**（`/api/v1/admin/rules/**` 与管理端“规则与验证”）：代码所有的只读算法版本（`calendar`、`sample`）；API 启动时为尚无历史的规则键幂等写入代码常量对应的已发布系统基线 `calendar.baseline@1.0.0`、`sample.formula@1.0.0`（不覆盖已有版本历史、不伪造验证运行）；规则版本草稿/提交/审核/发布/自动退役旧版本/停用/基于旧版本起草回滚；发布前必须由非创建人/非提交人审核，且提交后存在同模块、同算法版本的通过与验证运行；**版本对比**：规则详情按同一 `ruleKey` 的语义版本选取上一版本，展示参数变化（新增/移除/修改，嵌套对象键序不敏感）与治理字段变化（名称、模块、算法版本、适用范围、规则说明、引用数据集、影响字段；不含生命周期时间、状态、变更备注与版本号本身），只读展示、不改变任何版本；`GET /api/v1/admin/rules/{id}/versions` 返回同键全部版本（读取权限），规则列表支持 `ruleKey` 精确筛选并可与模块/状态/查询/分页组合；历史加载失败不影响版本查看、验证与审批，并可重试；影响分析只报告真实统计并明确 `autoRecompute=false`——`sample` 按 `sample_calculations.rule_version` 计数，`calendar` 按出生版本固化快照的规则键/版本计数（升级前旧行只计入总数）；验证中心 `calendar` 9 例、`sample` 3 例真实黄金样例，其余 6 类为后续阶段规划占位。算法清单返回 `parametersConsumed` 能力标记；R1 的 `calendar`/`sample` 为 `false`，管理端规则列表、规则详情与验证中心均明确提示“新发布参数不会改变 R1 计算”。规则参数仅为 JSON 数据，后台不执行任意脚本。**R1 的历法与工程样例引擎仍直接使用代码基线，尚未读取后台发布参数；R2 引擎接入时必须消费发布版本并绑定参数级验证。**
- **审计日志查询、请求编号回溯与导出（ADM-12）**：管理端“审计日志”支持按动作代码、操作者邮箱做包含匹配，按资源类型、结果做精确筛选，并可按请求编号（requestId）精确回溯同一请求写入的全部审计记录，以及按日期范围（本机自然日，含起止日）筛选；条件同时作用于总数与分页；动作/操作者/请求编号大小写不敏感，请求编号按完整串匹配（不接受前缀，可粘贴错误提示或 `X-Request-ID` 响应头中的编号；一次请求可能写入多条审计，如审批发布同时记录审核、发布与自动停用旧版），`LIKE` 通配符按字面转义，非法输入或起止时间倒置返回 422 `validation_failed`。**导出**：`GET /api/v1/admin/audit-logs/export` 使用相同筛选（含 `requestId`），按时间倒序导出最多 5000 条 CSV（11 列：id、created_at、action、actor_user_id、actor_email、resource_type、resource_id、result、request_id、ip、details_json；UTF-8 无 BOM；以 `= + - @` 等开头的单元格加 `'` 前缀防公式注入）；空结果 `422 empty_export`、超出上限 `422 export_too_large`（不静默截断）、非法筛选 `422 validation_failed`；成功导出写入 `audit.exported`（资源 `audit_log`，含行数、筛选条件、requestId、导出文件字节数与 SHA-256），响应头 `X-Content-SHA256` 与 details 的 `sha256` 同为导出文件摘要，可用 `sha256sum` 等工具核验下载文件是否与留痕一致；导出文件不包含这条新审计；管理端提供“导出筛选结果（CSV）”，空结果时禁用，并在页面提示 SHA-256 与字节数留痕位置。补全 R0/R1 共 34 个动作的中文映射与 13 类资源标签，未知动作仍保留原始代码。
- **桌面端 R1**：本地 SQLite v2、加密本地档案与只增不改出生版本、离线历法转换与只读快照、本地历法记录、数据包 HTTP(S) 下载 + SHA-256/格式校验 + 冷启动完整性检查、12 项离线黄金验证、R0 诊断保留；真实 Wails 窗口经 `windowtest` 构建 + WebView2 CDP 验证。入口与限制见 [桌面端 README](apps/desktop/README.md)。
- **数据库设计（DATA-09）**：迁移 `0001` 至 `0008` 的表、列、键、索引、删除语义与数据集字段 schema 已整理在 [数据库设计](docs/database-design.md)，含根库 22 张表与桌面本地 8 张表；R2+ 逻辑实体仅列规划映射、不冒充已建表。新增根库与桌面端两个一致性测试校验文档表清单，另有过期 schema 升级回归测试（0006→0008 保留旧记录与来源）。
- **验证基线**：Web **25 文件/191 用例**（含命名用字、每日黄历与八字排盘工具/组件/路由/导航测试；生产构建成功，1796 modules；JS 291.24 kB/gzip 92.15，CSS 128.81 kB/gzip 21.66）；Admin 14 文件/168 用例；桌面 Go 默认 65 个顶层测试（另有 2 个测试辅助函数；`e2e` 标签另增 1 个桥接测试）；后端 Go 测试包含命名用字与每日黄历 seed/API、八字排盘核心/接口（A/B/C 晚子时、立春/惊蛰精确边界、时区与 DST、真太阳时下年/月柱不变、关系/藏干/十神/纳音/长生/空亡/五行与接口校验）、资料中心（含导入模板/空文件拒绝）、规则中心（含 `ruleKey` 精确筛选与同键版本历史接口）、档案、审计筛选与日期范围、请求编号精确筛选（大小写不敏感、多动作请求、组合与导出同步）、审计 CSV 导出（筛选/上限/空结果/公式注入防护/`audit.exported`/导出文件 SHA-256 与字节数留痕）、历法、任务、登录失败限流（账号+IP/IP 桶）、数据库设计一致性与 PostgreSQL 迁移集成；R1 Docker 五服务 PostgreSQL 冒烟、管理端浏览器 E2E（39 步，含导入模板下载/空模板拒绝、浏览器上传→预览 CSV/JSON/XLSX→错误行/跳过/映射失效重预览→确认导入→回滚、预览错误行报告与批次跳过行报告下载、CSV/JSON/XLSX 导出下载、来源授权门禁/创建/编辑、记录停用/启用与版本字段差异、记录审核驳回后重新提交、规则版本参数/治理字段差异对比（1.0.4 对 1.0.1、1.0.5 无变化）、规则停用与基于已停用版本起草回滚草稿、审计请求编号精确筛选（1/47 行）、审计日志 CSV 导出与下载文件 SHA-256 对应 `audit.exported` 详情核验）、用户端浏览器 E2E（9 步）、桌面无头 Edge E2E（63/63）与桌面真实窗口 WebView2 E2E（63/63，本地）通过。

尚未完成的 R1/G1 范围：经授权可追溯的汉字/笔画/五行/频率/典籍/天文/占星真实资料导入与校验；R2 首批业务的流派、规则、默认配置与标准样例（D-01 至 D-04、OPEN-01/03/05/06/07/08 等）；R1 引擎尚未消费后台发布的新规则参数（规则中心为治理与版本框架，R2 引擎须读取发布版本并做参数级验证）；**ADM-11 的“管理员发起重算”入口在 R1 未实现**（引擎不消费规则/资料，重算无新版本语义；R2 引擎接入后须新建记录并保留旧版）；G1 决策门与数据授权尚未签署。未取得合法授权的数据源按 OPEN-06/07/08 保持未导入，**不以合成样例或空数据集冒充 R1 验收通过**。

架构选择见 [ADR-0001](docs/adr/0001-r0-foundation-decisions.md)、[ADR-0002](docs/adr/0002-r1-profile-and-calendar.md)、[ADR-0003](docs/adr/0003-r1-data-rules-offline.md)、[ADR-0005 登录失败限流](docs/adr/0005-login-throttling.md)；表结构与迁移见 [数据库设计](docs/database-design.md)；同步冲突与删除语义为 [ADR-0004 待签提案](docs/adr/0004-r1-sync-conflict-and-deletion.md)，R1 不实现云同步。验证与进展见 [R1 阶段进展](docs/r1-progress.md)、[R1 验收追踪与 G1 准备状态](docs/r1-acceptance.md)、[R1 黄金样例](docs/r1-golden-samples.md)、[数据来源登记](docs/data-sources.md) 与 [R0 交付与验证记录](docs/r0-acceptance.md)。G1 前待签的产品/领域/数据事项整理在 [G1 决策准备包](docs/r1-g1-decision-pack.md) 与 [数据授权证据清单](docs/r1-data-license-checklist.md)，尚未签署，不视为已批准。待签的技术选型与数据来源基线见 [数据源与技术决策基线（待签建议稿）](docs/r1-data-technology-decision-baseline.md)，与 [Draft 0.1 待签映射清单](docs/r1-g1-draft-0.1-signoff-mapping.md) 配套；具体数据源候选与许可核验见 [数据源落地调研与推荐组合](docs/r1-data-source-research.md)（2026-12-31；按用户指示只采用开源/免费候选，见该文 §0.1；未导入、未批准）；均为待签输入，不改变决策状态或 G1。命名用字释义库（自著）的规格与首批内容见 [命名用字释义库规格](docs/r1-naming-lexicon.md) 与 [数据目录](data/naming/README.md)（现代已观测姓名用字核心 2,775 字 + 姓氏候选 1,131 个 + 240 条释义初稿；`draft`，未审核、未导入；2,775 不是姓名用字全集）。每日黄历参考数据的技术验证、730 天一致性与限制见 [OPEN-03 LunarData 技术验证](docs/r1-open03-lunardata-poc.md)；当前功能预览只读使用其 2025–2026 参考 seed，未导入、未审核。OPEN-01 拟议第一阶段的排盘时间与四柱规则决策规范见 [OPEN-01 八字规则决策与黄金样例规范（Draft 0.1，待签）](docs/r1-open01-bazi-rule-decision-spec.md) 与 [黄金样例空白模板](docs/r1-open01-bazi-golden-cases-template.csv)；其中 BZ/CAL/PD/GOV 全部待签，正式 OPEN-01 的藏干、十神、旺衰、格局、用神等更广范围未被本规范关闭，需按 [G1 决策准备包](docs/r1-g1-decision-pack.md) 另签。八字排盘预览的功能范围、市面口径参考、时间模型与限制见 [八字模块说明](internal/modules/bazi/README.md)。
