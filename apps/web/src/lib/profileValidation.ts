import type {
  BirthInfoPayload,
  CalendarInput,
  CalendarType,
  CreateProfileInput,
  Profile,
  ProfileGender,
  ProfilePatch,
  ProfileRelationship,
  ShareAccess,
  TimeAccuracy,
} from '@mingli/contracts'

import { countCharacters } from './validation'

export const PROFILE_NAME_MAX = 80
export const PROFILE_NOTES_MAX = 1000
export const PROFILE_PLACE_MAX = 120
export const PROFILE_EMAIL_MAX = 254

// ------------------------------------------------------------------ options

export interface ChoiceOption<T extends string> {
  value: T
  label: string
  hint?: string
}

export const relationshipOptions: readonly ChoiceOption<ProfileRelationship>[] = [
  { value: 'self', label: '本人' },
  { value: 'partner', label: '伴侣' },
  { value: 'child', label: '子女' },
  { value: 'parent', label: '父母' },
  { value: 'sibling', label: '兄弟姐妹' },
  { value: 'friend', label: '朋友' },
  { value: 'other', label: '其他' },
]

export const genderOptions: readonly ChoiceOption<ProfileGender>[] = [
  { value: 'unspecified', label: '未指定 / 不愿透露' },
  { value: 'female', label: '女' },
  { value: 'male', label: '男' },
  { value: 'other', label: '其他' },
]

export const shareAccessOptions: readonly ChoiceOption<ShareAccess>[] = [
  { value: 'view', label: '仅查看' },
  { value: 'edit', label: '可编辑' },
]

export const timeAccuracyOptions: readonly ChoiceOption<TimeAccuracy>[] = [
  { value: 'exact', label: '精确', hint: '知道具体时刻' },
  { value: 'approximate', label: '约数', hint: '大约几点' },
  { value: 'shichen', label: '仅时辰', hint: '只知道时辰' },
  { value: 'range', label: '时间范围', hint: '知道起止时段' },
  { value: 'unknown', label: '未知', hint: '不知道出生时间' },
]

export const ACCURACY_HINTS: Record<TimeAccuracy, string> = {
  exact: '已知具体时刻：将生成 UTC、时区偏移、夏令时判定与时柱干支。',
  approximate: '大约几点：只作为参考，不生成 UTC、夏令时判定或时柱干支。',
  shichen: '只知道时辰：不换算为默认钟点，也不生成 UTC 或时柱干支。',
  range: '只知道起止时段：不折算为单一时刻，也不生成 UTC 或时柱干支。',
  unknown: '完全未知：不会默认成 12:00 或其他时刻，不生成 UTC、时柱与夏令时判定。',
}

export const shichenOptions: readonly { value: string; label: string; range: string }[] = [
  { value: '子', label: '子时', range: '23:00–00:59' },
  { value: '丑', label: '丑时', range: '01:00–02:59' },
  { value: '寅', label: '寅时', range: '03:00–04:59' },
  { value: '卯', label: '卯时', range: '05:00–06:59' },
  { value: '辰', label: '辰时', range: '07:00–08:59' },
  { value: '巳', label: '巳时', range: '09:00–10:59' },
  { value: '午', label: '午时', range: '11:00–12:59' },
  { value: '未', label: '未时', range: '13:00–14:59' },
  { value: '申', label: '申时', range: '15:00–16:59' },
  { value: '酉', label: '酉时', range: '17:00–18:59' },
  { value: '戌', label: '戌时', range: '19:00–20:59' },
  { value: '亥', label: '亥时', range: '21:00–22:59' },
]

/** Suggestions for the editable timezone field; any IANA zone can be typed manually. */
export const commonTimezones: readonly string[] = [
  'Asia/Shanghai',
  'Asia/Hong_Kong',
  'Asia/Taipei',
  'Asia/Macau',
  'Asia/Tokyo',
  'Asia/Seoul',
  'Asia/Singapore',
  'Asia/Kuala_Lumpur',
  'Asia/Bangkok',
  'Asia/Kolkata',
  'Asia/Dubai',
  'Europe/London',
  'Europe/Paris',
  'Europe/Berlin',
  'Europe/Moscow',
  'America/New_York',
  'America/Chicago',
  'America/Denver',
  'America/Los_Angeles',
  'America/Toronto',
  'America/Vancouver',
  'Australia/Sydney',
  'Pacific/Auckland',
  'UTC',
]

export const calendarTypeOptions: readonly ChoiceOption<CalendarType>[] = [
  { value: 'gregorian', label: '公历' },
  { value: 'lunar', label: '农历' },
]

// ------------------------------------------------------------ metadata form

export type ProfileMetaField = 'displayName' | 'relationship' | 'gender' | 'notes'
export type ProfileMetaErrors = Record<ProfileMetaField, string>

export interface ProfileMetaDraft {
  displayName: string
  relationship: ProfileRelationship
  gender: ProfileGender
  notes: string
}

export interface ProfileMetaValues {
  displayName: string
  relationship: ProfileRelationship
  gender: ProfileGender
  notes: string
}

export function emptyProfileMetaErrors(): ProfileMetaErrors {
  return { displayName: '', relationship: '', gender: '', notes: '' }
}

export function createProfileMetaDraft(): ProfileMetaDraft {
  return { displayName: '', relationship: 'self', gender: 'unspecified', notes: '' }
}

export function profileMetaFromProfile(
  profile: Pick<Profile, 'displayName' | 'relationship' | 'gender' | 'notes'>,
): ProfileMetaDraft {
  return {
    displayName: profile.displayName,
    relationship: profile.relationship,
    gender: profile.gender,
    notes: profile.notes,
  }
}

export function validateProfileMeta(draft: ProfileMetaDraft): {
  ok: boolean
  values: ProfileMetaValues | null
  errors: ProfileMetaErrors
} {
  const errors = emptyProfileMetaErrors()
  const displayName = draft.displayName.trim()
  const notes = draft.notes.trim()

  if (displayName === '') {
    errors.displayName = '请输入档案姓名。'
  } else if (countCharacters(displayName) > PROFILE_NAME_MAX) {
    errors.displayName = `姓名不能超过 ${PROFILE_NAME_MAX} 个字符（当前 ${countCharacters(displayName)} 个）。`
  }
  if (!relationshipOptions.some((option) => option.value === draft.relationship)) {
    errors.relationship = '请选择有效的关系类型。'
  }
  if (!genderOptions.some((option) => option.value === draft.gender)) {
    errors.gender = '请选择有效的性别选项。'
  }
  if (countCharacters(notes) > PROFILE_NOTES_MAX) {
    errors.notes = `备注不能超过 ${PROFILE_NOTES_MAX} 个字符（当前 ${countCharacters(notes)} 个）。`
  }

  if (Object.values(errors).some((message) => message !== '')) {
    return { ok: false, values: null, errors }
  }
  return {
    ok: true,
    values: { displayName, relationship: draft.relationship, gender: draft.gender, notes },
    errors,
  }
}

export function toCreateProfileInput(values: ProfileMetaValues, birth: BirthInfoPayload): CreateProfileInput {
  return {
    displayName: values.displayName,
    relationship: values.relationship,
    gender: values.gender,
    notes: values.notes,
    birth,
  }
}

/** PATCH only carries the four profile fields — birth information is never overwritten here. */
export function toProfilePatch(values: ProfileMetaValues): ProfilePatch {
  return {
    displayName: values.displayName,
    relationship: values.relationship,
    gender: values.gender,
    notes: values.notes,
  }
}

/** Best-effort mapping of backend validation text to a profile field; the top-level alert always shows the message too. */
export function profileFieldForServerMessage(message: string): ProfileMetaField | null {
  if (/档案名称|姓名/.test(message)) {
    return 'displayName'
  }
  if (/关系类型/.test(message)) {
    return 'relationship'
  }
  if (/性别/.test(message)) {
    return 'gender'
  }
  if (/备注/.test(message)) {
    return 'notes'
  }
  return null
}

// --------------------------------------------------------------- birth form

export type BirthFieldKey =
  | 'date'
  | 'time'
  | 'range'
  | 'shichen'
  | 'timezone'
  | 'country'
  | 'province'
  | 'city'
  | 'placeName'
  | 'coordinates'
  | 'coordinateSource'

export type BirthErrors = Record<BirthFieldKey, string>
export type BirthServerErrors = Partial<Record<BirthFieldKey, string>>

export interface BirthDraft {
  calendarType: CalendarType
  year: string
  month: string
  day: string
  isLeapMonth: boolean
  timeAccuracy: TimeAccuracy
  time: string
  rangeStart: string
  rangeEnd: string
  shichen: string
  timezone: string
  country: string
  province: string
  city: string
  placeName: string
  latitude: string
  longitude: string
  coordinateSource: string
  timezoneConfirmed: boolean
}

export interface BirthCalendarValidation {
  ok: boolean
  input: CalendarInput | null
  errors: BirthErrors
}

export interface BirthValidation {
  ok: boolean
  payload: BirthInfoPayload | null
  errors: BirthErrors
}

export function emptyBirthErrors(): BirthErrors {
  return {
    date: '',
    time: '',
    range: '',
    shichen: '',
    timezone: '',
    country: '',
    province: '',
    city: '',
    placeName: '',
    coordinates: '',
    coordinateSource: '',
  }
}

export function detectBrowserTimezone(): string {
  try {
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone
    if (typeof zone === 'string' && zone.trim() !== '' && zone !== 'Etc/Unknown') {
      return zone
    }
  } catch {
    // fall through to the default below
  }
  return 'Asia/Shanghai'
}

/** Empty draft: date and clock fields stay empty on purpose — nothing is filled with a fake default time. */
export function createBirthDraft(): BirthDraft {
  return {
    calendarType: 'gregorian',
    year: '',
    month: '',
    day: '',
    isLeapMonth: false,
    timeAccuracy: 'exact',
    time: '',
    rangeStart: '',
    rangeEnd: '',
    shichen: '',
    timezone: detectBrowserTimezone(),
    country: '',
    province: '',
    city: '',
    placeName: '',
    latitude: '',
    longitude: '',
    coordinateSource: '',
    timezoneConfirmed: false,
  }
}

export function birthDraftFromPayload(payload: BirthInfoPayload): BirthDraft {
  const calendar = payload.calendar
  return {
    calendarType: calendar.calendarType,
    year: String(calendar.year),
    month: String(calendar.month),
    day: String(calendar.day),
    isLeapMonth: calendar.isLeapMonth,
    timeAccuracy: calendar.timeAccuracy,
    time: calendar.time,
    rangeStart: calendar.rangeStart,
    rangeEnd: calendar.rangeEnd,
    shichen: calendar.shichen,
    timezone: calendar.timezone,
    country: payload.country,
    province: payload.province,
    city: payload.city,
    placeName: payload.placeName,
    latitude: payload.latitude === null ? '' : String(payload.latitude),
    longitude: payload.longitude === null ? '' : String(payload.longitude),
    coordinateSource: payload.coordinateSource,
    timezoneConfirmed: payload.timezoneConfirmed,
  }
}

function integerOrZero(raw: string): number {
  const trimmed = raw.trim()
  return /^\d+$/.test(trimmed) ? Number(trimmed) : 0
}

/**
 * Builds the exact payload for the selected accuracy. Fields that do not apply
 * are always empty strings, so a stale clock value can never leak into a
 * "range" / "shichen" / "unknown" submission.
 */
export function buildCalendarInput(draft: BirthDraft): CalendarInput {
  const accuracy = draft.timeAccuracy
  return {
    calendarType: draft.calendarType,
    year: integerOrZero(draft.year),
    month: integerOrZero(draft.month),
    day: integerOrZero(draft.day),
    isLeapMonth: draft.calendarType === 'lunar' ? draft.isLeapMonth : false,
    timeAccuracy: accuracy,
    time: accuracy === 'exact' || accuracy === 'approximate' ? draft.time.trim() : '',
    rangeStart: accuracy === 'range' ? draft.rangeStart.trim() : '',
    rangeEnd: accuracy === 'range' ? draft.rangeEnd.trim() : '',
    shichen: accuracy === 'shichen' ? draft.shichen.trim() : '',
    timezone: draft.timezone.trim(),
  }
}

const CLOCK_PATTERN = /^([01]\d|2[0-3]):([0-5]\d)(?::([0-5]\d))?$/
const DECIMAL_PATTERN = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/
const TIMEZONE_PATTERN = /^[A-Za-z][A-Za-z0-9_+\-/]*$/

export function isValidClock(value: string): boolean {
  return CLOCK_PATTERN.test(value.trim())
}

/** Seconds since midnight; callers validate the clock format first. */
export function clockSeconds(value: string): number {
  const match = CLOCK_PATTERN.exec(value.trim())
  if (match === null) {
    return Number.NaN
  }
  const hours = Number(match[1])
  const minutes = Number(match[2])
  const seconds = match[3] === undefined ? 0 : Number(match[3])
  return hours * 3600 + minutes * 60 + seconds
}

export function isLeapYear(year: number): boolean {
  return (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0
}

export function daysInGregorianMonth(year: number, month: number): number {
  const days = [31, isLeapYear(year) ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]
  return days[month - 1] ?? 0
}

/**
 * Best-effort IANA check. Go's time.LoadLocation is authoritative; this catches
 * typos before a request while accepting every zone the browser knows.
 */
export function isValidTimeZone(value: string): boolean {
  const zone = value.trim()
  if (zone === '' || /^local$/i.test(zone) || !TIMEZONE_PATTERN.test(zone)) {
    return false
  }
  try {
    new Intl.DateTimeFormat('en-US', { timeZone: zone }).format(new Date())
    return true
  } catch {
    return false
  }
}

function parseIntegerPart(raw: string): number | null {
  const trimmed = raw.trim()
  if (!/^\d+$/.test(trimmed)) {
    return null
  }
  const value = Number(trimmed)
  return Number.isSafeInteger(value) ? value : null
}

/** Validates only the calendar portion (used by the preview button and merged into the full form check). */
export function validateBirthCalendar(draft: BirthDraft): BirthCalendarValidation {
  const errors = emptyBirthErrors()

  // Date
  const calendarTypeValid = draft.calendarType === 'gregorian' || draft.calendarType === 'lunar'
  if (!calendarTypeValid) {
    errors.date = '历法类型无效，请选择公历或农历。'
  }
  const year = parseIntegerPart(draft.year)
  const month = parseIntegerPart(draft.month)
  const day = parseIntegerPart(draft.day)
  if (calendarTypeValid) {
    if (year === null || month === null || day === null) {
      errors.date = '请填写完整的出生日期（年、月、日需为整数）。'
    } else if (year < 1 || year > 9999) {
      errors.date = '出生年份需在 1 到 9999 之间。'
    } else if (month < 1 || month > 12) {
      errors.date = '出生月份需在 1 到 12 之间。'
    } else if (draft.calendarType === 'gregorian') {
      const maxDay = daysInGregorianMonth(year, month)
      if (day < 1 || day > maxDay) {
        errors.date = `公历 ${year} 年 ${month} 月没有 ${day} 日，请检查日期。`
      }
    } else if (day < 1 || day > 30) {
      errors.date = '农历日期日需在 1 到 30 之间。'
    }
  }

  // Time accuracy driven fields
  const time = draft.time.trim()
  const rangeStart = draft.rangeStart.trim()
  const rangeEnd = draft.rangeEnd.trim()
  const shichen = draft.shichen.trim()

  if (draft.timeAccuracy === 'exact' || draft.timeAccuracy === 'approximate') {
    if (time === '') {
      errors.time = draft.timeAccuracy === 'exact' ? '请输入出生时间。' : '请输入约数时间（例如 08:30）。'
    } else if (!isValidClock(time)) {
      errors.time = '时间格式需为 HH:MM 或 HH:MM:SS，例如 08:30。'
    }
  } else if (draft.timeAccuracy === 'range') {
    if (rangeStart === '' || rangeEnd === '') {
      errors.range = '请填写时间范围的开始和结束时间。'
    } else if (!isValidClock(rangeStart) || !isValidClock(rangeEnd)) {
      errors.range = '时间格式需为 HH:MM 或 HH:MM:SS，例如 08:00 与 10:00。'
    } else if (clockSeconds(rangeStart) >= clockSeconds(rangeEnd)) {
      errors.range = '结束时间必须晚于开始时间。'
    }
  } else if (draft.timeAccuracy === 'shichen') {
    if (!shichenOptions.some((option) => option.value === shichen)) {
      errors.shichen = '请选择出生时辰。'
    }
  }
  // 'unknown' intentionally requires no time fields.

  // Timezone (required and editable)
  const timezone = draft.timezone.trim()
  if (timezone === '') {
    errors.timezone = '请填写 IANA 时区，例如 Asia/Shanghai。'
  } else if (!isValidTimeZone(timezone)) {
    errors.timezone = '无法识别该 IANA 时区，请检查拼写（例如 Asia/Shanghai）。'
  }

  const calendarKeys: BirthFieldKey[] = ['date', 'time', 'range', 'shichen', 'timezone']
  const ok = calendarKeys.every((key) => errors[key] === '')
  return { ok, input: ok ? buildCalendarInput(draft) : null, errors }
}

function parseCoordinate(raw: string): number | null {
  const trimmed = raw.trim()
  if (trimmed === '' || !DECIMAL_PATTERN.test(trimmed)) {
    return null
  }
  const value = Number(trimmed)
  return Number.isFinite(value) ? value : null
}

/** Full birth validation: calendar + place lengths + optional coordinate pair. */
export function validateBirthForm(draft: BirthDraft): BirthValidation {
  const calendarResult = validateBirthCalendar(draft)
  const errors = calendarResult.errors

  const country = draft.country.trim()
  const province = draft.province.trim()
  const city = draft.city.trim()
  const placeName = draft.placeName.trim()
  const coordinateSource = draft.coordinateSource.trim()

  const lengthChecks: Array<{ key: BirthFieldKey; label: string; value: string; max: number }> = [
    { key: 'country', label: '国家', value: country, max: PROFILE_PLACE_MAX },
    { key: 'province', label: '省份', value: province, max: PROFILE_PLACE_MAX },
    { key: 'city', label: '城市', value: city, max: PROFILE_PLACE_MAX },
    { key: 'placeName', label: '地点名称', value: placeName, max: PROFILE_PLACE_MAX },
    { key: 'coordinateSource', label: '坐标来源', value: coordinateSource, max: PROFILE_PLACE_MAX },
  ]
  for (const check of lengthChecks) {
    if (countCharacters(check.value) > check.max) {
      errors[check.key] = `${check.label}不能超过 ${check.max} 个字符（当前 ${countCharacters(check.value)} 个）。`
    }
  }

  const latitudeRaw = draft.latitude.trim()
  const longitudeRaw = draft.longitude.trim()
  let latitude: number | null = null
  let longitude: number | null = null

  if (latitudeRaw === '' && longitudeRaw === '') {
    latitude = null
    longitude = null
  } else if (latitudeRaw === '' || longitudeRaw === '') {
    errors.coordinates = '纬度与经度必须同时填写，或同时留空。'
  } else {
    const parsedLat = parseCoordinate(latitudeRaw)
    const parsedLon = parseCoordinate(longitudeRaw)
    if (parsedLat === null || parsedLon === null) {
      errors.coordinates = '纬度与经度需为十进制数字，例如 31.2304 与 121.4737。'
    } else if (parsedLat < -90 || parsedLat > 90) {
      errors.coordinates = '纬度需在 -90 到 90 之间。'
    } else if (parsedLon < -180 || parsedLon > 180) {
      errors.coordinates = '经度需在 -180 到 180 之间。'
    } else {
      latitude = parsedLat
      longitude = parsedLon
    }
  }

  const ok = Object.values(errors).every((message) => message === '')
  if (!ok || calendarResult.input === null) {
    return { ok: false, payload: null, errors }
  }

  return {
    ok: true,
    payload: {
      calendar: calendarResult.input,
      country,
      province,
      city,
      placeName,
      latitude,
      longitude,
      coordinateSource,
      timezoneConfirmed: draft.timezoneConfirmed,
    },
    errors,
  }
}

/**
 * Backend validation text → birth field. The view always also shows the full
 * server message at the top; this only decides where to anchor the hint.
 */
export function birthFieldForServerMessage(message: string): BirthFieldKey | null {
  if (/当地时间|时间格式|出生时间未知|精确或约数|时间准确度/.test(message)) {
    return 'time'
  }
  if (/闰月|日期|年份/.test(message)) {
    return 'date'
  }
  if (/时间范围/.test(message)) {
    return 'range'
  }
  if (/时辰/.test(message)) {
    return 'shichen'
  }
  if (/时区|IANA/.test(message)) {
    return 'timezone'
  }
  if (/经纬度|纬度|经度/.test(message)) {
    return 'coordinates'
  }
  if (/国家/.test(message)) {
    return 'country'
  }
  if (/省份/.test(message)) {
    return 'province'
  }
  if (/城市/.test(message)) {
    return 'city'
  }
  if (/地点/.test(message)) {
    return 'placeName'
  }
  if (/坐标来源/.test(message)) {
    return 'coordinateSource'
  }
  return null
}

// ------------------------------------------------------------------- shares

export interface ShareFormErrors {
  email: string
  access: string
}

export interface ShareFormValues {
  email: string
  access: ShareAccess
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function validateShareForm(rawEmail: string, rawAccess: string): {
  ok: boolean
  values: ShareFormValues | null
  errors: ShareFormErrors
} {
  const errors: ShareFormErrors = { email: '', access: '' }
  const email = rawEmail.trim()
  if (email === '') {
    errors.email = '请输入被分享用户的邮箱。'
  } else if (email.length > PROFILE_EMAIL_MAX || !EMAIL_PATTERN.test(email)) {
    errors.email = '请输入有效的邮箱地址，例如 name@example.com。'
  }

  let access: ShareAccess | null = null
  if (rawAccess === 'view' || rawAccess === 'edit') {
    access = rawAccess
  } else {
    errors.access = '请选择访问级别（仅查看或可编辑）。'
  }

  if (Object.values(errors).some((message) => message !== '') || access === null) {
    return { ok: false, values: null, errors }
  }
  return { ok: true, values: { email, access }, errors }
}

export function shareFieldForServerMessage(message: string): 'email' | 'access' | null {
  if (/分享权限|访问级别/.test(message)) {
    return 'access'
  }
  if (/邮箱|被分享|分享给档案所有者|所有者本人/.test(message)) {
    return 'email'
  }
  return null
}
