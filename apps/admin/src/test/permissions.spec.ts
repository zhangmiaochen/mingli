import { describe, expect, it } from 'vitest'
import { adminPermissions } from '@mingli/contracts'

import {
  PAGE_ORDER,
  accessiblePages,
  canAccessPage,
  hasAnyPermission,
  hasPermission,
  resolveDefaultPage,
} from '../lib/permissions'

const superAdminPermissions = Object.values(adminPermissions)
const reviewerPermissions = [
  adminPermissions.dashboardRead,
  adminPermissions.usersRead,
  adminPermissions.tasksRead,
  adminPermissions.auditRead,
  'admin.data.read',
  'admin.rules.read',
  'admin.prompts.read',
]

describe('hasPermission', () => {
  it('matches exact permission codes', () => {
    expect(hasPermission(superAdminPermissions, adminPermissions.usersManage)).toBe(true)
    expect(hasPermission(reviewerPermissions, adminPermissions.usersManage)).toBe(false)
    expect(hasPermission(['admin.users.read'], 'admin.users.read.extra')).toBe(false)
    expect(hasPermission(['admin.users.read'], 'admin.users')).toBe(false)
  })

  it('is safe for missing or empty permission lists', () => {
    expect(hasPermission(undefined, adminPermissions.dashboardRead)).toBe(false)
    expect(hasPermission(null, adminPermissions.dashboardRead)).toBe(false)
    expect(hasPermission([], adminPermissions.dashboardRead)).toBe(false)
  })

  it('checks any-of groups with hasAnyPermission', () => {
    expect(
      hasAnyPermission(reviewerPermissions, [adminPermissions.usersManage, adminPermissions.tasksRead]),
    ).toBe(true)
    expect(
      hasAnyPermission(reviewerPermissions, [adminPermissions.systemManage, adminPermissions.dataManage]),
    ).toBe(false)
    expect(hasAnyPermission([], [])).toBe(false)
  })
})

describe('page access', () => {
  it('maps each console page to its read permission', () => {
    expect(canAccessPage([adminPermissions.usersRead], 'users')).toBe(true)
    expect(canAccessPage([adminPermissions.usersRead], 'tasks')).toBe(false)
    expect(canAccessPage([adminPermissions.tasksRead], 'tasks')).toBe(true)
    expect(canAccessPage([adminPermissions.auditRead], 'audit')).toBe(true)
    expect(canAccessPage([adminPermissions.dashboardRead], 'overview')).toBe(true)
    expect(canAccessPage([adminPermissions.dataRead], 'data')).toBe(true)
    expect(canAccessPage([adminPermissions.rulesRead], 'rules')).toBe(true)
  })

  it('does not treat manage permissions as read access', () => {
    expect(canAccessPage([adminPermissions.usersManage], 'users')).toBe(false)
    expect(canAccessPage([adminPermissions.systemManage], 'tasks')).toBe(false)
    expect(canAccessPage([adminPermissions.dataManage], 'data')).toBe(false)
    expect(canAccessPage([adminPermissions.rulesManage], 'rules')).toBe(false)
    expect(hasPermission([adminPermissions.usersManage], adminPermissions.usersManage)).toBe(true)
    expect(hasPermission([adminPermissions.dataManage], adminPermissions.dataManage)).toBe(true)
    expect(hasPermission([adminPermissions.rulesManage], adminPermissions.rulesManage)).toBe(true)
  })

  it('lists accessible pages in sidebar order', () => {
    expect(accessiblePages(superAdminPermissions)).toEqual([...PAGE_ORDER])
    // The reviewer fixtures now include data.read + rules.read, so both R1 pages are visible.
    expect(accessiblePages(reviewerPermissions)).toEqual([
      'overview',
      'users',
      'data',
      'rules',
      'tasks',
      'audit',
    ])
    expect(accessiblePages([adminPermissions.auditRead, adminPermissions.dashboardRead])).toEqual([
      'overview',
      'audit',
    ])
    expect(accessiblePages([adminPermissions.dataRead, adminPermissions.rulesRead])).toEqual([
      'data',
      'rules',
    ])
    expect(accessiblePages([])).toEqual([])
    expect(accessiblePages(undefined)).toEqual([])
  })

  it('resolves the default landing page and handles accounts without modules', () => {
    expect(resolveDefaultPage(superAdminPermissions)).toBe('overview')
    expect(resolveDefaultPage([adminPermissions.tasksRead])).toBe('tasks')
    expect(resolveDefaultPage([adminPermissions.auditRead])).toBe('audit')
    expect(resolveDefaultPage([adminPermissions.rulesRead])).toBe('rules')
    expect(resolveDefaultPage([adminPermissions.dataRead])).toBe('data')
    expect(resolveDefaultPage([])).toBeNull()
  })
})
