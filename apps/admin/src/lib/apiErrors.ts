/** Human-readable hints extracted from the API error `details` payload. */

function asRecord(value: unknown): Record<string, unknown> | null {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null
}

/**
 * Flattens `error.details` (string / object / array) into readable hint lines.
 * Used for validation failures, import error lists and approval-gate reasons.
 */
export function describeErrorDetails(details: unknown, depth = 0): string[] {
  if (details === undefined || details === null || depth > 2) return []
  if (typeof details === 'string') return details.trim() === '' ? [] : [details.trim()]
  if (typeof details === 'number' || typeof details === 'boolean') return [String(details)]
  if (Array.isArray(details)) {
    return details.flatMap((item) => describeErrorDetails(item, depth + 1)).slice(0, 12)
  }
  const record = asRecord(details)
  if (record === null) return []
  const lines: string[] = []
  for (const key of ['message', 'reason', 'note', 'hint', 'error', 'detail']) {
    const value = record[key]
    if (typeof value === 'string' && value.trim() !== '') lines.push(value.trim())
  }
  // Import preview / apply failures carry structured row errors.
  if (Array.isArray(record.errors)) {
    for (const item of record.errors.slice(0, 8)) {
      if (typeof item === 'string') {
        lines.push(item)
        continue
      }
      const row = asRecord(item)
      if (row === null) continue
      const rowNo = row.row ?? row.line
      const field = row.field ?? row.column
      const message = row.message ?? row.error ?? row.code
      const prefix = rowNo === undefined ? '' : `第 ${String(rowNo)} 行`
      const target = field === undefined ? '' : `「${String(field)}」`
      if (message !== undefined) lines.push(`${prefix}${target}：${String(message)}`)
    }
  }
  for (const key of ['missing', 'reasons', 'fields', 'violations', 'requirements']) {
    const value = record[key]
    if (value !== undefined) lines.push(...describeErrorDetails(value, depth + 1))
  }
  if (lines.length === 0) {
    // Fall back to a compact, non-throwing stringification of small detail objects.
    try {
      const text = JSON.stringify(record)
      if (text.length <= 300) lines.push(text)
    } catch {
      // ignore cyclic details
    }
  }
  return Array.from(new Set(lines)).slice(0, 10)
}
