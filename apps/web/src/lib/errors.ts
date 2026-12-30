import { ApiError } from '@/api/http'

export interface DisplayError {
  message: string
  requestId: string
}

/** Every API error already carries a readable Chinese sentence; anything else uses the caller's fallback. */
export function getErrorMessage(error: unknown, fallback = '操作失败，请稍后重试'): string {
  if (error instanceof ApiError && error.message.trim() !== '') {
    return error.message
  }
  return fallback
}

export function getRequestId(error: unknown): string {
  return error instanceof ApiError ? error.requestId : ''
}

export function toDisplayError(error: unknown, fallback: string): DisplayError {
  return { message: getErrorMessage(error, fallback), requestId: getRequestId(error) }
}

export function isUnauthorizedError(error: unknown): boolean {
  return error instanceof ApiError && error.isUnauthorized
}

/**
 * Profile 403s mean "you may no longer do this" (owner revoked, access
 * downgraded). CSRF 403s are a different failure and are shown as a normal
 * security-check error instead of triggering a permission refresh.
 */
export function isForbiddenError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 403 && error.code !== 'csrf_invalid'
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404
}

export function isApiErrorCode(error: unknown, code: string): boolean {
  return error instanceof ApiError && error.code === code
}
