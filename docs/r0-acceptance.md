# R0 工程底座交付与验证记录

- 日期：2026-12-30
- 分支：`feature/r0-engineering-foundation`
- 工具链：Go `1.26.12`、Node `25.8.1`（容器内 Node `24`）、pnpm `12.31.0`、Wails `3.2.0`、Docker Engine `29.5.3`、Docker Compose `5.8.1`
- 结论：**R0 代码、构建产物与本地端到端验证已完成；正式 G0 签署待第 5 节列出的产品决策、远端 CI 和测试环境门禁关闭。**

## 1. 已交付范围

| 工作包 | 交付内容 | 证据 |
|---|---|---|
| R0-01 | ADR-0001 记录开发基线、认证、容器、GitFlow 与待确认边界 | `docs/adr/0001-r0-foundation-decisions.md` |
| R0-02 | Monorepo：Go 根模块、Web、管理端、Wails 独立模块、共享 TS 契约；GitFlow 规范；初始分支 | 分支 `main`、`develop`、`feature/r0-engineering-foundation`；README GitFlow 章节 |
| R0-03 | Go 模块化单体：core/data/rules/modules/admin/ai/infrastructure 边界；用户与后台 Cookie 会话；CSRF；RBAC；审计查询；统一错误信封、requestId、API 版本前缀 | `cmd/api`、`internal/**`、`pkg/core/samplecalc` |
| R0-04 | PostgreSQL/SQLite 版本化迁移；任务队列表、行锁领取、重试退避、租约恢复、幂等键、超时和失败记录；Worker | `internal/data/migrations/**`、`internal/modules/tasks`、`cmd/worker` |
| R0-05 | Vue 3 用户端；独立 Vue 3 管理后台；Wails 3 桌面端；响应式与 PWA manifest/图标基座 | `apps/web`、`apps/admin`、`apps/desktop` |
| R0-06 | `web`、`admin` Docker 镜像；`api`/`worker` 共用后端镜像；Nginx 静态资源、CSP 与 `/api` 同源代理；Compose 五服务；GitHub Actions/GHCR；Trivy、govulncheck、pnpm audit | `deploy/**`、`docker-compose.yml`、`.github/workflows/ci.yml` |
| R0-07 | 技术样例 `result = value * 3 + 7`：输入快照、规范摘要、算法/规则版本、不可变读取接口和持久化历史 | `pkg/core/samplecalc`、`internal/modules/samplecalc`、用户端“工程验证”页 |
| R0-08 | 测试分层、合成样例、基准、延迟采样脚本、SQLite 快照与完整性校对、备份恢复演练基础 | `**/*_test.go`、`scripts/perf-smoke.ps1`、`cmd/dbbackup` |

## 2. 已执行的自动化与构建验证

| 验证项 | 结果 |
|---|---|
| `gofmt -l cmd internal pkg` | 无输出 |
| `go vet ./...`（Go 1.26.12） | 通过 |
| `go test ./...`（Go 1.26.12） | 全部通过；API/认证/CSRF/RBAC/资源隔离/审计/任务重试/Worker 处理器/配置/核心样例 |
| `govulncheck ./...` | **No vulnerabilities found** |
| `pnpm install --frozen-lockfile`（pnpm 12.31.0） | 通过，锁文件一致 |
| `pnpm audit --registry=https://registry.npmjs.org --prod --audit-level high` | 无已知漏洞 |
| Web `typecheck` | 通过 |
| Web `vitest run` | **12 个文件、129 个用例全部通过** |
| Web `pnpm build` | 通过，生产产物生成于 `apps/web/dist` |
| Admin `typecheck` | 通过 |
| Admin `vitest run` | **8 个文件、86 个用例全部通过** |
| Admin `pnpm build` | 通过，生产产物生成于 `apps/admin/dist` |
| 桌面端 `go test ./...` | 通过；19 个顶层测试 |
| 桌面端 `wails3 build` | 通过；生成 `apps/desktop/bin/mingli-desktop.exe`（14,364,160 B，Go 1.26.12，Wails 3.2.0） |
| 桌面端启动冒烟 | 进程存活且窗口初始化，WebView2 Environment 创建；临时 DB 与 WAL 正常生成 |
| SQLite 快照/恢复校验 | 10 张用户表，`PRAGMA integrity_check = ok`，快照 131,072 B |
| 延迟采样工装 | 对运行中 API 的 `/healthz` 采样成功；仅证明工装可用，不作为 SLO 结果 |
| 核心基准 | `BenchmarkCompute-16: 425.9 ns/op, 200 B/op, 4 allocs/op`（本机值，非承诺） |

浏览器联调记录：用户端完成登录、会话恢复、错误与断线提示、工程验证历史、移动宽度和退出流程；管理端完成真实后端 E2E 34 项检查（`apps/admin/docs/e2e-results.json`），覆盖登录、用户创建、角色调整、409 最后超级管理员、任务入队与成功、审计、只读审核人员、刷新与 401。截图保存在 `apps/admin/docs/screenshots`、`apps/desktop/docs/screenshots`。桌面窗口截图因 CUA 审批不可用采用 mock 传输层视觉校验；真实 Go 进程启动另做冒烟，未把 mock 截图当作真窗口证据。

## 3. Docker 与 PostgreSQL 验证

本地 Docker 验证使用 WSL Ubuntu 中已有 Docker Engine；通过可用镜像源拉取并本地标记了与 Dockerfile 完全一致的官方基础镜像标签，`golang` 构建使用 `GOPROXY=https://goproxy.cn,direct` 本地构建参数；这些仅为当前环境网络限制，未改变交付 Dockerfile 的默认上游。

| 检查 | 结果 |
|---|---|
| `docker-compose --env-file ... -f docker-compose.yml config --quiet` | 通过；解析出 postgres、api、worker、web、admin 五个服务 |
| `deploy/docker/Dockerfile.backend` | 本地构建通过；编译 api 与 worker，两阶段镜像约 97.1 MB |
| `deploy/docker/Dockerfile.web` | 本地构建通过；Vue 产物由 Nginx 提供，最终镜像约 74.3 MB |
| `deploy/docker/Dockerfile.admin` | 本地构建通过；独立 Vue 管理端由独立 Nginx 提供，最终镜像约 74.0 MB |
| Compose 五服务 | 全部启动，postgres/api/web/admin 为 healthy；worker 正常运行 |
| 静态资源与安全头 | 用户端和管理端 `/healthz` 为 200；均返回 `<div id="app"></div>`、CSP、nosniff；管理端含 noindex；容器内 `nginx -t` 通过 |
| 管理员登录与代理 | 通过管理端 Nginx `/api` 登录 PostgreSQL 支持的 API；`mingli_admin_session` 含 HttpOnly；overview 返回 `runtime.database=postgres` |
| 用户登录与业务样例 | 通过用户端 Nginx `/api` 登录，创建 `sample_calculations`，结果 22、摘要 64 位、版本 0.1.0/1.0.0 |
| Worker 异步任务 | 经管理端 API 入队 `system.echo`，PostgreSQL Worker 领取、完成并回写 `{"message":"full-stack echo","verified":true}` |
| 清理 | 冒烟后 `docker compose down -v --remove-orphans` 成功，测试卷移除 |

本地 Compose 五服务冒烟脚本最终退出码 **0**（WSL 输出中的 localhost 代理提示是非致命警告，已用 stderr 抑制复跑确认）。

## 4. 未在本机执行或刻意不交付的能力

- 未实现任何命理／占星业务引擎、档案、基础资料导入、AI、提示词、模型、报告、同步、会员和支付；这些属于 R1 及以后，当前页面禁用入口，不伪造结果。
- 未实现自助注册、找回密码、MFA、管理员禁用账号、用户导出/删除；等待 D-06、D-10 决策，在 R1 前补齐闭环。
- PWA 仅有 manifest 与图标，无 Service Worker／离线缓存；R5 完善，不宣称全量离线。
- 桌面端完成了 Windows 主平台 Wails 构建和启动；macOS/Linux 未运行验证；NSIS/MSIX 未构建，正式平台与签名按 D-07。
- 本地 Windows 的 `go test -race` 运行时加载失败（`0xc0000139`，环境运行库问题），未作为通过证据；CI 在 Ubuntu 上执行 `go test -race ./...`，并配置 PostgreSQL 集成测试。
- 本地无调用真实 GitHub Actions。workflow 已通过 YAML 解析和本地等价验证；GHCR 推送、Trivy 远端扫描、分支保护和真实测试环境自动部署需在远端仓库创建后验证/配置，不把本地 Compose 冒烟冒充测试环境部署。
- 本地未执行 PostgreSQL 专用 Go 集成测试文件（缺少本机数据库连接）；但 PostgreSQL 已通过 API 容器实际执行迁移、种子、管理员登录、overview、用户写入、样例与后台任务；该集成测试由 CI 的专用 PostgreSQL 服务运行。

## 5. G0 结论与下一阶段入口

**工程实现与本地验收已完成，正式 G0 不作无条件通过。** 未关闭项：

1. 产品／安全签署 D-06、D-07、D-09、D-10、D-13，领域与数据负责人关闭进入 R1/R2 所需的 OPEN 事项；
2. 创建远端 Git 仓库，启用 `main`/`develop` 分支保护，运行 GitHub Actions 并确认 GHCR 推送、Trivy 扫描与 PostgreSQL 集成测试；
3. 按 OPEN-12 提供测试环境部署目标后，把当前 CI 容器冒烟接入真实自动部署，而不是停留在本地 Compose；
4. 确认 R1 的首批领域规则、数据来源与授权清单；不要用未经确认的流派默认值或未授权数据进入实现。

R1 可以在上述事项并行推进时启动公共底座工作；涉及具体流派默认值、数据导入与个人数据的验收仍需对应决策关闭。
