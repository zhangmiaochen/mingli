import { describe, expect, it } from 'vitest'

import {
  buildCalendarInput,
  createBirthDraft,
  createProfileMetaDraft,
  detectBrowserTimezone,
  emptyBirthErrors,
  validateBirthCalendar,
  validateBirthForm,
  validateProfileMeta,
  validateShareForm,
  type BirthDraft,
} from '@/lib/profileValidation'

function validBirthDraft(overrides: Partial<BirthDraft> = {}): BirthDraft {
  return {
    ...createBirthDraft(),
    year: '1990',
    month: '5',
    day: '15',
    timeAccuracy: 'exact',
    time: '08:30',
    timezone: 'Asia/Shanghai',
    country: '中国',
    province: '上海',
    city: '上海',
    placeName: '合成地点',
    timezoneConfirmed: true,
    ...overrides,
  }
}

describe('profile and birth validation', () => {
  it('never fills an unknown or approximate time with a fabricated clock value', () => {
    const draft = validBirthDraft({ timeAccuracy: 'unknown', time: '12:00', rangeStart: '01:00', rangeEnd: '02:00', shichen: '子' })
    const payload = validateBirthForm(draft).payload
    expect(payload).not.toBeNull()
    if (payload === null) return
    expect(payload.calendar.timeAccuracy).toBe('unknown')
    expect(payload.calendar.time).toBe('')
    expect(payload.calendar.rangeStart).toBe('')
    expect(payload.calendar.rangeEnd).toBe('')
    expect(payload.calendar.shichen).toBe('')
  })

  it('builds only the fields relevant to the selected time accuracy', () => {
    const range = buildCalendarInput(
      validBirthDraft({ timeAccuracy: 'range', time: '08:30', rangeStart: '08:00', rangeEnd: '10:00' }),
    )
    expect(range.time).toBe('')
    expect(range.rangeStart).toBe('08:00')
    expect(range.rangeEnd).toBe('10:00')
    expect(range.shichen).toBe('')

    const shichen = buildCalendarInput(
      validBirthDraft({ timeAccuracy: 'shichen', time: '08:30', rangeStart: '08:00', rangeEnd: '10:00', shichen: '辰' }),
    )
    expect(shichen.time).toBe('')
    expect(shichen.rangeStart).toBe('')
    expect(shichen.rangeEnd).toBe('')
    expect(shichen.shichen).toBe('辰')
  })

  it('requires exact and approximate clock input but no clock for unknown', () => {
    const exact = validateBirthCalendar(validBirthDraft({ time: '' }))
    expect(exact.ok).toBe(false)
    expect(exact.errors.time).toContain('出生时间')

    expect(validateBirthCalendar(validBirthDraft({ timeAccuracy: 'approximate', time: '' })).ok).toBe(false)
    expect(validateBirthCalendar(validBirthDraft({ timeAccuracy: 'unknown', time: '' })).ok).toBe(true)
  })

  it('validates Gregorian dates, lunar day bounds, time ranges and timezones', () => {
    expect(validateBirthCalendar(validBirthDraft({ year: '2024', month: '2', day: '30' })).errors.date).toContain('没有')
    expect(validateBirthCalendar(validBirthDraft({ year: '2024', month: '2', day: '29' })).errors.date).toBe('')
    expect(validateBirthCalendar(validBirthDraft({ calendarType: 'lunar', year: '2023', month: '2', day: '30' })).errors.date).toBe('')
    expect(validateBirthCalendar(validBirthDraft({ calendarType: 'lunar', year: '2023', month: '2', day: '31' })).errors.date).toContain('1 到 30')
    expect(validateBirthCalendar(validBirthDraft({ timeAccuracy: 'range', rangeStart: '10:00', rangeEnd: '08:00' })).errors.range).toContain('晚于')
    expect(validateBirthCalendar(validBirthDraft({ timezone: 'Mars/Olympus' })).errors.timezone).toContain('IANA')
    expect(validateBirthCalendar(validBirthDraft({ timezone: 'Local' })).errors.timezone).toContain('IANA')
    expect(validateBirthCalendar(validBirthDraft({ timezone: 'Asia/Shanghai' })).ok).toBe(true)
  })

  it('requires a coordinate pair within range and preserves the optional pair', () => {
    const missing = validateBirthForm(validBirthDraft({ latitude: '31.2', longitude: '' }))
    expect(missing.ok).toBe(false)
    expect(missing.errors.coordinates).toContain('同时填写')

    const outOfRange = validateBirthForm(validBirthDraft({ latitude: '91', longitude: '121' }))
    expect(outOfRange.ok).toBe(false)
    expect(outOfRange.errors.coordinates).toContain('-90 到 90')

    const valid = validateBirthForm(validBirthDraft({ latitude: '31.2304', longitude: '121.4737' }))
    expect(valid.ok).toBe(true)
    expect(valid.payload).not.toBeNull()
    if (valid.payload === null) return
    expect(valid.payload.latitude).toBe(31.2304)
    expect(valid.payload.longitude).toBe(121.4737)
    expect(valid.payload.calendar.time).toBe('08:30')
    expect(valid.payload.timezoneConfirmed).toBe(true)
  })

  it('validates metadata, trims values and validates share forms', () => {
    const draft = { ...createProfileMetaDraft(), displayName: '  林知远  ', notes: '  备注  ' }
    const meta = validateProfileMeta(draft)
    expect(meta.ok).toBe(true)
    expect(meta.values).toMatchObject({ displayName: '林知远', notes: '备注', relationship: 'self', gender: 'unspecified' })

    expect(validateProfileMeta({ ...draft, displayName: '   ' }).errors.displayName).toContain('请输入档案姓名')
    expect(validateShareForm('reader@example.test', 'view').ok).toBe(true)
    expect(validateShareForm('not-an-email', 'owner').ok).toBe(false)
  })

  it('detects a browser timezone and keeps empty errors for a fresh draft', () => {
    expect(detectBrowserTimezone()).not.toBe('')
    expect(Object.values(emptyBirthErrors()).every((message) => message === '')).toBe(true)
  })
})
