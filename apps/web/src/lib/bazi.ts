import type {
  BaziChartInput,
  BaziElementCounts,
  BaziElementKey,
  BaziPillarPosition,
  BaziTimeBasis,
  BaziZiHourMode,
} from '@/api/bazi'

export interface BaziFormState {
  date: string
  time: string
  timezone: string
  longitude: string
  ziHourMode: BaziZiHourMode
  timeBasis: BaziTimeBasis
}

export const SAMPLE_BAZI_FORM: BaziFormState = {
  date: '1990-05-15',
  time: '14:30',
  timezone: 'Asia/Shanghai',
  longitude: '121.47',
  ziHourMode: 'A',
  timeBasis: 'civil',
}

export const ZI_HOUR_MODE_OPTIONS: readonly { value: BaziZiHourMode; label: string; description: string }[] = [
  { value: 'A', label: 'A · 子初换日', description: '23:00 起日柱进入次日，晚子时时干按次日日干。' },
  { value: 'B', label: 'B · 午夜换日（当日干）', description: '23:00–23:59 日柱仍为当日，时干按当日日干；00:00 起进入新日。' },
  { value: 'C', label: 'C · 午夜换日（次日干）', description: '23:00–23:59 日柱仍为当日，时干按次日日干；00:00 起进入新日。' },
] as const

export const TIME_BASIS_OPTIONS: readonly { value: BaziTimeBasis; label: string; description: string }[] = [
  { value: 'civil', label: '民用时间', description: '按出生地法定时间与 IANA 时区/夏令时规则排日、时柱。' },
  { value: 'mean_solar', label: '平太阳时', description: '按经度换算为地方平太阳时，作为日、时柱的边界钟；需填写经度。' },
  { value: 'true_solar', label: '真太阳时', description: '在平太阳时上加 NOAA 近似均时差（预览算法）；需填写经度。' },
] as const

export const ELEMENT_LABELS: Record<BaziElementKey, string> = {
  wood: '木',
  fire: '火',
  earth: '土',
  metal: '金',
  water: '水',
}

export const ELEMENT_ORDER: readonly BaziElementKey[] = ['wood', 'fire', 'earth', 'metal', 'water']

export const PILLAR_POSITION_LABELS: Record<BaziPillarPosition, string> = {
  year: '年柱',
  month: '月柱',
  day: '日柱',
  time: '时柱',
}

export const TEN_GOD_GLOSSARY: Record<string, string> = {
  比肩: '与日主同五行、同阴阳。',
  劫财: '与日主同五行、异阴阳。',
  食神: '日主所生、同阴阳。',
  伤官: '日主所生、异阴阳。',
  偏财: '日主所克、同阴阳。',
  正财: '日主所克、异阴阳。',
  七杀: '克日主、同阴阳。',
  正官: '克日主、异阴阳。',
  偏印: '生日主、同阴阳。',
  正印: '生日主、异阴阳。',
}

export function createSampleBaziForm(): BaziFormState {
  return { ...SAMPLE_BAZI_FORM }
}

export function isSampleBaziForm(form: BaziFormState): boolean {
  return (
    form.date === SAMPLE_BAZI_FORM.date &&
    form.time === SAMPLE_BAZI_FORM.time &&
    form.timezone === SAMPLE_BAZI_FORM.timezone &&
    form.longitude === SAMPLE_BAZI_FORM.longitude &&
    form.ziHourMode === SAMPLE_BAZI_FORM.ziHourMode &&
    form.timeBasis === SAMPLE_BAZI_FORM.timeBasis
  )
}

function isValidDate(value: string): boolean {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  if (match === null) {
    return false
  }
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const date = new Date(Date.UTC(year, month - 1, day))
  return (
    year >= 1900 &&
    year <= 2100 &&
    date.getUTCFullYear() === year &&
    date.getUTCMonth() === month - 1 &&
    date.getUTCDate() === day
  )
}

function isValidClock(value: string): boolean {
  return /^([01]\d|2[0-3]):([0-5]\d)(?::([0-5]\d))?$/.test(value)
}

export function parseBaziLongitude(value: string): number | undefined {
  const trimmed = value.trim()
  if (trimmed === '') {
    return undefined
  }
  const number = Number(trimmed)
  return Number.isFinite(number) ? number : Number.NaN
}

export function validateBaziForm(form: BaziFormState): string {
  if (!isValidDate(form.date)) {
    return '请填写 1900-01-01 至 2100-12-31 之间的有效出生日期。'
  }
  if (!isValidClock(form.time)) {
    return '请填写有效的出生时间（HH:MM 或 HH:MM:SS）。'
  }
  if (form.timezone.trim() === '') {
    return '请填写 IANA 时区，例如 Asia/Shanghai。'
  }
  if (form.ziHourMode !== 'A' && form.ziHourMode !== 'B' && form.ziHourMode !== 'C') {
    return '子时换日规则只能为 A、B 或 C。'
  }
  if (form.timeBasis !== 'civil' && form.timeBasis !== 'mean_solar' && form.timeBasis !== 'true_solar') {
    return '时间口径只能为民用时间、平太阳时或真太阳时。'
  }
  const longitude = parseBaziLongitude(form.longitude)
  if (longitude !== undefined) {
    if (Number.isNaN(longitude) || longitude < -180 || longitude > 180) {
      return '经度需为 -180 至 180 之间的数值。'
    }
  }
  if (form.timeBasis !== 'civil' && longitude === undefined) {
    return '选择平太阳时或真太阳时后，必须填写出生地经度。'
  }
  return ''
}

export function baziFormToInput(form: BaziFormState): BaziChartInput {
  const input: BaziChartInput = {
    date: form.date,
    time: form.time,
    timezone: form.timezone.trim(),
    ziHourMode: form.ziHourMode,
    timeBasis: form.timeBasis,
  }
  const longitude = parseBaziLongitude(form.longitude)
  if (longitude !== undefined && !Number.isNaN(longitude)) {
    input.longitude = longitude
  }
  return input
}

export function formatSignedSeconds(value: number): string {
  if (!Number.isFinite(value) || value === 0) {
    return '0 秒'
  }
  const sign = value > 0 ? '+' : '-'
  const total = Math.abs(Math.round(value))
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = total % 60
  if (hours > 0) {
    return `${sign}${hours} 时 ${minutes} 分 ${seconds} 秒`
  }
  if (minutes > 0) {
    return `${sign}${minutes} 分 ${seconds} 秒`
  }
  return `${sign}${seconds} 秒`
}

export function formatZonedDateTime(value: string): string {
  if (value.endsWith('Z')) {
    return value.replace('T', ' ').replace('Z', ' UTC')
  }
  const match = /^(.+)T(.+)([+-]\d{2}:\d{2})$/.exec(value)
  if (match !== null) {
    return `${match[1]} ${match[2]} (UTC${match[3]})`
  }
  return value.replace('T', ' ')
}

export function elementEntries(counts: BaziElementCounts): { key: BaziElementKey; label: string; value: number }[] {
  return ELEMENT_ORDER.map((key) => ({ key, label: ELEMENT_LABELS[key], value: counts[key] }))
}

export function tenGodDescription(name: string): string {
  return TEN_GOD_GLOSSARY[name] ?? '十神为日主与其他天干（含藏干）的五行阴阳关系。'
}

export function timeBasisLabel(value: BaziTimeBasis): string {
  return TIME_BASIS_OPTIONS.find((option) => option.value === value)?.label ?? value
}

export function ziHourModeLabel(value: BaziZiHourMode): string {
  return ZI_HOUR_MODE_OPTIONS.find((option) => option.value === value)?.label ?? value
}

const YANG_STEMS = new Set(['甲', '丙', '戊', '庚', '壬'])
const YANG_BRANCHES = new Set(['子', '寅', '辰', '午', '申', '戌'])

export function stemYinYang(gan: string): string {
  return YANG_STEMS.has(gan) ? '阳' : '阴'
}

export function branchYinYang(zhi: string): string {
  return YANG_BRANCHES.has(zhi) ? '阳' : '阴'
}
