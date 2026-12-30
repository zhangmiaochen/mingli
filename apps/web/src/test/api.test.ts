import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { fetchSessionRequest, loginRequest, logoutRequest } from '@/api/auth'
import { ApiError, setUnauthorizedHandler } from '@/api/http'
import {
  parseAuthSession,
  parseSampleCalculation,
  parseSampleCalculationPage,
} from '@/api/parsers'
import { createSampleCalculation, listSampleCalculations } from '@/api/sampleCalculations'
import { makeSample, makeSession, makeUser } from '@/test/factories'
import {
  emptyResponse,
  headerValue,
  installFetch,
  jsonResponse,
} from '@/test/httpTestUtils'

beforeEach(() => {
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

afterEach(() => {
  setUnauthorizedHandler(null)
})

describe('auth API', () => {
  it('logs in with JSON credentials and parses the session (including CSRF)', async () => {
    const session = makeSession()
    const calls = installFetch(() => jsonResponse(session, 200))

    const result = await loginRequest({ email: 'root@example.test', password: 'StrongPassw0rd-2026!' })

    expect(result).toEqual(session)
    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/auth/login')
    expect(call.init.method).toBe('POST')
    expect(call.init.credentials).toBe('include')
    expect(call.init.body).toBe('{"email":"root@example.test","password":"StrongPassw0rd-2026!"}')
    expect(headerValue(call, 'Content-Type')).toBe('application/json')
    expect(headerValue(call, 'X-CSRF-Token')).toBeNull()
  })

  it('does not treat a rejected login as an expired session', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    installFetch(() =>
      jsonResponse(
        { error: { code: 'invalid_credentials', message: '邮箱或密码错误', requestId: 'req_login' } },
        401,
      ),
    )

    await expect(
      loginRequest({ email: 'root@example.test', password: 'wrong-password' }),
    ).rejects.toMatchObject({ status: 401, code: 'invalid_credentials', message: '邮箱或密码错误' })
    expect(handler).not.toHaveBeenCalled()
  })

  it('restores a session with GET /auth/me and never calls the CSRF header', async () => {
    const session = makeSession()
    const calls = installFetch(() => jsonResponse(session, 200))

    await expect(fetchSessionRequest()).resolves.toEqual(session)

    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/auth/me')
    expect(call.init.method).toBe('GET')
    expect(call.init.credentials).toBe('include')
    expect(headerValue(call, 'X-CSRF-Token')).toBeNull()
  })

  it('reports an absent session as 401 without triggering a redirect handler', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    installFetch(() =>
      jsonResponse({ error: { code: 'unauthenticated', message: '请先登录', requestId: 'req_me' } }, 401),
    )

    await expect(fetchSessionRequest()).rejects.toMatchObject({ status: 401, code: 'unauthenticated' })
    expect(handler).not.toHaveBeenCalled()
  })

  it('logs out with POST + X-CSRF-Token and accepts 204 No Content', async () => {
    const calls = installFetch(() => emptyResponse(204))

    await expect(logoutRequest('csrf-from-me')).resolves.toBeUndefined()

    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/auth/logout')
    expect(call.init.method).toBe('POST')
    expect(call.init.credentials).toBe('include')
    expect(headerValue(call, 'X-CSRF-Token')).toBe('csrf-from-me')
    expect(headerValue(call, 'Content-Type')).toBeNull()
  })
})

describe('sample calculation API', () => {
  it('creates a sample record with the CSRF header and parses the versioned output', async () => {
    const record = makeSample({ input: { value: -3, note: '验证' }, output: { ...makeSample().output, result: -2 } })
    const calls = installFetch(() => jsonResponse(record, 201))

    const result = await createSampleCalculation({ value: -3, note: '验证' }, 'csrf-write')

    expect(result).toEqual(record)
    expect(result.output.result).toBe(-2)
    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/sample-calculations')
    expect(call.init.method).toBe('POST')
    expect(call.init.credentials).toBe('include')
    expect(call.init.body).toBe('{"value":-3,"note":"验证"}')
    expect(headerValue(call, 'X-CSRF-Token')).toBe('csrf-write')
  })

  it('lists records with explicit pagination parameters', async () => {
    const page = { items: [makeSample()], total: 1 }
    const calls = installFetch(() => jsonResponse(page, 200))

    const result = await listSampleCalculations({ limit: 8, offset: 16 })

    expect(result).toEqual(page)
    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/sample-calculations?limit=8&offset=16')
    expect(call.init.method).toBe('GET')
    expect(call.init.credentials).toBe('include')
    expect(headerValue(call, 'X-CSRF-Token')).toBeNull()
  })

  it('omits the query string when no pagination is supplied', async () => {
    const calls = installFetch(() => jsonResponse({ items: [], total: 0 }, 200))
    await expect(listSampleCalculations()).resolves.toEqual({ items: [], total: 0 })
    expect(calls[0]?.url).toBe('/api/v1/sample-calculations')
  })

  it('surfaces malformed success payloads as a readable invalid_response error', async () => {
    installFetch(() => jsonResponse({ id: 'only-an-id' }, 201))

    const error = await createSampleCalculation({ value: 1, note: '' }, 'csrf-write').catch(
      (caught: unknown) => caught,
    )
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({
      status: 0,
      code: 'invalid_response',
      message: '服务返回的数据格式异常，请稍后重试',
    })
  })
})

describe('response parsers', () => {
  it('parses a session and normalizes optional role / permission fields', () => {
    const user = makeUser()
    const session = parseAuthSession({
      user: {
        id: user.id,
        email: user.email,
        displayName: user.displayName,
        status: 'active',
        createdAt: user.createdAt,
        roles: [{ code: 'user', name: '普通用户', scope: 'user' }, { bad: true }],
      },
      csrfToken: 'csrf-x',
    })
    expect(session.csrfToken).toBe('csrf-x')
    expect(session.user.roles).toEqual([
      { code: 'user', name: '普通用户', scope: 'user', description: '' },
    ])
    expect(session.user.permissions).toEqual([])
  })

  it('rejects an auth response without a CSRF token', () => {
    expect(() => parseAuthSession({ user: makeUser(), csrfToken: '' })).toThrowError(ApiError)
  })

  it('rejects sample records missing required version / digest fields', () => {
    const record = makeSample()
    expect(() =>
      parseSampleCalculation({ ...record, output: { ...record.output, inputDigest: '' } }),
    ).toThrowError(ApiError)
    expect(() => parseSampleCalculation({ ...record, createdAt: '' })).toThrowError(ApiError)
  })

  it('rejects malformed pages', () => {
    expect(() => parseSampleCalculationPage({ items: {}, total: 1 })).toThrowError(ApiError)
    expect(() => parseSampleCalculationPage({ items: [], total: -1 })).toThrowError(ApiError)
    expect(() => parseSampleCalculationPage({ items: [{ id: 'x' }], total: 1 })).toThrowError(ApiError)
  })

  it('accepts an empty page', () => {
    expect(parseSampleCalculationPage({ items: [], total: 0 })).toEqual({ items: [], total: 0 })
  })
})
