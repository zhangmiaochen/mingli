# R1 桌面端验证记录

验证日期：2026-12-30（Asia/Shanghai）

> 补记（2026-12-31）：GitHub Actions 已首次远端运行但未通过（桌面作业因 `frontend/dist` 未先构建导致 `go test` setup failed）；本文件记录的仍是本地验证证据，不宣称 CI 通过。远端运行见 [R1 进展](../../../docs/r1-progress.md) 第四十一批。
工作目录：`apps/desktop`
模块：`mingli.local/platform/apps/desktop`（`replace mingli.local/platform => ../..`）
结论：**R1 本地工作台交付通过** —— Go 质量门禁、前端 typecheck/build、绑定生成、Wails 构建、最终 exe 启动/迁移冒烟、无头浏览器 E2E（真实 Go 服务桥接）与真实窗口 WebView2 E2E（`windowtest` 测试构建）均已完成。R1 不是正式命理/占星业务；R2+ 模块仍禁用。

## 1. 环境

| 项 | 值 |
| --- | --- |
| OS | Windows x64 |
| Go | go1.26.12（`go version -m bin/mingli-desktop.exe` 确认） |
| Wails CLI | v3.2.0（依赖未升级） |
| Node / pnpm | v25.8.1 / 12.31.0（根 `packageManager` 为 pnpm@12.31.0） |
| WebView2 Runtime | 159.0.4402.78 |
| SQLite 驱动 | `modernc.org/sqlite` v1.64.0（纯 Go，WAL） |
| 历法库 | 根模块 `github.com/6tail/lunar-go@v1.4.9`（经 `pkg/core/calendar` 复用） |
| 无头浏览器 | Microsoft Edge 159.0.4402.78，headless；Playwright `playwright-core@1.66.1`（`apps/desktop/e2e` 独立依赖，不进入根工作区） |
| 真实窗口 | `windowtest` 测试构建的 Wails 真实窗口 + 内嵌 WebView2（EdgeWebView 159.0.4402.78）；Playwright `connectOverCDP` 经回环调试端口连接 |

## 2. Go 质量门禁

```text
$ cd apps/desktop
$ gofmt -l (Get-ChildItem -Filter *.go).Name
(no output)
$ go vet ./...
(exit 0)
$ govulncheck ./...
No vulnerabilities found.
$ go test -count=1 ./...
ok      mingli.local/platform/apps/desktop       ~3.2s（实测随机器负载波动）
?       mingli.local/platform/apps/desktop/build/android/scripts/deps  [no test files]
?       mingli.local/platform/apps/desktop/build/ios                   [no test files]
?       mingli.local/platform/apps/desktop/build/ios/scripts/deps      [no test files]
(exit 0)
```

默认 `go test -count=1 ./...` 实际运行 **65 个顶层测试函数**（另有表驱动子用例与 2 个测试辅助函数 `testPackageBytes`、`testContext`；本轮新增 `schema_doc_test.go` 1 个数据库设计一致性测试）；`e2e_bridge_test.go` 带 `//go:build e2e`，仅在显式 `-tags e2e` 时新增 1 个桥接测试（共 66 个）。此前文档写的“66 个”把 2 个辅助函数计入，且下表中 `datapackage_test.go` 与 `store_test.go + service_test.go` 两行各多计 1；现已按 `go test -list '^Test'` 与按文件计数更正。按文件：

CI 的 `desktop` Windows 作业运行同一组门禁（`gofmt` 根包检查、`go vet ./...`、`govulncheck ./...`、`go test -count=1 ./...`），随后 `wails3 build` 与 `scripts/desktop-e2e.ps1`；本轮在本地按该顺序完整模拟通过（见第 5 节）。

| 文件 | 顶层测试数 | 覆盖重点 |
| --- | --- | --- |
| `migration_test.go` | 5 | 真实 v1 库（R0 表 + 两条诊断）升级 v2 保留数据；8 张表与 2 个不可变触发器；幂等重开；`schema_version` 为 3/999/banana/0/-1/2.1 时拒绝且不改写；`user_version=3` 且无 meta 时拒绝；v2 正常打开 |
| `crypto_test.go` | 8 | 自动生成 `desktop.key` 与 0600（Unix 断言）；环境变量优先且重启可读；无效/过短/过长环境变量失败关闭；损坏 key 文件失败关闭后修复可恢复；错误密钥失败关闭后恢复原密钥可读；密文篡改失败关闭；跨记录密文替换被 AAD 拒绝；SQLite/WAL/SHM/key 文件扫描不到姓名/备注/地点/日期/时区/干支明文 |
| `profiles_test.go` | 9 | 档案生命周期、v1→v2→v3 版本历史、v2 未知时间不补全、v1 历史不被后续版本改写；SQL 层 UPDATE 触发器；approximate/range/shichen/unknown 五类不确定度；20 类非法输入零写入；删除级联出生版本与关联历法记录、不影响未关联记录/R0 诊断；不存在/非法 ID；按最近活动排序；JSON 不泄露密文；自动密钥重启可读 |
| `calendar_records_test.go` | 7 | `ConvertCalendar` 复用根核心（UTC/农历/干支/节气/DST 缺口/重叠）；保存的输入/结果/来源快照完整且只读；UPDATE 触发器；删除触发器后篡改版本列仍被密文快照交叉校验拒绝；非法输入零写入、缺失档案不产生孤儿记录；按档案/创建时间/解析后公历日期（含农历闰月换算）查询与限制；同一时间戳新记录按插入顺序排在旧记录之前；加密落盘扫描；不存在记录与 JSON 形状 |
| `datapackage_test.go` | 8 | 数据包 17 类非法格式；URL 协议/凭据/主机/长度与 SHA 格式；成功下载→版本/记录数/来源/三段 SHA/历史/原始字节/离线查询；13 类失败（哈希、网络、超时、超限、JSON、schema、HTTP 500/404、URL、SHA）均不改变当前包与历史；v1→v2 版本切换与失败 v3 不影响生效包；固定时钟两次下载同时间戳仍按插入顺序最新在前；冷启动重开哈希复核与 `raw_content`/`expected_sha256` 篡改检测；离线操作零网络调用；空 URL/SHA 无默认值 |
| `verification_test.go` | 3 | 12 个黄金样例（11 历法 + 1 工程样例）全部通过，含 C-01 UTC/农历/干支、立春 `2024-02-04T08:27:07Z`、未知时间不生成 instant、`samplecalc` 向量；运行持久化并按最新在前；运行次数进入 `Status` |
| `service_r1_test.go` | 5 | `Status` R0/R1 全部 JSON 键与嵌套 `dataPackage` 键；档案/历法服务流程；无效密钥失败关闭且 `ConvertCalendar` 仍可纯离线计算、补有效密钥后恢复；R1 方法在数据库不可用时失败、修复后恢复；冷启动篡改包在 `Status` 中显示 invalid 且拒绝记录 |
| `store_test.go` + `service_test.go` | 19 | R0 原有测试保留（版本期望更新为 0.2.0 / schema 2 / user_version 2）：schema 创建、幂等、并发写、排序、上限、降级恢复、JSON 契约 |
| `schema_doc_test.go` | 1 | 打开临时本地库后校验 `docs/database-design.md` 的桌面表清单与真实 `local_*` 表集合完全一致（新增/缺失/重复均失败） |

测试全部使用合成数据（合成姓名、备注、地点、坐标、数据包记录），不包含真实个人信息。

## 3. 绑定与构建

```text
$ wails3 generate bindings -ts -i -clean=true
Wails v3.2.0 › Generate Bindings
 INFO  Processed: 285 Packages, 1 Service, 18 Methods, 0 Enums, 27 Models, 0 Events in 4.76s.
 INFO  Output directory: ...\apps\desktop\frontend\bindings
```

最终 `wails3 build` 输出（节选；桌面历史排序修复后重建，产物大小不变、哈希见下表）：

```text
Wails v3.2.0 › Build
 Done in 102ms using pnpm v12.31.0
Wails v3.2.0 › Generate Bindings
 INFO  Processed: 278 Packages, 1 Service, 18 Methods, 0 Enums, 27 Models, 0 Events in 3.04s.
$ vue-tsc -b && vite build --mode production
✓ 1797 modules transformed.
dist/index.html                   0.79 kB │ gzip:  0.52 kB
dist/assets/index-DD2AiYcu.css   67.74 kB │ gzip: 12.00 kB
dist/assets/index-BPHl688c.js   211.35 kB │ gzip: 70.86 kB
✓ built in 530ms
task: [windows:build:native] go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o "bin/mingli-desktop.exe"
(exit 0)
```

`build/config.yml` 版本更新为 0.2.0 后已执行 `wails3 task common:update:build-assets`，`build/windows/info.json` 的 `FileVersion`/`ProductVersion`/`Comments` 已同步；`build/darwin`、`build/ios`、`build/linux`、`build/windows/nsis` 等 Wails 资产随配置更新（均为 `apps/desktop/build/**`）。

前端门禁：

```text
$ pnpm --filter @mingli/desktop typecheck
(exit 0)
$ pnpm --filter @mingli/desktop build
✓ built in 508ms
(exit 0)
```

### 最终产物

| 项 | 值 |
| --- | --- |
| 路径 | `apps/desktop/bin/mingli-desktop.exe` |
| 大小 | **16,816,640 字节** |
| 修改时间 | 2026-12-30 19:38:27 |
| SHA-256 | `1F0B9B34E999624720281A68042101D8BD60139A772F7032ABC65A575EB8CEBF` |
| Go 工具链 | go1.26.12 |
| ProductName / CompanyName | 综合命理与占星平台 / 明理平台 |
| FileVersion / ProductVersion | 0.2.0 / 0.2.0 |
| FileDescription | 综合命理与占星平台 R1 本地工作台：加密本地档案、离线历法快照、本地数据包校验与离线验证 |
| LegalCopyright | © 2026 明理平台 |

构建日志中的 `"uname"/"tail" executable file not found in $PATH` 及 `-V` 提示来自 Windows 上 Wails task 对可选 Unix 工具的探测，不影响退出码与产物（与 R0 相同）。

## 4. 最终 exe 启动与 v1→v2 迁移冒烟

用隔离环境与一个真实 R0 v1 旧库启动最终 exe（不触碰真实用户目录）：

```powershell
$env:MINGLI_DESKTOP_DB = "apps/desktop/.tmp/round24-final-smoke/desktop.db"
$env:MINGLI_DESKTOP_WEBVIEW_DIR = "apps/desktop/.tmp/round24-final-smoke/webview2"
# 先用 Python sqlite3 构造 R0 v1 库：local_meta.schema_version=1、local_diagnostics 一条、user_version=1
.\bin\mingli-desktop.exe
```

约 12 秒后观察（Observed，2026-12-30 19:39；桌面历史排序修复并重建 exe 后重跑）：

- 进程 PID 44728，`Responding=True`，`MainWindowTitle=综合命理与占星平台`。
- stderr：`2026/12/30 19:39:34 [WebView2] Environment created successfully`。
- 数据库（只读打开检查）：`local_meta.schema_version="2"`、`PRAGMA user_version=2`；8 张 `local_*` 表齐全；`local_diagnostics` 旧行 `final-exe-r0-1` 保留；`desktop.key` 自动生成（45 字节，base64 32 字节 + 换行）；`webview2` 目录创建。
- 验证后已 `Stop-Process` 结束进程；无残留 `mingli-desktop` 进程。
- 环境变量未设置 `MINGLI_DESKTOP_ENCRYPTION_KEY`，因此本冒烟同时验证了自动 `desktop.key` 路径。带显式密钥的路径由 Go 测试与 E2E 覆盖。

## 5. 无头浏览器 E2E（真实 Go 服务桥接）：63/63

方法：仓库版本化的 `apps/desktop/e2e_bridge_test.go`（`//go:build e2e`，只能以 `-tags e2e -run '^TestE2EBridge$'` 启动，默认 `go test ./...` 不编译）、`apps/desktop/e2e/run-e2e.mjs` 与 `scripts/desktop-e2e.ps1`：
- 静态托管最终 `frontend/dist`；
- 以 Playwright 驱动本机 Edge headless（1280×820 与 980×680）；
- 实现 Wails `/wails/runtime` 的最小 HTTP 传输：按 `methodID` 调用**真实** `PlatformService`（真实 SQLite、真实 AES-256-GCM、真实 cryptox、真实数据包下载/哈希/SQLite 事务），成功返回 200 JSON，Go 错误按 Wails `CallError` 格式返回 422 `{kind:"RuntimeError",message}`；
- 通过 `/e2e/package.json` 提供合成数据包（内容、SHA 在 Node 侧现算），下载由 Go 真实发起 HTTP 请求到本机桥接。

结果：`RESULT 63/63 checks passed`（2026-12-30 桌面历史排序修复并重建后回归：按桌面 CI 作业顺序 `gofmt`/`go vet ./...`/`govulncheck ./...`/`go test -count=1 ./...` 全部通过 → `wails3 build`（新哈希见第 3 节）→ `scripts/desktop-e2e.ps1`；启动脚本清理旧数据库与旧证据后，以隔离的 `MINGLI_DESKTOP_DB`、显式测试密钥 `MINGLI_DESKTOP_ENCRYPTION_KEY` 与默认端口 `18765`（可用 `-Port` 覆盖）启动桥接，运行结束以 `taskkill /T /F` 结束进程树并确认端口释放）。机器可读证据见 [r1-e2e-results.json](r1-e2e-results.json)（`mode=headless-edge-bridge`、`ok=true`、`63` 项检查、`expectedRequestFailures=3`、`unexpectedRequestFailures=0`、`unexpectedConsoleErrors=0`、`pageErrors=0`）；自动 `desktop.key` 路径仍由第 4 节 exe 冒烟覆盖。

| 组 | 覆盖（全部通过） |
| --- | --- |
| 页面/导航/版本 | 标题；R1 总览；6 个 R1/R0 导航项；5 个 R2/R4 模块全部 disabled；本地/云端来源标识；Schema `v2 · R1`、应用 `v0.2.0`、加密密钥来源；未安装数据包初始状态；范围边界卡 |
| 离线验证 | 点击运行；12 项全通过（摘要 `12 通过 0 失败 12 用例`）；C-01/立春/工程样例逐项可见；历史持久化；版本信息与来源说明 |
| 本地档案 | 新建（姓名/关系/性别/备注 + 精确出生信息 + 地点/坐标/时区确认）→ 加密保存；详情回读与列表；追加 v2（未知时间）→ 当前 v2、旧 v1 保持 `精确 08:30:00`；版本数/时间准确度/只读提示 |
| 离线历法 | 2024-02-10 08:30 Asia/Shanghai 预览 → UTC `2024-02-10T00:30:00Z`、农历 2024 年1 月 1 日、年柱甲辰/月柱丙寅/日柱甲辰、时柱非空、`lunar-calendar-v1` 与库/时区来源；保存只读快照并显示版本固化；DST 缺口（2024-03-10 02:30 America/New_York）被拒绝且不新增记录；未知时间不生成 instant/时柱且警告“12:00”；未知时间记录持久化；按公历日期 2024-02-10 查询与重置 |
| 本地数据包 | URL/SHA 无默认值；下载并校验 v`e2e-2026.12.30`（3 条/2 数据集）；版本、校验通过、本地下载/非云同步、三段 SHA、历史“当前生效”；数据集筛选 `glossary`→`term-001`、payload 展开、重置；错误 SHA → `SHA-256 校验失败`，当前包/历史/记录不变；`file://` → `仅支持 http/https`，当前包不变 |
| 离线验证页 | 复用历史结果（12 项，1 条 run），版本、运行 ID 正常 |
| 删除与级联 | 内联确认（非 alert）；确认删除后档案列表空、空状态提示；关联的历法记录被级联删除，仅剩未关联的未知时间记录 |
| R0 诊断 | R0 入口与信息卡保留；写入“R1 E2E 后 R0 诊断仍可用”并回读；Schema v2 提示 |
| 总览刷新 | 计数为本地档案 0 / 历法快照 1 / 离线验证 1 / R0 诊断 1；数据包 v`e2e-2026.12.30` 校验通过 |
| 响应式 | 980×680 总览与离线历法 `documentElement.scrollWidth=980`，内容区 `scrollWidth=clientWidth=776`，无横向溢出 |
| 稳定性 | 3 个预期 422 RuntimeError（DST 缺口、哈希失败、非 http URL）；除此之外 **0 未处理 console error、0 pageerror、0 预期外失败请求** |

说明：Wails 浏览器环境会输出一条 “Browser Environment Detected” **warning**（非 error，R0 同样存在）；预期负向用例的 422 会被浏览器记为 failed resource load，已单独计数断言为 3。桥接与 Node 驱动已进入仓库：`apps/desktop/e2e_bridge_test.go`、`apps/desktop/e2e/{run-e2e.mjs,package.json,package-lock.json}`、`scripts/desktop-e2e.ps1`；`node_modules`、桥接数据库与临时日志均被 git 忽略。GitHub Actions 的 `desktop` Windows 作业在 `wails3 build` 后调用该脚本并上传结果 JSON 与截图；**远端 Actions 尚未运行**，当前证据来自本地按相同脚本执行。`run-e2e.mjs` 同时支持真实窗口模式（见第 6 节），CI 仍只运行本节的稳定无头桥接模式。

### 截图（无头 Edge 渲染最终 `frontend/dist`，数据来自真实 Go 桥接；非真实窗口截图）

- [r1-overview-1280.png](screenshots/r1-overview-1280.png)
- [r1-overview-980.png](screenshots/r1-overview-980.png)
- [r1-profiles-1280.png](screenshots/r1-profiles-1280.png)
- [r1-profiles-versions-1280.png](screenshots/r1-profiles-versions-1280.png)
- [r1-calendar-1280.png](screenshots/r1-calendar-1280.png)
- [r1-calendar-records-1280.png](screenshots/r1-calendar-records-1280.png)
- [r1-calendar-980.png](screenshots/r1-calendar-980.png)
- [r1-packages-1280.png](screenshots/r1-packages-1280.png)
- [r1-verification-1280.png](screenshots/r1-verification-1280.png)
- [r1-r0-1280.png](screenshots/r1-r0-1280.png)

截图中出现的文件名/路径来自虚构的合成测试；旧 `.tmp/e2e` 临时副本已不再需要，最终 exe 冒烟目录保留在 git 忽略目录中。

## 6. 真实窗口 WebView2 E2E（`windowtest` 测试构建）：63/63

方法：与第 5 节相同的 63 项检查，改为驱动真实 Wails 窗口：

- `window_e2e_args.go`（`//go:build windowtest`）仅在该标签下按环境变量 `MINGLI_DESKTOP_WINDOW_E2E_PORT` 向 `application.WindowsOptions.AdditionalBrowserArgs` 添加 `--remote-debugging-port=<port>`；`window_e2e_args_default.go`（`//go:build !windowtest`）返回 `nil`。默认 `wails3 build` 与 CI 构建均不启用调试端口。
- `scripts/desktop-window-e2e.ps1` 从 `apps/desktop` 执行 `go build -tags "production windowtest" -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui"`，输出到 git 忽略的 `.tmp/window-e2e/mingli-desktop-windowtest.exe`（不替换发布 exe），清理旧数据库/旧证据，设置隔离的 `MINGLI_DESKTOP_DB`、`MINGLI_DESKTOP_WEBVIEW_DIR`、显式测试密钥与调试端口 19222 后启动**可见的真实窗口**，等待 `http://127.0.0.1:19222/json/version` 就绪。
- `apps/desktop/e2e/run-e2e.mjs` 在 `MINGLI_DESKTOP_E2E_CDP` 设置时使用 `chromium.connectOverCDP` 连接实际 WebView2 页面（`http://wails.localhost/`），不再启动无头 Edge；不重新导航，避免中断在途 Wails 请求。数据包测试由 Node 脚本在回环临时端口提供合成包（`MINGLI_DESKTOP_E2E_PACKAGE_URL` 由脚本内生成），由真实 Go 代码发起 HTTP 下载。
- 使用真实 Wails 运行时、内嵌生产 `dist`、真实 Go 绑定与隔离 SQLite/加密；包含与无头模式一致的档案/v2、历法 C-01/DST/未知时间、数据包成功/失败/非 http、离线验证、级联删除、R0 诊断、980 视口仿真与稳定性检查。

结果：`RESULT 63/63 checks passed`（2026-12-30 重建后复跑）。机器可读证据见 [r1-real-window-e2e-results.json](r1-real-window-e2e-results.json)：`mode=real-window-webview2`、`base=http://wails.localhost`、`cdp=http://127.0.0.1:19222`、`total=63`、`passed=63`、`expectedRequestFailures=3`、`unexpectedRequestFailures=0`、`unexpectedConsoleErrors=0`、`pageErrors=0`。启动脚本记录的窗口标题为“综合命理与占星平台”，报告的 SQLite 路径位于隔离 `.tmp` 目录；脚本退出后窗口进程树已结束、19222 无监听。

生产 exe 隔离验证：默认 `wails3 build` 产物在生产窗口测试中设置 `MINGLI_DESKTOP_WINDOW_E2E_PORT=19222` 启动——窗口标题“综合命理与占星平台”正常打开，19222 无监听、CDP 不可达；验证后已结束进程。`go vet -tags windowtest ./...` 通过；`windowtest` 仅用于本地真实窗口验证，不进入 CI 与发布 exe。

截图（真实 WebView2 页面，经 CDP 捕获，不是操作系统桌面截图）：

- [r1-overview-1280.png](screenshots/real-window/r1-overview-1280.png)
- [r1-overview-980.png](screenshots/real-window/r1-overview-980.png)
- [r1-profiles-1280.png](screenshots/real-window/r1-profiles-1280.png)
- [r1-profiles-versions-1280.png](screenshots/real-window/r1-profiles-versions-1280.png)
- [r1-calendar-1280.png](screenshots/real-window/r1-calendar-1280.png)
- [r1-calendar-records-1280.png](screenshots/real-window/r1-calendar-records-1280.png)
- [r1-calendar-980.png](screenshots/real-window/r1-calendar-980.png)
- [r1-packages-1280.png](screenshots/real-window/r1-packages-1280.png)
- [r1-verification-1280.png](screenshots/real-window/r1-verification-1280.png)
- [r1-r0-1280.png](screenshots/real-window/r1-r0-1280.png)

## 7. 未验证 / 已知风险

- 真实窗口自动化已通过 `windowtest` 测试构建 + WebView2 CDP 完成（第 6 节）；**未使用 CUA**（本次会话中 CUA 授权请求超时未获确认，按规则未重试），未做操作系统桌面级截图或真人键鼠交互验收；真实窗口脚本为本地补充验证，CI 只运行无头桥接模式。
- 桌面 E2E 依赖 Microsoft Edge 与已构建的 `frontend/dist`；未在 GitHub 托管 runner 上实际执行（仅本地用同一脚本验证），Edge 路径可由 `MINGLI_DESKTOP_E2E_BROWSER` 覆盖；真实窗口模式另需 WebView2 Runtime 与可见桌面会话。
- 未测试真实公网数据包 URL；数据包成功/失败路径由 `httptest` 与本地桥接 `/e2e/package.json` 覆盖；TLS 使用 Go 默认校验，未配置企业代理/自定义 CA。
- 未在 macOS/Linux 上运行；未构建 NSIS/MSIX 安装包；未验证 `wails3 dev`。
- 未做多进程同时写同一 SQLite 文件的压力测试；单实例 20 goroutine 写入已由 R0 测试覆盖。
- 未实现密钥轮换/多密钥环；替换密钥后旧密文按设计失败关闭且不可恢复。
- R1 数据包只支持“当前生效 + 历史审计”，无切换/回滚/删除 UI，也无云端来源；旧包不自动回收。
- 历法记录/数据包记录无游标分页（上限 200）；档案列表不分页。
- `dataVersion` 记录为 `builtin:<lunar-go 版本>`（R1 历法不消费数据包），这是有意的真实性设计，避免暗示数据包影响历法结果。
- R0 原始验证记录 `docs/R0-VERIFICATION.md` 保持历史原样；R1 的实际版本与结果以本文为准。
