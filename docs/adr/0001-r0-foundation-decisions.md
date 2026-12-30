# ADR-0001：R0 工程底座开发基线

- 状态：开发基线；D-06、D-07、D-09、D-10、D-13 等产品确认项尚未全部签署，本文中的实现选择可在确认后调整。
- 日期：2026-12-30
- 适用范围：R0 工程底座与后续阶段的演进基础

## 背景

需求规格和开发计划要求 R0 先建立 Monorepo、Go 模块化单体、Vue 3 用户端与独立管理后台、Wails 3 桌面端、PostgreSQL/SQLite、权限与审计、任务队列、Docker 容器化及 GitFlow。PRD 对认证、桌面发布平台、量化性能目标和最终部署环境尚未给出最终产品决策，因此 R0 采用可替换、偏安全的开发基线，不把临时选择写成已确认的产品规则。

## 决策

### 1. 代码组织与依赖方向

- 根 Go 模块为 `mingli.local/platform`，采用模块化单体，不拆微服务。
- `pkg/core` 只包含纯计算代码；当前仅有 R0 技术验证样例 `pkg/core/samplecalc`，不是命理或占星业务引擎。
- `internal/data` 持有嵌入式迁移和后续基础数据访问；`internal/rules` 持有规则元数据；`internal/modules` 承担业务编排；`internal/admin` 承担后台查询；`internal/ai` 为后续可选 AI 边界，当前无模型调用。
- 核心计算、数据、规则和普通业务模块不得依赖 `internal/ai`。桌面端通过独立 Wails 模块复用 `pkg/core`，不另写一套计算实现。
- 根 Go 接口与测试不依赖 Wails 依赖；Wails 依赖隔离在 `apps/desktop/go.mod`。

### 2. 身份、会话与权限

- R0 使用邮箱 + 密码登录，密码使用 bcrypt 保存；首个管理员由环境变量引导创建，不提供默认口令，也不因重复引导而静默提升已有账号。
- 不在需求未确认前开放用户自助注册；管理员在后台创建用户，P1 再根据确认的账号流程扩展登录与找回。
- 用户端与后台使用分离的会话：`mingli_session` 与 `mingli_admin_session`，均为 HttpOnly、SameSite=Lax Cookie；生产环境必须使用 Secure Cookie。
- 会话令牌只保存 SHA-256 摘要；CSRF 令牌与会话绑定，所有 Cookie 认证的写操作必须携带 `X-CSRF-Token`。
- R0 角色为 super_admin、data_admin、rule_admin、ai_ops_admin、reviewer、user。权限码和内置角色由代码定义，启动时幂等写入。业务权限校验在服务端完成，前端隐藏按钮不能替代后端校验。
- 保护最后一个有效超级管理员，禁止通过 R0 角色调整移除其唯一身份。

### 3. 数据与任务

- 云端使用 PostgreSQL，桌面端与本地开发使用 SQLite；SQLite 在服务端仅用于开发和测试，不作为云端生产数据库。
- 数据迁移内嵌版本化文件；PostgreSQL 与 SQLite 分别维护方言迁移，保证字段语义一致。迁移与手工 SQL 遇到返回表达式时必须使用稳定列别名。
- R0 任务表采用 `background_tasks`；PostgreSQL Worker 使用 `FOR UPDATE SKIP LOCKED`，SQLite 使用单条原子 `UPDATE ... RETURNING`。不引入 Redis 或其他消息队列。
- 任务支持排队、运行、成功、失败、取消状态字段，以及重试、租约恢复、超时和幂等键。当前只注册 `system.echo`，任意代码或脚本执行不开放。
- 技术样例 `sample_calculations` 只记录 `result = value * 3 + 7`、算法版本 `0.1.0` 和规则版本 `1.0.0`。该表仅证明输入快照、版本与不可变历史链路，不作为业务展示。

### 4. Web 与容器

- Web 用户端和管理后台均为 Vue 3 + TypeScript + Vite 独立前端，共用 `@mingli/contracts` 类型包。
- R0 前端统一通过同源 `/api` 访问 API；开发环境使用 Vite proxy。生产环境的 `web`、`admin` 镜像由 Nginx 提供静态资源，并把 `/api/` 反向代理至 `api:8080`，不依赖 Vite 开发服务器或宿主 Node.js。
- Docker Compose 服务为 postgres、api、worker、web、admin，nginx 路由位于 web/admin 镜像内，不额外部署 Redis；桌面安装包不进入 Docker。
- CI 在 develop、main 和版本 Tag 上推送 GHCR 镜像，feature/hotfix 分支构建但不推送；只有具备测试环境凭据和目标信息后才实施自动部署，当前以 PostgreSQL + 全栈容器冒烟测试验证产物。

### 5. Git 与流水线

- 采用 GitFlow：`main`、`develop`、`feature/*`、`release/*`、`hotfix/*`。
- feature 从 develop 创建并合并回 develop；release 从 develop 创建，合并 main 并回合并 develop；hotfix 从 main 创建，合并 main 并回合并 develop。
- Go 工具链固定到通过漏洞扫描的 `1.26.12`，Node 24、pnpm `12.31.0`、Wails `3.2.0` 均固定版本。CI 执行 Go 格式、vet、测试与竞态检查、`govulncheck`；Vue 类型检查、单元测试、生产构建与生产依赖审计；Windows Wails 3 构建；Docker 镜像构建、Trivy 镜像扫描及 PostgreSQL 全栈冒烟。

## 待产品确认后复核

- D-06：正式登录方式、找回、会话与管理员二次验证。
- D-07：桌面首发平台、签名、升级及桌面是否承载后台。当前开发以本机 Windows 构建验证，不把 Windows 之外的资产交付作为承诺。
- D-09：性能、可用性、备份 RPO/RTO 数值。
- D-10：适用法域、未成年人、删除与保留规则。当前删除和导出接口尚未实现，R1 前补齐设计。
- D-13：Web 与 PWA 共用响应式 Vue 应用，当前只做响应式与 manifest 基座，不宣称完整 PWA 离线能力。
- OPEN-12：测试与生产部署目标。真实自动部署到测试环境在环境信息确定后接入，不以本地 Compose 冒烟测试冒充部署。
