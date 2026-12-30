/**
 * Pure helpers for the rules & validation console: labels, rule-draft form
 * parsing, the approval validation gate and error-detail rendering.
 */

import type {
  AlgorithmVersion,
  RuleImpact,
  RuleVersion,
  RuleVersionInput,
  ValidationRun,
} from '@mingli/contracts'

import type { ApiError } from '../api/client'
import { describeErrorDetails } from './apiErrors'
import type { Tone } from './ui'

export { describeErrorDetails }

export const MODULE_OPTIONS = ['calendar', 'sample'] as const
export const RULE_STATUSES = ['draft', 'in_review', 'published', 'rejected', 'retired'] as const
export const PARAMS_MAX_BYTES = 16 * 1024

// ------------------------------------------------------------------- labels

export interface RuleStatusMeta {
  label: string
  tone: Tone
  description: string
}

export function ruleStatusMeta(status: string): RuleStatusMeta {
  switch (status) {
    case 'draft':
      return { label: '草稿', tone: 'neutral', description: '可编辑，提交后进入待审核。' }
    case 'in_review':
      return { label: '待审核', tone: 'warning', description: '需先运行并通过算法验证，再由另一管理员审核。' }
    case 'published':
      return { label: '已发布', tone: 'success', description: '当前线上版本，可停用或基于此版本起草回滚。' }
    case 'rejected':
      return { label: '已驳回', tone: 'danger', description: '可修改后重新提交审核。' }
    case 'retired':
      return { label: '已停用', tone: 'neutral', description: '历史版本，保留只读；可基于此版本起草回滚。' }
    default:
      return { label: status === '' ? '—' : status, tone: 'neutral', description: '' }
  }
}

export function moduleLabel(module: string): string {
  switch (module) {
    case 'calendar':
      return '历法'
    case 'sample':
      return '工程验证'
    default:
      return module === '' ? '—' : module
  }
}

export function categoryLabel(category: string): string {
  switch (category) {
    case 'calendar':
      return '历法计算'
    case 'sample':
      return '工程验证样例'
    case 'bazi':
      return '八字排盘'
    case 'ziwei':
      return '紫微斗数'
    case 'astrology':
      return '占星'
    case 'naming':
      return '起名'
    case 'compatibility':
      return '合婚合盘'
    case 'daily':
      return '每日运势'
    default:
      return category === '' ? '—' : category
  }
}

export function validationStatusMeta(status: string): RuleStatusMeta {
  switch (status) {
    case 'passed':
      return { label: '通过', tone: 'success', description: '全部黄金用例通过。' }
    case 'failed':
      return { label: '未通过', tone: 'danger', description: '存在未通过的用例，需修复后重跑。' }
    default:
      return { label: status === '' ? '—' : status, tone: 'neutral', description: '' }
  }
}

/** Only draft/rejected rule versions may be edited. */
export function isRuleEditable(status: string): boolean {
  return status === 'draft' || status === 'rejected'
}

export function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms < 0) return '—'
  if (ms < 1000) return `${Math.round(ms)} ms`
  return `${(ms / 1000).toFixed(2)} s`
}

/** Renders an expected/actual value for the per-case result table. */
export function resultValueText(value: unknown): string {
  if (value === undefined) return '—'
  if (value === null) return 'null'
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  try {
    return JSON.stringify(value)
  } catch {
    return String(value)
  }
}

// --------------------------------------------------------------- form values

export interface RuleFormValues {
  ruleKey: string
  name: string
  module: string
  version: string
  algorithmVersion: string
  scope: string
  description: string
  paramsText: string
  dataRefsText: string
  affectedFieldsText: string
  changeNote: string
}

export interface RuleFormErrors {
  ruleKey?: string
  name?: string
  module?: string
  version?: string
  algorithmVersion?: string
  scope?: string
  description?: string
  params?: string
  dataRefs?: string
  affectedFields?: string
  changeNote?: string
}

/** Modules offered by the code-owned algorithm list (unique, stable order). */
export function algorithmModules(algorithms: AlgorithmVersion[]): string[] {
  const seen = new Set<string>()
  const modules: string[] = []
  for (const algorithm of algorithms) {
    if (algorithm.module !== '' && !seen.has(algorithm.module)) {
      seen.add(algorithm.module)
      modules.push(algorithm.module)
    }
  }
  return modules.length > 0 ? modules : [...MODULE_OPTIONS]
}

export function algorithmsForModule(algorithms: AlgorithmVersion[], module: string): AlgorithmVersion[] {
  return algorithms.filter((algorithm) => algorithm.module === module)
}

export function defaultAlgorithmVersion(algorithms: AlgorithmVersion[], module: string): string {
  return algorithmsForModule(algorithms, module)[0]?.version ?? ''
}

export function emptyRuleForm(algorithms: AlgorithmVersion[]): RuleFormValues {
  const modules = algorithmModules(algorithms)
  const module = modules[0] ?? 'calendar'
  return {
    ruleKey: '',
    name: '',
    module,
    version: '',
    algorithmVersion: defaultAlgorithmVersion(algorithms, module),
    scope: '',
    description: '',
    paramsText: '{}',
    dataRefsText: '',
    affectedFieldsText: '',
    changeNote: '',
  }
}

export function ruleFormValues(rule: RuleVersion): RuleFormValues {
  return {
    ruleKey: rule.ruleKey,
    name: rule.name,
    module: rule.module,
    version: rule.version,
    algorithmVersion: rule.algorithmVersion,
    scope: rule.scope,
    description: rule.description,
    paramsText: JSON.stringify(rule.params ?? {}, null, 2),
    dataRefsText: rule.dataRefs.join(', '),
    affectedFieldsText: rule.affectedFields.join(', '),
    changeNote: rule.changeNote,
  }
}

// ----------------------------------------------------------------- form parse

export type ParseResult<T> = { ok: true; value: T } | { ok: false; error: string }

/** `params` must be a JSON object (not array, null or primitive). */
export function parseParamsText(raw: string): ParseResult<Record<string, unknown>> {
  const text = raw.trim()
  if (text === '') return { ok: true, value: {} }
  let parsed: unknown
  try {
    parsed = JSON.parse(text) as unknown
  } catch (error) {
    return {
      ok: false,
      error: `params 不是合法的 JSON：${error instanceof Error ? error.message : '解析失败'}`,
    }
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    return { ok: false, error: 'params 必须是 JSON 对象，不能是数组、null 或基本类型。' }
  }
  const normalized = JSON.stringify(parsed)
  if (new TextEncoder().encode(normalized).length > PARAMS_MAX_BYTES) {
    return { ok: false, error: 'params 规范化后不能超过 16KB。' }
  }
  return { ok: true, value: parsed as Record<string, unknown> }
}

/**
 * Accepts either a comma-separated list or a JSON array of strings for
 * `dataRefs` / `affectedFields`.
 */
export function parseListText(raw: string, label: string): ParseResult<string[]> {
  const text = raw.trim()
  if (text === '') return { ok: true, value: [] }
  if (text.startsWith('[')) {
    let parsed: unknown
    try {
      parsed = JSON.parse(text) as unknown
    } catch (error) {
      return {
        ok: false,
        error: `${label} 不是合法的 JSON 数组：${error instanceof Error ? error.message : '解析失败'}`,
      }
    }
    if (!Array.isArray(parsed)) return { ok: false, error: `${label} 必须是字符串数组。` }
    const items: string[] = []
    for (const item of parsed) {
      if (typeof item !== 'string') return { ok: false, error: `${label} 只能包含字符串元素。` }
      const trimmed = item.trim()
      if (trimmed !== '') items.push(trimmed)
    }
    return { ok: true, value: items }
  }
  const items = text
    .split(/[,，\n]/)
    .map((item) => item.trim())
    .filter((item) => item !== '')
  return { ok: true, value: items }
}

export function buildRuleInput(
  values: RuleFormValues,
  algorithms: AlgorithmVersion[],
): { input: RuleVersionInput | null; errors: RuleFormErrors } {
  const errors: RuleFormErrors = {}
  const ruleKey = values.ruleKey.trim()
  const name = values.name.trim()
  const module = values.module.trim()
  const version = values.version.trim()
  const algorithmVersion = values.algorithmVersion.trim()
  const scope = values.scope.trim()

  if (ruleKey === '') errors.ruleKey = 'ruleKey 为必填项'
  else if (!/^[a-z][a-z0-9]*(?:[._-][a-z0-9]+)*$/.test(ruleKey)) {
    errors.ruleKey = 'ruleKey 需以小写字母开头，仅可包含小写字母、数字、点、下划线和连字符'
  }
  if (name === '') errors.name = '规则名称为必填项'
  if (module === '') errors.module = '必须选择所属模块'
  else if (algorithms.length > 0 && !algorithms.some((algorithm) => algorithm.module === module)) {
    errors.module = '模块必须来自代码算法清单'
  }
  if (version === '') errors.version = '版本号为必填项'
  else if (!/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(version)) {
    errors.version = '版本号需为 x.y.z 形式且不允许前导零（例如 1.0.0）'
  }
  if (algorithmVersion === '') errors.algorithmVersion = '必须选择算法版本'
  else if (
    algorithms.length > 0 &&
    !algorithms.some(
      (algorithm) => algorithm.module === module && algorithm.version === algorithmVersion,
    )
  ) {
    errors.algorithmVersion = '算法版本需与所选模块的代码算法版本一致'
  }
  if (scope === '') errors.scope = '适用范围为必填项'

  const params = parseParamsText(values.paramsText)
  if (!params.ok) errors.params = params.error

  const dataRefs = parseListText(values.dataRefsText, 'dataRefs')
  if (!dataRefs.ok) errors.dataRefs = dataRefs.error

  const affectedFields = parseListText(values.affectedFieldsText, 'affectedFields')
  if (!affectedFields.ok) errors.affectedFields = affectedFields.error

  if (Object.keys(errors).length > 0 || !params.ok || !dataRefs.ok || !affectedFields.ok) {
    return { input: null, errors }
  }
  return {
    input: {
      ruleKey,
      name,
      module,
      version,
      algorithmVersion,
      scope,
      description: values.description.trim(),
      params: params.value,
      dataRefs: dataRefs.value,
      affectedFields: affectedFields.value,
      changeNote: values.changeNote.trim(),
    },
    errors,
  }
}

// ------------------------------------------------------------ approval gate

export interface ValidationGate {
  state: 'missing' | 'failed' | 'stale' | 'passed'
  /** True only when the latest run for module+algorithmVersion passed after submission. */
  canApprove: boolean
  message: string
  latestRun: ValidationRun | null
}

function timestamp(value: string | undefined): number {
  if (value === undefined || value === '') return Number.NaN
  return Date.parse(value)
}

/** Runs for the rule's module+algorithmVersion, newest first (invalid dates keep API order). */
export function runsForRule(rule: Pick<RuleVersion, 'module' | 'algorithmVersion'>, runs: ValidationRun[]): ValidationRun[] {
  return runs
    .filter((run) => run.category === rule.module && run.algorithmVersion === rule.algorithmVersion)
    .map((run, index) => ({ run, index }))
    .sort((left, right) => {
      const a = timestamp(left.run.createdAt)
      const b = timestamp(right.run.createdAt)
      if (Number.isNaN(a) && Number.isNaN(b)) return left.index - right.index
      if (Number.isNaN(a)) return 1
      if (Number.isNaN(b)) return -1
      return b - a
    })
    .map((entry) => entry.run)
}

/**
 * Computes whether the approval button may be enabled. The backend re-checks
 * the same rule; this only mirrors the gate so the operator sees why it is
 * blocked.
 */
export function validationGate(
  rule: Pick<RuleVersion, 'module' | 'algorithmVersion' | 'submittedAt'>,
  runs: ValidationRun[],
): ValidationGate {
  const relevant = runsForRule(rule, runs)
  const latestRun = relevant[0] ?? null
  if (latestRun === null) {
    return {
      state: 'missing',
      canApprove: false,
      latestRun: null,
      message: `尚未运行${moduleLabel(rule.module)}模块的算法验证，需先运行并通过验证后才能审核通过。`,
    }
  }
  if (latestRun.status !== 'passed') {
    return {
      state: 'failed',
      canApprove: false,
      latestRun,
      message: `最新一次${moduleLabel(rule.module)}验证未通过（通过 ${latestRun.passed} / ${latestRun.total}），需修复后重新运行并通过。`,
    }
  }
  const submittedAt = timestamp(rule.submittedAt)
  const runAt = timestamp(latestRun.createdAt)
  if (!Number.isNaN(submittedAt) && !Number.isNaN(runAt) && runAt < submittedAt) {
    return {
      state: 'stale',
      canApprove: false,
      latestRun,
      message: '最近一次通过的验证早于本次提交时间，需重新运行验证后才能审核通过。',
    }
  }
  return {
    state: 'passed',
    canApprove: true,
    latestRun,
    message: `最新验证已通过（${latestRun.passed} / ${latestRun.total} 项，耗时 ${formatDuration(latestRun.durationMs)}），可以进行审核。`,
  }
}

// ------------------------------------------------------------- error details

function asRecord(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null
}

/** A human hint for the 409 `validation_required` approval gate error. */
export function validationRequiredHint(error: ApiError): string {
  if (error.code !== 'validation_required') return ''
  const details = asRecord(error.details)
  const reason = details === null ? '' : String(details.reason ?? '')
  const category = details === null ? '' : String(details.category ?? '')
  const latestStatus = details === null ? '' : String(details.latestRunStatus ?? '')
  const parts: string[] = []
  switch (reason) {
    case 'missing':
      parts.push(`尚未运行${category === '' ? '对应模块' : categoryLabel(category)}验证`)
      break
    case 'failed':
      parts.push('最新一次验证未通过')
      break
    case 'stale':
      parts.push('最新一次验证早于本次提交时间')
      break
    default:
      break
  }
  const detailMessage = details !== null && typeof details.message === 'string' ? details.message : ''
  if (detailMessage !== '') return detailMessage
  if (parts.length > 0) {
    return `${parts.join('，')}${latestStatus === 'passed' ? '（最近记录为通过但已过期）' : ''}。请重新运行验证并通过后再审核。`
  }
  return describeErrorDetails(error.details).join('；') || '审批前必须先运行并通过算法验证。'
}

/** 影响分析的展示条目（按后端定稿的 history 结构）。 */
export function impactHistoryRows(impact: RuleImpact): { label: string; value: string }[] {
  const rows: { label: string; value: string }[] = []
  const history = impact.history
  if (history === undefined) return rows
  rows.push({ label: '记录总数', value: `${history.recordCount} 条` })
  rows.push({
    label: '按规则版本追踪',
    value: history.versionTracked ? '是' : '否（历法结果当前随档案读取计算）',
  })
  if (history.versionTracked) {
    rows.push({
      label: '本版本引用',
      value: history.versionReferences === null ? '—' : `${history.versionReferences} 条`,
    })
    rows.push({
      label: '同 ruleKey 全部版本引用',
      value: history.ruleKeyReferences === null ? '—' : `${history.ruleKeyReferences} 条`,
    })
  }
  return rows
}
