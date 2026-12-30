# R1 阶段进展与验证记录

- 日期：2026-12-30
- 分支：`feature/r1-data-foundation`
- 第一批提交：`a313cd1`（加密人物档案、历法基础、R1 用户端与 Docker）
- 第二批：基础资料中心、规则/验证中心、管理后台两页面、桌面 R1 离线工作台
- 第三批收口：出生版本历法结果加密快照、算法/规则版本持久化与影响分析真实计数
- 第四批收口：API 启动时幂等注册代码规则基线，规则中心开箱即可查看当前线上基线与影响分析
- 第五批收口：`hanzi`/`classics` 字段 schema v2，补全 DATA-01/02/05 的规范等级、康熙部首、分体系部外笔画/部首、兼容性风险与条目级授权说明
- 第六批收口：数据来源“已授权”必须有许可名称与授权依据（API + 管理端校验），并形成 R1/G1 决策准备包与数据授权清单
- 第七批收口：用户本人数据导出（SEC-05 部分）：仅本人拥有的档案、全部出生版本/历法快照、已授予分享与工程记录；附件下载、禁止缓存、导出审计与隐私排除项
- 第八批收口：管理端审计日志多条件查询/筛选（ADM-12）：动作/操作者包含匹配、资源类型/结果精确匹配，筛选作用于总数与分页；补齐 R0/R1 33 个审计动作中文映射、输入校验与 LIKE 字面转义
- 第九批（G1 准备）：交付 [ADR-0004 同步/冲突/删除语义提案](adr/0004-r1-sync-conflict-and-deletion.md)（R1-07 设计前置，待签）与 [R1 验收追踪矩阵](r1-acceptance.md)；逐项核对 R1-01 至 R1-08 与 G1 条件，不改变 R1/G1 未通过结论
- 第十批：CI 全栈容器冒烟覆盖未知时间 v2、本人数据导出（附件/范围/隐私/未认证 401）与审计四条件筛选（行与总数）；本地按工作流提取脚本等价执行通过
- 第十一批：修复冬至节气名称暴露 `DONG_ZHI` 内部别名的问题，统一为规范中文“冬至”；新增 C-09 冬至当地日期黄金用例及历史中国/南半球/欧洲 DST、跨年节气名称边界的自动化测试
- 第十二批：管理端浏览器 E2E 新增验证中心运行 calendar 黄金用例，真实 UI/API/PostgreSQL 验证 9/9 与 C-09；E2E 共 19 步、0 非预期 console error，新增截图 16/17
- 第十三批：审计日志增加日期范围筛选（管理端按本机自然日含起止、API 按 RFC3339 `from` 包含 / `to` 排他），补齐 API 边界测试与组件测试；管理端 E2E 五条件筛选通过。另修复任务租约测试的时间竞态
- 第十四批：CI `compose-smoke` 增加 Python 3.11、Playwright 1.60.0 Chromium 安装及三组管理端浏览器 E2E（主流程、记录表单、双管理员审核）和证据 artifact；本地按 CI 顺序在同栈复跑通过
- 第十五批：用户端浏览器 E2E 正式化至 `apps/web/e2e/r1_ui_e2e.py`，增加步骤与机器可读结果并接入 CI；本地按完整 CI 顺序（compose-smoke → 管理端三组 → 用户端）同栈执行通过
- 第十六批：算法清单新增 `parametersConsumed` 运行时能力标记；管理端规则列表、规则详情参数区与验证中心明确提示 R1 引擎尚未消费发布参数，并补充 API、组件与浏览器 E2E 断言
- 第十七批：桌面无头浏览器 E2E 正式化——桥接移入 `apps/desktop/e2e_bridge_test.go` 并加 `e2e` 构建标签，驱动移入 `apps/desktop/e2e/run-e2e.mjs`（脚本目录解析截图路径、支持浏览器覆盖、输出 `docs/r1-e2e-results.json`），新增 `scripts/desktop-e2e.ps1` 统一启停桥接/隔离数据库/显式测试密钥并接入 Windows CI `desktop` 作业；本地复跑 63/63
- 第十八批：Windows `desktop` CI 作业补齐独立 Go module 质量门禁——`gofmt`、`go vet ./...`、`govulncheck ./...`、`go test -count=1 ./...`，随后 `wails3 build` 与桌面 E2E；本地按相同顺序完整模拟通过（含重建 exe 与构建后 63/63 E2E）
- 第十九批：新增 `windowtest` 测试构建标签与 WebView2 回环调试参数接缝（默认构建返回 nil，生产 exe 不启用），`run-e2e.mjs` 支持经 CDP 驱动真实 Wails 窗口；同一套 63 项检查在**真实窗口/真实运行时/内嵌生产资源/真实 Go 绑定**下 63/63 通过，并验证生产 exe 不监听调试端口；重建发布 exe（新哈希）并重跑 v1→v2 迁移冒烟
- 第二十批：新增 [数据库设计](database-design.md)（DATA-09）：迁移 `0001`–`0006` 的 22 张根库表、8 张桌面本地表逐表字段/键/索引/删除语义、7 个数据集字段 schema、R2+ 逻辑实体映射与未实现边界；新增根库与桌面两个一致性测试，校验文档表清单与真实迁移/本地 schema 一致
- 第二十一批：ADM-08 知识关联落地——迁移 `0007` 为 `knowledge` 增加 `relatedEntries`（schema v3），严格校验目标数据集/key、可选关系名/备注、重复与自指；API/服务/导入导出沿用通用版本、审核、回滚路径；补充 SQLite/PostgreSQL 迁移与 API/校验测试，重建镜像并在 7 迁移栈重跑容器冒烟、管理端与用户端 E2E，更新数据库设计与资料中心文档
- 第二十二批：DATA-02 笔画来源元数据——迁移 `0008` 将 `hanzi` 升为 schema v3，每条 `strokeSystems` 来源可记录 `sourceVersion`、`status`、`updatedAt`；校验类型/长度/枚举/RFC3339 并归一 UTC，旧条目兼容；补充单元/API/SQLite/PostgreSQL 测试，重建镜像并在 8 迁移栈重跑容器冒烟与三端 E2E 证据，同步数据库设计与资料中心文档
- 第二十三批：新增迁移升级路径回归测试 `TestSchemaUpgradePreservesLegacyReferenceRows`——先应用 0001–0006 并写入旧 schema 下的 `hanzi`/`knowledge` 记录与来源，再走生产 `database.Migrate` 升级到 0008，验证迁移账本、schema v3、`fields_json` 合法且含新帮助字段、旧 payload 与来源数据不变；同时修复桌面数据包历史与历法记录在相同时间戳下依赖随机 UUID 排序的偶发缺陷，改用插入顺序（`rowid`）作为并列次序并用固定时钟回归
- 第二十四批：ADM-11 基础资料变更前影响分析——新增只读数据集影响接口 `GET /api/v1/admin/data/datasets/{key}/impact`（按规则 `dataRefs` 精确匹配，返回全部状态引用规则、已发布数、模块/字段、`autoRecompute=false` 与 R1 历史结果引用不可统计边界）；管理端资料记录页展示“变更前影响分析”；补齐规则/API/组件/接口归一化测试与浏览器 E2E 断言；重建镜像并在 8 迁移栈重跑容器冒烟、管理端（152 用例）与用户端 E2E
- 第二十五批：ADM-11 延伸至批量导入确认前——导入预览接口（`POST /api/v1/admin/data/imports/preview`）在原有预览结构上增补只读 `dataImpact`（复用 `ImpactForDataRef`，含数据集、引用规则、已发布数、模块/字段、`autoRecompute=false` 与历史边界）；管理端导入预览面板新增“变更前规则影响”，与“变更前影响分析”展示同一口径；补齐 API/组件/接口归一化测试与 seed 浏览器 E2E 断言，重建镜像并在 8 迁移栈重跑容器冒烟、管理端（19 步）与用户端（9 步）E2E
- 第二十六批：管理端导入浏览器全链路与映射过期缺陷修复——浏览器 E2E 真实上传 `browser-import.csv`→预览（`dataImpact`）→确认导入“辰”→批次详情回滚（停用 v2、历史保留）；该流程暴露并修复 `previewStale` 对 `mapping` JSON 键序敏感的真实缺陷（Go 排序键序与文件列序不同会让首次预览立即“已过期”并拦截确认导入），改为按列名排序后的列/目标对比较，组件夹具改用服务端键序并断言首次预览不过期；预览按钮与结果容器 `data-testid` 去重（`import-preview` / `import-preview-result`）；主流程 E2E 扩至 21 步、截图 19 张，重建镜像并在 8 迁移栈重跑容器冒烟、管理端三组与用户端 E2E
- 第二十七批：管理端导入错误行/跳过/映射失效与导出浏览器验证，并修复成功卡片残留——浏览器 E2E 上传 `browser-import-errors.csv`（1 有效 宇 + 1 错误 甲），验证错误行拦截且不生成批次；勾选“跳过错误行”后过期、将 notes 映射改为忽略仍过期并拦截，重新预览后过期消失、未映射 `extra` 列自动忽略，确认导入“导入 1 行 · 跳过 1 行”，批次行明细含 宇 已写入 / 甲 已跳过，回滚后 宇 停用 v2；该流程暴露上一批“导入已完成”卡片在新预览/回滚后残留的缺陷，选择文件、切换数据集/来源、重新预览、开始应用与回滚当前批次均清空 `appliedBatch`，新增组件用例覆盖新文件与回滚清零；浏览器真实点击 CSV/JSON/XLSX 导出并校验 `reference-hanzi-*` 下载仅含启用记录 明/地、排除已停用 辰/宇（XLSX 校验工作表 XML）；主流程 E2E 扩至 24 步、截图 20 张，前端 153 用例，重建镜像并在 8 迁移栈重跑容器冒烟、管理端三组与用户端 E2E
- 第二十八批：来源表单、引用计数与记录启停浏览器验证，并修复来源计数过期——浏览器 E2E 在导入/回滚后切到“数据来源”，断言 `Admin UI 合成来源` 显示“引用 4 条记录”；该断言暴露记录/导入变更后只刷新数据集、不刷新来源导致来源引用计数停留旧的缺陷，`DataPage` 新增 `reloadReferenceData`，记录/导入变更同时重载数据集与来源，组件断言记录创建与导入应用后 `dataApi.sources` 再次调用；浏览器创建第二来源 `ui-synthetic-second`：已授权但缺许可名称/证据被本地拦截（不请求）、非法许可 URL 被拦截，补齐证据后创建成功；编辑时来源编码禁用，许可名称/版本更新并显示；记录“地”经详情停用 v4 再启用 v5（历史保留）；新增截图 21/22，主流程 E2E 扩至 27 步、截图 22 张，重建镜像并在 8 迁移栈重跑容器冒烟、管理端三组与用户端 E2E
- 第二十九批：规则停用与回滚草稿浏览器验证——已发布 `sample.formula 1.0.4` 经详情停用：不填停用备注被本地拦截，填写备注后状态“已停用”、生命周期记录备注、停用入口消失且仍提供回滚起草；随后基于已停用 `1.0.4` 起草回滚：不填回滚备注被拦截，填写后生成 `1.0.5 draft`（`based_on_id` 指向 1.0.4、参数复制 `{"multiplier":4}`、scope/dataRefs/affectedFields 保留、不自动发布），`1.0.4` 保持已停用；`sample.formula` 当前无 published 版本（1.0.0/1.0.4 retired、1.0.1/1.0.5 draft），`calendar.baseline 1.0.0` 仍 published；`reviewer2` 规则审计增至 5 条（reviewed/published 各 1、retired 2、rollback_drafted 1），审计五条件筛选相应由 3 条更新为 5 条；新增截图 23，主流程 E2E 扩至 29 步、截图 23 张；容器冒烟、管理端三组与用户端 E2E 重跑通过
- 第三十批：导入模板与空模板拒绝——新增只读接口 `GET /api/v1/admin/data/datasets/{key}/import-template?format=csv|xlsx`：CSV/XLSX 仅含与导出一致的表头（`key,sourceId,<字段 key>`），不预置业务数据，XLSX 另含“字段说明”工作表（字段/中文名/类型/必填/说明/可选项），导入只读首个 `data` 工作表；未知数据集 404、非法格式 422；管理端导入面板新增 CSV/XLSX 模板下载（同源 GET，只读账号不显示）；预览/应用对只有表头的文件返回 `422 empty_file`，不再产生空批次；服务/API/组件测试与浏览器下载/空模板拒绝 E2E 通过；模板下载与空模板预览不写库（E2E 后计数与上一轮一致）；同时在验收文档与 ADR-0003 明确披露 **ADM-11 管理员发起重算入口未实现**（R1 引擎不消费规则/资料；R2 引擎接入后实现新建记录/保留旧版）
- 第三十一批：记录版本字段差异——新增前端差异工具 `recordDiff.ts`（对象键序不敏感、数组顺序敏感、缺失侧标注、长值截断、按字段名稳定排序），记录详情版本历史逐版本显示“与上一版本相比”的新增/修改/删除字段标签，并可展开查看前后值；最旧版本显示“初始版本”；不改写任何历史 payload 或记录版本（DB 计数与上一轮一致）。`dataCenter.spec.ts` 新增 4 个差异用例（前端 14 文件/157 用例），`DataPage.spec.ts` 只读详情断言 `strokeSystems 修改`、`notes 新增`、`合成备注`；浏览器 E2E 在“地”详情断言版本差异与“查看字段变化值”；主流程仍 31 步/23 张截图，重建镜像并重跑容器冒烟、管理端三组与用户端 E2E
- 第三十二批：JSON/XLSX 导入预览与审核驳回重提浏览器验证——主 E2E 用 openpyxl 生成合成 XLSX，并构造合成 JSON，分别上传 `browser-format.json`（云）与 `browser-format.xlsx`（星）：两种格式自动映射 `key`/`strokeSystems` 等、预览 0 错误行与“变更前规则影响”、批次仍为 3 条（仅预览不写库）；新增截图 24，主流程扩至 32 步/24 张截图。审核补验脚本扩展为 root 提交 → reviewer2 驳回（状态“已驳回”、保留备注）→ root 重新提交 → reviewer2 通过；数据库实测 测 v6 approved、记录版本 18、`data.record.submitted/reviewed` 各 3 次；CI 的 E2E 依赖新增 `openpyxl==3.1.5`；重建镜像并重跑容器冒烟、管理端三组与用户端 E2E
- 第三十三批：登录失败限流（R1 安全门禁）——新增 API 进程内固定窗口限流器：账号+IP+入口桶默认 15 分钟 10 次、IP 桶默认 15 分钟 50 次；凭据错误、停用账号与管理员角色拒绝计入，内部错误不计；成功登录重置账号桶但不重置 IP 桶；超限返回 429 `too_many_attempts`、`Retry-After`（向上取整秒）与 `retryAfterSeconds`，并在身份校验前拒绝，不写失败审计、记录告警日志；配置项 `LOGIN_MAX_FAILURES`/`LOGIN_MAX_IP_FAILURES`/`LOGIN_FAILURE_WINDOW` 默认 10/50/15m，启动校验，`.env.example` 与 Compose 传递；新增限流器单测、用户端/管理端 API 测试与配置测试；Docker 实测两入口各 10×401→第 11 次 429（`Retry-After: 900`）、同 IP root 登录 200、`identity.login_failed` 20 条；管理端 32 步/用户端 9 步 E2E 与补充脚本在该构建上通过；新增 ADR-0005 说明单 API 进程内边界
- 第三十四批：审计日志 CSV 导出（ADM-12）——新增 `GET /api/v1/admin/audit-logs/export`：复用列表筛选与校验，按时间倒序导出最多 5000 条、11 列 CSV；空结果 `422 empty_export`、超限 `422 export_too_large`（`details.total/maxRows`，不静默截断）、非法筛选 `422 validation_failed`；以 `= + - @`、Tab、CR 开头的单元格加 `'` 前缀防公式注入；成功导出在返回文件前记录 `audit.exported`（`resource_type=audit_log`，details 含行数与归一筛选），导出文件不含该新事件，被拒绝的导出不写审计；管理端新增“导出筛选结果（CSV）”按钮（按已应用筛选下载、空结果禁用），前端审计映射扩至 34 动作/13 类资源；`AuditPage.spec.ts` 6 例、`audit.spec.ts` 34 例（Admin 14 文件/160 用例）；主 E2E 扩至 33 步/24 张截图（未筛选导出 47 行与页面总数一致、11 列表头、含资料与规则动作）；重建镜像并重跑容器冒烟、管理端三组与用户端 9 步 E2E；DB 实测 `audit.exported` 1 条（reviewer2，rows=47）、`audit_logs` 72、记录版本 18、3 个批次均回滚
- 第三十五批：审计日志按请求编号（requestId）回溯（ADM-12）——`audit.Filter` 新增 `RequestID`，列表与导出共用 `ParseFilter` 的 `requestId` 参数，按 `LOWER(request_id) = ?` 精确匹配且不区分大小写（不支持前缀），可与动作/资源/结果/操作者/日期组合；仅允许字母、数字、点、下划线和连字符且不超过 64 字符，非法 422 `validation_failed`；同一次请求写入的多条审计（审批发布并自动退役旧版时 `rule.reviewed` + `rule.published` + `rule.retired`）一并返回；`audit.exported` details 增加 `requestId`；管理端新增“请求编号（精确）”输入、前端校验、筛选摘要、分页保留与重置清空，导出 URL 同步携带 `requestId`；`audit.spec.ts` 扩至 35 例（新增请求编号校验 1 例）、`AuditPage.spec.ts` 仍 6 例但扩展筛选/导出断言（Admin 14 文件/161 用例）；主 E2E 扩至 35 步/25 张截图（读取首行编号并以大写输入，命中 1/47、摘要仅显示该编号、逐行 requestId 一致，重置恢复后导出 47 行）；重建镜像并重跑容器冒烟、管理端三组与用户端 9 步 E2E；实时 API/DB 复核：`60638be05c90e93b01e30f56` 一次请求写入 `rule.reviewed`/`rule.published`/`rule.retired` 三条，大写查询 `total=3`、叠加 `action=rule.published` 为 1、按该编号导出 11 列 3 行；`audit.exported` 2 条（rows=47 与 rows=3，后者记录 `requestId`），最终 `audit_logs` 74、记录版本 18、3 个批次均 `rolled_back`、记录/规则计数不变
- 第三十六批：导入错误行与跳过行 CSV 报告（ADM-04）——新增 `apps/admin/src/lib/importReport.ts`：统一 6 列 CSV（`row,key,column,field,code,message`，一行错误一条、缺省留空；逗号/引号/换行按 CSV 引号规则转义；`= + - @`、Tab、CR 开头单元格加 `'` 前缀防公式注入；UTF-8 无 BOM、`\n` 换行、确定性 UTC 文件名并对数据集标识清理）；`download.ts` 新增 `triggerTextDownload`（Blob + 临时对象 URL）；预览错误块新增“下载错误行报告（CSV）”，批次详情新增“下载跳过行报告（CSV）”（仅存在错误/跳过行时显示）；`ImportPreviewError` 新增可选 `key`，`dataApi` 归一化保留；报告由已加载数据在浏览器内生成，不调用 API、不写审计、不改变预览/批次状态；`dataCenter.spec.ts` 扩至 24 例（+3：表头/逐错误行/缺省、转义与公式防护、文件名），`DataPage.spec.ts` 仍 10 例但断言两处下载不额外调用 API、错误 key 归一化（`dataApi.spec.ts` 同步断言），Admin 14 文件/164 用例；主 E2E 扩至 37 步/25 张截图（预览错误报告 3 条与页面错误明细一致；批次跳过行报告 3 条与 DB `errors_json` 一致）；重建镜像并重跑容器冒烟、管理端三组与用户端 9 步 E2E；E2E 后 `audit_logs` 72、`audit.exported` 1（报告下载未新增审计）、记录版本 18、3 个批次均回滚
- 第三十七批：规则版本差异对比与同键版本历史（ADM-05/ADM-10）——新增只读接口 `GET /api/v1/admin/rules/{id}/versions`：以当前版本为入口返回同 `ruleKey` 全部版本（每页 100 拼接、最新在前、`total` 为全部同键版本数；未知 id 404；读取权限）；`ListFilter` 新增 `RuleKey`（经 ruleKey 格式校验），规则列表支持 `ruleKey` 精确筛选并可与其他条件/分页组合；新增 `apps/admin/src/lib/ruleDiff.ts`：语义版本排序、选取同键上一版本、参数结构差异（对象键序不敏感、数组顺序敏感）与治理字段白名单差异（名称、模块、算法版本、适用范围、规则说明、引用数据集、影响字段；排除版本号、状态、生命周期时间与变更备注）；`rulesApi.versions(id)` 与 `ruleKey` 列表参数；规则详情抽屉新增“与上一版本对比”区块（加载中、无更早版本、差异标签与前后值、加载失败警告+重试；不阻塞查看/验证/审批，刷新后重载）；`RulesPage.spec.ts` 扩至 12 例（+4：语义版本排序与上一版本选择、参数结构/治理字段对比、差异渲染、失败重试），Admin 14 文件/168 用例；主 E2E 扩至 38 步/26 张截图（1.0.4 对 1.0.1：`multiplier` 新增、`formula` 移除、名称/引用数据集变化；1.0.5 对 1.0.4：参数与治理字段无变化）；Go API 测试覆盖 ruleKey 筛选与版本接口；重建镜像并重跑容器冒烟、管理端三组与用户端 9 步 E2E；DB 复核 `sample.formula` 四个版本参数与对比一致，`audit_logs` 72、`audit.exported` 1、记录版本 18、3 个批次均回滚
- 第三十八批（本轮）：审计导出完整性摘要（ADM-12）——`GET /api/v1/admin/audit-logs/export` 计算最终 CSV 字节的 SHA-256 与字节数，写入 `audit.exported` details（`sha256`、`bytes`）并在响应头 `X-Content-SHA256` 返回同一小写十六进制值；摘要先于审计写入，记录与客户端收到的字节一致，导出文件被改动后重新计算的 SHA-256 将无法匹配留痕；审计页提示补充 details/响应头核验说明；Go API 测试断言响应头等于响应体 SHA-256、`audit.exported` 的 `sha256`/`bytes` 与导出内容一致（首次导出、日期筛选导出与 requestId 筛选导出），空/超限/非法导出不写审计的行为不变；主 E2E 扩至 39 步/27 张截图（计算下载 47 行 CSV 的 SHA-256 为 `a2c1e020…b888`、18062 字节，在审计页筛选 `action=audit.exported` 展开详情核对 `sha256`/`rows=47`/`bytes=18062` 一致）；Admin 168 用例不变、构建 1825 modules（JS 409.64 kB/gzip 122.56）；重建镜像并重跑容器冒烟、管理端三组与用户端 9 步 E2E；DB 实测 `audit.exported` 1 条（rows=47、bytes=18062、sha256=`a2c1e020…b888`）、`audit_logs` 72、记录版本 18、3 个批次均回滚
- 结论：**上述可运行范围均已完成并通过本地、PostgreSQL 集成与真实浏览器验证；R1 全阶段与 G1 尚未通过，不标记完成。**

## 1. 第一批已交付（a313cd1）

| 事项 | 实现 | 对应需求 |
|---|---|---|
| 统一人物档案 | 本人可管理多个档案；同一档案下保存多个出生信息版本；删除级联版本与分享 | PROF-01、PROF-05、ROLE-02 |
| 出生资料与不确定性 | 公历/农历/闰月，精确、约数、仅时辰、范围、未知五种准确度；未知不填时间、不用 12:00 默认值 | PROF-02、PROF-03、TIME-02 |
| 出生地与时区 | IANA 时区、经纬度与来源、时区确认标记、国家/省市/地点；Go 内嵌历史时区/夏令时数据 | PROF-02、TIME-01 |
| 历史版本 | 每次出生信息修改新增版本，旧版本不更新、不删除；界面可展开查看 | PROF-04、REC-02 |
| 家庭分享 | 所有者邀请已有用户查看/编辑、更新访问级别、撤销；未授权返回不存在 | ROLE-02、PROF-05、SEC-02 |
| 个人数据加密 | AES-256-GCM、随机 nonce、AAD 绑定记录 ID；档案、地点、时间与备注不以明文入库 | SEC-01、SEC-03 |
| 历法基础 | 公历/农历互转、闰月、年月日时干支、天文节气、UTC/当地时刻/偏移/DST/儒略日；来源版本随结果返回 | TIME-01 至 TIME-03、ENG-02 |
| 夏令时与时间边界 | 精确时间 DST 缺口拒绝、回拨重叠不静默择一；约数/范围/仅时辰/未知不生成精确 instant 或时柱 | TIME-01、ENG-06 |
| 用户端界面 | 档案列表、新建、历法预览、详情、历史版本、编辑识别信息、分享/撤销、删除、只读/可编辑视图、移动端适配 | R1 用户端范围 |
| 开发与运维 | `DATA_ENCRYPTION_KEY`、`cmd/keygen`、CI PostgreSQL profile smoke、数据来源登记、ADR-0002、Docker 安全响应头 | SEC-03、ARC-07 |
| 浏览器验收 | 真实 API + Vite + Chromium 完成登录、建档、历法预览、未知时间 v2、编辑、分享、只读访问、删除 | 见下 |

## 2. 第二批已交付

### 2.1 基础资料中心（ADM-03/04、DATA-01..08 的平台与管线）

- **7 个空数据集与字段 schema**：`hanzi`、`dictionary`、`classics`、`astronomy`、`astrology`、`calendar`、`knowledge`。迁移只建 schema，**0 条真实资料、0 个预置来源**。
- **schema v2 字段补全（迁移 0006）**：`hanzi` 增至 18 字段，新增 `kangxiRadical`（康熙部首）、`normLevel`（规范等级五档）、`compatibilityRisk`（显示/输入/登记风险数组），`strokeSystems` 条目新增可选 `radical`、`extraStrokes` 以按 modern/kangxi/other 体系分别记录部首与部外笔画；`frequency` 已覆盖使用频率与姓名使用频率（`kind: character|name`）。`classics` 增至 10 字段，新增条目级 `licenseNote`，整体授权仍以来源登记为准。所有新增字段可选、无来源时留空不推定；导入、导出、动态表单与 API 自动按 schema 处理。
- **schema v3 笔画来源元数据（迁移 0008）**：`hanzi` 的 `strokeSystems` 条目新增可选 `sourceVersion`（≤80）、`status`（pending/verified/disputed）、`updatedAt`（RFC3339，归一 UTC），在不覆盖多来源条目的前提下补齐 DATA-02 的字典版本、校验状态与更新时间；旧条目无这些字段保持兼容，不预置数据。
- **来源/授权登记**：`/api/v1/admin/data/sources` 支持新增/查询/编辑；登记名称、发布者、许可、授权链接、授权状态、来源版本与备注；不物理删除，被引用时返回 `source_in_use`。
- **授权证据门禁**：状态置为 `authorized` 时必须同时提供 `licenseName` 及 `licenseUrl` 或写明依据的 `notes`，否则 422；管理端来源表单按同一规则前置校验并显示字段错误，后端仍独立强制。仅有状态位不能解锁记录审核。
- **资料记录**：
  - 创建、编辑、提交审核、审核通过/驳回、停用、启用；`key`、`payload`、`sourceId`、版本号、审核状态、启停与审计齐全。
  - 每次编辑/审核/停用/启用/导入/回滚都追加不可变 `reference_record_versions`，不覆盖历史。
  - 审核人不得等于当前版本的创建人或内容作者（需第二名管理员）；审核通过还要求来源 `authorizationStatus=authorized`，否则 422 `source_not_authorized`。
  - `hanzi` 严格校验：key=char 且单汉字；`strokeSystems` 区分 modern/kangxi/other 且允许多来源；`categories` 七类；`wuxing` 五种判定方式（英/中文别名归一）与五行、流派、来源并存，不设唯一全局属性；其余数据集按 field schema 校验。
- **导入**：CSV / 真实 XLSX（excelize）/ JSON multipart 导入；预览字段映射、行级错误（缺必填、非法枚举、重复 key、JSON 解析、来源不存在等）、错误行报告、影响摘要；`previewDigest` 绑定文件、映射、默认来源、跳过选项与数据集版本快照，过期预览 409；有错误行默认 422 不导入，显式 `skipInvalidRows=true` 才跳过并记录；文件 ≤5MiB、≤500 行。
- **批次回滚**：仅处理本批次且记录当前版本仍等于 `afterVersion` 的行；后续批次/人工修改进入 `version_conflict` 跳过，不覆盖。更新恢复 before 快照并追加版本；本批次新建记录置停用并追加版本，保留历史；重复回滚 409。其他批次不受影响。
- **导出**：当前 active 记录的 CSV/JSON/XLSX；JSON/Csv/XLSX 均可回导，导入作为新草稿版本，不携带旧审核结论。
- **权限与审计**：读 `data.read`；写/导入/回滚 `data.manage` + CSRF；`source.created/updated`、`data.record.*`、`data.import.applied/rolled_back` 全量审计。
- **管理端页面**：资料记录（动态表单/详情/版本历史/审核/停用启用、**变更前影响分析**）、数据来源、导入批次（上传→预览→映射→重新预览→错误行→确认→批次详情→回滚）、导出；只读隐藏写入口。契约详见 [基础资料中心 README](../internal/modules/datacenter/README.md)。

### 2.2 规则、算法与验证中心（ADM-05/10/11、ENG-01..05、R1-05/08 基础流程）

- **代码所有的算法版本**：`calendar`（历法基础 0.1.0，依赖 `lunar-go@v1.4.9`）与 `sample`（工程验证样例 0.1.0）；数据库只读投影，后台无修改算法或执行脚本的接口；规则参数只保存 JSON 对象。
- **系统基线规则**：API 启动时为尚无版本历史的规则键幂等写入 `calendar.baseline@1.0.0`、`sample.formula@1.0.0` 已发布系统基线（参数镜像代码常量，创建/发布人为 `system`，不伪造验证运行，不覆盖已有规则历史）。规则中心新库即可看到当前线上基线与影响分析；基线只读，后续版本仍走提交→验证→审批。
- **规则版本状态机**：draft → in_review → published / rejected；rejected 可编辑回 draft；published/retired 不可改。规则键、语义版本、模块、算法版本、参数、数据引用、影响字段、变更说明、创建/提交/审核/发布/停用元数据与审计齐全。
- **发布审批与自动退役**：只有 in_review 可审核；审核人不得是创建人或提交人；发布新版本自动退役同 ruleKey 原 published 版本，历史行保留；同 ruleKey 仅一个 published 由部分唯一索引兜底。
- **验证门禁**：approve 前必须存在 category=module、algorithmVersion 匹配且**提交之后**的最新通过与验证运行；缺失/失败/过期分别返回 409 `validation_required` 的 `missing`/`failed`/`stale`。后台运行验证需 `rules.manage` + CSRF。
- **算法验证中心**：`calendar` 9 例（C-01 2024-02-10 08:30 Asia/Shanghai 精确时间/农历/干支/UTC、C-02 闰月往返、C-03 立春 `2024-02-04T08:27:07Z` 与上海/檀香山当地日期、C-04 DST 缺口、C-05 回拨重叠、C-06 未知时间、C-07 历史日期、C-08 夏季 DST、C-09 冬至规范名称与上海/檀香山当地日期）；`sample` 3 例（0→7、42→133、-3→−2，含 SHA-256 输入摘要与重复确定性）。`bazi`、`ziwei`、`astrology`、`naming`、`compatibility`、`daily` 为规划占位（`available=false`），不得运行或计为通过。
- **影响分析**：`autoRecompute=false`，说明历史只读、重算须创建新记录；sample 统计 `sample_calculations` 的本版本与同 ruleKey 引用数；calendar 依据出生版本固化快照的规则键/版本统计本版本与同 ruleKey 引用数，`recordCount` 为 `birth_infos` 总行数（升级前未记录版本的旧行只计入总数），无估算数字。
- **回滚**：复制旧 published/retired 版本的参数创建新 draft，补丁版本递增，再经提交→验证→审批；不原地点改回线上，不覆盖历史。
- **管理端页面**：规则列表/筛选、草稿创建与编辑、提交、验证运行与门禁状态、逐用例 expected/actual、审批/驳回、影响分析、旧版本起草回滚、停用、算法清单、验证中心与运行历史；只读角色无写按钮。算法能力 `parametersConsumed=false` 时，规则列表、规则详情参数区与验证中心显示“R1 引擎尚未读取发布参数、发布不会改变当前计算”的边界提示；能力为 `true` 时隐藏。

### 2.3 桌面端 R1 本地工作台（R1-07、DESK-01/02、R1 离线样例）

- **SQLite v2**：保留 R0 `local_diagnostics`；原地升级 v1 库并保留旧数据；新增本地档案、出生版本、历法记录、数据包/记录、验证运行表；写入 `schema_version=2` 与 `user_version=2`；高于 2 或未知 schema 拒绝打开且不改写。
- **本地加密**：复用根 `cryptox`（AES-256-GCM），AAD 绑定 `profile:<id>` / `birth_version:<id>` / `calendar_input:<id>` / `calendar_result:<id>`；密钥优先 `MINGLI_DESKTOP_ENCRYPTION_KEY`，否则数据库同目录 `desktop.key`（0600，自动生成，不入库/日志/仓库）；错误密钥、密文篡改、跨记录替换或版本列篡改失败关闭。数据库/WAL/SHM/密钥文件扫描不到个人明文。
- **档案与版本**：本地档案增删查、识别信息与出生信息加密保存、出生版本只增不改（SQLite 触发器保护）；未知/约数/仅时辰/范围不补默认时刻、不生成虚假精确结果；删除级联出生版本与关联历法记录，保留无关记录与 R0 诊断。
- **离线历法**：直接调用根 `pkg/core/calendar`，支持公历/农历/闰月/时区/DST/节气/干支；可保存只读本地历法记录（加密输入/输出快照，版本、来源、warning 固化，读取时交叉校验版本列，不重算），支持列表与按档案/日期查询。
- **离线验证**：内置 12 项黄金样例（11 历法 + 1 工程样例）全部通过，结果持久化；断网可运行。
- **数据包**：`mingli.data-package/v1` JSON；`DownloadDataPackage(url, expectedSHA256)` 仅 http/https、20s 超时、8MiB、重定向 ≤5；SHA-256 与结构校验全部通过后才单事务入库；失败不改当前包/历史；冷启动与每次 `Status` 校验已存内容哈希，损坏显示 invalid 并拒绝记录查询；包版本、来源、校验与历史可见。
- **Wails 绑定与前端**：`PlatformService` 保留 R0 的 3 个方法，新增 15 个 R1 方法（共 18）；绑定 1 Service / 18 Methods / 27 Models；前端只经绑定调用，无 fetch 直连；R0 诊断仍可用；R2+ 五模块禁用；界面显示本地/离线来源、schema、密钥来源、数据包状态；980×680 无横向溢出。
- **版本**：桌面 `0.2.0`，构建资产同步；Go 模块仅因复用根历法增加 `lunar-go v1.4.9` 间接依赖，Wails 未升级。详细验证见 [桌面端 R1 验证记录](../apps/desktop/docs/R1-VERIFICATION.md)。

### 2.4 历法结果快照与规则版本归属（本轮收口）

- **迁移 0005（SQLite/PostgreSQL）**：`birth_infos` 增加加密结果快照列 `calendar_snapshot_encrypted`，以及 `calendar_algorithm_version`、`calendar_rule_key`、`calendar_rule_version`、`calendar_data_version` 与规则版本索引。新增出生版本时，结果快照与版本列和出生输入在同一事务中写入。
- **快照内容**：`birth-calendar-snapshot-v1` 保存完整 `core.Result`（公历/农历、干支、instant、节气、warnings、provenance）、规则键 `calendar.baseline`（`pkg/core/calendar` 常量）、数据版本 `builtin:<lunar-go 版本>` 与捕获时间。快照使用既有 AES-256-GCM 与独立 AAD `birth_calendar:<birthID>` 加密，不以明文落库。
- **读取不重算**：`GET /api/v1/profiles/{id}` 与 `/birth-infos` 返回每个版本保存的结果快照及版本字段；当前档案详情优先使用快照，不再按当前代码重新计算。读取时校验快照 schema、规则键/算法版本/规则版本/数据版本与索引列、以及快照 `input` 与出生输入一致；密文、版本列或输入被篡改时失败关闭（500），不返回误导结果。
- **旧行兼容**：升级前创建的出生行没有快照与版本列，仍可读取，由现有兼容路径按输入计算当前结果，且不参与版本引用计数；新行不再走重算路径。测试以清空快照/版本列模拟旧行，验证兼容读取；以替换为有效密封的哨兵快照验证读取确实使用持久化结果而非重算。
- **影响分析**：`calendar` 模块 `versionTracked=true`；`versionReferences` 统计 `calendar_rule_key` 与 `calendar_rule_version` 同时匹配的出生版本，`ruleKeyReferences` 统计同规则键的已固化版本，`recordCount` 为总行数（含旧行）。管理端影响分析文案同步更新，不再声称未持久化。
- **规则常量**：`calendar.RuleKey`（`calendar.baseline`）与 `calendar.DataVersion` 成为核心基线常量，规则中心 `RuleKeyCalendar` 复用同一常量，避免规则键漂移。
- **自动化**：新增 `TestProfileCalendarSnapshotPersistedAndImmutable` 验证加密落库、历史返回、哨兵快照不重算、版本列篡改失败关闭、旧行兼容；规则 API/服务测试更新为真实版本引用计数；PostgreSQL 集成测试将随迁移 0005 验证插入路径。
- **容器实测**：最终 API/Web/Admin 镜像重建后，Docker + PostgreSQL 17 全栈冒烟断言了 v1/v2 出生版本的快照版本字段；真实浏览器 E2E 验证 v2 未知时间下 v1 历史仍显示保存时的 `2024-02-10T00:30:00Z` 与规则 `1.0.0`；同栈发布合成 `calendar.baseline 1.0.0` 后 impact 对 2 条已固化出生版本返回 `versionTracked=true`、`versionReferences=2`、`ruleKeyReferences=2`。

## 3. 验证结果（Observed）

| 验证项 | 结果 |
|---|---|
| `gofmt -l cmd internal pkg` | 无输出 |
| `go vet ./...`（Go 1.26.12） | 通过 |
| `go test ./... -count=1` | 全部通过：api、rules、datacenter、profiles、tasks、database、calendar、samplecalc 等 |
| `govulncheck ./...` | `No vulnerabilities found`（含 excelize 新依赖） |
| Web `typecheck/test/build` | 通过；18 文件、155 用例；生产构建成功 |
| Admin `typecheck/test/build` | 通过；14 文件、**168 用例**；生产构建通过（1825 modules，JS 409.64 kB / gzip 122.56 kB、CSS 106.64 kB / gzip 18.49 kB） |
| 桌面 `go vet ./...` / `govulncheck ./...` / `go test -count=1 ./...` | 均通过；`govulncheck` 输出 `No vulnerabilities found.`；默认 **65 个顶层测试函数**（另有 2 个测试辅助函数；本轮新增 1 个数据库设计一致性测试；`e2e` 标签另增 1 个桥接测试，共 66）；根包 `gofmt` 无输出。此前文档的“66”把辅助函数计入且两行分行计数多计 1，已按 `go test -list '^Test'` 更正 |
| 桌面前端 `typecheck/build` | 通过；1797 modules，JS 211.35 kB、CSS 67.74 kB |
| 桌面 Wails | `wails3 build` exit 0；桌面历史排序修复后重建的 `bin/mingli-desktop.exe` 16,816,640 字节，SHA-256 `1F0B9B34…EB8CEBF`，版本 0.2.0，go1.26.12；新 exe 的隔离 v1 旧库启动冒烟通过并保留 R0 诊断（schema v2、8 张表、自动 `desktop.key`）；重建后 63/63 无头 E2E 与 63/63 真实窗口 WebView2 E2E 通过 |
| 桌面无头 E2E（Edge headless + 真实 Go 服务桥接） | 版本化：`apps/desktop/e2e_bridge_test.go`（`//go:build e2e`）+ `apps/desktop/e2e/run-e2e.mjs`（双模式）+ `scripts/desktop-e2e.ps1`；双模式改造后本地经脚本 **63/63 通过**，`apps/desktop/docs/r1-e2e-results.json` 记录 `mode=headless-edge-bridge`、`ok=true`；3 个预期 422 请求（DST 缺口、哈希失败、非 http），0 未预期 console error、0 pageerror、0 预期外失败请求；覆盖档案/版本、离线历法、DST、未知时间、数据包成功/失败、离线验证、级联删除、R0 诊断、980 响应式；脚本结束后桥接进程树已退出、端口已释放 |
| 桌面真实窗口 E2E（`windowtest` + WebView2 CDP） | `window_e2e_args.go`（`//go:build windowtest`）按 `MINGLI_DESKTOP_WINDOW_E2E_PORT` 开启回环调试端口，`window_e2e_args_default.go` 在默认构建返回 nil；`scripts/desktop-window-e2e.ps1` 构建测试 exe、以隔离 DB/WebView 目录/显式测试密钥启动真实窗口；`run-e2e.mjs` 经 `MINGLI_DESKTOP_E2E_CDP` 连接 `http://wails.localhost/`，同一套 63 项检查 **63/63 通过**（真实 Wails 运行时、内嵌生产 dist、真实 Go 绑定；数据包由 Node 回环服务提供）；`apps/desktop/docs/r1-real-window-e2e-results.json` 记录 `mode=real-window-webview2`、0 未预期错误；截图 `apps/desktop/docs/screenshots/real-window/r1-*.png`。生产 exe 在设置同一端口环境变量时窗口正常打开但 19222 无监听、CDP 不可达 |
| 用户端浏览器 E2E（最终 Docker 构建产物 + 容器 API/PostgreSQL + Chromium） | 脚本正式化至 `apps/web/e2e/r1_ui_e2e.py`：**9 步通过、0 console error**，结果 `apps/web/docs/r1-e2e-results.json`；覆盖总览、建档历法预览、v1 精确时间、v2 未知时间与 v1 不可变快照、识别信息更新、只读分享、接收者无编辑/邀请入口、本人数据导出与删除。在 v2 未知时间下展开 v1 历史，断言快照含 `2024-02-10T00:30:00Z` 与规则 `1.0.0`；下载 `mingli-user-export-*.json` 断言 schema、本人邮箱、仅本人档案、2 个出生版本、分享与计数，确认无 `enc:v1:`/`password_hash`；截图见 `apps/web/docs/screenshots/r1-*.png` |
| 管理端浏览器 E2E（最终 Docker 构建产物 + 容器 API/PostgreSQL 17 + Chromium） | **39 步全通过**；记录/详情（含版本字段差异）/来源/导入模板下载与空模板拒绝/导入批次回滚/浏览器上传→预览（含 `dataImpact`、首次预览不过期断言）→确认导入→回滚/错误行拦截（不生成批次）/预览错误行报告下载（3 条，与页面错误明细一致）/勾选跳过→映射忽略→过期拦截→重新预览→导入 1 跳过 1→回滚/批次跳过行报告下载（3 条，与 DB `errors_json` 一致）/浏览器 CSV/JSON/XLSX 导出下载（仅启用记录）/来源引用计数刷新/来源表单授权门禁与创建、编辑/记录停用与启用/JSON 与 XLSX 导入预览（仅预览不写库）/规则草稿/规则版本对比（1.0.4 对 1.0.1：`multiplier` 新增、`formula` 移除、名称/引用数据集变化；1.0.5 对 1.0.4 无变化）/验证门禁/自审 403/第二位管理员发布/影响分析/规则停用/基于已停用版本起草回滚草稿/验证中心；规则列表、详情参数区与验证中心显示 R1 引擎参数消费边界提示；从 UI 运行 calendar 黄金用例 9/9 并显示 C-09 冬至规范名称与当地日期；审计标签、五条件筛选（含昨日–今日日期范围，reviewer2 规则审计 5 条）、非法筛选本地拦截、重置与 390px 无横向溢出；审计请求编号筛选（首行编号 `af98f1df50a01570dedff4f1` 大写输入，筛选后仅 1/47 行、摘要与逐行 requestId 一致）与重置；审计 CSV 导出（未筛选 47 行与页面总数一致、11 列表头、含 `data.record.reviewed` 与 `rule.published`）；审计导出完整性摘要（计算下载文件 SHA-256 为 `a2c1e020…b888`、18062 字节，筛选 `action=audit.exported` 展开详情核对 `sha256`/`rows`/`bytes` 一致）；补验记录表单创建/编辑、审核驳回后重新提交与双管理员审核；无预期外 console error 或 pageerror；脚本 `apps/admin/e2e/r1_admin_e2e.py`，结果 `apps/admin/docs/r1-e2e-results.json`，27 张截图在 `apps/admin/docs/screenshots/r1-*.png` |
| 管理端 E2E PostgreSQL 证据 | **8 个迁移（0001–0008）**；7 数据集（主 E2E 后 hanzi 2 条，补验“测”后 3 条，其余空；`hanzi` schema v3/18 字段，`knowledge` schema v3/7 字段、0 条）；`明` v3 approved、`地` v3 draft、`测` v4 approved；10 条记录版本；导入批次 2 行（1 有效/1 错误/1 跳过）已回滚；规则：启动种子 `calendar.baseline 1.0.0 published`、`sample.formula 1.0.0` 后被 1.0.4 自动退役，sample 1.0.1 draft、1.0.4 published；验证 sample 3/3（基线种子未伪造验证运行）；审计含 source/data/import/rule/validation 动作 |
| 规则系统基线与影响分析 | 单元测试：新库幂等种子 2 条系统基线、已有规则键历史不被覆盖、不伪造 validation_runs；Docker/PostgreSQL 实测启动即写入 `calendar.baseline 1.0.0` 与 `sample.formula 1.0.0`，sample 基线在 1.0.4 发布后自动 retired；系统日历基线 impact 对 2 条固化出生版本返回 `versionTracked=true`、`recordCount=2`、`versionReferences=2`、`ruleKeyReferences=2` |
| 基础资料影响分析（ADM-11） | `rules.ImpactForDataRef` 仅按 `dataRefs` 精确匹配数据集 key，返回全部状态的规则引用、已发布数量、模块与字段；`autoRecompute=false`、历史结果引用 `supported=false` 并说明 R1 引擎不消费基础资料；`TestImpactForDataRef` 覆盖 draft/published、空引用、精确匹配与空 dataset 校验；API `TestDataCenterDatasetImpact` 覆盖 401/403、200、未知数据集 404 与响应形状；导入预览响应携带 `dataImpact` 并由 API 测试断言规则匹配/边界；管理端资料记录页与导入预览展示影响面板，组件/接口归一化测试与浏览器 E2E 断言通过 |
| 规则版本差异对比与同键版本接口（ADM-05/ADM-10） | 新增 `GET /api/v1/admin/rules/{id}/versions`（读取权限）：以当前版本取同 `ruleKey` 全部版本，每页 100 拼接、最新在前、`total` 为全部同键版本数；未知 id 404、匿名 401。规则列表新增 `ruleKey` 精确筛选（经 ruleKey 校验，非法 422，可与 module/status/query/分页组合）；`TestRulesListByRuleKeyAndVersionSiblings` 覆盖精确/组合筛选、同键版本集合、404/401。前端 `ruleDiff.ts`：语义版本排序、选取同键严格更早的最近版本、参数结构差异（对象键序不敏感、数组顺序敏感）与治理字段白名单（名称/模块/算法版本/适用范围/规则说明/引用数据集/影响字段；排除版本号、状态、生命周期时间、变更备注）；`RulesPage.spec.ts` +4 例覆盖排序与上一版本选择、参数/治理字段差异、抽屉差异渲染、历史加载失败与重试（规则仍可用）；浏览器 E2E：1.0.4 对 1.0.1 显示 `multiplier` 新增、`formula` 移除、名称/引用数据集变化，1.0.5 对 1.0.4 显示参数与治理字段无变化。DB 实测 `sample.formula` 1.0.0/1.0.1/1.0.4/1.0.5 参数与对比一致；对比为只读，E2E 后 `audit_logs` 72、`audit.exported` 1、记录版本 18、3 个批次均回滚 |
| 导入模板（ADM-04） | `GET /api/v1/admin/data/datasets/{key}/import-template?format=csv|xlsx`（读权限，缺省 CSV）：CSV/XLSX 仅表头（`key,sourceId,<字段 key>`），不预置数据；XLSX 另有“字段说明”工作表（字段/中文名/类型/必填/说明/可选项）；未知数据集 404、非法格式 422；`TestImportTemplateHeaderOnlyCSVAndXLSX` 与 `TestDataCenterImportTemplate` 覆盖权限、表头、字段说明、字典数据集与错误码；只有表头的文件预览/应用返回 `422 empty_file`（不再生成空批次）；组件测试断言模板下载 URL 与只读隐藏；浏览器 E2E 下载 CSV/XLSX 模板并验证内容、上传空模板得到明确错误；下载/空预览不写库 |
| 导入错误行/跳过行报告（ADM-04） | 预览错误行与批次跳过行可下载 CSV（`row,key,column,field,code,message`；一行错误一条，缺省留空；`key` 来自后端错误条目）；逗号/引号/换行按 CSV 规则转义，`= + - @`、Tab、CR 开头加 `'` 防公式注入；文件名 `mingli-import-errors-<dataset>-<UTC>Z.csv` / `mingli-import-skipped-<dataset>-<UTC>Z.csv`；浏览器内生成，不调用 API、不写审计。`dataCenter.spec.ts` 3 个新用例（表头/逐错误行/缺省、转义与公式防护、文件名）；`DataPage.spec.ts` 断言预览与批次下载、不额外调用 API；`dataApi.spec.ts` 断言错误 `key` 归一化；浏览器 E2E 下载预览报告 3 条（行 2/甲/`strokeSystems` 等）与跳过行报告 3 条（与 DB `errors_json` 的 `strokeSystems`/`categories`/`wuxing` `invalid_value` 一致）；E2E 后 `audit_logs` 72、`audit.exported` 1、批次 3、记录版本 18（报告不写库） |
| 记录版本字段差异（ADM-04） | 前端 `recordDiff.ts` 计算相邻不可变版本的字段级差异（对象键序不敏感、数组顺序敏感、缺失侧标注、长值截断）；记录详情历史逐版本显示新增/修改/删除标签并可展开前后值，最旧版本显示“初始版本”；`dataCenter.spec.ts` 4 个用例与 `DataPage.spec.ts` 只读详情断言通过；浏览器 E2E 打开“地”详情断言 `notes 修改` 与“查看字段变化值”；纯展示、不写库，DB 计数与上一轮一致 |
| JSON/XLSX 导入预览与审核驳回重提（ADM-04） | 主 E2E 上传合成 JSON（云）与 openpyxl 生成的 XLSX（星），预览自动映射、0 错误行、显示影响面板，导入批次保持 3 条（仅预览，无 `browser-format*` 批次）；审核补验脚本完成 root 提交 → reviewer2 驳回（已驳回+备注）→ root 重新提交 → reviewer2 通过；数据库实测 测 v6 approved active、记录版本 18、`data.record.submitted` 3、`data.record.reviewed` 3；`data.record.retired` 3、`reactivated` 1、`created` 5、`updated` 3；CI 安装 `openpyxl==3.1.5` |
| 登录失败限流（R1 安全门禁） | API 进程内固定窗口限流：账号+IP+入口桶默认 10 次/15 分钟，IP 桶默认 50 次/15 分钟；成功重置账号桶；`429 too_many_attempts` + `Retry-After` + `retryAfterSeconds`；凭据错误/停用账号/管理员角色拒绝计入、内部错误不计；配置 `LOGIN_MAX_FAILURES`/`LOGIN_MAX_IP_FAILURES`/`LOGIN_FAILURE_WINDOW` 默认 10/50/15m 且启动校验；单测/API/配置测试通过；Docker 实测管理端与用户端各 10×401→429（`Retry-After: 900`），同 IP root 登录 200，`identity.login_failed` 20 条；被限流请求不写审计、仅告警日志；单 API 进程内存，重启清零、多副本需共享存储；[ADR-0005](adr/0005-login-throttling.md) |
| 审计日志请求编号回溯与 CSV 导出（ADM-12） | `requestId` 筛选精确且不区分大小写（`LOWER(request_id) = ?`，前缀不匹配、空格/通配符/超 64 字符 422），可与其余筛选组合；`audit.exported` details 记录 `requestId`。`GET /api/v1/admin/audit-logs/export` 复用列表筛选与校验，按时间倒序导出最多 5000 条、11 列 CSV（UTF-8 无 BOM、`Content-Disposition: attachment`、文件名 `mingli-audit-logs-<UTC>.csv`）；空结果 `422 empty_export`、超限 `422 export_too_large`（`details.total/maxRows`）、非法筛选 `422 validation_failed`；`= + - @`、Tab、CR 开头单元格加 `'` 前缀防公式注入；`details_json` 中逗号/引号往返一致；成功导出在返回文件前写 `audit.exported`，导出文件不含该行，被拒绝导出不写审计；管理端按钮按已应用筛选、空结果禁用；浏览器请求编号筛选（大写输入）命中 1/47 行、逐行 requestId 一致、重置恢复，未筛选导出 47 行=页面总数；运行栈实时验证 `60638be05c90e93b01e30f56`：DB 中该请求对应 `rule.reviewed`/`rule.published`/`rule.retired` 3 条，大写查询 `total=3`、叠加 `action=rule.published` 为 1、按该编号导出 3 行 CSV；`audit.exported` 1 条（本轮 E2E 后 `audit_logs` 72；上一轮实时验证另增 root 登录与过滤导出 2 条时为 74）、记录版本 18、3 个批次均回滚 |
| 审计导出完整性摘要（ADM-12） | 导出响应体 SHA-256 写入 `audit.exported` details（`sha256`、`bytes`）与响应头 `X-Content-SHA256`；API 测试对首次导出、日期筛选导出与请求编号筛选导出均断言响应头等于 `sha256.Hex(响应体)`，且 details 的 `sha256`/`bytes` 与实际 CSV 字节一致；E2E 下载 47 行 CSV，计算 SHA-256=`a2c1e02025ce5d629764c344cf8aab7c471fae951224a77d83414ba2cb35b888`（18062 字节），在审计页筛选 `action=audit.exported` 展开详情核对相同 `sha256`、`rows=47`、`bytes=18062`；DB 实测 `audit.exported` 1 条（reviewer2，rows=47/bytes=18062/sha256 同上）、`audit_logs` 72、记录版本 18、3 个批次均回滚；导出文件被改动后重新计算的 SHA-256 将无法匹配留痕 |
| 历法快照与影响分析 | `TestProfileCalendarSnapshotPersistedAndImmutable` 通过：新版本加密快照、版本字段齐全、历史返回、哨兵快照读取不重算、版本列篡改 500、旧行兼容；`TestRulesImpactCounts`、规则包测试与 PostgreSQL 集成测试通过；Docker 实测 2 条出生版本均加密固化并在 calendar 规则 impact 中真实计数为 2，旧行兼容不计版本 |
| 数据 schema v2 | `hanzi` 18 字段 / `classics` 10 字段的迁移 0006 在 SQLite 与 PostgreSQL 均通过；校验覆盖分体系 `radical`/`extraStrokes`、`normLevel` 枚举、`compatibilityRisk` 数组与 CSV/JSON/XLSX 导出字段顺序；零真实记录、零预置来源 |
| 知识关联 schema v3（ADM-08） | 迁移 0007 在 SQLite 与 PostgreSQL 17 均通过（`schema_migrations` 含 0007，`knowledge` schema v3/7 字段）；`TestKnowledgeRelatedEntriesValidation` 覆盖合法归一化与 15 类错误（容器/项类型、缺失/非法数据集、缺失/非法/空 key、hanzi 目标校验、未知字段、relation/note 类型与长度、重复、自指）；API `TestDataCenterKnowledgeRelatedEntries` 验证合法写入、声明式目标不要求已存在、非法目标 422、字段列表/详情；无真实记录或关联数据 |
| 笔画来源元数据 schema v3（DATA-02） | 迁移 0008 在 SQLite 与 PostgreSQL 17 均通过（`schema_migrations` 含 0008，`hanzi` schema v3/18 字段）；`TestHanziStrictValidationAndNormalization` 覆盖合法来源元数据归一（`updatedAt` 带 +08:00 归一为 UTC）与非法类型/长度/枚举/RFC3339；schema 帮助同步包含三项字段；旧条目仍通过；无真实数据 |
| 数据库设计（DATA-09） | [数据库设计](database-design.md) 覆盖根库 22 表、桌面本地 8 表、迁移 `0001`–`0008`、数据集字段 schema、删除/保留语义与 PRD 九类逻辑实体映射；`TestSchemaInventoryMatchesDatabaseDesign`（根库）与 `TestDesktopSchemaInventoryMatchesDatabaseDesign`（桌面）均通过，确保文档表清单与真实迁移/本地 schema 一致；R2+ 业务实体明确标注未建表，`knowledge` 关联已为声明式字段但无独立关系表/反向索引 |
| 数据库迁移升级路径 | `TestSchemaUpgradePreservesLegacyReferenceRows` 通过：从 0006 起点写入旧 `hanzi`/`knowledge` payload 与来源 → 生产 `database.Migrate` 应用 0007/0008 → 账本为全部 8 个迁移、`hanzi`/`knowledge` schema v3、`classics` v2、`fields_json` 可解析且帮助含 `sourceVersion`/`status`/`updatedAt` 与 `relatedEntries`、旧 payload 字节不变、来源/记录计数不变 |
| 桌面历史排序稳定性 | `TestDataPackageVersioningKeepsHistoryAndOnlyServesActive` 固定 `store.now` 使两次下载同时间戳，历史稳定为 v2 在前；`TestCalendarRecordQueriesByProfileTimeAndLocalDate` 增加同一 tick 新记录，稳定排在原记录之前；两处查询由 `id DESC` 并列改为 `rowid DESC`（仅插入表），全量桌面测试连续 5 次通过 |
| 来源授权证据门禁 | 单元/API 测试：`authorized` 缺许可名称或许可链接/授权依据被拒（422）；`pending` 可暂不完整；PATCH 转为授权同样校验；带 `licenseName + notes` 书面依据可保存；Docker/PostgreSQL 实测同样拒绝缺证据创建/PATCH 并接受书面依据；管理端表单同规则前置校验，新增 1 个测试用例 |
| 审计日志查询与筛选（ADM-12） | Go API 测试：动作 `created` 跨身份/档案/工程动作、`user.` 仅命中本人导出；资源类型、结果与请求编号精确；操作者大小写不敏感并可与动作/资源/结果组合；筛选后 `total` 与条数一致；`%`/`_` 按字面匹配；请求编号大小写不敏感、整串精确（前缀不匹配）、多动作请求一并返回、与动作组合、空结果、导出同步过滤并在 `audit.exported` details 记录 `requestId`；非法输入 13 例 422（含 requestId 空格/超长）。日期范围测试：`from` 包含、`to` 排他、带偏移时间归一化、单边开放、空范围，以及日期格式错误/相等/倒置 422；浏览器 E2E 在 PostgreSQL 栈上验证日期筛选与请求编号筛选，独立 PostgreSQL 集成测试验证既有筛选与通配符转义。Admin 35 个审计映射/过滤/日期/导出/请求编号校验用例 + 6 个 `AuditPage` 组件用例（本地日期→UTC 边界、条件作用于分页、请求编号进入摘要/重置清空、导出 URL、非法输入保留旧列表、422 清除筛选）。浏览器 E2E 验证五条件筛选（含昨日–今日日期范围）、请求编号精确筛选（大写输入 1/47）、重置与 390px 布局；运行栈实时 API 复核请求编号 3 条 / 组合 1 条 / 导出 3 行 |
| 节气规范名称与时间边界（R1-08） | 修复 `SolarTerms` 将年末冬至返回为库别名 `DONG_ZHI` 的缺陷，规范为“冬至”；`TestSolarTermNamesAreCanonicalAcrossYears` 验证 1900/1950/2000/2024/2025/2100 每年 24 个节气、规范中文名、UTC+08:00 参考时刻与时间顺序；`TestHistoricalChinaDSTBoundariesAreNotSilentlyResolved` 验证 1986 年中国夏令时缺口/回拨及前后偏移；`TestNonUSDSZonesAreNotSilentlyResolved` 覆盖 Sydney/Berlin；`TestWinterSolsticeUsesCanonicalNameOnLocalDates` 验证冬至名称与跨当地日期；规则验证中心新增 C-09，共 9 个历法黄金用例。Docker/PostgreSQL 实测日历验证运行 9/9 通过；管理端浏览器 E2E 从验证中心运行 calendar 9/9 并断言 C-09；重建后的桌面 exe 通过隔离 v1→v2 冒烟与 63/63 无头 E2E。既有已固化快照按保存值返回、不重算；新计算使用规范名称 |
| R1 引擎参数消费边界展示 | 算法清单新增 `parametersConsumed` 能力字段（由代码算法目录派生、不新增数据库列）：R1 `calendar`/`sample` 为 `false`；Go 目录/API 测试断言该标记。规则列表、规则详情参数区、验证中心在 `false` 时显示明确边界提示，`true` 时隐藏（RulesPage 组件测试新增 1 个）；管理端浏览器 E2E 断言三处提示存在。该提示不改变计算行为，仅防止把版本元数据误认为已生效参数 |
| R1 验收追踪与 G1 设计前置 | [R1 验收追踪](r1-acceptance.md) 逐项核对 R1-01 至 R1-08 与 G1 条件，结论为**未通过**；[ADR-0004 提案](adr/0004-r1-sync-conflict-and-deletion.md) 给出 D-08/OPEN-11 的 S-01 至 S-10 建议基线、冲突/墓碑/备份恢复规则与 R5 验收用例，待签署。**本轮未新增同步实现、接口、数据库迁移或测试通过声明；R1 仍仅硬删除且无云同步** |
| 本人数据导出 | Go API 测试：未认证/管理员会话 401；仅导出本人拥有的档案（含 v1/v2 历法快照明文）与本人工程记录，排除他人共享给本人的档案；空账号数组为 `[]`；无 `password_hash`/密码/`enc:v1:`/会话/令牌；`Content-Disposition`、`Cache-Control: no-store` 与 `user.data_exported` 审计。Web 5 个下载/错误映射用例与 3 个档案页交互用例；Docker/PostgreSQL/Chromium E2E 真实下载并核对内容、范围与隐私排除项，截图 `apps/web/docs/screenshots/r1-profiles-export.png` |
| Docker Compose 五服务（最终镜像 + PostgreSQL） | 通过：健康启动、Nginx 配置与安全头、Admin 登录/概览、Web 登录/样例、加密档案与历法快照、未知时间 v2、分享与只读访问、Worker 任务；验证后已 `down -v` 清理 |
| CI 全栈冒烟扩展 | `.github/workflows/ci.yml` 的 `compose-smoke` 新增断言：v2 未知时间无 instant、sample 工程记录、`/api/v1/me/export` 附件头/计数/v1 与 v2 快照/无凭据与密文、未认证 401、审计四条件筛选只返回 1 条 `user.data_exported`；从工作流提取同一脚本在本地 Docker/PostgreSQL 17 栈执行通过（本地端口 18081/13000/13001），`bash -n` 通过。**GitHub 远端 Actions 尚未运行（无远端仓库、未推送），不宣称 CI 已通过** |
| CI 浏览器 E2E 接入 | `compose-smoke` 作业新增 `actions/setup-python@v5`（3.11）、`playwright==1.60.0`、`openpyxl==3.1.5` + Chromium（含系统依赖）；运行前清理仓库内旧结果与截图，依次运行 `r1_admin_e2e.py`、`r1_record_form_e2e.py`、`r1_record_review_e2e.py`、`apps/web/e2e/r1_ui_e2e.py`，并分别上传 admin/web 的 `r1-e2e-results.json` 与 `r1-*.png`；YAML 解析通过。本轮本地按完整 CI 顺序先执行 compose-smoke API 断言，再在同一 Docker/PostgreSQL 栈运行管理端三组与用户端 E2E：主流程 39 步、用户端 9 步、0 非预期 console error，两项补验均通过。**GitHub 远端 Actions 尚未运行，不宣称 CI 已通过** |
| CI 桌面 E2E 接入 | `.github/workflows/ci.yml` 的 `desktop` Windows 作业（改名 `Wails desktop build + browser E2E`）在构建前运行 `gofmt` 检查、`go vet ./...`、`go vet -tags windowtest ./...`（仅编译真实窗口测试接缝）、`govulncheck ./...`、`go test -count=1 ./...`；`wails3 build` 与 exe 上传后清理旧证据、运行 `scripts/desktop-e2e.ps1`、以 `if: always()` 上传 `desktop-r1-browser-e2e`（`r1-e2e-results.json` + `r1-*.png`）；默认 `go test ./...` 不编译桥接，`e2e` 标签才启用；真实窗口脚本不进入 CI。本地按相同作业顺序完整执行：gofmt/vet/govulncheck/test 通过 → `wails3 build` 重建 exe（新哈希见桌面 Wails 行）→ 脚本 63/63；**GitHub 远端 Actions 尚未运行，不宣称 CI 已通过** |
| Docker 镜像重建 | API（114MB）、Web（74.4MB）、Admin（74.3MB）均由最终 Dockerfile 成功构建并参与上述验证；Web/Admin 使用 npm 安装 pnpm 12 以规避 Corepack 首次原生二进制下载卡顿 |
| 桌面真实 exe 冒烟 | 旧 v1 库启动后 schema v2、8 张本地表、R0 诊断保留、自动 `desktop.key` 生成；进程 Responding；验证后已结束；无残留 |
| 管理端 R1 API/UI 自动化 | Admin 168 用例（R1 新增 82，其中审计 22、规则参数边界 1、影响接口 1、导入状态清理 1、版本字段差异 4、审计导出 3、请求编号筛选 1、导入错误行报告 3、规则版本对比 4）；数据后端/API 测试、规则包/API 测试覆盖权限、CSRF、自审、来源授权与许可证据、导入摘要/跳过、批次回滚冲突、发布门禁、回滚与影响真实计数；基础资料影响接口/面板；记录/导入变更后数据集与来源计数联动；审计映射、筛选输入校验、日期范围换算、筛选查询/分页/总数与 422 恢复；请求编号精确筛选（大小写不敏感、多动作请求、组合、导出同步、`audit.exported` 记录）与浏览器回溯；审计 CSV 导出的 URL 序列化、按已应用筛选、空结果禁用、筛选/上限/公式防护/`audit.exported` 审计（API 测试）；审计导出完整性摘要（响应头 `X-Content-SHA256` 等于响应体 SHA-256；`audit.exported` 记录 `sha256`/`bytes` 且与导出内容一致；浏览器计算下载文件 SHA-256 并核对详情）；导入错误行/跳过行报告的表头、逐错误行、转义、公式前缀防护、文件名与两处浏览器下载（不额外请求、不写审计）；规则版本对比（同键上一语义版本、参数结构差异、治理字段白名单、无更早版本、失败重试）、`ruleKey` 精确筛选与同键版本接口（Go API 测试与浏览器）；规则能力标记与三处边界提示展示/隐藏；规则停用与基于已停用版本起草回滚草稿、记录版本字段差异、JSON/XLSX 预览与审核驳回/重新提交的浏览器流程；详见 [管理端 R1 验证记录](../apps/admin/docs/r1-verification.md) |

> 本机 Windows 的 `go test -race` 受运行库 `0xc0000139` 限制，未作为本地证据；CI 在 Ubuntu 配置 `-race`。PostgreSQL 的独立集成测试由 `POSTGRES_TEST_DSN`（R0 基础 + 出生历法快照插入）与 `DATACENTER_POSTGRES_TEST_DSN`（资料中心，会清空给定测试库 public schema）开启；Docker 验证中的 PostgreSQL 17 已实际运行 0001–0008 迁移与完整 E2E。规则发布/验证时间顺序由规则模块的进程内严格单调时钟生成，R1 按单 API 实例部署假设；多实例时钟偏差场景需后续改造。

## 4. R1 尚未完成的范围与 G1 决策门

1. **真实授权资料**：汉字、字典、笔画（现代/康熙）、读音、字义、多音字、五行五种判定、七类常用/生僻、频率/姓名用字、异体/兼容风险、典籍引文、天文/占星/历法定义的**真实数据集尚未导入**。来源登记、导入、审核、回滚与导出管线已具备，但 OPEN-04/05/06/07/08 的来源、版权、商业授权与数据版本仍待确认；不得以测试合成字“明/地/甲”或无出处数据作为验收数据。
2. **R2 规则与数据准备（R1-06）**：八字基础、占星本命、十二星座、首批命名流派、基础合盘与每日黄历的书面规则、来源、默认配置与黄金样例；D-01 至 D-04、OPEN-01/03/05 等决策尚未签署，相关验证类别仍为规划占位，不能发布。
3. **R1 规则消费与旧行边界**：历法结果快照与版本字段已落地，旧行只计入影响总数；但 R1 引擎仍不消费后台发布的新规则参数，验证是算法级样例而非参数级业务验证，因此 R2 引擎接入前仍不能宣称后台参数会改变计算。R2 引擎必须读取当前发布版本、校验参数 schema、保存版本引用，并为每个规则键补齐参数级验证样例。**ADM-11 要求的“管理员发起重算”入口在 R1 未实现**：在引擎不消费规则/资料的前提下重算不会产生与新版本相关的新结果，不能以复制记录或改标版本号冒充；R2 引擎接入后须实现按影响范围发起重算、创建新记录/新版本、保留旧版并写审计。
4. **R1 规则中心边界**：当前只有 `calendar`、`sample` 两个代码算法与验证类别；`bazi` 等六个类别只占位。八字/占星等业务引擎与规则未实现，不能作为 R1 完成项。
5. **桌面与同步边界**：无账号登录/云同步/冲突合并/删除传播；R1-07 要求的同步模式、离线编辑、冲突与删除语义已形成 [ADR-0004 提案](adr/0004-r1-sync-conflict-and-deletion.md)，D-08/OPEN-11 待签署，R5-02 前按签署结果实现；设备密钥为同目录文件保护，无硬件密钥/系统凭据库集成与密钥轮换；多进程写 SQLite 与 macOS/Linux 运行未压测/验证。
6. **G1 验收**：数据授权未签署、R2 规则与标准样例未完成，因此 G1 **未通过**。R1 工程交付不替代数据责任与产品决策。

## 5. 下一步

1. 冻结并签署 R1/G1 所需的数据来源与授权清单（OPEN-04/05/06/07/08）及 R2 规则口径（D-01 至 D-04、OPEN-01/03）；对已授权来源按批次导入、审核并记录校验证据。
2. 为 R2 的八字、占星、命名、合盘、黄历实现引擎对已发布规则参数的消费、参数级验证、字段影响与保存版本引用，满足“未通过不得发布”。
3. 桌面无头 E2E 已进入仓库与 Windows CI 工作流，真实窗口自动化（`windowtest` + WebView2 CDP）已本地 63/63；仍需真人交互验收、平台矩阵/签名（按 D-07）与 R1 数据质量专项（笔画、五行、夏令时、节气边界）。
4. 按 [R1 验收追踪](r1-acceptance.md) 在真实数据与规则样例具备后重新执行 G1 核对，并由责任人对 ADR-0004（D-08/OPEN-11）与 D-10 备份/保留事项给出结论；在此之前保持 R1 进行中，不将空数据集、合成样例或规划类别冒充已完成数据。

架构与边界见 [ADR-0002](adr/0002-r1-profile-and-calendar.md)、[ADR-0003](adr/0003-r1-data-rules-offline.md)，同步/删除语义见 [ADR-0004 提案](adr/0004-r1-sync-conflict-and-deletion.md)；验收追踪见 [R1 验收追踪与 G1 准备状态](r1-acceptance.md)；验证基线见 [R1 黄金样例](r1-golden-samples.md)；数据来源状态见 [数据来源登记](data-sources.md)；待签决策与数据授权清单见 [G1 决策准备包](r1-g1-decision-pack.md) 与 [数据授权证据清单](r1-data-license-checklist.md)。
