# 数据库设计（R0/R1 已实现范围）

- 日期：2026-12-30
- 分支：`feature/r1-data-foundation`
- 状态：R0 与 R1 **已落地**的数据库结构说明；R2+ 业务实体尚未建表，本文只列出规划映射，不冒充已实现。
- 关联需求：DATA-09、ARC-06、REC-01、REC-02、DATA-08、SEC-01 至 SEC-03、ADM-02/03/04/05/08/10/11/12
- 权威来源：[SQLite 迁移](../internal/data/migrations/sqlite)、[PostgreSQL 迁移](../internal/data/migrations/postgres) 与桌面 [schema.go](../apps/desktop/schema.go)。本文与迁移不一致时以迁移为准；文末一致性测试会同时校验表清单与迁移、桌面 schema 是否一致。

## 1. 约定

| 项 | 约定 |
| --- | --- |
| 主键 | 业务表统一使用 `TEXT` 主键（应用生成的 UUID 字符串）；无自增序列，便于版本引用与未来同步预留稳定标识 |
| 时间 | 应用写入 UTC；SQLite 根库使用 `DATETIME`（文本），PostgreSQL 使用 `TIMESTAMPTZ`；桌面本地库使用定宽 UTC 文本 |
| 布尔 | SQLite 使用 `0/1`，PostgreSQL 使用 `FALSE/TRUE`；迁移中的差异仅限类型与字面量 |
| JSON | 统一以 `TEXT` 保存规范化 JSON（`*_json`），写入前由模块校验；不存可执行脚本 |
| 加密 | 个人数据密文以 `enc:v1:` 前缀保存，AES-256-GCM + 随机 nonce + AAD 绑定记录标识；明文不进入普通列、日志或仓库 |
| 迁移 | 迁移只追加、不修改已应用文件；`schema_migrations` 记录版本，迁移与记账在同一事务内完成 |
| 方言 | SQLite 与 PostgreSQL 表、列、约束、索引名称一致；已知差异仅为时间/布尔类型（见第 2 节） |
| 删除 | R1 不做软删除/墓碑/云同步；档案与分享硬删除并级联，审计事实与历史版本保留。同步语义见 [ADR-0004 待签提案](adr/0004-r1-sync-conflict-and-deletion.md) |

## 2. 迁移历史

根库（API/Worker）的迁移嵌入在 `internal/data/migrations/{sqlite,postgres}/`，由 `database.Migrate` 按版本顺序执行，并写入 `schema_migrations(version, applied_at)` 账本：

| 版本 | 内容 |
| --- | --- |
| `0001_r0_foundation` | 身份与角色（`users`、`roles`、`permissions`、`role_permissions`、`user_roles`）、`sessions`、`audit_logs`、`background_tasks`、`sample_calculations` |
| `0002_r1_profiles` | `profiles`、`birth_infos`、`profile_shares`；出生版本 `UNIQUE(profile_id, version)` |
| `0003_reference_data` | `data_sources`、`reference_datasets`、`reference_records`、`reference_record_versions`、`reference_import_batches`、`reference_import_rows`；仅写入 7 个空数据集 schema，不写任何资料记录 |
| `0004_rules` | `algorithm_versions`、`rule_versions`（含每个 `rule_key` 至多一个 published 的部分唯一索引）、`validation_runs` |
| `0005_birth_calendar_snapshots` | `birth_infos` 追加加密历法快照与算法/规则/数据版本列，并建 `(calendar_rule_key, calendar_rule_version)` 索引；旧行保留空默认值，读取时按旧行兼容处理 |
| `0006_reference_schema_v2` | 更新 `hanzi`、`classics` 的 `fields_json` 与 `schema_version`：`hanzi` 增至 18 字段（`kangxiRadical`、`normLevel`、`compatibilityRisk`，`strokeSystems` 条目可选 `radical`/`extraStrokes`），`classics` 增至 10 字段（`licenseNote`） |
| `0007_reference_schema_v3` | 为 `knowledge` 增加可选 `relatedEntries` 字段并将 `schema_version` 升为 `3`：声明式关联 `{dataset, key, relation?, note?}`，目标必须为七个已预置数据集之一、`key` 通过目标数据集键校验且不能自指；不建反向索引，不要求目标在写入时已存在，不预置任何知识记录或关联 |
| `0008_reference_schema_hanzi_v3` | 将 `hanzi` 的 `schema_version` 升为 `3` 并更新 `strokeSystems` 字段说明：每个笔画来源条目可带 `sourceVersion`（≤80）、`status`（pending/verified/disputed）、`updatedAt`（RFC3339，归一到 UTC），补齐 DATA-02 的字典版本/校验状态/更新时间；仍为 18 个顶层字段，旧条目无这些可选字段时保持兼容，不预置任何资料 |

SQLite 与 PostgreSQL 的差异：时间列 `DATETIME` ↔ `TIMESTAMPTZ`；`skip_invalid_rows` 默认 `0` ↔ `FALSE`；`active` 默认 `1` ↔ `TRUE`。其余结构一致。

校验入口：`go test ./internal/api ./internal/modules/datacenter ./internal/infrastructure/database ./internal/rules`（SQLite 默认执行；PostgreSQL 由 `POSTGRES_TEST_DSN` / `DATACENTER_POSTGRES_TEST_DSN` 开启）。

升级路径由 `TestSchemaUpgradePreservesLegacyReferenceRows` 覆盖：先只应用 0001–0006 并写入旧 schema 下的 `hanzi`、`knowledge` 记录与来源，再通过生产 `database.Migrate` 升级到 0008，验证迁移账本、`hanzi`/`knowledge` schema v3、`fields_json` 仍为合法 JSON 且包含新字段帮助，同时旧记录 payload 与来源数据保持不变。

## 3. 根库表清单（自动化校验）

下表由 `TestSchemaInventoryMatchesDatabaseDesign` 与真实迁移后的 SQLite 表集合比对；新增/删除表时必须同步迁移与本节：

<!-- schema-app-tables:start -->
- `algorithm_versions`
- `audit_logs`
- `background_tasks`
- `birth_infos`
- `data_sources`
- `permissions`
- `profile_shares`
- `profiles`
- `reference_datasets`
- `reference_import_batches`
- `reference_import_rows`
- `reference_record_versions`
- `reference_records`
- `role_permissions`
- `roles`
- `rule_versions`
- `sample_calculations`
- `schema_migrations`
- `sessions`
- `user_roles`
- `users`
- `validation_runs`
<!-- schema-app-tables:end -->

## 4. 根库逐表设计

### 4.1 身份、会话与审计

#### `users`

- 字段：`id` PK；`email` NOT NULL UNIQUE；`password_hash` NOT NULL；`display_name` NOT NULL；`status` NOT NULL DEFAULT `'active'`，CHECK `active|disabled`；`created_at`、`updated_at` NOT NULL。
- 关系：`profiles.owner_user_id`、`sessions.user_id`、`user_roles.user_id`、`profile_shares.grantee_user_id` 级联删除；`profile_shares.granted_by`、`sample_calculations.user_id` 为 `RESTRICT`；资料中心各表的创建人/审核人/回滚人为 `SET NULL`（保留业务事实）；规则版本、算法版本与验证运行只保存操作者标识/邮箱而不设外键，同样保留历史。
- 说明：账号不做物理删除；停用通过 `status`。其业务数据是否删除仍按 D-10 与 ADR-0004 决策。

#### `roles`

- 字段：`code` PK；`name` NOT NULL；`scope` NOT NULL，CHECK `admin|user`；`description` NOT NULL DEFAULT `''`；`created_at` NOT NULL。
- 说明：角色为代码种子（超级管理员、数据管理员、规则管理员、AI 运营管理员、只读审核人员等），由 RBAC 种子幂等写入。

#### `permissions`

- 字段：`code` PK；`name` NOT NULL；`description` NOT NULL DEFAULT `''`；`created_at` NOT NULL。

#### `role_permissions`

- 字段：`role_code`、`permission_code` 复合 PK；`created_at` NOT NULL。
- 外键：`role_code` → `roles.code`、`permission_code` → `permissions.code`，均 `ON DELETE CASCADE`。

#### `user_roles`

- 字段：`user_id`、`role_code` 复合 PK；`granted_at` NOT NULL；`granted_by` 可空（操作者标识，不做外键，以保留历史）。
- 外键：`user_id` → `users.id` `CASCADE`；`role_code` → `roles.code` `RESTRICT`（被引用角色不能被删）。

#### `sessions`

- 字段：`id` PK；`user_id` NOT NULL；`kind` NOT NULL，CHECK `user|admin`；`token_hash` NOT NULL UNIQUE（只存哈希）；`csrf_token` NOT NULL；`expires_at` NOT NULL；`created_at` NOT NULL；`revoked_at` 可空；`ip`、`user_agent` NOT NULL DEFAULT `''`。
- 外键：`user_id` → `users.id` `ON DELETE CASCADE`。
- 索引：`idx_sessions_user(user_id)`、`idx_sessions_expiry(expires_at)`。
- 说明：普通用户与管理端会话由 `kind` 区分，不可互相越权使用（API 层校验）。

#### `audit_logs`

- 字段：`id` PK；`actor_user_id` 可空（无外键）；`actor_email` 默认 `''`；`action` NOT NULL；`resource_type`、`resource_id` 默认 `''`；`result` 默认 `'success'`；`request_id` 默认 `''`；`details_json` 默认 `'{}'`；`ip` 默认 `''`；`created_at` NOT NULL。
- 索引：`idx_audit_created(created_at)`、`idx_audit_action(action)`。
- 说明：审计不随用户/资源删除而删除，不存明文出生资料；`actor_user_id` 故意不设外键，确保账号删除后仍可追溯操作事实。查询按时间/动作/资源/操作者/结果过滤在应用层完成。

### 4.2 任务与工程样例

#### `background_tasks`

- 字段：`id` PK；`type` NOT NULL；`payload_json` DEFAULT `'{}'`；`result_json` 可空；`status` DEFAULT `'queued'`，CHECK `queued|running|succeeded|failed|canceled`；`owner_user_id` 可空（无外键）；`attempts` DEFAULT 0；`max_attempts` DEFAULT 3；`timeout_seconds` DEFAULT 30；`available_at` NOT NULL；`locked_at`、`locked_by` 可空；`last_error` DEFAULT `''`；`idempotency_key` UNIQUE 可空；`created_at`/`updated_at` NOT NULL；`completed_at` 可空。
- 索引：`idx_tasks_claim(status, available_at, created_at)`（领取路径）；`idempotency_key` 唯一索引。
- 说明：Worker 以租约领取（`locked_by`/`locked_at`）、失败重试与超时回队；领取与状态迁移见 `internal/modules/tasks`。`owner_user_id` 不设外键以保留任务事实。

#### `sample_calculations`

- 字段：`id` PK；`user_id` NOT NULL；`input_json` NOT NULL；`output_json` NOT NULL；`algorithm_version` NOT NULL；`rule_version` NOT NULL；`created_at` NOT NULL。
- 外键：`user_id` → `users.id` `RESTRICT`。
- 索引：`idx_sample_user_created(user_id, created_at)`。
- 说明：R0 工程验证样例记录；不是命理业务结果。

### 4.3 人物档案与历法快照

#### `profiles`

- 字段：`id` PK；`owner_user_id` NOT NULL；`payload_encrypted` NOT NULL（展示名、关系、性别、备注等密文）；`current_version` DEFAULT 1；`created_at`、`updated_at` NOT NULL。
- 外键：`owner_user_id` → `users.id` `ON DELETE CASCADE`；索引 `idx_profiles_owner(owner_user_id, updated_at)`。
- 说明：普通列不保存明文展示资料；分享关系见 `profile_shares`。

#### `birth_infos`

- 字段：`id` PK；`profile_id` NOT NULL；`version` NOT NULL；`schema_version` NOT NULL；`payload_encrypted` NOT NULL（完整出生输入与地点/时区/原始历法密文）；`created_by` 可空；`created_at` NOT NULL；迁移 0005 追加 `calendar_snapshot_encrypted`、`calendar_algorithm_version`、`calendar_rule_key`、`calendar_rule_version`、`calendar_data_version`（均为 NOT NULL DEFAULT `''`）。
- 约束：`UNIQUE(profile_id, version)`；索引 `idx_birth_infos_profile(profile_id, version)`、`idx_birth_infos_calendar_rule(calendar_rule_key, calendar_rule_version)`。
- 外键：`profile_id` → `profiles.id` `ON DELETE CASCADE`；`created_by` → `users.id` `ON DELETE SET NULL`。
- 说明：版本只追加（服务层禁止更新历史；桌面端另有触发器）；历法快照与出生输入同事务写入，读取时用密文快照与版本列交叉校验；迁移前旧行五列为空，按旧行兼容读取且不计版本引用。

#### `profile_shares`

- 字段：`profile_id`、`grantee_user_id` 复合 PK；`access_level` NOT NULL，CHECK `view|edit`；`granted_by` NOT NULL；`created_at` NOT NULL。
- 外键：`profile_id` → `profiles.id` `CASCADE`；`grantee_user_id` → `users.id` `CASCADE`；`granted_by` → `users.id` `RESTRICT`。
- 索引：`idx_profile_shares_grantee(grantee_user_id)`。

### 4.4 基础资料中心

#### `data_sources`

- 字段：`id` PK；`code` NOT NULL UNIQUE；`name` NOT NULL；`kind` NOT NULL，CHECK `dictionary|classic|calendar|astronomy|astrology|library|knowledge|other`；`publisher`、`license_name`、`license_url` 默认 `''`；`authorization_status` DEFAULT `'pending'`，CHECK `pending|authorized|restricted`；`source_version`、`notes` 默认 `''`；`created_by`/`updated_by` 可空；`created_by_email`/`updated_by_email` 默认 `''`；`created_at`/`updated_at` NOT NULL。
- 索引：`idx_data_sources_kind(kind)`、`idx_data_sources_authorization(authorization_status)`。
- 外键：创建人/更新人 → `users.id` `SET NULL`。
- 应用约束：`authorization_status='authorized'` 必须同时有许可名称与许可链接或许可依据（书面 notes）；引用未授权来源的记录不得审核通过。来源不物理删除（应用层与 `RESTRICT` 外键共同保护）。

#### `reference_datasets`

- 字段：`key` PK；`name` NOT NULL；`description` DEFAULT `''`；`schema_version` DEFAULT `'1'`；`fields_json` NOT NULL；`sort_order` DEFAULT 0；`created_at`/`updated_at` NOT NULL。
- 种子：按 `sort_order` 写入 `hanzi`、`dictionary`、`classics`、`astronomy`、`astrology`、`calendar`、`knowledge` 七个**空**数据集；`classics` 为 schema v2，`hanzi` 与 `knowledge` 为 schema v3（`hanzi` 的 `strokeSystems` 来源元数据、`knowledge` 的 `relatedEntries`）。无预置来源、资料记录或关联实例。

#### `reference_records`

- 字段：`id` PK；`dataset_id` NOT NULL；`key` NOT NULL；`payload_json` NOT NULL；`source_id` NOT NULL；`version` NOT NULL；`review_status` NOT NULL，CHECK `draft|in_review|approved|rejected`；`active` NOT NULL DEFAULT 1；`created_by`/`updated_by`/`submitted_by`/`reviewed_by`/`retired_by` 可空；对应 `*_email` 与 `review_note` 默认 `''`；`submitted_at`/`reviewed_at`/`retired_at` 可空；`created_at`/`updated_at` NOT NULL。
- 约束：`UNIQUE(dataset_id, key)`；索引 `idx_reference_records_source(source_id)`、`idx_reference_records_listing(dataset_id, updated_at)`。
- 外键：`dataset_id` → `reference_datasets.key` `RESTRICT`；`source_id` → `data_sources.id` `RESTRICT`；各用户字段 → `users.id` `SET NULL`。
- 说明：`payload_json` 是当前版本规范化载荷；稳定身份为 `(dataset_id, key)`，历史在 `reference_record_versions`。

#### `reference_record_versions`

- 字段：`id` PK；`record_id` NOT NULL；`version` NOT NULL；`action` NOT NULL，CHECK `created|updated|submitted|reviewed|retired|reactivated|imported|rolled_back`；`key` NOT NULL；`payload_json` NOT NULL；`source_id` NOT NULL；`review_status` NOT NULL，CHECK `draft|in_review|approved|rejected`；`active` NOT NULL；`created_by`/`content_author_id`/`reviewed_by` 可空；`created_by_email`/`content_author_email`/`reviewed_by_email`/`review_comment` 默认 `''`；`reviewed_at` 可空；`batch_id` 可空；`created_at` NOT NULL。
- 约束：`UNIQUE(record_id, version)`；索引 `idx_reference_record_versions_batch(batch_id)`。
- 外键：`record_id` → `reference_records.id` `RESTRICT`；`source_id` → `data_sources.id` `RESTRICT`；`batch_id` → `reference_import_batches.id` `SET NULL`；用户字段 → `users.id` `SET NULL`。
- 说明：不可变版本快照；编辑、审核、停用、启用、回滚、导入都追加新版本，不覆盖旧版本。

#### `reference_import_batches`

- 字段：`id` PK；`dataset_id` NOT NULL；`format` NOT NULL，CHECK `csv|json|xlsx`；`file_name`/`file_sha256`/`mapping_json`/`created_by_email`/`rolled_back_by_email` 默认 `''`；`file_size` DEFAULT 0；`preview_digest` NOT NULL；`source_id` 可空；`skip_invalid_rows` DEFAULT false；`status` DEFAULT `'applied'`，CHECK `applied|rolled_back`；`total_rows`/`valid_rows`/`error_rows`/`applied_rows`/`skipped_rows` DEFAULT 0；`created_by` 可空；`created_at` NOT NULL；`rolled_back_by` 可空；`rolled_back_at` 可空。
- 索引：`idx_reference_import_batches_created(created_at)`、`idx_reference_import_batches_dataset(dataset_id, created_at)`。
- 外键：`dataset_id` → `reference_datasets.key` `RESTRICT`；`source_id` → `data_sources.id` `RESTRICT`；`created_by`/`rolled_back_by` → `users.id` `SET NULL`。
- 说明：应用导入时必须匹配 `preview_digest`；批次回滚只回退当前版本仍等于该批次产物的记录，冲突行留在 `reference_import_rows` 的 `rollback_status/reason`。

#### `reference_import_rows`

- 字段：`id` PK；`batch_id` NOT NULL；`row_number` NOT NULL；`status` NOT NULL，CHECK `applied|skipped`；`record_id` 可空；`key` 默认 `''`；`action` 默认 `''`，CHECK `''|created|updated`；`before_version`/`after_version`/`rollback_version`/`rollback_observed_version` 默认 0；`before_snapshot_json` 默认 `''`；`errors_json` 默认 `'[]'`；`rollback_status` 默认 `''`，CHECK `''|restored|retired|skipped`；`rollback_reason` 默认 `''`；`created_at` NOT NULL。
- 约束：`UNIQUE(batch_id, row_number)`；索引 `idx_reference_import_rows_batch(batch_id, row_number)`。
- 外键：`batch_id` → `reference_import_batches.id` `ON DELETE CASCADE`；`record_id` → `reference_records.id` `RESTRICT`。
- 说明：`row_number` 为不含表头的数据行序号（从 1 开始）；错误行与回滚结果保留以供审计。

### 4.5 规则、算法与验证

#### `algorithm_versions`

- 字段：`code` PK；`module` NOT NULL；`version` NOT NULL；`name` NOT NULL；`description`、`source_ref`、`dependency`、`rule_key` 默认 `''`（`rule_key` 实际由种子写入）；`status` DEFAULT `'published'`，CHECK 仅 `published`；`created_by` DEFAULT `'system'`；`created_at`/`updated_at` NOT NULL。
- 约束：`UNIQUE(module, version)`（`sqlite_autoindex`/唯一索引）。
- 说明：由 Go 代码 `Catalog()` 幂等投影；无后台写接口，`parametersConsumed` 不落库而是由代码目录派生。

#### `rule_versions`

- 字段：`id` PK；`rule_key` NOT NULL；`name` NOT NULL；`module` NOT NULL，CHECK `calendar|sample`（R1 仅此两模块）；`version` NOT NULL；`algorithm_version` NOT NULL；`scope`/`description` 默认 `''`；`params_json` DEFAULT `'{}'`；`data_refs_json`/`affected_fields_json` DEFAULT `'[]'`；`status` DEFAULT `'draft'`，CHECK `draft|in_review|published|rejected|retired`；`change_note` 默认 `''`；`based_on_id` 可空；`created_by` NOT NULL；`created_by_email` 默认 `''`；`created_at`/`updated_at` NOT NULL；`submitted_by`/`submitted_at` 可空；`reviewed_by`/`reviewed_at` 可空；`published_by`/`published_at` 可空；`retired_by`/`retired_at` 可空；`review_note`/`retire_note` 默认 `''`，各 `*_email` 默认 `''`。
- 约束：`UNIQUE(rule_key, version)`；部分唯一索引 `idx_rule_versions_one_published(rule_key) WHERE status='published'`（每个规则键至多一个线上版本）。
- 索引：`idx_rule_versions_key_status(rule_key, status)`、`idx_rule_versions_module(module, created_at)`、`idx_rule_versions_status(status, created_at)`。
- 说明：`algorithm_version` 与 `based_on_id` 是应用层引用（不设外键），由规则服务校验同一模块/算法版本；发布/退役/回滚都保留历史行。R1 引擎不消费这些参数（见 ADR-0003）。

#### `validation_runs`

- 字段：`id` PK；`category` NOT NULL；`algorithm_version` NOT NULL；`status` NOT NULL，CHECK `passed|failed`；`total`/`passed`/`failed`/`duration_ms` NOT NULL；`results_json` DEFAULT `'[]'`；`run_by` NOT NULL；`run_by_email` 默认 `''`；`created_at` NOT NULL。
- 索引：`idx_validation_runs_category(category, created_at)`。
- 说明：只保存代码内注册的只读黄金样例运行；`category` 当前为 `calendar`、`sample`，其余 6 类为规划占位；不给规划类别伪造运行记录。

### 4.6 迁移账本

#### `schema_migrations`

- 字段：`version` PK；`applied_at` NOT NULL。
- 说明：由 `database.Migrate` 创建并维护，记录已应用的迁移文件版本；与迁移语句在同一事务中写入。

## 5. 数据集字段 schema（`reference_datasets.fields_json`）

字段 schema 由迁移以 JSON 保存、按 `schema_version` 版本化；后台动态表单、导入映射、导出与 API 校验共用同一份 schema。所有 JSON 字段在 CSV/XLSX 中以 JSON 字符串出现，在 JSON 导出中保持原生值；未知字段一律拒绝。

| 数据集 | schema | 字段数 | 必填字段 | 说明 |
| --- | --- | --- | --- | --- |
| `hanzi` | v3 | 18 | `char`、`strokeSystems`、`categories`、`wuxing` | 分体系笔画（modern/kangxi/other，条目含 `radical`/`extraStrokes` 可选及 v3 的 `sourceVersion`/`status`/`updatedAt` 来源元数据）；七类用字；五行五法/多流派；v2 新增 `kangxiRadical`、`normLevel`、`compatibilityRisk` |
| `dictionary` | v1 | 6 | `headword`、`definition` | 读音、版本、来源与备注 |
| `classics` | v2 | 10 | `title`、`content` | 作者/出处/释义/关联字词/标签；v2 新增条目级 `licenseNote` |
| `astronomy` | v1 | 7 | `name`、`definition` | 行星/星座/宫位/相位/黄道/节点/历表分类；`parameters` 为 JSON 对象；来源与版本 |
| `astrology` | v1 | 7 | `name`、`definition` | 占星定义/盘式/配置；`parameters` 为 JSON 对象；来源与版本 |
| `calendar` | v1 | 7 | `name`、`definition` | 历法/干支/节气定义与参数；来源与版本 |
| `knowledge` | v3 | 7 | `title`、`content` | 分类、来源、标签、备注、`relatedEntries` 声明式关联；未建独立关系表/反向索引（见第 9 节） |

`hanzi` 的专项校验见 `internal/modules/datacenter/validation.go`：`key` 必须等于单个汉字 `char`；`strokeSystems` 至少一条、`system+source` 不重复；`categories` 只能取七类且不重复；`wuxing` 的 `method` 接受中文别名并归一为英文、`school` 必填、`method+school+source` 不重复、`status` 只能为 `pending|verified|disputed`。`classics` 的 `collection`、`astronomy`/`astrology` 的 `category`、`calendar` 的 `category`、`knowledge` 的 `category` 为受控 select 值。

`strokeSystems` 条目在 `system/strokes/source` 之外可带 `radical`（≤20）、`extraStrokes`（0..100）、`sourceVersion`（≤80）、`status`（`pending|verified|disputed`）、`updatedAt`（RFC3339，保存时归一为 UTC）与 `note`（≤500）。`sourceVersion/status/updatedAt` 用于区分同一汉字的多套字典/规范来源及其校验状态，避免用记录级审核状态替代来源版本信息；它们是可选字段，旧快照保持兼容，没有授权来源时不得推定。

`knowledge.relatedEntries` 只接受对象数组；每项必须有 `dataset`（七个已预置数据集 key 之一）与 `key`（按目标数据集键规则校验，如 `hanzi` 目标必须是单个汉字），可选 `relation`（≤64 字符）与 `note`（≤500 字符）；未知字段、重复的 `dataset+key+relation` 与指向当前知识条目自身的关联会被拒绝。该字段只声明关联，不建立外键/反向索引；目标记录可能在后续批次才导入或被停用，R2 查询与审核必须按当前数据解析并呈现不可用目标，不能把声明当作目标存在的证明。

记录级授权：`reference_records.source_id` 必须指向 `data_sources`；只有来源为 `authorized` 且带许可名称与许可链接/书面依据，记录才允许审核通过。R1 七数据集均为空，**没有真实汉字、典籍、天文/占星或历法数据**。

## 6. 关系、删除与保留语义

- **身份/档案**：`users` 1:N `profiles`（所有者，级联删除）；`profiles` 1:N `birth_infos`（级联删除）；`profiles` 1:N `profile_shares`（级联删除），分享接收者与授权人引用 `users`（接收者级联、授权人限制删除）。
- **审计独立性**：`audit_logs.actor_user_id` 不设外键，资源删除后审计事实仍保留；删除档案写审计但不写明文资料。
- **资料中心**：`data_sources` 1:N `reference_records` / `reference_record_versions`（`RESTRICT`，被引用来源不能删除）；`reference_records` 1:N `reference_record_versions`（`RESTRICT`，保留历史）；`reference_import_batches` 1:N `reference_import_rows`（`CASCADE`，批次删除时行明细随之删除，但应用不提供物理删除批次）；版本 `batch_id` 在批次删除时 `SET NULL`。
- **规则**：`rule_versions` 与 `algorithm_versions` 为应用层关联（无外键）；`rule_versions.based_on_id` 指向同表历史版本但不设外键；`validation_runs` 通过 `(category, algorithm_version)` 与规则/算法匹配，由服务校验；所有历史行保留。
- **任务**：`background_tasks` 不设用户外键，任务事实与重试记录保留；`sample_calculations` 的用户为 `RESTRICT`，R0 样例记录在用户删除前必须先处理（当前账号不做物理删除）。
- **硬删除边界**：R1 档案删除是硬删除并级联出生版本、分享；不覆盖备份、离线设备或删除传播；备份/保留生命周期按 D-10，同步/墓碑按 ADR-0004 的待签提案。R2+ 业务表尚未建立。

## 7. 桌面本地 SQLite schema v2

桌面端不使用根库表；本地数据库位于用户配置目录（`MINGLI_DESKTOP_DB` 可覆盖），由 [schema.go](../apps/desktop/schema.go) 的幂等 DDL 在单个事务中从 v1 升级到 v2；`local_meta.schema_version='2'` 且 `PRAGMA user_version=2`。`local_diagnostics` 为 R0 保留表，迁移不删除其数据。

### 7.1 桌面表清单（自动化校验）

<!-- schema-desktop-tables:start -->
- `local_birth_versions`
- `local_calendar_records`
- `local_data_package_records`
- `local_data_packages`
- `local_diagnostics`
- `local_meta`
- `local_profiles`
- `local_verification_runs`
<!-- schema-desktop-tables:end -->

### 7.2 逐表说明

#### `local_meta`

- `key` PK；`value` NOT NULL。保存 `schema_version`（当前为 `2`），也是迁移版本判定依据。

#### `local_diagnostics`

- `id` PK；`note` NOT NULL；`created_at` NOT NULL；索引 `idx_local_diagnostics_created_at(created_at DESC, id DESC)`。R0 诊断数据在 v1→v2 迁移中保留。

#### `local_profiles`

- `id` PK；`payload_encrypted` NOT NULL（展示名、关系、性别、备注等）；`current_version` NOT NULL DEFAULT 1；`created_at`/`updated_at` NOT NULL；索引 `idx_local_profiles_updated_at(updated_at DESC, id DESC)`。无所有者列（本地单用户离线工作台，无账号）。

#### `local_birth_versions`

- `id` PK；`profile_id` NOT NULL；`version_no` NOT NULL；`payload_encrypted` NOT NULL；`created_at` NOT NULL。
- 约束：`UNIQUE(profile_id, version_no)`；外键 `profile_id` → `local_profiles.id ON DELETE CASCADE`；索引 `idx_local_birth_versions_profile(profile_id, version_no DESC)`。
- 触发器：`trg_local_birth_versions_immutable` 在 `BEFORE UPDATE` 时 `RAISE(ABORT)`，阻止改写历史版本。

#### `local_calendar_records`

- `id` PK；`profile_id` 可空（允许不关联档案）；`input_encrypted`/`result_encrypted` NOT NULL；`algorithm_version`、`rule_version`、`calendar_library`、`timezone_data`、`solar_term_zone`、`data_version` NOT NULL；`created_at` NOT NULL。
- 外键：`profile_id` → `local_profiles.id ON DELETE CASCADE`；索引 `idx_local_calendar_records_created_at(created_at DESC, id DESC)`、`idx_local_calendar_records_profile(profile_id, created_at DESC, id DESC)`。
- 触发器：`trg_local_calendar_records_immutable` 阻止 `UPDATE`；记录只增不改，读取时校验版本列与密文快照。

#### `local_data_packages`

- `id` PK；`is_active` NOT NULL DEFAULT 0；`schema_version`、`package_version`、`package_created_at`、`source_url`、`downloaded_at`、`expected_sha256`、`original_sha256`、`source_status` NOT NULL；`raw_content` BLOB NOT NULL（原始下载字节）；`source`、`license` 默认 `''`；`golden_examples` DEFAULT `'[]'`；`dataset_count`/`record_count` NOT NULL。
- 索引：部分唯一索引 `idx_local_data_packages_active(is_active) WHERE is_active = 1`（至多一个当前生效包）；`idx_local_data_packages_downloaded_at(downloaded_at DESC, id DESC)`。旧包保留为历史审计，不物理删除。

#### `local_data_package_records`

- `package_id` NOT NULL、`dataset_key` NOT NULL、`record_key` NOT NULL 复合 PK；`payload` NOT NULL（JSON 文本）。
- 外键：`package_id` → `local_data_packages.id ON DELETE CASCADE`；索引 `idx_local_data_package_records_key(package_id, dataset_key, record_key)`。

#### `local_verification_runs`

- `id` PK；`run_at` NOT NULL；`passed`、`total`、`passed_count`、`failed_count` NOT NULL；`app_version`、`schema_version`、`algorithm_version`、`rule_version`、`items_json` NOT NULL；索引 `idx_local_verification_runs_run_at(run_at DESC, id DESC)`。只保存技术验证证据，不含个人数据。

### 7.3 桌面迁移与密钥边界

- 支持：全新库创建 v2；`schema_version='1'` 的 R0 库在同一事务中建 v2 表并保留诊断；`schema_version='2'` 幂等校验；高于当前版本、未知或非数字版本拒绝打开且不改写。
- 加密：`local_profiles.payload_encrypted`、`local_birth_versions.payload_encrypted`、`local_calendar_records.input_encrypted/result_encrypted` 使用 AES-256-GCM + 随机 nonce，AAD 绑定记录 ID；密钥优先环境变量 `MINGLI_DESKTOP_ENCRYPTION_KEY`，否则数据库同目录 `desktop.key`（0600，不入库/不写日志）。
- 无账号、无同步、无跨设备墓碑；数据包与本库相互独立，R1 的历法计算不消费已安装数据包（`data_version` 如实记录内置基线）。同步语义按 ADR-0004 待签提案，D-10 决定备份/保留。

## 8. 逻辑实体覆盖（PRD 表 20 / DATA-09）

PRD 规划九类逻辑实体；R1 采用“统一身份 + 通用资料中心 + 专用档案/规则表”的实现，不机械照搬表名。下表明确当前映射与尚未建立的实体：

| 领域 | PRD 规划实体（规划名） | R1 当前实现 | 状态与后续 |
| --- | --- | --- | --- |
| 用户与档案 | `users`、`profiles`、`birth_infos`、`profile_permissions` | `users`、`profiles`、`birth_infos`、`profile_shares`；角色/权限见 `roles`、`permissions`、`role_permissions`、`user_roles`、`sessions` | R1 实现；`profile_permissions` 由 `profile_shares` 承担；账号删除/备份边界按 D-10 |
| 计算记录 | `calculation_records`、`calculation_snapshots`、`algorithm_versions`、`rule_versions` | `sample_calculations`（工程样例）；`birth_infos` 内加密历法快照与版本列；`algorithm_versions`、`rule_versions`；`validation_runs` | R1 框架；R2+ 业务计算结果表未建；R1 引擎不消费规则参数 |
| 起名 | `naming_schools`、`naming_school_rules`、`naming_rule_versions`、`naming_tasks`、`naming_candidates`、`naming_evaluations` | 无专用表 | R2/R4，未建表；规则框架可承载未来规则版本，但需先签 D-01..D-04 与数据授权 |
| 汉字资料 | `characters`、`character_strokes`、`character_readings`、`character_meanings`、`character_elements`、`character_frequency`、`character_names`、`character_variants`、`character_sources` | 通用 `reference_datasets`/`reference_records`/`reference_record_versions`；`hanzi` schema v3 | 管线已建；无真实数据；专用关系表未拆，当前以 JSON 字段分体系/多来源保存（含来源版本、校验状态与更新时间） |
| 典籍知识 | `naming_classics`、`naming_classic_quotes`、`knowledge_categories`、`knowledge_entries`、`knowledge_versions` | 通用资料表承载 `classics`、`knowledge` 数据集；版本由 `reference_record_versions` 承担 | 管线与审核可用；无真实数据；`knowledge` 的跨条目强关联未建关系表（见第 9 节） |
| AI | `ai_providers`、`ai_models`、`ai_model_routes`、`ai_prompt_templates`、`ai_prompt_versions`、`ai_prompt_variables`、`ai_prompt_tests`、`ai_analysis_tasks` | 无 | R3，未建表；R1 不调用 AI |
| 业务 | `fortune_records`、`compatibility_tasks`、`report_records`、`calendar_records`（云端业务） | 工程 `sample_calculations`；桌面另见 `local_calendar_records`（第 7 节，独立 SQLite） | R2+/R4，未建云端业务表；R1 的历法快照属于出生版本，不是正式命理业务记录 |
| 后台 | `admin_users`、`admin_roles`、`admin_permissions`、`admin_user_roles`、`admin_operation_logs` | 统一 `users`（含 `scope` 角色）、`roles`、`permissions`、`role_permissions`、`user_roles`、`sessions`、`audit_logs`；后台任务 `background_tasks` | 统一身份模型；管理端/用户端会话以 `sessions.kind` 隔离；不另建 `admin_*` 表 |
| 数据运维 | `data_import_tasks`、`data_validation_logs`、`system_configs`、`background_tasks` | `background_tasks`、`reference_import_batches`、`reference_import_rows`、`validation_runs`、`audit_logs` | 导入/验证/审计已具备；独立 `system_configs` 与数据校验日志表未建（R1 无配置中心，验证运行记录不等同逐条数据校验日志） |

## 9. 未实现与待决策边界

- R2+ 业务表（八字/紫微/占星/姓名/合盘/黄历/报告、AI 供应商与提示词、同步/墓碑/备份）均**未建表**；需要领域规则、数据授权与 G1 决策后再迁移，不能用空表或占位数据冒充。
- `knowledge` 已通过 schema v3 `relatedEntries` 支持**声明式**关联并做结构校验；没有独立的关系表、反向索引或数据库级目标外键，目标存在性/可见性由 R2 查询与审核按当前数据判定。若 R2 需要强约束或反向检索，应另行设计关系表/迁移与回填策略。
- 资料中心使用通用 `reference_*` 表 + 数据集字段 schema，而非 PRD 中的逐领域专用表；这满足当前版本化、审核、回滚与检索要求，但未来高频查询/强约束场景需评估专用索引或拆表。
- R1 不做账号删除、受管备份/恢复、删除传播、密钥轮换、软删除/墓碑；这些均依赖 D-10/OPEN-11 及 R5 设计。当前硬删除语义见第 6 节。
- `sample_calculations`、`audit_logs`、`background_tasks` 等保留历史的事实表不做物理清理；其保留期限与法域要求待 D-10 决策。
- 根库迁移账本 `schema_migrations` 为技术表，不属于业务逻辑实体；桌面 `local_meta` 是本地 schema 账本。

## 10. 自动化一致性校验

本文表清单不是纯展示：新增测试读取迁移/桌面 schema 并解析 `<!-- schema-app-tables:start/end -->` 与 `<!-- schema-desktop-tables:start/end -->` 之间的列表，要求与真实数据库表集合**完全一致**（缺失、未记录、重复均失败）：

- 根库：`internal/infrastructure/database/schema_doc_test.go` 的 `TestSchemaInventoryMatchesDatabaseDesign` 在临时 SQLite 上执行全部迁移后比对根库表集合。
- 桌面：`apps/desktop/schema_doc_test.go` 的 `TestDesktopSchemaInventoryMatchesDatabaseDesign` 用 `OpenStore` 打开临时本地库后比对 `local_%` 表集合。
- 升级路径：`internal/infrastructure/database/schema_upgrade_test.go` 的 `TestSchemaUpgradePreservesLegacyReferenceRows` 从 0006 起点写入旧记录与来源，再执行生产 `Migrate` 升到 0008，验证旧数据不变、schema v3 与 `fields_json` 帮助字段正确。
- 迁移与文档同步修改时，需同时更新本节与对应表清单，并运行：

```bash
go test ./internal/infrastructure/database -count=1
cd apps/desktop && go test -count=1 ./...
```

表级字段/约束变更仍需同步更新第 4/7 节和迁移测试；一致性校验保护的是“表清单不漂移”，不替代字段级评审。
