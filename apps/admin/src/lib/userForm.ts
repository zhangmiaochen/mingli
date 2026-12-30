import type { CreateUserInput } from '@mingli/contracts'

export const PASSWORD_MIN_LENGTH = 12
export const PASSWORD_MAX_BYTES = 72
export const DISPLAY_NAME_MAX_LENGTH = 80

export type PasswordRuleKey = 'length' | 'bytes' | 'letter' | 'digit' | 'noAccount'

export interface PasswordRuleState {
  key: PasswordRuleKey
  label: string
  met: boolean
}

export interface CreateUserFormValues {
  email: string
  displayName: string
  password: string
  roleCodes: string[]
}

export interface CreateUserFieldErrors {
  email?: string
  displayName?: string
  password?: string
  roleCodes?: string
}

const EMAIL_PATTERN =
  /^[a-z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$/

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase()
}

export function utf8ByteLength(value: string): number {
  return new TextEncoder().encode(value).length
}

export function validateEmail(email: string): string | undefined {
  const normalized = normalizeEmail(email)
  if (normalized === '') return '请输入邮箱地址。'
  if (normalized.length > 254) return '邮箱地址过长（最多 254 个字符）。'
  if (normalized.includes('..') || !EMAIL_PATTERN.test(normalized)) return '请输入有效的邮箱地址。'
  return undefined
}

export function validateDisplayName(name: string): string | undefined {
  const length = Array.from(name.trim()).length
  if (length < 1 || length > DISPLAY_NAME_MAX_LENGTH) {
    return `显示名称长度必须在 1 到 ${DISPLAY_NAME_MAX_LENGTH} 个字符之间。`
  }
  return undefined
}

/** The local part of the email that the password must not contain. */
export function extractEmailAccount(email: string): string {
  const normalized = normalizeEmail(email)
  const at = normalized.indexOf('@')
  if (at <= 0) return ''
  return normalized.slice(0, at)
}

export function containsEmailAccount(email: string, password: string): boolean {
  const account = extractEmailAccount(email)
  // Mirrors the backend: the rule only applies when the account part has 4+ characters.
  return account.length >= 4 && password.toLowerCase().includes(account)
}

export function getPasswordRuleStates(email: string, password: string): PasswordRuleState[] {
  return [
    {
      key: 'length',
      label: `至少 ${PASSWORD_MIN_LENGTH} 个字符`,
      met: Array.from(password).length >= PASSWORD_MIN_LENGTH,
    },
    {
      key: 'bytes',
      label: `不超过 ${PASSWORD_MAX_BYTES} 字节`,
      met: utf8ByteLength(password) <= PASSWORD_MAX_BYTES,
    },
    { key: 'letter', label: '包含至少一个字母', met: /\p{L}/u.test(password) },
    { key: 'digit', label: '包含至少一个数字', met: /\p{Nd}/u.test(password) },
    { key: 'noAccount', label: '不包含邮箱账号部分', met: !containsEmailAccount(email, password) },
  ]
}

export function validatePassword(email: string, password: string): string | undefined {
  if (Array.from(password).length < PASSWORD_MIN_LENGTH) {
    return `密码至少需要 ${PASSWORD_MIN_LENGTH} 个字符。`
  }
  const bytes = utf8ByteLength(password)
  if (bytes > PASSWORD_MAX_BYTES) {
    return `密码不能超过 ${PASSWORD_MAX_BYTES} 字节（当前 ${bytes} 字节）。`
  }
  if (!/\p{L}/u.test(password) || !/\p{Nd}/u.test(password)) {
    return '密码必须同时包含字母和数字。'
  }
  if (containsEmailAccount(email, password)) {
    return '密码不能包含邮箱账号部分。'
  }
  return undefined
}

export function normalizeRoleCodes(roleCodes: readonly string[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of roleCodes) {
    const code = raw.trim()
    if (code === '' || seen.has(code)) continue
    seen.add(code)
    out.push(code)
  }
  return out
}

export function validateRoleCodes(roleCodes: readonly string[]): string | undefined {
  return normalizeRoleCodes(roleCodes).length === 0 ? '至少需要选择一个角色。' : undefined
}

export function validateCreateUser(values: CreateUserFormValues): CreateUserFieldErrors {
  const errors: CreateUserFieldErrors = {}
  const emailError = validateEmail(values.email)
  if (emailError !== undefined) errors.email = emailError
  const displayNameError = validateDisplayName(values.displayName)
  if (displayNameError !== undefined) errors.displayName = displayNameError
  const passwordError = validatePassword(values.email, values.password)
  if (passwordError !== undefined) errors.password = passwordError
  const roleError = validateRoleCodes(values.roleCodes)
  if (roleError !== undefined) errors.roleCodes = roleError
  return errors
}

export function hasFieldErrors(errors: CreateUserFieldErrors): boolean {
  return Object.keys(errors).length > 0
}

export function buildCreateUserPayload(values: CreateUserFormValues): CreateUserInput {
  return {
    email: normalizeEmail(values.email),
    displayName: values.displayName.trim(),
    password: values.password,
    roleCodes: normalizeRoleCodes(values.roleCodes),
  }
}
