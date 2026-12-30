import { describe, expect, it } from 'vitest'
import type { DatasetFieldSchema } from '@mingli/contracts'

import {
  MAX_IMPORT_BYTES,
  applyBlockedReason,
  authorizationMeta,
  buildRecordPayload,
  buildSourceInput,
  defaultImportMapping,
  detectImportFormat,
  importMappingOptions,
  isKnownMappingTarget,
  parseJsonField,
  recordFormValues,
  recordTitle,
  validateImportFile,
  validateRecordIdentity,
  validateSourceForm,
  type SourceFormValues,
} from '../lib/dataCenter'

const fields: DatasetFieldSchema[] = [
  { key: 'char', label: '汉字', type: 'text', required: true },
  { key: 'strokeSystems', label: '笔画体系', type: 'json', required: true },
  { key: 'categories', label: '分类', type: 'json', required: false },
  { key: 'structure', label: '结构', type: 'select', required: false, options: [{ value: 'single', label: '独体' }, { value: 'left_right', label: '左右' }] },
  { key: 'rank', label: '序号', type: 'number', required: false },
  { key: 'note', label: '备注', type: 'textarea', required: false },
]

function validValues(overrides: Record<string, string> = {}): Record<string, string> {
  return {
    char: '明',
    strokeSystems: '[{"system":"modern","strokes":8,"source":"synthetic-dict"}]',
    categories: '["general"]',
    structure: 'left_right',
    rank: '3',
    note: '合成测试',
    ...overrides,
  }
}

describe('dynamic record payload', () => {
  it('parses text, number, select and JSON fields into a normalised payload', () => {
    const result = buildRecordPayload(fields, validValues())
    expect(result.fieldErrors).toEqual({})
    expect(result.payload).toEqual({
      char: '明',
      strokeSystems: [{ system: 'modern', strokes: 8, source: 'synthetic-dict' }],
      categories: ['general'],
      structure: 'left_right',
      rank: 3,
      note: '合成测试',
    })
  })

  it('reports JSON syntax errors per field and returns no payload', () => {
    const result = buildRecordPayload(fields, validValues({ strokeSystems: '[{"system": "modern",]' }))
    expect(result.payload).toBeNull()
    expect(result.fieldErrors.strokeSystems).toContain('JSON 格式错误')
    expect(result.fieldErrors.char).toBeUndefined()
  })

  it('rejects a JSON primitive in a json field only when it is not valid JSON, and accepts arrays', () => {
    const result = buildRecordPayload(fields, validValues({ categories: '["general","rare"]' }))
    expect(result.payload?.categories).toEqual(['general', 'rare'])
    const bad = buildRecordPayload(fields, validValues({ categories: 'nope' }))
    expect(bad.fieldErrors.categories).toContain('JSON 格式错误')
  })

  it('enforces required fields, select options and numeric values', () => {
    const result = buildRecordPayload(
      fields,
      validValues({ char: '  ', strokeSystems: '', structure: 'unknown', rank: 'abc' }),
    )
    expect(result.payload).toBeNull()
    expect(result.fieldErrors.char).toBe('汉字为必填项')
    expect(result.fieldErrors.strokeSystems).toBe('笔画体系为必填项')
    expect(result.fieldErrors.structure).toBe('结构只能从预设选项中选择')
    expect(result.fieldErrors.rank).toBe('序号必须是数字')
  })

  it('removes cleared optional fields and preserves unknown payload keys on edit', () => {
    const result = buildRecordPayload(
      fields,
      validValues({ categories: '  ', note: '' }),
      { legacy: 'keep-me', categories: ['general'], note: 'old' },
    )
    expect(result.payload).toEqual({
      legacy: 'keep-me',
      char: '明',
      strokeSystems: [{ system: 'modern', strokes: 8, source: 'synthetic-dict' }],
      structure: 'left_right',
      rank: 3,
    })
  })

  it('prefills the form from a payload, pretty-printing JSON fields', () => {
    const values = recordFormValues(fields, {
      char: '明',
      strokeSystems: [{ system: 'modern', strokes: 8 }],
      structure: 'left_right',
      rank: 3,
    })
    expect(values.char).toBe('明')
    expect(values.strokeSystems).toContain('\n')
    expect(JSON.parse(values.strokeSystems ?? '')).toEqual([{ system: 'modern', strokes: 8 }])
    expect(values.structure).toBe('left_right')
    expect(values.rank).toBe('3')
    expect(values.note).toBe('')
  })

  it('validates JSON field input and identity fields', () => {
    expect(parseJsonField('').ok).toBe(true)
    expect(parseJsonField('{"a":1}')).toEqual({ ok: true, value: { a: 1 } })
    expect(parseJsonField('{bad').ok).toBe(false)
    expect(validateRecordIdentity(' ', '')).toEqual({ keyError: '记录键为必填项', sourceError: '必须选择一个数据来源' })
    expect(validateRecordIdentity('明', 'source-1')).toEqual({ keyError: '', sourceError: '' })
  })

  it('derives a readable record title from the payload and falls back to the key', () => {
    expect(recordTitle({ key: '明', payload: { char: '明' } })).toBe('明')
    expect(recordTitle({ key: 'only-key', payload: {} })).toBe('only-key')
    expect(recordTitle({ key: 'k', payload: { name: '名称' } })).toBe('名称')
  })
})

describe('sources', () => {
  const base: SourceFormValues = {
    code: 'synthetic.classics',
    name: '合成测试典籍来源',
    kind: 'classic',
    publisher: 'synthetic',
    licenseName: 'CC BY 4.0',
    licenseUrl: 'https://example.test/license',
    authorizationStatus: 'authorized',
    sourceVersion: 'v1',
    notes: 'synthetic fixture',
  }

  it('validates required fields, code format and license URL', () => {
    expect(validateSourceForm(base)).toEqual({})
    const errors = validateSourceForm({ ...base, code: 'Bad Code', name: '', licenseUrl: 'ftp://x' })
    expect(errors.code).toContain('字母或数字开头')
    expect(errors.name).toBe('来源名称为必填项')
    expect(errors.licenseUrl).toContain('http')
  })

  it('requires licence evidence before marking a source authorized', () => {
    const noName = validateSourceForm({ ...base, licenseName: '', licenseUrl: '', notes: '' })
    expect(noName.licenseName).toContain('许可名称')
    expect(noName.notes).toContain('许可链接')

    const noBasis = validateSourceForm({ ...base, licenseUrl: '', notes: '' })
    expect(noBasis.licenseName).toBeUndefined()
    expect(noBasis.notes).toContain('授权依据')

    expect(validateSourceForm({ ...base, licenseUrl: '', notes: '授权依据：合成合同 SYN-001' })).toEqual({})
    expect(validateSourceForm({ ...base, authorizationStatus: 'pending', licenseName: '', licenseUrl: '', notes: '' })).toEqual({})
  })

  it('trims values when building the create payload', () => {
    expect(buildSourceInput({ ...base, code: '  synthetic.classics ', name: ' 名称 ' })).toMatchObject({
      code: 'synthetic.classics',
      name: '名称',
      kind: 'classic',
      authorizationStatus: 'authorized',
    })
  })

  it('describes authorization states with an approval hint', () => {
    expect(authorizationMeta('authorized').tone).toBe('success')
    expect(authorizationMeta('pending').approvalHint).toContain('授权登记')
    expect(authorizationMeta('restricted').tone).toBe('danger')
  })
})

describe('import file preflight', () => {
  it('detects formats from the extension', () => {
    expect(detectImportFormat('hanzi.CSV')).toBe('csv')
    expect(detectImportFormat('data.json')).toBe('json')
    expect(detectImportFormat('book.xlsx')).toBe('xlsx')
    expect(detectImportFormat('book.xls')).toBeNull()
  })

  it('rejects unsupported, empty and oversized files with clear messages', () => {
    expect(validateImportFile({ name: 'a.txt', size: 10 } as File)).toContain('.csv')
    expect(validateImportFile({ name: 'a.csv', size: 0 } as File)).toContain('为空')
    const big = validateImportFile({ name: 'a.xlsx', size: MAX_IMPORT_BYTES + 1 } as File)
    expect(big).toContain('5 MiB')
    expect(validateImportFile({ name: 'a.csv', size: 100 } as File)).toBeNull()
  })

  it('blocks apply when errors exist and skipping is off', () => {
    expect(applyBlockedReason(3, false)).toContain('3 行错误')
    expect(applyBlockedReason(3, true)).toBe('')
    expect(applyBlockedReason(0, false)).toBe('')
  })

  it('auto-maps source columns by field key, label, key and sourceId', () => {
    const mapping = defaultImportMapping(['char', '汉字', 'sourceId', 'unknown'], fields)
    expect(mapping).toEqual({ char: 'char', 汉字: 'char', sourceId: 'sourceId', unknown: '' })
  })

  it('offers ignore/key/sourceId/every field as mapping targets', () => {
    const options = importMappingOptions(fields)
    expect(options.map((option) => option.value)).toEqual([
      '',
      'key',
      'sourceId',
      'char',
      'strokeSystems',
      'categories',
      'structure',
      'rank',
      'note',
    ])
    expect(isKnownMappingTarget('char', fields)).toBe(true)
    expect(isKnownMappingTarget('nope', fields)).toBe(false)
    expect(isKnownMappingTarget('', fields)).toBe(true)
  })
})
