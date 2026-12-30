/**
 * Pure helpers for the reference-data console: labels, status tones, dynamic
 * record-form validation and import-file checks. Kept free of Vue so they can
 * be unit-tested without mounting a page.
 */

import type {
  DataFieldType,
  DataRecord,
  DatasetFieldSchema,
  DataSource,
  DataSourceInput,
} from '@mingli/contracts'

import type { Tone } from './ui'

export const MAX_IMPORT_BYTES = 5 * 1024 * 1024
export const IMPORT_FORMATS = ['csv', 'json', 'xlsx'] as const
export type ImportFormat = (typeof IMPORT_FORMATS)[number]

export const DATASET_SOURCE_KINDS = [
  'dictionary',
  'classic',
  'calendar',
  'astronomy',
  'astrology',
  'library',
  'knowledge',
  'other',
] as const

export const AUTHORIZATION_STATUSES = ['pending', 'authorized', 'restricted'] as const

// ------------------------------------------------------------------- labels

export interface StatusMeta {
  label: string
  tone: Tone
  description: string
}

export function reviewStatusMeta(status: string): StatusMeta {
  switch (status) {
    case 'draft':
      return { label: '草稿', tone: 'neutral', description: '尚未提交审核，仅可编辑。' }
    case 'in_review':
      return { label: '待审核', tone: 'warning', description: '等待另一位管理员审核通过或驳回。' }
    case 'approved':
      return { label: '已通过', tone: 'success', description: '审核通过，可启用对外使用。' }
    case 'rejected':
      return { label: '已驳回', tone: 'danger', description: '审核被驳回，可修改后重新提交。' }
    default:
      return { label: status === '' ? '—' : status, tone: 'neutral', description: '' }
  }
}

export function authorizationMeta(status: string): StatusMeta & { approvalHint: string } {
  switch (status) {
    case 'authorized':
      return {
        label: '已授权',
        tone: 'success',
        description: '来源授权已登记，可引用该来源发布资料。',
        approvalHint: '来源已登记授权，可正常审核通过。',
      }
    case 'pending':
      return {
        label: '待确认',
        tone: 'warning',
        description: '授权尚未确认，引用该来源的记录暂不能审核通过。',
        approvalHint: '来源尚未完成授权登记，审核通过前需先将来源授权状态更新为“已授权”。',
      }
    case 'restricted':
      return {
        label: '受限',
        tone: 'danger',
        description: '授权受限，仅可按许可范围使用，引用记录不可审核通过。',
        approvalHint: '来源授权受限，审核通过前需先完成来源授权登记或更换来源。',
      }
    default:
      return {
        label: status === '' ? '未登记' : status,
        tone: 'neutral',
        description: '未知的授权状态，请先核对来源登记。',
        approvalHint: '来源授权状态未知，审核通过前需先完成来源授权登记。',
      }
  }
}

export function sourceKindLabel(kind: string): string {
  switch (kind) {
    case 'dictionary':
      return '字典'
    case 'classic':
      return '典籍'
    case 'calendar':
      return '历法'
    case 'astronomy':
      return '天文'
    case 'astrology':
      return '占星'
    case 'library':
      return '资料库'
    case 'knowledge':
      return '知识库'
    case 'other':
      return '其他'
    default:
      return kind === '' ? '—' : kind
  }
}

export function fieldTypeLabel(type: string): string {
  switch (type) {
    case 'text':
      return '单行文本'
    case 'textarea':
      return '多行文本'
    case 'number':
      return '数字'
    case 'select':
      return '枚举'
    case 'json':
      return 'JSON'
    default:
      return type === '' ? '文本' : type
  }
}

export function importStatusMeta(status: string): StatusMeta {
  switch (status) {
    case 'applied':
      return { label: '已导入', tone: 'success', description: '批次已写入记录。' }
    case 'partially_applied':
      return { label: '部分导入', tone: 'warning', description: '仅导入了有效行，错误行被跳过。' }
    case 'rolled_back':
      return { label: '已回滚', tone: 'neutral', description: '批次已回滚，历史版本仍保留。' }
    case 'failed':
      return { label: '失败', tone: 'danger', description: '批次未写入任何记录。' }
    default:
      return { label: status === '' ? '—' : status, tone: 'neutral', description: '' }
  }
}

export function formatFileSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

// ----------------------------------------------------------------- records

/** Human title for a record: payload title/name/char, falling back to the record key. */
export function recordTitle(record: Pick<DataRecord, 'key' | 'payload'>): string {
  const candidates = ['title', 'name', 'char', 'character', 'term', 'word']
  for (const key of candidates) {
    const value = record.payload[key]
    if (typeof value === 'string' && value.trim() !== '') return value
  }
  return record.key
}

export function recordSubtitle(record: Pick<DataRecord, 'key' | 'payload'>): string {
  const candidates = ['char', 'character', 'term', 'word', 'name']
  for (const key of candidates) {
    const value = record.payload[key]
    if (typeof value === 'string' && value.trim() !== '' && value !== record.key) return value
  }
  return ''
}

function formatError(error: unknown): string {
  return error instanceof Error ? error.message : 'JSON 无法解析'
}

/**
 * Parses the raw text of a JSON-schema field. Returns the parsed value or a
 * user-facing error; an empty optional field removes the key from the payload.
 */
export function parseJsonField(raw: string): { ok: true; value: unknown } | { ok: false; error: string } {
  const text = raw.trim()
  if (text === '') return { ok: true, value: undefined }
  try {
    return { ok: true, value: JSON.parse(text) as unknown }
  } catch (error) {
    return { ok: false, error: `JSON 格式错误：${formatError(error)}` }
  }
}

export interface RecordFormValues {
  key: string
  sourceId: string
  /** Field key → raw text / select value / number text. */
  values: Record<string, string>
}

export interface RecordFormResult {
  payload: Record<string, unknown> | null
  fieldErrors: Record<string, string>
  keyError: string
  sourceError: string
}

/**
 * Builds the normalised `payload` from the dynamic form. Unknown payload keys of
 * an existing version are preserved; schema fields with empty optional input are
 * removed so a cleared field does not linger in the next immutable version.
 */
export function buildRecordPayload(
  fields: DatasetFieldSchema[],
  values: Record<string, string>,
  basePayload: Record<string, unknown> = {},
): { payload: Record<string, unknown> | null; fieldErrors: Record<string, string> } {
  const payload: Record<string, unknown> = { ...basePayload }
  const fieldErrors: Record<string, string> = {}
  for (const field of fields) {
    const raw = values[field.key] ?? ''
    const text = raw.trim()
    const label = field.label === '' ? field.key : field.label
    if (text === '') {
      delete payload[field.key]
      if (field.required) fieldErrors[field.key] = `${label}为必填项`
      continue
    }
    const type = field.type as DataFieldType | string
    if (type === 'json') {
      const parsed = parseJsonField(raw)
      if (!parsed.ok) {
        fieldErrors[field.key] = `${label}：${parsed.error}`
        continue
      }
      payload[field.key] = parsed.value
    } else if (type === 'number') {
      const numeric = Number(text)
      if (!Number.isFinite(numeric)) {
        fieldErrors[field.key] = `${label}必须是数字`
        continue
      }
      payload[field.key] = numeric
    } else if (type === 'select') {
      const options = field.options ?? []
      if (options.length > 0 && !options.some((option) => option.value === text)) {
        fieldErrors[field.key] = `${label}只能从预设选项中选择`
        continue
      }
      payload[field.key] = text
    } else {
      payload[field.key] = text
    }
  }
  return {
    payload: Object.keys(fieldErrors).length > 0 ? null : payload,
    fieldErrors,
  }
}

/** Prefills the dynamic form from an existing payload. */
export function recordFormValues(
  fields: DatasetFieldSchema[],
  payload: Record<string, unknown>,
): Record<string, string> {
  const values: Record<string, string> = {}
  for (const field of fields) {
    const raw = payload[field.key]
    if (raw === undefined || raw === null) {
      values[field.key] = ''
    } else if (field.type === 'json' || typeof raw === 'object') {
      values[field.key] = JSON.stringify(raw, null, 2)
    } else {
      values[field.key] = String(raw)
    }
  }
  return values
}

export function validateRecordIdentity(key: string, sourceId: string): { keyError: string; sourceError: string } {
  const trimmed = key.trim()
  return {
    keyError: trimmed === '' ? '记录键为必填项' : '',
    sourceError: sourceId === '' ? '必须选择一个数据来源' : '',
  }
}

// ----------------------------------------------------------------- sources

export interface SourceFormValues {
  code: string
  name: string
  kind: string
  publisher: string
  licenseName: string
  licenseUrl: string
  authorizationStatus: string
  sourceVersion: string
  notes: string
}

export type SourceFormErrors = Partial<Record<keyof SourceFormValues, string>>

export function emptySourceForm(): SourceFormValues {
  return {
    code: '',
    name: '',
    kind: 'other',
    publisher: '',
    licenseName: '',
    licenseUrl: '',
    authorizationStatus: 'pending',
    sourceVersion: '',
    notes: '',
  }
}

export function sourceFormValues(source: DataSource): SourceFormValues {
  return {
    code: source.code,
    name: source.name,
    kind: source.kind,
    publisher: source.publisher,
    licenseName: source.licenseName,
    licenseUrl: source.licenseUrl,
    authorizationStatus: source.authorizationStatus,
    sourceVersion: source.sourceVersion,
    notes: source.notes,
  }
}

export function validateSourceForm(values: SourceFormValues): SourceFormErrors {
  const errors: SourceFormErrors = {}
  const code = values.code.trim()
  const name = values.name.trim()
  if (code === '') errors.code = '来源编码为必填项'
  else if (code.length > 64 || !/^[A-Za-z0-9][A-Za-z0-9._-]*$/.test(code)) {
    errors.code = '来源编码需以字母或数字开头，仅允许字母、数字、点、下划线和连字符，长度不超过 64'
  }
  if (name === '') errors.name = '来源名称为必填项'
  if (values.kind === '') errors.kind = '必须选择来源类型'
  const licenseUrl = values.licenseUrl.trim()
  if (licenseUrl !== '' && !/^https?:\/\/\S+$/i.test(licenseUrl)) {
    errors.licenseUrl = '许可链接需以 http:// 或 https:// 开头'
  }
  if (values.authorizationStatus === '') errors.authorizationStatus = '必须选择授权状态'
  // Mirror the backend compliance gate so an operator cannot mark a source as
  // authorized without a named licence and a URL or written authorization basis.
  if (values.authorizationStatus === 'authorized') {
    if (values.licenseName.trim() === '') {
      errors.licenseName = '授权状态为“已授权”时必须填写许可名称'
    }
    if (licenseUrl === '' && values.notes.trim() === '') {
      errors.notes = '已授权来源必须填写许可链接，或在备注中写明授权依据'
    }
  }
  return errors
}

export function buildSourceInput(values: SourceFormValues): DataSourceInput {
  return {
    code: values.code.trim(),
    name: values.name.trim(),
    kind: values.kind,
    publisher: values.publisher.trim(),
    licenseName: values.licenseName.trim(),
    licenseUrl: values.licenseUrl.trim(),
    authorizationStatus: values.authorizationStatus,
    sourceVersion: values.sourceVersion.trim(),
    notes: values.notes.trim(),
  }
}

// ----------------------------------------------------------------- imports

/** Detects the import format from the filename; null when unsupported. */
export function detectImportFormat(fileName: string): ImportFormat | null {
  const lower = fileName.trim().toLowerCase()
  if (lower.endsWith('.csv')) return 'csv'
  if (lower.endsWith('.json')) return 'json'
  if (lower.endsWith('.xlsx')) return 'xlsx'
  return null
}

/** File-level checks the browser can make before spending a preview request. */
export function validateImportFile(file: File): string | null {
  const format = detectImportFormat(file.name)
  if (format === null) return '仅支持 .csv、.xlsx、.json 文件，请重新选择。'
  if (file.size === 0) return '文件内容为空，请检查后重新选择。'
  if (file.size > MAX_IMPORT_BYTES) {
    return `文件大小 ${formatFileSize(file.size)} 超过 5 MiB 上限，请拆分后重新上传。`
  }
  return null
}

/** Whether apply is allowed given preview error rows and the skip toggle. */
export function applyBlockedReason(errorRows: number, skipInvalidRows: boolean): string {
  if (errorRows > 0 && !skipInvalidRows) {
    return `预览发现 ${errorRows} 行错误。请先修正文件/映射，或勾选“跳过错误行”后重新预览再导入。`
  }
  return ''
}

/**
 * Default mapping for source columns → target. Matches exact field key, then
 * field label, then the reserved `key` / `sourceId` columns; otherwise ignore.
 */
export function defaultImportMapping(
  columns: string[],
  fields: DatasetFieldSchema[],
): Record<string, string> {
  const mapping: Record<string, string> = {}
  const keys = new Set(fields.map((field) => field.key))
  const labels = new Map(fields.map((field) => [field.label, field.key]))
  for (const column of columns) {
    const trimmed = column.trim()
    if (trimmed === 'key' || trimmed === 'sourceId') mapping[column] = trimmed
    else if (keys.has(trimmed)) mapping[column] = trimmed
    else if (labels.has(trimmed)) mapping[column] = labels.get(trimmed) ?? ''
    else mapping[column] = ''
  }
  return mapping
}

/** Options offered in a mapping row's target select. */
export function importMappingOptions(fields: DatasetFieldSchema[]): { value: string; label: string }[] {
  return [
    { value: '', label: '忽略该列' },
    { value: 'key', label: '记录键 key' },
    { value: 'sourceId', label: '来源 sourceId' },
    ...fields.map((field) => ({
      value: field.key,
      label: `${field.label || field.key}（${field.key}）`,
    })),
  ]
}

/**
 * Whether the mapping dropdown is allowed to map a column to a target. The
 * backend accepts `key`, `sourceId` and schema field keys; everything else is
 * an "ignore" (empty target).
 */
export function isKnownMappingTarget(target: string, fields: DatasetFieldSchema[]): boolean {
  return target === '' || target === 'key' || target === 'sourceId' || fields.some((field) => field.key === target)
}
