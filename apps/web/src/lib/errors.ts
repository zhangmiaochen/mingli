import { ApiError } from '@/api/http'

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

export function isUnauthorizedError(error: unknown): boolean {
  return error instanceof ApiError && error.isUnauthorized
}
