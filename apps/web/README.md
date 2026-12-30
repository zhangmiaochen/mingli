# @mingli/web · 用户端（R1 基础数据与历法底座）

综合命理与占星平台的用户端 Web。**当前运行阶段：R1 基础数据与计算底座**——已开放登录、会话恢复、加密人物档案、出生信息版本、历法预览、家庭分享，以及 R0 工程验证样例；八字、紫微、占星、姓名、合盘、运势等业务模块尚未开放，导航中置灰并标注 R2 / R4 阶段，不提供任何伪造结果。

> 工程验证页的 `result = value * 3 + 7` 是**技术验证样例**，用于验证“输入快照 → 版本化计算 → 结果记录 → 历史读取”的链路，不属于命理 / 占星业务。

## 运行

需要在仓库根目录安装依赖（不要为本应用新增依赖）：

```bash
pnpm install
# 先启动 Go API（默认 http://127.0.0.1:8080），再启动用户端：
pnpm --filter @mingli/web dev
# 打开 http://127.0.0.1:5173/
```

Vite 默认把 `/api` 与 `/healthz` 代理到 `http://127.0.0.1:8080`，可用 `VITE_API_TARGET` 指向隔离验证端口（不会改变生产环境的同源 `/api`）。生产环境由 Nginx 同源转发（见 `deploy/nginx/web.conf`），因此前端只使用相对路径 `/api/v1`。

管理员账号由管理员创建，没有注册入口。本地联调可使用后端的 `BOOTSTRAP_ADMIN_EMAIL` / `BOOTSTRAP_ADMIN_PASSWORD` 账号。

```bash
pnpm --filter @mingli/web typecheck   # vue-tsc -b
pnpm --filter @mingli/web build       # vue-tsc -b && vite build，产物在 apps/web/dist
pnpm --filter @mingli/web test        # Vitest + jsdom，不依赖后端
```

## 页面与路由

使用轻量 hash 路由（`src/router.ts`），不需要服务端路由回退：

| 地址 | 说明 |
| --- | --- |
| `#/login` | 登录页；`?redirect=%2Fverify` 用于从工程验证页过期后回跳 |
| `#/overview` | 总览：当前用户 / 角色、R1 范围、会话与纯计算独立性说明、R0–R5 阶段路线 |
| `#/profiles` | 人物档案列表：本人拥有与共享给我的档案、访问级别与出生摘要 |
| `#/profiles/new` | 新建档案：识别信息、出生信息、可选地点坐标与历法预览 |
| `#/profiles/:id` | 档案详情：当前出生版本、历法结果、历史版本、所有者共享管理、编辑/删除 |
| `#/profiles/:id/edit` | 打开详情页的识别信息编辑状态 |
| `#/verify` | 工程验证：技术样例表单、结果（result / 算法版本 / 规则版本 / 输入摘要）、历史记录 |

未登录访问受保护页面会被送回登录；会话过期（任意受保护接口返回 401）会被送回登录并显示提示，登录后回到工程验证或总览。

## 会话与安全

- 登录：`POST /api/v1/auth/login` → `{ user, csrfToken }`，后端设置 `HttpOnly` Cookie `mingli_session`。
- 会话恢复：`App.vue` 挂载时调用 `GET /api/v1/auth/me`。确认之前只渲染启动屏，不会闪现登录表单，也不会提前渲染工作台；401 视为访客，其他失败进入可重试的错误屏。
- CSRF：`csrfToken` 只保存在内存（`src/stores/auth.ts`），**不写入 `localStorage` / `sessionStorage`**；页面刷新后通过 `/auth/me` 重新获取。`POST /auth/logout`、样例写入及档案创建/修改/版本/分享/删除由统一封装附加 `X-CSRF-Token`；无状态历法预览不携带。
- 统一请求封装：`src/api/http.ts` 固定 `credentials: 'include'`，解析 `{ error: { code, message, requestId } }` 错误信封，非 JSON / 非中文消息回退为中文提示，401 通知 store 清理会话，并支持超时与服务端不可达提示。
- 登出：需要 CSRF；失败时保留本地会话，在顶部显示可重试的错误与请求编号；401 视为会话已失效。
- 运行时的响应解析在 `src/api/parsers.ts` 做最小校验，字段缺失/类型异常时给出中文错误而不是崩溃。

## 工程验证样例

- `value` 为整数，范围 `−1,000,000 ~ 1,000,000`（与 `pkg/core/samplecalc` 一致；支持全角数字 / 负号输入）。
- `note` 可空，提交前去除首尾空白，最多 200 个 Unicode 字符（按 code point 计数，对应 Go rune）。
- 提交成功后展示 `result`、`formula`、`algorithmVersion`、`ruleVersion`、完整 `inputDigest`、输入快照、记录时间与编号，并刷新历史。
- 历史每页 8 条，按时间倒序、仅当前账号；支持刷新、加载更多、空态与错误重试。过期响应通过 generation token 丢弃，避免覆盖新结果。

## R1 人物档案与历法

- 列表只显示本人拥有或被共享的档案；未授权或已删除档案按不存在处理。访问级别分为所有者、可编辑、仅查看。
- 新建与新增版本使用 `BirthForm`：公历/农历与闰月、五种时间准确度（精确/约数/仅时辰/范围/未知）、IANA 时区、可选经纬度成对输入、地点与坐标来源、时区确认标记。
- 选择未知时不出生时间控件；切换准确度会清除不适用字段，提交时按选定准确度重建载荷，旧时刻不会泄漏。
- 历法预览调用 `POST /calendar/convert`，展示公历、农历、干支、精确时刻/时区偏移/DST/儒略日（仅 exact）、节气和 warnings；非精确输入不展示伪造的 UTC 或时柱，错误 422 原样展示后端中文校验信息。
- 详情页展示当前版本与不可变历史；修改识别信息只 PATCH 元数据，修改出生信息必须新增版本。所有者可分享/撤销/删除；可编辑共享可改元数据与新增版本；仅查看无写入口，服务端也会独立校验。
- 出生版本保存时服务端固化加密历法结果快照与算法/规则版本；详情优先展示该快照，展开历史版本可看到该版本的结果快照与规则版本，规则升级不重算旧版本。升级前的旧行仍可兼容读取，但不伪称已记录版本。
- 当后端返回 `503 profile_encryption_unavailable` 时显示明确错误，不降级为明文或静默成功。

## 设计系统与 PWA 基座

- 视觉：宣纸暖色 + 墨蓝 + 朱砂，衬线中文标题、细线框、克制的轨道纹样；无紫色星空、无外部字体或图片依赖。图标来自 `lucide-vue-next`。
- 设计变量：`src/styles/tokens.css`；公共控件与无障碍基础：`src/styles/base.css`。所有视图 / 卡片样式为组件 scoped。
- 响应式：桌面 1280 分屏 / 侧栏，移动端 390 抽屉导航；在 320 宽度也做了基础适配；支持 `prefers-reduced-motion`。
- 无障碍：语义地标（`aside` / `nav` / `header` / `main` / `footer` / `table`）、跳转主内容链接（不改变 hash 路由）、表单 label 与 `aria-describedby` / `aria-invalid`、错误 `role="alert"`、抽屉 `role="dialog"` + 焦点陷阱 + Esc 关闭 + 焦点归位。
- PWA：`public/manifest.webmanifest`、`favicon.svg`、`favicon.ico`、192 / 512 / maskable / apple-touch 图标，`index.html` 声明 manifest 与 theme-color。**R0 不注册 Service Worker，不宣称离线可用。**
- 图标由 `scripts/generate_icons.py` 生成（需要 Pillow，仅开发时重新生成用；产物已提交）。

## 目录

```
src/
  api/          http 封装、auth / sampleCalculations / profiles 请求、响应解析
  components/   BrandMark、CelestialChart、StageSeal、AppShell、BirthForm、CalendarSummary
  composables/  useSampleHistory
  data/         规划模块、阶段路线、R1 范围与计算边界文案
  lib/          errors / format / validation / profileValidation / profileFormat
  stores/       auth（会话、CSRF、notice、登出状态）
  styles/       tokens.css、base.css
  test/         Vitest 用例与测试辅助
  views/        LoginView、OverviewView、VerifyView、ProfilesView、ProfileCreateView、ProfileDetailView
  App.vue       启动 / 会话恢复 / 错误屏 / 路由守卫
  router.ts     hash 路由
```

真实浏览器 E2E 脚本位于 `e2e/r1_ui_e2e.py`，在 Docker/PostgreSQL 栈上覆盖建档、历法预览、不可变版本、只读分享、本人导出与删除；结果写入 `docs/r1-e2e-results.json` 与 `docs/screenshots/r1-*.png`，并接入 CI `compose-smoke` 作业。

## 测试

`src/test/` 下 18 个测试文件（155 个用例）覆盖：

- HTTP 错误信封解析（含非 JSON / 非中文 / 缺字段）、`credentials: 'include'`、CSRF 头、超时、网络错误、401 处理与跳过；
- auth / sample API 的请求构造、响应解析与非法响应；
- 样例输入与登录表单校验（边界值、全角、emoji 计数、200 字符）；
- 会话恢复 / 登录 / 登出失败重试 / 401 清理、不写浏览器存储；
- 登录页密码显隐、校验、loading、错误与请求编号；
- 工程验证页表单提交、结果字段、历史空态 / 错误 / 重试 / 加载更多 / 刷新失败保留旧数据 / 复制摘要；
- 应用壳禁用模块与阶段标记、抽屉焦点、退出登录、概览阶段与 CTA、App 会话恢复无闪烁与重定向。
- 档案/历法字段与权限：未知时间不泄漏默认时刻、精确/约数/范围/时辰载荷裁剪、坐标成对与范围、分享表单；档案列表空态/错误/访问徽标；详情页只读与所有者操作差异；BirthForm 历法预览与未知时间不生成 UTC/时柱；档案 API 的 CSRF、路径编码和错误信封。
- 本人数据导出：`GET /me/export` 附件下载（Cookie、服务端文件名、错误信封、401 会话处理、非 JSON 与不安全文件名回退）；档案页按钮、范围说明、成功与失败提示。

单元/组件测试全部使用 mock，不依赖真实后端；`e2e/r1_ui_e2e.py` 使用本机 Python Playwright 在真实 Docker/PostgreSQL 栈上验证全链路，不纳入 `pnpm test`。本地运行：

```bash
# 先启动五服务 Docker 栈（见根 README）
R1_E2E_WEB=http://127.0.0.1:13000 R1_E2E_API=http://127.0.0.1:18081 \
  python apps/web/e2e/r1_ui_e2e.py
```

脚本创建一个合成只读成员与一条合成档案，验证完成后删除该档案；需要干净栈或至少没有同名 `浏览器验收档案`。

## 已知限制（R1）

- 没有注册、找回密码、修改密码、个人资料编辑；账号由管理员创建。
- 业务模块未开放；置灰项不可点击，不展示虚构结果。
- `value` 仅接受整数（后端样例契约为 `int`），不接受小数 / 科学计数法；结果使用千分位展示。
- 路由为自研 hash 路由（无 `vue-router` 依赖）；未知 hash 回退到总览。
- 历史没有删除 / 详情路由；“加载更多”按 offset 增量加载。
- 复制输入摘要依赖 `navigator.clipboard`；不可用时提示手动复制。
- PWA 仅 manifest + 图标，没有 Service Worker / 离线缓存 / 推送（R5 范围）。
- 侧栏版本号 `Web 0.1.0` 为静态文案，与 `package.json` 保持一致，升级时需同步。
- 人物档案当前无搜索/排序/分页控件；共享仅面向已有注册用户，不支持匿名链接；所有者撤销分享后立即失效。
- “导出我的数据”仅导出本人**拥有**的档案及全部出生版本/历法快照、已授予的分享关系和本人工程记录，不包含共享给本人的档案；导出文件是明文 JSON，浏览器下载后由用户自行保管；受管备份副本与 D-10 的删除/保留生命周期仍未实现，不能以本导出替代。
- 后端未配置 `DATA_ENCRYPTION_KEY` 时档案功能不可用（R0 工程验证仍可用）；个人资料加密密钥轮换尚未实现。
- 地支/干支结果中的年/月/日/时按 `lunar-calendar-v1` 基线展示，不是 R2 八字流派规则；权威命理/占星业务模块仍待 R2/R4。
- 基础资料中心、命理/占星业务、后台导入回滚与桌面离线档案属后续 R1 批次，不在本用户端完成范围内。
