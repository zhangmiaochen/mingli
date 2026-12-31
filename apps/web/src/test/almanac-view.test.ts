import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/almanac', () => ({ fetchAlmanacDay: vi.fn() }))

import { fetchAlmanacDay, type AlmanacDay, type AlmanacDayResponse } from '@/api/almanac'
import { weekdayLabel } from '@/lib/almanac'
import AlmanacView from '@/views/AlmanacView.vue'

const fetchMock = vi.mocked(fetchAlmanacDay)

function baseAlmanac(overrides: Partial<AlmanacDay> = {}): AlmanacDay {
  return {
    date: '2026-05-01',
    weekDay: '星期五',
    lunar: {
      year: 2026, yearGanzhi: '丙午', zodiac: '马', month: 3, day: 15,
      isLeapMonth: false, monthName: '三月大', dayName: '十五',
    },
    dayGanzhi: { full: '乙亥', nayin: '山头火' },
    monthGanzhi: { full: '壬辰' },
    solarTerm: { name: '谷雨', nextName: '立夏', nextDate: '2026-05-05' },
    season: '季春',
    zodiacClash: '蛇',
    clashDirection: '西方',
    clashDetail: '猪日冲蛇',
    clashYearGanzhi: '己巳',
    twelveOfficer: { name: '危', god: '玉堂', isYellowRoad: false },
    twentyEightMansion: '柳土獐',
    nineStar: '168924573',
    pengTaboo: '乙不栽植 千株不长,亥不嫁娶 不利新郎',
    auspicious: ['安床', '沐浴', '牧养', '取鱼', '纳畜'],
    inauspicious: ['出行', '结婚姻', '嫁娶', '开市'],
    goodGods: ['不将', '天贵', '天成'],
    badGods: ['天贼', '受死', '四穷'],
    auspiciousHours: ['丑', '辰', '午'],
    inauspiciousHours: ['子', '寅'],
    hourGanzhi: { 子: '丙子', 丑: '丁丑', 寅: '戊寅', 辰: '庚辰', 午: '壬午' },
    luckyDirection: { 喜神: '西北', 财神: '东北', 福神: '西南', 阳贵: '西南', 阴贵: '正北' },
    fetalGod: '碓磨床外西南',
    todayLevel: -1,
    todayLevelName: '无',
    isYellowRoad: false,
    luckyColors: ['绿色', '青色', '翠色'],
    unluckyColors: ['白色', '银色'],
    luckyNumbers: ['3', '8'],
    unluckyNumbers: ['4', '9'],
    westernZodiac: '金牛座',
    moonPhase: { name: '望月', desc: '满月，月圆人团圆' },
    ...overrides,
  }
}

function fixture(date = '2026-05-01', weekDay = '星期五'): AlmanacDayResponse {
  return {
    date,
    available: true,
    status: 'reference-preview',
    schemaVersion: 'mingli-almanac-seed-v1',
    source: {
      name: 'donma/LunarData',
      url: 'https://github.com/donma/LunarData',
      license: 'MIT',
      commit: '100c604f237eaea1a307ba4b7244af6a3a7a6fa0',
      conversion: 'OpenCC t2s',
    },
    range: { from: '2025-01-01', to: '2026-12-31', days: 730 },
    notice: '内部功能预览：黄历参考数据来自 donma/LunarData（MIT），覆盖 2025–2026 共 730 天；未经领域审核，不构成择日或吉凶保证。',
    calendarNotice: '历法部分由 R1 历法底座按 Asia/Shanghai 12:00 计算；月干支沿用 R1 日期级口径，不代表交节时刻，不作为八字月柱或择日依据。',
    unavailableReason: '',
    calendar: {
      solarDate: { year: 2026, month: 5, day: 1 },
      lunarDate: { year: 2026, month: 3, day: 15, isLeapMonth: false },
      ganZhi: { year: '丙午', month: '壬辰', day: '乙亥', basis: 'lunar-calendar-v1' },
      warnings: [],
    },
    almanac: baseAlmanac({ date, weekDay }),
  }
}

function outOfRangeFixture(
  date: string,
  lunarYear: number,
  lunarMonth: number,
  lunarDay: number,
  yearGanzhi: string,
  monthGanzhi: string,
  dayGanzhi: string,
): AlmanacDayResponse {
  return {
    ...fixture(date, weekdayLabel(date)),
    available: false,
    unavailableReason:
      '该日期不在当前黄历参考数据范围（2025-01-01 至 2026-12-31）内，仅显示 R1 历法基础；宜忌、神煞、吉时等参考字段不可用。',
    calendar: {
      solarDate: { year: Number(date.slice(0, 4)), month: Number(date.slice(5, 7)), day: Number(date.slice(8, 10)) },
      lunarDate: { year: lunarYear, month: lunarMonth, day: lunarDay, isLeapMonth: false },
      ganZhi: { year: yearGanzhi, month: monthGanzhi, day: dayGanzhi, basis: 'lunar-calendar-v1' },
      warnings: [],
    },
    almanac: null,
  }
}

function fakeDate(year: number, monthIndex: number, day: number): void {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date(year, monthIndex, day, 9, 0, 0))
}

beforeEach(() => {
  vi.clearAllMocks()
  fetchMock.mockReset()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('AlmanacView', () => {
  it('loads today by default and shows R1 calendar plus unreviewed reference data', async () => {
    fakeDate(2026, 4, 1)
    fetchMock.mockResolvedValueOnce(fixture())
    const wrapper = mount(AlmanacView)
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith('2026-05-01')
    expect((wrapper.find('#almanac-date').element as HTMLInputElement).value).toBe('2026-05-01')
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月1日')
    expect(wrapper.find('.almanac-day__weekday').text()).toBe('星期五')
    expect(wrapper.find('.almanac-status').text()).toContain('黄历参考可用')
    const day = wrapper.find('.almanac-day')
    expect(day.text()).toContain('农历丙午年三月十五')
    expect(day.text()).toContain('丙午')
    expect(day.text()).toContain('壬辰')
    expect(day.text()).toContain('乙亥')
    expect(day.text()).toContain('谷雨')
    expect(day.text()).toContain('马')
    expect(day.text()).toContain('日期级')

    const reference = wrapper.find('.almanac-reference')
    expect(reference.exists()).toBe(true)
    expect(reference.text()).toContain('玉堂')
    expect(reference.text()).toContain('建除十二神：危')
    expect(reference.text()).toContain('非黄道日')
    expect(reference.text()).toContain('猪日冲蛇')
    expect(reference.text()).toContain('煞西方')
    expect(reference.text()).toContain('下一节气：立夏 · 2026-05-05')
    expect(reference.text()).toContain('山头火')
    expect(reference.text()).toContain('安床')
    expect(reference.text()).toContain('嫁娶')
    expect(reference.text()).toContain('天贵')
    expect(reference.text()).toContain('天贼')
    expect(reference.text()).toContain('丑时 · 丁丑')
    expect(reference.text()).toContain('喜神')
    expect(reference.text()).toContain('西北')
    expect(reference.text()).toContain('乙不栽植 千株不长')
    expect(reference.text()).toContain('亥不嫁娶 不利新郎')
    expect(reference.text()).toContain('望月')
    expect(reference.text()).toContain('满月，月圆人团圆')
    expect(reference.text()).toContain('金牛座')
    expect(reference.text()).toContain('绿色、青色、翠色')
    expect(reference.text()).toContain('数据源未给出日级说明')
    expect(reference.text()).toContain('仅供功能预览，不作择日建议')

    const source = wrapper.find('.almanac-source')
    expect(source.text()).toContain('donma/LunarData')
    expect(source.text()).toContain('MIT')
    expect(source.text()).toContain('100c604')
    expect(source.text()).toContain('2025-01-01 至 2026-12-31（730 天）')
    expect(source.text()).toContain('不构成择日、医疗、法律或投资建议')
    const link = source.find('a')
    expect(link.attributes('href')).toBe('https://github.com/donma/LunarData')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toContain('noopener')
    expect(wrapper.find('.almanac-unavailable').exists()).toBe(false)
  })

  it('navigates by day, returns to today and accepts a typed date', async () => {
    fakeDate(2026, 4, 1)
    fetchMock.mockImplementation(async (date: string) => fixture(date, weekdayLabel(date)))
    const wrapper = mount(AlmanacView)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await wrapper.find('button[aria-label="后一日"]').trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenLastCalledWith('2026-05-02')
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月2日')
    expect((wrapper.find('#almanac-date').element as HTMLInputElement).value).toBe('2026-05-02')

    await wrapper.find('button[aria-label="前一日"]').trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenLastCalledWith('2026-05-01')
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月1日')

    const callsBeforeToday = fetchMock.mock.calls.length
    await wrapper.find('.almanac-today-btn').trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(callsBeforeToday)

    await wrapper.find('#almanac-date').setValue('2025-07-25')
    await flushPromises()
    expect(fetchMock).toHaveBeenLastCalledWith('2025-07-25')
    expect(wrapper.find('.almanac-day__date').text()).toBe('2025年7月25日')

    await wrapper.find('.almanac-today-btn').trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenLastCalledWith('2026-05-01')
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月1日')
  })

  it('disables day-step buttons at the supported calendar boundaries', async () => {
    fakeDate(2026, 4, 1)
    fetchMock.mockImplementation(async (date: string) => {
      if (date === '1900-01-01') {
        return outOfRangeFixture(date, 1899, 12, 1, '己亥', '丙子', '甲戌')
      }
      if (date === '2100-12-31') {
        return outOfRangeFixture(date, 2100, 12, 1, '庚申', '戊子', '丁未')
      }
      return fixture(date, weekdayLabel(date))
    })
    const wrapper = mount(AlmanacView)
    await flushPromises()

    const previous = wrapper.find('button[aria-label="前一日"]')
    const next = wrapper.find('button[aria-label="后一日"]')
    expect(previous.attributes('disabled')).toBeUndefined()
    expect(next.attributes('disabled')).toBeUndefined()

    await wrapper.find('#almanac-date').setValue('1900-01-01')
    await flushPromises()
    expect(previous.attributes('disabled')).toBeDefined()
    expect(next.attributes('disabled')).toBeUndefined()
    expect(wrapper.find('.almanac-day__date').text()).toBe('1900年1月1日')

    await wrapper.find('#almanac-date').setValue('2100-12-31')
    await flushPromises()
    expect(previous.attributes('disabled')).toBeUndefined()
    expect(next.attributes('disabled')).toBeDefined()
    expect(wrapper.find('.almanac-day__date').text()).toBe('2100年12月31日')
  })

  it('shows only the R1 calendar with a clear range notice outside the reference data', async () => {
    fakeDate(2024, 4, 1)
    fetchMock.mockResolvedValueOnce(outOfRangeFixture('2024-05-01', 2024, 3, 23, '甲辰', '戊辰', '乙丑'))
    const wrapper = mount(AlmanacView)
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith('2024-05-01')
    expect(wrapper.find('.almanac-status').text()).toContain('仅 R1 历法')
    const day = wrapper.find('.almanac-day')
    expect(day.text()).toContain('农历甲辰年三月廿三')
    expect(day.text()).toContain('戊辰')
    expect(day.text()).toContain('乙丑')
    const unavailable = wrapper.find('.almanac-unavailable')
    expect(unavailable.exists()).toBe(true)
    expect(unavailable.text()).toContain('该日期仅有 R1 历法基础')
    expect(unavailable.text()).toContain('2025-01-01')
    expect(unavailable.text()).toContain('2026-12-31')
    expect(wrapper.find('.almanac-reference').exists()).toBe(false)
    expect(wrapper.find('.almanac-source').text()).toContain('2025-01-01 至 2026-12-31')
  })

  it('shows a readable error and retries loading the selected date', async () => {
    fakeDate(2026, 4, 1)
    fetchMock.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mount(AlmanacView)
    await flushPromises()

    const error = wrapper.find('.almanac-state--error')
    expect(error.exists()).toBe(true)
    expect(error.text()).toContain('黄历数据加载失败')
    expect(wrapper.find('.almanac-day').exists()).toBe(false)

    fetchMock.mockResolvedValueOnce(fixture())
    await error.find('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.almanac-state--error').exists()).toBe(false)
    expect(wrapper.find('.almanac-reference').exists()).toBe(true)
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月1日')
  })

  it('ignores a stale response after the user moves to another date', async () => {
    fakeDate(2026, 4, 1)
    let resolveFirst!: (value: AlmanacDayResponse) => void
    let resolveSecond!: (value: AlmanacDayResponse) => void
    const first = new Promise<AlmanacDayResponse>((resolve) => {
      resolveFirst = resolve
    })
    const second = new Promise<AlmanacDayResponse>((resolve) => {
      resolveSecond = resolve
    })
    fetchMock.mockResolvedValueOnce(fixture())
    fetchMock.mockReturnValueOnce(first).mockReturnValueOnce(second)
    const wrapper = mount(AlmanacView)
    await flushPromises()

    await wrapper.find('button[aria-label="后一日"]').trigger('click')
    await wrapper.find('button[aria-label="后一日"]').trigger('click')
    expect(fetchMock).toHaveBeenNthCalledWith(2, '2026-05-02')
    expect(fetchMock).toHaveBeenNthCalledWith(3, '2026-05-03')

    resolveSecond(fixture('2026-05-03', '星期日'))
    await flushPromises()
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月3日')

    resolveFirst(fixture('2026-05-02', '星期六'))
    await flushPromises()
    expect(wrapper.find('.almanac-day__date').text()).toBe('2026年5月3日')
    expect(wrapper.find('.almanac-day__weekday').text()).toBe('星期日')
  })
})
