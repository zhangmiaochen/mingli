# 运营管理后台 R1 · 基础资料与规则中心验证记录

- 日期：2026-12-30（Asia/Shanghai）
- 补记（2026-12-31）：GitHub Actions 首次远端运行失败后已修复；最新 run `52920516705`（`291ac26`）全绿，`compose-smoke` 的 API 断言与管理端/用户端 E2E 已通过。本文件仍记录本地验证证据；远端运行见 [R1 进展](../../../docs/r1-progress.md) 第四十一/四十四批。
- 分支：`feature/r1-data-foundation`
- 范围：R1 第二批的管理端“基础资料”与“规则与验证”页面、API 客户端与共享契约，以及 ADM-12 审计日志多条件查询/筛选与 R1 审计标签
- 结论：**在 Docker Compose + PostgreSQL 17 的真实后端上通过浏览器验收；合成夹具和限制见下。**

## 1. 自动化门禁

| 门禁 | 命令 | 结果 |
|---|---|---|
| 严格类型检查 | `pnpm --filter @mingli/admin typecheck` | exit 0 |
| 单元/组件测试 | `pnpm --filter @mingli/admin test` | **14 个文件、168 个用例全部通过**（原 R0 86 + R1 新增 82，其中审计筛选/标签/日期 22、规则参数边界 1、数据集影响接口 1、导入状态清理 1、版本字段差异 4、审计导出 3、请求编号筛选 1、导入错误行报告 3、规则版本对比 4） |
| 生产构建 | `pnpm --filter @mingli/admin build` | exit 0；1825 modules；JS 409.64 kB（gzip 122.56 kB）、CSS 106.64 kB（gzip 18.49 kB） |

新增/修改的测试域：

- `DataPage.spec.ts`（10）、`RulesPage.spec.ts`（12）、`AppNavigation.spec.ts`（2）、`dataApi.spec.ts`（8）、`dataCenter.spec.ts`（24）、`AuditPage.spec.ts`（6）；`audit.spec.ts` 扩至 35 个用例；`permissions.spec.ts` 更新页序并增加 `data.read` / `rules.read` 断言。
- 覆盖权限门禁、只读隐藏写入口、动态字段表单与 JSON 校验、导入预览/映射/错误行/摘要、批次回滚、规则草稿校验、审批门禁、验证运行、影响分析、回滚/停用入口。
- 审计：34 个 R0/R1 动作中文映射（含 `audit.exported`）、13 类资源标签（含 `audit_log`）、过滤输入校验（新增请求编号：允许大小写与首尾空白、拒绝空格/通配符/超 64 字符）；本机自然日到 UTC 边界的日期换算、筛选条件（含 `requestId`，统一小写后传入）正确传入查询与分页、日期倒置本地拦截、非法输入不替换旧列表、422 时可清除筛选重试；`AuditPage.spec.ts` 断言请求编号进入筛选摘要、分页保留且重置清空，导出使用已应用筛选构造含 `requestId` 的 URL、空结果时按钮禁用且不触发下载；`audit.spec.ts` 覆盖导出 URL 序列化。
- 规则与验证：`RulesPage.spec.ts` 新增能力标记场景，`parametersConsumed=false` 时在规则列表、详情参数区、验证中心显示边界提示，`true` 时隐藏；原有规则/验证交互断言保留。
- 基础资料影响分析：`DataPage.spec.ts` 在资料记录页断言“变更前影响分析”展示规则引用/已发布数、受影响模块与字段、`自动重算：否`、R1 历史结果引用不可统计与不自动改写说明；切换数据集后更新为空态；导入预览断言“变更前规则影响”、规则列表与历史边界；`dataApi.spec.ts` 覆盖影响接口与预览 `dataImpact` 归一化。
- 导入映射稳定性：`DataPage.spec.ts` 的预览夹具使用服务端（Go 排序）键序 `备注/汉字/笔画`，与文件列序不同，断言首次预览不出现“已过期”警告、可正常确认导入；`previewStale` 改为按列名排序后的“列→目标”对比较，修复服务端键序与文件列序不同时首次预览立即被判过期、确认导入被拦截的缺陷；预览按钮与结果容器分别使用 `import-preview` 与 `import-preview-result`，消除重复 `data-testid`。
- 导入状态清理：`DataPage.spec.ts` 断言导入成功后选择新文件会移除上一批次的“导入已完成”卡片；新增用例在批次详情内回滚后卡片同步消失。组件实现在选择文件、切换数据集/默认来源、重新预览、开始应用与回滚当前批次时清空 `appliedBatch`，避免旧成功状态与新预览/回滚后的批次状态并存。
- 数据变更联动：`DataPage.spec.ts` 断言记录创建与导入应用后同时重载数据集与来源（`dataApi.sources` 调用次数变化），修复记录/导入变更后来源表“引用 N 条记录”停留旧值的问题。
- 导入模板：`DataPage.spec.ts` 断言导入面板按当前数据集下载 CSV/XLSX 模板（同源 GET URL），只读账号不显示模板入口；`dataApi.spec.ts` 校验模板 URL 构造与数据集 key 编码。
- 导入错误行/跳过行报告：`dataCenter.spec.ts` 覆盖报告表头 `row,key,column,field,code,message` 与逐错误行、缺省字段留空、逗号/引号/换行转义、`= + - @`、Tab、CR 前缀加 `'` 防护、UTC 文件名与数据集名清理；`DataPage.spec.ts` 断言预览错误行与批次跳过行下载均由已加载数据生成（不额外调用 API），`dataApi.spec.ts` 断言错误归一化保留 `key`。
- 版本字段差异：`dataCenter.spec.ts` 覆盖新增/修改/删除字段的稳定排序、对象键序不敏感而数组顺序敏感、空载荷与 `null`、缺失侧标签与长值截断；`DataPage.spec.ts` 在只读详情中渲染 v2/v1 差异（`strokeSystems 修改`、`notes 新增`、`初始版本`、“查看字段变化值”含 `合成备注`）。

## 2. 真实全栈浏览器 E2E

运行环境：`docker compose --env-file .work/docker-smoke.env up -d --no-build`，PostgreSQL 17 + API + worker + web + admin；管理端入口 `http://127.0.0.1:13001`，API `http://127.0.0.1:18081`。脚本 [r1_admin_e2e.py](../e2e/r1_admin_e2e.py) 先通过真实 API 建立合成夹具，再用 Chromium 操作最终构建产物；结果文件 [r1-e2e-results.json](r1-e2e-results.json)。

脚本运行：`python apps/admin/e2e/r1_admin_e2e.py`（需要干净栈；写入固定合成规则版本 `1.0.4`，在浏览器内下载 CSV/XLSX 模板并验证空模板被拒绝，先后导入合成记录“辰”（正常路径）与“宇”（含 1 行错误、跳过错误行并忽略 notes 映射）；错误预览与跳过批次都会下载 CSV 报告后再回滚，创建并编辑第二个合成来源，停用/启用“地”，上传并预览合成的 JSON 与 XLSX 导入文件，最后停用已发布规则 `1.0.4` 并基于它起草回滚草稿 `1.0.5`）。全部合成夹具明确标注 synthetic，不代表真实字典、典籍或命理规则。

CI 接入：`.github/workflows/ci.yml` 的 `compose-smoke` 作业在 API 断言后安装 Python 3.11、Playwright 1.66.1、openpyxl 3.1.5（生成合成 XLSX）与 Chromium，并按 `r1_admin_e2e.py` → `r1_record_form_e2e.py` → `r1_record_review_e2e.py` → `apps/web/e2e/r1_ui_e2e.py` 顺序执行，分别上传管理端与用户端结果和截图。本轮已在本地按相同顺序（先运行 compose-smoke 的 API 断言，再在同一 Docker/PostgreSQL 栈运行管理端三组与用户端 E2E）复跑通过；2026-12-31 远端 run `52920516705` 的 `compose-smoke` 已通过。

### 2.1 步骤结果（39 项全通过）

| 步骤 | 结果 |
|---|---|
| root 登录、进入“基础资料” | 通过；7 个数据集动态加载，资料列表出现“明 / 已通过 / Admin UI 合成来源 / 已授权”；资料记录页显示“变更前影响分析”、`自动重算：否`、无规则引用空态与 R1 历史结果引用不可统计边界 |
| 查看记录详情 | 通过；payload、授权来源徽章、不可变版本历史可见 |
| 数据来源 | 通过；授权状态、许可名称与链接可见 |
| 导入批次与回滚结果 | 通过；`mingli-import.csv` 状态“已回滚”，回滚结果“已恢复记录 1 / 停用（本批新建）0 / 版本冲突 0”，行明细含“已恢复”“已跳过”；seed 导入预览响应含 `dataImpact`（数据集 hanzi、`autoRecompute=false`、`history.supported=false`） |
| 导入模板下载 | 通过；在导入面板选择 `hanzi` 后分别下载 `mingli-import-template-hanzi.csv` 与 `mingli-import-template-hanzi.xlsx`；CSV 仅有 `key,sourceId,char,…` 一行表头；XLSX 首个工作表仅一行表头，另有“字段说明”工作表（含“必填”“高频常用字”“strokeSystems”等字段说明），无业务数据行 |
| 空模板被拒绝 | 通过；上传未填写的 CSV 模板并预览，显示“导入文件没有数据行，请填写数据后重新上传”（`empty_file`），未生成预览结果或批次 |
| 浏览器导入预览（上传 → 影响） | 通过；在导入面板选择 `hanzi` 与合成默认来源、上传临时 `browser-import.csv`（1 有效行），自动映射后预览结果展示“变更前规则影响”、`自动重算：否`、无规则引用空态、`历史结果引用：暂不可统计` 与 R1 引擎边界；首次预览无“已过期”警告、无拦截提示（映射键序回归） |
| 浏览器确认导入与回滚 | 通过；点击“确认导入”生成批次并显示“导入 1 行”，浏览器内进入批次详情执行回滚，结果显示“停用（本批次新建）1 / 跳过 0”、`辰 → 版本 v2（停用）`，行明细为“新建 0 → 1、已停用 v2” |
| 浏览器导入错误行拦截 | 通过；上传 `browser-import-errors.csv`（1 有效 + 1 错误）后预览显示“存在 1 行错误”、错误明细 3 条 `invalid_value`（`strokeSystems`/`categories`/`wuxing`）；未勾选跳过时点击“确认导入”被拦截（含“1 行错误”）且未生成批次 |
| 预览错误行报告下载 | 通过；点击“下载错误行报告（CSV）”捕获 `mingli-import-errors-hanzi-<UTC>Z.csv`；表头 `row,key,column,field,code,message`，数据 3 行与页面错误明细 3 行一致，首条为行 2 / 甲 / 字段 `strokeSystems` / `invalid_value`；未生成批次或额外请求 |
| 浏览器导入跳过、映射失效与重新预览 | 通过；勾选“跳过错误行”后立即出现“已过期”，将 notes 映射改为“忽略该列”仍保持过期且确认被拦截（含“重新预览”）；重新预览后过期警告消失、notes 与未映射的 `extra` 列均为忽略、`将跳过 1 行错误` 提示出现；确认导入后提示“导入 1 行 · 跳过 1 行”，批次行明细显示 宇“已写入”、甲“已跳过”；回滚“停用（本批次新建）1”含 宇；忽略列未被写入 |
| 批次跳过行报告下载 | 通过；批次详情点击“下载跳过行报告（CSV）”捕获 `mingli-import-skipped-hanzi-<UTC>Z.csv`；表头相同，数据 3 行为持久化的跳过行 2（key=甲）的 3 条 `invalid_value` 错误（含 `strokeSystems`），与数据库 `errors_json` 一致 |
| 浏览器导出下载（CSV/JSON/XLSX） | 通过；在资料记录页点击三个导出按钮并捕获同源下载 `reference-hanzi-<UTC>Z.{csv,json,xlsx}`；CSV 表头以 `key,sourceId,char,` 开头；三种文件均只包含启用记录 明/地（2 条），不含已回滚停用的 辰/宇；JSON 每条 `_meta.active=true` 且 `_meta.datasetId=hanzi` |
| 来源引用计数刷新 | 通过；导入并回滚后切到“数据来源”，`Admin UI 合成来源` 行显示“引用 4 条记录”（明、地、辰、宇）；修复前该计数停留在初始的 2 条 |
| 来源表单授权门禁与创建/编辑 | 通过；新增来源选择“已授权”但无许可名称/链接或备注时，本地拦截并显示“授权状态为‘已授权’时必须填写许可名称”“已授权来源必须填写许可链接，或在备注中写明授权依据”，不发起请求，截图 21；补许可名称但链接为 `license.example.test` 时被 URL 规则拦截；补齐许可名称、`https://example.test/synthetic-license-2`、出版方、版本与备注后创建成功；表格出现 `ui-synthetic-second` / `已授权` / `引用 0 条记录`；编辑时来源编码禁用不可改，更新许可名称与版本后表格显示 `CC BY 4.0 (synthetic second, updated)`、`synthetic-v2.1` 且仍为已授权 |
| 记录停用与启用 | 通过；打开“地”详情时版本历史显示与上一版本相比的字段变化（含 `notes 修改` 与“查看字段变化值”）；v3 已启用，点击“停用记录”变为“已停用”v4（版本历史出现 v4 停用），再点“启用记录”变为“已启用”v5；历史保留，截图 22 |
| JSON/XLSX 导入预览 | 通过；上传合成的 `browser-format.json`（1 行“云”）与 `browser-format.xlsx`（1 行“星”），预览结果文件名正确，`key`/`strokeSystems` 等自动映射，均显示 0 错误行与“变更前规则影响”；导入批次仍为 3 条（仅预览、未确认导入），截图 24 |
| 规则草稿创建（真实 API） | 通过；“Admin UI 浏览器验证 C”v1.0.4 成功创建；`params=[]` 被表单校验拦截；改为 JSON 对象后保存成功 |
| 规则版本对比 | 通过；打开 `1.0.4` 详情后显示“上一版本 v1.0.1”，参数变化含 `multiplier` 新增、`formula` 移除，治理字段变化含“名称”“引用数据集”；截图 26。打开回滚草稿 `1.0.5` 详情显示“上一版本 v1.0.4”，并显示“参数与治理字段与上一版本相同” |
| 提交审核 | 通过；状态进入 `in_review` |
| 验证门禁关闭 | 通过；显示“尚未满足发布门禁”，通过按钮禁用 |
| 详情内运行验证 | 通过；`sample` 3/3 通过，逐用例结果可见，门禁打开 |
| 自审禁止 | 通过；root 尝试审核自己创建/提交的版本被后端 403 拒绝，UI 展示原因与 requestId |
| 第二位管理员审批 | 通过；`reviewer2`（data_admin + rule_admin）在浏览器内登录、填写备注并发布成功 |
| 影响分析 | 通过；`autoRecompute=false`、同 `ruleKey` 当前发布版本、本版本引用与同 ruleKey 全部版本引用、历史只读说明均可见 |
| 规则停用 | 通过；已发布 `1.0.4` 点击“停用当前版本…”后不填备注直接确认，被本地拦截并提示停用备注必填；填写“浏览器验证停用已发布版本（合成）”后详情显示“已停用”、不再显示停用入口、生命周期出现该停用备注，且仍提供“基于此版本起草回滚” |
| 基于已停用版本起草回滚 | 通过；不填回滚备注被本地拦截；填写后抽屉关闭，列表出现新草稿 `1.0.5`、`1.0.4` 保持“已停用”；打开 `1.0.5` 详情为“草稿”，参数复制为 `{"multiplier":4}`、变更说明记录“回滚自 sample.formula v1.0.4…”、数据引用 `sample`/影响字段 `sample.result` 保留且未自动发布，截图 23 |
| 验证中心 | 通过；算法清单、8 个验证类别（2 个可运行 + 6 个规划）、运行历史与逐用例 expected/actual 可见 |
| 验证中心运行 calendar | 通过；选择“历法计算（calendar）/0.1.0”并运行，UI 显示“通过 9/9 / 失败 0”，逐用例列出 C-01 至 C-09；C-09 行显示“冬至”规范名称及上海/檀香山当地日期，expected 与 actual 一致 |
| R1 引擎参数消费边界 | 通过；规则列表显示“R1 运行边界…不会改变当前计算结果”，规则详情参数区显示“当前 R1 引擎尚未读取上述参数”，验证中心显示“尚未参与计算”；三处均来自 `parametersConsumed=false` 能力标记 |
| 审计标签 | 通过；`data.record.reviewed` 显示“审核资料记录 / 资料记录”，`rule.published` 显示“发布规则版本 / 规则版本” |
| 审计五条件筛选（含日期范围） | 通过；输入动作 `rule.`、资源 `rule_version`、结果 `success`、操作者 `reviewer2@example.test`、本机日期范围（昨日–今日），只返回匹配行（`rule.reviewed` 1、`rule.published` 1、`rule.retired` 2、`rule.rollback_drafted` 1，共 5 条），筛选摘要包含“日期：… 至 …”且与“筛选后共 5 条留痕”一致 |
| 审计非法筛选输入 | 通过；输入非法动作 `bad action` 被前端就地拒绝，显示“动作代码仅支持…”且保留上一次筛选结果，不发起错误请求 |
| 审计筛选重置 | 通过；重置后筛选摘要消失，列表恢复未筛选数据（含资料与规则动作） |
| 审计响应式 | 通过；390px 视口下筛选控件换行可见，页面横向溢出 `scrollWidth - innerWidth = 0px` |
| 审计请求编号筛选 | 通过；读取未筛选列表首行显示的请求编号（`af98f1df50a01570dedff4f1`），以大写输入后应用：筛选摘要仅显示“请求编号：af98f1df50a01570dedff4f1”，`筛选后共 1 条留痕`，页面唯一行 requestId 与该编号一致，其余 46 条未返回（1/47） |
| 审计请求编号筛选重置 | 通过；重置后筛选摘要消失、请求编号输入清空，未筛选列表与 47 条总数恢复，随后导出 47 行仍与页面一致 |
| 审计 CSV 导出 | 通过；恢复 1440px 视口后在未筛选状态点击“导出筛选结果（CSV）”，下载 `mingli-audit-logs-<UTC>Z.csv`；11 列表头，数据行 47 行，与页面“共 47 条留痕”一致；包含 `data.record.reviewed` 与 `rule.published`；导出后提示条自动消失，导出本身写入 `audit.exported` |
| 审计导出完整性摘要 | 通过；计算下载 CSV 的 SHA-256 为 `a2c1e02025ce5d629764c344cf8aab7c471fae951224a77d83414ba2cb35b888`（18062 字节）；在审计页筛选动作 `audit.exported` 并展开该行，details 显示相同 `sha256`、`rows=47` 与 `bytes=18062`，截图 27 |
| 浏览器稳定性 | `unexpectedConsoleErrors: []`；仅三条预期错误：登录前会话探测 401、自审故意触发的 403、空导入模板预览故意触发的 422（E2E 断言其恰好出现一次）；无 pageerror |

### 2.2 PostgreSQL 侧证据（主 E2E 与同栈补验）

- `schema_migrations`：**8 个迁移（0001–0008）**；Docker 运行的是重新构建的最终 API 镜像（含知识关联与笔画来源元数据 schema v3）。
- 数据集：7 个；主 E2E 后 `hanzi` 4 条（明、地、辰、宇，其中浏览器导入的“辰”“宇”已回滚停用），补验新增合成记录“测”后 `hanzi` 共 5 条，其余数据集 0 条（无虚构业务数据）。`hanzi` schema v3 为 18 字段、`classics` schema v2 为 10 字段；`hanzi` 的 `strokeSystems` 条目可带 `sourceVersion`/`status`/`updatedAt`（DATA-02 来源版本、校验状态与更新时间）；另在冒烟栈上验证了含 `kangxiRadical`、`normLevel`、`compatibilityRisk`、分体系 `radical`/`extraStrokes` 与笔画来源元数据的合成记录及 `classics.licenseNote` 记录可写入、可读取，非法 `normLevel` 返回 422。
- `reference_records`：`明 v3 approved active`、`地 v5 draft active`（浏览器停用 v4 后再启用 v5）、`测 v6 approved active`（v3 提交、v4 驳回、v5 重新提交、v6 通过）、`辰 v2 draft inactive`、`宇 v2 draft inactive`（浏览器导入创建后由批次回滚停用）；`reference_record_versions` 18 行（创建/编辑/提交/审核/导入/回滚/停用/启用均追加，不覆盖）。
- `data_sources`：2 个合成来源——`ui-synthetic`（`authorized`，引用 5 条记录：明、地、测、辰、宇）与浏览器创建的 `ui-synthetic-second`（`authorized`，引用 0 条，许可名称/版本经浏览器编辑更新）。
- `reference_import_batches`：`mingli-import.csv` 2 行（1 有效、1 错误）、1 应用、1 跳过、状态 `rolled_back`；`browser-import.csv` 1 行（1 有效、0 错误）、1 应用、0 跳过、状态 `rolled_back`；`browser-import-errors.csv` 2 行（1 有效、1 错误）、1 应用、1 跳过、状态 `rolled_back`；合计 5 条导入行明细。
- `algorithm_versions`：`calendar 0.1.0`、`sample 0.1.0` 均为代码所有的 published 记录。
- `rule_versions`：启动时系统种子 `calendar.baseline 1.0.0 published`、`sample.formula 1.0.0 published`（`created_by/published_by=system`）；E2E 预置 `sample.formula 1.0.1 draft`；E2E 发布 `sample.formula 1.0.4` 并自动将 `1.0.0` 置为 `retired`；随后浏览器停用 `1.0.4`（`retired`）并基于它起草 `1.0.5 draft`（`based_on_id` 指向 `1.0.4`，参数 `{"multiplier":4}`，变更说明记录回滚来源）。因此 `sample.formula` 当前无 published 版本（`1.0.0`/`1.0.4` retired、`1.0.1`/`1.0.5` draft），仅 `calendar.baseline 1.0.0` 仍为 published；旧版本均保留。基线由 API 启动幂等写入，不覆盖已有规则历史。数据库实测 `sample.formula` 四个版本：`1.0.0 retired`（`coefficient`/`formula`/`offset`）、`1.0.1 draft`（`formula`/`note`）、`1.0.4 retired`（`{"multiplier":4}`）、`1.0.5 draft`（`{"multiplier":4}`），与 E2E 版本对比（1.0.4 对 1.0.1、1.0.5 对 1.0.4）一致。
- `validation_runs`：`sample 0.1.0 passed 3/3` 与 `calendar 0.1.0 passed 9/9`（均由 E2E 实际运行）；系统基线种子不伪造验证运行，日历基线未伪造运行记录。
- 补验创建 2 条合成出生版本（v1 精确 08:30、v2 未知时间）：两行均有 `enc:v1:` 加密 `calendar_snapshot_encrypted`、算法 `0.1.0`、规则键 `calendar.baseline`、规则版本 `1.0.0`、数据版本 `builtin:github.com/6tail/lunar-go@v1.4.9`；未知时间 v2 无 instant 且保留警告。对系统基线 `calendar.baseline 1.0.0` 的 impact 直接返回 `versionTracked=true`、`recordCount=2`、`versionReferences=2`、`ruleKeyReferences=2`。
- `audit_logs` 可见 `source.created`（2 次：种子与浏览器创建）、`source.updated`（1 次：浏览器编辑）、`data.record.created`（5 次）、`data.record.updated`（3 次）、`data.record.submitted`（3 次：明 1 次、测 提交与重新提交各 1 次）、`data.record.reviewed`（3 次：明通过、测驳回与通过）、`data.record.retired`（3 次）、`data.record.reactivated`（1 次）、`data.import.applied/rolled_back`（各 3 次：种子导入、浏览器导入与浏览器错误行跳过导入）；规则侧 `reviewer2` 完成 `rule.reviewed` 1、`rule.published` 1、`rule.retired` 2（自动替换 `1.0.0` 与手动停用 `1.0.4`）、`rule.rollback_drafted` 1；另有 `rule.created/submitted`、`validation.run`（sample 3/3、calendar 9/9）。
- 审计导出与请求编号回溯：E2E 在确认筛选与重置断言完成后执行未筛选导出，页面当时显示 `共 47 条留痕`，CSV 数据行亦为 47；导出写入一条 `audit.exported`（`resource_type=audit_log`、操作者 `reviewer2@example.test`、`details={"action":"","actor":"","bytes":18062,"from":"","requestId":"","resourceType":"","result":"","rows":47,"sha256":"a2c1e02025ce5d629764c344cf8aab7c471fae951224a77d83414ba2cb35b888","to":""}`），导出文件不包含这条新事件；响应头 `X-Content-SHA256` 与 details 的 `sha256` 均为该值（API 测试断言响应头等于响应体 SHA-256）。E2E 实测下载文件 SHA-256 为 `a2c1e020…b888`、18062 字节，并在审计页筛选 `action=audit.exported` 展开详情核对 `sha256`、`rows=47`、`bytes=18062` 一致。同栈补验（记录表单/审核两次登录与记录操作）后 `audit_logs` 共 72 行、`audit.exported` 1 行（本轮未另做实时导出），记录版本 18、3 个批次均 `rolled_back`。请求编号回溯的实时验证在上一轮同栈执行：`60638be05c90e93b01e30f56` 一次请求写入 `rule.reviewed`/`rule.published`/`rule.retired`，大写查询 `total=3`、叠加 `action=rule.published` 为 1、按编号导出 3 行；本轮 API 测试与浏览器筛选（大写输入 1/47）继续通过。
- 导入报告下载不写库：预览错误行与批次跳过行报告在浏览器内由已加载数据生成，E2E 后 `audit_logs` 仍为 72 行、`audit.exported` 仅 1 条（审计 CSV 导出）；`reference_import_rows` 中 `browser-import-errors.csv` 的跳过行 2（key=甲）`errors_json` 含 3 条 `invalid_value`（`strokeSystems`/`categories`/`wuxing`），与下载的跳过行报告 3 行一致；批次合计仍 3 条、记录版本 18。
- 记录“测”的审核循环：v1 创建、v2 编辑（notes 变更）、v3 提交、v4 审核驳回（备注“第一位审核人驳回：请补充笔画来源说明（合成）”）、v5 重新提交、v6 审核通过（备注“第二位管理员审核通过（合成）”）；每次动作都追加不可变版本并保留审核备注。
- 审计筛选经真实 PostgreSQL 栈与浏览器验证：`action=rule.&resourceType=rule_version&result=success&actor=reviewer2` 加本机日期 `from`/`to`（前端换算为 UTC 边界）只返回匹配的 5 条；独立 PostgreSQL 集成测试另外验证了大小写不敏感的操作者、组合筛选、筛选后 total、`%` 按字面转义与空结果。
- 模板下载、空模板预览与 JSON/XLSX 导入预览不写库：`hanzi` 记录 5 条（含补充记录“测”）、记录版本 18、导入批次 3（无 `browser-format*` 批次）、导入行 5、来源 2；`sample.formula` 4 个版本、`calendar.baseline 1.0.0` published；`reviewer2` 规则审计 5 条。

### 2.3 截图

以下截图来自最终 Docker 镜像在 `http://127.0.0.1:13001` 的真实运行（合成数据）：

- [资料记录列表](screenshots/r1-admin-ui-real-01-records.png)
- [记录详情与历史版本](screenshots/r1-admin-ui-real-02-record-detail.png)
- [数据来源与授权登记](screenshots/r1-admin-ui-real-03-sources.png)
- [导入批次回滚结果](screenshots/r1-admin-ui-real-04-batch-rollback.png)
- [浏览器导入预览：变更前规则影响](screenshots/r1-admin-ui-real-18-browser-import-preview.png)
- [浏览器导入后的批次回滚结果](screenshots/r1-admin-ui-real-19-browser-import-rollback.png)
- [浏览器导入：跳过错误行、忽略 notes 映射后的重新预览](screenshots/r1-admin-ui-real-20-import-error-skip.png)
- [来源表单：已授权但缺少许可证据被本地拦截](screenshots/r1-admin-ui-real-21-source-form-gate.png)
- [记录停用：地 v4 已停用、可重新启用](screenshots/r1-admin-ui-real-22-record-retired.png)
- [基于已停用版本 1.0.4 起草的回滚草稿 1.0.5](screenshots/r1-admin-ui-real-23-rule-rollback-draft.png)
- [JSON/XLSX 导入预览（合成 XLSX：星）](screenshots/r1-admin-ui-real-24-json-xlsx-import-preview.png)
- [审计请求编号精确筛选（1/47 行）](screenshots/r1-admin-ui-real-25-audit-request-id.png)
- [规则版本对比：1.0.4 对上一版本 1.0.1](screenshots/r1-admin-ui-real-26-rule-version-diff.png)
- [审计导出完整性：下载文件 SHA-256 与 audit.exported 详情](screenshots/r1-admin-ui-real-27-audit-export-integrity.png)
- [规则版本列表](screenshots/r1-admin-ui-real-05-rules-list.png)
- [规则草稿创建](screenshots/r1-admin-ui-real-06-rule-created.png)
- [待审核：验证门禁关闭](screenshots/r1-admin-ui-real-07-in-review-gate-closed.png)
- [验证通过：门禁打开](screenshots/r1-admin-ui-real-08-validation-passed.png)
- [自审被后端拒绝](screenshots/r1-admin-ui-real-09-self-review-error.png)
- [已发布规则的影响分析](screenshots/r1-admin-ui-real-10-published-impact.png)
- [验证中心](screenshots/r1-admin-ui-real-11-validation-center.png)
- [验证中心运行 calendar 9/9](screenshots/r1-admin-ui-real-16-calendar-validation.png)
- [C-09 冬至规范名称与当地日期逐用例结果](screenshots/r1-admin-ui-real-17-calendar-c09.png)
- [审计日志五条件筛选（含日期范围）](screenshots/r1-admin-ui-real-14-audit-filters.png)
- [审计筛选 390px 响应式](screenshots/r1-admin-ui-real-15-audit-filters-mobile.png)

### 2.4 记录表单与审核的补充浏览器校验

在同一个 Docker + PostgreSQL 栈上，使用真实合成来源补充执行了两项浏览器流程：

| 脚本 | 验证内容 | 结果 |
|---|---|---|
| [r1_record_form_e2e.py](../e2e/r1_record_form_e2e.py) | 在“基础资料 → 资料记录”通过动态表单新增汉字“测”：来源默认授权、`categories` 非法 JSON 被就地拦截、修正后保存成功；再通过编辑表单修改 notes，生成 v2 | 通过；截图 [记录创建并编辑](screenshots/r1-admin-ui-real-12-record-create.png) |
| [r1_record_review_e2e.py](../e2e/r1_record_review_e2e.py) | root 在详情中提交审核；root 填写备注后尝试通过审核，被后端 `self_review_forbidden` 拒绝并在详情内展示原因；切换第二位管理员 `reviewer2` 填写备注并**驳回**（状态“已驳回”，审核备注保留）；root 重新提交；`reviewer2` 再次填写备注并通过审核 | 通过；驳回后审核表单消失、详情显示“已驳回”与驳回备注；重新提交后审核表单恢复；最终详情显示“已通过”且审核表单消失；截图 [第二位管理员审核通过](screenshots/r1-admin-ui-real-13-record-review.png) |

这三个 R1 管理端 E2E 脚本依赖 `r1_admin_e2e.py` 创建的合成来源与账户，建议按顺序在干净栈上执行：`r1_admin_e2e.py` → `r1_record_form_e2e.py` → `r1_record_review_e2e.py`。运行后合成记录“测”处于 approved v6（v1 创建、v2 编辑、v3 提交、v4 驳回、v5 重新提交、v6 通过），不用于任何生产用途。

## 3. 行为与边界

- 资料记录必须选择来源；审核通过还要求来源 `authorizationStatus=authorized`（pending/restricted 可保存、预览、导入、提交，但不可通过审核）。
- 来源标记为“已授权”时必须填写许可名称，并填写许可链接或在备注中写明授权依据；管理端表单与后端同规则校验，仅有状态位不能解锁审核。
- 记录审核人与当前版本创建人/内容作者不能相同；审核可驳回，驳回后可重新提交；每次提交、驳回、重新提交、通过、编辑、停用/启用、导入、回滚都追加不可变版本并保留审核备注与审计。
- 导入先预览再应用；`previewDigest` 绑定文件、映射、默认来源、跳过选项与数据集记录版本快照，过期预览需重新生成；有错误行且未选择跳过时整批不导入。
- 回滚只恢复本批次且未被后续修改的记录；产生冲突时报告并不覆盖后续数据；本批次新建记录回滚为停用并保留历史。
- 规则发布必须先提交，且提交后有同一模块/算法版本的最新通过与验证运行；审核人不得为创建人或提交人。发布新版本自动退役同 ruleKey 原线上版本，历史版本保留。
- API 启动时为尚无版本历史的规则键初始化代码系统基线（`calendar.baseline@1.0.0`、`sample.formula@1.0.0`），创建/发布人为 system、不可编辑、不伪造验证运行；后续版本仍必须经过提交、验证与双人审批。
- 规则参数只是 JSON 数据，后台不能上传代码或脚本；算法版本清单只读。算法清单的 `parametersConsumed` 由代码目录派生；R1 的 `calendar`/`sample` 为 `false`，管理端在列表、详情参数区与验证中心显示“发布/回滚不会改变当前计算”的边界提示，避免把版本治理误读为参数已生效。
- 影响分析不自动重算历史；日历模块按出生版本固化快照的规则键/版本统计，`versionTracked=true`，`recordCount` 仍为全部 `birth_infos`（升级前旧行只计入总数）。基础资料影响分析为只读视图：按规则 `dataRefs` 精确匹配数据集 key，列出全部状态规则及其已发布数量、模块与字段；R1 引擎不消费基础资料，历史结果引用明确标注不可统计，不虚构数量，也不触发重算。
- 导入状态机：首次预览的过期判定与 JSON 键序无关（按排序后的列/目标对比较）；勾选“跳过错误行”或调整映射即判定过期，必须重新预览后才能确认；确认导入、重新预览、切换数据集/来源、选择新文件与回滚当前批次都会清除上一批次的成功卡片。导出为同源 GET，只导出 active 记录，CSV/JSON/XLSX 均在浏览器中验证内容。
- 导入格式：浏览器 E2E 已上传并预览 CSV、JSON、XLSX 三种格式；JSON/XLSX 仅预览（自动映射、0 错误行、影响面板、不写库，批次仍为 3 条），确认导入与回滚沿用同一 apply 流程（CSV 浏览器覆盖，JSON/XLSX 的 apply 由 API 测试覆盖）。
- 导入模板：模板仅含表头/字段说明，不预置业务数据；CSV/XLSX 表头与导出一致（`key`、`sourceId`、字段 key），XLSX“字段说明”工作表不会被导入；下载为同源 GET、只读且不写审计；只有表头的文件在预览/应用时返回 `422 empty_file`，不会产生空批次。
- 导入错误行/跳过行报告：预览有错误行或批次存在跳过行时可下载 CSV（列为 `row,key,column,field,code,message`，一行错误一条；缺省的列/字段/错误码留空）。`key` 来自后端错误条目（预览与批次跳过的 `errors_json` 都带该行记录键），`row` 与 API 行号语义一致（不含表头从 1 开始）。CSV 对逗号、引号和换行按 RFC 4180 引号规则转义；`= + - @`、Tab、CR 开头的单元格加 `'` 前缀防公式注入。文件名 `mingli-import-errors-<dataset>-<UTC>Z.csv` / `mingli-import-skipped-<dataset>-<UTC>Z.csv`（数据集标识经清理）。报告在浏览器内生成并触发下载，不调用 API、不写审计，也不改变预览/批次状态。
- 版本字段差异：记录详情按不可变版本历史计算“与上一版本相比”的字段差异；对象字段按键排序后比较（键序不改变语义），数组保持顺序敏感，缺失侧显示“原版本未设置/新版本已移除”，仅用于展示、不修改任何历史 payload 或记录；最旧版本显示“初始版本”。
- 来源与记录联动：记录/导入变化会同时重载数据集与来源，来源表的“引用 N 条记录”反映最新数据；来源标记为已授权必须提供许可名称与许可链接/书面依据（前后端同规则）；来源编码创建后不可修改；记录停用/启用追加不可变版本且历史保留，不删除记录。
- 规则生命周期：仅已发布版本可停用，停用必须填写备注；停用后历史保留且仍可基于该版本起草回滚。回滚草稿必须填写备注，复制源版本的名称、参数、范围、算法版本与数据引用，生成同 ruleKey 的下一个补丁版本草稿，`based_on_id` 记录来源，不自动发布也不修改旧版本。
- 规则版本对比：详情抽屉的“与上一版本对比”通过 `GET /api/v1/admin/rules/{id}/versions` 获取同 `ruleKey` 的全部版本（只读、读取权限；服务端按每页 100 拼接，`total` 为全部同键版本数，顺序同列表最新在前）；前端按语义版本选取严格小于当前版本的最近版本（同键、排除当前 id），与生命周期状态无关。比较参数（结构比较：对象键序不敏感、数组顺序敏感）与治理字段（名称、模块、算法版本、适用范围、规则说明、引用数据集、影响字段）；版本号、状态、生命周期时间与变更备注不参与比较。无可比较的更早版本时显示说明；历史加载失败只显示警告与重试，不阻塞查看/验证/审批；刷新或重试会重新拉取版本列表。对比为只读计算，不写库、不改变任何版本。规则列表另支持 `ruleKey` 精确筛选（经 ruleKey 格式校验，非法 422），可与 module/status/query/分页组合，与版本接口共用同一查询与排序。
- 审计查询：`action` 与 `actor` 为大小写不敏感的包含匹配，`resourceType`、`result` 与 `requestId` 为精确匹配；`requestId` 不区分大小写并按完整编号匹配（不接受前缀），一次请求写入的多条审计（例如审批发布同时写入 `rule.reviewed`、`rule.published`、`rule.retired`）会一并返回，并可继续与其他条件组合；`from` 为包含下界、`to` 为排他上界，均为 RFC3339 时间并按 UTC 比较；管理端日期输入按浏览器本机时区的自然日换算，包含起止日期。筛选条件同时作用于列表与 `total`，分页保留筛选；非法动作/资源/结果/操作者/请求编号（仅允许字母、数字、点、下划线和连字符，最多 64 字符）或日期输入、起止时间倒置返回 422 `validation_failed`。查询参数全部绑定，`LIKE` 中的 `%`、`_` 与 `\` 按字面转义；`requestId` 使用 `LOWER(request_id) = ?` 精确比较。
- 审计导出：`GET /api/v1/admin/audit-logs/export` 使用与列表相同的筛选与校验（含 `requestId`），按时间倒序导出最多 5000 条 CSV（11 列：id、created_at[UTC RFC3339Nano]、action、actor_user_id、actor_email、resource_type、resource_id、result、request_id、ip、details_json；UTF-8 无 BOM）。空结果 `422 empty_export`、超出上限 `422 export_too_large`（含 total/maxRows，不静默截断）、非法筛选 `422 validation_failed`；`= + - @`、Tab、CR 开头的单元格加 `'` 前缀防表格公式注入；成功导出在返回文件前写入 `audit.exported`（资源 `audit_log`，details 含行数、归一筛选、`requestId`、`bytes` 与 `sha256`，from/to 为 UTC RFC3339 或空），导出文件不含该新事件；为空/超限/非法筛选时不会写 `audit.exported`。摘要对最终写入响应的 CSV 字节计算（含表头、表头之外的行与行尾换行），响应头 `X-Content-SHA256` 为同一小写十六进制值；`audit.exported` 先于响应写出，因此记录与客户端收到的字节一致，导出文件被改动后重新计算的 SHA-256 将无法匹配留痕。审计页提示中说明 details 与 `X-Content-SHA256` 的核验用途。

## 4. 未在浏览器内逐项覆盖

- 记录/来源的新建与编辑表单提交到真实后端：来源新建/编辑与授权门禁、记录停用/启用已在浏览器覆盖；记录新建/编辑由 `r1_record_form_e2e.py` 覆盖；记录审核驳回→重新提交→通过已在 `r1_record_review_e2e.py` 覆盖；更复杂的并发冲突与并发审核竞争仍由组件/API 测试覆盖，未在浏览器逐项操作。
- 导入向导的浏览器流程：已通过浏览器真实上传 CSV、JSON、XLSX，自动映射、预览影响、错误行拦截、跳过、调整/忽略映射、重新预览、确认导入与批次回滚；预览错误行报告与批次跳过行报告已在浏览器真实下载并核对行数、行号、记录键与字段；报告的公式前缀防护、引号/换行转义与文件名由 `dataCenter.spec.ts` 覆盖，浏览器未上传含公式前缀的错误文件。其中 JSON/XLSX 只验证上传与预览（未在浏览器点击确认导入），其 apply 由 API 测试覆盖。
- 导出文件实际下载：CSV/JSON/XLSX 三种格式均已在浏览器下载并校验内容与 active 过滤；其他数据集（dictionary/classics 等）未在浏览器逐个导出。
- 审计日志导出与请求编号回溯：浏览器 E2E 验证请求编号筛选（首行编号、大写输入、1/47 命中、摘要与每行 requestId 一致）、重置恢复，未筛选导出（47 行与页面总数一致、11 列表头、含数据与规则动作），并计算下载文件的 SHA-256 后展开 `audit.exported` 详情核对 `sha256`/`rows`/`bytes`；下载响应头 `X-Content-SHA256` 本身不在浏览器下载中读取，其等于响应体 SHA-256 由 API 测试断言；按请求编号过滤的导出（3 行 CSV）由上一轮运行栈实时 API 检查与 API 测试覆盖，浏览器未逐项点击带筛选导出；带筛选条件的导出 URL 由组件测试覆盖，筛选/空结果/上限/公式防护/组合条件/导出审计与摘要由 API 测试覆盖。
- 规则版本对比：浏览器验证 1.0.4 对 1.0.1 与 1.0.5 对 1.0.4；语义版本排序、同键过滤、无更早版本、历史加载失败与重试、嵌套对象键序不敏感由 `RulesPage.spec.ts` 与 Go API 测试覆盖；未在浏览器构造跨 ruleKey 同名版本或超过 100 个版本的规则族。
- 规则停用与基于旧版本起草回滚：本轮已在浏览器覆盖停用（备注必填）与基于已停用版本起草回滚草稿（备注必填、参数复制、草稿未发布）；回滚草稿的再次提交、验证与审批未在浏览器重复走完，由规则 API/服务测试覆盖。

完整后端契约与错误码见 [基础资料中心 README](../../../internal/modules/datacenter/README.md) 与规则模块测试；跨模块设计见 [ADR-0003](../../../docs/adr/0003-r1-data-rules-offline.md)。
