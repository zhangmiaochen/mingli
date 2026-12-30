# 综合命理与占星平台 · R1 本地工作台（Wails 3）

> **R1 本地离线工作台，不是正式命理/占星业务。** 桌面端提供加密本地档案、不可变出生信息版本、离线历法快照、本地数据包校验下载与离线验证；复用根模块 `pkg/core` 与 `internal/infrastructure/cryptox`。八字、占星、紫微、姓名、合盘、运势仍为 R2/R4 禁用占位；R1 无账号、无上传、无云同步、不调用 AI。

![R1 本地工作台 · 1280×820](docs/screenshots/r1-overview-1280.png)

## 技术栈

| 层 | 选型 |
| --- | --- |
| 桌面外壳 | Wails v3.2.0（Windows WebView2，内嵌 `frontend/dist`）；未升级 Wails 依赖 |
| 桌面前端 | Vue 3.5、TypeScript 5.9、Vite 8、`@wailsio/runtime` 3.2.0、`lucide-vue-next` |
| 本地服务 | Go 1.26.12（`go.mod` 固定 `go 1.26.12`），最终 exe 由 go1.26.12 构建 |
| 数据库 | `modernc.org/sqlite` v1.64.0（纯 Go，SQLite WAL，单连接 + DSN pragma） |
| 核心复用 | `mingli.local/platform => ../..`；`pkg/core/calendar`（历法/时区/DST/节气）、`pkg/core/samplecalc`（R0 工程版本）；`internal/infrastructure/cryptox`（AES-256-GCM） |
| 版本 | `AppVersion=0.2.0`、`SchemaVersion=2`，与 `build/config.yml`、`frontend/package.json`、应用文案/README 一致 |

## 目录（R1 变更）

```text
apps/desktop/
├─ main.go                   Wails 应用/窗口/嵌入资源/生命周期（R1 文案）
├─ service.go                PlatformService：R0 3 方法 + R1 15 方法
├─ store.go                  SQLite 打开、加密密钥解析、R0 诊断、计数
├─ schema.go                 schema v2 DDL 与 v1→v2 事务迁移
├─ crypto.go                 desktop.key / 环境变量密钥、AES-256-GCM AAD 封装
├─ profiles.go               档案与只追加出生信息版本、校验、级联删除
├─ calendar_records.go       离线历法转换调用、只读加密快照、查询
├─ datapackage.go            数据包格式校验、下载、SHA-256、事务入库、冷启动复核
├─ verification.go           内置只读黄金样例、运行持久化
├─ *_test.go                 迁移/加密/档案/历法/数据包/验证/服务测试（默认 65 个顶层测试函数 + 2 个测试辅助函数；含数据库设计一致性）
├─ e2e_bridge_test.go        `e2e` 构建标签专用的真实 Go 桥接（默认 `go test ./...` 不编译）
├─ window_e2e_args.go         `windowtest` 构建专用：WebView2 本地调试端口参数（默认构建不编译）
├─ window_e2e_args_default.go 默认构建返回 nil：生产 exe 不启用调试端口
├─ e2e/run-e2e.mjs           双模式 E2E 驱动（无头 Edge 桥接 / 真实 WebView2 窗口，63 项检查）
├─ e2e/package.json          E2E 独立 Node 依赖（playwright-core）
├─ frontend/src/App.vue      R1 工作台壳：导航、状态、总览、范围边界、R0 入口
├─ frontend/src/components/  BirthForm、ProfilesPanel、CalendarPanel、DataPackagePanel、
│                            VerificationPanel、StatusOverview、DiagnosticsPanel 等
├─ frontend/src/lib/         platform.ts（仅绑定调用）、domain.ts、navigation.ts、format.ts
├─ frontend/bindings/        生成产物（git 忽略）：1 Service / 18 Methods / 27 Models
├─ docs/R1-VERIFICATION.md   R1 验证记录与截图说明
├─ docs/r1-e2e-results.json  无头桥接 E2E 结构化结果
├─ docs/r1-real-window-e2e-results.json 真实 WebView2 窗口 E2E 结构化结果
├─ docs/screenshots/real-window/ 真实 WebView2 页面截图（CDP 捕获，非 OS 桌面截图）
└─ bin/mingli-desktop.exe    构建产物（git 忽略）
```

## R1 已实现能力

### 1. 本地 SQLite schema v2 与 v1→v2 迁移

- 保留 R0 的 `local_meta`、`local_diagnostics`（数据不丢）；新增 `local_profiles`、`local_birth_versions`、`local_calendar_records`、`local_data_packages`、`local_data_package_records`、`local_verification_runs`。
- 启动时读取 `local_meta.schema_version`：`1` 在同一 `BEGIN IMMEDIATE` 事务内幂等建 v2 表并保留 R0 数据；`2` 正常启动；大于 `2`、`0`、负数或非数字一律拒绝打开且不改写记录；写入 `schema_version='2'` 与 `PRAGMA user_version=2`。
- 单连接、`busy_timeout(5000)`、`foreign_keys(1)`、`journal_mode(WAL)`、`synchronous(NORMAL)`、`_txlock=immediate` 沿用 R0 DSN 设置。
- `local_birth_versions` / `local_calendar_records` 由 SQLite 触发器阻止 `UPDATE`（只增不改）；历法记录读取时还会核对明文版本列与密文快照内版本戳，不一致即拒绝（防篡改）。
- 时间戳仍为定宽 UTC（`2006-01-02T15:04:05.000000000Z`），保证 SQLite 字典序 = 时间序。

### 2. 本地档案与加密

- 档案字段：`displayName`（1–80 字符，必填）、`relationship`（self/partner/child/parent/sibling/friend/other）、`gender`（unspecified/female/male/other）、`notes`（≤1000 字符）。UI 使用中文标签，Go 端二次校验。
- 出生版本字段：`calendar`（同 `core.Input`：公历/农历、闰月、exact/approximate/shichen/range/unknown、时间/范围/时辰、IANA 时区）、国家/省/市/地点、经纬度（同时提供或同时留空，范围校验）、坐标来源、时区确认。出生信息经 `calendar.Convert` 校验后才保存：DST 缺口/回拨重叠、无效闰月、未知时间带默认钟点都会在入库前被拒绝。
- 版本只增不改：首次保存为 v1；后续追加 v2…；旧版本内容不变；删除档案在同一事务中级联删除出生版本与关联历法记录。
- **加密**：档案识别信息与出生信息均用根模块 `cryptox`（AES-256-GCM、随机 nonce）加密，AAD 形如 `desktop_profile:<id>` / `desktop_birth_version:<id>`，密文与记录 ID 绑定，交换密文行也无法通过认证；数据库只保存 `enc:v1:...` 密文与时间/版本号元数据。
- **设备密钥**：优先 `MINGLI_DESKTOP_ENCRYPTION_KEY`（base64 的 32 字节）；否则在数据库同目录生成 `desktop.key`（`0600`，内容为 base64 32 字节密钥；不写入数据库、仓库或日志）。密钥无效/损坏/无法读取时启动失败关闭并给出可读错误；密钥不匹配、密文被篡改或记录被调换时读取失败关闭，不返回部分明文。R1 不做密钥轮换。

### 3. 离线历法

- `ConvertCalendar(input)` 直接调用 `pkg/core/calendar.Convert`，返回 `core.Result`（公历/农历/闰月、UTC/偏移/DST/儒略日、干支基线、当日节气、warnings、来源版本），不复制算法、不依赖网络/AI；未知时间不生成 instant 或时柱。
- `SaveCalendarRecord(input, profileId)` 保存不可变加密快照：输入快照、完整结果快照、`algorithmVersion`、`ruleVersion`、`calendarLibrary`、`timezoneData`、`solarTermZone`、`dataVersion`（`builtin:<lunar-go 版本>`，历法不消费下载数据包，如实记录内置基线）与 `createdAt`；`profileId` 可空，非空时必须是已有档案。
- 读取历史只返回保存时的快照，不重新计算；无更新/删除 API，SQL 触发器禁止 UPDATE。规则升级不会改写旧记录；重算必须新建记录。
- `ListCalendarRecords(CalendarRecordQuery)` 支持按 `profileId`、创建时间 `from/to`（RFC3339）与解析后的公历日期 `localDate`（YYYY-MM-DD）查询，默认 50、上限 200；`GetCalendarRecord(id)` 返回完整只读快照。
- 说明：干支为 `lunar-calendar-v1` 基线，**不是** R2 八字流派规则；R1 历法不等于正式排盘。

### 4. 离线验证（内置只读黄金样例）

`RunOfflineVerification()` 在 Go 内执行 12 个真实样例（11 历法 + 1 工程样例），结果逐项（期望/实际/通过）持久化到 `local_verification_runs`，断网可用，不接收脚本上传：

- C-01 2024-02-10 08:30 Asia/Shanghai → UTC `2024-02-10T00:30:00Z`、农历 2024 正月初一、年柱甲辰/月柱丙寅/日柱甲辰、非 DST；
- C-02 农历 2023 闰二月一日往返；C-03 2024 立春 UTC `2024-02-04T08:27:07Z`（±2 分钟容差）与檀香山当地日期；C-04 DST 缺口/回拨拒绝 + 夏季偏移；C-05 未知/约数/范围/仅时辰不生成时刻；C-06 历史日期；无效闰月拒绝；
- S-01 `samplecalc` 公式 `value*3+7` 向量与 64 位输入摘要（非命理业务）。

期望值来自根 `pkg/core/calendar` 测试、`docs/r1-golden-samples.md` 与实测输出，非桌面端编造。

### 5. 本地数据包（非云同步）

- 包格式：`schemaVersion` 固定 `mingli.data-package/v1`、`packageVersion`（1–64 字符）、`createdAt`（RFC3339）、`datasets:[{key, records:[{key, payload(JSON)}]}]`，可选 `source`、`license`、`goldenExamples`；记录上限 5000、key 不可重复、payload 必须为合法 JSON。
- `DownloadDataPackage(url, expectedSHA256)`：Go 端执行；仅允许 http/https（拒绝凭据、空主机、超长 URL），默认 20 秒超时、最大 8 MiB、重定向最多 5 次且仅 http/https；下载后用 `crypto/sha256` 与期望值比对，一致后再校验 JSON/schema；全部通过才在**单个事务**内写入原始字节（`raw_content`）、`original_sha256`、`expected_sha256`、`packageVersion`、`source_url`、`downloaded_at`、`source_status='local-download'`、数据集/记录与来源/许可信息。网络错误、超时、超限、HTTP 非 200、哈希不一致、JSON 非法、schema 不支持、字段非法都不会改变现有数据包与历史。
- 新包成功入库即成为当前生效包，旧包保留为历史（只读审计）；R1 不提供切换/回滚/删除按钮，也没有云端来源。
- `GetDataPackageStatus()` 每次读取都用原始字节重算 SHA-256（并与存库哈希、期望值比对）；打开数据库时也执行冷启动复核。`Status.dataPackage` 展示版本、校验状态、记录数、来源与三段 SHA；校验失败时 `ListDataPackageRecords` 拒绝提供记录。
- `ListDataPackageRecords({datasetKey,keyQuery,limit})` 完全离线查询当前包（key 子串匹配，默认 50、上限 200）；`ListDataPackageHistory(limit)` 返回安装历史（含每个包的重算完整性）。
- UI 明确标识“本地下载 / 非云同步 / 云端来源 R1 未实现”，URL 与 SHA-256 无默认值，必须由用户填写。

### 6. 前端 R1 工作台

- 导航：R1 总览、本地档案、离线历法、本地数据包、离线验证、R0 工程验证；八字/占星/姓名/合盘/运势保持禁用并标注 R2/R4。
- 总览：本地/云端来源边界、本地档案/历法快照/离线验证/R0 诊断计数、数据包状态与校验、SQLite 路径复制、Schema/加密密钥来源、历法核心版本、R0 工程核心版本；范围与来源边界卡。
- 本地档案：列表、新建（加密保存）、详情、版本历史、追加版本（表单预填最新版本，可恢复）、内联确认删除；未知时间/准确度由表单明确提示，不默认补全。
- 离线历法：表单（时间准确度联动、IANA 时区建议但可自由输入、无默认日期/时间/时区）、离线预览（UTC/农历/干支/节气/warnings/来源版本）、保存只读记录、按档案/公历日期查询、历史列表与快照详情。
- 本地数据包：状态与 SHA 三段展示、URL+SHA 下载、失败提示、数据集/key 离线查询、payload 展开、安装历史。
- 离线验证：运行、逐项通过/失败与期望/实际、运行历史回看。
- R0 诊断：原 DiagnosticsPanel 保留（写入、历史、计数、刷新），并在 R0 页显示 R0 信息卡；R1 schema 迁移保留 `local_diagnostics`。
- 前端只从 `frontend/bindings` 调用 Go，不使用 `fetch` 直连 API；下载完全由 Go 执行。错误以内联提示/降级页呈现，不使用 `alert`。
- 视觉延续 R0 暖纸/墨蓝/朱砂/青瓷风格；1280×820 与 980×680 无横向溢出。

## Wails 绑定（1 Service / 18 Methods / 27 Models）

生成的 `PlatformService` 方法：

| 分类 | 方法 |
| --- | --- |
| R0 保留 | `Status()`、`RecordCheck(note)`、`ListChecks(limit)` |
| 档案 | `CreateProfile(input, birth)`、`ListProfiles()`、`GetProfile(profileId)`、`DeleteProfile(profileId)`、`AddBirthVersion(profileId, birth)` |
| 历法 | `ConvertCalendar(input)`、`SaveCalendarRecord(input, profileId)`、`ListCalendarRecords(query)`、`GetCalendarRecord(id)` |
| 验证 | `RunOfflineVerification()`、`ListVerificationRuns(limit)` |
| 数据包 | `GetDataPackageStatus()`、`DownloadDataPackage(url, expectedSHA256)`、`ListDataPackageRecords(query)`、`ListDataPackageHistory(limit)` |

绑定位于 `frontend/bindings/mingli.local/platform/apps/desktop/`（`platformservice.ts`、`models.ts`、`index.ts`）及 `pkg/core/calendar/models.ts`；由 `wails3 generate bindings -ts -i -clean=true` 与 `wails3 build` 自动重建（git 忽略）。

## 构建与测试

前置：Go 1.26.12、Node 24+、pnpm 12.31.0、Wails3 CLI v3.2.0、Windows WebView2 Runtime。

```powershell
cd apps/desktop

# Go 质量门禁
gofmt -l (Get-ChildItem -Filter *.go).Name   # 无输出
go vet ./...
go test -count=1 ./...
govulncheck ./...

# 绑定（wails3 build 会自动执行）
wails3 generate bindings -ts -i -clean=true

# 前端
pnpm --filter @mingli/desktop typecheck
pnpm --filter @mingli/desktop build

# 最终构建（生成绑定 → 前端 → 资源 → exe）
wails3 build
# 产物：bin/mingli-desktop.exe

# 仓库根目录：桌面无头浏览器 E2E（自启 e2e 标签桥接，隔离数据库/显式测试密钥，结束后清理进程）
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\desktop-e2e.ps1

# 仓库根目录：真实 WebView2 窗口 E2E（windowtest 测试构建，会打开可见窗口；非 CI 门禁）
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\desktop-window-e2e.ps1
```

### 桌面浏览器 E2E（版本化，双模式）

- 桥接：`e2e_bridge_test.go` 使用 `//go:build e2e`，提供真实 `PlatformService` 的 `/wails/runtime` 最小 RPC 与 `/e2e/package.json` 合成数据包，并直接服务生产 `frontend/dist`；因此默认 `go test ./...` 的测试集不包含它，需用 `go test -tags e2e -run '^TestE2EBridge$' -count=1 -v` 显式运行，且仍要求 `MINGLI_DESKTOP_E2E_BRIDGE=1`。
- 驱动：`e2e/run-e2e.mjs` 使用同一套 63 项检查并输出 `mode`：默认模式用 `playwright-core` 启动无头 Microsoft Edge（可用 `MINGLI_DESKTOP_E2E_BROWSER` 指定路径），结果写 `docs/r1-e2e-results.json`、截图写 `docs/screenshots/r1-*.png`。
- 真实窗口模式：`scripts/desktop-window-e2e.ps1` 用 `go build -tags "production windowtest"` 生成测试 exe（输出到 `.tmp/window-e2e/`），设置 `MINGLI_DESKTOP_WINDOW_E2E_PORT` 与隔离数据库/显式测试密钥后启动**真实窗口**；`run-e2e.mjs` 通过 `MINGLI_DESKTOP_E2E_CDP` 连接内嵌 WebView2，驱动真实 Wails 运行时、内嵌生产 `dist` 与实际 Go 绑定。数据包测试由 Node 脚本在本机起临时 HTTP 服务提供合成包；结果写 `docs/r1-real-window-e2e-results.json`、截图写 `docs/screenshots/real-window/r1-*.png`。
- 入口：`scripts/desktop-e2e.ps1` 负责安装 `apps/desktop/e2e` 依赖（缺失时）、清理旧数据库/旧证据、以隔离的 `MINGLI_DESKTOP_DB` 与显式测试密钥启动桥接、等待就绪、执行 Node 脚本，并在 `finally` 中结束桥接进程树；CI 的 `desktop` Windows 作业先运行 `gofmt`、`go vet ./...`、`go vet -tags windowtest ./...`（只编译真实窗口测试接缝，不启动窗口）、`govulncheck ./...`、`go test -count=1 ./...`，在 `wails3 build` 后调用该脚本并上传结果 JSON 与截图。真实窗口脚本仅作本地补充验证，不进入 CI。
- 调试端口边界：`windowtest` 构建标签才编译 `window_e2e_args.go`；默认 `wails3 build` 编译 `window_e2e_args_default.go` 返回 `nil`。已验证生产 exe 即使设置 `MINGLI_DESKTOP_WINDOW_E2E_PORT=19222` 也不监听 19222、CDP 不可达，窗口正常打开。
- 证据：2026-12-30 两种模式均 **63/63**：无头桥接结果 `mode=headless-edge-bridge`，真实窗口结果 `mode=real-window-webview2`（BASE `http://wails.localhost`、真实 WebView2 窗口）；`expectedRequestFailures` 均为 3（DST 缺口、哈希失败、非 http 三个预期 422），其余 console error、pageerror 与失败请求为 0。

### R1 实测结果（2026-12-30）

| 验证 | 结果 |
| --- | --- |
| `gofmt -l`（`apps/desktop/*.go`） | 无输出 |
| `go vet ./...` | 通过（exit 0；含 `build/` 下生成包） |
| `govulncheck ./...` | 通过（exit 0，`No vulnerabilities found.`） |
| `go test -count=1 ./...` | 通过（默认 65 个顶层测试函数 + 2 个测试辅助函数，含表驱动子用例；`e2e` 标签另增 1 个桥接测试） |
| `pnpm --filter @mingli/desktop typecheck` | 通过（exit 0） |
| `pnpm --filter @mingli/desktop build` | 通过（exit 0；Vite 8.4.6，1797 modules） |
| `wails3 generate bindings -ts -i -clean=true` | 通过：1 Service / 18 Methods / 0 Enums / 27 Models |
| `wails3 build`（最终，加入 windowtest 参数接缝后重建） | exit 0；`bin/mingli-desktop.exe` **16,816,640 字节**，SHA-256 `C54FF95A2E27995DD079619A6C3F6287671A85E935543BF91D6DC68B369224CC`，go1.26.12；FileVersion/ProductVersion 0.2.0 |
| 最终 exe 启动冒烟 | 重建后用 v1 旧库启动：进程 `Responding=True`、窗口标题“综合命理与占星平台”、stderr `[WebView2] Environment created successfully`；exe 打开后 `schema_version=2`、`user_version=2`、8 张 `local_*` 表、R0 旧诊断保留、自动生成 `desktop.key`（45 字节）与 WebView2 目录；验证后已结束进程 |
| 无头浏览器 E2E（真实 Go 服务，版本化） | **63/63 检查通过**（`scripts/desktop-e2e.ps1`）：本地静态服务器 + Wails `/wails/runtime` 桥接（真实 `PlatformService`、真实 SQLite/加密，非纯 mock），Edge headless 驱动生产 `frontend/dist`；覆盖档案创建/v2 未知时间/历法 C-01/DST 缺口/未知时间/保存与查询/数据包成功与哈希失败/非 http 拒绝/离线验证/级联删除/R0 诊断/980 响应式/预期 422 之外的零 console error、零 pageerror；结果见 `docs/r1-e2e-results.json`（`mode=headless-edge-bridge`） |
| 真实窗口 WebView2 E2E（`windowtest` 测试构建） | **63/63 检查通过**（`scripts/desktop-window-e2e.ps1`）：Playwright 经回环 CDP 连接实际 Wails 窗口的内嵌 WebView2（`http://wails.localhost/`），使用真实 Wails 运行时、内嵌生产 `dist`、真实 Go 绑定与隔离 SQLite/显式测试密钥；覆盖与无头模式相同的档案/历法/数据包/验证/级联删除/R0/响应式/稳定性检查；结果见 `docs/r1-real-window-e2e-results.json`（`mode=real-window-webview2`），截图见 `docs/screenshots/real-window/` |
| 生产 exe 调试端口隔离 | 默认 `wails3 build` 后设置 `MINGLI_DESKTOP_WINDOW_E2E_PORT=19222` 启动生产 exe：窗口标题“综合命理与占星平台”、正常打开，19222 无监听且 CDP 不可达；验证后已结束进程 |
| E2E 截图 | 无头模式 `docs/screenshots/r1-*.png`；真实窗口模式 `docs/screenshots/real-window/r1-*.png`（合成数据；由 CDP 捕获 WebView2 页面，不是操作系统桌面截图） |

详细验证记录见 [docs/R1-VERIFICATION.md](docs/R1-VERIFICATION.md)；R0 历史记录见 [docs/R0-VERIFICATION.md](docs/R0-VERIFICATION.md)；本地 SQLite 表结构与迁移见 [数据库设计](../../docs/database-design.md)。

## 已知限制与风险

- **R1 非正式业务**：不实现八字/占星/紫微/姓名/合盘/运势，不提供 AI；干支仅为历法基线。
- **无云同步/账号**：R1 没有云端来源、上传、同步、冲突处理或删除传播；本地数据包只有“当前生效 + 历史审计”，切换/回滚仅通过成功下载新包完成；不删除旧包。R5 同步模式、冲突与删除传播的 G1 前提案见 [ADR-0004](../../docs/adr/0004-r1-sync-conflict-and-deletion.md)（待签，尚未实现）。
- **密钥**：不做密钥轮换/多密钥环；更换 `MINGLI_DESKTOP_ENCRYPTION_KEY` 或替换 `desktop.key` 后旧密文不可读（失败关闭，不尝试恢复）。Windows 下 `0600` 通过 `os.Chmod` 尽力设置并依赖用户配置目录 ACL，非 POSIX 权限位；Unix 测试断言 0600。
- **数据包**：下载只针对用户提供的 URL；未对接任何真实数据源；不实现包内数据到历法/业务的自动消费（R1 只存储与离线查询）；原始字节保存在 SQLite，历史增长无回收。
- **查询分页**：历法记录/数据包记录默认 50、上限 200，未做游标分页；档案列表不分页；历史仅保留最近 N 条。
- **跨平台**：仅验证 Windows x64；macOS/Linux 仅保留 Wails 构建资产，未运行验证；未构建 NSIS/MSIX 安装包。
- **真实窗口 UI**：已通过 `windowtest` 测试构建 + WebView2 CDP 完成真实窗口自动化交互与页面截图（63/63）；**未使用 CUA**（本次会话的 CUA 授权未获确认，不能重试），也没有做操作系统桌面级截图/真人键鼠验收；CI 仍只运行无头桥接模式。
- **E2E 运行依赖**：无头模式需要 Microsoft Edge（CI 的 `windows-latest` 自带）与已构建的 `frontend/dist`；真实窗口模式是本地补充验证，需要 WebView2 Runtime 与可见窗口，不进入 CI。`e2e` 与 `windowtest` 构建标签只用于测试，不进入发布 exe。
- **并发**：面向单实例桌面；WAL + busy_timeout 允许其他进程访问，但未做多进程写入压力测试。
- **本地隐私边界**：R1 无日志明文；测试仅使用合成数据；`desktop.key` 与数据库位于本机用户目录（`MINGLI_DESKTOP_DB` 可覆盖），需依赖操作系统账户隔离。
