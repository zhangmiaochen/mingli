import type { ApiError } from '../api/client'

/** Operator-facing follow-up hints for server errors on create-user. */
export function createUserErrorHint(error: ApiError): string {
  switch (error.code) {
    case 'email_exists':
      return '该邮箱已被使用，请更换邮箱后重试。'
    case 'validation_failed':
      return '服务端校验未通过，请对照密码规则与字段提示修正后重试。'
    case 'forbidden':
      return '当前账号缺少 admin.users.manage 权限，无法创建用户。'
    case 'csrf_invalid':
      return '安全校验失败，请刷新页面后重新登录。'
    case 'network_error':
      return '请求可能未送达，请稍后重试。'
    default:
      return error.status >= 500 ? '服务暂时不可用，请稍后重试。' : ''
  }
}

/** Operator-facing follow-up hints for server errors on role updates. */
export function updateRolesErrorHint(error: ApiError): string {
  switch (error.code) {
    case 'last_super_admin':
      return '系统至少需要保留一名有效的超级管理员。请先为其他账号授予超级管理员角色，再移除当前账号的该角色。'
    case 'not_found':
      return '该用户可能已被删除，请刷新列表后重试。'
    case 'validation_failed':
      return '角色选择未通过校验，请检查后重试。'
    case 'forbidden':
      return '当前账号缺少 admin.users.manage 权限，无法调整角色。'
    case 'csrf_invalid':
      return '安全校验失败，请刷新页面后重新登录。'
    case 'network_error':
      return '请求可能未送达，角色可能尚未更新，请刷新列表确认后重试。'
    default:
      return error.status >= 500 ? '服务暂时不可用，角色可能尚未更新，请稍后重试。' : ''
  }
}
