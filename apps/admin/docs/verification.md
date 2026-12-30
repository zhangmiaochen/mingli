# 运营管理后台 R0 · 验证记录

验证时间：2026-12-30（Asia/Shanghai）  
工作目录：`D:\workspace\go\综合命理与占星平台`  
前端：Vue 3.5.48 / TypeScript 5.9 / Vite 8.4.6 / Vitest 5.1.2 / jsdom 31；Node v25.8.1，pnpm 12.31.0  
分支/提交：未提交（工作区新文件；仅改动 `apps/admin/**`）

## 1. 必过门禁

| 门禁 | 命令 | 结果 |
| --- | --- | --- |
| 严格类型检查 | `pnpm --filter @mingli/admin typecheck`（`vue-tsc -b`） | exit 0，无错误 |
| 单元/组件测试 | `pnpm --filter @mingli/admin test`（`vitest run`） | exit 0，**8 个文件 / 86 个用例全部通过**（4.93s） |
| 生产构建 | `pnpm --filter @mingli/admin build` | exit 0，1783 modules transformed；`dist/index.html` 0.65 kB，CSS 55.34 kB（gzip 11.02 kB），JS 186.50 kB（gzip 62.39 kB） |

测试文件与用例数：

| 文件 | 用例 | 覆盖 |
| --- | ---: | --- |
| `src/test/client.spec.ts` | 16 | 错误 envelope / 兜底解析、requestId、CSRF、credentials、204、401 全局处理、网络失败、非 JSON 响应 |
| `src/test/permissions.spec.ts` | 7 | 精确权限、manage 与 read 区分、页面访问、默认页、无模块账号 |
| `src/test/tasks.spec.ts` | 17 | 任务状态映射、1–500 字与 Unicode 码点、幂等键、错误提示 |
| `src/test/userForm.spec.ts` | 17 | 邮箱/显示名/密码规则（12 字符、72 字节、字母数字、邮箱账号段、边界）、角色、payload、409/422 提示 |
| `src/test/audit.spec.ts` | 15 | 8 个动作中文映射、未知动作、结果/资源映射、details 格式化 |
| `src/test/format.spec.ts` | 8 | 头像缩写、时间、数字、短 ID、空值 |
| `src/test/TasksPage.spec.ts` | 5 | 4 秒轮询与卸载清理、403 空态、echo 提交/成功展示/刷新、超长校验、只读权限隐藏表单 |
| `src/test/App.spec.ts` | 1 | 无模块权限空态、侧栏无入口、从空态退出回登录 |

## 2. 真实后端 E2E

脚本：`apps/admin/e2e/e2e_smoke.py`（可选 Python Playwright + 无头 Chromium）  
结果：**exit 0，34 项检查全部通过**  
机器可读结果：[`e2e-results.json`](e2e-results.json)（含 34 个步骤、响应统计、截图清单）

联调环境：

- API：`DB_DRIVER=sqlite DATABASE_DSN=.work/admin-dev.db HTTP_ADDR=127.0.0.1:8080 BCRYPT_COST=4 BOOTSTRAP_ADMIN_EMAIL=root@example.test BOOTSTRAP_ADMIN_PASSWORD=<dev password> APP_ENV=development go run ./cmd/api`（启动于 13:58:18，监听 127.0.0.1:8080）。
- Worker：使用当前源码本地构建的 `cmd/worker` 二进制，连接同一 `.work/admin-dev.db`，`WORKER_POLL_INTERVAL=200ms`。说明：联调时其他工作流正在更新 `go.mod`，`go run ./cmd/worker` 曾报「updates to go.mod needed」；为避免改动根目录依赖文件，改为 `go build -o <temp>/admin-worker.exe ./cmd/worker` 后运行同一份源码，未修改 `go.mod`/`go.sum`。
- 前端：`pnpm --filter @mingli/admin dev` → `http://127.0.0.1:5174`，Vite 代理到 8080。
- 数据库为可重复使用的开发库（E2E 每轮新建一个 `e2e.reviewer.<HHMMSS>@example.test` 账号；统计数字随库内历史数据变化，脚本只断言所有 9 张统计卡存在且数值合法）。

E2E 实际验证的关键行为：

- 登录页：标题、管理员入口标识、空 localStorage/sessionStorage、密码可见性切换；错误凭证展示后端消息 + requestId，按钮恢复可用。
- 会话恢复：登录后 `page.reload()` 通过 HttpOnly Cookie 调用 `/auth/me` 恢复并回到仪表盘。
- 会话安全：`mingli_admin_session` 为 `HttpOnly`、JS 读不到；localStorage / sessionStorage 为空；无任何令牌落入浏览器存储。
- 仪表盘：9 张统计卡、运行环境 6 项（应用版本/构建提交/算法版本/规则版本/SQLite/development）、最近审计表，1440px 无横向溢出。
- 用户列表：姓名、邮箱、状态、角色徽标、创建时间、当前账号标记；只读 reviewer 无「创建用户」「调整角色」。
- 创建用户：空提交显示字段校验；填完后 5 条密码规则全部变绿；管理员+普通角色多选生效；创建成功后列表刷新出现新行、角色徽标正确、Toast 提示。
- 调整角色：reviewer 移除「普通用户」保存成功，行内角色徽标立即更新。
- **409 last_super_admin**：root 移除自己的 `super_admin`（保留 reviewer 使请求到达后端）→ 抽屉内显示后端消息、操作建议、错误代码 `last_super_admin` 与 requestId；取消后 root 角色未变，仍只有超级管理员。
- 任务队列：提交 `system.echo`（带幂等键）→ worker 消费 → 成功横幅与列表显示「已成功」、回显结果与 `verified`；实测 4 秒轮询在浏览器中再次请求 `/api/v1/admin/tasks`（3 → 4）；详情抽屉展示 Payload/Result JSON、尝试次数与时间。
- 审计日志：请求确认为 `limit=50`；`system.task_enqueued`→提交后台任务、`identity.user_created`→创建用户、`identity.user_roles_updated`→更新用户角色、`identity.login_succeeded`→登录成功；首行展开显示 details JSON 与完整 requestId/资源 ID，`aria-expanded` 同步为 true。
- 退出登录：POST logout 返回 204，管理 Cookie 清除，回到登录页并显示「已安全退出管理后台。」。
- 只读角色：reviewer 登录后用户页无创建/调整按钮、有只读提示；任务页无 echo 表单、列表仍加载；审计日志可读。
- **401 回登录**：登录后清除 Cookie 再点击仪表盘刷新 → 全局 401 处理清空会话并回到登录页，显示「登录状态已失效，请重新登录。」；浏览器存储仍为空。
- 移动端（390×844）：侧栏收起、菜单按钮展开、点击模块后自动关闭、Escape 关闭；审计页无横向溢出；移动端登录页正常渲染管理员标识。
- 错误卫生：无 `pageerror`；控制台仅出现预期的 401/409 资源错误；API 非 2xx 响应为 3×401 + 1×409，其余为 2xx/204。

## 3. 截图

全部 15 张位于 [`docs/screenshots/`](screenshots/)；以下为关键截图：

| 登录 | 仪表盘 |
| --- | --- |
| ![登录页](screenshots/01-login.png) | ![仪表盘](screenshots/03-dashboard.png) |

| 创建用户抽屉（密码规则） | 创建成功后的用户列表 |
| --- | --- |
| ![创建用户抽屉](screenshots/05-user-create-drawer.png) | ![用户列表](screenshots/06-user-created.png) |

| 409 last_super_admin 明确提示 | 任务队列：echo 已成功 |
| --- | --- |
| ![409 提示](screenshots/07-users-409-last-super-admin.png) | ![任务队列](screenshots/08-tasks-echo-succeeded.png) |

| 任务详情抽屉 | 审计 details 展开 |
| --- | --- |
| ![任务详情](screenshots/09-task-detail.png) | ![审计日志](screenshots/10-audit-expanded.png) |

| 只读 reviewer：用户页 | 只读 reviewer：任务页 |
| --- | --- |
| ![只读用户页](screenshots/11-reviewer-users-readonly.png) | ![只读任务页](screenshots/12-reviewer-tasks-readonly.png) |

| 登录失效回登录 | 移动端导航 |
| --- | --- |
| ![登录失效](screenshots/13-session-expired.png) | ![移动导航](screenshots/14-mobile-navigation.png) |

## 4. 说明与限制

- 只修改了 `apps/admin/**`；未修改根目录、其他 `apps`、`backend` 代码、`package.json` 依赖或 `pnpm-lock.yaml`。联调产生的 SQLite 文件位于被 `.gitignore` 忽略的 `.work/` 下。
- E2E 脚本属于可选验证工具（Python Playwright 为环境已有工具），不是项目构建/测试依赖；它会向开发库写入一次性 reviewer 账号。
- 未引入 `vue-router`，页面切换为内存状态；硬刷新回到默认模块，不支持深链与浏览器前进/后退。
- R0 后端未提供用户禁用/删除/重置密码、任务取消/重试、审计过滤/导出接口，前端未虚构对应入口。
- 图片为实际运行截图（1440×1000 桌面 / 390×844 移动；长页使用 full-page）。截图中的计数、时间和账号来自本次联调数据库。
- 联调结束后已停止本次启动的 API、worker 与 Vite 进程，并删除临时库 `.work/admin-dev.db*`；`docs/` 下的截图与 E2E 结果已保留。
