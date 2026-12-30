/**
 * Admin reference-data API (R1).
 *
 * The Go handlers own the exact JSON; this module is the single boundary that
 * normalises tolerant shapes (direct object, `{ items }`, optional legacy field
 * names, JSON-encoded payloads) into the shared contracts. Pages only ever see
 * the typed results below.
 */

import type {
  DataRecord,
  DataRecordInput,
  DataRecordPatch,
  DataRecordReviewInput,
  DataRecordVersion,
  DataSource,
  DataSourceInput,
  DatasetFieldOption,
  DatasetFieldSchema,
  DatasetImpact,
  DatasetImpactRule,
  DatasetSchema,
  ImportBatch,
  ImportBatchRollback,
  ImportBatchRow,
  ImportImpact,
  ImportPreview,
  ImportPreviewError,
  ImportPreviewRow,
  ImportRollbackEntry,
  ImportRollbackSkip,
  Paginated,
} from '@mingli/contracts'

import { apiFetch } from './client'

const BASE = '/api/v1/admin/data'

export const RECORD_PAGE_SIZE = 20
export const IMPORT_PAGE_SIZE = 20

export type ImportFormat = 'csv' | 'json' | 'xlsx'

export interface RecordListParams {
  dataset: string
  query?: string
  active?: string
  reviewStatus?: string
  limit: number
  offset: number
}

export interface ImportFileInput {
  file: File
  datasetId: string
  format: ImportFormat
  mapping?: Record<string, string>
  sourceId?: string
  skipInvalidRows?: boolean
}

export interface ImportApplyInput extends ImportFileInput {
  previewDigest: string
  skipInvalidRows: boolean
}

export interface ImportPageParams {
  limit: number
  offset: number
}

// ---------------------------------------------------------------- primitives

type Json = Record<string, unknown>

function asRecord(value: unknown): Json | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? (value as Json) : null
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : []
}

function str(value: unknown, fallback = ''): string {
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  return fallback
}

function num(value: unknown, fallback = 0): number {
  if (typeof value === 'number' && Number.isFinite(value)) return value
  if (typeof value === 'string' && value.trim() !== '' && Number.isFinite(Number(value))) return Number(value)
  return fallback
}

function bool(value: unknown, fallback = false): boolean {
  if (typeof value === 'boolean') return value
  if (value === 'true' || value === 1 || value === '1') return true
  if (value === 'false' || value === 0 || value === '0') return false
  return fallback
}

function nullableStr(value: unknown): string | undefined {
  const text = str(value)
  return text === '' ? undefined : text
}

function nullableNum(value: unknown): number | undefined {
  if (value === undefined || value === null || value === '') return undefined
  return num(value)
}

/** Unwraps an optional `{ data: ... }` envelope used by some proxy layers. */
function unwrap(value: unknown): unknown {
  const record = asRecord(value)
  if (record !== null && 'data' in record && Object.keys(record).length <= 2) return record.data
  return value
}

/** Accepts `[...]`, `{ items: [...] }`, `{ records: [...] }`. */
function listFrom(value: unknown, ...keys: string[]): { items: unknown[]; total: number } {
  const body = unwrap(value)
  if (Array.isArray(body)) return { items: body, total: body.length }
  const record = asRecord(body)
  if (record === null) return { items: [], total: 0 }
  let items: unknown[] | null = null
  for (const key of ['items', ...keys]) {
    if (Array.isArray(record[key])) {
      items = record[key] as unknown[]
      break
    }
  }
  const resolved = items ?? []
  const total = num(record.total ?? record.totalCount ?? record.count, resolved.length)
  return { items: resolved, total }
}

function parseMaybeJson(value: unknown): unknown {
  if (typeof value !== 'string') return value
  const text = value.trim()
  if (text === '') return undefined
  if (text.startsWith('{') || text.startsWith('[') || text.startsWith('"')) {
    try {
      return JSON.parse(text) as unknown
    } catch {
      return value
    }
  }
  return value
}

function stringList(value: unknown): string[] {
  const parsed = parseMaybeJson(value)
  if (Array.isArray(parsed)) return parsed.map((item) => str(item)).filter((item) => item !== '')
  if (typeof parsed === 'string') {
    return parsed
      .split(',')
      .map((item) => item.trim())
      .filter((item) => item !== '')
  }
  return []
}

function recordObject(value: unknown): Record<string, unknown> {
  const parsed = parseMaybeJson(value)
  const record = asRecord(parsed)
  return record ?? {}
}

function stringRecord(value: unknown): Record<string, string> {
  const record = asRecord(parseMaybeJson(value)) ?? {}
  const out: Record<string, string> = {}
  for (const [key, item] of Object.entries(record)) {
    if (typeof item === 'string') out[key] = item
  }
  return out
}

// ----------------------------------------------------------------- sources

function normalizeSource(raw: unknown): DataSource {
  const source = asRecord(raw) ?? {}
  return {
    id: str(source.id),
    code: str(source.code),
    name: str(source.name),
    kind: str(source.kind, 'other'),
    publisher: str(source.publisher),
    licenseName: str(source.licenseName ?? source.license),
    licenseUrl: str(source.licenseUrl),
    authorizationStatus: str(source.authorizationStatus, 'pending'),
    sourceVersion: str(source.sourceVersion),
    notes: str(source.notes),
    createdBy: nullableStr(source.createdBy),
    createdByEmail: nullableStr(source.createdByEmail),
    updatedBy: nullableStr(source.updatedBy),
    updatedByEmail: nullableStr(source.updatedByEmail),
    createdAt: nullableStr(source.createdAt),
    updatedAt: nullableStr(source.updatedAt),
    recordCount: source.recordCount === undefined ? undefined : num(source.recordCount),
  }
}

// ---------------------------------------------------------------- datasets

function normalizeOptions(raw: unknown): DatasetFieldOption[] | undefined {
  const parsed = parseMaybeJson(raw)
  if (!Array.isArray(parsed)) return undefined
  const options: DatasetFieldOption[] = []
  for (const option of parsed) {
    if (typeof option === 'string' || typeof option === 'number') {
      const text = String(option)
      if (text !== '') options.push({ value: text, label: text })
      continue
    }
    const record = asRecord(option)
    if (record === null) continue
    const value = str(record.value ?? record.key ?? record.label)
    if (value === '') continue
    options.push({ value, label: str(record.label ?? record.value ?? record.key, value) })
  }
  return options.length > 0 ? options : undefined
}

function normalizeField(raw: unknown): DatasetFieldSchema {
  const field = asRecord(raw) ?? {}
  return {
    key: str(field.key ?? field.name),
    label: str(field.label ?? field.title ?? field.key ?? field.name),
    type: str(field.type, 'text'),
    required: bool(field.required),
    help: nullableStr(field.help ?? field.description),
    options: normalizeOptions(field.options),
  }
}

function normalizeDataset(raw: unknown): DatasetSchema {
  const dataset = asRecord(raw) ?? {}
  const rawFields = parseMaybeJson(dataset.fields ?? dataset.schema ?? dataset.fieldsSchema)
  const fields = Array.isArray(rawFields) ? rawFields.map(normalizeField) : []
  return {
    key: str(dataset.key ?? dataset.dataset),
    name: str(dataset.name ?? dataset.label, str(dataset.key)),
    description: nullableStr(dataset.description),
    schemaVersion: nullableStr(dataset.schemaVersion),
    fields,
    recordCount: dataset.recordCount === undefined ? undefined : num(dataset.recordCount),
    activeRecordCount:
      dataset.activeRecordCount === undefined ? undefined : num(dataset.activeRecordCount),
    createdAt: nullableStr(dataset.createdAt),
    updatedAt: nullableStr(dataset.updatedAt),
  }
}

function normalizeDatasetImpactRule(raw: unknown): DatasetImpactRule {
  const rule = asRecord(raw) ?? {}
  return {
    id: str(rule.id),
    ruleKey: str(rule.ruleKey),
    name: str(rule.name),
    module: str(rule.module),
    version: str(rule.version),
    status: str(rule.status, 'draft'),
    affectedFields: stringList(rule.affectedFields),
    dataRefs: stringList(rule.dataRefs),
  }
}

function normalizeDatasetImpact(raw: unknown): DatasetImpact {
  const record = asRecord(unwrap(raw)) ?? {}
  const history = asRecord(record.history) ?? {}
  return {
    dataset: normalizeDataset(record.dataset),
    rules: asArray(record.rules).map(normalizeDatasetImpactRule),
    modules: stringList(record.modules),
    affectedFields: stringList(record.affectedFields),
    publishedRules: num(record.publishedRules),
    autoRecompute: bool(record.autoRecompute),
    history: {
      supported: bool(history.supported),
      note: str(history.note),
    },
    note: str(record.note),
  }
}

// ----------------------------------------------------------------- records

function normalizeRecord(raw: unknown): DataRecord {
  const record = asRecord(raw) ?? {}
  const datasetId = str(record.datasetId ?? record.dataset ?? record.datasetKey)
  return {
    id: str(record.id),
    datasetId,
    dataset: datasetId,
    key: str(record.key ?? record.recordKey),
    sourceId: str(record.sourceId ?? record.sourceID),
    version: num(record.version ?? record.currentVersion, 1),
    reviewStatus: str(record.reviewStatus ?? record.review_status ?? 'draft'),
    active: bool(record.active ?? record.isActive, false),
    payload: recordObject(record.payload),
    createdBy: nullableStr(record.createdBy ?? record.created_by),
    createdByEmail: nullableStr(record.createdByEmail ?? record.created_by_email),
    updatedBy: nullableStr(record.updatedBy ?? record.updated_by),
    updatedByEmail: nullableStr(record.updatedByEmail ?? record.updated_by_email),
    createdAt: nullableStr(record.createdAt ?? record.created_at),
    updatedAt: nullableStr(record.updatedAt ?? record.updated_at),
  }
}

function normalizeRecordVersion(raw: unknown): DataRecordVersion {
  const version = asRecord(raw) ?? {}
  return {
    id: nullableStr(version.id),
    recordId: nullableStr(version.recordId),
    version: num(version.version ?? version.versionNumber, 1),
    action: nullableStr(version.action),
    payload: recordObject(version.payload ?? version.snapshot),
    key: nullableStr(version.key ?? version.recordKey),
    sourceId: nullableStr(version.sourceId),
    reviewStatus: nullableStr(version.reviewStatus),
    active: version.active === undefined ? undefined : bool(version.active),
    createdBy: nullableStr(version.createdBy),
    createdByEmail: nullableStr(version.createdByEmail),
    contentAuthorId: nullableStr(version.contentAuthorId),
    contentAuthorEmail: nullableStr(version.contentAuthorEmail),
    reviewedBy: nullableStr(version.reviewedBy),
    reviewedByEmail: nullableStr(version.reviewedByEmail),
    reviewComment: nullableStr(version.reviewComment),
    reviewedAt: nullableStr(version.reviewedAt),
    batchId: nullableStr(version.batchId),
    createdAt: nullableStr(version.createdAt),
  }
}

// ----------------------------------------------------------------- imports

function normalizeError(raw: unknown): ImportPreviewError {
  const error = asRecord(raw) ?? {}
  const message = str(error.message ?? error.error ?? error.code, '导入校验失败')
  return {
    row: num(error.row ?? error.line ?? error.rowNumber, 0),
    key: nullableStr(error.key ?? error.recordKey),
    column: nullableStr(error.column),
    field: nullableStr(error.field),
    code: nullableStr(error.code),
    message,
  }
}

function normalizeImpact(raw: unknown): ImportImpact {
  const impact = asRecord(raw) ?? {}
  return {
    create: num(impact.create ?? impact.createCount ?? impact.creates),
    update: num(impact.update ?? impact.updateCount ?? impact.updates),
    validRows: impact.validRows === undefined ? undefined : num(impact.validRows),
    errorRows: impact.errorRows === undefined ? undefined : num(impact.errorRows),
    skippedRows: impact.skippedRows === undefined ? undefined : num(impact.skippedRows),
  }
}

function normalizePreviewRow(raw: unknown): ImportPreviewRow {
  const row = asRecord(raw) ?? {}
  return {
    row: num(row.row ?? row.line ?? row.rowNumber, 0),
    key: str(row.key ?? row.recordKey),
    sourceId: nullableStr(row.sourceId),
    payload: asRecord(row.payload ?? row.values ?? row.data) ?? undefined,
    action: nullableStr(row.action ?? row.operation),
    recordId: nullableStr(row.recordId),
    currentVersion: nullableNum(row.currentVersion),
  }
}

function normalizePreview(raw: unknown): ImportPreview {
  const body = asRecord(unwrap(raw)) ?? {}
  const errors = asArray(body.errors ?? body.rowErrors).map(normalizeError)
  const rows = asArray(body.rows ?? body.sampleRows ?? body.previewRows).map(normalizePreviewRow)
  const errorRows = body.errorRows === undefined ? errors.length : num(body.errorRows, errors.length)
  const impactRaw = body.impact ?? body.analysis
  return {
    datasetId: str(body.datasetId ?? body.dataset ?? body.datasetKey),
    format: nullableStr(body.format),
    fileName: nullableStr(body.fileName ?? body.filename),
    columns: stringList(body.columns ?? body.sourceColumns),
    mapping: stringRecord(body.mapping),
    totalRows: num(body.totalRows ?? body.total ?? body.rowCount),
    validRows: num(body.validRows ?? body.validCount ?? body.valid),
    errorRows,
    errors,
    rows,
    rowsTruncated: body.rowsTruncated === undefined ? undefined : bool(body.rowsTruncated),
    impact: normalizeImpact(impactRaw ?? { create: 0, update: 0 }),
    previewDigest: str(body.previewDigest ?? body.digest),
    skipInvalidRows: body.skipInvalidRows === undefined ? undefined : bool(body.skipInvalidRows),
    sourceId: nullableStr(body.sourceId),
    canApply: body.canApply === undefined ? undefined : bool(body.canApply),
    dataImpact:
      body.dataImpact === undefined || body.dataImpact === null
        ? undefined
        : normalizeDatasetImpact(body.dataImpact),
  }
}

function normalizeBatchRow(raw: unknown): ImportBatchRow {
  const row = asRecord(raw) ?? {}
  return {
    id: nullableStr(row.id),
    row: num(row.row ?? row.line ?? row.rowNumber),
    status: nullableStr(row.status),
    recordId: nullableStr(row.recordId),
    key: nullableStr(row.key),
    action: nullableStr(row.action),
    beforeVersion: nullableNum(row.beforeVersion),
    afterVersion: nullableNum(row.afterVersion),
    errors: asArray(row.errors).map(normalizeError),
    rollbackStatus: nullableStr(row.rollbackStatus),
    rollbackReason: nullableStr(row.rollbackReason),
    rollbackVersion: nullableNum(row.rollbackVersion),
    rollbackObservedVersion: nullableNum(row.rollbackObservedVersion),
  }
}

function normalizeRollbackEntry(raw: unknown): ImportRollbackEntry {
  const entry = asRecord(raw) ?? {}
  return { recordId: str(entry.recordId), key: str(entry.key), version: nullableNum(entry.version) }
}

function normalizeRollbackSkip(raw: unknown): ImportRollbackSkip {
  const entry = asRecord(raw) ?? {}
  return {
    recordId: str(entry.recordId),
    key: str(entry.key),
    version: nullableNum(entry.version),
    reason: nullableStr(entry.reason),
    expectedVersion: nullableNum(entry.expectedVersion),
    currentVersion: nullableNum(entry.currentVersion),
  }
}

function normalizeRollback(raw: unknown): ImportBatchRollback | undefined {
  const rollback = asRecord(raw)
  if (rollback === null) return undefined
  return {
    restored: asArray(rollback.restored).map(normalizeRollbackEntry),
    retired: asArray(rollback.retired).map(normalizeRollbackEntry),
    skipped: asArray(rollback.skipped).map(normalizeRollbackSkip),
  }
}

function normalizeBatch(raw: unknown): ImportBatch {
  const batch = asRecord(unwrap(raw)) ?? {}
  const rows = asArray(batch.rows ?? batch.items).map(normalizeBatchRow)
  return {
    id: str(batch.id),
    datasetId: str(batch.datasetId ?? batch.dataset ?? batch.datasetKey),
    format: nullableStr(batch.format),
    fileName: nullableStr(batch.fileName ?? batch.filename),
    fileSize: nullableNum(batch.fileSize),
    fileSha256: nullableStr(batch.fileSha256),
    previewDigest: nullableStr(batch.previewDigest),
    sourceId: nullableStr(batch.sourceId ?? batch.defaultSourceId),
    mapping: batch.mapping === undefined ? undefined : stringRecord(batch.mapping),
    skipInvalidRows: batch.skipInvalidRows === undefined ? undefined : bool(batch.skipInvalidRows),
    status: str(batch.status ?? 'applied'),
    totalRows: nullableNum(batch.totalRows),
    validRows: nullableNum(batch.validRows),
    errorRows: nullableNum(batch.errorRows),
    appliedRows: nullableNum(batch.appliedRows ?? batch.successRows),
    skippedRows: nullableNum(batch.skippedRows),
    createdBy: nullableStr(batch.createdBy),
    createdByEmail: nullableStr(batch.createdByEmail),
    createdAt: nullableStr(batch.createdAt),
    rolledBackBy: nullableStr(batch.rolledBackBy),
    rolledBackByEmail: nullableStr(batch.rolledBackByEmail),
    rolledBackAt: nullableStr(batch.rolledBackAt ?? batch.rollbackAt),
    rows: rows.length > 0 ? rows : undefined,
    rollback: normalizeRollback(batch.rollback),
  }
}

// -------------------------------------------------------------- form helpers

/**
 * Builds the multipart payload shared by preview and apply. `skipInvalidRows`
 * is part of the preview too: changing it changes `canApply` and must be
 * followed by a fresh preview before applying.
 */
export function buildImportFormData(input: ImportFileInput): FormData {
  const form = new FormData()
  form.append('file', input.file)
  form.append('datasetId', input.datasetId)
  form.append('format', input.format)
  // A provided mapping is the COMPLETE mapping (unlisted columns are ignored), so an
  // explicit empty object is sent as-is instead of falling back to auto-mapping.
  if (input.mapping !== undefined) {
    form.append('mapping', JSON.stringify(input.mapping))
  }
  if (input.sourceId !== undefined && input.sourceId !== '') form.append('sourceId', input.sourceId)
  if (input.skipInvalidRows !== undefined) {
    form.append('skipInvalidRows', input.skipInvalidRows ? 'true' : 'false')
  }
  return form
}

export function buildImportApplyFormData(input: ImportApplyInput): FormData {
  const form = buildImportFormData(input)
  form.append('previewDigest', input.previewDigest)
  return form
}

// --------------------------------------------------------------------- API

export const dataApi = {
  async sources(): Promise<DataSource[]> {
    const response = await apiFetch<unknown>(`${BASE}/sources`)
    return listFrom(response, 'sources').items.map(normalizeSource)
  },
  async createSource(input: DataSourceInput): Promise<DataSource> {
    const response = await apiFetch<unknown>(`${BASE}/sources`, { method: 'POST', body: input })
    return normalizeSource(unwrap(response))
  },
  async updateSource(id: string, input: Partial<DataSourceInput>): Promise<DataSource> {
    const response = await apiFetch<unknown>(`${BASE}/sources/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: input,
    })
    return normalizeSource(unwrap(response))
  },

  async datasets(): Promise<DatasetSchema[]> {
    const response = await apiFetch<unknown>(`${BASE}/datasets`)
    return listFrom(response, 'datasets').items.map(normalizeDataset)
  },
  async dataset(key: string): Promise<DatasetSchema> {
    const response = await apiFetch<unknown>(`${BASE}/datasets/${encodeURIComponent(key)}`)
    return normalizeDataset(unwrap(response))
  },
  async datasetImpact(key: string): Promise<DatasetImpact> {
    const response = await apiFetch<unknown>(`${BASE}/datasets/${encodeURIComponent(key)}/impact`)
    return normalizeDatasetImpact(response)
  },

  async records(params: RecordListParams): Promise<Paginated<DataRecord>> {
    const query: Record<string, string | number | undefined> = {
      dataset: params.dataset,
      query: params.query?.trim() === '' ? undefined : params.query?.trim(),
      active: params.active === '' ? undefined : params.active,
      reviewStatus: params.reviewStatus === '' ? undefined : params.reviewStatus,
      limit: params.limit,
      offset: params.offset,
    }
    const response = await apiFetch<unknown>(`${BASE}/records`, { query })
    const { items, total } = listFrom(response)
    return { items: items.map(normalizeRecord), total }
  },
  async createRecord(input: DataRecordInput): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records`, { method: 'POST', body: input })
    return normalizeRecord(unwrap(response))
  },
  async record(id: string): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}`)
    return normalizeRecord(unwrap(response))
  },
  async updateRecord(id: string, input: DataRecordPatch): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: input,
    })
    return normalizeRecord(unwrap(response))
  },
  async recordHistory(id: string): Promise<DataRecordVersion[]> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}/history`)
    return listFrom(response, 'history', 'versions').items.map(normalizeRecordVersion)
  },
  async submitRecord(id: string): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}/submit`, {
      method: 'POST',
    })
    return normalizeRecord(unwrap(response))
  },
  async reviewRecord(id: string, input: DataRecordReviewInput): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}/review`, {
      method: 'POST',
      body: input,
    })
    return normalizeRecord(unwrap(response))
  },
  async retireRecord(id: string): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}/retire`, {
      method: 'POST',
    })
    return normalizeRecord(unwrap(response))
  },
  async reactivateRecord(id: string): Promise<DataRecord> {
    const response = await apiFetch<unknown>(`${BASE}/records/${encodeURIComponent(id)}/reactivate`, {
      method: 'POST',
    })
    return normalizeRecord(unwrap(response))
  },

  async previewImport(input: ImportFileInput): Promise<ImportPreview> {
    const response = await apiFetch<unknown>(`${BASE}/imports/preview`, {
      method: 'POST',
      body: buildImportFormData(input),
    })
    return normalizePreview(response)
  },
  async applyImport(input: ImportApplyInput): Promise<ImportBatch> {
    const response = await apiFetch<unknown>(`${BASE}/imports`, {
      method: 'POST',
      body: buildImportApplyFormData(input),
    })
    return normalizeBatch(response)
  },
  async imports(params: ImportPageParams): Promise<Paginated<ImportBatch>> {
    const response = await apiFetch<unknown>(`${BASE}/imports`, {
      query: { limit: params.limit, offset: params.offset },
    })
    const { items, total } = listFrom(response, 'imports', 'batches')
    return { items: items.map(normalizeBatch), total }
  },
  async importDetail(id: string): Promise<ImportBatch> {
    const response = await apiFetch<unknown>(`${BASE}/imports/${encodeURIComponent(id)}`)
    return normalizeBatch(response)
  },
  /** Returns the updated batch detail (with `rollback` restored/retired/skipped lists). */
  async rollbackImport(id: string, input: { note?: string } = {}): Promise<ImportBatch> {
    const response = await apiFetch<unknown>(`${BASE}/imports/${encodeURIComponent(id)}/rollback`, {
      method: 'POST',
      body: input,
    })
    return normalizeBatch(response)
  },

  /** Same-origin GET download URL; the HttpOnly admin cookie rides along automatically. */
  exportUrl(dataset: string, format: 'csv' | 'json' | 'xlsx'): string {
    const params = new URLSearchParams({ dataset, format })
    return `${BASE}/export?${params.toString()}`
  },

  /** Same-origin GET URL for the header-only import template of one dataset. */
  importTemplateUrl(dataset: string, format: 'csv' | 'xlsx'): string {
    const params = new URLSearchParams({ format })
    return `${BASE}/datasets/${encodeURIComponent(dataset)}/import-template?${params.toString()}`
  },
}
