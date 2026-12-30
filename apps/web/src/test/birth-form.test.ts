import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CalendarConversion } from '@mingli/contracts'

vi.mock('@/api/profiles', () => ({ previewCalendar: vi.fn() }))

import { previewCalendar } from '@/api/profiles'
import BirthForm from '@/components/BirthForm.vue'

const previewMock = vi.mocked(previewCalendar)

const exactConversion: CalendarConversion = {
  input: {
    calendarType: 'gregorian', year: 2024, month: 2, day: 10, isLeapMonth: false,
    timeAccuracy: 'exact', time: '08:30:00', rangeStart: '', rangeEnd: '', shichen: '', timezone: 'Asia/Shanghai',
  },
  solarDate: { year: 2024, month: 2, day: 10 },
  lunarDate: { year: 2024, month: 1, day: 1, isLeapMonth: false },
  ganZhi: { year: '甲辰', month: '丙寅', day: '甲辰', time: '戊辰', basis: 'lunar-calendar-v1' },
  instant: {
    localDateTime: '2024-02-10T08:30:00+08:00',
    utc: '2024-02-10T00:30:00Z',
    timezone: 'Asia/Shanghai',
    offsetSeconds: 28800,
    abbreviation: 'CST',
    dst: false,
    julianDay: 2460350.8541666665,
  },
  warnings: [],
  provenance: {
    algorithmVersion: '0.1.0', ruleVersion: '1.0.0',
    calendarLibrary: 'github.com/6tail/lunar-go@v1.4.9',
    timezoneData: 'Go time/tzdata', solarTermZone: 'UTC+08:00',
  },
}

async function setExactFields(wrapper: ReturnType<typeof mount>): Promise<void> {
  await wrapper.find('#birth-year').setValue('2024')
  await wrapper.find('#birth-month').setValue('2')
  await wrapper.find('#birth-day').setValue('10')
  await wrapper.find('#birth-time').setValue('08:30')
  await wrapper.find('#birth-timezone').setValue('Asia/Shanghai')
}

beforeEach(() => {
  previewMock.mockReset()
})

describe('BirthForm', () => {
  it('previews exact calendar input with UTC and hour pillar without emitting a save', async () => {
    previewMock.mockResolvedValueOnce(exactConversion)
    const wrapper = mount(BirthForm)
    await setExactFields(wrapper)

    await wrapper.find('.preview-bar button').trigger('click')
    await flushPromises()

    expect(previewMock).toHaveBeenCalledTimes(1)
    expect(previewMock.mock.calls[0]?.[0]).toMatchObject({
      calendarType: 'gregorian', year: 2024, month: 2, day: 10,
      timeAccuracy: 'exact', time: '08:30', timezone: 'Asia/Shanghai',
    })
    const preview = wrapper.find('.calendar-preview')
    expect(preview.exists()).toBe(true)
    expect(preview.text()).toContain('2024 年 2 月 10 日')
    expect(preview.text()).toContain('甲辰')
    expect(preview.text()).toContain('2024-02-10T00:30:00Z')
    expect(preview.text()).toContain('公历')
    expect(preview.text()).toContain('lunar-go')
    expect(wrapper.emitted('submit')).toBeUndefined()
  })

  it('drops a stale clock when switching to unknown and shows uncertainty instead of a fake instant', async () => {
    const uncertain: CalendarConversion = {
      ...exactConversion,
      input: { ...exactConversion.input, timeAccuracy: 'unknown', time: '' },
      ganZhi: { year: '甲辰', month: '丙寅', day: '甲辰', basis: 'lunar-calendar-v1' },
      instant: undefined,
      warnings: ['出生时间未知，未生成 UTC 时刻、时区偏移、夏令时判定和时辰干支；不将 12:00 或其他默认值当作真实时间。'],
    }
    previewMock.mockResolvedValueOnce(uncertain)
    const wrapper = mount(BirthForm)
    await wrapper.find('#birth-year').setValue('2024')
    await wrapper.find('#birth-month').setValue('2')
    await wrapper.find('#birth-day').setValue('10')
    await wrapper.find('#birth-time').setValue('08:30')
    await wrapper.find('#birth-timezone').setValue('Asia/Shanghai')
    await wrapper.find('#birth-accuracy').setValue('unknown')

    expect(wrapper.find('#birth-time').exists()).toBe(false)
    await wrapper.find('.preview-bar button').trigger('click')
    await flushPromises()

    expect(previewMock.mock.calls[0]?.[0]).toMatchObject({ timeAccuracy: 'unknown', time: '', rangeStart: '', rangeEnd: '', shichen: '' })
    expect(wrapper.find('.calendar-preview__instant').exists()).toBe(false)
    expect(wrapper.find('.calendar-preview__uncertain').text()).toContain('未生成 UTC')
    expect(wrapper.find('.calendar-preview__warnings').text()).toContain('12:00')
    expect(wrapper.find('.calendar-preview').text()).not.toContain('时柱 戊辰')
  })

  it('blocks preview for a missing exact time and does not call the API', async () => {
    const wrapper = mount(BirthForm)
    await wrapper.find('#birth-year').setValue('2024')
    await wrapper.find('#birth-month').setValue('2')
    await wrapper.find('#birth-day').setValue('10')
    await wrapper.find('#birth-timezone').setValue('Asia/Shanghai')
    await wrapper.find('.preview-bar button').trigger('click')
    await flushPromises()

    expect(previewMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('请输入出生时间')
  })
})
