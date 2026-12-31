import { ApiError, apiRequest } from './http'

export type BaziZiHourMode = 'A' | 'B' | 'C'
export type BaziTimeBasis = 'civil' | 'mean_solar' | 'true_solar'
export type BaziPillarPosition = 'year' | 'month' | 'day' | 'time'
export type BaziElementKey = 'wood' | 'fire' | 'earth' | 'metal' | 'water'

export interface BaziChartInput {
  date: string
  time: string
  timezone: string
  longitude?: number
  ziHourMode?: BaziZiHourMode
  timeBasis?: BaziTimeBasis
}

export interface BaziInput {
  date: string
  time: string
  timezone: string
  longitude?: number
  ziHourMode: BaziZiHourMode
  timeBasis: BaziTimeBasis
}

export interface BaziProfile {
  id: string
  name: string
  status: 'preview'
  ruleVersion: string
  algorithmVersion: string
  notice: string
  yearBoundary: string
  monthBoundary: string
  hourBoundary: string
  dayBoundary: string
  defaultZiHourMode: BaziZiHourMode
  defaultTimeBasis: BaziTimeBasis
  solarTermSource: string
  trueSolarMethod: string
}

export interface BaziTermInfo {
  name: string
  instantUtc: string
  localDateTime: string
}

export interface BaziTimeInfo {
  civilDateTime: string
  utcInstant: string
  timezone: string
  offsetSeconds: number
  dst: boolean
  boundaryClock: string
  timeBasis: BaziTimeBasis
  boundaryClockBasis: BaziTimeBasis
  ziHourMode: BaziZiHourMode
  correctionSeconds: number
  equationOfTimeSeconds: number
  yearBoundaryTerm: BaziTermInfo
  monthBoundaryTerm: BaziTermInfo
  solarTermZone: string
}

export interface BaziHiddenStem {
  gan: string
  wuXing: string
  shiShen: string
  isMain: boolean
  touGan: boolean
}

export interface BaziPillar {
  position: BaziPillarPosition
  label: string
  gan: string
  zhi: string
  ganZhi: string
  ganWuXing: string
  zhiWuXing: string
  ganShiShen: string
  hiddenStems: BaziHiddenStem[]
  naYin: string
  changSheng: string
  xun: string
  xunKong: string
}

export interface BaziDayMaster {
  gan: string
  wuXing: string
  yinYang: string
}

export interface BaziMonthCommand {
  zhi: string
  wuXing: string
  mainHiddenStem: string
  mainShiShen: string
}

export interface BaziElementCounts {
  wood: number
  fire: number
  earth: number
  metal: number
  water: number
}

export interface BaziFiveElements {
  heavenlyStems: BaziElementCounts
  earthlyBranches: BaziElementCounts
  hiddenStems: BaziElementCounts
  total: BaziElementCounts
}

export interface BaziRelation {
  kind: string
  kindLabel: string
  positions: BaziPillarPosition[]
  positionLabels: string[]
  characters: string[]
  description: string
}

export interface BaziChart {
  year: BaziPillar
  month: BaziPillar
  day: BaziPillar
  time: BaziPillar
  dayMaster: BaziDayMaster
  monthCommand: BaziMonthCommand
  fiveElements: BaziFiveElements
  relations: BaziRelation[]
}

export interface BaziChartResult {
  schemaVersion: string
  profile: BaziProfile
  input: BaziInput
  time: BaziTimeInfo
  chart: BaziChart
  notices: string[]
}

function invalidResponse(): never {
  throw new ApiError({ status: 0, code: 'invalid_response', message: '服务返回的数据格式异常，请稍后重试' })
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function requireString(value: unknown): string {
  if (typeof value !== 'string' || value === '') {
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

function requireInteger(value: unknown): number {
  const number = requireNumber(value)
  if (!Number.isInteger(number) || number < 0) {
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

function stringArray(value: unknown): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== 'string')) {
    invalidResponse()
  }
  return value as string[]
}

function requireEnum<T extends string>(value: unknown, allowed: readonly T[]): T {
  if (typeof value !== 'string' || !allowed.includes(value as T)) {
    invalidResponse()
  }
  return value as T
}

const ZI_HOUR_MODES = ['A', 'B', 'C'] as const
const TIME_BASES = ['civil', 'mean_solar', 'true_solar'] as const

function parseZiHourMode(value: unknown): BaziZiHourMode {
  return requireEnum(value, ZI_HOUR_MODES)
}

function parseTimeBasis(value: unknown): BaziTimeBasis {
  return requireEnum(value, TIME_BASES)
}

function parseInput(value: unknown): BaziInput {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const input: BaziInput = {
    date: requireString(value.date),
    time: requireString(value.time),
    timezone: requireString(value.timezone),
    ziHourMode: parseZiHourMode(value.ziHourMode),
    timeBasis: parseTimeBasis(value.timeBasis),
  }
  if (value.longitude !== undefined && value.longitude !== null) {
    input.longitude = requireNumber(value.longitude)
  }
  return input
}

function parseProfile(value: unknown): BaziProfile {
  if (!isRecord(value) || value.status !== 'preview') {
    invalidResponse()
  }
  return {
    id: requireString(value.id),
    name: requireString(value.name),
    status: 'preview',
    ruleVersion: requireString(value.ruleVersion),
    algorithmVersion: requireString(value.algorithmVersion),
    notice: requireString(value.notice),
    yearBoundary: requireString(value.yearBoundary),
    monthBoundary: requireString(value.monthBoundary),
    hourBoundary: requireString(value.hourBoundary),
    dayBoundary: requireString(value.dayBoundary),
    defaultZiHourMode: parseZiHourMode(value.defaultZiHourMode),
    defaultTimeBasis: parseTimeBasis(value.defaultTimeBasis),
    solarTermSource: requireString(value.solarTermSource),
    trueSolarMethod: requireString(value.trueSolarMethod),
  }
}

function parseTermInfo(value: unknown): BaziTermInfo {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    name: requireString(value.name),
    instantUtc: requireString(value.instantUtc),
    localDateTime: requireString(value.localDateTime),
  }
}

function parseTimeInfo(value: unknown): BaziTimeInfo {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    civilDateTime: requireString(value.civilDateTime),
    utcInstant: requireString(value.utcInstant),
    timezone: requireString(value.timezone),
    offsetSeconds: requireNumber(value.offsetSeconds),
    dst: requireBoolean(value.dst),
    boundaryClock: requireString(value.boundaryClock),
    timeBasis: parseTimeBasis(value.timeBasis),
    boundaryClockBasis: parseTimeBasis(value.boundaryClockBasis),
    ziHourMode: parseZiHourMode(value.ziHourMode),
    correctionSeconds: requireNumber(value.correctionSeconds),
    equationOfTimeSeconds: requireNumber(value.equationOfTimeSeconds),
    yearBoundaryTerm: parseTermInfo(value.yearBoundaryTerm),
    monthBoundaryTerm: parseTermInfo(value.monthBoundaryTerm),
    solarTermZone: optionalString(value.solarTermZone),
  }
}

function parseHiddenStem(value: unknown): BaziHiddenStem {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    gan: requireString(value.gan),
    wuXing: requireString(value.wuXing),
    shiShen: requireString(value.shiShen),
    isMain: requireBoolean(value.isMain),
    touGan: requireBoolean(value.touGan),
  }
}

function parsePillar(value: unknown): BaziPillar {
  if (!isRecord(value) || !Array.isArray(value.hiddenStems)) {
    invalidResponse()
  }
  const positions: BaziPillarPosition[] = ['year', 'month', 'day', 'time']
  return {
    position: requireEnum(value.position, positions),
    label: requireString(value.label),
    gan: requireString(value.gan),
    zhi: requireString(value.zhi),
    ganZhi: requireString(value.ganZhi),
    ganWuXing: requireString(value.ganWuXing),
    zhiWuXing: requireString(value.zhiWuXing),
    ganShiShen: requireString(value.ganShiShen),
    hiddenStems: value.hiddenStems.map(parseHiddenStem),
    naYin: requireString(value.naYin),
    changSheng: requireString(value.changSheng),
    xun: requireString(value.xun),
    xunKong: requireString(value.xunKong),
  }
}

function parseDayMaster(value: unknown): BaziDayMaster {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    gan: requireString(value.gan),
    wuXing: requireString(value.wuXing),
    yinYang: requireString(value.yinYang),
  }
}

function parseMonthCommand(value: unknown): BaziMonthCommand {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    zhi: requireString(value.zhi),
    wuXing: requireString(value.wuXing),
    mainHiddenStem: requireString(value.mainHiddenStem),
    mainShiShen: requireString(value.mainShiShen),
  }
}

function parseElementCounts(value: unknown): BaziElementCounts {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    wood: requireInteger(value.wood),
    fire: requireInteger(value.fire),
    earth: requireInteger(value.earth),
    metal: requireInteger(value.metal),
    water: requireInteger(value.water),
  }
}

function parseFiveElements(value: unknown): BaziFiveElements {
  if (!isRecord(value)) {
    invalidResponse()
  }
  return {
    heavenlyStems: parseElementCounts(value.heavenlyStems),
    earthlyBranches: parseElementCounts(value.earthlyBranches),
    hiddenStems: parseElementCounts(value.hiddenStems),
    total: parseElementCounts(value.total),
  }
}

function parseRelation(value: unknown): BaziRelation {
  if (!isRecord(value) || !Array.isArray(value.positions) || !Array.isArray(value.positionLabels) || !Array.isArray(value.characters)) {
    invalidResponse()
  }
  const positions = value.positions.map((item) => requireEnum(item, ['year', 'month', 'day', 'time'] as const))
  return {
    kind: requireString(value.kind),
    kindLabel: requireString(value.kindLabel),
    positions,
    positionLabels: stringArray(value.positionLabels),
    characters: stringArray(value.characters),
    description: requireString(value.description),
  }
}

function parseChart(value: unknown): BaziChart {
  if (!isRecord(value) || !Array.isArray(value.relations)) {
    invalidResponse()
  }
  return {
    year: parsePillar(value.year),
    month: parsePillar(value.month),
    day: parsePillar(value.day),
    time: parsePillar(value.time),
    dayMaster: parseDayMaster(value.dayMaster),
    monthCommand: parseMonthCommand(value.monthCommand),
    fiveElements: parseFiveElements(value.fiveElements),
    relations: value.relations.map(parseRelation),
  }
}

export function parseBaziChartResult(value: unknown): BaziChartResult {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const result: BaziChartResult = {
    schemaVersion: requireString(value.schemaVersion),
    profile: parseProfile(value.profile),
    input: parseInput(value.input),
    time: parseTimeInfo(value.time),
    chart: parseChart(value.chart),
    notices: stringArray(value.notices),
  }
  if (result.schemaVersion !== 'mingli-bazi-chart-v1') {
    invalidResponse()
  }
  if (result.chart.year.position !== 'year' || result.chart.month.position !== 'month' || result.chart.day.position !== 'day' || result.chart.time.position !== 'time') {
    invalidResponse()
  }
  return result
}

export async function fetchBaziChart(input: BaziChartInput): Promise<BaziChartResult> {
  return parseBaziChartResult(await apiRequest<unknown>('/bazi/chart', { method: 'POST', body: input }))
}
