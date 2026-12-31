export const ALMANAC_MIN_DATE = '1900-01-01'
export const ALMANAC_MAX_DATE = '2100-12-31'

const ISO_DATE_PATTERN = /^(\d{4})-(\d{2})-(\d{2})$/
const WEEKDAYS = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六'] as const
const LUNAR_MONTHS = ['正月', '二月', '三月', '四月', '五月', '六月', '七月', '八月', '九月', '十月', '冬月', '腊月'] as const
const LUNAR_DAYS = [
  '初一', '初二', '初三', '初四', '初五', '初六', '初七', '初八', '初九', '初十',
  '十一', '十二', '十三', '十四', '十五', '十六', '十七', '十八', '十九', '二十',
  '廿一', '廿二', '廿三', '廿四', '廿五', '廿六', '廿七', '廿八', '廿九', '三十',
] as const

export interface LunarDateParts {
  year: number
  yearGanzhi?: string
  month: number
  day: number
  isLeapMonth: boolean
  monthName?: string
  dayName?: string
}

function toUtcDate(value: string): Date | null {
  const match = ISO_DATE_PATTERN.exec(value)
  if (match === null) {
    return null
  }
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const date = new Date(Date.UTC(year, month - 1, day))
  if (
    date.getUTCFullYear() !== year ||
    date.getUTCMonth() !== month - 1 ||
    date.getUTCDate() !== day
  ) {
    return null
  }
  return date
}

function requireUtcDate(value: string): Date {
  const date = toUtcDate(value)
  if (date === null) {
    throw new RangeError(`invalid ISO date: ${value}`)
  }
  return date
}

function formatUtcDate(date: Date): string {
  const year = String(date.getUTCFullYear()).padStart(4, '0')
  const month = String(date.getUTCMonth() + 1).padStart(2, '0')
  const day = String(date.getUTCDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function isIsoDate(value: string): boolean {
  return toUtcDate(value) !== null
}

/** Local civil date of the browser, in YYYY-MM-DD form. */
export function todayIsoDate(now: Date = new Date()): string {
  const year = String(now.getFullYear()).padStart(4, '0')
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function shiftIsoDate(value: string, offsetDays: number): string {
  const date = requireUtcDate(value)
  date.setUTCDate(date.getUTCDate() + offsetDays)
  return formatUtcDate(date)
}

export function clampIsoDate(value: string, min = ALMANAC_MIN_DATE, max = ALMANAC_MAX_DATE): string {
  if (!isIsoDate(value)) {
    return min
  }
  if (value < min) {
    return min
  }
  if (value > max) {
    return max
  }
  return value
}

export function formatGregorianDate(value: string): string {
  const date = requireUtcDate(value)
  return `${date.getUTCFullYear()}年${date.getUTCMonth() + 1}月${date.getUTCDate()}日`
}

export function weekdayLabel(value: string): string {
  const date = requireUtcDate(value)
  return WEEKDAYS[date.getUTCDay()] ?? ''
}

export function lunarDateLabel(parts: LunarDateParts): string {
  const yearLabel = parts.yearGanzhi ? `${parts.yearGanzhi}年` : `${parts.year}年`
  const monthLabel = parts.monthName
    ? parts.monthName.replace(/[大小]$/, '')
    : `${parts.isLeapMonth ? '闰' : ''}${LUNAR_MONTHS[parts.month - 1] ?? `${parts.month}月`}`
  const dayLabel = parts.dayName ?? LUNAR_DAYS[parts.day - 1] ?? `${parts.day}日`
  return `农历${yearLabel}${monthLabel}${dayLabel}`
}

export function hourDetail(hour: string, hourGanzhi: Record<string, string>): string {
  const ganzhi = hourGanzhi[hour]
  return ganzhi ? `${hour}时 · ${ganzhi}` : `${hour}时`
}

export function pengTabooLines(value: string): string[] {
  return value
    .split(/[,，;；]/)
    .map((line) => line.trim())
    .filter((line) => line !== '')
}
