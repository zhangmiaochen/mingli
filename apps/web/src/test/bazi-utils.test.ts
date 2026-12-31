import { describe, expect, it } from 'vitest'

import type { BaziElementCounts } from '@/api/bazi'
import {
  ELEMENT_LABELS,
  SAMPLE_BAZI_FORM,
  baziFormToInput,
  branchYinYang,
  createSampleBaziForm,
  elementEntries,
  formatSignedSeconds,
  formatZonedDateTime,
  isSampleBaziForm,
  parseBaziLongitude,
  stemYinYang,
  tenGodDescription,
  timeBasisLabel,
  validateBaziForm,
  ziHourModeLabel,
} from '@/lib/bazi'

describe('BaZi form validation', () => {
  it('accepts the documented sample form and normalizes its input', () => {
    const form = createSampleBaziForm()
    expect(form).toEqual(SAMPLE_BAZI_FORM)
    expect(validateBaziForm(form)).toBe('')
    expect(isSampleBaziForm(form)).toBe(true)
    expect(baziFormToInput(form)).toEqual({
      date: '1990-05-15',
      time: '14:30',
      timezone: 'Asia/Shanghai',
      longitude: 121.47,
      ziHourMode: 'A',
      timeBasis: 'civil',
    })
    expect(parseBaziLongitude('  ')).toBeUndefined()
    expect(parseBaziLongitude('not-a-number')).toBeNaN()
  })

  it('reports invalid dates, clocks, modes and time bases', () => {
    const base = createSampleBaziForm()
    expect(validateBaziForm({ ...base, date: '2024-02-30' })).toContain('有效出生日期')
    expect(validateBaziForm({ ...base, date: '1899-12-31' })).toContain('1900-01-01')
    expect(validateBaziForm({ ...base, time: '24:01' })).toContain('有效的出生时间')
    expect(validateBaziForm({ ...base, timezone: '  ' })).toContain('IANA 时区')
    expect(validateBaziForm({ ...base, ziHourMode: 'D' as never })).toContain('A、B 或 C')
    expect(validateBaziForm({ ...base, timeBasis: 'unknown' as never })).toContain('民用时间')
  })

  it('requires a valid longitude for mean or true solar time', () => {
    const base = createSampleBaziForm()
    expect(validateBaziForm({ ...base, timeBasis: 'true_solar', longitude: '' })).toContain('必须填写出生地经度')
    expect(validateBaziForm({ ...base, timeBasis: 'mean_solar', longitude: '121.47' })).toBe('')
    expect(validateBaziForm({ ...base, timeBasis: 'true_solar', longitude: '181' })).toContain('-180 至 180')
    expect(validateBaziForm({ ...base, timeBasis: 'true_solar', longitude: 'abc' })).toContain('-180 至 180')
    expect(validateBaziForm({ ...base, timeBasis: 'civil', longitude: '' })).toBe('')
  })

  it('omits an empty longitude from the API payload', () => {
    const form = { ...createSampleBaziForm(), timeBasis: 'civil' as const, longitude: '' }
    expect(baziFormToInput(form)).not.toHaveProperty('longitude')
  })
})

describe('BaZi labels and formatting', () => {
  it('formats signed correction values without losing the sign', () => {
    expect(formatSignedSeconds(0)).toBe('0 秒')
    expect(formatSignedSeconds(2784)).toBe('+46 分 24 秒')
    expect(formatSignedSeconds(-8581)).toBe('-2 时 23 分 1 秒')
    expect(formatSignedSeconds(45)).toBe('+45 秒')
    expect(formatSignedSeconds(-30)).toBe('-30 秒')
  })

  it('formats zoned timestamps without converting them to the browser timezone', () => {
    expect(formatZonedDateTime('2024-02-04T16:27:07+08:00')).toBe('2024-02-04 16:27:07 (UTC+08:00)')
    expect(formatZonedDateTime('1990-05-15T05:30:00Z')).toBe('1990-05-15 05:30:00 UTC')
    expect(formatZonedDateTime('1990-05-15T14:30:00+09:00')).toBe('1990-05-15 14:30:00 (UTC+09:00)')
  })

  it('maps the five elements and the yin-yang labels', () => {
    const counts: BaziElementCounts = { wood: 2, fire: 5, earth: 6, metal: 4, water: 1 }
    expect(elementEntries(counts)).toEqual([
      { key: 'wood', label: '木', value: 2 },
      { key: 'fire', label: '火', value: 5 },
      { key: 'earth', label: '土', value: 6 },
      { key: 'metal', label: '金', value: 4 },
      { key: 'water', label: '水', value: 1 },
    ])
    expect(ELEMENT_LABELS.wood).toBe('木')
    expect(stemYinYang('庚')).toBe('阳')
    expect(stemYinYang('辛')).toBe('阴')
    expect(branchYinYang('子')).toBe('阳')
    expect(branchYinYang('未')).toBe('阴')
  })

  it('includes readable mode, time-basis and ten-god explanations', () => {
    expect(timeBasisLabel('true_solar')).toBe('真太阳时')
    expect(timeBasisLabel('mean_solar')).toBe('平太阳时')
    expect(ziHourModeLabel('B')).toContain('午夜换日（当日干）')
    expect(tenGodDescription('七杀')).toContain('克日主')
    expect(tenGodDescription('未知十神')).toContain('十神')
  })
})
