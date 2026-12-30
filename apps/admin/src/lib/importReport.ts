import type { ImportPreviewError } from '@mingli/contracts'

/** CSV header for the downloadable import error / skipped-row report. */
export const ERROR_REPORT_HEADER = ['row', 'key', 'column', 'field', 'code', 'message'] as const

export type ErrorReportKind = 'errors' | 'skipped'

/**
 * Neutralises spreadsheet formula injection in one cell. Error messages and
 * record keys can quote values from an uploaded file, so a cell may start with
 * a spreadsheet formula prefix; the same prefixes as the audit CSV export are
 * prefixed with a single quote.
 */
export function csvSafeCell(value: string): string {
  if (value === '') return value
  return '=+-@\t\r'.includes(value.charAt(0)) ? `'${value}` : value
}

function csvCell(value: string): string {
  const safe = csvSafeCell(value)
  return /[",\r\n]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

/**
 * Builds the report an operator can hand to the data owner. One row per error
 * entry: a data row with several problems appears several times, matching the
 * preview table and the "row number excludes the header" API semantics.
 */
export function buildErrorReportCsv(errors: ImportPreviewError[]): string {
  const lines = [ERROR_REPORT_HEADER.join(',')]
  for (const error of errors) {
    const cells = [
      String(error.row),
      error.key ?? '',
      error.column ?? '',
      error.field ?? '',
      error.code ?? '',
      error.message,
    ]
    lines.push(cells.map(csvCell).join(','))
  }
  return `${lines.join('\n')}\n`
}

/**
 * Deterministic UTC filename for a report. Dataset ids are schema keys, but
 * they are sanitised anyway so the name never carries path or header
 * characters. `kind` distinguishes preview errors from rows skipped at apply.
 */
export function errorReportFileName(kind: ErrorReportKind, datasetId: string, now: Date = new Date()): string {
  const safeDataset = datasetId.replace(/[^A-Za-z0-9_-]/g, '') || 'dataset'
  const stamp = now.toISOString().replace(/\.\d{3}Z$/, 'Z').replace(/[-:]/g, '')
  return `mingli-import-${kind}-${safeDataset}-${stamp}.csv`
}
