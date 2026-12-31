import { describe, expect, it } from 'vitest'

import {
  ALMANAC_MAX_DATE,
  ALMANAC_MIN_DATE,
  clampIsoDate,
  formatGregorianDate,
  hourDetail,
  isIsoDate,
  lunarDateLabel,
  pengTabooLines,
  shiftIsoDate,
  todayIsoDate,
  weekdayLabel,
} from '@/lib/almanac'

describe('almanac date utilities', () => {
  it('derives the local civil date and validates strict ISO dates', () => {
    expect(todayIsoDate(new Date(2026, 4, 1, 23, 30))).toBe('2026-05-01')
    expect(todayIsoDate(new Date(2025, 6, 25, 0, 5))).toBe('2025-07-25')
    expect(isIsoDate('2026-05-01')).toBe(true)
    expect(isIsoDate('2024-02-29')).toBe(true)
    expect(isIsoDate('2026-02-29')).toBe(false)
    expect(isIsoDate('2026-02-30')).toBe(false)
    expect(isIsoDate('2026-5-1')).toBe(false)
    expect(isIsoDate('2026/05/01')).toBe(false)
    expect(isIsoDate('')).toBe(false)
  })

  it('shifts dates across month, year and leap-day boundaries', () => {
    expect(shiftIsoDate('2026-05-01', -1)).toBe('2026-04-30')
    expect(shiftIsoDate('2026-05-01', 1)).toBe('2026-05-02')
    expect(shiftIsoDate('2026-12-31', 1)).toBe('2027-01-01')
    expect(shiftIsoDate('2026-01-01', -1)).toBe('2025-12-31')
    expect(shiftIsoDate('2024-02-28', 1)).toBe('2024-02-29')
    expect(shiftIsoDate('2025-02-28', 1)).toBe('2025-03-01')
  })

  it('clamps selections to the supported calendar range', () => {
    expect(clampIsoDate('1899-12-31')).toBe(ALMANAC_MIN_DATE)
    expect(clampIsoDate('2101-01-01')).toBe(ALMANAC_MAX_DATE)
    expect(clampIsoDate('2026-05-01')).toBe('2026-05-01')
    expect(clampIsoDate('not-a-date')).toBe(ALMANAC_MIN_DATE)
  })

  it('formats Gregorian dates and Chinese weekdays', () => {
    expect(formatGregorianDate('2026-05-01')).toBe('2026年5月1日')
    expect(formatGregorianDate('2025-07-25')).toBe('2025年7月25日')
    expect(weekdayLabel('2026-05-01')).toBe('星期五')
    expect(weekdayLabel('2025-07-25')).toBe('星期五')
    expect(weekdayLabel('2026-12-31')).toBe('星期四')
  })
})

describe('almanac label utilities', () => {
  it('prefers provider month/day names and strips the month-size suffix', () => {
    expect(
      lunarDateLabel({
        year: 2026, yearGanzhi: '丙午', month: 3, day: 15, isLeapMonth: false,
        monthName: '三月大', dayName: '十五',
      }),
    ).toBe('农历丙午年三月十五')
    expect(
      lunarDateLabel({
        year: 2025, yearGanzhi: '乙巳', month: 6, day: 1, isLeapMonth: true,
        monthName: '闰六月小', dayName: '初一',
      }),
    ).toBe('农历乙巳年闰六月初一')
  })

  it('falls back to numeric lunar fields outside the seed range', () => {
    expect(lunarDateLabel({ year: 2024, yearGanzhi: '甲辰', month: 3, day: 23, isLeapMonth: false })).toBe('农历甲辰年三月廿三')
    expect(lunarDateLabel({ year: 2026, month: 12, day: 30, isLeapMonth: false })).toBe('农历2026年腊月三十')
    expect(lunarDateLabel({ year: 2025, month: 6, day: 1, isLeapMonth: true })).toBe('农历2025年闰六月初一')
  })

  it('formats hour details and splits Pengzu taboo lines', () => {
    expect(hourDetail('丑', { 丑: '丁丑' })).toBe('丑时 · 丁丑')
    expect(hourDetail('子', {})).toBe('子时')
    expect(pengTabooLines('乙不栽植 千株不长,亥不嫁娶 不利新郎')).toEqual([
      '乙不栽植 千株不长',
      '亥不嫁娶 不利新郎',
    ])
    expect(pengTabooLines('甲不开仓，财物耗散；乙不栽植，千株不长 ')).toEqual([
      '甲不开仓',
      '财物耗散',
      '乙不栽植',
      '千株不长',
    ])
    expect(pengTabooLines('')).toEqual([])
  })
})
