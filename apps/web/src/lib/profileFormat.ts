import type {
  CalendarDate,
  CalendarInput,
  LunarDate,
  ProfileAccess,
  ProfileGender,
  ProfileRelationship,
  ShareAccess,
  TimeAccuracy,
} from '@mingli/contracts'

import { userInitial } from './format'

export const RELATIONSHIP_LABELS: Record<ProfileRelationship, string> = {
  self: '本人',
  partner: '伴侣',
  child: '子女',
  parent: '父母',
  sibling: '兄弟姐妹',
  friend: '朋友',
  other: '其他',
}

export const GENDER_LABELS: Record<ProfileGender, string> = {
  unspecified: '未指定',
  female: '女',
  male: '男',
  other: '其他',
}

export const ACCESS_LABELS: Record<ProfileAccess, string> = {
  owner: '所有者',
  edit: '可编辑',
  view: '仅查看',
}

export const SHARE_ACCESS_LABELS: Record<ShareAccess, string> = {
  view: '仅查看',
  edit: '可编辑',
}

export const ACCURACY_LABELS: Record<TimeAccuracy, string> = {
  exact: '精确',
  approximate: '约数',
  shichen: '仅时辰',
  range: '时间范围',
  unknown: '未知',
}

export const CALENDAR_TYPE_LABELS = {
  gregorian: '公历',
  lunar: '农历',
} as const

function pad2(value: number): string {
  return value < 10 ? `0${value}` : String(value)
}

/** "08:30:00" → "08:30"; seconds are kept only when non-zero. */
export function formatClockDisplay(value: string): string {
  const trimmed = value.trim()
  return /^\d{2}:\d{2}:00$/.test(trimmed) ? trimmed.slice(0, 5) : trimmed
}

export function formatGregorianDate(date: CalendarDate): string {
  return `${date.year} 年 ${date.month} 月 ${date.day} 日`
}

export function formatLunarDate(lunar: LunarDate, options: { markLeap?: boolean } = {}): string {
  const leap = lunar.isLeapMonth && options.markLeap !== false ? '（闰月）' : ''
  return `${lunar.year} 年 ${lunar.month} 月 ${lunar.day} 日${leap}`
}

/** "公历 1990-05-15" / "农历 1990-04-21（闰月）"; used in lists and version summaries. */
export function formatCalendarDate(input: CalendarInput, compact = false): string {
  if (input.calendarType === 'lunar') {
    if (compact) {
      return `农历 ${input.year}-${pad2(input.month)}-${pad2(input.day)}${input.isLeapMonth ? '（闰月）' : ''}`
    }
    return `农历 ${input.year} 年 ${input.month} 月 ${input.day} 日${input.isLeapMonth ? '（闰月）' : ''}`
  }
  if (compact) {
    return `公历 ${input.year}-${pad2(input.month)}-${pad2(input.day)}`
  }
  return `公历 ${input.year} 年 ${input.month} 月 ${input.day} 日`
}

/** A human summary that never promotes an uncertain input to an exact clock time. */
export function formatTimeSummary(input: CalendarInput): string {
  switch (input.timeAccuracy) {
    case 'exact':
      return formatClockDisplay(input.time) || '—'
    case 'approximate':
      return input.time.trim() === '' ? '约数时间' : `约 ${formatClockDisplay(input.time)}`
    case 'shichen':
      return input.shichen.trim() === '' ? '时辰未知' : `${input.shichen}时`
    case 'range':
      return input.rangeStart.trim() !== '' && input.rangeEnd.trim() !== ''
        ? `${formatClockDisplay(input.rangeStart)}–${formatClockDisplay(input.rangeEnd)}`
        : '时间范围'
    case 'unknown':
      return '未记录具体时间'
  }
}

export function formatUtcOffset(offsetSeconds: number): string {
  const sign = offsetSeconds < 0 ? '-' : '+'
  const total = Math.abs(Math.trunc(offsetSeconds))
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  return `UTC${sign}${pad2(hours)}:${pad2(minutes)}`
}

/** Julian day with up to 5 decimals, trailing zeros removed ("2460350.5"). */
export function formatJulianDay(value: number): string {
  if (!Number.isFinite(value)) {
    return '—'
  }
  return value.toFixed(5).replace(/\.?0+$/, '')
}

export function profileInitial(displayName: string): string {
  return userInitial({ displayName, email: '' })
}
