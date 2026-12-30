import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  buildImportApplyFormData,
  buildImportFormData,
  dataApi,
} from '../api/data'
import { apiFetch, setApiCsrfToken, setUnauthorizedHandler } from '../api/client'

function jsonResponse(payload: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: () => null },
    text: async () => JSON.stringify(payload),
  } as unknown as Response
}

function fetchCall(mock: ReturnType<typeof vi.fn>, index = 0): { url: string; init: RequestInit } {
  const call = mock.mock.calls[index] as [string, RequestInit] | undefined
  if (call === undefined) throw new Error('fetch was not called')
  return { url: call[0], init: call[1] }
}

afterEach(() => {
  setApiCsrfToken(null)
  setUnauthorizedHandler(null)
  vi.unstubAllGlobals()
})

describe('admin data API client', () => {
  it('sends FormData multipart with the CSRF header and without a JSON Content-Type', async () => {
    const mock = vi.fn(async () => jsonResponse({ items: [] }))
    vi.stubGlobal('fetch', mock)
    setApiCsrfToken('csrf-data-1')

    const form = new FormData()
    form.append('file', new File(['char\n明'], 'hanzi.csv', { type: 'text/csv' }))
    await apiFetch('/api/v1/admin/data/imports/preview', { method: 'POST', body: form })

    const { init } = fetchCall(mock)
    const headers = init.headers as Record<string, string>
    expect(headers['X-CSRF-Token']).toBe('csrf-data-1')
    expect(headers['Content-Type']).toBeUndefined()
    expect(init.body).toBe(form)
    expect(init.credentials).toBe('include')
  })

  it('builds the apply multipart with mapping JSON, digest and skip flag', () => {
    const file = new File(['char\n明'], 'hanzi.csv', { type: 'text/csv' })
    const form = buildImportApplyFormData({
      file,
      datasetId: 'hanzi',
      format: 'csv',
      mapping: { 汉字: 'char' },
      sourceId: 'src-1',
      skipInvalidRows: true,
      previewDigest: 'digest-abc',
    })
    expect(form.get('datasetId')).toBe('hanzi')
    expect(form.get('format')).toBe('csv')
    expect(form.get('mapping')).toBe(JSON.stringify({ 汉字: 'char' }))
    expect(form.get('sourceId')).toBe('src-1')
    expect(form.get('skipInvalidRows')).toBe('true')
    expect(form.get('previewDigest')).toBe('digest-abc')
    expect(form.get('file')).toBeInstanceOf(File)
  })

  it('keeps an explicitly empty mapping distinct from auto-mapping', () => {
    const file = new File(['a\n1'], 'data.csv')
    const auto = buildImportFormData({ file, datasetId: 'hanzi', format: 'csv' })
    expect(auto.get('mapping')).toBeNull()
    const explicit = buildImportFormData({ file, datasetId: 'hanzi', format: 'csv', mapping: {} })
    expect(explicit.get('mapping')).toBe('{}')
  })

  it('lists records with the dataset/query filters and normalises the backend record shape', async () => {
    const mock = vi.fn(async () =>
      jsonResponse({
        items: [
          {
            id: 'rec-1',
            datasetId: 'hanzi',
            key: '明',
            sourceId: 'src-1',
            payload: { char: '明' },
            version: 2,
            reviewStatus: 'approved',
            active: true,
            createdBy: 'admin-1',
            createdByEmail: 'a@example.test',
            createdAt: '2026-12-30T05:00:00Z',
            updatedAt: '2026-12-30T05:10:00Z',
          },
        ],
        total: 1,
      }),
    )
    vi.stubGlobal('fetch', mock)

    const page = await dataApi.records({
      dataset: 'hanzi',
      query: ' 明 ',
      active: 'true',
      reviewStatus: 'approved',
      limit: 20,
      offset: 0,
    })

    const { url } = fetchCall(mock)
    expect(url).toContain('/api/v1/admin/data/records?')
    expect(url).toContain('dataset=hanzi')
    expect(url).toContain('query=%E6%98%8E')
    expect(url).toContain('active=true')
    expect(url).toContain('reviewStatus=approved')
    expect(page.total).toBe(1)
    expect(page.items[0]).toMatchObject({
      id: 'rec-1',
      datasetId: 'hanzi',
      dataset: 'hanzi',
      key: '明',
      version: 2,
      reviewStatus: 'approved',
      active: true,
      createdByEmail: 'a@example.test',
    })
  })

  it('sends the review action/comment contract and never a stale decision field', async () => {
    const mock = vi.fn(async () =>
      jsonResponse({
        id: 'rec-1',
        datasetId: 'hanzi',
        key: '明',
        sourceId: 'src-1',
        payload: {},
        version: 3,
        reviewStatus: 'approved',
        active: true,
      }),
    )
    vi.stubGlobal('fetch', mock)

    await dataApi.reviewRecord('rec-1', { action: 'approve', comment: '验证通过' })

    const { url, init } = fetchCall(mock)
    expect(url).toBe('/api/v1/admin/data/records/rec-1/review')
    expect(init.method).toBe('POST')
    expect(JSON.parse(String(init.body))).toEqual({ action: 'approve', comment: '验证通过' })
  })

  it('normalises a preview response (flat errors, row precheck, impact and canApply)', async () => {
    const mock = vi.fn(async () =>
      jsonResponse({
        datasetId: 'hanzi',
        format: 'csv',
        fileName: 'hanzi.csv',
        columns: ['汉字', '笔画'],
        mapping: { 汉字: 'char', 笔画: 'strokeSystems' },
        totalRows: 2,
        validRows: 1,
        errorRows: 1,
        errors: [
          { row: 2, key: '亮', column: '笔画', field: 'strokeSystems', code: 'invalid_json', message: 'JSON 解析失败' },
        ],
        rows: [{ row: 1, key: '明', sourceId: 'src-1', payload: { char: '明' }, action: 'create' }],
        rowsTruncated: false,
        impact: { create: 1, update: 0, errorRows: 1, validRows: 1, skippedRows: 0 },
        previewDigest: 'digest-1',
        skipInvalidRows: false,
        canApply: false,
        dataImpact: {
          dataset: { key: 'hanzi', name: '汉字资料', schemaVersion: '3', fields: [] },
          rules: [
            {
              id: 'rule-impact-import',
              ruleKey: 'sample.formula',
              name: '合成导入影响规则',
              module: 'sample',
              version: '9.9.8',
              status: 'draft',
              affectedFields: ['result'],
              dataRefs: ['hanzi'],
            },
          ],
          modules: ['sample'],
          affectedFields: ['result'],
          publishedRules: 0,
          autoRecompute: false,
          history: { supported: false, note: 'R1 计算引擎不消费基础资料' },
          note: '基础资料变更不会自动改写历史计算结果',
        },
      }),
    )
    vi.stubGlobal('fetch', mock)

    const preview = await dataApi.previewImport({
      file: new File(['x'], 'hanzi.csv'),
      datasetId: 'hanzi',
      format: 'csv',
      skipInvalidRows: false,
    })

    expect(preview.columns).toEqual(['汉字', '笔画'])
    expect(preview.errors[0]).toMatchObject({ row: 2, key: '亮', field: 'strokeSystems', code: 'invalid_json' })
    expect(preview.rows[0]).toMatchObject({ row: 1, key: '明', action: 'create' })
    expect(preview.impact).toMatchObject({ create: 1, update: 0, errorRows: 1, validRows: 1 })
    expect(preview.canApply).toBe(false)
    expect(preview.previewDigest).toBe('digest-1')
    expect(preview.dataImpact?.dataset.key).toBe('hanzi')
    expect(preview.dataImpact?.rules[0]).toMatchObject({
      ruleKey: 'sample.formula',
      status: 'draft',
      dataRefs: ['hanzi'],
    })
    expect(preview.dataImpact?.autoRecompute).toBe(false)
    expect(preview.dataImpact?.history.supported).toBe(false)
  })

  it('normalises batch detail rollback results and builds same-origin export URLs', async () => {
    const mock = vi.fn(async () =>
      jsonResponse({
        id: 'batch-1',
        datasetId: 'hanzi',
        fileName: 'hanzi.csv',
        status: 'rolled_back',
        rows: [
          {
            row: 1,
            status: 'applied',
            recordId: 'rec-1',
            key: '明',
            action: 'created',
            beforeVersion: 0,
            afterVersion: 1,
            rollbackStatus: 'retired',
            rollbackVersion: 2,
          },
        ],
        rollback: {
          restored: [],
          retired: [{ recordId: 'rec-1', key: '明', version: 2 }],
          skipped: [{ recordId: 'rec-2', key: '亮', reason: 'version_conflict', expectedVersion: 2, currentVersion: 3 }],
        },
      }),
    )
    vi.stubGlobal('fetch', mock)

    const batch = await dataApi.rollbackImport('batch-1')
    expect(batch.status).toBe('rolled_back')
    expect(batch.rows?.[0]).toMatchObject({ key: '明', rollbackStatus: 'retired', afterVersion: 1 })
    expect(batch.rollback?.retired[0]).toMatchObject({ key: '明', version: 2 })
    expect(batch.rollback?.skipped[0]).toMatchObject({
      key: '亮',
      reason: 'version_conflict',
      expectedVersion: 2,
      currentVersion: 3,
    })

    expect(dataApi.exportUrl('hanzi', 'xlsx')).toBe('/api/v1/admin/data/export?dataset=hanzi&format=xlsx')
    expect(dataApi.importTemplateUrl('hanzi', 'csv')).toBe('/api/v1/admin/data/datasets/hanzi/import-template?format=csv')
    expect(dataApi.importTemplateUrl('知识 key', 'xlsx')).toBe(
      '/api/v1/admin/data/datasets/%E7%9F%A5%E8%AF%86%20key/import-template?format=xlsx',
    )
  })

  it('loads the read-only dataset impact and normalises rule references', async () => {
    const mock = vi.fn(async () =>
      jsonResponse({
        dataset: {
          key: 'hanzi',
          name: '汉字资料',
          schemaVersion: '3',
          fields: [{ key: 'char', label: '汉字', type: 'text', required: true }],
          recordCount: 2,
          activeRecordCount: 1,
        },
        rules: [
          {
            id: 'rule-impact-1',
            ruleKey: 'sample.formula',
            name: '合成影响规则',
            module: 'sample',
            version: '1.0.0',
            status: 'published',
            affectedFields: ['result'],
            dataRefs: ['hanzi'],
          },
        ],
        modules: ['sample'],
        affectedFields: ['result'],
        publishedRules: 1,
        autoRecompute: false,
        history: { supported: false, note: 'R1 计算引擎不消费基础资料' },
        note: '基础资料变更不会自动改写历史计算结果',
      }),
    )
    vi.stubGlobal('fetch', mock)

    const impact = await dataApi.datasetImpact('hanzi')
    const { url } = fetchCall(mock)
    expect(url).toContain('/api/v1/admin/data/datasets/hanzi/impact')
    expect(impact.dataset).toMatchObject({ key: 'hanzi', schemaVersion: '3', recordCount: 2, activeRecordCount: 1 })
    expect(impact.rules[0]).toMatchObject({
      ruleKey: 'sample.formula',
      status: 'published',
      affectedFields: ['result'],
      dataRefs: ['hanzi'],
    })
    expect(impact.modules).toEqual(['sample'])
    expect(impact.affectedFields).toEqual(['result'])
    expect(impact.publishedRules).toBe(1)
    expect(impact.autoRecompute).toBe(false)
    expect(impact.history.supported).toBe(false)
    expect(impact.history.note).toContain('R1 计算引擎不消费基础资料')
    expect(impact.note).toContain('不会自动改写')
  })
})
