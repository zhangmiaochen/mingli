/** Date, number and identifier formatting shared by console pages. */

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

function toValidDate(value: string | null | undefined): Date | null {
  if (value === null || value === undefined || value === '') return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

/** Local time, `YYYY-MM-DD HH:mm:ss`; an em dash for missing/invalid input. */
export function formatDateTime(value: string | null | undefined): string {
  const date = toValidDate(value)
  if (date === null) return '—'
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

/** Local time without seconds, used where table space is tight. */
export function formatDate(value: string | null | undefined): string {
  const date = toValidDate(value)
  if (date === null) return '—'
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function formatClock(date: Date | null | undefined): string {
  if (date === null || date === undefined) return '—'
  return `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export function formatNumber(value: number): string {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return new Intl.NumberFormat('zh-CN').format(value)
}

/** Shortens opaque identifiers for dense table cells (full value goes in `title`). */
export function shortId(value: string | null | undefined, length = 8): string {
  const text = (value ?? '').trim()
  if (text === '') return '—'
  if (text.length <= length) return text
  return `${text.slice(0, length)}…`
}

export function displayOrDash(value: string | null | undefined): string {
  const text = (value ?? '').trim()
  return text === '' ? '—' : text
}

/** One CJK character (preferring a CJK name token), or up to two Latin initials. */
export function initials(name: string | null | undefined): string {
  const text = (name ?? '').trim()
  if (text === '') return '管'
  const parts = text.split(/\s+/).filter((part) => part !== '')
  for (const part of parts) {
    const cjk = Array.from(part).find((char) => /[\u3400-\u9fff]/.test(char))
    if (cjk !== undefined) return cjk
  }
  if (parts.length >= 2) {
    return `${parts[0]?.charAt(0) ?? ''}${parts[1]?.charAt(0) ?? ''}`.toUpperCase()
  }
  return Array.from(text).slice(0, 2).join('').toUpperCase()
}
