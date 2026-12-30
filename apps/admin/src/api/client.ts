/**
 * Low-level JSON client for the admin API.
 *
 * Security invariants:
 * - the admin session lives only in the HttpOnly `mingli_admin_session` cookie;
 * - the CSRF token is kept in memory only and echoed via `X-CSRF-Token`;
 * - every request sends credentials so the cookie is attached in dev and prod.
 */

export interface ApiErrorInit {
  status: number
  code: string
  message: string
  requestId?: string
  details?: unknown
}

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

  /** True when the caller is authenticated but lacks the required permission. */
  get isForbidden(): boolean {
    return this.status === 403
  }

  /** True when the session is missing or has expired. */
  get isUnauthenticated(): boolean {
    return this.status === 401
  }
}

const STATUS_FALLBACK_MESSAGES: Record<number, string> = {
  400: '请求参数有误，请检查后重试。',
  401: '登录状态已失效，请重新登录。',
  403: '当前账号没有执行该操作的权限。',
  404: '请求的资源不存在或已被移除。',
  409: '数据状态冲突，请刷新后重试。',
  422: '提交的内容未通过校验，请检查后重试。',
  429: '操作过于频繁，请稍后重试。',
  500: '服务暂时不可用，请稍后重试。',
  502: '服务暂时不可用，请稍后重试。',
  503: '服务暂时不可用，请稍后重试。',
  504: '服务暂时不可用，请稍后重试。',
}

export function fallbackErrorMessage(status: number): string {
  const exact = STATUS_FALLBACK_MESSAGES[status]
  if (exact !== undefined) return exact
  if (status >= 500) return '服务暂时不可用，请稍后重试。'
  if (status === 0) return '无法连接到管理服务，请检查网络连接后重试。'
  return '请求失败，请稍后重试。'
}

function asRecord(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null
}

function asNonEmptyString(value: unknown): string | undefined {
  return typeof value === 'string' && value.trim() !== '' ? value.trim() : undefined
}

/**
 * Turns any error response body into an ApiError. The backend contract is
 * `{ error: { code, message, requestId } }`, but proxies and outages can return
 * plain text, HTML or nothing at all, so a readable fallback is always produced.
 */
export function parseApiError(status: number, body: unknown): ApiError {
  const root = asRecord(body)
  if (root !== null) {
    const nested = asRecord(root.error)
    const source = nested ?? root
    const rawError = root.error
    const code = asNonEmptyString(source.code) ?? 'unknown_error'
    const message =
      asNonEmptyString(source.message) ??
      (typeof rawError === 'string' ? asNonEmptyString(rawError) : undefined) ??
      asNonEmptyString(root.message) ??
      fallbackErrorMessage(status)
    const requestId = asNonEmptyString(source.requestId) ?? asNonEmptyString(root.requestId) ?? ''
    return new ApiError({ status, code, message, requestId, details: source.details })
  }
  if (typeof body === 'string') {
    const text = body.trim()
    // Never surface an HTML error page as if it were a domain message.
    if (text !== '' && !text.startsWith('<') && text.length <= 300) {
      return new ApiError({ status, code: 'unknown_error', message: text, requestId: '' })
    }
  }
  return new ApiError({ status, code: 'unknown_error', message: fallbackErrorMessage(status), requestId: '' })
}

/** Normalises unknown thrown values so pages always have a readable ApiError. */
export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) return error
  if (error instanceof DOMException && error.name === 'AbortError') {
    return new ApiError({ status: 0, code: 'aborted', message: '请求已取消。' })
  }
  return new ApiError({ status: 0, code: 'unexpected_error', message: '操作失败，请稍后重试。' })
}

type QueryValue = string | number | boolean | undefined | null

export interface ApiRequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Record<string, QueryValue>
  headers?: Record<string, string>
  /** Set to false for login/me where a 401 is a normal outcome, not session expiry. */
  handleUnauthorized?: boolean
  signal?: AbortSignal
}

let csrfToken: string | null = null
let unauthorizedHandler: (() => void) | null = null

/** Called by the auth store after login/me; the token is never persisted. */
export function setApiCsrfToken(token: string | null): void {
  csrfToken = token
}

export function setUnauthorizedHandler(handler: (() => void) | null): void {
  unauthorizedHandler = handler
}

function buildUrl(path: string, query?: Record<string, QueryValue>): string {
  if (query === undefined) return path
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) continue
    params.set(key, String(value))
  }
  const search = params.toString()
  return search === '' ? path : `${path}?${search}`
}

async function readResponseText(response: Response): Promise<string> {
  try {
    return await response.text()
  } catch {
    return ''
  }
}

export async function apiFetch<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const method = options.method ?? 'GET'
  const url = buildUrl(path, options.query)
  const headers: Record<string, string> = { Accept: 'application/json', ...options.headers }

  const isMutation = method !== 'GET'
  if (isMutation && csrfToken !== null) {
    headers['X-CSRF-Token'] = csrfToken
  }

  // FormData (file uploads) must keep the browser-generated multipart boundary, so the
  // body is passed through untouched and no JSON Content-Type is applied. CSRF still rides
  // on the X-CSRF-Token header above and a 401 still triggers the global session handler.
  let serializedBody: BodyInit | undefined
  if (typeof FormData !== 'undefined' && options.body instanceof FormData) {
    serializedBody = options.body
  } else if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    serializedBody = JSON.stringify(options.body)
  }

  let response: Response
  try {
    response = await fetch(url, {
      method,
      headers,
      body: serializedBody,
      credentials: 'include',
      signal: options.signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError({
      status: 0,
      code: 'network_error',
      message: '无法连接到管理服务，请检查网络连接后重试。',
    })
  }

  const raw = await readResponseText(response)
  const headerRequestId = response.headers.get('X-Request-ID') ?? ''

  if (!response.ok) {
    let parsedBody: unknown = undefined
    if (raw.trim() !== '') {
      try {
        parsedBody = JSON.parse(raw) as unknown
      } catch {
        parsedBody = raw
      }
    }
    const error = parseApiError(response.status, parsedBody)
    if (response.status === 401 && options.handleUnauthorized !== false) {
      unauthorizedHandler?.()
    }
    if (error.requestId === '' && headerRequestId !== '') {
      throw new ApiError({
        status: error.status,
        code: error.code,
        message: error.message,
        requestId: headerRequestId,
        details: error.details,
      })
    }
    throw error
  }

  if (response.status === 204 || raw.trim() === '') {
    return undefined as T
  }
  try {
    return JSON.parse(raw) as T
  } catch {
    throw new ApiError({
      status: response.status,
      code: 'invalid_response',
      message: '服务返回了无法解析的数据，请稍后重试。',
      requestId: headerRequestId,
    })
  }
}
