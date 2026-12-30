import type { Tone } from './ui'

export interface BadgeMeta {
  label: string
  tone: Tone
}

/** Known audit actions → Chinese operator-facing labels. Unknown actions fall back to the raw code. */
const ACTION_LABELS: Record<string, string> = {
  'identity.login_succeeded': '登录成功',
  'identity.login_failed': '登录失败',
  'identity.user_created': '创建用户',
  'identity.user_roles_updated': '更新用户角色',
  'identity.logout': '退出登录',
  'identity.bootstrap_admin_created': '初始化超级管理员',
  'system.task_enqueued': '提交后台任务',
  'sample_calculation.created': '创建工程记录',
}

const RESULT_META: Record<string, BadgeMeta> = {
  success: { label: '成功', tone: 'success' },
  failure: { label: '失败', tone: 'danger' },
  denied: { label: '已拒绝', tone: 'warning' },
  error: { label: '异常', tone: 'danger' },
}

const RESOURCE_LABELS: Record<string, string> = {
  session: '会话',
  user: '用户',
  role: '角色',
  permission: '权限',
  background_task: '后台任务',
  sample_calculation: '工程记录',
}

export function hasAuditActionLabel(action: string): boolean {
  return Object.prototype.hasOwnProperty.call(ACTION_LABELS, action)
}

export function auditActionLabel(action: string): string {
  const label = ACTION_LABELS[action]
  return label ?? action
}

export function auditResultMeta(result: string): BadgeMeta {
  const meta = RESULT_META[result]
  if (meta !== undefined) return meta
  return { label: result === '' ? '未知' : result, tone: 'neutral' }
}

export function auditResourceLabel(resourceType: string): string {
  const label = RESOURCE_LABELS[resourceType]
  return label ?? (resourceType === '' ? '未分类' : resourceType)
}

/** Pretty-printed details for the collapsible audit row; tolerates empty payloads. */
export function stringifyAuditDetails(details: Record<string, unknown> | null | undefined): string {
  if (details === null || details === undefined) return '{}'
  try {
    return JSON.stringify(details, null, 2) ?? '{}'
  } catch {
    return '{}'
  }
}

export function auditDetailsCount(details: Record<string, unknown> | null | undefined): number {
  return details === null || details === undefined ? 0 : Object.keys(details).length
}
