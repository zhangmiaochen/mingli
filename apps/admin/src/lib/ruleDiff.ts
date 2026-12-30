import type { RuleVersion } from '@mingli/contracts'

import { diffRecordPayloads, type RecordFieldChange } from './recordDiff'

/**
 * Fields whose change alters what the rule governs or how it is executed. Notes
 * and lifecycle timestamps are shown elsewhere; the version label itself is
 * excluded because comparing two versions already makes it obvious.
 */
const META_FIELDS = [
  'name',
  'module',
  'algorithmVersion',
  'scope',
  'description',
  'dataRefs',
  'affectedFields',
] as const

export interface RuleVersionDiff {
  paramChanges: RecordFieldChange[]
  metaChanges: RecordFieldChange[]
}

function versionParts(version: string): [number, number, number] | null {
  const match = /^(\d+)\.(\d+)\.(\d+)$/.exec(version.trim())
  if (match === null) return null
  const major = Number(match[1])
  const minor = Number(match[2])
  const patch = Number(match[3])
  if (!Number.isSafeInteger(major) || !Number.isSafeInteger(minor) || !Number.isSafeInteger(patch)) return null
  return [major, minor, patch]
}

/**
 * Ascending semantic-version order for rule labels. Stored versions are
 * validated as `major.minor.patch`; non-semver legacy labels (if any) sort
 * before valid ones and fall back to lexical order so the caller still gets a
 * deterministic result.
 */
export function compareRuleSemver(a: string, b: string): number {
  const left = versionParts(a)
  const right = versionParts(b)
  if (left !== null && right !== null) {
    for (let index = 0; index < 3; index += 1) {
      if (left[index] !== right[index]) return (left[index] ?? 0) - (right[index] ?? 0)
    }
    return 0
  }
  if (left !== null) return 1
  if (right !== null) return -1
  return a.localeCompare(b)
}

/**
 * The version immediately preceding `current` within the same rule key by
 * semantic version. Version labels are assigned in release order, so this is
 * the natural "previous version" even when older versions are drafts, rejected
 * or retired; lifecycle status is intentionally not part of the comparison.
 */
export function previousRuleVersion(current: RuleVersion, siblings: RuleVersion[]): RuleVersion | null {
  const earlier = siblings.filter(
    (candidate) =>
      candidate.id !== current.id &&
      candidate.ruleKey === current.ruleKey &&
      compareRuleSemver(candidate.version, current.version) < 0,
  )
  if (earlier.length === 0) return null
  earlier.sort((left, right) => compareRuleSemver(left.version, right.version))
  return earlier[earlier.length - 1] ?? null
}

function metaSnapshot(rule: RuleVersion): Record<string, unknown> {
  const snapshot: Record<string, unknown> = {}
  for (const field of META_FIELDS) snapshot[field] = rule[field]
  return snapshot
}

/**
 * Parameter and governance-field diff between two versions. Uses the same
 * key-order-insensitive comparison as record history; nested parameter objects
 * are compared structurally, arrays stay order-sensitive.
 */
export function diffRuleVersions(current: RuleVersion, previous: RuleVersion): RuleVersionDiff {
  return {
    paramChanges: diffRecordPayloads(previous.params ?? {}, current.params ?? {}),
    metaChanges: diffRecordPayloads(metaSnapshot(previous), metaSnapshot(current)),
  }
}
