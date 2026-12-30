# 综合命理与占星平台

本仓库是综合命理与占星平台的 Monorepo。**R0 工程底座已完成**：Go 模块化单体、Vue 3 用户端与独立管理后台、Wails 3 桌面端、PostgreSQL/SQLite 迁移、Cookie 会话与 CSRF、RBAC、审计、后台任务、Web Docker 镜像、Docker Compose 和 GitFlow CI 基座。当前进入 **R1 基础数据与计算底座**：已实现加密人物档案、出生信息不可变版本、家庭共享、时区/DST/农历/节气基础历法；字符与典籍数据、批量导入和 R2 业务算法仍在后续迭代。

> R0 页面中的“工程验证”是 `value * 3 + 7` 技术样例，只用于验证输入快照、算法版本、规则版本与历史链路，不属于命理／占星业务，也不由 AI 计算。八字、紫微、占星、姓名、合盘、运势等业务从后续阶段按计划实现；当前入口明确置灰，不展示伪造结果。

## 目录

```text
cmd/api/                  Go API 入口
cmd/worker/               PostgreSQL 任务表 Worker 入口
internal/admin/           管理端只读总览
internal/api/             HTTP 路由、认证、错误契约
internal/data/            嵌入式 SQLite/PostgreSQL 迁移
internal/infrastructure/  配置、数据库、HTTP、日志、构建信息
internal/modules/         identity、audit、tasks、samplecalc 模块
internal/ai/              可选 AI 边界（R0 不调用模型）
pkg/core/                 纯计算包（当前仅 R0 技术样例）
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

生产使用前必须设置 `APP_ENV=production`、`COOKIE_SECURE=true` 并配置 TLS；当前 Compose 文件只是本地/测试基线。正式密钥、域名、证书、备份和监控方案仍按 OPEN-12 确定。CI 中独立运行 PostgreSQL + 全栈容器冒烟测试，真实测试环境自动部署需在目标信息确定后接入。

## Wails 3 桌面端

桌面端采用 Wails `3.2.0` + Vue 3 + TypeScript，Go 服务使用本地 SQLite，数据库默认位于系统用户配置目录的 `mingli-platform/desktop.db`，可通过 `MINGLI_DESKTOP_DB` 覆盖以做测试。

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
pnpm install --frozen-lockfile
Set-Location apps/desktop
go test ./...
wails3 build
```

产物位于 `apps/desktop/bin/`，目标文件名 `mingli-desktop.exe`（以构建输出为准）。桌面端不进入 Docker。当前仅以本机 Windows 构建作为 R0 验证基线，正式平台矩阵、签名和升级仍在 D-07 待确认。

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

# SQLite 快照与恢复校验（生产备份方案仍待 OPEN-12 确认）
go run ./cmd/dbbackup -source .work/mingli.db -target .work/mingli-backup.db

# 轻量 HTTP 延迟采样（仅工装，不替代已确认的 SLO）
go test -bench=BenchmarkCompute -benchmem ./pkg/core/samplecalc
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\perf-smoke.ps1 -BaseUrl http://127.0.0.1:8080 -Path /healthz -Count 30
```

需要 PostgreSQL 的集成测试由 `POSTGRES_TEST_DSN` 开启；CI 使用独立 `mingli_test` 数据库运行该测试，并验证 PostgreSQL 方言迁移、登录、审计和任务领取。普通 `go test ./...` 在没有该变量时会跳过它。容器冒烟需要 Docker 守护进程，CI 在本机没有 Docker 时仍是有效门禁。

`cmd/dbbackup` 只面向 SQLite，使用 `VACUUM INTO` 创建新快照并执行 `PRAGMA integrity_check`；目标文件必须不存在，避免覆盖已有备份。正式环境的 PostgreSQL 备份、恢复周期、RPO/RTO 和演练记录需按 OPEN-12、D-09 确认。

## GitFlow

分支：`main`、`develop`、`feature/*`、`release/*`、`hotfix/*`。

- `feature/*` 从 `develop` 创建并合并回 `develop`；
- `release/*` 从 `develop` 创建，合并到 `main` 并回合并 `develop`；
- `hotfix/*` 从 `main` 创建，合并到 `main` 并回合并 `develop`；
- 前端、后端、桌面端、数据库迁移、Docker、CI 及文档变更统一纳入 GitFlow；
- `main` 与 `develop` 应启用分支保护，要求 PR 和 CI 通过后合并（托管平台分支保护需在远仓库启用）。

CI 在 `develop`、`main` 和版本 Tag 上推送通过扫描的 GHCR 镜像；feature/hotfix 分支构建和测试但不推送。镜像命名为 `ghcr.io/<owner>/mingli-platform-{api,web,admin}`，本地 Compose 默认使用 `mingli-local/{api,web,admin}`。

## R0 已完成的范围边界

- 未实现注册、找回密码、MFA、用户禁用、数据导出、账号删除；这些属于后续认证与隐私闭环，实施前按 D-06、D-10 确认。
- 未实现 AI、命理／占星业务算法、提示词、模型、报告和基础资料导入；不得把这些后续能力当作已完成。
- 任务队列当前只有一个受控 `system.echo` 验证处理器；不执行后台任意代码，不允许脚本上传。
- 桌面端本地表只承载 R0 诊断样例，未实现档案、同步或正式离线业务；跨设备同步按 R5。
- 本地路径 `.work/`、`node_modules/`、`dist/`、Wails `bin/` 与 `.env` 不提交。

## R1 当前已实现

- `GET/POST /api/v1/profiles`、档案详情/编辑/删除；
- `/birth-infos` 只增不改的出生信息版本历史；
- `/shares` 面向已有用户的只读/可编辑分享，只有所有者可分享、撤销、删除；
- `POST /api/v1/calendar/convert` 公历/农历/闰月/干支/节气预览；DST 缺口或回拨重叠、非法闰月与未知时间默认值会被拒绝或明确告警；
- 档案页面、新建/详情/编辑、历法预览、版本历史和分享界面（R1 前端）。

尚未完成的 R1 范围：汉字/笔画/五行/频率/典籍数据与导入回滚、算法规则版本中心和后台资料中心、桌面端本地档案离线能力，以及 R2 所需的具体流派规则和标准样例。未取得合法授权的数据源按 OPEN-06/07/08 保持未导入。详见 [ADR-0002](docs/adr/0002-r1-profile-and-calendar.md) 与 [数据来源登记](docs/data-sources.md)。

架构选择见 [ADR-0001](docs/adr/0001-r0-foundation-decisions.md)，已执行的验证结果、G0 条件结论和未关闭事项见 [R0 交付与验证记录](docs/r0-acceptance.md)。
