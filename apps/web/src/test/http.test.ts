import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import {
  ApiError,
  CSRF_HEADER,
  apiRequest,
  parseErrorPayload,
  setUnauthorizedHandler,
} from '@/api/http'
import { headerValue, installFetch, jsonResponse, textResponse } from '@/test/httpTestUtils'

beforeEach(() => {
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

afterEach(() => {
  setUnauthorizedHandler(null)
  vi.useRealTimers()
})

describe('parseErrorPayload', () => {
  it('keeps a well-formed backend envelope as-is', () => {
    const payload = parseErrorPayload(
      { error: { code: 'invalid_credentials', message: '邮箱或密码错误', requestId: 'req_123' } },
      401,
    )
    expect(payload).toEqual({
      code: 'invalid_credentials',
      message: '邮箱或密码错误',
      requestId: 'req_123',
    })
  })

  it('preserves details when the envelope includes them', () => {
    const payload = parseErrorPayload(
      { error: { code: 'validation_failed', message: '输入数值超出允许范围', requestId: 'req_1', details: { field: 'value' } } },
      422,
    )
    expect(payload.details).toEqual({ field: 'value' })
  })

  it.each([
    [null, 400, '请求内容不正确，请检查后重试'],
    [null, 401, '登录状态已失效，请重新登录'],
    [null, 403, '没有权限执行此操作'],
    [null, 404, '请求的资源不存在'],
    [null, 422, '提交的内容未通过校验，请检查后重试'],
    [null, 429, '操作过于频繁，请稍后重试'],
    [null, 500, '服务器内部错误，请稍后重试'],
    [null, 503, '服务暂时不可用，请稍后重试'],
    ['<html>bad gateway</html>', 502, '服务器内部错误，请稍后重试'],
    [{ error: 'not-an-object' }, 500, '服务器内部错误，请稍后重试'],
    [{}, 404, '请求的资源不存在'],
  ])('falls back to a readable Chinese message for malformed body %j with status %i', (body, status, message) => {
    const payload = parseErrorPayload(body, status)
    expect(payload.message).toBe(message)
    expect(payload.requestId).toBe('')
    expect(payload.code).not.toBe('')
    expect(/[\u3400-\u9fff]/.test(payload.message)).toBe(true)
  })

  it('never surfaces a non-Chinese server message', () => {
    const payload = parseErrorPayload(
      { error: { code: 'boom', message: 'upstream exploded', requestId: 'req_9' } },
      500,
    )
    expect(payload).toEqual({
      code: 'boom',
      message: '服务器内部错误，请稍后重试',
      requestId: 'req_9',
    })
  })

  it('fills a missing message, code or requestId from the envelope parts that do exist', () => {
    expect(
      parseErrorPayload({ error: { code: '', message: '   ', requestId: 42 } }, 422),
    ).toEqual({
      code: 'validation_failed',
      message: '提交的内容未通过校验，请检查后重试',
      requestId: '',
    })
  })
})

describe('apiRequest', () => {
  it('sends cookies and parses a successful JSON response', async () => {
    const calls = installFetch(() => jsonResponse({ ok: true }, 200))
    const result = await apiRequest<{ ok: boolean }>('/ping')
    expect(result).toEqual({ ok: true })

    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/ping')
    expect(call.init.method).toBe('GET')
    expect(call.init.credentials).toBe('include')
    expect(call.init.body).toBeUndefined()
    expect(headerValue(call, 'Accept')).toBe('application/json')
    expect(headerValue(call, 'Content-Type')).toBeNull()
    expect(headerValue(call, CSRF_HEADER)).toBeNull()
  })

  it('serializes JSON and attaches the CSRF header for mutations', async () => {
    const calls = installFetch(() => jsonResponse({ id: 'x' }, 201))
    await apiRequest('/sample-calculations', {
      method: 'POST',
      body: { value: 42, note: 'x' },
      csrfToken: 'csrf-abc',
    })

    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.init.method).toBe('POST')
    expect(call.init.credentials).toBe('include')
    expect(call.init.body).toBe('{"value":42,"note":"x"}')
    expect(headerValue(call, 'Content-Type')).toBe('application/json')
    expect(headerValue(call, CSRF_HEADER)).toBe('csrf-abc')
  })

  it('returns undefined for an empty 204 response', async () => {
    installFetch(
      () =>
        ({
          ok: true,
          status: 204,
          text: async () => '',
        }) as Response,
    )
    await expect(apiRequest<void>('/auth/logout', { method: 'POST', csrfToken: 'c' })).resolves.toBeUndefined()
  })

  it('throws a typed ApiError built from the error envelope', async () => {
    installFetch(() =>
      jsonResponse(
        { error: { code: 'validation_failed', message: '输入数值超出允许范围', requestId: 'req_422' } },
        422,
      ),
    )

    const error = await apiRequest('/sample-calculations', { method: 'POST', body: {} }).catch(
      (caught: unknown) => caught,
    )
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({
      status: 422,
      code: 'validation_failed',
      message: '输入数值超出允许范围',
      requestId: 'req_422',
    })
  })

  it('falls back to Chinese when an error response is HTML from a proxy', async () => {
    installFetch(() => textResponse('<html><body>503 Service Unavailable</body></html>', 503))
    await expect(apiRequest('/sample-calculations')).rejects.toMatchObject({
      status: 503,
      code: 'service_unavailable',
      message: '服务暂时不可用，请稍后重试',
      requestId: '',
    })
  })

  it('rejects a 200 response that is not JSON instead of returning garbage', async () => {
    installFetch(() => textResponse('<html>login page</html>', 200))
    await expect(apiRequest('/sample-calculations')).rejects.toMatchObject({
      status: 0,
      code: 'invalid_response',
      message: '服务返回的数据格式异常，请稍后重试',
    })
  })

  it('turns a transport failure into a readable network error', async () => {
    installFetch(() => {
      throw new TypeError('Failed to fetch')
    })
    const error = await apiRequest('/sample-calculations').catch((caught: unknown) => caught)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({
      status: 0,
      code: 'network_error',
      message: '无法连接服务，请检查网络后重试',
    })
  })

  it('turns an aborted request into a timeout error', async () => {
    vi.useFakeTimers()
    try {
      installFetch(
        (call) =>
          new Promise<Response>((_resolve, reject) => {
            call.init.signal?.addEventListener('abort', () => {
              reject(new DOMException('Aborted', 'AbortError'))
            })
          }),
      )
      const pending = apiRequest('/slow', { timeoutMs: 50 })
      const assertion = expect(pending).rejects.toMatchObject({
        status: 0,
        code: 'timeout',
        message: '请求超时，请检查网络后重试',
      })
      await vi.advanceTimersByTimeAsync(80)
      await assertion
    } finally {
      vi.useRealTimers()
    }
  })

  it('notifies the session handler once on 401 and then throws', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    installFetch(() =>
      jsonResponse(
        { error: { code: 'unauthenticated', message: '登录状态已失效，请重新登录', requestId: 'req_401' } },
        401,
      ),
    )

    await expect(apiRequest('/sample-calculations')).rejects.toMatchObject({
      status: 401,
      code: 'unauthenticated',
      message: '登录状态已失效，请重新登录',
      requestId: 'req_401',
    })
    expect(handler).toHaveBeenCalledTimes(1)
  })

  it('lets login, logout and /auth/me handle 401 themselves', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    installFetch(() =>
      jsonResponse(
        { error: { code: 'invalid_credentials', message: '邮箱或密码错误', requestId: 'req_1' } },
        401,
      ),
    )

    await expect(
      apiRequest('/auth/login', {
        method: 'POST',
        body: { email: 'root@example.test', password: 'wrong' },
        skipUnauthorizedHandler: true,
      }),
    ).rejects.toMatchObject({ status: 401, message: '邮箱或密码错误' })
    expect(handler).not.toHaveBeenCalled()
  })

  it('does not let a faulty 401 handler hide the original API error', async () => {
    setUnauthorizedHandler(() => {
      throw new Error('handler exploded')
    })
    installFetch(() =>
      jsonResponse({ error: { code: 'unauthenticated', message: '请先登录', requestId: 'r' } }, 401),
    )
    await expect(apiRequest('/sample-calculations')).rejects.toMatchObject({
      status: 401,
      message: '请先登录',
    })
  })
})
