import { reactive } from 'vue'
import type { AuthSession, SessionUser } from '@mingli/contracts'

import { fetchSessionRequest, loginRequest, logoutRequest } from '@/api/auth'
import { ApiError, setUnauthorizedHandler } from '@/api/http'
import { getErrorMessage, getRequestId } from '@/lib/errors'

export type AuthStatus = 'checking' | 'authenticated' | 'guest' | 'error'

export interface AuthState {
  status: AuthStatus
  user: SessionUser | null
  /** In memory only — deliberately never written to localStorage/sessionStorage. */
  csrfToken: string
  /** One-shot message shown on the login page (expired session, safe logout). */
  notice: string
  restoreError: string
  logoutError: string
  logoutRequestId: string
  loggingOut: boolean
}

export const authState = reactive<AuthState>({
  status: 'checking',
  user: null,
  csrfToken: '',
  notice: '',
  restoreError: '',
  logoutError: '',
  logoutRequestId: '',
  loggingOut: false,
})

const SESSION_EXPIRED_NOTICE = '登录状态已失效，请重新登录。'
const LOGGED_OUT_NOTICE = '已安全退出当前账号。'

function applySession(session: AuthSession): void {
  authState.user = session.user
  authState.csrfToken = session.csrfToken
  authState.status = 'authenticated'
}

function clearSession(): void {
  authState.user = null
  authState.csrfToken = ''
  authState.logoutError = ''
  authState.logoutRequestId = ''
}

let restoreInFlight: Promise<void> | null = null

/**
 * Called once when the app mounts (App.vue). The boot screen stays up until
 * /auth/me settles, so the login form never flashes for a signed-in user.
 * A 401 means "guest"; any other failure is surfaced as a retryable error
 * state instead of guessing.
 */
export async function restoreSession(force = false): Promise<void> {
  if (restoreInFlight !== null) {
    return restoreInFlight
  }
  if (!force && (authState.status === 'authenticated' || authState.status === 'guest')) {
    return
  }

  authState.status = 'checking'
  authState.restoreError = ''

  const run = (async () => {
    try {
      const session = await fetchSessionRequest()
      applySession(session)
      authState.notice = ''
    } catch (error) {
      authState.user = null
      authState.csrfToken = ''
      if (error instanceof ApiError && error.isUnauthorized) {
        authState.status = 'guest'
      } else {
        authState.restoreError = getErrorMessage(error, '无法恢复会话，请稍后重试。')
        authState.status = 'error'
      }
    }
  })()

  restoreInFlight = run
  try {
    await run
  } finally {
    restoreInFlight = null
  }
}

export async function login(email: string, password: string): Promise<void> {
  const session = await loginRequest({ email, password })
  applySession(session)
  authState.notice = ''
  authState.restoreError = ''
  authState.logoutError = ''
  authState.logoutRequestId = ''
}

/**
 * Logout requires the CSRF token. A 401 means the server session is already
 * gone, which is a successful outcome for the user; transport/server failures
 * keep the local session and surface a retryable error.
 */
export async function logout(): Promise<void> {
  if (authState.loggingOut) {
    return
  }
  authState.loggingOut = true
  authState.logoutError = ''
  authState.logoutRequestId = ''

  try {
    await logoutRequest(authState.csrfToken)
    clearSession()
    authState.status = 'guest'
    authState.notice = LOGGED_OUT_NOTICE
  } catch (error) {
    if (error instanceof ApiError && error.isUnauthorized) {
      clearSession()
      authState.status = 'guest'
      authState.notice = SESSION_EXPIRED_NOTICE
      return
    }
    authState.logoutError = getErrorMessage(error, '退出登录失败，请稍后重试。')
    authState.logoutRequestId = getRequestId(error)
    throw error
  } finally {
    authState.loggingOut = false
  }
}

/** A protected request returned 401: drop the in-memory session; App.vue routes to login. */
export function handleUnauthorized(): void {
  if (authState.status !== 'authenticated') {
    return
  }
  clearSession()
  authState.status = 'guest'
  authState.notice = SESSION_EXPIRED_NOTICE
}

/** Used by the restore-error screen: let the user go to the login form and try manually. */
export function dismissRestoreError(): void {
  if (authState.status !== 'error') {
    return
  }
  authState.restoreError = ''
  authState.status = 'guest'
  authState.notice = ''
}

/** Test helper only. The running app never calls this. */
export function resetAuthStore(): void {
  restoreInFlight = null
  authState.status = 'checking'
  authState.user = null
  authState.csrfToken = ''
  authState.notice = ''
  authState.restoreError = ''
  authState.logoutError = ''
  authState.logoutRequestId = ''
  authState.loggingOut = false
}

// Any 401 from a protected endpoint (sample list/create) ends the local session.
setUnauthorizedHandler(handleUnauthorized)
