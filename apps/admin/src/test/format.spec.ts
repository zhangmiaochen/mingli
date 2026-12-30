import { describe, expect, it } from 'vitest'

import {
  displayOrDash,
  formatClock,
  formatDate,
  formatDateTime,
  formatNumber,
  initials,
  shortId,
} from '../lib/format'

describe('initials', () => {
  it('uses the first CJK character, preferring a CJK name token', () => {
    expect(initials('系统管理员')).toBe('系')
    expect(initials('E2E 审核员')).toBe('审')
    expect(initials('李')).toBe('李')
  })

  it('uses up to two Latin initials and a stable fallback', () => {
    expect(initials('John Doe')).toBe('JD')
    expect(initials('admin')).toBe('AD')
    expect(initials('')).toBe('管')
    expect(initials('   ')).toBe('管')
    expect(initials(null)).toBe('管')
    expect(initials(undefined)).toBe('管')
  })
})

describe('date formatting', () => {
  it('returns an em dash for missing or invalid values', () => {
    expect(formatDateTime(null)).toBe('—')
    expect(formatDateTime(undefined)).toBe('—')
    expect(formatDateTime('')).toBe('—')
    expect(formatDateTime('not-a-date')).toBe('—')
    expect(formatDate('not-a-date')).toBe('—')
  })

  it('renders local date-times with and without seconds', () => {
    expect(formatDateTime('2026-12-30T05:00:00Z')).toMatch(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/)
    expect(formatDate('2026-12-30T05:00:00Z')).toMatch(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/)
    const local = new Date(2026, 0, 2, 3, 4, 5)
    expect(formatDateTime(local.toISOString())).toBe('2026-01-02 03:04:05')
    expect(formatDate(local.toISOString())).toBe('2026-01-02 03:04')
  })

  it('formats a clock value and handles missing dates', () => {
    expect(formatClock(new Date(2026, 0, 1, 9, 5, 7))).toBe('09:05:07')
    expect(formatClock(null)).toBe('—')
    expect(formatClock(undefined)).toBe('—')
  })
})

describe('number and identifier formatting', () => {
  it('groups numbers for the zh-CN locale and tolerates non-finite input', () => {
    expect(formatNumber(1234567)).toBe('1,234,567')
    expect(formatNumber(0)).toBe('0')
    expect(formatNumber(Number.NaN)).toBe('—')
    expect(formatNumber(Number.POSITIVE_INFINITY)).toBe('—')
  })

  it('shortens long opaque identifiers and keeps short ones intact', () => {
    expect(shortId('task-0001', 9)).toBe('task-0001')
    expect(shortId('task-0001')).toBe('task-000…')
    expect(shortId('7f774b9a-e8e1-4621-8695-0cfaca32a7d3', 8)).toBe('7f774b9a…')
    expect(shortId('', 8)).toBe('—')
    expect(shortId(undefined)).toBe('—')
    expect(shortId('abcdef', 8)).toBe('abcdef')
    expect(shortId('abcdef', 3)).toBe('abc…')
  })

  it('shows an em dash for blank display values', () => {
    expect(displayOrDash('')).toBe('—')
    expect(displayOrDash('   ')).toBe('—')
    expect(displayOrDash('value')).toBe('value')
    expect(displayOrDash(null)).toBe('—')
  })
})
