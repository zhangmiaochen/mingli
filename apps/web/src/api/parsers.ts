import type {
  AuthSession,
  Paginated,
  Role,
  RoleScope,
  SampleCalculation,
  SessionUser,
} from '@mingli/contracts'

import { ApiError } from './http'

const INVALID_RESPONSE_MESSAGE = '服务返回的数据格式异常，请稍后重试'

function invalidResponse(): never {
  throw new ApiError({ status: 0, code: 'invalid_response', message: INVALID_RESPONSE_MESSAGE })
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function requireString(value: unknown): string {
  if (typeof value !== 'string' || value === '') {
    invalidResponse()
  }
  return value
}

function optionalString(value: unknown, fallback = ''): string {
  return typeof value === 'string' ? value : fallback
}

function parseRole(value: unknown): Role | null {
  if (!isRecord(value)) {
    return null
  }
  if (typeof value.code !== 'string' || typeof value.name !== 'string') {
    return null
  }
  const scope: RoleScope = value.scope === 'admin' ? 'admin' : 'user'
  return {
    code: value.code,
    name: value.name,
    scope,
    description: optionalString(value.description),
  }
}

/**
 * Runtime guard for the session payload. The contract package is types-only,
 * so a proxy or a future backend version returning an unexpected shape must
 * fail as a readable API error instead of crashing the interface.
 */
export function parseSessionUser(value: unknown): SessionUser {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const id = requireString(value.id)
  const email = requireString(value.email)
  const displayName = requireString(value.displayName)
  if (!Array.isArray(value.roles)) {
    invalidResponse()
  }
  const roles = value.roles.map(parseRole).filter((role): role is Role => role !== null)
  const permissions = Array.isArray(value.permissions)
    ? value.permissions.filter((item): item is string => typeof item === 'string')
    : []

  return {
    id,
    email,
    displayName,
    status: value.status === 'active' ? 'active' : 'disabled',
    createdAt: optionalString(value.createdAt),
    roles,
    permissions,
  }
}

export function parseAuthSession(value: unknown): AuthSession {
  if (!isRecord(value)) {
    invalidResponse()
  }
  if (typeof value.csrfToken !== 'string' || value.csrfToken === '') {
    invalidResponse()
  }
  return {
    user: parseSessionUser(value.user),
    csrfToken: value.csrfToken,
  }
}

export function parseSampleCalculation(value: unknown): SampleCalculation {
  if (!isRecord(value)) {
    invalidResponse()
  }
  const id = requireString(value.id)
  const input = value.input
  const output = value.output
  if (!isRecord(input) || !isRecord(output)) {
    invalidResponse()
  }
  if (typeof input.value !== 'number' || !Number.isFinite(input.value)) {
    invalidResponse()
  }
  if (typeof output.result !== 'number' || !Number.isFinite(output.result)) {
    invalidResponse()
  }

  const formula = requireString(output.formula)
  const algorithmVersion = requireString(output.algorithmVersion)
  const ruleVersion = requireString(output.ruleVersion)
  const inputDigest = requireString(output.inputDigest)
  const createdAt = requireString(value.createdAt)

  return {
    id,
    userId: optionalString(value.userId),
    input: {
      value: input.value,
      note: optionalString(input.note),
    },
    output: {
      result: output.result,
      formula,
      algorithmVersion,
      ruleVersion,
      inputDigest,
    },
    algorithmVersion: optionalString(value.algorithmVersion, algorithmVersion),
    ruleVersion: optionalString(value.ruleVersion, ruleVersion),
    createdAt,
  }
}

export function parseSampleCalculationPage(value: unknown): Paginated<SampleCalculation> {
  if (!isRecord(value) || !Array.isArray(value.items)) {
    invalidResponse()
  }
  if (typeof value.total !== 'number' || !Number.isInteger(value.total) || value.total < 0) {
    invalidResponse()
  }
  return {
    items: value.items.map(parseSampleCalculation),
    total: value.total,
  }
}
