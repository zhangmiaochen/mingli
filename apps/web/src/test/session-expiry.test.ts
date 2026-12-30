import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { setUnauthorizedHandler } from '@/api/http'
import { createSampleCalculation, listSampleCalculations } from '@/api/sampleCalculations'
import { authState, handleUnauthorized, resetAuthStore } from '@/stores/auth'
import { makeUser } from '@/test/factories'
import { installFetch, jsonResponse } from '@/test/httpTestUtils'

function signIn(): void {
  resetAuthStore()
  authState.status = 'authenticated'
  authState.user = makeUser()
  authState.csrfToken = 'csrf-session-token'
}

beforeEach(() => {
  vi.unstubAllGlobals()
  signIn()
  // The store registers this itself; re-registering here keeps the test explicit.
  setUnauthorizedHandler(handleUnauthorized)
})

afterEach(() => {
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

describe('401 handling through the real HTTP layer', () => {
  it('ends the in-memory session when the history request reports an expired session', async () => {
    installFetch(() =>
      jsonResponse(
        { error: { code: 'unauthenticated', message: '登录状态已失效，请重新登录', requestId: 'req_expired_list' } },
        401,
      ),
    )

    await expect(listSampleCalculations({ limit: 8, offset: 0 })).rejects.toMatchObject({
      status: 401,
      code: 'unauthenticated',
      message: '登录状态已失效，请重新登录',
      requestId: 'req_expired_list',
    })

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
    expect(authState.notice).toBe('登录状态已失效，请重新登录。')
  })

  it('ends the session when a CSRF-protected submit reports 401', async () => {
    installFetch(() =>
      jsonResponse(
        { error: { code: 'unauthenticated', message: '请先登录', requestId: 'req_expired_create' } },
        401,
      ),
    )

    await expect(createSampleCalculation({ value: 42, note: '' }, 'csrf-session-token')).rejects.toMatchObject({
      status: 401,
      message: '请先登录',
    })

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.notice).toBe('登录状态已失效，请重新登录。')
  })

  it('does not end the session for a CSRF rejection (403) and keeps the server message', async () => {
    installFetch(() =>
      jsonResponse(
        { error: { code: 'csrf_invalid', message: '安全校验失败，请刷新页面后重试', requestId: 'req_csrf' } },
        403,
      ),
    )

    await expect(createSampleCalculation({ value: 42, note: '' }, 'stale-token')).rejects.toMatchObject({
      status: 403,
      code: 'csrf_invalid',
      message: '安全校验失败，请刷新页面后重试',
      requestId: 'req_csrf',
    })

    expect(authState.status).toBe('authenticated')
    expect(authState.user).not.toBeNull()
    expect(authState.csrfToken).toBe('csrf-session-token')
  })
})
