import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AuthSession } from '@mingli/contracts'

vi.mock('@/api/auth', () => ({
  fetchSessionRequest: vi.fn(),
  loginRequest: vi.fn(),
  logoutRequest: vi.fn(),
}))

import { fetchSessionRequest, loginRequest, logoutRequest } from '@/api/auth'
import { ApiError } from '@/api/http'
import {
  authState,
  dismissRestoreError,
  handleUnauthorized,
  login,
  logout,
  resetAuthStore,
  restoreSession,
} from '@/stores/auth'
import { TEST_CSRF_TOKEN, makeSession } from '@/test/factories'

const fetchSessionMock = vi.mocked(fetchSessionRequest)
const loginMock = vi.mocked(loginRequest)
const logoutMock = vi.mocked(logoutRequest)

function networkError(): ApiError {
  return new ApiError({ status: 0, code: 'network_error', message: '无法连接服务，请检查网络后重试' })
}

function unauthenticated(): ApiError {
  return new ApiError({ status: 401, code: 'unauthenticated', message: '请先登录', requestId: 'req_me' })
}

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

beforeEach(() => {
  vi.clearAllMocks()
  resetAuthStore()
  localStorage.clear()
  sessionStorage.clear()
})

describe('session restore', () => {
  it('starts in the checking state so nothing is rendered before /auth/me answers', () => {
    expect(authState.status).toBe('checking')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
  })

  it('restores the user and keeps the CSRF token in memory only', async () => {
    const session = makeSession()
    fetchSessionMock.mockResolvedValueOnce(session)

    await restoreSession()

    expect(authState.status).toBe('authenticated')
    expect(authState.user).toEqual(session.user)
    expect(authState.csrfToken).toBe(TEST_CSRF_TOKEN)
    expect(authState.restoreError).toBe('')
    expect(fetchSessionMock).toHaveBeenCalledTimes(1)
    expect(localStorage.length).toBe(0)
    expect(sessionStorage.length).toBe(0)
  })

  it('treats a 401 from /auth/me as a normal guest state, not an error', async () => {
    fetchSessionMock.mockRejectedValueOnce(unauthenticated())

    await restoreSession()

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
    expect(authState.restoreError).toBe('')
    expect(authState.notice).toBe('')
  })

  it('surfaces transport failures as a retryable error state and can retry', async () => {
    fetchSessionMock.mockRejectedValueOnce(networkError())

    await restoreSession()
    expect(authState.status).toBe('error')
    expect(authState.restoreError).toBe('无法连接服务，请检查网络后重试')
    expect(authState.user).toBeNull()

    fetchSessionMock.mockResolvedValueOnce(makeSession())
    await restoreSession(true)
    expect(authState.status).toBe('authenticated')
    expect(authState.restoreError).toBe('')
    expect(authState.notice).toBe('')
  })

  it('deduplicates overlapping restore calls', async () => {
    const gate = deferred<AuthSession>()
    fetchSessionMock.mockReturnValueOnce(gate.promise)

    const first = restoreSession()
    const second = restoreSession()
    expect(fetchSessionMock).toHaveBeenCalledTimes(1)

    gate.resolve(makeSession())
    await Promise.all([first, second])
    expect(authState.status).toBe('authenticated')
  })

  it('lets the error screen hand over to manual login', async () => {
    fetchSessionMock.mockRejectedValueOnce(networkError())
    await restoreSession()
    expect(authState.status).toBe('error')

    dismissRestoreError()
    expect(authState.status).toBe('guest')
    expect(authState.restoreError).toBe('')
    expect(authState.notice).toBe('')
  })
})

describe('login', () => {
  it('stores the session from the login response without using browser storage', async () => {
    const session = makeSession()
    loginMock.mockResolvedValueOnce(session)

    await login('root@example.test', 'StrongPassw0rd-2026!')

    expect(loginMock).toHaveBeenCalledWith({
      email: 'root@example.test',
      password: 'StrongPassw0rd-2026!',
    })
    expect(authState.status).toBe('authenticated')
    expect(authState.user).toEqual(session.user)
    expect(authState.csrfToken).toBe(TEST_CSRF_TOKEN)
    expect(authState.notice).toBe('')
    expect(localStorage.length).toBe(0)
    expect(sessionStorage.length).toBe(0)
    expect(document.cookie).not.toContain('mingli_session')
  })

  it('leaves the guest state untouched when the credentials are rejected', async () => {
    fetchSessionMock.mockRejectedValueOnce(unauthenticated())
    await restoreSession()
    expect(authState.status).toBe('guest')

    loginMock.mockRejectedValueOnce(
      new ApiError({ status: 401, code: 'invalid_credentials', message: '邮箱或密码错误', requestId: 'req_bad' }),
    )

    await expect(login('root@example.test', 'wrong')).rejects.toBeInstanceOf(ApiError)
    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
  })
})

describe('logout', () => {
  async function signIn(): Promise<void> {
    fetchSessionMock.mockResolvedValueOnce(makeSession())
    await restoreSession()
    expect(authState.status).toBe('authenticated')
  }

  it('sends the CSRF token, exposes a loading flag, and clears the session', async () => {
    await signIn()
    const gate = deferred<void>()
    logoutMock.mockReturnValueOnce(gate.promise)

    const pending = logout()
    expect(authState.loggingOut).toBe(true)
    expect(logoutMock).toHaveBeenCalledWith(TEST_CSRF_TOKEN)

    gate.resolve(undefined)
    await pending

    expect(authState.loggingOut).toBe(false)
    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
    expect(authState.notice).toBe('已安全退出当前账号。')
    expect(authState.logoutError).toBe('')
  })

  it('keeps the session and shows a retryable error when logout fails', async () => {
    await signIn()
    logoutMock.mockRejectedValueOnce(networkError())

    await expect(logout()).rejects.toBeInstanceOf(ApiError)

    expect(authState.loggingOut).toBe(false)
    expect(authState.status).toBe('authenticated')
    expect(authState.user).not.toBeNull()
    expect(authState.csrfToken).toBe(TEST_CSRF_TOKEN)
    expect(authState.logoutError).toBe('无法连接服务，请检查网络后重试')
    expect(authState.logoutRequestId).toBe('')

    logoutMock.mockResolvedValueOnce(undefined)
    await logout()
    expect(authState.status).toBe('guest')
    expect(authState.logoutError).toBe('')
    expect(authState.notice).toBe('已安全退出当前账号。')
  })

  it('records the request id of a failed logout for support', async () => {
    await signIn()
    logoutMock.mockRejectedValueOnce(
      new ApiError({ status: 500, code: 'internal_error', message: '服务器内部错误', requestId: 'req_logout_500' }),
    )

    await expect(logout()).rejects.toBeInstanceOf(ApiError)
    expect(authState.logoutError).toBe('服务器内部错误')
    expect(authState.logoutRequestId).toBe('req_logout_500')
    expect(authState.status).toBe('authenticated')
  })

  it('treats a 401 on logout as already signed out', async () => {
    await signIn()
    logoutMock.mockRejectedValueOnce(
      new ApiError({ status: 401, code: 'unauthenticated', message: '登录状态已失效，请重新登录' }),
    )

    await expect(logout()).resolves.toBeUndefined()
    expect(authState.status).toBe('guest')
    expect(authState.notice).toBe('登录状态已失效，请重新登录。')
    expect(authState.logoutError).toBe('')
  })
})

describe('expired sessions', () => {
  it('drops the in-memory session and leaves an explanatory notice on 401', async () => {
    fetchSessionMock.mockResolvedValueOnce(makeSession())
    await restoreSession()

    handleUnauthorized()

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
    expect(authState.notice).toBe('登录状态已失效，请重新登录。')

    handleUnauthorized()
    expect(authState.notice).toBe('登录状态已失效，请重新登录。')
  })

  it('ignores 401s while already a guest', () => {
    resetAuthStore()
    authState.status = 'guest'
    authState.notice = '自定义提示'

    handleUnauthorized()
    expect(authState.status).toBe('guest')
    expect(authState.notice).toBe('自定义提示')
  })
})
