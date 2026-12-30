# R1 基础资料中心（datacenter）

本模块实现 ADM-03/04、ADM-08 与 DATA-01..08 的平台与导入管线：来源/授权登记、代码所有且版本化的数据集字段 schema、资料记录与不可变版本、审核与停用/启用、CSV/JSON/XLSX 导入预览与批次、按批次回滚、导出与审计。

- 代码：`internal/modules/datacenter/{types,service,validation,records,import,export}.go`
- 迁移：`internal/data/migrations/{sqlite,postgres}/0003_reference_data.sql`（初始 schema）、`0006_reference_schema_v2.sql`（hanzi/classics 字段补全）、`0007_reference_schema_v3.sql`（knowledge 关联字段）与 `0008_reference_schema_hanzi_v3.sql`（hanzi 笔画来源元数据）
- HTTP：`internal/api/handlers_datacenter.go`（路由在 `internal/api/server.go` 的 `/api/v1/admin/data/**`）
- 测试：`internal/modules/datacenter/datacenter_test.go`（服务/校验/解析/回滚）与 `internal/api/datacenter_test.go`（权限/CSRF/API 契约/导入导出/审计）

迁移只预置 7 个**空**数据集及其字段 schema，不预置任何汉字、字典、典籍、天文、占星、历法、知识记录或来源。迁移 0006 将 `hanzi`、`classics` 字段 schema 升为 v2（补全 DATA-01/02/05 的规范等级、康熙部首、分体系部外笔画/部首、兼容性风险、条目级版权说明）；迁移 0007 将 `knowledge` 升为 v3，新增 `relatedEntries` 声明式关联；迁移 0008 将 `hanzi` 升为 v3，为每条 `strokeSystems` 来源增加可选 `sourceVersion`、`status`、`updatedAt`（DATA-02 字典版本/校验状态/更新时间），仍不写入任何资料、关联实例或笔画值。测试夹具全部是合成数据（如“明/地/甲”“合成已授权来源”），不代表真实业务数据。

## 1. 数据模型

迁移 `0003_reference_data.sql`（SQLite 与 PostgreSQL 各一份，种子 JSON 不含分号以适配按分号切分的迁移器）建立表与初始 schema；`0006_reference_schema_v2.sql` 更新 hanzi/classics 的 `fields_json` 与 `schema_version=2`；`0007_reference_schema_v3.sql` 为 `knowledge` 增加 `relatedEntries` 并写 `schema_version=3`；`0008_reference_schema_hanzi_v3.sql` 将 `hanzi` 升为 v3（扩展 `strokeSystems` 条目字段，不改变字段数量）：

| 表 | 用途 |
|---|---|
| `data_sources` | 来源/授权登记；`code` 唯一；不物理删除 |
| `reference_datasets` | 代码所有的数据集与字段 schema；预置 7 行 |
| `reference_records` | 资料记录当前状态（含当前版本号、审核状态、启停、审核元数据） |
| `reference_record_versions` | 只追加的不可变快照；`UNIQUE(record_id, version)`；`created_by` 为动作执行人，`content_author_id` 为内容作者 |
| `reference_import_batches` | 导入批次；`status` 为 `applied` / `rolled_back` |
| `reference_import_rows` | 批次行明细：应用/跳过、before/after 版本、before 快照、错误列表、回滚结果 |

记录从不硬删除。编辑、提交、审核、停用、启用、导入、回滚都会追加 `reference_record_versions` 行，旧版本不被覆盖。`record_versions.source_id` 与 `reference_records.source_id` 通过外键 `ON DELETE RESTRICT` 引用来源，配合“来源永不物理删除”，历史版本引用不会被破坏。

## 2. 来源（sources）

- `GET /api/v1/admin/data/sources` → `{items:[Source], total}`，按 `code` 升序。
- `POST /api/v1/admin/data/sources` → 201 `Source`。
- `GET /api/v1/admin/data/sources/{id}` → `Source`。
- `PATCH /api/v1/admin/data/sources/{id}` → `Source`。
- `DELETE /api/v1/admin/data/sources/{id}`（本实现的显式保护入口，永不物理删除）：
  - 被记录或批次的默认来源引用 → `409 source_in_use`，`details={recordCount, importBatchCount}`；
  - 未被引用 → `409 source_retention_required`；请改用 PATCH 将 `authorizationStatus` 设为 `restricted`；
  - 不存在 → `404 not_found`。
  - 该 DELETE 是任务契约“来源不物理删除，被引用时不可删除”的具体化；管理端可不调用。

`Source` 字段：`id, code, name, kind, publisher, licenseName, licenseUrl, authorizationStatus, sourceVersion, notes, recordCount, createdBy, createdByEmail, updatedBy, updatedByEmail, createdAt, updatedAt`。

- `kind`：`dictionary | classic | calendar | astronomy | astrology | library | knowledge | other`（本批对齐新增 `calendar`、`astrology`）。
- `authorizationStatus`：`pending | authorized | restricted`；创建时缺省为 `pending`。
- **授权证据门禁**：`authorizationStatus=authorized` 时必须同时提供 `licenseName`，以及 `licenseUrl` 或写明授权依据的 `notes`；否则 `422 validation_failed`（`fieldErrors` 指明 `licenseName` 与 `licenseUrl`）。`pending/restricted` 可暂不完整；PATCH 合并后的来源同样执行该门禁。仅有状态位不能解锁记录审核通过。
- `code`：1..64，`^[A-Za-z0-9][A-Za-z0-9._-]*$`，创建后不可修改（PATCH 传入相同值可接受，不同值 422）。
- `name` ≤120；`publisher` ≤120；`licenseName` ≤200；`licenseUrl` 为空或 http/https 链接且 ≤500；`sourceVersion` ≤80；`notes` ≤2000。
- 重复 `code` → `409 source_exists`。
- 审计：`source.created`、`source.updated`（PATCH 无实际变化不写审计、不更新时间）。

## 3. 数据集与字段 schema

- `GET /api/v1/admin/data/datasets` → `{items:[Dataset], total}`，按 `sortOrder` 升序（`hanzi, dictionary, classics, astronomy, astrology, calendar, knowledge`）。
- `GET /api/v1/admin/data/datasets/{key}` → `Dataset`；不存在 → 404。
- `GET /api/v1/admin/data/datasets/{key}/impact` → 数据集影响分析（ADM-11，读权限）：`dataset` 为当前数据集（含记录数/字段），`rules` 为 `dataRefs` 精确匹配该 key 的全部规则版本（`id, ruleKey, name, module, version, status, affectedFields, dataRefs`），`modules`/`affectedFields` 为去重并排序的并集，`publishedRules` 仅统计已发布版本；`autoRecompute` 恒为 `false`；`history.supported=false` 并说明 R1 计算引擎不消费基础资料、暂无按数据版本统计的历史结果引用；`note` 说明不会自动改写历史。未知数据集 → 404。该接口只读、不触发重算，用于资料记录页“变更前影响分析”。
- `GET /api/v1/admin/data/datasets/{key}/import-template?format=csv|xlsx` → 导入模板（ADM-04，读权限；`format` 缺省为 `csv`）。CSV/XLSX 第一行表头与导出一致（`key,sourceId,<字段 key...>`），**不含任何数据行**，不预置业务数据；XLSX 另有“字段说明”工作表（字段 key、中文名称、类型、必填、说明、可选项），导入只读首个 `data` 工作表，因此说明表不会被当作数据。下载 `Content-Disposition: attachment`，文件名 `mingli-import-template-{key}.csv|xlsx`。未知数据集 → 404；其他 `format` → 422 `validation_failed`。该接口只读、不写记录与审计。
- `Dataset`：`key, name, description, schemaVersion, fields, recordCount, activeRecordCount, sortOrder, createdAt, updatedAt`。
- `FieldSchema`：`{key, label, type: text|textarea|number|select|json, required, help, options}`；`options` 恒为数组，元素 `{value,label}`。`select` 字段与 `hanzi.categories` 的允许值见下。JSON 字段在 CSV/XLSX 中为 JSON 字符串，在 JSON 中可为原生对象/数组。

| 数据集 | 字段（`*` 必填） |
|---|---|
| `hanzi` 汉字资料（schema v3，18 字段） | `char*` text、`unicode` text、`simplified` text、`traditional` text、`radical` text、`structure` select（`left_right/top_bottom/enclosure/semi_enclosure/single/other`）、`strokeSystems*` json（条目含 `system/strokes/source`，可选 `radical/extraStrokes/sourceVersion/status/updatedAt/note`）、`readings` json、`categories*` json、`wuxing*` json、`meanings` json、`frequency` json（含 `kind: character|name`，可同时记录使用频率与姓名使用频率）、`nameUsage` select（`suitable/caution/unsuitable/unknown`）、`variants` json、`notes` textarea、`kangxiRadical` text、`normLevel` select（`level1/level2/level3/outside/unknown`）、`compatibilityRisk` json |
| `dictionary` 字典条目 | `headword*` text、`reading` text、`definition*` textarea、`edition` text、`source` text、`notes` textarea |
| `classics` 典籍资料（schema v2，10 字段） | `title*` text、`author` text、`collection` select（`shijing/chuci/tang_poetry/song_ci/other`）、`sourceBook` text、`content*` textarea、`interpretation` textarea、`relatedChars` text、`tags` json、`notes` textarea、`licenseNote` textarea（条目级版权/授权说明，整体授权仍以来源登记为准） |
| `astronomy` 天文资料 | `name*` text、`category` select（`planet/constellation/house/aspect/zodiac/node/ephemeris/other`）、`definition*` textarea、`parameters` json、`source` text、`version` text、`notes` textarea |
| `astrology` 占星资料 | `name*` text、`category` select（`planet/sign/house/aspect/chart/config/other`）、`definition*` textarea、`parameters` json、`source` text、`version` text、`notes` textarea |
| `calendar` 历法资料 | `name*` text、`category` select（`solar_calendar/lunar_calendar/ganzhi/solar_term/festival/other`）、`definition*` textarea、`parameters` json、`source` text、`version` text、`notes` textarea |
| `knowledge` 知识资料（schema v3，7 字段） | `title*` text、`category` select（`terminology/concept/method/culture/other`）、`content*` textarea、`source` text、`tags` json、`notes` textarea、`relatedEntries` json（声明式关联条目，见 §3.1） |

完整 JSON（含中文 label/help/options）见 0003 初始种子与 0006/0007 更新后的 `reference_datasets.fields_json`；`FieldSchema` 的 `options` 为 `[{value,label}]`。`dataset.source`/`definition.source` 等是**载荷内出处文本**，与记录的来源登记 `sourceId` 不同；后者始终必填并指向 `data_sources`。

### 3.1 记录校验

通用规则（所有数据集）：

- `key`：去首尾空白，1..128 字符，不允许控制字符；同一数据集内唯一。
- `payload` 必须是 JSON 对象；schema 之外的字段 → `unknown_field`；必填缺失 → `missing_required`。
- `text/textarea/select` 必须是字符串；空的可选值不落库；`select` 只能取 schema 选项值；`number` 必须是数字。
- `json` 字段：`parameters` 必须是 JSON 对象，其余为 JSON 数组（`readings/meanings/frequency/variants/compatibilityRisk/tags` 等）；空的可选数组/对象不落库。
- 写入前统一 trim 字符串、丢弃空可选值、按 Go JSON 规则确定性序列化后入库；来源 `sourceId` 必填且必须存在。

`hanzi` 额外严格校验：

1. `key` 与 `char` 必须是**单个汉字**（Unicode Han），且 `key == char`；否则 `key/invalid_value`、`char/invalid_value` 或 `key/key_mismatch`。
2. `strokeSystems` 非空数组，元素只允许 `{system, strokes, source, radical?, extraStrokes?, sourceVersion?, status?, updatedAt?, note?}`：
   - `system`：`modern | kangxi | other`；`strokes`：1..100 的整数；`source`：必填非空 ≤200；`radical` ≤20；`extraStrokes` 为 0..100 的整数；`sourceVersion` ≤80、`status`：`pending | verified | disputed`、`updatedAt`：RFC3339（保存时归一为 UTC）；`note` ≤500；
   - 现代规范笔画与康熙笔画用不同条目分别保存（`modern` / `kangxi`），可按来源多条并存；同一 `system+source` 不可重复；旧的 `strokeSystems` 版本快照保持不变（DATA-02）。`sourceVersion/status/updatedAt` 为可选字段（旧条目保持兼容），有授权字典/规范时应记录该来源的版本、校验状态与来源更新时间，不推定；
   - 不强制每个字同时提供 modern 与 kangxi，但结构上二者永远分开、不能互相覆盖。
3. `categories` 非空数组，只能取七类：`high_frequency`（高频常用字）、`name_common`（常用人名用字）、`general`（一般用字）、`low_frequency`（低频用字）、`rare`（生僻字）、`variant`（异体字）、`compatibility_risk`（兼容性风险字）；不可重复。
4. `wuxing` 非空数组，元素只允许 `{method, element, school, source?, note?, ruleVersion?, status?}`：
   - `method`：`meaning | shape | sound | strokes | dictionary`，同时接受中文 `字义 | 字形 | 字音 | 笔画 | 字典` 并归一为英文保存；
   - `element`：`金 | 木 | 水 | 火 | 土`；
   - `school` 必填（≤100），用于多流派并存；`source` ≤200、`note` ≤500、`ruleVersion` ≤64；
   - `status`：`pending | verified | disputed`（可选）；
   - 同一 `method+school+source` 不可重复；不同流派或来源可对同一 `method` 并存，不设置无来源的唯一全局属性（DATA-03）。
5. `readings/meanings/frequency/variants/compatibilityRisk` 若提供必须是 JSON 数组（不深度约束内部形状，避免虚构频率/出处）；`readings` 建议 `{pinyin, initials, finals, tone, polyphone}`，`compatibilityRisk` 建议 `{channel: household_registration|id_card|mobile_input|cross_platform_display, level: low|medium|high|unknown, note, source}`，`frequency` 的可靠来源未确认前不得填写虚构值（DATA-07）。`kangxiRadical`、`normLevel` 无可靠授权来源时留空，不推定；`normLevel` 仅允许 schema 的五个选项。`classics.licenseNote` 记录条目级版权/授权说明，不替代来源登记。

`knowledge` 额外校验（ADM-08 关联）：`relatedEntries` 若提供必须是 JSON 数组，元素只允许 `{dataset, key, relation?, note?}`：

- `dataset` 必填、字符串，且必须是七个已预置数据集 key 之一（`hanzi / dictionary / classics / astronomy / astrology / calendar / knowledge`）；
- `key` 必填、字符串，按目标数据集的记录 key 规则校验（如 `hanzi` 目标必须是单个汉字；1..128 字符、不含控制字符）；
- `relation` 可选，字符串 ≤64 字符；`note` 可选，字符串 ≤500 字符；空值不落库；
- 未知项字段 → `unknown_field`；同一 `dataset+key+relation` 重复 → `invalid_value`；指向当前知识条目自身（`dataset=knowledge` 且 `key` 等于当前记录 key）→ `invalid_value`；
- 只校验声明结构，不检查目标记录是否存在/启用（目标可能后续批次导入或被停用）；不建关系表或反向索引，R2 查询/审核必须按当前数据解析目标并如实呈现不可用项。

直接调用校验时返回 `422 validation_failed`，`details={fieldErrors:[{field, code, message}]}`；导入预览/apply 时同一校验变成行级错误并附加 `row/key/column`。

## 4. 记录与版本

- `GET /api/v1/admin/data/records?dataset=&query=&active=&reviewStatus=&limit=&offset=` → `{items:[Record], total}`。
  - `dataset` 为空表示全部；未知数据集 404；`limit` 1..100（缺省 50）、`offset>=0`；越界 → 400 `invalid_request`。
  - `query` 对 `key` 与 `payload_json` 做不区分大小写子串匹配，`%` 与 `_` 按字面量转义（`ESCAPE '\'`）；>200 字符 → 422。
  - `active=true|false`；`reviewStatus` 为 `draft|in_review|approved|rejected`；非法 `active` 为 400，非法枚举为 422。
- `POST /api/v1/admin/data/records`，body `{datasetId, key, payload, sourceId}` → 201 `Record`；同数据集重复 `key` → `409 record_exists`。
- `GET /api/v1/admin/data/records/{id}` → `Record`。
- `PATCH /api/v1/admin/data/records/{id}`，body `{key?, payload?, sourceId?}`（`datasetId` 可传当前值，不可修改）→ `Record`。
- `GET /api/v1/admin/data/records/{id}/history` → `{items:[RecordVersion], total}`，版本倒序，不可变。
- `POST /api/v1/admin/data/records/{id}/submit`、`/review`（body `{decision:"approve"|"reject", note?}`；兼容 `action`/`comment` 别名）、`/retire`、`/reactivate` → 更新后的 `Record`。

`Record`：`id, datasetId, key, payload, sourceId, version, reviewStatus, active, createdBy, createdByEmail, updatedBy, updatedByEmail, submittedBy, submittedAt, reviewedBy, reviewedByEmail, reviewedAt, reviewNote, retiredBy, retiredAt, createdAt, updatedAt`。

`RecordVersion`：`id, recordId, version, action, key, payload, sourceId, reviewStatus, active, createdBy, createdByEmail, contentAuthorId, contentAuthorEmail, reviewedBy, reviewedByEmail, reviewComment, reviewedAt, batchId, createdAt`。`action` ∈ `created|updated|submitted|reviewed|retired|reactivated|imported|rolled_back`。`createdBy` 是该版本动作执行人；`contentAuthorId` 是当前内容作者（提交/审核不改变内容作者，编辑/导入/新建改变）。

### 4.1 状态机

| 动作 | 允许的前置状态 | 结果 | 版本动作 |
|---|---|---|---|
| 新建 | — | `draft`、`active=true`、v1 | `created` |
| 编辑 | `active && reviewStatus != in_review` | `draft`、清除提交/审核/停用元数据、版本+1 | `updated` |
| 提交 | `active && reviewStatus ∈ {draft, rejected}` | `in_review`、记录提交人/时间、清除审核元数据 | `submitted` |
| 审核通过 | `active && in_review` | `approved`、记录审核人/时间/备注 | `reviewed` |
| 审核驳回 | `active && in_review` | `rejected`、记录审核人/时间/备注 | `reviewed` |
| 停用 | `active` | `active=false`、记录停用人/时间；保留审核状态 | `retired` |
| 启用 | `!active` | `active=true`、清除停用元数据；保留审核状态 | `reactivated` |

非法状态转换 → `422 invalid_state`。编辑已通过记录会回到 `draft`，旧审核版本保留在历史中，必须重新提交审核。

**审核分离**：`/review` 时，审核人不得等于当前最新版本的 `createdBy`（提交人/上一动作人）或 `contentAuthorId`（内容作者）；否则 `422 self_review_forbidden`，`details={recordId, version, contentAuthorId, versionCreatedBy}`。需两名管理员（测试中为 root 与 data_admin）。

**来源授权门禁**：`approve` 前读取当前记录的来源；仅 `authorizationStatus == authorized` 才能通过，否则 `422 source_not_authorized`，`details={recordId, sourceId, sourceCode, authorizationStatus, requiredAuthorizationStatus:"authorized", hint}`。草稿保存、导入 apply、提交审核允许来源为 `pending/restricted`；`reject` 不受授权门禁限制。

## 5. 导入

- `POST /api/v1/admin/data/imports/preview`（multipart：`file, datasetId, format, mapping?, sourceId?, skipInvalidRows?`）→ 200 `ImportPreview`，**不写库**。
- `POST /api/v1/admin/data/imports`（同上 + `previewDigest`）→ 201 `ImportBatch`（含行明细）。
- 文件：`csv` / `json` / `xlsx`（真实 Excel，使用 `github.com/xuri/excelize/v2` 读写）；CSV/XLSX 首行表头；XLSX 读取首个工作表；JSON 顶层必须是对象数组（`_meta` 被忽略）。
- 只有表头、没有数据行的文件（例如尚未填写的导入模板）在预览/应用时返回 `422 empty_file`（`details={datasetId,totalRows:0}`），不会生成空批次；模板下载接口见 §3。
- 上限：文件 ≤ 5 MiB（超出 413 `file_too_large`）；数据行 ≤ 500（超出 422 `too_many_rows`）；CSV/XLSX 的全空行被跳过，空行不计入 `row`。
- `row` 为**数据行序号（不含表头，从 1 开始）**：CSV/XLSX 为非空数据行顺序；JSON 为数组下标 +1。错误行 `row` 即此序号。
- `format` 必填；`datasetId` 必填；`sourceId` 为默认来源（可填来源 id 或 code，响应中归一为 id）。

### 5.1 字段映射

- `mapping` 是 JSON 对象 `{"源列":"目标"}`；目标只能是 `key`、`sourceId` 或字段 key。
- **未提供 `mapping`（或为 `{}`）**：自动映射所有列——按字段 key（不区分大小写）、字段中文 label、`key`/`记录键`/`主键`、`sourceId`/`source_id`/`来源id`。`来源` 列映射到载荷字段 `source`（如 astronomy/calendar/astrology 的字段 label），不会误映射为 `sourceId`。自动映射出现重复目标时返回 `422 invalid_mapping`，请显式提供 mapping。
- **提供 `mapping`**：作为完整映射；未列出的源列被忽略。映射的源列必须存在、目标必须合法、一个目标只能对应一个源列、有数据行时必须映射 `key`；否则 `422 invalid_mapping`。
- 记录来源解析顺序：行内 `sourceId` 列（id 或 code）→ 表单默认 `sourceId` → 既有记录的当前来源（仅更新时）；新建记录无来源 → 行错误 `missing_required`（field `sourceId`）。
- 行内 `sourceId` 值找不到来源 → 行错误 `source_not_found`。

### 5.2 行级校验与错误

- 错误列表 `preview.errors` 为扁平数组：`{row, key?, column?, field?, code, message}`（`row` 始终有；`column` 为映射的源列；字段路径如 `strokeSystems[0].system`、`categories[0]`）。
- `errorRows` = 有错误的行数；`errors` 包含全部错误条目（一行可多条）。`validRows = totalRows - errorRows`。
- 错误码：`missing_required`、`invalid_type`、`invalid_enum`、`invalid_value`、`invalid_json`、`unknown_field`、`duplicate_key`（同一文件内 key 重复，后出现的行为错）、`key_mismatch`、`source_not_found`。
- 重复 key 是指**文件内重复**；已存在的 key 是更新（`action=update`），不是重复错误。
- `skipInvalidRows`：默认 `false`；若 `errorRows>0` 且为 `false`，apply 返回 `422 import_has_errors`，`details={datasetId,totalRows,validRows,errorRows,errors}`，**不导入任何行**。为 `true` 时仅导入有效行，错误行写入批次行明细（`status=skipped`、`errors`、无 `recordId`）。
- 导入新建记录/更新既有记录都以**新草稿版本**进入审核，不携带旧审核结论（ADR-0003）：`reviewStatus=draft`、`active=true`；更新会额外清除提交/审核/停用元数据。

### 5.3 预览响应

`ImportPreview`：`datasetId, format, fileName, columns, mapping, totalRows, validRows, errorRows, errors, rows, rowsTruncated, impact, previewDigest, skipInvalidRows, sourceId?, canApply`。

- `columns`：CSV/XLSX 为表头顺序；JSON 为所有行键的并集（排除 `_meta`）并**按字典序排序**（JSON 对象无序，保证预览稳定）。
- `rows`：首屏最多 20 条有效行，`{row, key, sourceId, payload, action:"create"|"update", recordId?, currentVersion?}`；`rowsTruncated` 表示有效行超过 20。
- `impact`：`{create, update, validRows, errorRows, skippedRows}`；`skippedRows` 为 `errorRows`（显式跳过时会被跳过）。`canApply = errorRows == 0 || skipInvalidRows`。
- `previewDigest`：SHA-256（hex）。输入包括 `datasetId`、`format`、实际 `mapping`、归一后的默认 `sourceId`、`skipInvalidRows`、文件 SHA-256，以及**当前数据集全部记录的 `{key, version}` 快照**。因此文件、映射、默认来源、跳过选项变化，或预览后该数据集有任何记录新增/编辑/审核/启停，摘要都会变化。

### 5.4 apply 与批次

- apply 在同一事务中重新解析、校验并计算摘要；`previewDigest` 缺失 → `422 validation_failed`（`fieldErrors` 含 `previewDigest/missing_required`）；不一致 → `409 preview_digest_mismatch`（`details={provided,current}`）。SQLite 单写连接；PostgreSQL 在事务内对数据集记录 `FOR UPDATE` 后重算摘要，避免并发覆盖。
- apply 成功返回 `201 ImportBatch` 详情（含 `rows`）。`ImportBatch` 字段：`id, datasetId, format, fileName, fileSize, fileSha256, previewDigest, sourceId?, mapping, skipInvalidRows, status, totalRows, validRows, errorRows, appliedRows, skippedRows, createdBy, createdByEmail, createdAt, rolledBackBy, rolledBackByEmail, rolledBackAt, rows?, rollback?`。
  - `status`：`applied` 或 `rolled_back`（跳过部分行仍为 `applied`，通过 `skippedRows` 与行 `status` 表达）。
  - `rows`（仅详情/回滚响应）：`{id, row, status:"applied"|"skipped", recordId?, key, action:""|"created"|"updated", beforeVersion, afterVersion, errors, rollbackStatus:"", rollbackReason, rollbackVersion, rollbackObservedVersion}`。`errors` 与预览相同的扁平结构。
- 批次列表 `GET /api/v1/admin/data/imports?limit=&offset=` → `{items:[ImportBatch 摘要（无 rows）], total}`，按 `createdAt` 倒序；`GET /api/v1/admin/data/imports/{id}` → 详情含全部行明细；不存在 → 404。
- 审计：`data.import.applied`（批次级）+ 每条导入记录 `data.record.created`/`data.record.updated`（details 含 `importId`）。

## 6. 批次回滚

`POST /api/v1/admin/data/imports/{id}/rollback` → 200 `ImportBatch` 详情（`status=rolled_back`，`rollback` 摘要）。仅作用于本批次 `status=applied` 的行：

1. 读取记录当前版本（PostgreSQL `FOR UPDATE`）；若 `当前版本 != 该行 afterVersion`（被后续批次、编辑、提交/审核、停用/启用等改变）→ 不覆盖；该行 `rollbackStatus=skipped`、`rollbackReason=version_conflict`、`rollbackObservedVersion=当前版本`，写入 `rollback.skipped`（`{recordId,key,reason,expectedVersion,currentVersion}`）。
2. 本批次**更新**的记录（`beforeVersion>0` 且版本匹配）：按行内 `before_snapshot_json` 恢复 `key/payload/sourceId/reviewStatus/active` 及提交/审核/停用元数据与内容作者，**追加**新版本（`action=rolled_back`、`version=当前+1`、`batch_id=本批次`），不覆盖旧版本；`rollbackStatus=restored`。
3. 本批次**新建**的记录（`beforeVersion=0`）：`active=false`，记录 `retiredBy/retiredAt`，保留当前内容与审核状态，**追加** `rolled_back` 版本；不物理删除；`rollbackStatus=retired`。
4. 错误行（`status=skipped`）不参与回滚。
5. 其他批次的行与记录不被触碰；若本批次记录的当前版本已被另一批次改变，则按冲突跳过，不误伤后续数据。
6. 批次状态更新为 `rolled_back`，记录回滚人/时间，写审计 `data.import.rolled_back`（details 含 restored/retired/skipped 数量与 keys）；同时为受影响的记录写 `data.record.updated`（恢复）或 `data.record.retired`（新建记录停用）。
7. 重复回滚 → `409 import_already_rolled_back`（`details={importId, rolledBackAt}`）。

`rollback` 摘要：`{restored:[{recordId,key,version}], retired:[{recordId,key,version}], skipped:[{recordId,key,reason,expectedVersion,currentVersion}]}`；`version` 为本次回滚追加的新版本号（跳过项无 `version`）。

## 7. 导出

`GET /api/v1/admin/data/export?dataset=&format=csv|json|xlsx`（读权限即可，无 CSRF），仅导出**当前 `active=true`** 的记录，按 `key` 升序。

- CSV：`Content-Type: text/csv; charset=utf-8`，表头 `key,sourceId,<字段 key...>`（schema 顺序），文本为原值，数字为字面量，list/object 字段为紧凑 JSON 字符串；UTF-8 无 BOM。
- XLSX：真实 `.xlsx`（`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`），首个工作表名 `data`，表头与 CSV 相同；数字字段写为数值，其余为字符串，list/object 字段为 JSON 字符串。
- JSON：`application/json; charset=utf-8`，顶层为对象数组；每个对象为 `key, sourceId, <payload 字段...>, _meta`；list/object 字段保持原生 JSON；`_meta={recordId,datasetId,sourceCode,sourceName,reviewStatus,active,version,createdAt,updatedAt}`。`_meta` 在再导入时被忽略，因此导出文件可直接回导（以新草稿版本更新既有 key，不携带旧审核状态）。
- 响应头：`Content-Disposition: attachment; filename="reference-<dataset>-<UTC时间>.<ext>"`。
- 空数据集：CSV/XLSX 仍输出表头；JSON 输出 `[]`。
- 参数：`dataset` 缺失 → 422；未知数据集 → 404；未知 `format` → 422；`format` 缺省时按 `csv`。

## 8. 权限、CSRF 与审计

- 读（列表/详情/历史/批次/导出）：`admin.data.read`。
- 写（来源与记录的 POST/PATCH/DELETE、submit/review/retire/reactivate、导入 preview/apply、回滚）：`admin.data.manage` + `X-CSRF-Token`。
- 未登录 → `401 unauthenticated`；权限不足 → `403 forbidden`；CSRF 失败 → `403 csrf_invalid`。错误统一为现有 `{error:{code,message,requestId,details?}}`。
- 审计动作：`source.created`、`source.updated`、`data.record.created`、`data.record.updated`、`data.record.submitted`、`data.record.reviewed`、`data.record.retired`、`data.record.reactivated`、`data.import.applied`、`data.import.rolled_back`。审计与业务写入在同一事务中提交。

## 9. 错误码速查

| HTTP | code | 场景 |
|---|---|---|
| 400 | `invalid_request` | JSON 语法/未知字段、非法 `active`/分页、非 multipart 导入 |
| 401 | `unauthenticated` | 无有效后台会话 |
| 403 | `forbidden` / `csrf_invalid` | 权限不足 / CSRF 失败 |
| 404 | `not_found` | 来源、数据集、记录、批次不存在 |
| 409 | `source_exists` | 来源 code 重复 |
| 409 | `source_in_use` / `source_retention_required` | 删除被引用来源 / 未引用来源也不物理删除 |
| 409 | `record_exists` | 同数据集 key 重复（创建或改 key） |
| 409 | `preview_digest_mismatch` | apply 摘要与当前文件/映射/数据状态不一致 |
| 409 | `import_already_rolled_back` | 批次已回滚 |
| 413 | `file_too_large` | 导入文件 > 5 MiB |
| 422 | `validation_failed` | 字段/请求校验失败；`details.fieldErrors` |
| 422 | `import_has_errors` | 有错误行且未跳过；`details` 含计数与全部 errors |
| 422 | `invalid_file` | CSV/XLSX/JSON 结构错误 |
| 422 | `invalid_mapping` | 映射源列/目标/重复/缺少 key |
| 422 | `too_many_rows` | 数据行 > 500 |
| 422 | `source_not_authorized` | approve 时来源非 authorized |
| 422 | `self_review_forbidden` | 审核人等于当前版本创建人或内容作者 |
| 422 | `invalid_state` | 非法状态转换（审核中编辑、重复停用/启用等） |

## 10. 验证

```powershell
gofmt -l cmd internal pkg
go vet ./internal/api ./internal/modules/datacenter
go test ./internal/api ./internal/modules/datacenter -count=1

# Optional: PostgreSQL 方言与 FOR UPDATE/布尔/LIKE ESCAPE 实测（会清空所给数据库的 public schema，仅用丢弃式测试库）
$env:DATACENTER_POSTGRES_TEST_DSN = "postgres://user:pass@127.0.0.1:5432/mingli_dc_test?sslmode=disable"
go test ./internal/modules/datacenter -run TestPostgresReferenceDataFlow -count=1 -v
```

2026-12-30 本机结果：`gofmt -l cmd internal pkg` 无输出；`go vet ./...` 通过；`go test ./...` 全部通过；`go test ./internal/api ./internal/modules/datacenter -count=1` 通过（api 约 3-5s、datacenter 约 2.7s）。另在一次性 PostgreSQL 17 容器上验证：已有 `TestPostgresFoundation`（执行 0001–0008 迁移）通过，新增 `TestPostgresReferenceDataFlow` 通过（Hanzi 记录生命周期、自审拒绝、导入 apply、过期摘要冲突、回滚、`active=false` 布尔过滤、JSON 导出）；`schema_migrations` 含 0008、`hanzi` 为 schema v3（18 字段）、`knowledge` 为 schema v3。`DATACENTER_POSTGRES_TEST_DSN` 与 R0 的 `POSTGRES_TEST_DSN` 分开，避免与已有的 `DROP SCHEMA public` 集成测试并发冲突；未设置时该测试跳过。

API 测试覆盖：权限与 CSRF、来源创建/更新/删除保护、7 个空数据集 schema、记录创建→编辑→历史→第二管理员审核/驳回→停用→启用、hanzi 严格校验与中文 method 归一、pending/restricted 来源禁止 approve 与授权后放行、导入预览错误行/重复/缺字段/映射/摘要/跳过、批次详情、回滚保留历史、后续批次冲突不覆盖、批次新建记录回滚为停用、CSV/JSON/XLSX 导出与回导、文件与行数上限、过滤分页、全部审计动作。
