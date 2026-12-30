import { describe, expect, it } from 'vitest'

import { ApiError } from '../api/client'
import {
  DISPLAY_NAME_MAX_LENGTH,
  buildCreateUserPayload,
  containsEmailAccount,
  extractEmailAccount,
  getPasswordRuleStates,
  hasFieldErrors,
  normalizeEmail,
  normalizeRoleCodes,
  utf8ByteLength,
  validateCreateUser,
  validateDisplayName,
  validateEmail,
  validatePassword,
  validateRoleCodes,
} from '../lib/userForm'
import { createUserErrorHint, updateRolesErrorHint } from '../lib/userErrors'

const EMAIL = 'operator@example.test'
const STRONG_PASSWORD = 'StrongPassw0rd-2026!'

describe('email validation', () => {
  it('accepts a valid address and normalises case/whitespace', () => {
    expect(validateEmail('  Operator@Example.TEST ')).toBeUndefined()
    expect(normalizeEmail('  Operator@Example.TEST ')).toBe('operator@example.test')
  })

  it('rejects empty, malformed and too-long addresses', () => {
    expect(validateEmail('')).toBe('请输入邮箱地址。')
    expect(validateEmail('   ')).toBe('请输入邮箱地址。')
    expect(validateEmail('not-an-email')).toBe('请输入有效的邮箱地址。')
    expect(validateEmail('a@b')).toBe('请输入有效的邮箱地址。')
    expect(validateEmail('a b@example.test')).toBe('请输入有效的邮箱地址。')
    expect(validateEmail('a..b@example.test')).toBe('请输入有效的邮箱地址。')
    expect(validateEmail(`${'a'.repeat(250)}@example.test`)).toContain('过长')
  })
})

describe('display name validation', () => {
  it('requires 1–80 characters after trimming', () => {
    expect(validateDisplayName('运营管理员')).toBeUndefined()
    expect(validateDisplayName('   ')).toBe('显示名称长度必须在 1 到 80 个字符之间。')
    expect(validateDisplayName('管'.repeat(DISPLAY_NAME_MAX_LENGTH))).toBeUndefined()
    expect(validateDisplayName('管'.repeat(DISPLAY_NAME_MAX_LENGTH + 1))).toBe(
      '显示名称长度必须在 1 到 80 个字符之间。',
    )
  })
})

describe('password validation', () => {
  it('accepts a strong password that does not contain the email account', () => {
    expect(validatePassword(EMAIL, STRONG_PASSWORD)).toBeUndefined()
  })

  it('rejects passwords shorter than 12 characters', () => {
    expect(validatePassword(EMAIL, 'Abcdef12345')).toBe('密码至少需要 12 个字符。')
  })

  it('rejects passwords without both letters and digits', () => {
    expect(validatePassword(EMAIL, 'abcdefghijklm')).toBe('密码必须同时包含字母和数字。')
    expect(validatePassword(EMAIL, '123456789012')).toBe('密码必须同时包含字母和数字。')
  })

  it('rejects a password containing the email account part', () => {
    expect(validatePassword(EMAIL, 'operator-2026-xyz')).toBe('密码不能包含邮箱账号部分。')
    expect(validatePassword(EMAIL, 'Xoperator2026x')).toBe('密码不能包含邮箱账号部分。')
  })

  it('only applies the account-part rule when the account has 4+ characters', () => {
    expect(extractEmailAccount('abc@example.test')).toBe('abc')
    expect(containsEmailAccount('abc@example.test', 'abc-2026-strong')).toBe(false)
    expect(validatePassword('abc@example.test', 'abc-2026-strong')).toBeUndefined()
  })

  it('rejects passwords over 72 UTF-8 bytes even when shorter than 72 characters', () => {
    const password = `${'密'.repeat(30)}abc123`
    expect(Array.from(password).length).toBeGreaterThan(12)
    expect(utf8ByteLength(password)).toBeGreaterThan(72)
    expect(validatePassword(EMAIL, password)).toContain('72 字节')
  })

  it('accepts exactly 72 bytes and rejects 73', () => {
    const exactly72 = `${'密'.repeat(20)}Abcdefghij12` // 60 + 12 bytes
    expect(utf8ByteLength(exactly72)).toBe(72)
    expect(validatePassword(EMAIL, exactly72)).toBeUndefined()
    expect(utf8ByteLength(`${exactly72}x`)).toBe(73)
    expect(validatePassword(EMAIL, `${exactly72}x`)).toContain('72 字节')
  })

  it('exposes live rule states for the checklist', () => {
    const empty = getPasswordRuleStates(EMAIL, '')
    expect(empty.find((rule) => rule.key === 'length')?.met).toBe(false)
    expect(empty.find((rule) => rule.key === 'letter')?.met).toBe(false)
    expect(empty.find((rule) => rule.key === 'digit')?.met).toBe(false)
    expect(empty.find((rule) => rule.key === 'bytes')?.met).toBe(true)
    expect(empty.find((rule) => rule.key === 'noAccount')?.met).toBe(true)

    const strong = getPasswordRuleStates(EMAIL, STRONG_PASSWORD)
    expect(strong.every((rule) => rule.met)).toBe(true)

    const containsAccount = getPasswordRuleStates('strong@example.test', 'StrongPassw0rd')
    expect(containsAccount.find((rule) => rule.key === 'noAccount')?.met).toBe(false)
  })
})

describe('role validation and payload building', () => {
  it('requires at least one role and normalises duplicates', () => {
    expect(validateRoleCodes([])).toBe('至少需要选择一个角色。')
    expect(validateRoleCodes(['   '])).toBe('至少需要选择一个角色。')
    expect(validateRoleCodes(['reviewer'])).toBeUndefined()
    expect(normalizeRoleCodes([' reviewer ', 'reviewer', '', 'user'])).toEqual(['reviewer', 'user'])
  })

  it('collects per-field errors for an empty form', () => {
    const errors = validateCreateUser({ email: '', displayName: '', password: '', roleCodes: [] })
    expect(errors.email).toBe('请输入邮箱地址。')
    expect(errors.displayName).toContain('1 到 80')
    expect(errors.password).toContain('12')
    expect(errors.roleCodes).toBe('至少需要选择一个角色。')
    expect(hasFieldErrors(errors)).toBe(true)
  })

  it('returns no errors for a complete valid form', () => {
    const errors = validateCreateUser({
      email: '  Operator@Example.TEST ',
      displayName: '  运营管理员  ',
      password: STRONG_PASSWORD,
      roleCodes: ['user', 'reviewer', 'user'],
    })
    expect(errors).toEqual({})
    expect(hasFieldErrors(errors)).toBe(false)
  })

  it('normalises the create-user payload sent to the API', () => {
    expect(
      buildCreateUserPayload({
        email: '  Operator@Example.TEST ',
        displayName: '  运营管理员  ',
        password: STRONG_PASSWORD,
        roleCodes: ['user', ' reviewer ', 'user'],
      }),
    ).toEqual({
      email: 'operator@example.test',
      displayName: '运营管理员',
      password: STRONG_PASSWORD,
      roleCodes: ['user', 'reviewer'],
    })
  })
})

describe('server error hints', () => {
  function apiError(status: number, code: string): ApiError {
    return new ApiError({ status, code, message: '服务端消息', requestId: 'req-1' })
  }

  it('explains create-user conflicts and validation failures', () => {
    expect(createUserErrorHint(apiError(409, 'email_exists'))).toContain('邮箱已被使用')
    expect(createUserErrorHint(apiError(422, 'validation_failed'))).toContain('密码规则')
    expect(createUserErrorHint(apiError(403, 'forbidden'))).toContain('admin.users.manage')
    expect(createUserErrorHint(apiError(403, 'csrf_invalid'))).toContain('安全校验失败')
    expect(createUserErrorHint(apiError(0, 'network_error'))).toContain('未送达')
    expect(createUserErrorHint(apiError(500, 'internal_error'))).toContain('服务暂时不可用')
    expect(createUserErrorHint(apiError(400, 'invalid_request'))).toBe('')
  })

  it('explains the 409 last_super_admin rule explicitly', () => {
    const hint = updateRolesErrorHint(apiError(409, 'last_super_admin'))
    expect(hint).toContain('至少需要保留一名有效的超级管理员')
    expect(hint).toContain('授予超级管理员')
    expect(updateRolesErrorHint(apiError(422, 'validation_failed'))).toContain('角色选择')
    expect(updateRolesErrorHint(apiError(404, 'not_found'))).toContain('已被删除')
    expect(updateRolesErrorHint(apiError(403, 'forbidden'))).toContain('admin.users.manage')
    expect(updateRolesErrorHint(apiError(400, 'invalid_request'))).toBe('')
  })
})
