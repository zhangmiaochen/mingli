# R0 桌面端验证记录

验证日期：2026-12-30（Asia/Shanghai）
工作目录：`apps/desktop`
模块：`mingli.local/platform/apps/desktop`（`replace mingli.local/platform => ../..`）
结论：**R0 交付通过** —— Go 测试、绑定生成、Wails 构建、最终 exe 启动冒烟、无头界面校验均已完成。真实桌面窗口截图因委派会话无法获得 CUA 审批而未采集（根任务要求不使用 CUA），视觉证据来自无头 Edge + mock Wails 传输层。

## 1. 环境

| 项 | 值 |
| --- | --- |
| OS | Windows x64 |
| Go（最终） | go1.26.12（`go version` 与 `go version -m bin/mingli-desktop.exe` 均确认） |
| Wails CLI | v3.2.0 |
| Node / pnpm | v25.8.1 / 12.31.0（根 `packageManager` 为 `pnpm@12.31.0`） |
| WebView2 Runtime | 159.0.4402.78 |
| SQLite 驱动 | `modernc.org/sqlite` v1.64.0（纯 Go） |
| 无头浏览器（仅视觉 QA） | Microsoft Edge 159，headless=new |
| 根模块 | `mingli.local/platform`，`go 1.26.12` |

说明：验证期间根 `go.mod` 被其他成员从 1.26.0 依次升级到 1.26.2 / 1.26.4 / 1.26.12；`apps/desktop/go.mod` 每次都跟随，最终为 `go 1.26.12`。`go mod tidy` 会移除与 `go` 指令相同的 `toolchain` 行，所以最终文件与根 `go.mod` 一样只保留 `go 1.26.12`；构建实际使用的工具链为 go1.26.12。

本机 nvm-desktop 的 `pnpm` shim 在根 `packageManager` 改为 `pnpm@12.31.0` 后报 `command not found: "pnpm"`；构建时把 DSH 运行时自带的 pnpm 12.31.0 置于 PATH 首位（临时 shim），并以 `CI=true` 运行以启用 frozen-lockfile，避免改写根锁文件。该 shim 已随临时目录删除，不属于交付物。

## 2. Go 质量门禁

```text
$ cd apps/desktop
$ go vet .
(exit 0)
$ go test -count=1 ./...
ok      mingli.local/platform/apps/desktop       1.379s
?       mingli.local/platform/apps/desktop/build/android/scripts/deps  [no test files]
?       mingli.local/platform/apps/desktop/build/ios                   [no test files]
?       mingli.local/platform/apps/desktop/build/ios/scripts/deps      [no test files]
(exit 0)
```

19 个顶层测试函数（另有表驱动子用例）：

- 存储层：`TestNormalizeNote`、`TestNormalizeListLimit`、`TestDefaultDatabasePath`、`TestOpenStoreCreatesDirectoryAndSchema`、`TestOpenStoreRejectsEmptyPath`、`TestRecordCheckTrimsAndStores`、`TestRecordCheckValidation`、`TestListChecksOrderingAndLimits`、`TestListChecksEmptyReturnsEmptySlice`、`TestOpenStoreIsIdempotent`、`TestOpenStoreRefusesNewerSchemaVersion`、`TestRecordCheckConcurrentWrites`、`TestNewRecordIDIsUniqueV4`、`TestStoreDoubleCloseIsSafe`。
- 服务层：`TestServiceStatusUsesSharedCoreVersions`、`TestServiceRecordAndListFlow`、`TestServiceDegradesThenRecovers`、`TestServiceReopensAfterShutdown`、`TestStatusJSONFieldNames`。

覆盖点：

| 要求 | 证据 |
| --- | --- |
| 空备注 / 纯空白 / trim / 80–81 字边界 / Unicode 字符计数 | `TestNormalizeNote`（含全角空格、80 个汉字通过、81 个汉字拒绝、非法 UTF-8） |
| 写入并读取 | `TestRecordCheckTrimsAndStores`（trim 入库、UUID v4、UTC RFC3339 时间、回读一致、计数） |
| 路径与迁移幂等 | `TestOpenStoreCreatesDirectoryAndSchema`（含空格与中文的嵌套路径、自动建目录、两表、索引、`foreign_keys=1`、`busy_timeout=5000`、`journal_mode=wal`、`user_version=1`）、`TestOpenStoreIsIdempotent`（关闭后重开数据保留、schema_version 不重复）、`TestOpenStoreRefusesNewerSchemaVersion`（拒绝 `999` 版本） |
| 默认/上限 50 与排序 | `TestListChecksOrderingAndLimits`（4 条纳秒级时间排序、limit 2、55 条时 0/-1/50/100 都返回 50 条；定宽 UTC 时间保证小数位长度不破坏字典序） |
| 并发写入 | `TestRecordCheckConcurrentWrites`（20 goroutine × 3 次，全部成功、计数 60、返回 50 条无重复 ID） |
| Go 核心版本复用 | `TestServiceStatusUsesSharedCoreVersions` 直接与 `samplecalc.AlgorithmVersion` / `samplecalc.RuleVersion` 比较 |
| 降级与恢复 | `TestServiceDegradesThenRecovers`（父路径是普通文件 → Status/RecordCheck/ListChecks 均报错；改正 `MINGLI_DESKTOP_DB` 后同一 service 恢复） |
| JSON 契约 | `TestStatusJSONFieldNames` 断言 8 个 Status 键与 3 个 CheckRecord 键 |

## 3. 绑定生成

```text
$ wails3 generate bindings -f '-tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui"' -clean=true -ts -i
Wails v3.2.0 › Generate Bindings
 INFO  Processed: 268 Packages, 1 Service, 3 Methods, 0 Enums, 2 Models, 0 Events in 7.0086858s.
 INFO  Output directory: ...\apps\desktop\frontend\bindings
```

产物（`frontend/bindings/`，按根 `.gitignore` 不提交，构建时重建）：

```text
frontend/bindings/mingli.local/platform/apps/desktop/index.ts             268 B
frontend/bindings/mingli.local/platform/apps/desktop/models.ts            681 B
frontend/bindings/mingli.local/platform/apps/desktop/platformservice.ts  1587 B
frontend/bindings/events/index.ts                                          251 B
frontend/bindings/github.com/wailsapp/wails/v3/internal/eventcreate.ts    304 B
frontend/bindings/github.com/wailsapp/wails/v3/internal/eventdata.d.ts    113 B
```

`platformservice.ts` 生成三个按 ID 调用的函数：`Status` → `Call.ByID(1973676460)`、`RecordCheck` → `Call.ByID(3539781513)`、`ListChecks` → `Call.ByID(4294770599)`；`models.ts` 导出 `Status` 与 `CheckRecord` 接口（键与 Go JSON tag 一致）。`src/lib/platform.ts` 直接导入该绑定目录，无手写 RPC、无 `fetch`。

## 4. Wails 构建（最终）

```text
$ wails3 build            # go1.26.12
task: [windows:common:go:mod:tidy] go mod tidy
task: Task "windows:common:generate:icons" is up to date
task: [windows:common:generate:bindings] wails3 generate bindings ...
Wails v3.2.0 › Generate Bindings ... 1 Service, 3 Methods, 2 Models
task: [windows:common:install:frontend:deps:pnpm] pnpm install
Done in 618ms using pnpm v12.31.0
task: [windows:common:frontend:run:pnpm] pnpm run build
$ vue-tsc -b && vite build --mode production
✓ 1780 modules transformed.
dist/index.html                   0.73 kB │ gzip:  0.47 kB
dist/assets/index-B086cjQG.css   32.56 kB │ gzip:  6.96 kB
dist/assets/index-BEa6qL_W.js   127.14 kB │ gzip: 47.35 kB
✓ built in 575ms
task: [windows:generate:syso] wails3 generate syso -arch amd64 ...
task: [windows:build:native] go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o "bin/mingli-desktop.exe"
(exit 0)
```

产物：

| 项 | 值 |
| --- | --- |
| 路径 | `apps/desktop/bin/mingli-desktop.exe` |
| 大小 | 14,364,160 字节 |
| 修改时间 | 2026-12-30 14:11:28 |
| SHA-256 | `C33AF5DEB9F54EBC2F1AB82578F8795B9C9E07894C19C8FE83D1B77F09901A81` |
| Go 工具链（`go version -m`） | `bin/mingli-desktop.exe: go1.26.12` |
| ProductName / CompanyName | 综合命理与占星平台 / 明理平台 |
| FileVersion / ProductVersion | 0.1.0 / 0.1.0 |
| FileDescription | 综合命理与占星平台 R0 桌面端技术验证：本地 SQLite 诊断与 Go 核心版本复用 |
| LegalCopyright | © 2026 明理平台 |
| `wails_windows_amd64.syso` | 构建后已由任务删除，无残留 |

构建前后根文件哈希（本次构建未改动根文件）：

| 文件 | 构建前 = 构建后 |
| --- | --- |
| `go.mod` | `4E88165A1E9FD0C3923E38939C3FF87167EB81DD5FEC208D06875358A23ABA05` |
| `go.sum` | `8F833CB45BF186E93D8A62DE146C0EFDB7B210BFC2948F339B992DA2CA79DF71` |
| `pnpm-lock.yaml` | `2CD9A5584DD7696B3DD6312555DFC067E28732F213AD888C8D768E1622CF5902` |
| `package.json` | `B5D8507A9CA984F63ADF5E6C6F32F8500309B148AECD141D9B4326CAD4740A44` |

（根文件在本次任务期间被其他成员更新过；以上为最终构建前后的实测值。）

构建日志中的 `"uname"/"tail" executable file not found in $PATH` 及 `-V` 提示来自 Wails task 在 Windows 上对可选 Unix 工具的探测，未影响退出码或产物。

## 5. 最终 exe 启动冒烟

用隔离环境变量启动生产 exe（不触碰真实用户配置）：

```powershell
$env:MINGLI_DESKTOP_DB = "$PWD\.tmp\final-smoke\desktop.db"
$env:MINGLI_DESKTOP_WEBVIEW_DIR = "$PWD\.tmp\final-smoke\webview2"
.\bin\mingli-desktop.exe
```

约 7 秒后观察（Observed）：

- 进程 `mingli-desktop` 存活且 `Responding=True`。
- `MainWindowTitle = 综合命理与占星平台`，`MainWindowHandle=47064100`。
- stderr：`2026/12/30 14:12:05 [WebView2] Environment created successfully`。
- 数据库文件已创建：`desktop.db` 4096 B、`desktop.db-shm` 32768 B、`desktop.db-wal` 32 B（14:12:05）；`webview2/EBWebView` 已创建。
- 验证后已 `Stop-Process` 结束本次启动的进程，无残留 `mingli-*` 进程。

备注：早期用一个显式 `-tags production` 控制台调试构建测试时，WebView2 曾在默认 exe 同名目录下报 `800700aa (The requested resource is in use)`；把 WebView2 数据目录显式固定为 `os.UserConfigDir()/mingli-platform/webview2`（可用 `MINGLI_DESKTOP_WEBVIEW_DIR` 覆盖）并隔离后，调试构建与最终生产 exe 均启动成功（窗口、数据库、WebView2 环境齐备）。最终代码保留该显式目录设置。

## 6. 无头界面校验（29/29 通过）

方法：Node 起本地静态服务器托管最终 `frontend/dist`，并 mock `POST /wails/runtime`（按生成的 `methodID` 返回与 Go 结构一致的 Status / CheckRecord 数组 / 写入结果；失败模式服务器对全部调用返回 RuntimeError）。用 `playwright-core` 驱动本机 Edge headless（1280×820 与 980×680）。该校验覆盖真实浏览器中的生成绑定 + `@wailsio/runtime` 调用路径，但**不**替代 Go 绑定本身；Go 层由第 2 节的真实 SQLite 测试与第 5 节的 exe 冒烟覆盖。验收后已停止 mock 服务并删除临时 harness。

结果：`29/29 checks passed`，正常流程无 console error、降级流程无 pageerror。

| 组 | 通过项 |
| --- | --- |
| 页面与品牌 | 标题“综合命理与占星平台”；R0 横幅原文“R0 桌面验证：本地 SQLite 与 Go 核心版本复用，正式业务从 R2 开始”；“非正式命理业务”；顶部“本地模式 / 离线运行 / v0.1.0” |
| 导航 | “工程底座”active；五个规划模块（八字排盘 R2、占星盘 R2、姓名分析 R4、合盘分析 R4、运势推演 R2）全部 disabled |
| 状态卡 | SQLite 路径、Schema 版本、核心算法 v0.1.0、规则版本 v1.0.0、`pkg/core/samplecalc` 复用标识、离线模式“已启用”、诊断记录数 |
| 输入校验 | 空输入按钮禁用；81 个汉字显示 `81 / 80`、提示“已超出 1 个字符”、按钮禁用；快捷填入后按钮启用 |
| 写入回读 | 点击写入 → toast“已写入本地诊断记录”；前后空格被 trim；新记录置顶、高亮；输入清空；状态卡与计数变为 4；刷新后 4 行仍在 |
| 响应式 | 1280 与 980 宽度下 `scrollWidth <= innerWidth`，无横向溢出；980 宽为单列堆叠（见 `dashboard-980-scrolled.png`） |
| 降级 | Status 失败时显示“无法连接本地服务”卡片（不白屏）、保留侧栏/顶栏、错误详情以等宽字体展示、显示“重新连接本地服务”；重试仍失败时按钮恢复可点；顶栏“本地模式 / 未连接” |
| 稳定性 | 正常流程 0 个 console error（Wails 浏览器环境提示除外）；降级流程 0 个 pageerror |

截图（真实浏览器渲染最终 `frontend/dist`，数据来自 mock 传输层；非真实 Go 进程窗口）：

![工程底座 1280×820](screenshots/dashboard-1280.png)
![980×680 首屏](screenshots/dashboard-980.png)
![980×680 滚动至诊断区](screenshots/dashboard-980-scrolled.png)
![连接失败降级页](screenshots/fallback-1280.png)

## 7. 清理与未执行项

- 已清理：`apps/desktop/.tmp/`（视觉 harness、截图草稿、冒烟数据库、临时 pnpm shim）、`frontend/.tmp/`（Edge profile）、`.task/`、`frontend/tsconfig.tsbuildinfo`、`wails-build.log`、误建的空 `apps/desktop/apps/` 目录；mock 端口 18765/18766 已关闭；测试进程已结束。
- 保留的生成物（均被 `.gitignore` 忽略）：`bin/mingli-desktop.exe`、`frontend/bindings/`、`frontend/dist/`。
- 未执行 / 已知限制：
  - 未构建 NSIS/MSIX 安装包（`wails3 package` 需 makensis，本环境未验证）；R0 只要求 exe。
  - macOS / Linux 未做运行验证（保留了 Wails 跨平台构建资产与图标）。
  - 真实桌面窗口截图未采集（CUA `APP_APPROVAL_UNAVAILABLE`，且根任务要求不使用 CUA）。
  - 多进程同时写同一 SQLite 文件的压力测试未做；单实例内并发写入已测。
  - 真实环境中的 `wails3 dev` 未验证（R0 交付以生产构建为准）。
