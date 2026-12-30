import type { AuthSession, LoginInput } from '@mingli/contracts'

import { apiRequest } from './http'
import { parseAuthSession } from './parsers'

export async function loginRequest(input: LoginInput): Promise<AuthSession> {
  const data = await apiRequest<unknown>('/auth/login', {
    method: 'POST',
    body: input,
    // 401 here means "wrong email or password", not "session expired".
    skipUnauthorizedHandler: true,
  })
  return parseAuthSession(data)
}

export async function fetchSessionRequest(): Promise<AuthSession> {
  const data = await apiRequest<unknown>('/auth/me', {
    skipUnauthorizedHandler: true,
  })
  return parseAuthSession(data)
}

export async function logoutRequest(csrfToken: string): Promise<void> {
  await apiRequest<void>('/auth/logout', {
    method: 'POST',
    csrfToken,
    skipUnauthorizedHandler: true,
  })
}
