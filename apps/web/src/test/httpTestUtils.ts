import { vi } from 'vitest'

export interface RecordedCall {
  url: string
  init: RequestInit
}

type Responder = (call: RecordedCall) => Response | Promise<Response>

/**
 * Installs a fetch double and records every call, so tests can assert on the
 * URL, credentials mode, CSRF header and serialized body without a real server.
 */
export function installFetch(responder: Responder): RecordedCall[] {
  const calls: RecordedCall[] = []
  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url
    const call: RecordedCall = { url, init: init ?? {} }
    calls.push(call)
    return responder(call)
  })
  vi.stubGlobal('fetch', fetchMock)
  return calls
}

export function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as Response
}

export function textResponse(rawBody: string, status: number): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => rawBody,
  } as Response
}

export function emptyResponse(status = 204): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => '',
  } as Response
}

export function headerValue(call: RecordedCall, name: string): string | null {
  return new Headers(call.init.headers).get(name)
}
