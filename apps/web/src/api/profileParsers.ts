import type {
  BirthInfo,
  BirthInfoPayload,
  CalendarConversion,
  CalendarDate,
  CalendarGanZhi,
  CalendarInput,
  CalendarInstant,
  CalendarProvenance,
  CalendarSolarTermOnDate,
  CalendarType,
  LunarDate,
  Paginated,
  Profile,
  ProfileAccess,
  ProfileDetail,
  ProfileGender,
  ProfileRelationship,
  ProfileShare,
  ShareAccess,
  TimeAccuracy,
} from '@mingli/contracts'

import { ApiError } from './http'

const INVALID_RESPONSE_MESSAGE = '服务返回的数据格式异常，请稍后重试'

function invalidResponse(): never {
  throw new ApiError({ status: 0, code: 'invalid_response', message: INVALID_RESPONSE_MESSAGE })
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

function requireNonEmptyString(value: unknown): string {
  const text = requireString(value)
  if (text === '') {
    invalidResponse()
  }
  return text
}

function requireNumber(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    invalidResponse()
  }
  return value
}

function requireInteger(value: unknown): number {
  const number = requireNumber(value)
  if (!Number.isInteger(number)) {
    invalidResponse()
  }
  return number
}

function requireBoolean(value: unknown): boolean {
  if (typeof value !== 'boolean') {
    invalidResponse()
  }
  return value
}

function requireEnum<T extends string>(value: unknown, allowed: readonly T[]): T {
  if (typeof value === 'string' && (allowed as readonly string[]).includes(value)) {
    return value as T
  }
  invalidResponse()
}

const CALENDAR_TYPES: readonly CalendarType[] = ['gregorian', 'lunar']
const TIME_ACCURACIES: readonly TimeAccuracy[] = ['exact', 'approximate', 'shichen', 'range', 'unknown']
const RELATIONSHIPS: readonly ProfileRelationship[] = ['self', 'partner', 'child', 'parent', 'sibling', 'friend', 'other']
const GENDERS: readonly ProfileGender[] = ['unspecified', 'female', 'male', 'other']
const ACCESSES: readonly ProfileAccess[] = ['owner', 'edit', 'view']
const SHARE_ACCESSES: readonly ShareAccess[] = ['view', 'edit']

export function parseCalendarInput(value: unknown): CalendarInput {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    calendarType: requireEnum(value.calendarType, CALENDAR_TYPES),
    year: requireInteger(value.year),
    month: requireInteger(value.month),
    day: requireInteger(value.day),
    isLeapMonth: requireBoolean(value.isLeapMonth),
    timeAccuracy: requireEnum(value.timeAccuracy, TIME_ACCURACIES),
    time: requireString(value.time),
    rangeStart: requireString(value.rangeStart),
    rangeEnd: requireString(value.rangeEnd),
    shichen: requireString(value.shichen),
    timezone: requireNonEmptyString(value.timezone),
  }
}

function parseCalendarDate(value: unknown): CalendarDate {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    year: requireInteger(value.year),
    month: requireInteger(value.month),
    day: requireInteger(value.day),
  }
}

function parseLunarDate(value: unknown): LunarDate {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    year: requireInteger(value.year),
    month: requireInteger(value.month),
    day: requireInteger(value.day),
    isLeapMonth: requireBoolean(value.isLeapMonth),
  }
}

function parseGanZhi(value: unknown): CalendarGanZhi {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const ganZhi: CalendarGanZhi = {
    year: requireString(value.year),
    month: requireString(value.month),
    day: requireString(value.day),
    basis: requireString(value.basis),
  }
  if (value.time !== undefined) {
    ganZhi.time = requireString(value.time)
  }
  return ganZhi
}

function parseInstant(value: unknown): CalendarInstant {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    localDateTime: requireString(value.localDateTime),
    utc: requireString(value.utc),
    timezone: requireString(value.timezone),
    offsetSeconds: requireInteger(value.offsetSeconds),
    abbreviation: requireString(value.abbreviation),
    dst: requireBoolean(value.dst),
    julianDay: requireNumber(value.julianDay),
  }
}

function parseSolarTermOnDate(value: unknown): CalendarSolarTermOnDate {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    name: requireString(value.name),
    instantUtc: requireString(value.instantUtc),
    localDateTime: requireString(value.localDateTime),
    referenceTime: requireString(value.referenceTime),
    referenceZone: requireString(value.referenceZone),
  }
}

function parseProvenance(value: unknown): CalendarProvenance {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    algorithmVersion: requireString(value.algorithmVersion),
    ruleVersion: requireString(value.ruleVersion),
    calendarLibrary: requireString(value.calendarLibrary),
    timezoneData: requireString(value.timezoneData),
    solarTermZone: requireString(value.solarTermZone),
  }
}

export function parseCalendarConversion(value: unknown): CalendarConversion {
  if (!isRecord(value)) {
    invalidResponse()
  }
  if (!Array.isArray(value.warnings) || !value.warnings.every((item) => typeof item === 'string')) {
    invalidResponse()
  }
  const conversion: CalendarConversion = {
    input: parseCalendarInput(value.input),
    solarDate: parseCalendarDate(value.solarDate),
    lunarDate: parseLunarDate(value.lunarDate),
    ganZhi: parseGanZhi(value.ganZhi),
    warnings: [...value.warnings],
    provenance: parseProvenance(value.provenance),
  }
  // `instant` is intentionally optional and only exists for exact times.
  if (value.instant !== undefined && value.instant !== null) {
    conversion.instant = parseInstant(value.instant)
  }
  if (value.solarTermOnDate !== undefined && value.solarTermOnDate !== null) {
    conversion.solarTermOnDate = parseSolarTermOnDate(value.solarTermOnDate)
  }
  return conversion
}

export function parseBirthInfoPayload(value: unknown): BirthInfoPayload {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const latitude = value.latitude
  const longitude = value.longitude
  if (latitude !== null && typeof latitude !== 'number') {
    invalidResponse()
  }
  if (longitude !== null && typeof longitude !== 'number') {
    invalidResponse()
  }
  if (typeof latitude === 'number' && !Number.isFinite(latitude)) {
    invalidResponse()
  }
  if (typeof longitude === 'number' && !Number.isFinite(longitude)) {
    invalidResponse()
  }
  return {
    calendar: parseCalendarInput(value.calendar),
    country: requireString(value.country),
    province: requireString(value.province),
    city: requireString(value.city),
    placeName: requireString(value.placeName),
    latitude: latitude as number | null,
    longitude: longitude as number | null,
    coordinateSource: requireString(value.coordinateSource),
    timezoneConfirmed: requireBoolean(value.timezoneConfirmed),
  }
}

export function parseBirthInfo(value: unknown): BirthInfo {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const birth: BirthInfo = {
    id: requireNonEmptyString(value.id),
    profileId: requireNonEmptyString(value.profileId),
    version: requireInteger(value.version),
    schemaVersion: requireString(value.schemaVersion),
    payload: parseBirthInfoPayload(value.payload),
    createdBy: requireString(value.createdBy),
    createdAt: requireNonEmptyString(value.createdAt),
  }
  // R1 snapshot metadata is optional so legacy birth rows and older fixtures
  // remain valid; when present it is displayed as the immutable version result.
  if (value.calendar !== undefined && value.calendar !== null) {
    birth.calendar = parseCalendarConversion(value.calendar)
  }
  for (const field of [
    'calendarAlgorithmVersion',
    'calendarRuleKey',
    'calendarRuleVersion',
    'calendarDataVersion',
  ] as const) {
    const raw = value[field]
    if (typeof raw === 'string' && raw !== '') {
      birth[field] = raw
    }
  }
  return birth
}

function parseProfileFields(value: unknown): { profile: Profile; record: Record<string, unknown> } {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const profile: Profile = {
    id: requireNonEmptyString(value.id),
    ownerUserId: requireNonEmptyString(value.ownerUserId),
    displayName: requireNonEmptyString(value.displayName),
    relationship: requireEnum(value.relationship, RELATIONSHIPS),
    gender: requireEnum(value.gender, GENDERS),
    notes: requireString(value.notes),
    currentVersion: requireInteger(value.currentVersion),
    access: requireEnum(value.access, ACCESSES),
    createdAt: requireNonEmptyString(value.createdAt),
    updatedAt: requireNonEmptyString(value.updatedAt),
    currentBirth: parseBirthInfo(value.currentBirth),
  }
  return { profile, record: value }
}

export function parseProfile(value: unknown): Profile {
  return parseProfileFields(value).profile
}

export function parseProfileDetail(value: unknown): ProfileDetail {
  const { profile, record } = parseProfileFields(value)
  const detail: ProfileDetail = { ...profile }
  if (record.calendar !== undefined && record.calendar !== null) {
    detail.calendar = parseCalendarConversion(record.calendar)
  }
  if (typeof record.calendarError === 'string' && record.calendarError !== '') {
    detail.calendarError = record.calendarError
  }
  return detail
}

export function parseProfileShare(value: unknown): ProfileShare {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    granteeUserId: requireNonEmptyString(value.granteeUserId),
    email: requireNonEmptyString(value.email),
    displayName: requireString(value.displayName),
    access: requireEnum(value.access, SHARE_ACCESSES),
    createdAt: requireNonEmptyString(value.createdAt),
  }
}

/**
 * Generic page parser. The backend serializes an empty Go slice as `null` for
 * shares, so `items: null` is normalized to [] instead of failing the whole page.
 */
function parsePage<T>(value: unknown, parseItem: (item: unknown) => T): Paginated<T> {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const total = requireInteger(value.total)
  if (total < 0) {
    invalidResponse()
  }
  const rawItems = value.items
  if (rawItems === null || rawItems === undefined) {
    return { items: [], total }
  }
  if (!Array.isArray(rawItems)) {
    invalidResponse()
  }
  return { items: rawItems.map(parseItem), total }
}

export function parseProfilesPage(value: unknown): Paginated<Profile> {
  return parsePage(value, parseProfile)
}

export function parseBirthInfosPage(value: unknown): Paginated<BirthInfo> {
  return parsePage(value, parseBirthInfo)
}

export function parseProfileSharesPage(value: unknown): Paginated<ProfileShare> {
  return parsePage(value, parseProfileShare)
}
