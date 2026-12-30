import type { Role, RoleScope, SessionUser, User } from '@mingli/contracts'

const INTEGER_GROUPING = /\B(?=(\d{3})+(?!\d))/g

/** 1234567 → "1,234,567"; safe for the sample range and its results. */
export function formatInteger(value: number): string {
  if (!Number.isFinite(value)) {
    return '—'
  }
  const rounded = Math.trunc(value)
  const sign = rounded < 0 ? '-' : ''
  return sign + Math.abs(rounded).toString().replace(INTEGER_GROUPING, ',')
}

function pad2(value: number): string {
  return value < 10 ? `0${value}` : String(value)
}

function parseDate(value: string): Date | null {
  if (value.trim() === '') {
    return null
  }
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

/** ISO timestamp → local "YYYY-MM-DD HH:mm:ss"; invalid values render as a dash. */
export function formatDateTime(value: string): string {
  const date = parseDate(value)
  if (date === null) {
    return '—'
  }
  return (
    `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ` +
    `${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`
  )
}

export function formatDate(value: string): string {
  const date = parseDate(value)
  if (date === null) {
    return '—'
  }
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`
}

export function shortDigest(value: string, visible = 16): string {
  if (value.length <= visible) {
    return value
  }
  return `${value.slice(0, visible)}…`
}

export function userInitial(user: Pick<SessionUser, 'displayName' | 'email'> | null | undefined): string {
  if (!user) {
    return '·'
  }
  const source = user.displayName.trim() !== '' ? user.displayName.trim() : user.email.trim()
  const first = Array.from(source)[0]
  return first ? first.toUpperCase() : '·'
}

/** Prefer an admin-scope role for the compact topbar label; otherwise the first role. */
export function primaryRoleName(roles: readonly Role[] | null | undefined): string {
  if (!roles || roles.length === 0) {
    return '成员'
  }
  const adminRole = roles.find((role) => role.scope === 'admin')
  return (adminRole ?? roles[0] ?? { name: '成员' }).name
}

export function roleScopeLabel(scope: RoleScope): string {
  return scope === 'admin' ? '管理域' : '用户域'
}

export function userStatusLabel(status: User['status']): string {
  return status === 'active' ? '正常' : '已停用'
}
