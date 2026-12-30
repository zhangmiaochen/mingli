/**
 * Admin rules & validation API (R1).
 *
 * Normalises the handler JSON into shared contract types. See `api/data.ts` for
 * the same tolerance strategy.
 */

import type {
  AlgorithmVersion,
  Paginated,
  RuleImpact,
  RuleReviewInput,
  RuleVersion,
  RuleVersionInput,
  ValidationCaseResult,
  ValidationCategory,
  ValidationRun,
  ValidationRunInput,
} from '@mingli/contracts'

import { apiFetch } from './client'

const BASE = '/api/v1/admin/rules'

export const RULE_PAGE_SIZE = 20
export const VALIDATION_RUN_PAGE_SIZE = 20

export interface RuleListParams {
  module?: string
  status?: string
  query?: string
  /** Exact rule key: returns every version of one rule family. */
  ruleKey?: string
  limit: number
  offset: number
}

export interface ValidationRunListParams {
  category?: string
  limit: number
  offset: number
}

type Json = Record<string, unknown>

function asRecord(value: unknown): Json | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? (value as Json) : null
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

function unwrap(value: unknown): unknown {
  const record = asRecord(value)
  if (record !== null && 'data' in record && Object.keys(record).length <= 2) return record.data
  return value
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

function objectValue(value: unknown): Record<string, unknown> {
  const parsed = parseMaybeJson(value)
  return asRecord(parsed) ?? {}
}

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
  if (items === null) {
    for (const key of ['rules', 'algorithms', 'runs', 'categories', 'validations', 'list']) {
      if (Array.isArray(record[key])) {
        items = record[key] as unknown[]
        break
      }
    }
  }
  const resolved = items ?? []
  const total = num(record.total ?? record.totalCount ?? record.count, resolved.length)
  return { items: resolved, total }
}

function ruleBody(raw: unknown): Json {
  const body = asRecord(unwrap(raw)) ?? {}
  const nested = asRecord(body.rule) ?? asRecord(body.item)
  return nested ?? body
}

function normalizeRule(raw: unknown): RuleVersion {
  const rule = ruleBody(raw)
  return {
    id: str(rule.id),
    ruleKey: str(rule.ruleKey ?? rule.rule_key),
    name: str(rule.name),
    module: str(rule.module),
    version: str(rule.version),
    algorithmVersion: str(rule.algorithmVersion ?? rule.algorithm_version),
    scope: str(rule.scope),
    description: str(rule.description),
    params: objectValue(rule.params ?? rule.paramsJson ?? rule.params_json),
    dataRefs: stringList(rule.dataRefs ?? rule.dataRefsJson ?? rule.data_refs_json ?? rule.data_refs),
    affectedFields: stringList(
      rule.affectedFields ?? rule.affectedFieldsJson ?? rule.affected_fields_json ?? rule.affected_fields,
    ),
    status: str(rule.status ?? 'draft'),
    changeNote: str(rule.changeNote ?? rule.change_note),
    basedOnId: rule.basedOnId === undefined && rule.based_on_id === undefined
      ? undefined
      : (nullableStr(rule.basedOnId ?? rule.based_on_id) ?? null),
    createdBy: nullableStr(rule.createdBy ?? rule.created_by),
    createdByEmail: nullableStr(rule.createdByEmail ?? rule.created_by_email),
    createdAt: nullableStr(rule.createdAt ?? rule.created_at),
    updatedAt: nullableStr(rule.updatedAt ?? rule.updated_at),
    submittedBy: nullableStr(rule.submittedBy ?? rule.submitted_by),
    submittedByEmail: nullableStr(rule.submittedByEmail ?? rule.submitted_by_email),
    submittedAt: nullableStr(rule.submittedAt ?? rule.submitted_at),
    reviewedBy: nullableStr(rule.reviewedBy ?? rule.reviewed_by),
    reviewedByEmail: nullableStr(rule.reviewedByEmail ?? rule.reviewed_by_email),
    reviewedAt: nullableStr(rule.reviewedAt ?? rule.reviewed_at),
    reviewNote: nullableStr(rule.reviewNote ?? rule.review_note),
    publishedBy: nullableStr(rule.publishedBy ?? rule.published_by),
    publishedByEmail: nullableStr(rule.publishedByEmail ?? rule.published_by_email),
    publishedAt: nullableStr(rule.publishedAt ?? rule.published_at),
    retiredBy: nullableStr(rule.retiredBy ?? rule.retired_by),
    retiredByEmail: nullableStr(rule.retiredByEmail ?? rule.retired_by_email),
    retiredAt: nullableStr(rule.retiredAt ?? rule.retired_at),
    retireNote: nullableStr(rule.retireNote ?? rule.retire_note),
  }
}

function normalizeAlgorithm(raw: unknown): AlgorithmVersion {
  const item = asRecord(raw) ?? {}
  return {
    code: str(item.code),
    name: str(item.name ?? item.label),
    module: str(item.module),
    version: str(item.version),
    description: nullableStr(item.description),
    sourceRef: nullableStr(item.sourceRef ?? item.source_ref ?? item.source),
    dependency: nullableStr(item.dependency),
    ruleKey: nullableStr(item.ruleKey ?? item.rule_key),
    status: nullableStr(item.status),
    createdBy: nullableStr(item.createdBy ?? item.created_by),
    createdAt: nullableStr(item.createdAt ?? item.created_at),
    parametersConsumed: bool(item.parametersConsumed ?? item.parameters_consumed),
  }
}

function normalizeCaseResult(raw: unknown): ValidationCaseResult {
  const item = asRecord(raw) ?? {}
  const passed = item.passed === undefined ? str(item.status) === 'passed' : bool(item.passed)
  const differences = Array.isArray(item.differences)
    ? item.differences.map((difference) => str(difference)).filter((difference) => difference !== '')
    : str(item.differences) === ''
      ? []
      : [str(item.differences)]
  return {
    caseId: nullableStr(item.caseId ?? item.id),
    name: str(item.name ?? item.case ?? item.caseName ?? item.label ?? item.caseId ?? item.id),
    passed,
    expected: item.expected,
    actual: item.actual,
    differences,
    message: nullableStr(item.message ?? item.error ?? item.detail),
    status: nullableStr(item.status),
  }
}

function normalizeRun(raw: unknown): ValidationRun {
  const run = asRecord(unwrap(raw)) ?? {}
  const resultsRaw = run.results ?? run.resultsJson ?? run.cases ?? run.results_json
  const parsedResults = parseMaybeJson(resultsRaw)
  const results = Array.isArray(parsedResults) ? parsedResults.map(normalizeCaseResult) : []
  const nestedRun = asRecord(run.run)
  if (nestedRun !== null) return normalizeRun(nestedRun)
  return {
    id: str(run.id),
    category: str(run.category),
    algorithmVersion: str(run.algorithmVersion ?? run.algorithm_version),
    status: str(run.status ?? (num(run.failed) > 0 ? 'failed' : 'passed')),
    total: num(run.total ?? run.totalCases ?? run.caseCount),
    passed: num(run.passed ?? run.passedCount),
    failed: num(run.failed ?? run.failedCount),
    durationMs: num(run.durationMs ?? run.duration_ms ?? run.duration),
    results,
    runBy: nullableStr(run.runBy ?? run.run_by ?? run.createdBy),
    runByEmail: nullableStr(run.runByEmail ?? run.run_by_email ?? run.createdByEmail),
    createdAt: nullableStr(run.createdAt ?? run.created_at),
  }
}

function normalizeCategory(raw: unknown): ValidationCategory {
  const item = asRecord(raw) ?? {}
  const status = str(item.status)
  const available = item.available === undefined
    ? status === 'available' || bool(item.planned) === false
    : bool(item.available)
  const latest = item.latestRun ?? item.latest_run ?? item.lastRun
  return {
    category: str(item.category ?? item.key ?? item.code),
    name: str(item.name ?? item.label, str(item.category ?? item.key ?? item.code)),
    description: nullableStr(item.description),
    status: nullableStr(item.status ?? (available ? 'available' : 'planned')),
    available,
    planned: item.planned === undefined ? !available : bool(item.planned),
    algorithmVersion: nullableStr(item.algorithmVersion ?? item.algorithm_version),
    reason: nullableStr(item.reason ?? item.note ?? item.unavailableReason ?? item.message),
    latestRun: latest === undefined || latest === null ? null : normalizeRun(latest),
  }
}

function normalizeImpact(raw: unknown): RuleImpact {
  const body = asRecord(unwrap(raw)) ?? {}
  const nested = asRecord(body.impact)
  const impact = nested ?? body
  const currentRaw =
    impact.currentPublished ??
    impact.currentPublishedVersion ??
    impact.currentPublishedRule ??
    impact.published ??
    impact.current_published ??
    impact.current_published_version ??
    body.currentPublished ??
    body.currentPublishedVersion
  const current = asRecord(currentRaw)
  const refs =
    impact.history ??
    impact.references ??
    impact.historyReferences ??
    impact.statistics ??
    impact.stats ??
    body.history ??
    body.references ??
    body.historyReferences ??
    body.statistics
  const refRecord = asRecord(refs)
  const rawHistory = refRecord === null
    ? undefined
    : {
        versionTracked: bool(refRecord.versionTracked ?? refRecord.version_tracked),
        recordCount: num(refRecord.recordCount ?? refRecord.record_count ?? refRecord.total),
        versionReferences:
          refRecord.versionReferences === undefined && refRecord.version_references === undefined
            ? null
            : num(refRecord.versionReferences ?? refRecord.version_references),
        ruleKeyReferences:
          refRecord.ruleKeyReferences === undefined && refRecord.rule_key_references === undefined
            ? null
            : num(refRecord.ruleKeyReferences ?? refRecord.rule_key_references),
        note: nullableStr(refRecord.note),
      }
  const currentPublished: Partial<RuleVersion> | null = current === null
    ? null
    : {
        id: str(current.id),
        ruleKey: str(current.ruleKey),
        version: str(current.version),
        status: str(current.status),
        publishedAt: nullableStr(current.publishedAt),
      }
  return {
    ruleId: nullableStr(impact.ruleId ?? impact.rule_id ?? impact.id),
    ruleKey: str(impact.ruleKey ?? impact.rule_key),
    version: str(impact.version),
    module: str(impact.module),
    status: nullableStr(impact.status),
    affectedFields: stringList(impact.affectedFields ?? impact.affected_fields),
    dataRefs: stringList(impact.dataRefs ?? impact.data_refs),
    autoRecompute: bool(impact.autoRecompute ?? impact.auto_recompute, false),
    note: nullableStr(impact.note ?? impact.message ?? impact.explanation),
    currentPublished,
    history: rawHistory,
    references: refRecord ?? undefined,
    affectedProfileFields: stringList(impact.affectedProfileFields ?? impact.affected_profile_fields),
  }
}

export const rulesApi = {
  async algorithms(): Promise<AlgorithmVersion[]> {
    const response = await apiFetch<unknown>(`${BASE}/algorithms`)
    return listFrom(response, 'algorithms').items.map(normalizeAlgorithm)
  },
  async rules(params: RuleListParams): Promise<Paginated<RuleVersion>> {
    const response = await apiFetch<unknown>(`${BASE}`, {
      query: {
        module: params.module === undefined || params.module === '' ? undefined : params.module,
        status: params.status === undefined || params.status === '' ? undefined : params.status,
        query: params.query === undefined || params.query.trim() === '' ? undefined : params.query.trim(),
        ruleKey: params.ruleKey === undefined || params.ruleKey.trim() === '' ? undefined : params.ruleKey.trim(),
        limit: params.limit,
        offset: params.offset,
      },
    })
    const { items, total } = listFrom(response, 'rules', 'versions')
    return { items: items.map(normalizeRule), total }
  },
  async createRule(input: RuleVersionInput): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}`, { method: 'POST', body: input })
    return normalizeRule(response)
  },
  async rule(id: string): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}`)
    return normalizeRule(response)
  },
  /** All versions of the requested rule's ruleKey, newest first. */
  async versions(id: string): Promise<RuleVersion[]> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/versions`)
    return listFrom(response, 'rules', 'versions').items.map(normalizeRule)
  },
  async updateRule(id: string, input: Partial<RuleVersionInput>): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: input,
    })
    return normalizeRule(response)
  },
  async submitRule(id: string): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/submit`, { method: 'POST' })
    return normalizeRule(response)
  },
  async reviewRule(id: string, input: RuleReviewInput): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/review`, {
      method: 'POST',
      body: input,
    })
    return normalizeRule(response)
  },
  async rollbackRule(id: string, note: string): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/rollback`, {
      method: 'POST',
      body: { note },
    })
    return normalizeRule(response)
  },
  async retireRule(id: string, note: string): Promise<RuleVersion> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/retire`, {
      method: 'POST',
      body: { note },
    })
    return normalizeRule(response)
  },
  async impact(id: string): Promise<RuleImpact> {
    const response = await apiFetch<unknown>(`${BASE}/${encodeURIComponent(id)}/impact`)
    return normalizeImpact(response)
  },

  async validations(): Promise<ValidationCategory[]> {
    const response = await apiFetch<unknown>(`${BASE}/validations`)
    return listFrom(response, 'categories', 'validations').items.map(normalizeCategory)
  },
  async validationRuns(params: ValidationRunListParams): Promise<Paginated<ValidationRun>> {
    const response = await apiFetch<unknown>(`${BASE}/validations/runs`, {
      query: {
        category: params.category === undefined || params.category === '' ? undefined : params.category,
        limit: params.limit,
        offset: params.offset,
      },
    })
    const { items, total } = listFrom(response, 'runs')
    return { items: items.map(normalizeRun), total }
  },
  async runValidation(input: ValidationRunInput): Promise<ValidationRun> {
    const response = await apiFetch<unknown>(`${BASE}/validations/run`, {
      method: 'POST',
      body: input,
    })
    return normalizeRun(response)
  },
}
