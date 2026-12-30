import { describe, expect, it } from 'vitest'

import {
  countCharacters,
  normalizeIntegerInput,
  validateLoginForm,
  validateSampleForm,
} from '@/lib/validation'

describe('validateSampleForm', () => {
  it('accepts an integer and trims the note before sending it', () => {
    const result = validateSampleForm(' 42 ', '  验证登录后写入链路  ')
    expect(result.ok).toBe(true)
    expect(result.values).toEqual({ value: 42, note: '验证登录后写入链路' })
    expect(result.errors).toEqual({ value: '', note: '' })
  })

  it('accepts both inclusive range boundaries', () => {
    expect(validateSampleForm('1000000', '').values).toEqual({ value: 1_000_000, note: '' })
    expect(validateSampleForm('-1000000', '').values).toEqual({ value: -1_000_000, note: '' })
  })

  it('normalizes full-width digits and minus / plus signs', () => {
    expect(validateSampleForm('４２', '').values?.value).toBe(42)
    expect(validateSampleForm('－３', '').values?.value).toBe(-3)
    expect(validateSampleForm('−5', '').values?.value).toBe(-5)
    expect(validateSampleForm('＋7', '').values?.value).toBe(7)
    expect(normalizeIntegerInput('　１２３　')).toBe('123')
  })

  it('normalizes negative zero to zero', () => {
    const result = validateSampleForm('-0', '')
    expect(result.ok).toBe(true)
    expect(Object.is(result.values?.value, 0)).toBe(true)
  })

  it('allows an empty or whitespace-only note', () => {
    expect(validateSampleForm('0', '    ').values).toEqual({ value: 0, note: '' })
  })

  it('counts notes in Unicode code points, matching Go rune counting', () => {
    expect(countCharacters('😀')).toBe(1)
    const emojiNote = '😀'.repeat(200)
    expect(validateSampleForm('1', emojiNote).ok).toBe(true)

    const tooLong = validateSampleForm('1', '😀'.repeat(201))
    expect(tooLong.ok).toBe(false)
    expect(tooLong.errors.value).toBe('')
    expect(tooLong.errors.note).toContain('201')
  })

  it('trims surrounding whitespace before enforcing the 200 character limit', () => {
    const padded = `   ${'字'.repeat(200)}   `
    expect(validateSampleForm('1', padded).ok).toBe(true)
    const over = validateSampleForm('1', `${'字'.repeat(201)}  `)
    expect(over.ok).toBe(false)
    expect(over.errors.note).toContain('200')
  })

  it.each([
    ['', '请输入 value。'],
    ['3.5', '需为整数'],
    ['1e3', '需为整数'],
    ['1,000', '需为整数'],
    ['abc', '需为整数'],
    ['1000001', '需在 −1,000,000 至 1,000,000 之间'],
    ['-1000001', '需在 −1,000,000 至 1,000,000 之间'],
    ['999999999999999999999', '超出可处理的整数范围'],
  ])('rejects the invalid value %j', (raw, expected) => {
    const result = validateSampleForm(raw, '')
    expect(result.ok).toBe(false)
    expect(result.values).toBeNull()
    expect(result.errors.value).toContain(expected)
  })

  it('reports value and note errors together', () => {
    const result = validateSampleForm('', '字'.repeat(201))
    expect(result.ok).toBe(false)
    expect(result.errors.value).not.toBe('')
    expect(result.errors.note).not.toBe('')
  })
})

describe('validateLoginForm', () => {
  it('requires both fields', () => {
    const result = validateLoginForm('', '')
    expect(result.ok).toBe(false)
    expect(result.errors.email).toBe('请输入邮箱。')
    expect(result.errors.password).toBe('请输入密码。')
  })

  it('rejects an invalid email address', () => {
    const result = validateLoginForm('not-an-email', 'secret')
    expect(result.ok).toBe(false)
    expect(result.errors.email).toContain('有效的邮箱地址')
    expect(result.errors.password).toBe('')
  })

  it('trims the email but never the password', () => {
    const result = validateLoginForm('  root@example.test  ', '  spaced pass  ')
    expect(result.ok).toBe(true)
    expect(result.values).toEqual({ email: 'root@example.test', password: '  spaced pass  ' })
  })

  it('does not enforce a minimum password length on login', () => {
    expect(validateLoginForm('root@example.test', 'x').ok).toBe(true)
  })
})
