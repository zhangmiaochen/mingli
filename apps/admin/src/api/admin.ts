import type {
  AdminOverview,
  AuditLog,
  AuthSession,
  BackgroundTask,
  CreateUserInput,
  LoginInput,
  Paginated,
  Role,
  TaskEnqueueInput,
  User,
} from '@mingli/contracts'

import { apiFetch } from './client'

export const USER_PAGE_SIZE = 20
export const AUDIT_PAGE_SIZE = 50
export const TASK_PAGE_SIZE = 20

export interface PageParams {
  limit: number
  offset: number
}

/**
 * Optional audit-log filters. Action and actor are substring matches;
 * resourceType, result and requestId are exact. requestId is matched
 * case-insensitively by the backend, so an ID copied from an error message or
 * the X-Request-ID header finds every audit row written by that request.
 */
export interface AuditLogFilters {
  action?: string
  resourceType?: string
  result?: string
  actor?: string
  requestId?: string
  /** Inclusive lower / exclusive upper RFC3339 instants, converted from local calendar dates by the page. */
  from?: string
  to?: string
}

export const adminApi = {
  login(input: LoginInput): Promise<AuthSession> {
    // A 401 here means bad credentials, so the global session-expiry handler must stay quiet.
    return apiFetch<AuthSession>('/api/v1/admin/auth/login', {
      method: 'POST',
      body: input,
      handleUnauthorized: false,
    })
  },
  me(): Promise<AuthSession> {
    return apiFetch<AuthSession>('/api/v1/admin/auth/me', { handleUnauthorized: false })
  },
  logout(): Promise<void> {
    return apiFetch<void>('/api/v1/admin/auth/logout', { method: 'POST' })
  },
  overview(): Promise<AdminOverview> {
    return apiFetch<AdminOverview>('/api/v1/admin/overview')
  },
  roles(): Promise<Paginated<Role>> {
    return apiFetch<Paginated<Role>>('/api/v1/admin/roles')
  },
  users(params: PageParams): Promise<Paginated<User>> {
    return apiFetch<Paginated<User>>('/api/v1/admin/users', { query: { ...params } })
  },
  createUser(input: CreateUserInput): Promise<User> {
    return apiFetch<User>('/api/v1/admin/users', { method: 'POST', body: input })
  },
  updateUserRoles(id: string, roleCodes: string[]): Promise<User> {
    return apiFetch<User>(`/api/v1/admin/users/${encodeURIComponent(id)}/roles`, {
      method: 'PUT',
      body: { roleCodes },
    })
  },
  auditLogs(params: PageParams & AuditLogFilters): Promise<Paginated<AuditLog>> {
    return apiFetch<Paginated<AuditLog>>('/api/v1/admin/audit-logs', { query: { ...params } })
  },
  tasks(params: PageParams): Promise<Paginated<BackgroundTask>> {
    return apiFetch<Paginated<BackgroundTask>>('/api/v1/admin/tasks', { query: { ...params } })
  },
  enqueueEcho(input: TaskEnqueueInput, idempotencyKey?: string): Promise<BackgroundTask> {
    return apiFetch<BackgroundTask>('/api/v1/admin/tasks', {
      method: 'POST',
      body: input,
      headers: idempotencyKey !== undefined && idempotencyKey !== '' ? { 'Idempotency-Key': idempotencyKey } : undefined,
    })
  },
}
