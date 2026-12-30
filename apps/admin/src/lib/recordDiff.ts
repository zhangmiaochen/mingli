/**
 * Field-level diff between two immutable record payloads.
 *
 * Payloads are JSON data; object key order is not semantically meaningful, so
 * nested values are normalized (object keys sorted, arrays kept in order) before
 * comparing. The result lists top-level fields in a stable order for display in
 * the version history.
 */
export type RecordFieldChangeKind = 'added' | 'removed' | 'changed'

export interface RecordFieldChange {
  field: string
  kind: RecordFieldChangeKind
  before?: unknown
  after?: unknown
}

function normalizeValue(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(normalizeValue)
  if (value !== null && typeof value === 'object') {
    const source = value as Record<string, unknown>
    const normalized: Record<string, unknown> = {}
    for (const key of Object.keys(source).sort()) {
      normalized[key] = normalizeValue(source[key])
    }
    return normalized
  }
  return value
}

/** Stable, key-order-insensitive JSON text for a payload value. */
export function stableValueText(value: unknown): string {
  return JSON.stringify(normalizeValue(value)) ?? ''
}

export function diffRecordPayloads(
  previous: Record<string, unknown>,
  current: Record<string, unknown>,
): RecordFieldChange[] {
  const fields = new Set([...Object.keys(previous), ...Object.keys(current)])
  const changes: RecordFieldChange[] = []
  for (const field of [...fields].sort()) {
    const hadBefore = Object.prototype.hasOwnProperty.call(previous, field)
    const hasAfter = Object.prototype.hasOwnProperty.call(current, field)
    if (!hadBefore) {
      changes.push({ field, kind: 'added', after: current[field] })
    } else if (!hasAfter) {
      changes.push({ field, kind: 'removed', before: previous[field] })
    } else if (stableValueText(previous[field]) !== stableValueText(current[field])) {
      changes.push({ field, kind: 'changed', before: previous[field], after: current[field] })
    }
  }
  return changes
}

/** Compact text for a change value; missing sides are labelled explicitly. */
export function changeValueText(change: RecordFieldChange, side: 'before' | 'after'): string {
  const present = side === 'before' ? change.kind !== 'added' : change.kind !== 'removed'
  if (!present) {
    return side === 'before' ? '（原版本未设置）' : '（新版本已移除）'
  }
  const value = side === 'before' ? change.before : change.after
  const text = JSON.stringify(value) ?? '（空）'
  return text.length > 120 ? `${text.slice(0, 117)}…` : text
}
