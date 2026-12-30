# 综合命理与占星平台 · R0 桌面端（Wails 3）

> **R0 技术验证，不是正式命理/占星业务。** 桌面端只验证 Wails 3 外壳、Go 本地服务、SQLite 诊断记录与根 Go 核心版本复用。左侧八字、占星、姓名、合盘、运势均为 R2/R4 规划占位，已禁用；不会计算或展示任何命理/占星结果。

![工程底座 · 1280×820](docs/screenshots/dashboard-1280.png)

## 技术栈

| 层 | 选型 |
| --- | --- |
| 桌面外壳 | Wails v3.2.0（Windows WebView2，内嵌 `frontend/dist`） |
| 桌面前端 | Vue 3.5、TypeScript 5.9、Vite 8、`@wailsio/runtime` 3.2.0、`lucide-vue-next` |
| 本地服务 | Go 1.26.12（`go.mod` 固定 `go 1.26.12`，最终 exe 由 go1.26.12 构建） |
| 数据库 | `modernc.org/sqlite` v1.64.0（纯 Go，SQLite WAL） |
| 核心复用 | 通过 `replace mingli.local/platform => ../..` 引用根模块 `pkg/core/samplecalc` 的 `AlgorithmVersion` / `RuleVersion` |

## 目录

```text
apps/desktop/
├─ main.go                  Wails 应用/窗口/嵌入资源/生命周期
├─ service.go               PlatformService：Status / RecordCheck / ListChecks
├─ store.go                 SQLite 打开、迁移、校验、UUID、查询
├─ store_test.go            存储层测试（迁移幂等、并发、排序、上限…）
├─ service_test.go          服务层测试（核心版本复用、降级恢复、JSON 字段…）
├─ Taskfile.yml             Wails 构建任务（APP_NAME=mingli-desktop，默认 pnpm）
├─ build/                   Wails 原生构建资产（Windows/macOS/Linux/iOS/Android、图标、NSIS）
├─ frontend/
│  ├─ src/App.vue           工作台外壳：状态、诊断输入、历史、降级页
│  ├─ src/components/       侧栏、顶栏、状态卡、诊断面板、降级页、骨架屏
│  ├─ src/lib/platform.ts   仅通过生成的 PlatformService 绑定调用 Go
│  ├─ bindings/             wails3 generate bindings 产物（git 忽略）
│  └─ dist/                 Vite 产物（git 忽略，被 go:embed 嵌入）
├─ docs/                    验证记录与无头浏览器截图
└─ bin/mingli-desktop.exe   构建产物（git 忽略）
```

## 已实现能力

- **窗口**：标题“综合命理与占星平台”，1280×820，最小 980×680，暖纸色背景（`#F4EFE3`），适配 WebView2。
- **应用元数据**：`build/config.yml` 公司“明理平台”、产品“综合命理与占星平台”、标识 `com.mingli.platform`、版本 `0.1.0`、描述与版权；`wails3 update build-assets` 已同步到 `build/` 资产；exe 的 ProductName / CompanyName / FileVersion / LegalCopyright 均已核对。
- **图标**：自制印章风格图标（`build/appicon.png`，生成脚本 `build/appicon-source.py`），已生成 `.ico` / `.icns` / Linux PNG。
- **页面**：左导航“工程底座”选中，八字/占星/姓名/合盘/运势带 R2/R4 且禁用；顶部离线绿点、“本地模式”、版本；状态卡展示 SQLite 路径、schema、核心算法版本、规则版本、记录数、离线模式、本地时间；R0 说明横幅；诊断输入（1–80 字、计数、快捷填入、Ctrl+Enter）；历史表；刷新；降级错误页。
- **降级**：Go 数据库打不开或绑定不可用时，窗口仍打开并显示“无法连接本地服务”及可重试按钮，不白屏；数据库修复后服务会重新打开 SQLite。
- **响应窄窗**：≤1180px 诊断区改为单列；≤1080px 元信息两列、侧栏收窄；≤860px 侧栏收成图标栏（浏览器预览兜底）。

## Wails 绑定

`PlatformService` 是唯一绑定服务，仅暴露三个方法：

| 方法 | 返回 | 说明 |
| --- | --- | --- |
| `Status()` | `Status` | `appVersion`、`schemaVersion`、`algorithmVersion`、`ruleVersion`、`localDatabasePath`、`diagnosticCount`、`offlineMode=true`、`localTime`（RFC3339） |
| `RecordCheck(note)` | `CheckRecord` | `strings.TrimSpace` 后校验 1–80 个 Unicode 字符；`crypto/rand` 生成 UUID v4；写入后返回 `id/note/createdAt` |
| `ListChecks(limit)` | `[]CheckRecord` | `limit<=0` 默认 50，超过 50 截到 50；`created_at DESC, rowid DESC`；空结果返回非 nil 空切片 |

生成产物位于 `frontend/bindings/mingli.local/platform/apps/desktop/`：`platformservice.ts`、`models.ts`、`index.ts`。`src/lib/platform.ts` 直接导入这些带类型的绑定（`Call.ByID`），没有手写 RPC，也没有 `fetch`/HTTP 调用。绑定目录按根 `.gitignore` 不提交，`wails3 build` 的 `generate:bindings` 任务会自动重建。

## 本地数据与校验

- **路径**：优先环境变量 `MINGLI_DESKTOP_DB`；否则 `os.UserConfigDir()/mingli-platform/desktop.db`（Windows 为 `%AppData%\mingli-platform\desktop.db`）。自动创建父目录。
- **WebView2 数据**：默认 `os.UserConfigDir()/mingli-platform/webview2`，可用 `MINGLI_DESKTOP_WEBVIEW_DIR` 覆盖；不占用 exe 同名目录。
- **Schema v1**：`local_diagnostics(id TEXT PRIMARY KEY, note TEXT NOT NULL, created_at TEXT NOT NULL)`、`local_meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)`、`idx_local_diagnostics_created_at` 索引；`local_meta.schema_version='1'` 并同步 `PRAGMA user_version=1`。
- **迁移**：启动时以 `BEGIN IMMEDIATE` 执行幂等 DDL；若数据库记录的 schema 版本与程序不一致（如被更新版本写入），拒绝打开并报错，不静默改写。
- **SQLite 参数**：每个连接通过 DSN 设置 `busy_timeout(5000)`、`foreign_keys(1)`、`journal_mode(WAL)`、`synchronous(NORMAL)`、`_txlock=immediate`；进程内 `MaxOpenConns(1)` 串行化写入，外部进程锁由 busy_timeout + WAL 处理。
- **时间**：`created_at` 为定宽 UTC RFC3339 纳秒（`2006-01-02T15:04:05.000000000Z`），保证 SQLite 字典序 = 时间序；前端转本地时间显示。
- **错误**：所有行查询 `defer rows.Close()` 并检查 `rows.Err()`；校验错误（空/超长）直接回传用户可读信息，其余错误包装后返回；UI 不用 `alert`，以内联错误/降级页呈现。

## 构建与运行

前置：Go（≥1.26.12，与根 `go.mod` 一致）、Node 24+、**与根 `package.json` 的 `packageManager` 一致的 pnpm（当前 `pnpm@12.31.0`）**、Wails3 CLI v3.2.0、Windows WebView2 Runtime。依赖已由根 `pnpm install` 安装。

```powershell
cd apps/desktop

# 测试（Go 1.26.12）
go vet .
go test -count=1 ./...

# 绑定（wails3 build 会自动执行；也可单独运行）
wails3 generate bindings -ts -i -clean=true

# 构建：生成绑定 → Vite 构建 → 生成图标/资源 → 生成 exe
wails3 build
# 产物：bin/mingli-desktop.exe

# 运行（默认数据库在用户配置目录）
.\bin\mingli-desktop.exe
# 或：wails3 run

# 隔离冒烟（不污染真实用户数据）
$env:MINGLI_DESKTOP_DB = "$PWD\.tmp\smoke\desktop.db"
$env:MINGLI_DESKTOP_WEBVIEW_DIR = "$PWD\.tmp\smoke\webview2"
.\bin\mingli-desktop.exe
```

- 不要求 NSIS；`wails3 build` 只产出 exe 即可。`wails3 package` 需要 makensis，未验证。
- 根 `Taskfile.yml` 中的 `APP_NAME` 已设为 `mingli-desktop`、`PACKAGE_MANAGER` 默认 `pnpm`；仍保留 Wails 自带 build/package/run/dev/build:server 等任务及全平台 `build/` 资产。
- 构建日志里 `"uname"/"tail" not found` 是 Windows 上 Wails task 对可选 Unix 工具的探测告警，不影响退出码与产物。

### 环境备注

- 根 `go.mod` 由其他成员在验证期间升级到 `go 1.26.12`；`apps/desktop/go.mod` 已对齐 `go 1.26.12`（最终 exe `go version -m` 显示 `go1.26.12`）。`go mod tidy` 会把与 `go` 指令相同的 `toolchain` 行视为冗余而移除（根 `go.mod` 亦无该行），故本模块保持 tidy 规范化结果；实际工具链为 go1.26.12。
- 本机 nvm-desktop 的 `pnpm` shim 在根 `packageManager` 改为 `pnpm@12.31.0` 后无法定位对应版本；验证时用 DSH 运行时自带的 pnpm 12.31.0 加入 PATH 完成构建。这是本机工具链环境问题，项目本身不依赖该 shim。
- 应用运行时不打开任何网络端口：资源由 Wails 内嵌文件服务器提供，绑定调用走 WebView2 内部消息。构建期 Vite dev server 仅用于 `wails3 dev`，生产 exe 不启动。

## 安全边界（R0）

- 仅本地：不监听端口、不发网络请求、不调用 AI、不读取任何 profile/命理数据（R0 不存在此类数据）。
- 日志只输出启动/数据库错误文本，不记录诊断备注内容；默认数据库与 WebView2 数据都在本机用户目录。
- 前端仅调用生成的绑定；所有校验（trim、1–80 字符）在 Go 端二次执行。

## 验证记录

详见 [docs/R0-VERIFICATION.md](docs/R0-VERIFICATION.md)。

- `go vet .`、`go test -count=1 ./...`：通过（19 个顶层测试函数，含表驱动子用例）。
- `wails3 generate bindings`：1 Service / 3 Methods / 2 Models。
- `wails3 build`：exit 0；`bin/mingli-desktop.exe` 14,364,160 字节，SHA-256 `C33AF5DE…09901A81`，由 go1.26.12 构建；根 `go.mod` / `go.sum` / `pnpm-lock.yaml` / `package.json` 在构建前后哈希一致（未被本次构建修改）。
- 启动冒烟：最终 exe 在隔离数据库/WebView 目录下启动，主窗口标题“综合命理与占星平台”，进程 Responding，SQLite 文件与 WebView2 环境创建成功；验证后已结束进程并清理临时目录。
- 无头界面校验：用 Edge headless + mock Wails runtime 驱动最终 `frontend/dist`，29/29 项通过（含 81 字超限拦截、trim、写入回读、刷新、降级页、980 宽无横向溢出）。
- 截图 [dashboard-1280.png](docs/screenshots/dashboard-1280.png)、[dashboard-980.png](docs/screenshots/dashboard-980.png)、[dashboard-980-scrolled.png](docs/screenshots/dashboard-980-scrolled.png)、[fallback-1280.png](docs/screenshots/fallback-1280.png) 来自无头浏览器 + mock 传输层（不是真实 Go 进程的窗口截图）；真实 exe 已另行完成启动冒烟。

## 已知限制

- R0 仅技术验证；所有命理/占星业务、真实个人资料、网络/同步、AI 均不在范围，后续模块为禁用占位。
- 真实桌面窗口截图未取得：本委派会话的 CUA 应用审批不可用（`APP_APPROVAL_UNAVAILABLE`），且根任务要求不使用 CUA；因此视觉复核使用无头浏览器 + mock 传输层，真实 exe 以进程/窗口标题/数据库/WebView2 启动结果验证。
- 未构建 NSIS/MSIX 安装包，未在 macOS/Linux 上做运行验证（保留了其 Wails 构建资产）。
- 最小窗口 980×680 下诊断区改为纵向堆叠，需要滚动查看历史（顶部状态与刷新按钮仍首屏可见）；1280×820 下表单与提交按钮完整可见。
- 数据库并发策略面向单实例桌面使用；多实例同时写同一文件依赖 SQLite WAL + busy_timeout，未做多进程压力测试。
