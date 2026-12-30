import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Profile } from '@mingli/contracts'

vi.mock('@/api/profiles', () => ({ listProfiles: vi.fn() }))

import { listProfiles } from '@/api/profiles'
import { resetRouterForTests, route } from '@/router'
import ProfilesView from '@/views/ProfilesView.vue'

const listMock = vi.mocked(listProfiles)

function makeProfile(overrides: Partial<Profile> = {}): Profile {
  const base: Profile = {
    id: 'profile-1',
    ownerUserId: 'user-1',
    displayName: '林知远',
    relationship: 'self',
    gender: 'female',
    notes: '',
    currentVersion: 2,
    access: 'owner',
    createdAt: '2026-12-30T06:30:00Z',
    updatedAt: '2026-12-30T06:30:00Z',
    currentBirth: {
      id: 'birth-2',
      profileId: 'profile-1',
      version: 2,
      schemaVersion: 'birth-info-v1',
      payload: {
        calendar: {
          calendarType: 'gregorian', year: 1990, month: 5, day: 15, isLeapMonth: false,
          timeAccuracy: 'unknown', time: '', rangeStart: '', rangeEnd: '', shichen: '', timezone: 'Asia/Shanghai',
        },
        country: '中国', province: '上海', city: '上海', placeName: '', latitude: null, longitude: null,
        coordinateSource: '', timezoneConfirmed: true,
      },
      createdBy: 'user-1',
      createdAt: '2026-12-30T06:30:00Z',
    },
  }
  return { ...base, ...overrides }
}

beforeEach(() => {
  vi.clearAllMocks()
  listMock.mockReset()
  resetRouterForTests('#/profiles')
})

describe('ProfilesView', () => {
  it('shows owned and shared profiles with access badges and never fabricates an unknown clock time', async () => {
    listMock.mockResolvedValue({
      items: [
        makeProfile(),
        makeProfile({ id: 'profile-2', displayName: '家属档案', relationship: 'parent', access: 'view', currentVersion: 1 }),
      ],
      total: 2,
    })
    const wrapper = mount(ProfilesView)
    await flushPromises()

    const cards = wrapper.findAll('.profile-card')
    expect(cards).toHaveLength(2)
    expect(cards[0]?.text()).toContain('林知远')
    expect(cards[0]?.text()).toContain('所有者')
    expect(cards[0]?.text()).toContain('出生信息 v2')
    expect(cards[0]?.text()).toContain('未记录具体时间')
    expect(cards[0]?.text()).not.toContain('12:00')
    expect(cards[1]?.text()).toContain('仅查看')
    expect(cards[1]?.text()).toContain('父母')
    expect(wrapper.find('.summary-cell').text()).toContain('2')
  })

  it('opens a profile detail route from its card', async () => {
    listMock.mockResolvedValue({ items: [makeProfile()], total: 1 })
    const wrapper = mount(ProfilesView)
    await flushPromises()

    await wrapper.find('.profile-card__open').trigger('click')
    expect(route.value).toEqual({ name: 'profile-detail', id: 'profile-1' })
    expect(window.location.hash).toBe('#/profiles/profile-1')
  })

  it('shows a retryable error and a clear empty state', async () => {
    listMock.mockRejectedValueOnce(new Error('boom'))
    const failed = mount(ProfilesView)
    await flushPromises()
    expect(failed.find('.alert--error').text()).toContain('档案读取失败')
    expect(failed.find('.alert__retry').exists()).toBe(true)

    listMock.mockResolvedValueOnce({ items: [], total: 0 })
    await failed.find('.alert__retry').trigger('click')
    await flushPromises()
    expect(failed.find('.empty-state').exists()).toBe(true)
    expect(failed.find('.empty-state').text()).toContain('新建第一个人物档案')
  })
})
