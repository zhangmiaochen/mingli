import type { LoginInput, SampleCalculationInput } from '@mingli/contracts'

/** Mirrors pkg/core/samplecalc: integer value in [-1_000_000, 1_000_000], note ≤ 200 runes after trim. */
export const SAMPLE_VALUE_MIN = -1_000_000
export const SAMPLE_VALUE_MAX = 1_000_000
export const SAMPLE_NOTE_MAX_LENGTH = 200

export interface SampleFormErrors {
  value: string
  note: string
}

export interface SampleFormValidation {
  ok: boolean
  values: SampleCalculationInput | null
  errors: SampleFormErrors
}

/** Count Unicode code points the way Go counts runes (an emoji is one character, not two). */
export function countCharacters(value: string): number {
  return Array.from(value).length
}

/**
 * Accepts ASCII or full-width digits and minus/plus signs so Chinese IME input
 * works. Everything else is validated strictly: integers only, no separators,
 * no scientific notation, no decimals.
 */
export function normalizeIntegerInput(raw: string): string {
  return raw
    .trim()
    .replace(/[０-９]/g, (char) => String.fromCharCode(char.charCodeAt(0) - 0xfee0))
    .replace(/＋/g, '+')
    .replace(/[－−]/g, '-')
}

export function validateSampleForm(rawValue: string, rawNote: string): SampleFormValidation {
  const errors: SampleFormErrors = { value: '', note: '' }
  const normalizedValue = normalizeIntegerInput(rawValue)
  let value: number | null = null

  if (normalizedValue === '') {
    errors.value = '请输入 value。'
  } else if (!/^[+-]?\d+$/.test(normalizedValue)) {
    errors.value = 'value 需为整数，例如 42 或 -7。'
  } else {
    const parsed = Number(normalizedValue)
    if (!Number.isSafeInteger(parsed)) {
      errors.value = 'value 超出可处理的整数范围。'
    } else if (parsed < SAMPLE_VALUE_MIN || parsed > SAMPLE_VALUE_MAX) {
      errors.value = 'value 需在 −1,000,000 至 1,000,000 之间。'
    } else {
      value = parsed === 0 ? 0 : parsed
    }
  }

  const note = rawNote.trim()
  const noteLength = countCharacters(note)
  if (noteLength > SAMPLE_NOTE_MAX_LENGTH) {
    errors.note = `备注不能超过 ${SAMPLE_NOTE_MAX_LENGTH} 个字符（当前 ${noteLength} 个）。`
  }

  if (errors.value !== '' || errors.note !== '' || value === null) {
    return { ok: false, values: null, errors }
  }
  return { ok: true, values: { value, note }, errors }
}

export interface LoginFormErrors {
  email: string
  password: string
}

export interface LoginFormValidation {
  ok: boolean
  values: LoginInput | null
  errors: LoginFormErrors
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function validateLoginForm(rawEmail: string, password: string): LoginFormValidation {
  const errors: LoginFormErrors = { email: '', password: '' }
  const email = rawEmail.trim()

  if (email === '') {
    errors.email = '请输入邮箱。'
  } else if (email.length > 254 || !EMAIL_PATTERN.test(email)) {
    errors.email = '请输入有效的邮箱地址，例如 name@example.com。'
  }
  if (password === '') {
    errors.password = '请输入密码。'
  }

  if (errors.email !== '' || errors.password !== '') {
    return { ok: false, values: null, errors }
  }
  // Passwords are never trimmed or normalized.
  return { ok: true, values: { email, password }, errors }
}
