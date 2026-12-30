import type { AuthSession, SessionUser } from '@mingli/contracts'
import { reactive } from 'vue'

import { adminApi } from '../api/admin'
import { ApiError, setApiCsrfToken, setUnauthorizedHandler } from '../api/client'

export type AuthStatus = 'checking' | 'authenticated' | 'unauthenticated' | 'error'

export interface AuthNotice {
  tone: 'info' | 'warning'
  message: string
}

interface AuthState {
  status: AuthStatus
  user: SessionUser | null
  notice: AuthNotice | null
  restoreError: string
}

/**
 * The admin session token never leaves the HttpOnly cookie, and the CSRF token
 * stays in api/client memory. This reactive state only carries display data.
 */
export const authState = reactive<AuthState>({
  status: 'checking',
  user: null,
  notice: null,
  restoreError: '',
})

function applySession(session: AuthSession): void {
  authState.user = session.user
  authState.status = 'authenticated'
  authState.restoreError = ''
  setApiCsrfToken(session.csrfToken)
}

function clearSession(): void {
  authState.user = null
  authState.status = 'unauthenticated'
  authState.restoreError = ''
  setApiCsrfToken(null)
}

/** Global 401 handler: any authenticated call that expires drops back to the login screen. */
function handleUnauthorized(): void {
  if (authState.status !== 'authenticated') return
  clearSession()
  authState.notice = { tone: 'warning', message: '登录状态已失效，请重新登录。' }
}

setUnauthorizedHandler(handleUnauthorized)

export function clearAuthNotice(): void {
  authState.notice = null
}

/** Restores the admin session from the HttpOnly cookie via `/auth/me`. */
export async function restoreSession(): Promise<void> {
  authState.status = 'checking'
  authState.restoreError = ''
  try {
    applySession(await adminApi.me())
  } catch (error) {
    if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
      clearSession()
      if (error.status === 403) {
        authState.notice = { tone: 'warning', message: error.message }
      }
      return
    }
    authState.user = null
    authState.status = 'error'
    setApiCsrfToken(null)
    authState.restoreError =
      error instanceof ApiError ? error.message : '无法验证管理员会话，请稍后重试。'
  }
}

export async function login(email: string, password: string): Promise<void> {
  const session = await adminApi.login({ email: email.trim().toLowerCase(), password })
  applySession(session)
  authState.notice = null
}

export async function logout(): Promise<void> {
  try {
    await adminApi.logout()
  } catch (error) {
    // A 401 means the session was already gone; the global handler cleaned up.
    if (!(error instanceof ApiError) || error.status !== 401) throw error
  }
  if (authState.status === 'authenticated') {
    clearSession()
    authState.notice = { tone: 'info', message: '已安全退出管理后台。' }
  }
}

/**
 * Re-reads `/auth/me` so permission changes (including the current admin editing
 * their own roles) take effect without a full page reload.
 */
export async function refreshSession(): Promise<void> {
  try {
    applySession(await adminApi.me())
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      clearSession()
      authState.notice = { tone: 'warning', message: '登录状态已失效，请重新登录。' }
      return
    }
    if (error instanceof ApiError && error.status === 403) {
      clearSession()
      authState.notice = { tone: 'warning', message: error.message }
      return
    }
    throw error
  }
}

/** Leaves the restore-error screen and shows the login form. */
export function resetToLogin(): void {
  authState.user = null
  authState.restoreError = ''
  authState.status = 'unauthenticated'
  setApiCsrfToken(null)
}
