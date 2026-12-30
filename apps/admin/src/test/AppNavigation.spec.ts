import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { AdminOverview, SessionUser } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'

vi.mock('../api/admin', () => ({
  USER_PAGE_SIZE: 20,
  AUDIT_PAGE_SIZE: 50,
  TASK_PAGE_SIZE: 20,
  adminApi: {
    login: vi.fn(),
    me: vi.fn(),
    logout: vi.fn(),
    overview: vi.fn(),
    roles: vi.fn(),
    users: vi.fn(),
    createUser: vi.fn(),
    updateUserRoles: vi.fn(),
    auditLogs: vi.fn(),
    tasks: vi.fn(),
    enqueueEcho: vi.fn(),
  },
}))

vi.mock('../api/data', () => ({
  RECORD_PAGE_SIZE: 20,
  IMPORT_PAGE_SIZE: 20,
  buildImportFormData: vi.fn(),
  buildImportApplyFormData: vi.fn(),
  dataApi: {
    datasets: vi.fn(),
    dataset: vi.fn(),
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
  },
}))

vi.mock('../api/rules', () => ({
  RULE_PAGE_SIZE: 20,
  VALIDATION_RUN_PAGE_SIZE: 20,
  rulesApi: {
    algorithms: vi.fn(),
    rules: vi.fn(),
    createRule: vi.fn(),
    rule: vi.fn(),
    updateRule: vi.fn(),
    submitRule: vi.fn(),
    reviewRule: vi.fn(),
    rollbackRule: vi.fn(),
    retireRule: vi.fn(),
    impact: vi.fn(),
    validations: vi.fn(),
    validationRuns: vi.fn(),
    runValidation: vi.fn(),
  },
}))

import { adminApi } from '../api/admin'
import { dataApi } from '../api/data'
import { rulesApi } from '../api/rules'
import App from '../App.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

function sessionUser(permissions: string[]): SessionUser {
  return {
    id: 'admin-nav',
    email: 'nav@example.test',
    displayName: '导航测试管理员',
    status: 'active',
    createdAt: '2026-12-30T05:00:00Z',
    roles: [
      { code: 'reviewer', name: '只读审核员', scope: 'admin', description: '合成测试角色' },
    ],
    permissions,
  }
}

const overviewFixture: AdminOverview = {
  counts: {
    users: 1,
    admins: 1,
    activeSessions: 1,
    tasksQueued: 0,
    tasksRunning: 0,
    tasksSucceeded: 0,
    tasksFailed: 0,
    sampleCalculations: 0,
    auditLogs: 0,
  },
  runtime: {
    appVersion: 'test',
    commit: 'test',
    algorithmVersion: '0.1.0',
    ruleVersion: '1.0.0',
    database: 'sqlite',
    environment: 'test',
  },
  recentAudit: [],
  generatedAt: '2026-12-30T05:00:00Z',
}

async function settle(): Promise<void> {
  await flushPromises()
  await flushPromises()
}

beforeEach(() => {
  authState.status = 'checking'
  authState.user = null
  authState.notice = null
  authState.restoreError = ''
  toasts.splice(0)
  vi.clearAllMocks()
  vi.mocked(dataApi.datasets).mockResolvedValue([])
  vi.mocked(dataApi.sources).mockResolvedValue([])
  vi.mocked(dataApi.records).mockResolvedValue({ items: [], total: 0 })
  vi.mocked(dataApi.imports).mockResolvedValue({ items: [], total: 0 })
  vi.mocked(rulesApi.algorithms).mockResolvedValue([])
  vi.mocked(rulesApi.rules).mockResolvedValue({ items: [], total: 0 })
  vi.mocked(adminApi.overview).mockResolvedValue(overviewFixture)
})

afterEach(() => {
  authState.status = 'checking'
  authState.user = null
  toasts.splice(0)
  document.body.innerHTML = ''
})

describe('App navigation for R1 pages', () => {
  it('shows 基础资料 / 规则与验证 for readers and falls back to the first accessible page', async () => {
    vi.mocked(adminApi.me).mockResolvedValue({
      user: sessionUser([adminPermissions.dataRead, adminPermissions.rulesRead]),
      csrfToken: 'csrf-nav',
    })

    const wrapper = mount(App, { global: { stubs: { teleport: true } } })
    await settle()

    const labels = wrapper.findAll('.nav-item .nav-item__label').map((node) => node.text())
    expect(labels).toEqual(['基础资料', '规则与验证'])

    // 'overview' is inaccessible, so the shell lands on the first readable module: data.
    expect(wrapper.get('h1').text()).toBe('基础资料')
    expect(wrapper.find('[data-testid="records-panel"]').exists()).toBe(true)
    expect(dataApi.datasets).toHaveBeenCalledTimes(1)
    expect(dataApi.sources).toHaveBeenCalledTimes(1)
    expect(rulesApi.algorithms).not.toHaveBeenCalled()

    // Navigating to the rules module mounts RulesPage and loads the rule list.
    const rulesNav = wrapper.findAll('.nav-item').find((node) => node.text().includes('规则与验证'))
    expect(rulesNav).toBeDefined()
    await rulesNav?.trigger('click')
    await settle()

    expect(wrapper.get('h1').text()).toBe('规则与验证')
    expect(wrapper.find('[data-testid="rules-list-panel"]').exists()).toBe(true)
    expect(rulesApi.algorithms).toHaveBeenCalledTimes(1)
    expect(rulesApi.rules).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="rule-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="records-panel"]').exists()).toBe(false)

    wrapper.unmount()
  })

  it('keeps R1 pages hidden and unmounted when the account lacks data/rules read', async () => {
    vi.mocked(adminApi.me).mockResolvedValue({
      user: sessionUser([adminPermissions.dashboardRead]),
      csrfToken: 'csrf-dashboard',
    })

    const wrapper = mount(App, { global: { stubs: { teleport: true } } })
    await settle()

    const labels = wrapper.findAll('.nav-item .nav-item__label').map((node) => node.text())
    expect(labels).toEqual(['仪表盘'])
    expect(wrapper.get('h1').text()).toBe('仪表盘')
    expect(wrapper.find('[data-testid="records-panel"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rules-list-panel"]').exists()).toBe(false)
    expect(dataApi.datasets).not.toHaveBeenCalled()
    expect(dataApi.sources).not.toHaveBeenCalled()
    expect(rulesApi.algorithms).not.toHaveBeenCalled()
    expect(rulesApi.rules).not.toHaveBeenCalled()

    wrapper.unmount()
  })
})
