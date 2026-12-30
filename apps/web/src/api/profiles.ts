import type {
  BirthInfo,
  BirthInfoPayload,
  CalendarConversion,
  CalendarInput,
  CreateProfileInput,
  CreateProfileShareInput,
  Paginated,
  Profile,
  ProfileDetail,
  ProfilePatch,
  ProfileShare,
} from '@mingli/contracts'

import { apiRequest } from './http'
import {
  parseBirthInfosPage,
  parseCalendarConversion,
  parseProfileDetail,
  parseProfileShare,
  parseProfileSharesPage,
  parseProfilesPage,
} from './profileParsers'

function profilePath(id: string, suffix = ''): string {
  return `/profiles/${encodeURIComponent(id)}${suffix}`
}

export async function listProfiles(): Promise<Paginated<Profile>> {
  const data = await apiRequest<unknown>('/profiles')
  return parseProfilesPage(data)
}

export async function getProfile(id: string): Promise<ProfileDetail> {
  const data = await apiRequest<unknown>(profilePath(id))
  return parseProfileDetail(data)
}

export async function createProfile(input: CreateProfileInput, csrfToken: string): Promise<ProfileDetail> {
  const data = await apiRequest<unknown>('/profiles', { method: 'POST', body: input, csrfToken })
  return parseProfileDetail(data)
}

export async function updateProfile(id: string, patch: ProfilePatch, csrfToken: string): Promise<ProfileDetail> {
  const data = await apiRequest<unknown>(profilePath(id), { method: 'PATCH', body: patch, csrfToken })
  return parseProfileDetail(data)
}

export async function deleteProfile(id: string, csrfToken: string): Promise<void> {
  await apiRequest<void>(profilePath(id), { method: 'DELETE', csrfToken })
}

export async function listBirthInfos(id: string): Promise<Paginated<BirthInfo>> {
  const data = await apiRequest<unknown>(profilePath(id, '/birth-infos'))
  return parseBirthInfosPage(data)
}

export async function addBirthInfo(
  id: string,
  birth: BirthInfoPayload,
  csrfToken: string,
): Promise<ProfileDetail> {
  const data = await apiRequest<unknown>(profilePath(id, '/birth-infos'), {
    method: 'POST',
    body: { birth },
    csrfToken,
  })
  return parseProfileDetail(data)
}

export async function listProfileShares(id: string): Promise<Paginated<ProfileShare>> {
  const data = await apiRequest<unknown>(profilePath(id, '/shares'))
  return parseProfileSharesPage(data)
}

export async function shareProfile(
  id: string,
  input: CreateProfileShareInput,
  csrfToken: string,
): Promise<ProfileShare> {
  const data = await apiRequest<unknown>(profilePath(id, '/shares'), {
    method: 'POST',
    body: input,
    csrfToken,
  })
  return parseProfileShare(data)
}

export async function revokeProfileShare(id: string, granteeId: string, csrfToken: string): Promise<void> {
  await apiRequest<void>(profilePath(id, `/shares/${encodeURIComponent(granteeId)}`), {
    method: 'DELETE',
    csrfToken,
  })
}

export async function previewCalendar(input: CalendarInput): Promise<CalendarConversion> {
  const data = await apiRequest<unknown>('/calendar/convert', { method: 'POST', body: input })
  return parseCalendarConversion(data)
}
