import { describe, expect, it } from 'vitest'

import {
  formatDate,
  formatDateTime,
  formatInteger,
  primaryRoleName,
  roleScopeLabel,
  shortDigest,
  userInitial,
  userStatusLabel,
} from '@/lib/format'
import { makeRole, makeUser } from '@/test/factories'

describe('formatInteger', () => {
  it('groups thousands and keeps the sign', () => {
    expect(formatInteger(0)).toBe('0')
    expect(formatInteger(42)).toBe('42')
    expect(formatInteger(133)).toBe('133')
    expect(formatInteger(-2)).toBe('-2')
    expect(formatInteger(1_000_000)).toBe('1,000,000')
    expect(formatInteger(-1_000_000)).toBe('-1,000,000')
    expect(formatInteger(3_000_007)).toBe('3,000,007')
    expect(formatInteger(-2_999_993)).toBe('-2,999,993')
  })

  it('renders a dash for non-finite values', () => {
    expect(formatInteger(Number.NaN)).toBe('—')
  })
})

describe('date formatting', () => {
  it('formats a valid timestamp in local time with zero padding', () => {
    const local = new Date(2026, 11, 30, 14, 5, 9)
    expect(formatDateTime(local.toISOString())).toBe('2026-12-30 14:05:09')
    expect(formatDate(local.toISOString())).toBe('2026-12-30')
  })

  it('renders a dash for missing or invalid timestamps', () => {
    expect(formatDateTime('')).toBe('—')
    expect(formatDateTime('not-a-date')).toBe('—')
    expect(formatDate('')).toBe('—')
    expect(formatDate('not-a-date')).toBe('—')
  })
})

describe('digest and user presentation helpers', () => {
  it('shortens digests for table cells while keeping short values intact', () => {
    expect(shortDigest('abcdef', 4)).toBe('abcd…')
    expect(shortDigest('abc', 8)).toBe('abc')
    const digest = '0123456789abcdef'.repeat(4)
    expect(shortDigest(digest, 16)).toBe('0123456789abcdef…')
  })

  it('derives an avatar initial from the display name or email', () => {
    expect(userInitial(makeUser({ displayName: '林知远' }))).toBe('林')
    expect(userInitial(makeUser({ displayName: '  ', email: 'ada@example.test' }))).toBe('A')
    expect(userInitial(null)).toBe('·')
  })

  it('prefers an admin-scope role for the compact topbar label', () => {
    const userRole = makeRole()
    const adminRole = makeRole({ code: 'super_admin', name: '超级管理员', scope: 'admin' })
    expect(primaryRoleName([userRole, adminRole])).toBe('超级管理员')
    expect(primaryRoleName([userRole])).toBe('普通用户')
    expect(primaryRoleName([])).toBe('成员')
    expect(primaryRoleName(null)).toBe('成员')
  })

  it('labels role scopes and account status in Chinese', () => {
    expect(roleScopeLabel('admin')).toBe('管理域')
    expect(roleScopeLabel('user')).toBe('用户域')
    expect(userStatusLabel('active')).toBe('正常')
    expect(userStatusLabel('disabled')).toBe('已停用')
  })
})
