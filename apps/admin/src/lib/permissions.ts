import { adminPermissions } from '@mingli/contracts'

export type AdminPage = 'overview' | 'users' | 'data' | 'rules' | 'tasks' | 'audit'

/** The permission required to open each console page. */
export const PAGE_PERMISSIONS: Record<AdminPage, string> = {
  overview: adminPermissions.dashboardRead,
  users: adminPermissions.usersRead,
  data: adminPermissions.dataRead,
  rules: adminPermissions.rulesRead,
  tasks: adminPermissions.tasksRead,
  audit: adminPermissions.auditRead,
}

export const PAGE_ORDER: readonly AdminPage[] = ['overview', 'users', 'data', 'rules', 'tasks', 'audit']

export function hasPermission(
  permissions: readonly string[] | null | undefined,
  permission: string,
): boolean {
  return Array.isArray(permissions) && permissions.includes(permission)
}

export function hasAnyPermission(
  permissions: readonly string[] | null | undefined,
  required: readonly string[],
): boolean {
  return required.some((permission) => hasPermission(permissions, permission))
}

export function canAccessPage(
  permissions: readonly string[] | null | undefined,
  page: AdminPage,
): boolean {
  return hasPermission(permissions, PAGE_PERMISSIONS[page])
}

/** Accessible pages in sidebar order. Empty when no admin module is readable. */
export function accessiblePages(permissions: readonly string[] | null | undefined): AdminPage[] {
  return PAGE_ORDER.filter((page) => canAccessPage(permissions, page))
}

export function resolveDefaultPage(permissions: readonly string[] | null | undefined): AdminPage | null {
  return accessiblePages(permissions)[0] ?? null
}
