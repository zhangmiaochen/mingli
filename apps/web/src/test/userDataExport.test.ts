import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError, apiDownload, setUnauthorizedHandler } from '@/api/http'
import { installFetch } from '@/test/httpTestUtils'

function jsonDownload(payload: string, filename: string): Response {
  return new Response(payload, {
    status: 200,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Content-Disposition': `attachment; filename="${filename}"`,
    },
  })
}

beforeEach(() => {
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

afterEach(() => {
  setUnauthorizedHandler(null)
})

describe('apiDownload', () => {
  it('downloads an attachment with cookies and keeps the server filename', async () => {
    const payload = '{"schemaVersion":"user-data-export-v1","profiles":[]}'
    const calls = installFetch(() =>
      jsonDownload(payload, 'mingli-user-export-20261230T120000Z.json'),
    )

    const file = await apiDownload('/me/export', 'mingli-user-export.json')

    expect(file.filename).toBe('mingli-user-export-20261230T120000Z.json')
    expect(await file.blob.text()).toBe(payload)
    const call = calls[0]
    expect(call).toBeDefined()
    if (!call) return
    expect(call.url).toBe('/api/v1/me/export')
    expect(call.init.method).toBe('GET')
    expect(call.init.credentials).toBe('include')
  })

  it('maps an error envelope to ApiError and surfaces it to the caller', async () => {
    installFetch(() =>
      new Response(
        JSON.stringify({
          error: {
            code: 'profile_encryption_unavailable',
            message: '人物档案加密尚未配置',
            requestId: 'req-export-503',
          },
        }),
        { status: 503, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    await expect(apiDownload('/me/export', 'fallback.json')).rejects.toMatchObject({
      status: 503,
      code: 'profile_encryption_unavailable',
      message: '人物档案加密尚未配置',
      requestId: 'req-export-503',
    })
  })

  it('notifies the session handler on 401', async () => {
    const handler = vi.fn()
    setUnauthorizedHandler(handler)
    installFetch(() =>
      new Response(
        JSON.stringify({ error: { code: 'unauthenticated', message: '登录状态已失效', requestId: 'req-401' } }),
        { status: 401, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    await expect(apiDownload('/me/export', 'fallback.json')).rejects.toBeInstanceOf(ApiError)
    expect(handler).toHaveBeenCalledTimes(1)
  })

  it('rejects non-JSON success responses instead of saving an HTML page', async () => {
    installFetch(() => new Response('<html>ok</html>', { status: 200, headers: { 'Content-Type': 'text/html' } }))

    await expect(apiDownload('/me/export', 'fallback.json')).rejects.toMatchObject({
      status: 0,
      code: 'invalid_response',
    })
  })

  it('falls back to the safe filename when the header is missing or unsafe', async () => {
    installFetch(() => new Response('{"ok":true}', { headers: { 'Content-Type': 'application/json' } }))
    expect((await apiDownload('/me/export', 'fallback.json')).filename).toBe('fallback.json')

    installFetch(() =>
      new Response('{"ok":true}', {
        headers: {
          'Content-Type': 'application/json',
          'Content-Disposition': 'attachment; filename="../escape.json"',
        },
      }),
    )
    expect((await apiDownload('/me/export', 'fallback.json')).filename).toBe('fallback.json')
  })
})
