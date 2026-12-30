import type { ApiErrorPayload } from '@mingli/contracts'

export const API_BASE = '/api/v1'
export const CSRF_HEADER = 'X-CSRF-Token'

const DEFAULT_TIMEOUT_MS = 15_000

export interface ApiErrorInit {
  status: number
  code: string
  message: string
  requestId?: string
  details?: unknown
}

/**
 * One error type for every failed request: HTTP error envelopes, non-JSON
 * gateway responses, network failures and client-side timeouts.
 * `status === 0` marks a transport-level failure (no HTTP response).
 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly requestId: string
  readonly details: unknown

  constructor(init: ApiErrorInit) {
    super(init.message)
    this.name = 'ApiError'
    this.status = init.status
    this.code = init.code
    this.requestId = init.requestId ?? ''
    this.details = init.details
  }

  get isUnauthorized(): boolean {
    return this.status === 401
  }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  /** JSON request body; omit for GET and body-less POSTs. */
  body?: unknown
  /** Sent as X-CSRF-Token. Comes from the login or /auth/me response and lives in memory only. */
  csrfToken?: string
  /** Login, logout and /auth/me handle 401 themselves; everything else notifies the session store. */
  skipUnauthorizedHandler?: boolean
  timeoutMs?: number
}

export interface DownloadedFile {
  blob: Blob
  filename: string
}

type UnauthorizedHandler = () => void

let unauthorizedHandler: UnauthorizedHandler | null = null

/** Registered once by the auth store so any protected request returning 401 ends the local session. */
export function setUnauthorizedHandler(handler: UnauthorizedHandler | null): void {
  unauthorizedHandler = handler
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function containsChinese(value: string): boolean {
  return /[\u3400-\u9fff]/.test(value)
}

function fallbackCode(status: number): string {
  switch (status) {
    case 400:
      return 'http_400'
    case 401:
      return 'unauthenticated'
    case 403:
      return 'forbidden'
    case 404:
      return 'not_found'
    case 409:
      return 'conflict'
    case 422:
      return 'validation_failed'
    case 429:
      return 'too_many_requests'
    default:
      return status >= 500 ? 'service_unavailable' : `http_${status}`
  }
}

/** Chinese, user-facing fallbacks for responses that carry no readable envelope. */
export function fallbackMessageForStatus(status: number): string {
  switch (status) {
    case 400:
      return '请求内容不正确，请检查后重试'
    case 401:
      return '登录状态已失效，请重新登录'
    case 403:
      return '没有权限执行此操作'
    case 404:
      return '请求的资源不存在'
    case 409:
      return '操作与当前数据状态冲突，请刷新后重试'
    case 422:
      return '提交的内容未通过校验，请检查后重试'
    case 429:
      return '操作过于频繁，请稍后重试'
    case 503:
      return '服务暂时不可用，请稍后重试'
    default:
      return status >= 500 ? '服务器内部错误，请稍后重试' : '请求未能完成，请稍后重试'
  }
}

/**
 * Turns any error body into a readable Chinese payload. A well-formed backend
 * envelope wins; a non-Chinese or missing message falls back to a status-based
 * Chinese sentence so raw English or HTML never reaches the interface.
 */
export function parseErrorPayload(body: unknown, status: number): ApiErrorPayload {
  const fallbackMessage = fallbackMessageForStatus(status)
  const fallback = { code: fallbackCode(status), message: fallbackMessage, requestId: '' }

  if (!isRecord(body) || !isRecord(body.error)) {
    return fallback
  }

  const raw = body.error
  const code = typeof raw.code === 'string' && raw.code.trim() !== '' ? raw.code.trim() : fallback.code
  const rawMessage = typeof raw.message === 'string' ? raw.message.trim() : ''
  const requestId = typeof raw.requestId === 'string' ? raw.requestId.trim() : ''
  const message = rawMessage !== '' && containsChinese(rawMessage) ? rawMessage : fallbackMessage

  const payload: ApiErrorPayload = { code, message, requestId }
  if (raw.details !== undefined) {
    payload.details = raw.details
  }
  return payload
}

const TIMEOUT_MESSAGE = '请求超时，请检查网络后重试'
const NETWORK_MESSAGE = '无法连接服务，请检查网络后重试'
const INVALID_RESPONSE_MESSAGE = '服务返回的数据格式异常，请稍后重试'

/**
 * The single fetch wrapper for the app. It always sends cookies
 * (`credentials: 'include'`), attaches the CSRF header for mutations, parses
 * the unified error envelope, and routes 401 responses to the auth store.
 */
export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const {
    method = 'GET',
    body,
    csrfToken,
    skipUnauthorizedHandler = false,
    timeoutMs = DEFAULT_TIMEOUT_MS,
  } = options

  const headers = new Headers({ Accept: 'application/json' })
  if (body !== undefined) {
    headers.set('Content-Type', 'application/json')
  }
  if (csrfToken) {
    headers.set(CSRF_HEADER, csrfToken)
  }

  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)

  try {
    let response: Response
    try {
      response = await fetch(`${API_BASE}${path}`, {
        method,
        headers,
        credentials: 'include',
        body: body === undefined ? undefined : JSON.stringify(body),
        signal: controller.signal,
      })
    } catch {
      if (controller.signal.aborted) {
        throw new ApiError({ status: 0, code: 'timeout', message: TIMEOUT_MESSAGE })
      }
      throw new ApiError({ status: 0, code: 'network_error', message: NETWORK_MESSAGE })
    }

    let raw = ''
    try {
      raw = await response.text()
    } catch {
      if (controller.signal.aborted) {
        throw new ApiError({ status: 0, code: 'timeout', message: TIMEOUT_MESSAGE })
      }
      throw new ApiError({ status: 0, code: 'network_error', message: NETWORK_MESSAGE })
    }

    let payload: unknown
    let hasJson = false
    if (raw.trim() !== '') {
      try {
        payload = JSON.parse(raw) as unknown
        hasJson = true
      } catch {
        hasJson = false
      }
    }

    if (!response.ok) {
      const info = parseErrorPayload(hasJson ? payload : null, response.status)
      const error = new ApiError({
        status: response.status,
        code: info.code,
        message: info.message,
        requestId: info.requestId,
        details: info.details,
      })
      if (response.status === 401 && !skipUnauthorizedHandler) {
        try {
          unauthorizedHandler?.()
        } catch {
          // A faulty handler must never hide the original API error.
        }
      }
      throw error
    }

    if (raw.trim() === '') {
      // 204 No Content (logout) and any other deliberate empty success.
      return undefined as T
    }
    if (!hasJson) {
      throw new ApiError({
        status: 0,
        code: 'invalid_response',
        message: INVALID_RESPONSE_MESSAGE,
      })
    }
    return payload as T
  } finally {
    clearTimeout(timer)
  }
}

function filenameFromDisposition(header: string | null, fallback: string): string {
  if (header === null) return fallback
  const match = /filename\s*=\s*"?([^";]+)"?/i.exec(header)
  if (match === null) return fallback
  let name = (match[1] ?? '').trim()
  try {
    name = decodeURIComponent(name)
  } catch {
    return fallback
  }
  if (name === '' || name.includes('/') || name.includes('\\') || name.includes('..')) return fallback
  return name
}

/**
 * GETs a same-origin attachment with cookies and returns its blob plus the
 * server-provided filename. Error envelopes follow the same ApiError and
 * 401-session rules as apiRequest. Used for user data exports.
 */
export async function apiDownload(
  path: string,
  fallbackFilename: string,
  options: { timeoutMs?: number } = {},
): Promise<DownloadedFile> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? DEFAULT_TIMEOUT_MS)
  try {
    let response: Response
    try {
      response = await fetch(`${API_BASE}${path}`, {
        method: 'GET',
        headers: new Headers({ Accept: 'application/json' }),
        credentials: 'include',
        signal: controller.signal,
      })
    } catch {
      if (controller.signal.aborted) {
        throw new ApiError({ status: 0, code: 'timeout', message: TIMEOUT_MESSAGE })
      }
      throw new ApiError({ status: 0, code: 'network_error', message: NETWORK_MESSAGE })
    }

    if (!response.ok) {
      let raw = ''
      try {
        raw = await response.text()
      } catch {
        // A failed error-body read still maps to a readable status fallback.
      }
      let payload: unknown
      if (raw.trim() !== '') {
        try {
          payload = JSON.parse(raw) as unknown
        } catch {
          payload = undefined
        }
      }
      const info = parseErrorPayload(payload ?? null, response.status)
      const error = new ApiError({
        status: response.status,
        code: info.code,
        message: info.message,
        requestId: info.requestId,
        details: info.details,
      })
      if (response.status === 401) {
        try {
          unauthorizedHandler?.()
        } catch {
          // Preserve the original API error if a session handler fails.
        }
      }
      throw error
    }

    const contentType = response.headers.get('Content-Type') ?? ''
    if (!contentType.toLowerCase().includes('application/json')) {
      throw new ApiError({ status: 0, code: 'invalid_response', message: INVALID_RESPONSE_MESSAGE })
    }
    let blob: Blob
    try {
      blob = await response.blob()
    } catch {
      if (controller.signal.aborted) {
        throw new ApiError({ status: 0, code: 'timeout', message: TIMEOUT_MESSAGE })
      }
      throw new ApiError({ status: 0, code: 'network_error', message: NETWORK_MESSAGE })
    }
    if (blob.size === 0) {
      throw new ApiError({ status: 0, code: 'invalid_response', message: INVALID_RESPONSE_MESSAGE })
    }
    return {
      blob,
      filename: filenameFromDisposition(response.headers.get('Content-Disposition'), fallbackFilename),
    }
  } finally {
    clearTimeout(timer)
  }
}
