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
  'profile.created': '创建人物档案',
  'profile.updated': '更新档案识别信息',
  'profile.birth_info_created': '新增出生信息版本',
  'profile.deleted': '删除人物档案',
  'profile.shared': '分享人物档案',
  'profile.share_revoked': '撤销档案分享',
  'source.created': '创建数据来源',
  'source.updated': '更新数据来源',
  'data.record.created': '创建资料记录',
  'data.record.updated': '更新资料记录',
  'data.record.submitted': '提交资料审核',
  'data.record.reviewed': '审核资料记录',
  'data.record.retired': '停用资料记录',
  'data.record.reactivated': '重新启用资料记录',
  'data.import.applied': '应用数据导入',
  'data.import.rolled_back': '回滚导入批次',
  'rule.created': '创建规则草稿',
  'rule.updated': '更新规则草稿',
  'rule.submitted': '提交规则审核',
  'rule.reviewed': '审核规则版本',
  'rule.published': '发布规则版本',
  'rule.retired': '停用规则版本',
  'rule.rollback_drafted': '起草回滚版本',
  'validation.run': '运行规则验证',
  'user.data_exported': '导出本人数据',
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
  profile: '人物档案',
  reference_record: '资料记录',
  reference_import: '导入批次',
  data_source: '数据来源',
  rule_version: '规则版本',
  validation_run: '验证运行',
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

export interface AuditFilterInput {
  action: string
  actor: string
}

/**
 * Mirrors the backend filter validation so an obviously malformed action or
 * actor query is caught before it replaces the currently visible list.
 */
export function auditFilterError(input: AuditFilterInput): string {
  const action = input.action.trim().toLowerCase()
  if (action !== '' && !/^[a-z0-9_.-]{1,64}$/.test(action)) {
    return '动作代码仅支持字母、数字、点、下划线和连字符，最多 64 个字符'
  }
  const actor = input.actor.trim()
  if (Array.from(actor).length > 254) {
    return '操作者邮箱筛选最多 254 个字符'
  }
  if (/[\u0000-\u001f\u007f]/.test(actor)) {
    return '操作者邮箱筛选不能包含控制字符'
  }
  return ''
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
