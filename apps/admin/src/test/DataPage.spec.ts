import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import type {
  DataRecord,
  DataRecordVersion,
  DataSource,
  DatasetImpact,
  DatasetSchema,
  ImportBatch,
  ImportPreview,
  Role,
  SessionUser,
} from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'

vi.mock('../api/data', () => ({
  RECORD_PAGE_SIZE: 20,
  IMPORT_PAGE_SIZE: 20,
  buildImportFormData: vi.fn(),
  buildImportApplyFormData: vi.fn(),
  dataApi: {
    datasets: vi.fn(),
    dataset: vi.fn(),
    datasetImpact: vi.fn(),
    sources: vi.fn(),
    createSource: vi.fn(),
    updateSource: vi.fn(),
    records: vi.fn(),
    createRecord: vi.fn(),
    record: vi.fn(),
    updateRecord: vi.fn(),
    recordHistory: vi.fn(),
    submitRecord: vi.fn(),
    reviewRecord: vi.fn(),
    retireRecord: vi.fn(),
    reactivateRecord: vi.fn(),
    previewImport: vi.fn(),
    applyImport: vi.fn(),
    imports: vi.fn(),
    importDetail: vi.fn(),
    rollbackImport: vi.fn(),
    exportUrl: vi.fn(),
    importTemplateUrl: vi.fn(),
  },
}))

vi.mock('../lib/download', () => ({
  triggerBrowserDownload: vi.fn(),
  triggerTextDownload: vi.fn(),
}))

import { dataApi } from '../api/data'
import { ApiError } from '../api/client'
import { triggerBrowserDownload, triggerTextDownload } from '../lib/download'
import DataPage from '../pages/DataPage.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

// Unmount even when an assertion fails; otherwise leftover wrappers react to the next
// test's shared authState and issue stray API calls.
enableAutoUnmount(afterEach)

const adminRole: Role = {
  code: 'super_admin',
  name: '超级管理员',
  scope: 'admin',
  description: '管理全部后台功能',
}

const authorizedSource: DataSource = {
  id: 'src-authorized',
  code: 'synthetic.classics',
  name: '合成授权典籍来源',
  kind: 'classic',
  publisher: 'synthetic-lab',
  licenseName: 'CC BY 4.0（合成测试许可）',
  licenseUrl: 'https://example.test/license',
  authorizationStatus: 'authorized',
  sourceVersion: 'v1',
  notes: 'synthetic fixture only',
  recordCount: 1,
}

const pendingSource: DataSource = {
  id: 'src-pending',
  code: 'synthetic.pending',
  name: '合成待授权来源',
  kind: 'dictionary',
  publisher: 'synthetic-lab',
  licenseName: '',
  licenseUrl: '',
  authorizationStatus: 'pending',
  sourceVersion: 'v0',
  notes: '',
}

const hanziDataset: DatasetSchema = {
  key: 'hanzi',
  name: '汉字资料',
  description: '合成测试数据集',
  schemaVersion: '1',
  fields: [
    { key: 'char', label: '汉字', type: 'text', required: true },
    { key: 'strokeSystems', label: '笔画体系', type: 'json', required: true, help: 'JSON 数组' },
    {
      key: 'structure',
      label: '字形结构',
      type: 'select',
      required: false,
      options: [
        { value: 'single', label: '独体结构' },
        { value: 'left_right', label: '左右结构' },
      ],
    },
  ],
}

const otherDatasets: DatasetSchema[] = [
  'dictionary',
  'classics',
  'astronomy',
  'astrology',
  'calendar',
  'knowledge',
].map((key) => ({
  key,
  name: `${key} 数据集`,
  description: '',
  fields: [{ key: 'name', label: '名称', type: 'text', required: true }],
}))

const datasets: DatasetSchema[] = [hanziDataset, ...otherDatasets]

const draftRecord: DataRecord = {
  id: 'rec-1',
  datasetId: 'hanzi',
  dataset: 'hanzi',
  key: '明',
  sourceId: 'src-authorized',
  version: 1,
  reviewStatus: 'draft',
  active: false,
  payload: {
    char: '明',
    strokeSystems: [{ system: 'modern', strokes: 8, source: 'synthetic-dict' }],
    structure: 'left_right',
  },
  createdBy: 'admin-1',
  createdByEmail: 'root@example.test',
  createdAt: '2026-12-30T05:00:00Z',
  updatedAt: '2026-12-30T05:00:00Z',
}

const historyVersions: DataRecordVersion[] = [
  {
    id: 'ver-2',
    recordId: 'rec-1',
    version: 2,
    action: 'submitted',
    key: '明',
    sourceId: 'src-authorized',
    payload: {
      ...draftRecord.payload,
      strokeSystems: [{ system: 'modern', strokes: 9, source: 'synthetic-dict' }],
      notes: '合成备注',
    },
    reviewStatus: 'in_review',
    active: false,
    createdBy: 'admin-1',
    createdByEmail: 'root@example.test',
    createdAt: '2026-12-30T05:05:00Z',
  },
  {
    id: 'ver-1',
    recordId: 'rec-1',
    version: 1,
    action: 'created',
    key: '明',
    sourceId: 'src-authorized',
    payload: draftRecord.payload,
    reviewStatus: 'draft',
    active: false,
    createdBy: 'admin-1',
    createdByEmail: 'root@example.test',
    createdAt: '2026-12-30T05:00:00Z',
  },
]

function signIn(permissions: string[]): void {
  const user: SessionUser = {
    id: 'admin-1',
    email: 'root@example.test',
    displayName: '系统管理员',
    status: 'active',
    createdAt: '2026-12-30T05:00:00Z',
    roles: [adminRole],
    permissions,
  }
  authState.status = 'authenticated'
  authState.user = user
  authState.notice = null
  authState.restoreError = ''
}

function mountPage(): VueWrapper {
  // Render SlideOver content inline so tests can query drawers inside the wrapper.
  return mount(DataPage, { global: { stubs: { teleport: true } } })
}

async function settle(): Promise<void> {
  await flushPromises()
  await flushPromises()
}

function resetMocks(): void {
  for (const fn of Object.values(dataApi)) {
    if (typeof fn === 'function' && 'mockReset' in fn) vi.mocked(fn).mockReset()
  }
  vi.mocked(triggerBrowserDownload).mockReset()
  vi.mocked(triggerTextDownload).mockReset()
  toasts.splice(0)
}

beforeEach(() => {
  signIn([adminPermissions.dataRead, adminPermissions.dataManage])
  resetMocks()
  vi.mocked(dataApi.datasets).mockResolvedValue(datasets)
  vi.mocked(dataApi.sources).mockResolvedValue([authorizedSource, pendingSource])
  vi.mocked(dataApi.records).mockResolvedValue({ items: [draftRecord], total: 1 })
  vi.mocked(dataApi.datasetImpact).mockImplementation(async (key) => {
    const dataset = datasets.find((item) => item.key === key) ?? hanziDataset
    return emptyImpact(dataset)
  })
  vi.mocked(dataApi.imports).mockResolvedValue({ items: [], total: 0 })
  vi.mocked(dataApi.exportUrl).mockImplementation(
    (dataset, format) => `/api/v1/admin/data/export?dataset=${dataset}&format=${format}`,
  )
  vi.mocked(dataApi.importTemplateUrl).mockImplementation(
    (dataset, format) => `/api/v1/admin/data/datasets/${dataset}/import-template?format=${format}`,
  )
})

function emptyImpact(dataset: DatasetSchema): DatasetImpact {
  return {
    dataset,
    rules: [],
    modules: [],
    affectedFields: [],
    publishedRules: 0,
    autoRecompute: false,
    history: {
      supported: false,
      note: 'R1 计算引擎不消费基础资料或数据包，暂无按数据版本统计的历史结果引用；R2 引擎接入后必须补齐数据版本引用与重算统计。',
    },
    note: '基础资料变更不会自动改写历史计算结果；重算必须创建新记录并保留旧版。',
  }
}

afterEach(() => {
  authState.status = 'checking'
  authState.user = null
  toasts.splice(0)
  document.body.innerHTML = ''
})

describe('DataPage · records', () => {
  it('loads all datasets dynamically and lists records for the selected dataset', async () => {
    vi.mocked(dataApi.records).mockImplementation(async (params) =>
      params.dataset === 'hanzi' ? { items: [draftRecord], total: 1 } : { items: [], total: 0 },
    )
    vi.mocked(dataApi.datasetImpact).mockImplementation(async (key) => {
      const dataset = datasets.find((item) => item.key === key) ?? hanziDataset
      if (key !== 'hanzi') return emptyImpact(dataset)
      return {
        ...emptyImpact(dataset),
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
      }
    })

    const wrapper = mountPage()
    await settle()

    expect(dataApi.datasets).toHaveBeenCalledTimes(1)
    expect(dataApi.sources).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.records).mock.calls[0]?.[0]).toEqual({
      dataset: 'hanzi',
      query: '',
      active: '',
      reviewStatus: '',
      limit: 20,
      offset: 0,
    })

    const datasetSelect = wrapper.get('[data-testid="records-dataset"]')
    expect(datasetSelect.findAll('option')).toHaveLength(7)
    expect(datasetSelect.text()).toContain('dictionary')
    expect(datasetSelect.text()).toContain('knowledge')
    expect(dataApi.datasetImpact).toHaveBeenCalledWith('hanzi')
    const impact = wrapper.get('[data-testid="records-impact-panel"]').text()
    expect(impact).toContain('变更前影响分析')
    expect(impact).toContain('自动重算：否')
    expect(impact).toContain('引用该数据集的规则版本：1 个（已发布 1 个）')
    expect(impact).toContain('sample.formula@1.0.0（published · sample）')
    expect(impact).toContain('受影响模块：sample')
    expect(impact).toContain('受影响字段：result')
    expect(impact).toContain('历史结果引用：暂不可统计')
    expect(impact).toContain('R1 计算引擎不消费基础资料')
    expect(impact).toContain('不会自动改写历史计算结果')

    const table = wrapper.get('[data-testid="records-table"]').text()
    expect(table).toContain('明')
    expect(table).toContain('合成授权典籍来源')
    expect(table).toContain('草稿')
    expect(table).toContain('v1')
    expect(wrapper.find('[data-record-id="rec-1"]').exists()).toBe(true)

    await datasetSelect.setValue('dictionary')
    await settle()
    expect(vi.mocked(dataApi.records).mock.calls[1]?.[0]).toMatchObject({ dataset: 'dictionary', offset: 0 })
    expect(wrapper.text()).toContain('暂无资料记录')
    expect(dataApi.datasetImpact).toHaveBeenCalledWith('dictionary')
    const emptyImpactText = wrapper.get('[data-testid="records-impact-panel"]').text()
    expect(emptyImpactText).toContain('引用该数据集的规则版本：0 个（已发布 0 个）')
    expect(emptyImpactText).toContain('当前没有规则版本在 dataRefs 中引用该数据集')

    wrapper.unmount()
  })

  it('hides every write entry point for read-only accounts and keeps details visible', async () => {
    signIn([adminPermissions.dataRead])
    vi.mocked(dataApi.record).mockResolvedValue(draftRecord)
    vi.mocked(dataApi.recordHistory).mockResolvedValue(historyVersions)

    const wrapper = mountPage()
    await settle()

    expect(wrapper.text()).toContain('仅可查看基础资料')
    expect(wrapper.find('[data-testid="records-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="records-open-imports"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="export-csv"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="export-json"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="export-xlsx"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="record-edit-rec-1"]').exists()).toBe(false)

    // Details and history remain readable.
    await wrapper.get('[data-testid="record-detail-rec-1"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="record-payload"]').text()).toContain('"char": "明"')
    expect(wrapper.get('[data-testid="record-history"]').text()).toContain('v2')
    expect(wrapper.get('[data-testid="record-history"]').text()).toContain('提交审核')
    const historyDiffs = wrapper.findAll('[data-testid="record-history-diff"]')
    expect(historyDiffs).toHaveLength(2)
    expect(historyDiffs[0]?.text()).toContain('与 v1 相比')
    expect(historyDiffs[0]?.text()).toContain('strokeSystems 修改')
    expect(historyDiffs[0]?.text()).toContain('notes 新增')
    expect(historyDiffs[1]?.text()).toContain('初始版本')
    expect(wrapper.get('[data-testid="record-history"]').text()).toContain('查看字段变化值')
    expect(wrapper.get('[data-testid="record-history"]').text()).toContain('合成备注')
    expect(wrapper.find('[data-testid="record-edit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="record-submit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="record-retire"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="record-review-box"]').exists()).toBe(false)
    await wrapper.get('.slideover__close').trigger('click')
    await settle()

    // Sources and imports tabs are read-only too.
    await wrapper.get('[data-testid="data-tab-sources"]').trigger('click')
    await settle()
    expect(wrapper.find('[data-testid="source-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="source-edit-src-authorized"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="sources-table"]').text()).toContain('synthetic.classics')

    await wrapper.get('[data-testid="data-tab-imports"]').trigger('click')
    await settle()
    expect(wrapper.text()).toContain('仅可查看导入批次')
    expect(wrapper.find('[data-testid="import-preview"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="import-preview-result"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="import-template-csv"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="import-apply"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="batch-rollback-batch-1"]').exists()).toBe(false)

    wrapper.unmount()
  })

  it('validates dynamic JSON fields inline, then creates a record with the parsed payload', async () => {
    const created: DataRecord = {
      ...draftRecord,
      id: 'rec-2',
      key: '明',
      payload: { char: '明', strokeSystems: [{ system: 'modern', strokes: 8, source: 'synthetic-dict' }] },
    }
    vi.mocked(dataApi.createRecord).mockResolvedValue(created)

    const wrapper = mountPage()
    await settle()

    await wrapper.get('[data-testid="records-create"]').trigger('click')
    await settle()
    expect(wrapper.text()).toContain('新增资料记录')
    // Default dataset + first authorized source are preselected.
    expect((wrapper.get('[data-testid="record-dataset"]').element as HTMLSelectElement).value).toBe('hanzi')
    expect((wrapper.get('[data-testid="record-source"]').element as HTMLSelectElement).value).toBe('src-authorized')
    expect(wrapper.get('[data-testid="record-source-auth-hint"]').text()).toContain('来源授权已登记')

    await wrapper.get('[data-testid="record-key"]').setValue('明')
    await wrapper.get('[data-testid="record-field-char"]').setValue('明')
    await wrapper.get('[data-testid="record-field-strokeSystems"]').setValue('{"system": "modern",')
    await wrapper.get('[data-testid="record-save"]').trigger('click')
    await settle()

    expect(dataApi.createRecord).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="record-field-error-strokeSystems"]').text()).toContain('JSON 格式错误')

    await wrapper
      .get('[data-testid="record-field-strokeSystems"]')
      .setValue('[{"system":"modern","strokes":8,"source":"synthetic-dict"}]')
    await wrapper.get('[data-testid="record-save"]').trigger('click')
    await settle()

    expect(dataApi.createRecord).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.createRecord).mock.calls[0]?.[0]).toEqual({
      datasetId: 'hanzi',
      key: '明',
      sourceId: 'src-authorized',
      payload: {
        char: '明',
        strokeSystems: [{ system: 'modern', strokes: 8, source: 'synthetic-dict' }],
      },
    })
    expect(dataApi.records).toHaveBeenCalledTimes(2)
    // Record mutations also refresh per-source reference counts in the sources tab.
    expect(dataApi.sources).toHaveBeenCalledTimes(2)
    expect(toasts.some((toast) => toast.title === '记录已创建')).toBe(true)

    wrapper.unmount()
  })

  it('shows the source authorization warning in detail and surfaces approve failures', async () => {
    const inReview: DataRecord = {
      ...draftRecord,
      sourceId: 'src-pending',
      version: 2,
      reviewStatus: 'in_review',
    }
    vi.mocked(dataApi.records).mockResolvedValue({ items: [inReview], total: 1 })
    vi.mocked(dataApi.record).mockResolvedValue(inReview)
    vi.mocked(dataApi.recordHistory).mockResolvedValue(historyVersions)
    vi.mocked(dataApi.reviewRecord).mockRejectedValue(
      new ApiError({
        status: 422,
        code: 'source_not_authorized',
        message: '来源未完成授权登记，不能审核通过',
        requestId: 'req-src-422',
      }),
    )

    const wrapper = mountPage()
    await settle()

    await wrapper.get('[data-testid="record-detail-rec-1"]').trigger('click')
    await settle()

    expect(wrapper.get('[data-testid="record-source-warning"]').text()).toContain('来源尚未完成授权登记')
    expect(wrapper.get('[data-testid="record-source-warning"]').text()).toContain('source_not_authorized')
    expect(wrapper.find('[data-testid="record-review-box"]').exists()).toBe(true)

    // Approve requires a review note.
    await wrapper.get('[data-testid="record-review-approve"]').trigger('click')
    await settle()
    expect(dataApi.reviewRecord).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="record-review-note-error"]').text()).toContain('审核备注')

    await wrapper.get('[data-testid="record-review-note"]').setValue('来源已核验，拟通过')
    await wrapper.get('[data-testid="record-review-approve"]').trigger('click')
    await settle()

    expect(dataApi.reviewRecord).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.reviewRecord).mock.calls[0]).toEqual([
      'rec-1',
      { action: 'approve', comment: '来源已核验，拟通过' },
    ])
    const errorBox = wrapper.get('[data-testid="record-action-error"]').text()
    expect(errorBox).toContain('来源未完成授权登记，不能审核通过')
    expect(errorBox).toContain('需先将来源更新为“已授权”')
    expect(errorBox).toContain('req-src-422')

    wrapper.unmount()
  })
})

describe('DataPage · sources & export', () => {
  it('lists sources with license/authorization info and creates a validated source', async () => {
    const createdSource: DataSource = {
      id: 'src-new',
      code: 'synthetic.demo',
      name: '合成演示来源',
      kind: 'other',
      publisher: '',
      licenseName: '',
      licenseUrl: '',
      authorizationStatus: 'pending',
      sourceVersion: '',
      notes: '',
    }
    vi.mocked(dataApi.sources)
      .mockResolvedValueOnce([authorizedSource, pendingSource])
      .mockResolvedValue([authorizedSource, pendingSource, createdSource])
    vi.mocked(dataApi.createSource).mockResolvedValue(createdSource)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="data-tab-sources"]').trigger('click')
    await settle()

    const table = wrapper.get('[data-testid="sources-table"]').text()
    expect(table).toContain('合成授权典籍来源')
    expect(table).toContain('synthetic.classics')
    expect(table).toContain('\u5df2\u6388\u6743')
    expect(table).toContain('\u5f85\u786e\u8ba4')
    expect(table).toContain('CC BY 4.0')
    expect(wrapper.get('[data-testid="sources-table"] a.license-link').attributes('href')).toBe(
      'https://example.test/license',
    )

    await wrapper.get('[data-testid="source-create"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="source-code"]').setValue('Bad Code')
    await wrapper.get('[data-testid="source-name"]').setValue('合成演示来源')
    await wrapper.get('[data-testid="source-save"]').trigger('click')
    await settle()
    expect(dataApi.createSource).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="source-code-error"]').text()).toContain('字母或数字开头')

    await wrapper.get('[data-testid="source-code"]').setValue('synthetic.demo')
    await wrapper.get('[data-testid="source-save"]').trigger('click')
    await settle()

    expect(dataApi.createSource).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.createSource).mock.calls[0]?.[0]).toEqual({
      code: 'synthetic.demo',
      name: '合成演示来源',
      kind: 'other',
      publisher: '',
      licenseName: '',
      licenseUrl: '',
      authorizationStatus: 'pending',
      sourceVersion: '',
      notes: '',
    })
    expect(dataApi.sources).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="sources-table"]').text()).toContain('合成演示来源')

    wrapper.unmount()
  })

  it('downloads CSV/JSON/XLSX exports through same-origin GET URLs', async () => {
    const wrapper = mountPage()
    await settle()

    await wrapper.get('[data-testid="export-csv"]').trigger('click')
    await wrapper.get('[data-testid="export-json"]').trigger('click')
    await wrapper.get('[data-testid="export-xlsx"]').trigger('click')

    expect(dataApi.exportUrl).toHaveBeenNthCalledWith(1, 'hanzi', 'csv')
    expect(dataApi.exportUrl).toHaveBeenNthCalledWith(2, 'hanzi', 'json')
    expect(dataApi.exportUrl).toHaveBeenNthCalledWith(3, 'hanzi', 'xlsx')
    expect(triggerBrowserDownload).toHaveBeenNthCalledWith(1, '/api/v1/admin/data/export?dataset=hanzi&format=csv')
    expect(triggerBrowserDownload).toHaveBeenNthCalledWith(3, '/api/v1/admin/data/export?dataset=hanzi&format=xlsx')

    wrapper.unmount()
  })

  it('shows the no-permission state without calling any data API', async () => {
    signIn([])
    const wrapper = mountPage()
    await settle()

    expect(wrapper.text()).toContain('没有查看基础资料的权限')
    expect(dataApi.datasets).not.toHaveBeenCalled()
    expect(dataApi.sources).not.toHaveBeenCalled()
    expect(dataApi.records).not.toHaveBeenCalled()

    wrapper.unmount()
  })
})

const previewBase: ImportPreview = {
  datasetId: 'hanzi',
  format: 'csv',
  fileName: 'hanzi.csv',
  columns: ['汉字', '笔画', '备注'],
  // Mirrors the server: Go marshals a mapping map with sorted source-column keys,
  // which is not the file-column order the form uses when it rebuilds the mapping.
  mapping: { 备注: '', 汉字: 'char', 笔画: 'strokeSystems' },
  totalRows: 2,
  validRows: 1,
  errorRows: 1,
  errors: [
    { row: 2, key: '亮', column: '笔画', field: 'strokeSystems', code: 'invalid_json', message: 'JSON 解析失败' },
  ],
  rows: [{ row: 1, key: '明', sourceId: 'src-authorized', payload: { char: '明' }, action: 'create' }],
  rowsTruncated: false,
  impact: { create: 1, update: 0, validRows: 1, errorRows: 1, skippedRows: 0 },
  previewDigest: 'digest-first',
  skipInvalidRows: false,
  canApply: false,
  dataImpact: {
    dataset: hanziDataset,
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
    history: {
      supported: false,
      note: 'R1 计算引擎不消费基础资料或数据包，暂无按数据版本统计的历史结果引用；R2 引擎接入后必须补齐数据版本引用与重算统计。',
    },
    note: '基础资料变更不会自动改写历史计算结果；重算必须创建新记录并保留旧版。',
  },
}

const appliedBatch: ImportBatch = {
  id: 'batch-1',
  datasetId: 'hanzi',
  format: 'csv',
  fileName: 'hanzi.csv',
  status: 'applied',
  totalRows: 2,
  validRows: 1,
  errorRows: 1,
  appliedRows: 1,
  skippedRows: 1,
  createdBy: 'admin-1',
  createdByEmail: 'root@example.test',
  createdAt: '2026-12-30T06:00:00Z',
}

async function selectImportFile(wrapper: VueWrapper, name: string, content: string): Promise<void> {
  const input = wrapper.get('[data-testid="import-file"]')
  const file = new File([content], name, { type: 'text/csv' })
  Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
  await input.trigger('change')
}

describe('DataPage · imports', () => {
  it('validates files, previews error rows, blocks apply without skip, then applies with the digest', async () => {
    const previewWithSkip: ImportPreview = {
      ...previewBase,
      impact: { create: 1, update: 0, validRows: 1, errorRows: 1, skippedRows: 1 },
      previewDigest: 'digest-skip',
      skipInvalidRows: true,
      canApply: true,
    }
    vi.mocked(dataApi.imports)
      .mockResolvedValueOnce({ items: [], total: 0 })
      .mockResolvedValue({ items: [appliedBatch], total: 1 })
    vi.mocked(dataApi.previewImport)
      .mockResolvedValueOnce(previewBase)
      .mockResolvedValueOnce(previewWithSkip)
    vi.mocked(dataApi.applyImport).mockResolvedValue(appliedBatch)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="data-tab-imports"]').trigger('click')
    await settle()

    // Header-only templates download through same-origin GET for the selected dataset.
    await wrapper.get('[data-testid="import-template-csv"]').trigger('click')
    await wrapper.get('[data-testid="import-template-xlsx"]').trigger('click')
    await settle()
    expect(triggerBrowserDownload).toHaveBeenNthCalledWith(
      1,
      '/api/v1/admin/data/datasets/hanzi/import-template?format=csv',
    )
    expect(triggerBrowserDownload).toHaveBeenNthCalledWith(
      2,
      '/api/v1/admin/data/datasets/hanzi/import-template?format=xlsx',
    )
    expect(toasts.some((toast) => toast.title === '开始下载 CSV 导入模板')).toBe(true)

    // Unsupported extension is rejected before any preview request.
    await selectImportFile(wrapper, 'notes.txt', 'x')
    await settle()
    expect(wrapper.get('[data-testid="import-file-error"]').text()).toContain('.csv')
    expect(dataApi.previewImport).not.toHaveBeenCalled()

    await selectImportFile(wrapper, 'hanzi.csv', '汉字,笔画,备注\n明,[],合成')
    await settle()
    await wrapper.get('[data-testid="import-preview"]').trigger('click')
    await settle()

    expect(dataApi.previewImport).toHaveBeenCalledTimes(1)
    const firstPreviewInput = vi.mocked(dataApi.previewImport).mock.calls[0]?.[0]
    expect(firstPreviewInput).toMatchObject({
      datasetId: 'hanzi',
      format: 'csv',
      skipInvalidRows: false,
    })
    expect(firstPreviewInput?.mapping).toBeUndefined()
    expect(firstPreviewInput?.file).toBeInstanceOf(File)

    expect(wrapper.get('[data-testid="preview-summary"]').text()).toContain('2')
    expect(wrapper.find('[data-testid="import-preview-result"]').exists()).toBe(true)
    // The trigger button and the rendered result must stay separately addressable.
    expect(wrapper.findAll('[data-testid="import-preview"]')).toHaveLength(1)
    // A fresh preview must not be marked stale just because the server serialised
    // mapping keys in a different order than the file columns.
    expect(wrapper.find('[data-testid="import-stale-warning"]').exists()).toBe(false)
    const importImpact = wrapper.get('[data-testid="import-data-impact"]').text()
    expect(importImpact).toContain('变更前规则影响')
    expect(importImpact).toContain('自动重算：否')
    expect(importImpact).toContain('引用该数据集的规则版本：1 个（已发布 0 个）')
    expect(importImpact).toContain('sample.formula@9.9.8（draft · sample）')
    expect(importImpact).toContain('受影响模块：sample')
    expect(importImpact).toContain('受影响字段：result')
    expect(importImpact).toContain('历史结果引用：暂不可统计')
    expect(importImpact).toContain('不会自动改写历史计算结果')
    expect(wrapper.get('[data-testid="import-errors"]').text()).toContain('JSON 解析失败')
    expect(wrapper.get('[data-testid="import-errors"]').text()).toContain('invalid_json')
    // The error report is generated from the displayed preview (no extra request).
    await wrapper.get('[data-testid="import-errors-download"]').trigger('click')
    expect(triggerTextDownload).toHaveBeenCalledTimes(1)
    const [reportName, reportCsv] = vi.mocked(triggerTextDownload).mock.calls[0] ?? []
    expect(reportName).toMatch(/^mingli-import-errors-hanzi-\d{8}T\d{6}Z\.csv$/)
    expect(reportCsv).toContain('row,key,column,field,code,message')
    expect(reportCsv).toContain('2,亮,笔画,strokeSystems,invalid_json,JSON 解析失败')
    expect(wrapper.get('[data-testid="import-rows"]').text()).toContain('明')
    expect(wrapper.get('[data-testid="import-error-warning"]').text()).toContain('存在 1 行错误')

    // Apply is blocked while error rows exist and skipping is off.
    await wrapper.get('[data-testid="import-apply"]').trigger('click')
    await settle()
    expect(dataApi.applyImport).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="import-blocked"]').text()).toContain('1 行错误')

    // Ticking "skip invalid rows" invalidates the preview until re-previewed.
    await wrapper.get('[data-testid="import-skip"]').setValue(true)
    await settle()
    expect(wrapper.find('[data-testid="import-stale-warning"]').exists()).toBe(true)
    await wrapper.get('[data-testid="import-apply"]').trigger('click')
    await settle()
    expect(dataApi.applyImport).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="import-blocked"]').text()).toContain('重新预览')

    await wrapper.get('[data-testid="import-preview"]').trigger('click')
    await settle()
    expect(dataApi.previewImport).toHaveBeenCalledTimes(2)
    const secondPreviewInput = vi.mocked(dataApi.previewImport).mock.calls[1]?.[0]
    expect(secondPreviewInput).toMatchObject({
      datasetId: 'hanzi',
      format: 'csv',
      skipInvalidRows: true,
      mapping: { 汉字: 'char', 笔画: 'strokeSystems' },
    })
    expect(wrapper.get('[data-testid="import-skip-notice"]').text()).toContain('将跳过 1 行错误')

    await wrapper.get('[data-testid="import-apply"]').trigger('click')
    await settle()

    expect(dataApi.applyImport).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.applyImport).mock.calls[0]?.[0]).toMatchObject({
      datasetId: 'hanzi',
      format: 'csv',
      mapping: { 汉字: 'char', 笔画: 'strokeSystems' },
      skipInvalidRows: true,
      previewDigest: 'digest-skip',
    })
    const applied = wrapper.get('[data-testid="import-applied"]').text()
    expect(applied).toContain('batch-1')
    expect(applied).toContain('已导入')
    expect(wrapper.get('[data-testid="batches-table"]').text()).toContain('hanzi.csv')
    // Importing records refreshes both dataset and source reference counts.
    expect(dataApi.sources).toHaveBeenCalledTimes(2)

    // Starting another import must not leave the previous success card on screen.
    await selectImportFile(wrapper, 'next.csv', '汉字\n明')
    await settle()
    expect(wrapper.find('[data-testid="import-applied"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="import-preview-result"]').exists()).toBe(false)

    wrapper.unmount()
  })

  it('confirms a batch rollback and reports restored, retired and skipped conflict rows', async () => {
    const batchDetail: ImportBatch = {
      ...appliedBatch,
      fileSha256: 'sha256-synthetic',
      fileSize: 2048,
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
        {
          row: 2,
          status: 'skipped',
          key: '亮',
          errors: [{ row: 2, key: '亮', field: 'strokeSystems', code: 'invalid_json', message: 'JSON 解析失败' }],
        },
      ],
    }
    const rolledBackDetail: ImportBatch = {
      ...batchDetail,
      status: 'rolled_back',
      rolledBackBy: 'admin-1',
      rolledBackByEmail: 'root@example.test',
      rolledBackAt: '2026-12-30T06:10:00Z',
      rollback: {
        restored: [],
        retired: [{ recordId: 'rec-1', key: '明', version: 2 }],
        skipped: [
          { recordId: 'rec-2', key: '亮', reason: 'version_conflict', expectedVersion: 2, currentVersion: 3 },
        ],
      },
    }
    vi.mocked(dataApi.imports)
      .mockResolvedValueOnce({ items: [appliedBatch], total: 1 })
      .mockResolvedValue({ items: [{ ...appliedBatch, status: 'rolled_back' }], total: 1 })
    vi.mocked(dataApi.importDetail).mockResolvedValue(batchDetail)
    vi.mocked(dataApi.rollbackImport).mockResolvedValue(rolledBackDetail)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="data-tab-imports"]').trigger('click')
    await settle()

    expect(wrapper.get('[data-testid="batches-table"]').text()).toContain('已导入')
    await wrapper.get('[data-testid="batch-rollback-batch-1"]').trigger('click')
    await settle()

    expect(dataApi.importDetail).toHaveBeenCalledWith('batch-1')
    expect(wrapper.get('[data-testid="rollback-confirm"]').text()).toContain('确认回滚批次')
    expect(wrapper.find('[data-testid="batch-rows"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="batch-rows"]').text()).toContain('JSON 解析失败')

    // Skipped rows keep their errors in the batch, so the report stays available.
    await wrapper.get('[data-testid="batch-skipped-report"]').trigger('click')
    expect(triggerTextDownload).toHaveBeenCalledTimes(1)
    const [skippedName, skippedCsv] = vi.mocked(triggerTextDownload).mock.calls[0] ?? []
    expect(skippedName).toMatch(/^mingli-import-skipped-hanzi-\d{8}T\d{6}Z\.csv$/)
    expect(skippedCsv).toContain('2,亮,,strokeSystems,invalid_json,JSON 解析失败')

    await wrapper.get('[data-testid="rollback-confirm-button"]').trigger('click')
    await settle()

    expect(dataApi.rollbackImport).toHaveBeenCalledTimes(1)
    expect(vi.mocked(dataApi.rollbackImport).mock.calls[0]?.[0]).toBe('batch-1')
    const result = wrapper.get('[data-testid="rollback-result"]').text()
    expect(result).toContain('恢复')
    expect(result).toContain('停用（本批次新建）')
    expect(result).toContain('跳过（冲突）')
    expect(result).toContain('亮')
    expect(result).toContain('版本冲突')
    expect(result).toContain('期望 v2，当前 v3')
    expect(result).toContain('明')
    expect(dataApi.imports).toHaveBeenCalledTimes(2)
    expect(toasts.some((toast) => toast.title === '批次已回滚')).toBe(true)

    wrapper.unmount()
  })

  it('clears the applied card after rolling its batch back in the detail drawer', async () => {
    const rolledBack: ImportBatch = {
      ...appliedBatch,
      status: 'rolled_back',
      rollback: {
        restored: [],
        retired: [{ recordId: 'rec-1', key: '明', version: 2 }],
        skipped: [],
      },
    }
    vi.mocked(dataApi.imports).mockResolvedValue({ items: [], total: 0 })
    vi.mocked(dataApi.previewImport).mockResolvedValue(previewBase)
    vi.mocked(dataApi.applyImport).mockResolvedValue(appliedBatch)
    vi.mocked(dataApi.importDetail).mockResolvedValue(appliedBatch)
    vi.mocked(dataApi.rollbackImport).mockResolvedValue(rolledBack)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="data-tab-imports"]').trigger('click')
    await settle()
    await selectImportFile(wrapper, 'hanzi.csv', '汉字,笔画,备注\n明,[],合成')
    await wrapper.get('[data-testid="import-preview"]').trigger('click')
    await settle()

    // previewBase cannot be applied while it contains an error row: tick skip and re-preview.
    await wrapper.get('[data-testid="import-skip"]').setValue(true)
    vi.mocked(dataApi.previewImport).mockResolvedValue({ ...previewBase, skipInvalidRows: true, canApply: true })
    await wrapper.get('[data-testid="import-preview"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="import-apply"]').trigger('click')
    await settle()
    expect(wrapper.find('[data-testid="import-applied"]').exists()).toBe(true)

    await wrapper.get('[data-testid="import-applied-detail"]').trigger('click')
    await settle()
    expect(wrapper.find('[data-testid="batch-detail"]').exists()).toBe(true)
    await wrapper.get('[data-testid="rollback-open"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="rollback-confirm-button"]').trigger('click')
    await settle()

    expect(dataApi.rollbackImport).toHaveBeenCalledWith('batch-1')
    expect(wrapper.find('[data-testid="rollback-result"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="import-applied"]').exists()).toBe(false)

    wrapper.unmount()
  })
})
