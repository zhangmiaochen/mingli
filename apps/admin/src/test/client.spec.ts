import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  ApiError,
  apiFetch,
  parseApiError,
  setApiCsrfToken,
  setUnauthorizedHandler,
  toApiError,
} from '../api/client'

function mockResponse(status: number, body: string, headers: Record<string, string> = {}): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: (name: string) => headers[name] ?? null },
    text: async () => body,
  } as unknown as Response
}

function stubFetch(response: Response | (() => Promise<Response>)) {
  const mock = vi.fn(
    typeof response === 'function' ? response : async () => response,
  )
  vi.stubGlobal('fetch', mock)
  return mock
}

function firstCall(mock: ReturnType<typeof vi.fn>): { url: string; init: RequestInit } {
  const call = mock.mock.calls[0] as [string, RequestInit] | undefined
  if (call === undefined) throw new Error('fetch was not called')
  return { url: call[0], init: call[1] }
}

afterEach(() => {
  setApiCsrfToken(null)
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

describe('parseApiError', () => {
  it('parses the backend error envelope including details', () => {
    const error = parseApiError(409, {
      error: {
        code: 'last_super_admin',
        message: '不能移除最后一个有效的超级管理员',
        requestId: 'req-409',
        details: { remainingSuperAdmins: 1 },
      },
    })
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({
      status: 409,
      code: 'last_super_admin',
      message: '不能移除最后一个有效的超级管理员',
      requestId: 'req-409',
      details: { remainingSuperAdmins: 1 },
    })
    expect(error.isForbidden).toBe(false)
    expect(error.isUnauthenticated).toBe(false)
  })

  it('flags 401 and 403 responses for the caller', () => {
    expect(parseApiError(401, { error: { code: 'unauthenticated', message: '请先登录' } }).isUnauthenticated).toBe(true)
    expect(parseApiError(403, { error: { code: 'forbidden', message: '无权限' } }).isForbidden).toBe(true)
  })

  it('fills missing code/message/requestId from status fallbacks', () => {
    const forbidden = parseApiError(403, { error: { code: 'forbidden' } })
    expect(forbidden.code).toBe('forbidden')
    expect(forbidden.message).toBe('当前账号没有执行该操作的权限。')
    expect(forbidden.requestId).toBe('')

    const empty = parseApiError(500, undefined)
    expect(empty).toMatchObject({
      status: 500,
      code: 'unknown_error',
      message: '服务暂时不可用，请稍后重试。',
    })
  })

  it('never surfaces an HTML error page as a domain message', () => {
    const error = parseApiError(502, '<html><body>502 Bad Gateway</body></html>')
    expect(error.message).toBe('服务暂时不可用，请稍后重试。')
    expect(error.code).toBe('unknown_error')
    expect(error.requestId).toBe('')
  })

  it('uses a short plain-text body, and a nested error string, as the message', () => {
    expect(parseApiError(400, 'plain failure text').message).toBe('plain failure text')
    expect(parseApiError(403, { error: 'denied by proxy' }).message).toBe('denied by proxy')
  })

  it('tolerates odd payload shapes without throwing', () => {
    expect(() => parseApiError(422, ['not', 'an', 'envelope'])).not.toThrow()
    expect(parseApiError(422, null).status).toBe(422)
    expect(parseApiError(422, 123).code).toBe('unknown_error')
  })
})

describe('toApiError', () => {
  it('returns the same ApiError and wraps unknown thrown values', () => {
    const known = new ApiError({ status: 422, code: 'validation_failed', message: '校验失败' })
    expect(toApiError(known)).toBe(known)
    const unknown = toApiError(new Error('boom'))
    expect(unknown).toBeInstanceOf(ApiError)
    expect(unknown).toMatchObject({ status: 0, code: 'unexpected_error' })
  })

  it('maps an aborted request to a cancellable error', () => {
    const aborted = toApiError(new DOMException('aborted', 'AbortError'))
    expect(aborted.code).toBe('aborted')
    expect(aborted.status).toBe(0)
  })
})

describe('apiFetch', () => {
  it('sends credentials, CSRF header and JSON body on mutations', async () => {
    const fetchMock = stubFetch(mockResponse(201, '{"id":"task-1"}'))
    setApiCsrfToken('csrf-token-1')

    const result = await apiFetch<{ id: string }>('/api/v1/admin/tasks', {
      method: 'POST',
      body: { type: 'system.echo', payload: { message: 'hello' } },
      query: { limit: 20, offset: 0, ignored: undefined },
      headers: { 'Idempotency-Key': 'idem-1' },
    })

    expect(result).toEqual({ id: 'task-1' })
    const { url, init } = firstCall(fetchMock)
    expect(url).toBe('/api/v1/admin/tasks?limit=20&offset=0')
    expect(init.credentials).toBe('include')
    expect(init.method).toBe('POST')
    expect(init.headers).toMatchObject({
      Accept: 'application/json',
      'Content-Type': 'application/json',
      'X-CSRF-Token': 'csrf-token-1',
      'Idempotency-Key': 'idem-1',
    })
    expect(init.body).toBe(JSON.stringify({ type: 'system.echo', payload: { message: 'hello' } }))
  })

  it('does not add CSRF to GET and omits unset query values', async () => {
    const fetchMock = stubFetch(mockResponse(200, '{"items":[],"total":0}'))
    setApiCsrfToken('csrf-token-1')

    await apiFetch('/api/v1/admin/users', { query: { limit: 20, offset: 0, cursor: undefined } })

    const { url, init } = firstCall(fetchMock)
    expect(url).toBe('/api/v1/admin/users?limit=20&offset=0')
    expect(init.method).toBe('GET')
    expect(init.credentials).toBe('include')
    expect(init.headers).not.toHaveProperty('X-CSRF-Token')
    expect(init.body).toBeUndefined()
  })

  it('resolves 204 responses to undefined', async () => {
    stubFetch(mockResponse(204, ''))
    await expect(apiFetch<void>('/api/v1/admin/auth/logout', { method: 'POST' })).resolves.toBeUndefined()
  })

  it('throws a parsed ApiError and triggers the 401 handler only when enabled', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    stubFetch(
      mockResponse(401, JSON.stringify({ error: { code: 'unauthenticated', message: '登录状态已失效，请重新登录', requestId: 'req-401' } })),
    )

    await expect(apiFetch('/api/v1/admin/overview')).rejects.toMatchObject({
      status: 401,
      code: 'unauthenticated',
      message: '登录状态已失效，请重新登录',
      requestId: 'req-401',
    })
    expect(handler).toHaveBeenCalledTimes(1)
  })

  it('keeps the login 401 away from the session-expiry handler', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    stubFetch(
      mockResponse(401, JSON.stringify({ error: { code: 'invalid_credentials', message: '邮箱或密码错误', requestId: 'req-login' } })),
    )

    await expect(
      apiFetch('/api/v1/admin/auth/login', {
        method: 'POST',
        body: { email: 'root@example.test', password: 'wrong' },
        handleUnauthorized: false,
      }),
    ).rejects.toMatchObject({ code: 'invalid_credentials', status: 401 })
    expect(handler).not.toHaveBeenCalled()
  })

  it('uses the X-Request-ID header when the error body is not JSON', async () => {
    stubFetch(mockResponse(503, '<html>Service Unavailable</html>', { 'X-Request-ID': 'hdr-503' }))

    await expect(apiFetch('/api/v1/admin/overview')).rejects.toMatchObject({
      status: 503,
      code: 'unknown_error',
      message: '服务暂时不可用，请稍后重试。',
      requestId: 'hdr-503',
    })
  })

  it('maps network failures to a retryable ApiError', async () => {
    stubFetch(async () => {
      throw new TypeError('Failed to fetch')
    })

    await expect(apiFetch('/api/v1/admin/overview')).rejects.toMatchObject({
      status: 0,
      code: 'network_error',
    })
  })

  it('rejects a successful response whose body is not valid JSON', async () => {
    stubFetch(mockResponse(200, 'not-json', { 'X-Request-ID': 'hdr-bad' }))
    await expect(apiFetch('/api/v1/admin/overview')).rejects.toMatchObject({
      status: 200,
      code: 'invalid_response',
      requestId: 'hdr-bad',
    })
  })
})
