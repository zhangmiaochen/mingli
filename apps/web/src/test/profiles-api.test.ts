import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { BirthInfoPayload, CalendarConversion, ProfileDetail, ProfileShare } from '@mingli/contracts'

import { setUnauthorizedHandler } from '@/api/http'
import {
  addBirthInfo,
  createProfile,
  deleteProfile,
  previewCalendar,
  revokeProfileShare,
  shareProfile,
  updateProfile,
} from '@/api/profiles'
import { headerValue, installFetch, jsonResponse, emptyResponse } from '@/test/httpTestUtils'

const calendar = {
  calendarType: 'gregorian' as const,
  year: 2024,
  month: 2,
  day: 10,
  isLeapMonth: false,
  timeAccuracy: 'exact' as const,
  time: '08:30:00',
  rangeStart: '',
  rangeEnd: '',
  shichen: '',
  timezone: 'Asia/Shanghai',
}

const birth: BirthInfoPayload = {
  calendar,
  country: '中国',
  province: '上海',
  city: '上海',
  placeName: '合成地点',
  latitude: 31.2304,
  longitude: 121.4737,
  coordinateSource: 'synthetic-test',
  timezoneConfirmed: true,
}

const conversion: CalendarConversion = {
  input: calendar,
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
    algorithmVersion: '0.1.0',
    ruleVersion: '1.0.0',
    calendarLibrary: 'github.com/6tail/lunar-go@v1.4.9',
    timezoneData: 'Go time/tzdata',
    solarTermZone: 'UTC+08:00',
  },
}

const detail: ProfileDetail = {
  id: 'profile-1',
  ownerUserId: 'user-1',
  displayName: '合成档案',
  relationship: 'self',
  gender: 'unspecified',
  notes: '合成测试',
  currentVersion: 1,
  access: 'owner',
  createdAt: '2026-12-30T06:30:00Z',
  updatedAt: '2026-12-30T06:30:00Z',
  currentBirth: {
    id: 'birth-1',
    profileId: 'profile-1',
    version: 1,
    schemaVersion: 'birth-info-v1',
    payload: birth,
    createdBy: 'user-1',
    createdAt: '2026-12-30T06:30:00Z',
  },
  calendar: conversion,
}

const share: ProfileShare = {
  granteeUserId: 'user-2',
  email: 'reader@example.test',
  displayName: '共享成员',
  access: 'view',
  createdAt: '2026-12-30T06:31:00Z',
}

beforeEach(() => {
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

afterEach(() => {
  setUnauthorizedHandler(null)
})

describe('profiles API', () => {
  it('creates a profile with CSRF, cookies and the nested birth payload', async () => {
    const calls = installFetch(() => jsonResponse(detail, 201))
    const input = { displayName: '合成档案', relationship: 'self' as const, gender: 'unspecified' as const, notes: '合成测试', birth }

    const result = await createProfile(input, 'csrf-profile')
    expect(result.id).toBe('profile-1')
    expect(result.calendar?.instant?.utc).toBe('2024-02-10T00:30:00Z')

    const call = calls[0]
    expect(call?.url).toBe('/api/v1/profiles')
    expect(call?.init.method).toBe('POST')
    expect(call?.init.credentials).toBe('include')
    expect(headerValue(call!, 'X-CSRF-Token')).toBe('csrf-profile')
    expect(headerValue(call!, 'Content-Type')).toBe('application/json')
    expect(JSON.parse(String(call?.init.body))).toEqual(input)
  })

  it('uses PATCH for metadata, POST for a new birth version and DELETE for sharing', async () => {
    const calls = installFetch((call) => {
      if (call.url.includes('/shares/')) return emptyResponse(204)
      if (call.url.endsWith('/birth-infos')) return jsonResponse({ ...detail, currentVersion: 2 }, 201)
      if (call.url.includes('/shares')) return jsonResponse(share, 201)
      return jsonResponse(detail, 200)
    })

    await updateProfile('profile-1', { notes: '新备注' }, 'csrf-update')
    await addBirthInfo('profile-1', birth, 'csrf-birth')
    await shareProfile('profile-1', { email: 'reader@example.test', access: 'view' }, 'csrf-share')
    await revokeProfileShare('profile-1', 'user 2', 'csrf-revoke')

    expect(calls[0]?.url).toBe('/api/v1/profiles/profile-1')
    expect(calls[0]?.init.method).toBe('PATCH')
    expect(JSON.parse(String(calls[0]?.init.body))).toEqual({ notes: '新备注' })
    expect(headerValue(calls[0]!, 'X-CSRF-Token')).toBe('csrf-update')

    expect(calls[1]?.url).toBe('/api/v1/profiles/profile-1/birth-infos')
    expect(calls[1]?.init.method).toBe('POST')
    expect(JSON.parse(String(calls[1]?.init.body))).toEqual({ birth })

    expect(calls[2]?.url).toBe('/api/v1/profiles/profile-1/shares')
    expect(calls[2]?.init.method).toBe('POST')
    expect(headerValue(calls[2]!, 'X-CSRF-Token')).toBe('csrf-share')

    expect(calls[3]?.url).toBe('/api/v1/profiles/profile-1/shares/user%202')
    expect(calls[3]?.init.method).toBe('DELETE')
    expect(headerValue(calls[3]!, 'X-CSRF-Token')).toBe('csrf-revoke')
  })

  it('deletes a profile with CSRF and parses 204', async () => {
    const calls = installFetch(() => emptyResponse(204))
    await expect(deleteProfile('profile-1', 'csrf-delete')).resolves.toBeUndefined()
    expect(calls[0]?.init.method).toBe('DELETE')
    expect(calls[0]?.url).toBe('/api/v1/profiles/profile-1')
    expect(headerValue(calls[0]!, 'X-CSRF-Token')).toBe('csrf-delete')
  })

  it('previews calendar without inventing an instant for an uncertain input', async () => {
    const uncertain = {
      ...conversion,
      input: { ...calendar, timeAccuracy: 'unknown' as const, time: '' },
      ganZhi: { year: '甲辰', month: '丙寅', day: '甲辰', basis: 'lunar-calendar-v1' },
      instant: undefined,
      warnings: ['出生时间未知，未生成 UTC 时刻。'],
    }
    const calls = installFetch(() => jsonResponse(uncertain, 200))
    const result = await previewCalendar(uncertain.input)
    expect(result.instant).toBeUndefined()
    expect(result.warnings).toHaveLength(1)
    expect(calls[0]?.url).toBe('/api/v1/calendar/convert')
    expect(calls[0]?.init.method).toBe('POST')
    expect(calls[0]?.init.credentials).toBe('include')
    expect(headerValue(calls[0]!, 'X-CSRF-Token')).toBeNull()
  })

  it('surfaces a server validation envelope without converting it to success', async () => {
    installFetch(() =>
      jsonResponse(
        { error: { code: 'validation_failed', message: '所选时区的当地时间不存在（夏令时跳变），请核对出生时间和时区', requestId: 'req_dst' } },
        422,
      ),
    )

    await expect(previewCalendar(calendar)).rejects.toMatchObject({
      status: 422,
      code: 'validation_failed',
      requestId: 'req_dst',
      message: '所选时区的当地时间不存在（夏令时跳变），请核对出生时间和时区',
    })
  })
})
