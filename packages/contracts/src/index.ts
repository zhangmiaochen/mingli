/**
 * Shared HTTP contracts for the R0 platform foundation.
 * Business contracts for R1+ are added alongside their versioned APIs.
 */

export type RoleScope = "admin" | "user";

export interface Role {
  code: string;
  name: string;
  scope: RoleScope;
  description: string;
}

export interface User {
  id: string;
  email: string;
  displayName: string;
  status: "active" | "disabled";
  createdAt: string;
  roles: Role[];
}

export interface SessionUser extends User {
  permissions: string[];
}

export interface AuthSession {
  user: SessionUser;
  csrfToken: string;
}

export interface ApiErrorPayload {
  code: string;
  message: string;
  requestId: string;
  details?: unknown;
}

export interface ApiErrorEnvelope {
  error: ApiErrorPayload;
}

export interface ApiMessage {
  status: "ok";
}

export interface AuthSessionUserPayload {
  user: SessionUser;
  csrfToken: string;
}

export interface AdminRuntimeInfo {
  appVersion: string;
  commit: string;
  algorithmVersion: string;
  ruleVersion: string;
  database: string;
  environment: string;
}

export interface AdminCounts {
  users: number;
  admins: number;
  activeSessions: number;
  tasksQueued: number;
  tasksRunning: number;
  tasksSucceeded: number;
  tasksFailed: number;
  sampleCalculations: number;
  auditLogs: number;
}

export interface AuditLog {
  id: string;
  actorUserId: string | null;
  actorEmail: string;
  action: string;
  resourceType: string;
  resourceId: string;
  result: string;
  requestId: string;
  details: Record<string, unknown>;
  createdAt: string;
}

export interface AdminOverview {
  counts: AdminCounts;
  runtime: AdminRuntimeInfo;
  recentAudit: AuditLog[];
  generatedAt: string;
}

export interface SampleCalculationInput {
  value: number;
  note?: string;
}

export interface SampleCalculationOutput {
  result: number;
  formula: string;
  algorithmVersion: string;
  ruleVersion: string;
  inputDigest: string;
}

export interface SampleCalculation {
  id: string;
  userId: string;
  input: { value: number; note: string };
  output: SampleCalculationOutput;
  algorithmVersion: string;
  ruleVersion: string;
  createdAt: string;
}

export type TaskStatus = "queued" | "running" | "succeeded" | "failed" | "canceled";

export interface BackgroundTask {
  id: string;
  type: string;
  status: TaskStatus;
  payload: Record<string, unknown>;
  result: Record<string, unknown> | null;
  ownerUserId: string | null;
  attempts: number;
  maxAttempts: number;
  lastError: string;
  createdAt: string;
  updatedAt: string;
  completedAt: string | null;
}

export interface TaskEnqueueInput {
  type: "system.echo";
  payload: { message: string };
}

export interface Paginated<T> {
  items: T[];
  total: number;
}

export interface CreateUserInput {
  email: string;
  password: string;
  displayName: string;
  roleCodes: string[];
}

export interface UpdateUserRolesInput {
  roleCodes: string[];
}

export interface LoginInput {
  email: string;
  password: string;
}

export type CalendarType = "gregorian" | "lunar";
export type TimeAccuracy = "exact" | "approximate" | "shichen" | "range" | "unknown";
export type ProfileRelationship = "self" | "partner" | "child" | "parent" | "sibling" | "friend" | "other";
export type ProfileGender = "unspecified" | "female" | "male" | "other";
export type ProfileAccess = "owner" | "edit" | "view";
export type ShareAccess = "view" | "edit";

export interface CalendarInput {
  calendarType: CalendarType;
  year: number;
  month: number;
  day: number;
  isLeapMonth: boolean;
  timeAccuracy: TimeAccuracy;
  time: string;
  rangeStart: string;
  rangeEnd: string;
  shichen: string;
  timezone: string;
}

export interface CalendarDate {
  year: number;
  month: number;
  day: number;
}

export interface LunarDate extends CalendarDate {
  isLeapMonth: boolean;
}

export interface CalendarGanZhi {
  year: string;
  month: string;
  day: string;
  time?: string;
  basis: string;
}

export interface CalendarInstant {
  localDateTime: string;
  utc: string;
  timezone: string;
  offsetSeconds: number;
  abbreviation: string;
  dst: boolean;
  julianDay: number;
}

export interface CalendarSolarTermOnDate {
  name: string;
  instantUtc: string;
  localDateTime: string;
  referenceTime: string;
  referenceZone: string;
}

export interface CalendarProvenance {
  algorithmVersion: string;
  ruleVersion: string;
  calendarLibrary: string;
  timezoneData: string;
  solarTermZone: string;
}

export interface SolarTerm {
  name: string;
  instantUtc: string;
  referenceTime: string;
  referenceZone: string;
}

export interface CalendarConversion {
  input: CalendarInput;
  solarDate: CalendarDate;
  lunarDate: LunarDate;
  ganZhi: CalendarGanZhi;
  instant?: CalendarInstant;
  solarTermOnDate?: CalendarSolarTermOnDate;
  warnings: string[];
  provenance: CalendarProvenance;
}

export interface BirthInfoPayload {
  calendar: CalendarInput;
  country: string;
  province: string;
  city: string;
  placeName: string;
  latitude: number | null;
  longitude: number | null;
  coordinateSource: string;
  timezoneConfirmed: boolean;
}

export interface BirthInfo {
  id: string;
  profileId: string;
  version: number;
  schemaVersion: string;
  payload: BirthInfoPayload;
  /** Immutable calendar result snapshot stored with this birth version. */
  calendar?: CalendarConversion;
  calendarAlgorithmVersion?: string;
  calendarRuleKey?: string;
  calendarRuleVersion?: string;
  calendarDataVersion?: string;
  createdBy: string;
  createdAt: string;
}

export interface Profile {
  id: string;
  ownerUserId: string;
  displayName: string;
  relationship: ProfileRelationship;
  gender: ProfileGender;
  notes: string;
  currentVersion: number;
  access: ProfileAccess;
  createdAt: string;
  updatedAt: string;
  currentBirth: BirthInfo;
}

export interface ProfileDetail extends Profile {
  calendar?: CalendarConversion;
  calendarError?: string;
}

export interface CreateProfileInput {
  displayName: string;
  relationship: ProfileRelationship;
  gender: ProfileGender;
  notes: string;
  birth: BirthInfoPayload;
}

export interface ProfilePatch {
  displayName?: string;
  relationship?: ProfileRelationship;
  gender?: ProfileGender;
  notes?: string;
}

export interface ProfileShare {
  granteeUserId: string;
  email: string;
  displayName: string;
  access: ShareAccess;
  createdAt: string;
}

export interface CreateProfileShareInput {
  email: string;
  access: ShareAccess;
}

/* ---------------------------------------------------------------------------
 * R1 基础资料中心（reference data）
 * ------------------------------------------------------------------------- */

export type DataSourceKind =
  | "dictionary"
  | "classic"
  | "calendar"
  | "astronomy"
  | "astrology"
  | "library"
  | "knowledge"
  | "other";

export type DataAuthorizationStatus = "pending" | "authorized" | "restricted";

export type DataFieldType = "text" | "textarea" | "number" | "select" | "json";

export type DataReviewStatus = "draft" | "in_review" | "approved" | "rejected";

/** 资料来源/授权登记。来源不物理删除，被引用时不可删除。 */
export interface DataSource {
  id: string;
  code: string;
  name: string;
  kind: DataSourceKind | string;
  publisher: string;
  licenseName: string;
  licenseUrl: string;
  authorizationStatus: DataAuthorizationStatus | string;
  sourceVersion: string;
  notes: string;
  createdBy?: string;
  createdByEmail?: string;
  updatedBy?: string;
  updatedByEmail?: string;
  createdAt?: string;
  updatedAt?: string;
  recordCount?: number;
}

export interface DataSourceInput {
  code: string;
  name: string;
  kind: DataSourceKind | string;
  publisher: string;
  licenseName: string;
  licenseUrl: string;
  authorizationStatus: DataAuthorizationStatus | string;
  sourceVersion: string;
  notes?: string;
}

export interface DatasetFieldOption {
  value: string;
  label: string;
}

export interface DatasetFieldSchema {
  key: string;
  label: string;
  type: DataFieldType | string;
  required: boolean;
  help?: string;
  /** 后端定稿为 `[{ value, label }]`。 */
  options?: DatasetFieldOption[];
}

/** 数据集及其字段 schema（由后端迁移预置，前端动态读取，不写死数据集列表）。 */
export interface DatasetSchema {
  key: string;
  name: string;
  description?: string;
  schemaVersion?: string;
  fields: DatasetFieldSchema[];
  recordCount?: number;
  activeRecordCount?: number;
  createdAt?: string;
  updatedAt?: string;
}

/** 一个在 dataRefs 中引用当前数据集的规则版本（含未发布/已退役历史）。 */
export interface DatasetImpactRule {
  id: string;
  ruleKey: string;
  name: string;
  module: string;
  version: string;
  status: string;
  affectedFields: string[];
  dataRefs: string[];
}

/** 基础资料变更对历史结果的影响。R1 引擎不消费资料，supported 为 false。 */
export interface DatasetImpactHistory {
  supported: boolean;
  note: string;
}

/** ADM-11 只读数据集影响分析。不得据此自动重算历史结果。 */
export interface DatasetImpact {
  dataset: DatasetSchema;
  rules: DatasetImpactRule[];
  modules: string[];
  affectedFields: string[];
  publishedRules: number;
  autoRecompute: boolean;
  history: DatasetImpactHistory;
  note: string;
}

export interface DataRecord {
  id: string;
  /** 后端字段为 `datasetId`；`dataset` 是保留给页面的别名（由 API 归一化层同步填充）。 */
  datasetId: string;
  dataset: string;
  key: string;
  sourceId: string;
  version: number;
  reviewStatus: DataReviewStatus | string;
  active: boolean;
  payload: Record<string, unknown>;
  createdBy?: string;
  createdByEmail?: string;
  updatedBy?: string;
  updatedByEmail?: string;
  createdAt?: string;
  updatedAt?: string;
}

/** 不可变版本历史项；`action` 记录 created/updated/submitted/reviewed/retired/reactivated/imported/rolled_back。 */
export interface DataRecordVersion {
  id?: string;
  recordId?: string;
  version: number;
  action?: string;
  payload: Record<string, unknown>;
  key?: string;
  sourceId?: string;
  reviewStatus?: DataReviewStatus | string;
  active?: boolean;
  createdBy?: string;
  createdByEmail?: string;
  contentAuthorId?: string;
  contentAuthorEmail?: string;
  reviewedBy?: string;
  reviewedByEmail?: string;
  reviewComment?: string;
  reviewedAt?: string;
  batchId?: string;
  createdAt?: string;
}

export interface DataRecordInput {
  datasetId: string;
  key: string;
  sourceId: string;
  payload: Record<string, unknown>;
}

export interface DataRecordPatch {
  key?: string;
  sourceId?: string;
  payload?: Record<string, unknown>;
}

/** 审核动作：`action` + 可选 `comment`（后端字段名）。 */
export interface DataRecordReviewInput {
  action: "approve" | "reject";
  comment?: string;
}

/** 导入预览中的单条行级错误。 */
export interface ImportPreviewError {
  row: number;
  /** 该行数据的记录键（后端在可用时返回，用于错误报告定位）。 */
  key?: string;
  column?: string;
  field?: string;
  code?: string;
  message: string;
}

/** 导入预览的首屏有效行预检（前 20 条）。 */
export interface ImportPreviewRow {
  row: number;
  key: string;
  sourceId?: string;
  payload?: Record<string, unknown>;
  action?: string;
  recordId?: string;
  currentVersion?: number;
}

export interface ImportImpact {
  create: number;
  update: number;
  validRows?: number;
  errorRows?: number;
  skippedRows?: number;
}

export interface ImportPreview {
  datasetId: string;
  format?: string;
  fileName?: string;
  columns: string[];
  mapping: Record<string, string>;
  totalRows: number;
  validRows: number;
  errorRows: number;
  errors: ImportPreviewError[];
  rows: ImportPreviewRow[];
  rowsTruncated?: boolean;
  impact: ImportImpact;
  previewDigest: string;
  skipInvalidRows?: boolean;
  sourceId?: string;
  canApply?: boolean;
  /** ADM-11：确认导入前展示的基础资料影响分析（只读，不触发重算）。 */
  dataImpact?: DatasetImpact;
}

export type ImportBatchStatus = "applied" | "rolled_back" | string;

export interface ImportBatchRow {
  id?: string;
  row: number;
  status?: string;
  recordId?: string;
  key?: string;
  action?: string;
  beforeVersion?: number;
  afterVersion?: number;
  errors?: ImportPreviewError[];
  rollbackStatus?: string;
  rollbackReason?: string;
  rollbackVersion?: number;
  rollbackObservedVersion?: number;
}

export interface ImportRollbackEntry {
  recordId: string;
  key: string;
  version?: number;
}

export interface ImportRollbackSkip extends ImportRollbackEntry {
  reason?: string;
  expectedVersion?: number;
  currentVersion?: number;
}

export interface ImportBatchRollback {
  restored: ImportRollbackEntry[];
  retired: ImportRollbackEntry[];
  skipped: ImportRollbackSkip[];
}

export interface ImportBatch {
  id: string;
  datasetId: string;
  format?: string;
  fileName?: string;
  fileSize?: number;
  fileSha256?: string;
  previewDigest?: string;
  sourceId?: string;
  mapping?: Record<string, string>;
  skipInvalidRows?: boolean;
  status: ImportBatchStatus;
  totalRows?: number;
  validRows?: number;
  errorRows?: number;
  appliedRows?: number;
  skippedRows?: number;
  createdBy?: string;
  createdByEmail?: string;
  createdAt?: string;
  rolledBackBy?: string;
  rolledBackByEmail?: string;
  rolledBackAt?: string;
  rows?: ImportBatchRow[];
  rollback?: ImportBatchRollback;
}

/* ---------------------------------------------------------------------------
 * R1 规则版本与算法验证中心
 * ------------------------------------------------------------------------- */

export type RuleStatus = "draft" | "in_review" | "published" | "rejected" | "retired";

/** 代码所有的算法版本，只读。 */
export interface AlgorithmVersion {
  code: string;
  name: string;
  module: string;
  version: string;
  description?: string;
  sourceRef?: string;
  dependency?: string;
  ruleKey?: string;
  status?: string;
  createdBy?: string;
  createdAt?: string;
  /** Whether the compiled engine reads published rule params for this module. */
  parametersConsumed?: boolean;
}

export interface RuleVersion {
  id: string;
  ruleKey: string;
  name: string;
  module: string;
  version: string;
  algorithmVersion: string;
  scope: string;
  description: string;
  params: Record<string, unknown>;
  dataRefs: string[];
  affectedFields: string[];
  status: RuleStatus | string;
  changeNote: string;
  basedOnId?: string | null;
  createdBy?: string;
  createdByEmail?: string;
  createdAt?: string;
  updatedAt?: string;
  submittedBy?: string;
  submittedByEmail?: string;
  submittedAt?: string;
  reviewedBy?: string;
  reviewedByEmail?: string;
  reviewedAt?: string;
  reviewNote?: string;
  publishedBy?: string;
  publishedByEmail?: string;
  publishedAt?: string;
  retiredBy?: string;
  retiredByEmail?: string;
  retiredAt?: string;
  retireNote?: string;
}

export interface RuleVersionInput {
  ruleKey: string;
  name: string;
  module: string;
  version: string;
  algorithmVersion: string;
  scope: string;
  description: string;
  params: Record<string, unknown>;
  dataRefs: string[];
  affectedFields: string[];
  changeNote: string;
}

export interface RuleReviewInput {
  decision: "approve" | "reject";
  note: string;
}

/** 历史引用统计。sample 按 sample_calculations 计数；calendar 按已固化快照的出生版本计数，旧行只计入总数。 */
export interface RuleImpactHistory {
  versionTracked: boolean;
  recordCount: number;
  versionReferences: number | null;
  ruleKeyReferences: number | null;
  note?: string;
}

/** 影响分析：历史结果只读，不自动重算。 */
export interface RuleImpact {
  ruleId?: string;
  ruleKey: string;
  version: string;
  module: string;
  status?: string;
  affectedFields: string[];
  dataRefs: string[];
  autoRecompute: boolean;
  note?: string;
  currentPublished?: Partial<RuleVersion> | null;
  /** `history` 为后端定稿字段；`references` 保留为兼容旧响应的容错别名。 */
  history?: RuleImpactHistory;
  references?: Record<string, unknown>;
  affectedProfileFields?: string[];
}

export interface ValidationCaseResult {
  caseId?: string;
  name: string;
  passed: boolean;
  expected?: unknown;
  actual?: unknown;
  differences?: string[];
  message?: string;
  status?: string;
}

export interface ValidationRun {
  id: string;
  category: string;
  algorithmVersion: string;
  status: "passed" | "failed" | string;
  total: number;
  passed: number;
  failed: number;
  durationMs: number;
  results: ValidationCaseResult[];
  runBy?: string;
  runByEmail?: string;
  createdAt?: string;
}

export interface ValidationCategory {
  category: string;
  name?: string;
  description?: string;
  status?: "available" | "planned" | string;
  available: boolean;
  planned?: boolean;
  algorithmVersion?: string;
  reason?: string;
  /** 最新运行摘要（列表接口不返回逐用例 results）。 */
  latestRun?: ValidationRun | null;
}

export interface ValidationRunInput {
  category: string;
  algorithmVersion: string;
}

export const adminPermissions = {
  dashboardRead: "admin.dashboard.read",
  usersRead: "admin.users.read",
  usersManage: "admin.users.manage",
  tasksRead: "admin.tasks.read",
  systemManage: "admin.system.manage",
  auditRead: "admin.audit.read",
  dataRead: "admin.data.read",
  dataManage: "admin.data.manage",
  rulesRead: "admin.rules.read",
  rulesManage: "admin.rules.manage",
  promptsRead: "admin.prompts.read",
  promptsManage: "admin.prompts.manage",
  modelsManage: "admin.models.manage"
} as const;
