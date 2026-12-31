import { ApiError, apiRequest } from './http'

export interface AlmanacSource {
  name: string
  url: string
  license: string
  commit: string
  conversion: string
}

export interface AlmanacRange {
  from: string
  to: string
  days: number
}

export interface AlmanacLunar {
  year: number
  yearGanzhi: string
  zodiac: string
  month: number
  day: number
  isLeapMonth: boolean
  monthName: string
  dayName: string
}

export interface AlmanacDayGanzhi {
  full: string
  nayin: string
}

export interface AlmanacSolarTerm {
  name: string
  nextName: string
  nextDate: string
}

export interface AlmanacTwelveOfficer {
  name: string
  god: string
  isYellowRoad: boolean
}

export interface AlmanacMoonPhase {
  name: string
  desc: string
}

export interface AlmanacDay {
  date: string
  weekDay: string
  lunar: AlmanacLunar
  dayGanzhi: AlmanacDayGanzhi
  monthGanzhi: { full: string }
  solarTerm: AlmanacSolarTerm
  season: string
  zodiacClash: string
  clashDirection: string
  clashDetail: string
  clashYearGanzhi: string
  twelveOfficer: AlmanacTwelveOfficer
  twentyEightMansion: string
  nineStar: string
  pengTaboo: string
  auspicious: string[]
  inauspicious: string[]
  goodGods: string[]
  badGods: string[]
  auspiciousHours: string[]
  inauspiciousHours: string[]
  hourGanzhi: Record<string, string>
  luckyDirection: Record<string, string>
  fetalGod: string
  todayLevel: number
  todayLevelName: string
  isYellowRoad: boolean
  luckyColors: string[]
  unluckyColors: string[]
  luckyNumbers: string[]
  unluckyNumbers: string[]
  westernZodiac: string
  moonPhase: AlmanacMoonPhase
}

export interface AlmanacCalendar {
  solarDate: { year: number; month: number; day: number }
  lunarDate: { year: number; month: number; day: number; isLeapMonth: boolean }
  ganZhi: { year: string; month: string; day: string; basis: string }
  warnings: string[]
}

export interface AlmanacDayResponse {
  date: string
  available: boolean
  status: 'reference-preview'
  schemaVersion: string
  source: AlmanacSource
  range: AlmanacRange
  notice: string
  calendarNotice: string
  unavailableReason: string
  calendar: AlmanacCalendar
  almanac: AlmanacDay | null
}

function invalidResponse(): never {
  throw new ApiError({ status: 0, code: 'invalid_response', message: '服务返回的数据格式异常，请稍后重试' })
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function requireString(value: unknown): string {
  if (typeof value !== 'string') {
    invalidResponse()
  }
  return value
}

function optionalString(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function requireNumber(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    invalidResponse()
  }
  return value
}

function requireBoolean(value: unknown): boolean {
  if (typeof value !== 'boolean') {
    invalidResponse()
  }
  return value
}

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== 'string')) {
    invalidResponse()
  }
  return value as string[]
}

function stringMap(value: unknown): Record<string, string> {
  if (!isRecord(value) || Object.values(value).some((item) => typeof item !== 'string')) {
    invalidResponse()
  }
  return value as Record<string, string>
}

function parseSource(value: unknown): AlmanacSource {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    name: requireString(value.name),
    url: optionalString(value.url),
    license: requireString(value.license),
    commit: optionalString(value.commit),
    conversion: optionalString(value.conversion),
  }
}

function parseRange(value: unknown): AlmanacRange {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    from: requireString(value.from),
    to: requireString(value.to),
    days: requireNumber(value.days),
  }
}

function parseCalendar(value: unknown): AlmanacCalendar {
  if (!isRecord(value) || !isRecord(value.solarDate) || !isRecord(value.lunarDate) || !isRecord(value.ganZhi)) {
    invalidResponse()
  }
  const solar = value.solarDate
  const lunar = value.lunarDate
  const ganZhi = value.ganZhi
  return {
    solarDate: {
      year: requireNumber(solar.year),
      month: requireNumber(solar.month),
      day: requireNumber(solar.day),
    },
    lunarDate: {
      year: requireNumber(lunar.year),
      month: requireNumber(lunar.month),
      day: requireNumber(lunar.day),
      isLeapMonth: requireBoolean(lunar.isLeapMonth),
    },
    ganZhi: {
      year: requireString(ganZhi.year),
      month: requireString(ganZhi.month),
      day: requireString(ganZhi.day),
      basis: optionalString(ganZhi.basis),
    },
    warnings: stringArray(value.warnings),
  }
}

function parseLunar(value: unknown): AlmanacLunar {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    year: requireNumber(value.year),
    yearGanzhi: requireString(value.yearGanzhi),
    zodiac: requireString(value.zodiac),
    month: requireNumber(value.month),
    day: requireNumber(value.day),
    isLeapMonth: requireBoolean(value.isLeapMonth),
    monthName: requireString(value.monthName),
    dayName: requireString(value.dayName),
  }
}

function parseDay(value: unknown): AlmanacDay {
  if (
    !isRecord(value) ||
    !isRecord(value.lunar) ||
    !isRecord(value.dayGanzhi) ||
    !isRecord(value.monthGanzhi) ||
    !isRecord(value.solarTerm) ||
    !isRecord(value.twelveOfficer) ||
    !isRecord(value.moonPhase)
  ) {
    invalidResponse()
  }
  const lunar = parseLunar(value.lunar)
  const moonPhase = value.moonPhase
  return {
    date: requireString(value.date),
    weekDay: requireString(value.weekDay),
    lunar,
    dayGanzhi: {
      full: requireString(value.dayGanzhi.full),
      nayin: requireString(value.dayGanzhi.nayin),
    },
    monthGanzhi: { full: requireString(value.monthGanzhi.full) },
    solarTerm: {
      name: requireString(value.solarTerm.name),
      nextName: requireString(value.solarTerm.nextName),
      nextDate: requireString(value.solarTerm.nextDate),
    },
    season: optionalString(value.season),
    zodiacClash: requireString(value.zodiacClash),
    clashDirection: requireString(value.clashDirection),
    clashDetail: requireString(value.clashDetail),
    clashYearGanzhi: optionalString(value.clashYearGanzhi),
    twelveOfficer: {
      name: requireString(value.twelveOfficer.name),
      god: requireString(value.twelveOfficer.god),
      isYellowRoad: requireBoolean(value.twelveOfficer.isYellowRoad),
    },
    twentyEightMansion: optionalString(value.twentyEightMansion),
    nineStar: optionalString(value.nineStar),
    pengTaboo: optionalString(value.pengTaboo),
    auspicious: stringArray(value.auspicious),
    inauspicious: stringArray(value.inauspicious),
    goodGods: stringArray(value.goodGods),
    badGods: stringArray(value.badGods),
    auspiciousHours: stringArray(value.auspiciousHours),
    inauspiciousHours: stringArray(value.inauspiciousHours),
    hourGanzhi: stringMap(value.hourGanzhi),
    luckyDirection: stringMap(value.luckyDirection),
    fetalGod: optionalString(value.fetalGod),
    todayLevel: requireNumber(value.todayLevel),
    todayLevelName: optionalString(value.todayLevelName),
    isYellowRoad: requireBoolean(value.isYellowRoad),
    luckyColors: stringArray(value.luckyColors),
    unluckyColors: stringArray(value.unluckyColors),
    luckyNumbers: stringArray(value.luckyNumbers),
    unluckyNumbers: stringArray(value.unluckyNumbers),
    westernZodiac: optionalString(value.westernZodiac),
    moonPhase: {
      name: requireString(moonPhase.name),
      desc: optionalString(moonPhase.desc),
    },
  }
}

function parseDayResponse(value: unknown): AlmanacDayResponse {
  if (
    !isRecord(value) ||
    !isRecord(value.source) ||
    !isRecord(value.range) ||
    !isRecord(value.calendar) ||
    (value.almanac !== null && !isRecord(value.almanac))
  ) {
    invalidResponse()
  }
  const available = requireBoolean(value.available)
  const almanac = value.almanac === null ? null : parseDay(value.almanac)
  if (available !== (almanac !== null)) {
    invalidResponse()
  }
  const response: AlmanacDayResponse = {
    date: requireString(value.date),
    available,
    status: 'reference-preview',
    schemaVersion: requireString(value.schemaVersion),
    source: parseSource(value.source),
    range: parseRange(value.range),
    notice: requireString(value.notice),
    calendarNotice: requireString(value.calendarNotice),
    unavailableReason: optionalString(value.unavailableReason),
    calendar: parseCalendar(value.calendar),
    almanac,
  }
  if (value.status !== response.status || response.source.license !== 'MIT') {
    invalidResponse()
  }
  if (response.range.from === '' || response.range.to === '' || response.range.from > response.range.to) {
    invalidResponse()
  }
  if (almanac !== null && almanac.date !== response.date) {
    invalidResponse()
  }
  return response
}

export async function fetchAlmanacDay(date: string): Promise<AlmanacDayResponse> {
  return parseDayResponse(await apiRequest<unknown>(`/almanac/day?date=${encodeURIComponent(date)}`))
}
