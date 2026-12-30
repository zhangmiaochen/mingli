import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CalendarConversion, ProfileDetail } from '@mingli/contracts'

vi.mock('@/api/profiles', () => ({
  addBirthInfo: vi.fn(),
  deleteProfile: vi.fn(),
  getProfile: vi.fn(),
  listBirthInfos: vi.fn(),
  listProfileShares: vi.fn(),
  revokeProfileShare: vi.fn(),
  shareProfile: vi.fn(),
  updateProfile: vi.fn(),
}))

import { getProfile, listBirthInfos, listProfileShares } from '@/api/profiles'
import { resetRouterForTests } from '@/router'
import ProfileDetailView from '@/views/ProfileDetailView.vue'

const conversion: CalendarConversion = {
  input: {
    calendarType: 'gregorian', year: 2024, month: 2, day: 10, isLeapMonth: false,
    timeAccuracy: 'exact', time: '08:30:00', rangeStart: '', rangeEnd: '', shichen: '', timezone: 'Asia/Shanghai',
  },
  solarDate: { year: 2024, month: 2, day: 10 },
  lunarDate: { year: 2024, month: 1, day: 1, isLeapMonth: false },
  ganZhi: { year: '甲辰', month: '丙寅', day: '甲辰', time: '戊辰', basis: 'lunar-calendar-v1' },
  instant: {
    localDateTime: '2024-02-10T08:30:00+08:00', utc: '2024-02-10T00:30:00Z', timezone: 'Asia/Shanghai',
    offsetSeconds: 28800, abbreviation: 'CST', dst: false, julianDay: 2460350.8541666665,
  },
  warnings: [],
  provenance: {
    algorithmVersion: '0.1.0', ruleVersion: '1.0.0',
    calendarLibrary: 'github.com/6tail/lunar-go@v1.4.9',
    timezoneData: 'Go time/tzdata', solarTermZone: 'UTC+08:00',
  },
}

function detailWithAccess(access: ProfileDetail['access']): ProfileDetail {
  return {
    id: 'profile-1', ownerUserId: 'owner-1', displayName: '共享人物', relationship: 'partner', gender: 'female', notes: '',
    currentVersion: 1, access, createdAt: '2026-12-30T06:30:00Z', updatedAt: '2026-12-30T06:30:00Z',
    currentBirth: {
      id: 'birth-1', profileId: 'profile-1', version: 1, schemaVersion: 'birth-info-v1', createdBy: 'owner-1',
      createdAt: '2026-12-30T06:30:00Z',
      calendar: conversion,
      calendarAlgorithmVersion: '0.1.0',
      calendarRuleKey: 'calendar.baseline',
      calendarRuleVersion: '1.0.0',
      calendarDataVersion: 'builtin:github.com/6tail/lunar-go@v1.4.9',
      payload: {
        calendar: conversion.input, country: '中国', province: '上海', city: '上海', placeName: '合成地点',
        latitude: 31.2304, longitude: 121.4737, coordinateSource: 'synthetic-test', timezoneConfirmed: true,
      },
    },
    calendar: conversion,
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(getProfile).mockReset()
  vi.mocked(listBirthInfos).mockReset()
  vi.mocked(listProfileShares).mockReset()
  resetRouterForTests('#/profiles/profile-1')
})

describe('ProfileDetailView permissions', () => {
  it('renders a read-only shared profile without edit, add-version, delete or share controls', async () => {
    vi.mocked(getProfile).mockResolvedValueOnce(detailWithAccess('view'))
    vi.mocked(listBirthInfos).mockResolvedValueOnce({
      items: [detailWithAccess('view').currentBirth], total: 1,
    })
    const wrapper = mount(ProfileDetailView, { props: { profileId: 'profile-1' } })
    await flushPromises()

    expect(wrapper.find('.detail-head__title').text()).toBe('共享人物')
    expect(wrapper.text()).toContain('你以只读共享身份查看这份档案')
    expect(wrapper.find('.calendar-summary').text()).toContain('2024-02-10T00:30:00Z')
    expect(wrapper.find('.history-card').text()).toContain('出生信息版本')
    expect(wrapper.find('.history-card').text()).toContain('v1')
    const facts = wrapper.find('.history-item__facts').text()
    expect(facts).toContain('结果快照')
    expect(facts).toContain('2024-02-10T00:30:00Z')
    expect(facts).toContain('规则 1.0.0')
    expect(wrapper.text()).not.toContain('编辑识别信息')
    expect(wrapper.text()).not.toContain('新增出生信息版本')
    expect(wrapper.text()).not.toContain('删除档案')
    expect(wrapper.text()).not.toContain('邀请其他用户')
    expect(listProfileShares).not.toHaveBeenCalled()
  })

  it('shows sharing controls only to the owner', async () => {
    vi.mocked(getProfile).mockResolvedValueOnce(detailWithAccess('owner'))
    vi.mocked(listBirthInfos).mockResolvedValueOnce({ items: [detailWithAccess('owner').currentBirth], total: 1 })
    vi.mocked(listProfileShares).mockResolvedValueOnce({ items: [], total: 0 })
    const wrapper = mount(ProfileDetailView, { props: { profileId: 'profile-1' } })
    await flushPromises()

    expect(wrapper.text()).toContain('邀请其他用户')
    expect(wrapper.text()).toContain('新增出生信息版本')
    expect(wrapper.text()).toContain('删除档案')
    expect(listProfileShares).toHaveBeenCalledWith('profile-1')
  })
})
