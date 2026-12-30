# 综合命理与占星平台 · R0 运营管理后台

独立的管理员 Web 控制台：Vue 3.5 + TypeScript + Vite 8 + Vitest，视觉上采用「深墨蓝 / 石板灰 + 青瓷绿提示」的严肃内部运营风格，与用户端宣纸风区分。仅通过管理员专用会话访问 `/api/v1/admin/*`。

## 快速开始

先确保后端 API 已启动，再启动 Vite（默认代理 `/api`、`/healthz` 到 `http://127.0.0.1:8080`）：

```bash
pnpm --filter @mingli/admin dev      # http://127.0.0.1:5174
```

如果 API 不在 8080（例如本地端口被占用），通过 `ADMIN_API_TARGET` 指向实际地址：

```bash
ADMIN_API_TARGET=http://127.0.0.1:18081 pnpm --filter @mingli/admin dev
```

```powershell
$env:ADMIN_API_TARGET = 'http://127.0.0.1:18081'
pnpm --filter @mingli/admin dev
```

登录账号使用后端 `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD` 提供的管理员；仓库不保存任何生产凭据，联调脚本中的默认值是后端文档给出的本地开发账号。

生产环境由 Nginx 同源托管构建产物并代理 `/api`，前端只使用相对路径，不依赖跨域配置。浏览器不写入任何会话/CSRF 令牌到 localStorage、sessionStorage 或 JS 可读 Cookie。

## 功能与接口

| 页面 | 主要能力 | 使用的接口 | 权限（`user.permissions`） |
| --- | --- | --- | --- |
| 登录 / 会话 | 管理员入口标识、邮箱密码登录、错误与 requestId 展示、loading、会话恢复、退出 | `POST /admin/auth/login`、`GET /admin/auth/me`、`POST /admin/auth/logout`（CSRF） | 登录仅允许管理角色 |
| 仪表盘 | 9 项 counts、runtime 版本/数据库/环境、最近 6 条审计、刷新与过期数据提示 | `GET /admin/overview` | `admin.dashboard.read` |
| 用户与角色 | 用户列表（姓名、邮箱、状态、角色徽标、创建时间、分页）、创建用户抽屉（邮箱/显示名/初始密码/角色多选、密码规则清单）、调整角色抽屉 | `GET /admin/roles`、`GET /admin/users`、`POST /admin/users`、`PUT /admin/users/{id}/roles` | 查看：`admin.users.read`；创建/改角色：`admin.users.manage` |
| 任务队列 | 状态徽标、尝试次数、payload / result / lastError、详情抽屉、提交 `system.echo`（1–500 字、幂等键）、每 4 秒自动刷新 + 手动刷新 + 离开页面清理定时器 | `GET /admin/tasks`、`POST /admin/tasks`（CSRF、`Idempotency-Key`） | 查看：`admin.tasks.read`；提交：`admin.system.manage` |
| 审计日志 | 动作中文映射（34 个 R0/R1 动作）、操作者/结果/资源/时间/requestId、details 折叠、每页 50 条分页、刷新；动作代码/操作者包含、资源类型/结果精确、本机自然日日期范围（含起止）筛选，筛选结果与总数一致；“请求编号（精确）”按完整 requestId 不区分大小写回溯同一请求写入的全部审计（可粘贴错误提示或 `X-Request-ID` 响应头中的编号），可与其余条件组合；按已应用筛选导出 CSV（空结果禁用，最多 5000 条，超限/空结果由后端 422 拒绝），导出动作写入 `audit.exported` 并在 details 记录归一筛选（含 requestId）、导出文件字节数与 SHA-256（响应头 `X-Content-SHA256` 同值），可用于核验下载文件 | `GET /admin/audit-logs?limit=50&offset=&action=&resourceType=&result=&actor=&requestId=&from=&to=`、`GET /admin/audit-logs/export?...`（同筛选参数） | `admin.audit.read` |

所有请求统一通过 [`src/api/client.ts`](src/api/client.ts)：`credentials: 'include'`；写请求自动附加内存中的 `X-CSRF-Token`；解析 `{error:{code,message,requestId}}`，并对纯文本、HTML 网关页、空响应体与网络失败提供可读兜底。任何已认证请求返回 401 时，全局处理器会清空会话并回到登录页；登录/`me` 的 401 不触发该处理器。

## 权限与安全行为

- **入口按权限收敛**：导航与页面仅展示当前账号可读取的模块；无任何模块权限时显示「暂无可访问的后台模块」空态并保留退出入口。
- **操作按权限收敛**：只读审核人员（reviewer）看不到「创建用户 / 调整角色 / 提交验证任务」，只能查看列表与审计；服务端仍会对每个写操作强制校验权限与 CSRF，前端隐藏不替代后端校验。
- **409 last_super_admin**：调整角色时若会移除最后一个有效超级管理员，抽屉内明确显示后端消息、操作提示、错误代码与 requestId，不关闭抽屉、不修改本地数据。
- **自我角色调整**：保存后调用 `/auth/me` 刷新当前会话权限；若当前页面权限被移除，控制台自动切换到仍可访问的模块。会话结束时重置当前页，避免下一个管理员继承上一个账号的停留页面。
- **CSRF**：登录/`me` 返回的 `csrfToken` 仅保存在 API 客户端内存；`POST`/`PUT` 自动带 `X-CSRF-Token`，刷新页面后由 `/auth/me` 重新取得。
- **幂等提交**：`system.echo` 每次消息编辑生成新的 `Idempotency-Key`，网络失败重试时复用同一个 key；提交成功后清空表单并在成功横幅与列表中展示任务，随轮询更新为最终状态。
- **定时器清理**：任务页的 4 秒轮询在 `onBeforeUnmount` 中 `clearInterval`，并在卸载后丢弃迟到响应；组件测试验证卸载后不再请求。
- **错误展示**：登录、创建用户、调整角色、任务提交、列表加载均有 loading / error / empty / 403 状态；刷新失败时保留上一次成功数据并显示提示。

## 权限矩阵（内置角色）

| 角色 | 仪表盘 | 用户与角色 | 任务队列 | 审计日志 |
| --- | --- | --- | --- | --- |
| 超级管理员 `super_admin` | ✅ 查看 | ✅ 查看 + 管理 | ✅ 查看 + 提交 | ✅ 查看 |
| 数据管理员 / 规则管理员 / AI 运营管理员 | ✅ | — | — | ✅ |
| 只读审核人员 `reviewer` | ✅ | ✅ 只读 | ✅ 只读 | ✅ |

## 目录结构

```text
apps/admin/
├─ src/
│  ├─ api/            # fetch 客户端 + /admin 接口封装
│  ├─ components/     # 侧栏、顶栏、抽屉、状态徽标、分页、Toast 等
│  ├─ lib/            # 权限、任务状态、审计映射、表单/密码规则、格式化
│  ├─ pages/          # 登录、仪表盘、用户与角色、任务队列、审计日志
│  ├─ stores/         # 模块级 auth / toast 状态（无额外状态库）
│  ├─ styles/base.css # 设计令牌与全局基础样式
│  └─ test/           # Vitest 单元/组件测试
├─ e2e/               # 可选 Playwright 全链路冒烟脚本
├─ docs/              # 验证记录、E2E 结果与截图
├─ vite.config.ts     # dev 代理 + Vitest 配置
└─ tsconfig*.json     # 继承 ../../tsconfig.base.json，严格 TS
```

未新增任何依赖：未引入 vue-router（页面切换为 `App.vue` 内的状态切换）、未引入状态库、图标使用既有 `lucide-vue-next`。

## 测试

```bash
pnpm --filter @mingli/admin typecheck   # vue-tsc -b
pnpm --filter @mingli/admin test        # vitest run，14 个文件 / 168 个用例
pnpm --filter @mingli/admin build       # vue-tsc -b && vite build
```

覆盖范围：

- **错误解析与请求层**（`client.spec.ts`）：契约 envelope、缺字段/非 JSON/HTML/空体兜底、requestId（含 `X-Request-ID` 回退）、`credentials: include`、CSRF 仅写请求、204、401 全局处理与登录 401 隔离、网络失败、非 JSON 成功响应。
- **权限判断**（`permissions.spec.ts`）：精确匹配、缺省/空权限、manage 不等于 read、页面顺序、默认落地页、无模块账号。
- **任务状态与提交**（`tasks.spec.ts`、`TasksPage.spec.ts`）：5 种状态标签/tone、未知状态兜底、1–500 字（含 Unicode 码点与去空白）、幂等键、错误提示、4 秒轮询与卸载清理、403 空态、echo 提交/成功展示/列表刷新、超长校验、只读权限隐藏表单。
- **用户表单**（`userForm.spec.ts`）：邮箱、显示名、密码 12 字符 / 72 字节 / 字母数字 / 不含邮箱账号部分（含 4 字符以下豁免与 72 字节边界）、角色必选、payload 规范化、409 `last_super_admin` 与 422 提示。
- **审计映射与筛选**（`audit.spec.ts`、`AuditPage.spec.ts`）：34 个 R0/R1 动作中文映射、13 类资源标签、未知动作兜底、成功/失败结果、details 折叠格式化；动作/操作者/请求编号/日期范围输入校验（请求编号允许大小写并统一小写、拒绝空格/通配符/超 64 字符）、本地自然日到 UTC 边界的换算、筛选条件（含 `requestId`）传递给查询与分页、请求编号进入筛选摘要并在重置时清空、非法输入保留旧列表、422 错误可清除筛选重试。**审计导出**：`buildAuditExportUrl` 序列化已应用筛选（动作/资源/结果/操作者/请求编号/起止时间），组件测试断言导出通过同源下载触发、使用已应用筛选（URL 携带 requestId）、空结果时按钮禁用且不触发下载；请求编号精确/大小写不敏感/多动作请求/组合/导出同步、5000 上限、空/超限/非法 422、公式注入前缀与 `audit.exported` 由 Go API 测试覆盖；API 测试另断言响应头 `X-Content-SHA256` 等于响应体 SHA-256、`audit.exported` 的 details 记录 `sha256` 与 `bytes` 且与导出内容一致；浏览器 E2E 计算下载文件的 SHA-256 并展开 `audit.exported` 详情核对；运行栈实时验证了按 requestId 过滤导出 3 行。
- **规则与验证**（`RulesPage.spec.ts`，12 例）：列表/详情、审批门禁、验证运行、影响分析、退役/回滚、验证中心运行；当算法能力标记 `parametersConsumed=false` 时在规则列表、参数区和验证中心显示 R1 计算边界提示，标记为 `true` 时隐藏提示。**版本对比**：`ruleDiff` 按语义版本选取同 ruleKey 的上一版本，参数按结构比较（对象键序不敏感、数组顺序敏感），治理字段比较名称/模块/算法版本/适用范围/说明/引用数据集/影响字段，排除版本号、状态、生命周期时间与变更备注；详情抽屉在参数区下方显示“与上一版本对比”、新增/移除/修改标签及前后值；历史加载失败只显示警告并可重试，不阻塞当前版本的查看/审批；组件测试覆盖差异渲染、无更早版本、加载失败与重试，`versions(id)` 精确调用。浏览器 E2E 覆盖 1.0.4 对 1.0.1 的差异（`multiplier` 新增、`formula`/`note` 移除、治理字段变化）与 1.0.5 回滚草稿对 1.0.4 无参数/治理字段变化，并覆盖停用已发布版本（备注必填）与基于已停用版本起草回滚草稿（备注必填、参数复制、草稿未自动发布）。
- **基础资料影响分析**（`DataPage.spec.ts`、`dataApi.spec.ts`）：数据集影响接口归一化规则引用/模块/字段/历史边界；资料记录页按当前数据集展示“变更前影响分析”、`自动重算：否`、规则引用或空态、R1 历史结果引用不可统计；切换数据集刷新，影响加载失败不阻塞记录查看；导入预览响应中的 `dataImpact` 在确认写入前显示“变更前规则影响”；导入成功后选择新文件或回滚当前批次会清除旧的成功卡片；首次预览的过期判定不受服务端 `mapping` 键序影响。
- **数据变更联动**（`DataPage.spec.ts`）：记录创建与导入应用后同时重载数据集与来源，来源表“引用 N 条记录”随最新数据刷新；来源表单授权门禁、编码不可变与记录停用/启用操作由组件测试与浏览器 E2E 共同覆盖。
- **导入模板**（`DataPage.spec.ts`、`dataApi.spec.ts`）：导入面板按当前数据集通过同源 GET 下载 CSV/XLSX 模板（仅表头与字段说明，不预置数据），只读账号不显示模板入口；浏览器 E2E 校验下载内容，并验证未填写的空模板被后端以 `422 empty_file` 拒绝。
- **导入错误行/跳过行报告**（`dataCenter.spec.ts`、`DataPage.spec.ts`）：预览错误行与批次跳过行可下载 CSV（`row,key,column,field,code,message`，一行错误一条记录，含记录键、列、字段、错误码与信息）；`dataCenter.spec.ts` 覆盖表头/行内容、缺省字段留空、逗号/引号/换行转义、`= + - @`、Tab、CR 公式前缀加 `'` 防护，以及 UTC 文件名与数据集名清理；`DataPage.spec.ts` 断言预览下载与批次跳过行下载均由已加载数据生成、不额外调用 API，且 `dataApi` 归一化保留错误行的 `key`；浏览器 E2E 真实下载两个 CSV 并核对错误条数、行号、记录键与字段。
- **记录版本字段差异**（`dataCenter.spec.ts`、`DataPage.spec.ts`）：记录详情按不可变版本历史显示与上一版本的字段级差异（新增/修改/删除、对象键序不敏感、数组顺序敏感），可展开查看前后值；仅用于展示，不改写任何历史 payload。
- **格式化与头像**（`format.spec.ts`）：中文/英文缩写、时间、数字、短 ID、空值。
- **控制台外壳**（`App.spec.ts`）：没有任何可读模块的管理员看到无权限空态、侧栏无入口，并且仍可通过退出按钮回到登录页。

## 可选 E2E

`e2e/e2e_smoke.py` 使用本机 Python Playwright 驱动无头 Chromium，对真实 API + worker + Vite 做 34 项检查并截图。它**不属于** `pnpm test`，也不在 `package.json` 中新增依赖。

R1 浏览器验收脚本（`r1_admin_e2e.py`、`r1_record_form_e2e.py`、`r1_record_review_e2e.py`）与用户端 `apps/web/e2e/r1_ui_e2e.py` 已接入 GitHub Actions 的 `compose-smoke` 作业；主流程 39 步，含导入模板下载/空模板拒绝、浏览器内上传 CSV→预览（校验与 `dataImpact`）→错误行拦截/勾选跳过/忽略映射→重新预览→确认导入→批次详情回滚、预览错误行报告与批次跳过行报告下载（CSV，核对错误条数、行号、记录键与字段）、JSON/XLSX 上传预览（仅预览不写库）、CSV/JSON/XLSX 导出下载、来源引用计数刷新、来源授权门禁/创建/编辑、记录停用/启用与版本差异、记录审核驳回后重新提交、规则版本差异对比（1.0.4 对 1.0.1 参数与治理字段、1.0.5 对 1.0.4 无变化）、规则停用与基于已停用版本起草回滚草稿、审计请求编号精确筛选（首行编号大写输入命中 1/47、逐行 requestId 一致、重置恢复）、审计 CSV 导出（未筛选 47 行与页面总数一致、11 列表头）、下载文件 SHA-256/字节数与 `audit.exported` 详情核对，截图 27 张；详见 [管理端 R1 验证记录](docs/r1-verification.md)。脚本生成合成 XLSX 需要 Python `openpyxl`（CI 固定 `openpyxl==3.1.5`）。

```bash
# 1) 启动 API（示例）
DB_DRIVER=sqlite DATABASE_DSN=.work/admin-dev.db HTTP_ADDR=127.0.0.1:8080 BCRYPT_COST=4 \
BOOTSTRAP_ADMIN_EMAIL=root@example.test BOOTSTRAP_ADMIN_PASSWORD='StrongPassw0rd-2026!' go run ./cmd/api
# 2) 启动 worker（同一数据库）
DB_DRIVER=sqlite DATABASE_DSN=.work/admin-dev.db WORKER_POLL_INTERVAL=200ms go run ./cmd/worker
# 3) 启动前端
pnpm --filter @mingli/admin dev
# 4) 运行
python apps/admin/e2e/e2e_smoke.py
```

Windows PowerShell 可先执行 `$env:PYTHONIOENCODING='utf-8'` 以避免控制台中文乱码；脚本依赖本机已安装 Playwright 及其 Chromium。

可用 `ADMIN_E2E_BASE_URL`、`ADMIN_E2E_EMAIL`、`ADMIN_E2E_PASSWORD` 覆盖默认的本地地址/管理员账号。脚本会向开发数据库写入一个一次性 reviewer 账号，并生成 [`docs/e2e-results.json`](docs/e2e-results.json) 与 [`docs/screenshots/`](docs/screenshots/)。

最近一次验证结果与截图见 [docs/verification.md](docs/verification.md)。

## 已知限制

- **无路由**：按约束不引入 `vue-router`，模块切换是 `App.vue` 的内存状态；硬刷新会回到默认页（仪表盘，或当前账号可访问的第一个模块），浏览器前进/后退不切换模块，也不支持深链。
- **用户管理范围**：R0 后端未提供禁用/删除/重置密码接口，因此前端只实现列表、创建、角色调整；创建后的初始密码不会再次显示；用户列表无搜索/筛选（每页 20 条）。
- **角色目录只读**：角色来自后端内置定义，仅供勾选；不支持新建或编辑角色本身。
- **任务能力**：只支持提交 `system.echo`；不支持取消/重试/手动触发 worker（R0 接口未提供）。任务页每 4 秒轮询，后台标签页可能被浏览器节流；离开页面即停止。
- **审计**：只读、手动刷新；支持动作代码/操作者包含、资源类型/结果/请求编号精确、本机自然日日期范围筛选，每页 50 条；支持按已应用筛选导出 CSV（最多 5000 条，空/超限/非法返回 422，导出写 `audit.exported`，details 记录 `sha256`/`bytes` 且响应头 `X-Content-SHA256` 同值）；超长 details 在折叠行内以滚动 `pre` 展示。
- **统计一致性**：仪表盘数字来自单次 `/overview` 响应，不同指标之间存在秒级时间差；本页不自动轮询，需手动刷新。
- **E2E 脚本**：依赖本机 Python Playwright（非 pnpm 依赖），且会写入开发库；生产环境不应直接运行。
- **语言与终端**：界面文案仅简体中文；控制台日志为英文，便于定位。
