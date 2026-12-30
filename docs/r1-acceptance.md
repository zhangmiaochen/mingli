# R1 验收追踪与 G1 准备状态

- 日期：2026-12-30
- 分支：`feature/r1-data-foundation`
- 结论：**R1 工程范围已具备可运行实现与本地/容器证据；R1 全阶段与 G1 尚未通过，不能以本文件或任何单项测试宣称通过。**
- 用途：把开发计划 R1-01 至 R1-08、G1 通过条件、工程证据和仍需人工签署的事项逐项对应，供 G1 评审使用。不是合规意见，也不替代 [G1 决策准备包](r1-g1-decision-pack.md) 和 [数据授权证据清单](r1-data-license-checklist.md)。

相关文件：[R1 进展](r1-progress.md)、[数据库设计](database-design.md)、[R1 黄金样例](r1-golden-samples.md)、[ADR-0002](adr/0002-r1-profile-and-calendar.md)、[ADR-0003](adr/0003-r1-data-rules-offline.md)、[ADR-0004（同步/删除语义提案）](adr/0004-r1-sync-conflict-and-deletion.md)、[管理端 R1 验证记录](../apps/admin/docs/r1-verification.md)、[桌面 R1 验证记录](../apps/desktop/docs/R1-VERIFICATION.md)。

## 1. G1 通过条件核对

G1 条件取自 [开发计划 R1 节](../综合命理与占星平台_开发计划_V1.0.md)。状态含义：`工程通过` 只表示当前工程实现和自动化证据满足该项的技术部分，**不等于**产品/领域/数据签署；`待签` 表示必须由责任人补充结论；`未满足` 表示缺少必要事实或交付。

| G1 条件 | 当前状态 | 已执行证据 | 仍缺什么 |
|---|---|---|---|
| R2 所需数据来源和授权可追溯 | **未满足** | 数据来源/许可登记、授权证据门禁、数据授权清单；7 个数据集与 schema 可管理 | OPEN-04/05/06/07/08 的来源、许可、版本与授权证据未签署；当前无预置真实来源 |
| 关键数据完成导入校验 | **未满足** | 导入预览/映射/错误行/摘要防过期/跳过/回滚/导出管线；CSV/XLSX/JSON 合成夹具与 PostgreSQL 验证 | 无任何真实汉字、字典、典籍、天文/占星/历法数据；不得用“明/地/甲”合成夹具代替 |
| 档案支持未知时间且不默认填充 | **工程通过** | 五次准确度（精确/约数/仅时辰/范围/未知）；未知时间不生成 instant/时柱；历法 C-06；Web 与桌面 E2E；历史快照 | 无未签领域默认值；若未来准确度扩展，按新规则重新验证 |
| 时间与历法边界样例通过 | **部分 / 待签** | C-01 至 C-09：农历新年、闰月、立春、DST 缺口/回拨重叠/夏季偏移、未知时间、历史日期、冬至规范名称与当地日期；历史中国/南半球/欧洲 DST 与节气名称单元测试；PostgreSQL/桌面复用同一核心；夏令时与节气边界有专项记录（见 §2） | R1-06 要求的各领域标准样例尚未由领域负责人签署；真实历史时区/地理数据源按 OPEN-08；极端早/晚年份的精度与年界顺序未做领域确认 |
| 计算记录可复现且规则升级不覆盖历史 | **工程通过（限 R1 基线）** | 出生版本加密历法快照与算法/规则/数据版本；不可变版本；规则发布/退役/回滚均追加历史；影响分析真实计数；验证运行不伪造 | R1 引擎仍只使用代码基线；R2 规则参数消费和参数级业务验证未实现，详见 §3。**ADM-11 的“管理员发起重算”入口在 R1 未实现**：引擎不消费规则/资料，重算没有新版本语义；R2 引擎接入后须实现“发起重算→新建记录/新版本→保留旧版”，不得以复制记录冒充 |
| 后台导入、按批次回滚与权限可用 | **工程通过** | 资料中心 API/服务/PostgreSQL 测试；管理端 37 步 E2E（浏览器内真实上传→预览→确认导入→回滚，含导入模板下载/空模板拒绝、JSON/XLSX 上传预览、错误行拦截、跳过、映射失效重预览、CSV/JSON/XLSX 导出下载与预览错误行/批次跳过行 CSV 报告下载；来源授权门禁/创建/编辑与记录停用/启用；审核驳回后重新提交；规则停用与基于已停用版本起草回滚草稿；按请求编号筛选审计并回溯同一请求的全部留痕；审计日志 CSV 导出）；批次回滚冲突报告；来源授权证据门禁；RBAC 与审计筛选 | 真实授权数据尚未导入；生产运营角色与最小权限复核尚未进行 |
| 桌面本地存储和数据包可离线启动 | **工程通过（Windows 验证范围）** | 本地 SQLite v2 加密档案/版本/历法快照；数据包哈希/结构/冷启动校验；默认 65 个 Go 顶层测试（`e2e` 标签另增 1 个桥接测试）；版本化 63/63 无头 E2E（结果 JSON）与 63/63 真实窗口 WebView2 E2E（`windowtest` 测试构建）；Windows exe 冒烟 | D-07 的首发平台、最低系统、签名与升级策略待签；macOS/Linux 与密钥轮换未验证；同步按 R5；真人交互验收未做 |
| R2 流派、规则、默认配置、D-01 与 D-02 首期范围已签署 | **未满足** | 已提供决策问题、范围建议、黄金样例模板与数据授权清单 | D-01 至 D-04、OPEN-01/03/05 等均待责任人签署；六个业务验证类别仍为规划占位 |
| R1-07 要求 G1 前完成同步冲突与删除语义 ADR | **待签** | [ADR-0004](adr/0004-r1-sync-conflict-and-deletion.md) 已给出 S-01 至 S-10 决策基线、冲突/墓碑/备份恢复规则与 R5 验收清单；R1 未实现同步 | D-08/OPEN-11 签署；D-10 的备份与保留生命周期；R5-02 实现前仍需协议/故障注入详细设计 |

**G1 判定：未通过。** 工程平台与测试证据不替代真实授权数据、领域规则和产品决策。当前不得进入 R2 业务默认值编码，也不得合并到 `develop` 作为 R1 验收完成。

## 2. R1-01 至 R1-08 交付追踪

| 计划项 | 已交付工程内容 | 证据入口 | 状态与缺口 |
|---|---|---|---|
| **R1-01 人物档案** | 加密档案与识别信息；五种时间准确度；不可变出生版本；家庭只读/可编辑分享与撤销；所有权校验；档案删除与审计；本人数据导出 | [ADR-0002](adr/0002-r1-profile-and-calendar.md)；`internal/api/profiles_test.go`、`export_test.go`；Web E2E；[R1 进展](r1-progress.md) | 工程通过；账号删除、受管备份与删除传播不在 R1 闭环（D-10、ADR-0004） |
| **R1-02 时间地点服务** | IANA 时区、历史时区/夏令时、经纬度字段与范围；公历/农历/闰月/节气/干支与 UTC/当地时刻/偏移/DST；不支持时区/日期默认补全 | `pkg/core/calendar` 测试；C-01 至 C-09；Web/桌面 E2E；[R1 黄金样例](r1-golden-samples.md) | 工程通过；出生地检索、坐标/历史时区外部数据源按 OPEN-08；当前仅手工录入坐标 |
| **R1-03 基础数据建设** | 7 个数据集与字段 schema；`hanzi` v3 18 字段（笔画来源含版本/校验状态/更新时间）、`classics` 10 字段、`knowledge` v3 含 `relatedEntries` 声明式关联；来源/授权证据/记录版本/审核/导入/导出/回滚；字段规范、分体系笔画与兼容风险 | 迁移 0003/0006/0007/0008；[数据库设计](database-design.md)；`internal/modules/datacenter` 测试；管理端 E2E；[数据授权清单](r1-data-license-checklist.md) | 管线完成；**真实数据 0 条**，汉字/五行/典籍/天文/占星授权与版本未关闭，不能视为 DATA-01 至 DATA-08 数据验收；`knowledge` 关联为声明式 JSON 字段，独立关系表/反向索引未建 |
| **R1-04 后台资料中心** | 单条维护、停用/启用、CSV/XLSX/JSON 导入预览、映射、错误行、重复/缺失检查、摘要防过期、跳过错误行、错误行/跳过行报告、批次回滚冲突报告、导出、来源授权门禁、双人审核与审计；记录详情按不可变版本历史显示与上一版本的字段差异 | 资料中心 README；Go 单元/API/PostgreSQL 测试；管理端 37 步 E2E；导入模板（CSV/XLSX，仅表头与字段说明，空模板 `422 empty_file`）；浏览器上传→预览（错误行/跳过/映射失效）→重新预览→确认→回滚全链路；浏览器 JSON/XLSX 上传预览（仅预览不写库）；浏览器 CSV/JSON/XLSX 导出下载；预览错误行报告与批次跳过行报告（`row,key,column,field,code,message`，公式前缀防护、浏览器生成不写库）下载；来源表单授权门禁/创建/编辑与记录停用/启用；审核驳回→重新提交→通过浏览器流程；版本差异单元/组件/浏览器断言；审计多条件、日期范围与请求编号精确筛选（不区分大小写，一个请求可写多条审计）、筛选后总数、审计日志 CSV 导出 | 工程通过（合成夹具）；真实来源和内容、运营签署待外部；无真实业务记录 |
| **R1-05 规则与引擎框架** | 代码算法只读；规则版本草稿/提交/验证门禁/双人审批/发布/自动退役/回滚起草；规则影响分析真实计数；**基础资料变更前影响分析**（规则 dataRefs 精确匹配、模块/字段、`autoRecompute=false`、R1 历史结果引用不可统计；记录页与导入确认前均展示）；API 启动幂等系统基线；验证中心 9 个历法 + 3 个工程样例；算法清单返回 `parametersConsumed` 能力且管理端三处提示 R1 参数尚未消费 | `internal/rules` 测试；`TestDataCenterDatasetImpact`；导入预览 API 测试；管理端 E2E（含停用与基于已停用版本起草回滚草稿）；[ADR-0003](adr/0003-r1-data-rules-offline.md) | 框架通过；R1 引擎不消费后台规则参数，验证为算法级；R2 须实现发布版本读取、参数 schema 校验与参数级黄金样例；基础资料历史结果引用统计待 R2 引擎消费资料后补齐；**R1 未提供管理员发起重算入口**，R2 引擎接入后实现并须新建记录/保留旧版 |
| **R1-06 R2 规则与数据准备** | 无已批准 R2 规则/数据；已整理决策问题、范围建议、黄金样例模板、数据授权清单；六个验证类别为规划占位 | [G1 决策准备包](r1-g1-decision-pack.md)；[数据授权清单](r1-data-license-checklist.md)；[R1 黄金样例](r1-golden-samples.md) | **未完成**：D-01 至 D-04、OPEN-01/03/05、真实授权数据均待签；不得用占位类别或建议口径充当已批准规则 |
| **R1-07 桌面离线基础** | 本地 SQLite v2；加密本地档案/不可变出生版本；离线历法快照与本地记录；数据包下载、SHA-256/结构/冷启动校验；12 项离线验证；R0 诊断保留；`windowtest` 构建标签 + WebView2 CDP 真实窗口自动化 | [桌面 R1 验证记录](../apps/desktop/docs/R1-VERIFICATION.md)；默认 65 个 Go 测试（`e2e` 标签 +1 桥接）；版本化 63/63 无头 E2E（`scripts/desktop-e2e.ps1`）与 63/63 真实窗口（`scripts/desktop-window-e2e.ps1`）；Windows exe | 工程通过；ADR-0004 为待签提案（G1 前置）；D-07 平台/签名/升级待签；无账号/不上传/云同步按 R5，不宣称跨设备 |
| **R1-08 验证与数据责任** | 验证分类骨架、12 个真实黄金样例、回归运行与审计；数据来源/版权/授权清单；DST 缺口/回拨重叠/夏季偏移、历史中国/南半球时区、立春/冬至规范名称与当地日期的自动化样例；同步/删除语义需求与提案 | 验证中心 API/UI；[R1 黄金样例](r1-golden-samples.md)；[数据授权清单](r1-data-license-checklist.md)；`pkg/core/calendar` 测试；Docker/PostgreSQL 实测日历验证 9/9；管理端浏览器 E2E 运行 calendar 9/9 并显示 C-09；[ADR-0004](adr/0004-r1-sync-conflict-and-deletion.md) | 工程样例通过；汉字笔画/五行/频率等专项核对需真实授权数据与领域负责人，当前无法完成；夏令时/节气领域标准签署仍待 R1-06 |

## 3. 已执行验证基线

| 验证 | 结果 | 证据位置 |
|---|---|---|
| Go `gofmt` / `go vet ./...` / `go test ./... -count=1` | 通过；覆盖审计筛选、资料中心、规则、档案/导出、历法、任务等 | 本地运行；CI 配置 `-race`（本机 `-race` 受运行库限制） |
| PostgreSQL 集成 | PostgreSQL 17 迁移 0001–0008（`schema_migrations` 含 0008，`hanzi` schema v3/18 字段、`knowledge` schema v3/7 字段）；`TestPostgresFoundation` 与资料中心 PostgreSQL 测试通过；审计筛选与通配符字面转义在真实 PostgreSQL 通过 | `internal/infrastructure/database/postgres_integration_test.go`、`internal/modules/datacenter/postgres_integration_test.go`；Docker E2E |
| Web | `typecheck/test/build` 通过；18 文件、155 用例；正式化浏览器 E2E 9 步、0 console error（含本人导出真实下载）；结果 `apps/web/docs/r1-e2e-results.json` | `apps/web` 测试；`apps/web/e2e/r1_ui_e2e.py`；Web 截图 `r1-*.png` |
| Admin | `typecheck/test/build` 通过；14 文件、164 用例；37 步真实浏览器 E2E、0 非预期 console error；截图 25 张（含 calendar 9/9、C-09、R1 参数边界提示、五条件审计筛选、请求编号精确筛选（1/47）、审计 CSV 导出、资料记录页变更前影响分析、浏览器导入预览/错误行跳过/JSON-XLSX 预览/回滚、来源表单授权门禁、记录停用与版本差异、规则回滚草稿）；记录审核驳回→重新提交→通过、浏览器 CSV/JSON/XLSX 导出下载、导入模板下载与空模板拒绝、预览错误行报告与批次跳过行报告下载由 E2E 覆盖 | [管理端 R1 验证记录](../apps/admin/docs/r1-verification.md)、[r1-e2e-results.json](../apps/admin/docs/r1-e2e-results.json) |
| 桌面 | 默认 65 个 Go 顶层测试（另 2 个辅助函数；`e2e` 标签 +1 桥接测试）；同一时间戳下数据包历史与历法记录按插入顺序最新在前（`rowid` 并列）；`gofmt`/`go vet ./...` 通过、`govulncheck ./...` 无漏洞、`go vet -tags windowtest ./...` 通过；Wails 重建（新哈希，见验证记录）；63/63 无头 E2E 与 63/63 真实窗口 WebView2 E2E、0 未预期 console/page error；新 exe 的 v1→v2 隔离冒烟通过 | [桌面 R1 验证记录](../apps/desktop/docs/R1-VERIFICATION.md)、[r1-e2e-results.json](../apps/desktop/docs/r1-e2e-results.json)、[r1-real-window-e2e-results.json](../apps/desktop/docs/r1-real-window-e2e-results.json) |
| 数据库设计（DATA-09） | 根库迁移 `0001`–`0008` 与桌面本地 schema v2 逐表写入 [数据库设计](database-design.md)；根库 22 表、桌面 8 表、7 数据集 schema、删除/保留语义与 PRD 九类逻辑实体映射；两个一致性测试校验文档表清单与真实迁移/schema 完全一致；R2+ 业务实体与 `knowledge` 独立关系表缺口明确标注未实现 | [数据库设计](database-design.md)；`internal/infrastructure/database/schema_doc_test.go`、`apps/desktop/schema_doc_test.go` |
| 数据库迁移升级路径 | `TestSchemaUpgradePreservesLegacyReferenceRows`：从 0006 schema 开始写入旧 `hanzi`/`knowledge` payload 与来源（合成），走生产 `Migrate` 升级到 0008；迁移账本含全部 8 个版本、`hanzi`/`knowledge` schema v3、字段帮助包含新字段、旧 payload 与来源行字节不变 | `internal/infrastructure/database/schema_upgrade_test.go` |
| 知识关联（ADM-08） | `knowledge.relatedEntries`（schema v3）结构校验：目标数据集/key 必填并按目标数据集键规则校验、relation/note 长度、未知字段、重复、自指；SQLite 单元与 API 测试通过；PostgreSQL 17 迁移 0007 实测；API 写入合法关联成功、非法目标 422；不要求目标已存在（声明式）、无反向索引；无真实知识与关联数据 | `internal/modules/datacenter/validation.go`、`datacenter_test.go`、`internal/api/datacenter_test.go`、`docs/database-design.md` |
| 基础资料影响分析（ADM-11） | 只读接口 `GET /api/v1/admin/data/datasets/{key}/impact`；`ImpactForDataRef` 按 `dataRefs` 精确匹配规则版本（全部状态 + 已发布计数、模块/字段），`autoRecompute=false`、`history.supported=false` 并披露 R1 引擎不消费基础资料；管理端资料记录页展示“变更前影响分析”，导入预览返回 `dataImpact` 并在确认前展示“变更前规则影响”；规则/API/组件/接口归一化测试与浏览器 E2E 均通过；无虚构历史引用数 | `internal/rules/service.go`、`internal/api/handlers_datacenter.go`、`apps/admin/src/components/data/DataRecordsPanel.vue`、`apps/admin/src/components/data/DataImportsPanel.vue`、`apps/admin/src/test/DataPage.spec.ts`、`apps/admin/e2e/r1_admin_e2e.py` |
| 导入映射稳定性、状态清理与浏览器导入（ADM-04） | 修复 `previewStale` 对 JSON 键序敏感的问题：服务端按 Go 排序键序返回 `mapping`，文件列序不同会让首次预览立即显示“已过期”并拦截确认导入；改为按列名排序后的“列→目标”对比较；修复上一批次“导入已完成”卡片在选择新文件/切换数据集/重新预览/回滚当前批次后残留的缺陷；组件夹具改用服务端键序并断言首次预览不过期，新增新文件与回滚 clears 用例；浏览器 E2E 真实上传 `browser-import.csv`（辰）与 `browser-import-errors.csv`（宇+错误行甲）：错误行拦截→勾选跳过→忽略 notes 映射→过期拦截→重新预览→导入 1/跳过 1→批次回滚（停用 v2）；预览按钮/结果容器 `data-testid` 去重 | `apps/admin/src/components/data/DataImportsPanel.vue`、`apps/admin/src/test/DataPage.spec.ts`、`apps/admin/e2e/r1_admin_e2e.py`、[管理端验证记录](../apps/admin/docs/r1-verification.md) |
| 浏览器导出（ADM-03） | 管理端资料记录页点击 CSV/JSON/XLSX 导出，捕获同源下载 `reference-hanzi-<UTC>Z.{csv,json,xlsx}`；CSV 表头 `key,sourceId,char,…`；三种文件仅含启用记录 明/地，不含已回滚停用的 辰/宇；JSON 每条 `_meta.active=true`、`_meta.datasetId=hanzi`；XLSX 工作表 XML 含有效记录键 | `apps/admin/e2e/r1_admin_e2e.py`、[管理端验证记录](../apps/admin/docs/r1-verification.md) |
| 来源表单、引用计数与记录启停（ADM-03） | 浏览器创建并编辑第二个合成来源：已授权但缺许可名称/证据被本地拦截（不请求）、非法许可 URL 被拦截，补齐证据后创建成功；编辑时来源编码禁用，许可名称/版本更新并显示；`DataPage` 在记录/导入变更后同时重载数据集与来源，来源表“引用 4 条记录”随导入/回滚刷新（修复前停留在初始 2 条）；记录“地”经浏览器停用 v4 再启用 v5，历史保留；数据库实测 2 个来源、16 条记录版本、`source.created` 2 / `source.updated` 1 / `data.record.retired` 3 / `data.record.reactivated` 1 | `apps/admin/src/pages/DataPage.vue`、`apps/admin/src/test/DataPage.spec.ts`、`apps/admin/e2e/r1_admin_e2e.py`、[管理端验证记录](../apps/admin/docs/r1-verification.md) |
| 规则停用与回滚草稿（ADM-05/ENG-03） | 浏览器停用已发布 `1.0.4`：不填停用备注被本地拦截，填写后状态“已停用”、生命周期记录备注、仍可起草回滚；基于已停用 `1.0.4` 起草回滚：不填备注被拦截，填写后生成 `1.0.5 draft`（`based_on_id` 指向 `1.0.4`、复制参数 `{"multiplier":4}`、保留 scope/dataRefs/affectedFields、不自动发布），`1.0.4` 保持已停用；数据库 `sample.formula` 版本 4 条（1.0.0/1.0.4 retired、1.0.1/1.0.5 draft，当前无 published），`calendar.baseline 1.0.0` 仍 published；`reviewer2` 规则审计 5 条（reviewed 1、published 1、retired 2、rollback_drafted 1）供审计筛选验证 | `apps/admin/e2e/r1_admin_e2e.py`、`internal/rules/service.go`、[管理端验证记录](../apps/admin/docs/r1-verification.md) |
| 导入模板与空模板拒绝（ADM-04） | `GET /api/v1/admin/data/datasets/{key}/import-template?format=csv|xlsx`（读权限，缺省 CSV）：表头与导出一致且只有表头，不预置数据；XLSX 含 `data` 与“字段说明”两个工作表；未知数据集 404、非法格式 422；服务/API 测试覆盖权限、CSV 表头、XLSX 两表与字段说明、非法参数；浏览器下载 CSV/XLSX 模板并断言内容；上传未填写模板 → `422 empty_file`，不生成空批次；模板下载不写库（E2E 后计数不变） | `internal/modules/datacenter/import_template.go`、`internal/modules/datacenter/import.go`、`internal/api/handlers_datacenter.go`、`apps/admin/src/components/data/DataImportsPanel.vue`、`apps/admin/e2e/r1_admin_e2e.py` |
| 导入错误行/跳过行报告（ADM-04） | 预览错误行与批次跳过行均可下载 CSV 报告：列 `row,key,column,field,code,message`（一行错误一条；缺失列/字段/错误码留空），记录键 `key` 取自后端错误条目（预览与批次 `errors_json` 均含行号/键/列/字段/错误码/信息）；逗号、引号、换行按 CSV 引号规则转义，`= + - @`、Tab、CR 开头单元格加 `'` 前缀防表格公式注入；文件名为 `mingli-import-errors-<dataset>-<UTC>Z.csv` / `mingli-import-skipped-<dataset>-<UTC>Z.csv`（数据集标识清理）；报告在浏览器内由已加载数据生成并下载，不调用 API、不写审计、不改变预览/批次状态。浏览器 E2E 下载并校验：预览错误报告 3 行与页面 3 条错误一致（行 2/甲/`strokeSystems` 等），批次跳过行报告 3 行与 PostgreSQL 中跳过行 2 的 `errors_json` 三条 `invalid_value` 一致（`strokeSystems`/`categories`/`wuxing`）；`dataCenter.spec.ts` 覆盖表头、逐错误行、缺省、转义、公式前缀、文件名；E2E 后 `audit_logs` 72、`audit.exported` 1 条，报告下载未新增审计或批次 | `apps/admin/src/lib/importReport.ts`、`apps/admin/src/lib/download.ts`、`apps/admin/src/components/data/DataImportsPanel.vue`、`apps/admin/src/api/data.ts`、`packages/contracts/src/index.ts`、`apps/admin/e2e/r1_admin_e2e.py` |
| 记录版本字段差异（ADM-04） | 记录详情按不可变版本历史计算“与上一版本相比”的字段差异：新增/修改/删除字段按名称稳定排序并以标签展示，可展开查看前后值；对象键序不敏感、数组顺序敏感、空载荷/`null` 一致、缺失侧标注“原版本未设置/新版本已移除”、长值截断、最旧版本显示“初始版本”；`dataCenter.spec.ts` 4 个用例与 `DataPage.spec.ts` 只读详情断言（`strokeSystems 修改`、`notes 新增`、`合成备注`）；浏览器 E2E 在“地”详情断言 `notes 修改` 与“查看字段变化值”；仅展示、不写回历史或改变记录版本（DB 计数与上一轮一致） | `apps/admin/src/lib/recordDiff.ts`、`apps/admin/src/components/data/RecordDetailDrawer.vue`、`apps/admin/src/test/dataCenter.spec.ts`、`apps/admin/src/test/DataPage.spec.ts`、`apps/admin/e2e/r1_admin_e2e.py` |
| JSON/XLSX 导入预览与审核驳回重提（ADM-04） | 浏览器上传合成 `browser-format.json`（云）与 `browser-format.xlsx`（星），两种格式均自动映射 `key`/`strokeSystems` 等、预览显示 0 错误行与“变更前规则影响”，且不产生批次（批次仍 3 条，仅预览）；记录“测”经 root 提交、reviewer2 驳回（状态“已驳回”并保留备注）、root 重新提交、reviewer2 通过，版本历史 v1 创建/v2 编辑/v3 提交/v4 驳回/v5 重新提交/v6 通过；数据库实测 `测 v6 approved active`、记录版本 18、`data.record.submitted` 3、`data.record.reviewed` 3；CI 的 E2E 依赖新增 `openpyxl==3.1.5` 生成合成 XLSX | `apps/admin/e2e/r1_admin_e2e.py`、`apps/admin/e2e/r1_record_review_e2e.py`、`.github/workflows/ci.yml`、[管理端验证记录](../apps/admin/docs/r1-verification.md) |
| 审计日志筛选导出与请求编号回溯（ADM-12） | 列表与导出新增 `requestId` 精确筛选（不区分大小写、不接受前缀，非法值 422 `validation_failed`；空值视为不限制），一个请求写入的多条审计（如审批发布同时写入 `rule.reviewed`/`rule.published`/`rule.retired`）一并返回并可与其他条件组合；`GET /api/v1/admin/audit-logs/export` 使用与列表相同筛选（动作/操作者包含、资源/结果/请求编号精确、UTC 时间范围），按时间倒序导出最多 5000 条、11 列 CSV（id、created_at、action、actor_user_id、actor_email、resource_type、resource_id、result、request_id、ip、details_json）；响应 `Content-Disposition: attachment` 文件名 `mingli-audit-logs-<UTC>.csv`，UTF-8 无 BOM；空结果 `422 empty_export`、超限 `422 export_too_large`（`details.total/maxRows`，不静默截断）；`= + - @`、Tab、CR 开头的单元格加 `'` 前缀防公式注入；成功导出在返回文件前写入 `audit.exported`（`resource_type=audit_log`、details 含行数、归一筛选与 `requestId`），导出文件不含该新事件，被拒绝的导出不写审计；管理端“导出筛选结果（CSV）”按已应用筛选下载、空结果禁用，浏览器实测请求编号筛选（大写输入）命中 1/47 行且每行 requestId 一致、重置后恢复、未筛选导出 47 行与页面总数一致；运行栈实时验证 `60638be05c90e93b01e30f56` 返回 3 条（审核/发布/自动停用），叠加动作筛选 1 条，按该编号导出 3 行 CSV；API 测试覆盖筛选、日期、请求编号大小写与组合、表头、公式前缀、details 往返、空/超限/非法与审计；前端新增 `audit.exported`/`audit_log` 映射（34 动作/13 类资源） | `internal/modules/audit/audit.go`、`internal/api/audit_export.go`、`internal/api/audit_filter_test.go`、`apps/admin/src/pages/AuditPage.vue`、[管理端 R1 验证记录](../apps/admin/docs/r1-verification.md) |
| 笔画来源元数据（DATA-02） | `strokeSystems` 条目新增可选 `sourceVersion`/`status`/`updatedAt`（schema v3）；`TestHanziStrictValidationAndNormalization` 覆盖合法归一（`updatedAt` +08:00 → UTC）与类型/长度/枚举/RFC3339 错误；schema 帮助字段同步；旧条目兼容；SQLite 与 PostgreSQL 17 迁移 0008 实测；无真实笔画数据 | `internal/modules/datacenter/validation.go`、`datacenter_test.go`、`internal/api/datacenter_test.go`、`docs/database-design.md` |
| 桌面真实窗口（WebView2） | `windowtest` 测试构建 + Playwright CDP 连接真实 Wails 窗口：63/63 检查（真实运行时、内嵌生产资源、真实 Go 绑定、隔离 SQLite/显式测试密钥）；生产 exe 设置同一端口环境变量时不监听 19222、CDP 不可达；未使用 CUA，无 OS 桌面级截图 | [桌面 R1 验证记录 §6](../apps/desktop/docs/R1-VERIFICATION.md)、[r1-real-window-e2e-results.json](../apps/desktop/docs/r1-real-window-e2e-results.json)、`apps/desktop/docs/screenshots/real-window/` |
| 登录失败限流（安全质量门禁） | 用户端/管理端登录：同一入口+归一化邮箱+IP 默认 15 分钟内 10 次拒绝后返回 `429 too_many_attempts`（`Retry-After` 与 `retryAfterSeconds`），成功登录重置账号桶；同 IP 跨账号 50 次失败触发 IP 桶且成功不清 IP 桶；管理员角色拒绝计入失败；被限流请求先于身份校验、不写失败审计但记录告警日志；配置项 `LOGIN_MAX_FAILURES`/`LOGIN_MAX_IP_FAILURES`/`LOGIN_FAILURE_WINDOW` 默认 10/50/15m 并启动校验；限流器单测、API 测试与配置测试通过；Docker 实测管理端与用户端各 10×401→429（`Retry-After: 900`），同 IP root 登录 200，`identity.login_failed` 20 条；进程内计数（R1 单 API、重启清零，多副本需共享存储） | `internal/api/login_limit.go`、`internal/api/auth.go`、`internal/api/login_limit_test.go`、`internal/api/login_throttle_test.go`、[ADR-0005](adr/0005-login-throttling.md) |
| 容器 | 最终 API/Web/Admin 镜像构建；PostgreSQL 17 五服务栈健康启动；管理端 E2E 在最终镜像上通过；验证后清理 | [R1 进展](r1-progress.md) 的审计筛选轮次记录 |
| CI 全栈冒烟 | 扩展后的 `compose-smoke` API 断言在本地 Docker/PostgreSQL 17 栈按同一脚本等价执行通过（未知时间 v2、导出、401、审计四条件筛选与总数）；随后在同一栈按 CI 顺序运行管理端三组（主流程 37 步、补验两项）与用户端 E2E（9 步）通过；工作流 YAML 解析通过 | [CI 工作流](../.github/workflows/ci.yml)、[R1 进展](r1-progress.md)；**GitHub 远端 Actions 未运行，不宣称 CI 已通过** |
| CI 桌面 E2E | `desktop` 作业先运行 `gofmt`、`go vet ./...`、`go vet -tags windowtest ./...`（仅编译真实窗口测试接缝）、`govulncheck ./...`、`go test -count=1 ./...`，在 `wails3 build` 后清理旧证据、运行 `scripts/desktop-e2e.ps1`（`e2e` 标签桥接 + 隔离 SQLite + 显式测试密钥 + 无头 Edge）并上传结果 JSON/截图；真实窗口脚本仅本地执行，不进入 CI；本地按相同顺序完整模拟通过（门禁全过、E2E 63/63） | [CI 工作流](../.github/workflows/ci.yml)、[桌面验证记录](../apps/desktop/docs/R1-VERIFICATION.md)；**GitHub 远端 Actions 未运行，不宣称 CI 已通过** |

说明：当前证据全部使用合成/测试夹具或代码基线；**没有真实汉字、典籍、天文/占星数据记录**。`go test -race` 本机不可用，CI 在 Ubuntu 执行，不能将本机未运行的竞态检查写成本地通过。

## 4. 关闭 G1 所需的输入与责任

| 输入 | 责任角色 | 当前缺口 | 关闭后解锁 |
|---|---|---|---|
| OPEN-04/05/06/07/08 来源、许可与版本证据；按批次导入与审核 | 数据/法务/领域 | 无已批准真实来源与数据；当前 7 个数据集为空 | DATA-01 至 DATA-08、命名/占星/典籍/地理数据验收 |
| OPEN-01、OPEN-03、OPEN-05；D-01 至 D-04 | 领域/产品 | 无已签署八字/占星/黄历规则、流派集合、合盘人数与首期范围 | R1-06 标准样例、R2 首批业务实现与验证类别 |
| ADR-0004 的 D-08/OPEN-11 设计基线；D-10 备份/保留/法域 | 产品/技术/法务 | 提案已交付、未签署；当前硬删除无墓碑/备份传播，R1 不实现同步 | R5-02 设计输入；删除闭环与备份恢复方案 |
| D-06/D-07/D-09/D-13/OPEN-12 等 R0 遗留复核 | 产品/安全/发布/运维 | 之前已列于 G0；正式签署未完成 | 正式认证、桌面发布矩阵、性能/备份/部署目标与 PWA 范围 |
| R2 引擎参数消费与参数级验证 | 工程 + 领域 | 当前仅算法级验证；引擎用代码基线 | 规则发布能真实改变计算并可解释、可回滚 |

关闭流程：

1. 责任人先签署 [G1 决策准备包](r1-g1-decision-pack.md) 中的适用项与 [ADR-0004](adr/0004-r1-sync-conflict-and-deletion.md)（若接受设计基线）；D-08/OPEN-11 的最终同步协议在 R5-02 实现前复核。
2. 按 [数据授权证据清单](r1-data-license-checklist.md) 完成来源登记、授权证据核对与导入/审核，留存批次与核对记录。
3. 领域负责人给出书面规则与标准样例后，工程才可将相应验证类别从规划占位转为可运行，并按 R2 要求消费已发布规则参数。
4. 重新运行本文件的证据项与 G1 条件核对，由 G1 评审责任人签署结论；在此之前 **R1/G1 保持未通过**。

## 5. 下一步

1. 业务、领域、数据、法务/隐私与安全负责人逐项签署待确认决策，优先关闭真实数据来源/授权与 R2 首期规则口径。
2. 工程继续只做不依赖未签决策的质量工作（边界测试、安全门禁、可观测性、桌面/D-07 范围内的收口）；不得自造流派、默认值或授权数据。
3. 针对同步与删除，先取得 ADR-0004 签署和 D-10 结论，再启动 R5-02 协议设计与故障注入；R1 不实现云同步。
