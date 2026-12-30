import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { AuditLog, Role, SessionUser } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'

vi.mock('../api/admin', () => ({
  AUDIT_PAGE_SIZE: 50,
  adminApi: {
    auditLogs: vi.fn(),
  },
}))

vi.mock('../lib/download', () => ({
  triggerBrowserDownload: vi.fn(),
}))

import { adminApi } from '../api/admin'
import { ApiError } from '../api/client'
import { triggerBrowserDownload } from '../lib/download'
import AuditPage from '../pages/AuditPage.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

const auditRead = adminPermissions.auditRead

const adminRole: Role = {
  code: 'super_admin',
  name: '超级管理员',
  scope: 'admin',
  description: '管理全部后台功能',
}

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

function makeLog(overrides: Partial<AuditLog> = {}): AuditLog {
  return {
    id: 'audit-1',
    actorUserId: 'admin-1',
    actorEmail: 'root@example.test',
    action: 'data.record.reviewed',
    resourceType: 'reference_record',
    resourceId: 'rec-1',
    result: 'success',
    requestId: 'req-audit-1',
    details: { kind: 'synthetic' },
    createdAt: '2026-12-30T10:00:00Z',
    ...overrides,
  }
}

function pageOf(items: AuditLog[], total = items.length): { items: AuditLog[]; total: number } {
  return { items, total }
}

beforeEach(() => {
  signIn([auditRead])
  vi.mocked(adminApi.auditLogs).mockReset()
  vi.mocked(triggerBrowserDownload).mockReset()
  toasts.splice(0)
})

describe('AuditPage filters', () => {
  it('renders R1 audit actions/resources with Chinese labels and loads unfiltered first', async () => {
    vi.mocked(adminApi.auditLogs).mockResolvedValue(pageOf([makeLog()]))
    const wrapper = mount(AuditPage)
    await flushPromises()

    expect(adminApi.auditLogs).toHaveBeenCalledWith({ limit: 50, offset: 0 })
    const row = wrapper.get('[data-audit-action="data.record.reviewed"]')
    expect(row.text()).toContain('审核资料记录')
    expect(row.text()).toContain('data.record.reviewed')
    expect(row.text()).toContain('资料记录')
    expect(wrapper.get('[data-testid="audit-total"]').text()).toContain('共 1 条留痕')
  })

  it('applies trimmed filters to the query and keeps them while paging, then resets', async () => {
    const ruleLog = makeLog({ action: 'rule.published', resourceType: 'rule_version', resourceId: 'rule-1' })
    const pageTwoLog = makeLog({ id: 'audit-2', action: 'rule.created', resourceType: 'rule_version', resourceId: 'rule-2' })
    const fromIso = new Date(2026, 11, 30, 0, 0, 0, 0).toISOString()
    const toIso = new Date(2026, 11, 31, 0, 0, 0, 0).toISOString()
    vi.mocked(adminApi.auditLogs)
      .mockResolvedValueOnce(pageOf([makeLog()]))
      .mockResolvedValueOnce(pageOf([ruleLog], 60))
      .mockResolvedValueOnce(pageOf([pageTwoLog], 60))
      .mockResolvedValueOnce(pageOf([makeLog()]))

    const wrapper = mount(AuditPage)
    await flushPromises()
    await wrapper.get('[data-testid="audit-filter-action"]').setValue('  RULE. ')
    await wrapper.get('[data-testid="audit-filter-resource"]').setValue('rule_version')
    await wrapper.get('[data-testid="audit-filter-result"]').setValue('success')
    await wrapper.get('[data-testid="audit-filter-actor"]').setValue(' root@example.test ')
    await wrapper.get('[data-testid="audit-filter-requestId"]').setValue(' REQ-ALPHA-1 ')
    await wrapper.get('[data-testid="audit-filter-from"]').setValue('2026-12-30')
    await wrapper.get('[data-testid="audit-filter-to"]').setValue('2026-12-30')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()

    expect(adminApi.auditLogs).toHaveBeenLastCalledWith({
      limit: 50,
      offset: 0,
      action: 'rule.',
      resourceType: 'rule_version',
      result: 'success',
      actor: 'root@example.test',
      requestId: 'req-alpha-1',
      from: fromIso,
      to: toIso,
    })
    expect(wrapper.get('[data-testid="audit-filter-summary"]').text()).toContain('当前筛选')
    expect(wrapper.get('[data-testid="audit-filter-summary"]').text()).toContain('动作含“rule.”')
    expect(wrapper.get('[data-testid="audit-filter-summary"]').text()).toContain('资源：规则版本')
    expect(wrapper.get('[data-testid="audit-filter-summary"]').text()).toContain('请求编号：req-alpha-1')
    expect(wrapper.get('[data-testid="audit-filter-summary"]').text()).toContain('日期：2026-12-30 至 2026-12-30')
    expect(wrapper.get('[data-testid="audit-total"]').text()).toContain('筛选后共 60 条留痕')
    expect(wrapper.get('[data-audit-action="rule.published"]').text()).toContain('发布规则版本')

    const next = wrapper.findAll('button').find((button) => button.text().includes('下一页'))
    expect(next).toBeDefined()
    await next?.trigger('click')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenLastCalledWith({
      limit: 50,
      offset: 50,
      action: 'rule.',
      resourceType: 'rule_version',
      result: 'success',
      actor: 'root@example.test',
      requestId: 'req-alpha-1',
      from: fromIso,
      to: toIso,
    })

    await wrapper.get('[data-testid="audit-reset-filters"]').trigger('click')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenLastCalledWith({ limit: 50, offset: 0 })
    expect(wrapper.find('[data-testid="audit-filter-summary"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="audit-total"]').text()).toContain('共 1 条留痕')
    expect((wrapper.get('[data-testid="audit-filter-action"]').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('[data-testid="audit-filter-actor"]').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('[data-testid="audit-filter-requestId"]').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('[data-testid="audit-filter-from"]').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('[data-testid="audit-filter-to"]').element as HTMLInputElement).value).toBe('')
  })

  it('rejects an invalid action locally without replacing the visible list', async () => {
    vi.mocked(adminApi.auditLogs).mockResolvedValue(pageOf([makeLog()]))
    const wrapper = mount(AuditPage)
    await flushPromises()

    await wrapper.get('[data-testid="audit-filter-action"]').setValue('profile created')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="audit-filter-error"]').text()).toContain('动作代码仅支持')
    expect(wrapper.find('[data-audit-action="data.record.reviewed"]').exists()).toBe(true)

    vi.mocked(adminApi.auditLogs).mockResolvedValueOnce(pageOf([makeLog({ action: 'rule.published' })]))
    await wrapper.get('[data-testid="audit-filter-action"]').setValue('rule.')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-testid="audit-filter-error"]').exists()).toBe(false)
    expect(adminApi.auditLogs).toHaveBeenLastCalledWith({ limit: 50, offset: 0, action: 'rule.' })
  })

  it('rejects an inverted date range locally without changing the query', async () => {
    vi.mocked(adminApi.auditLogs).mockResolvedValue(pageOf([makeLog()]))
    const wrapper = mount(AuditPage)
    await flushPromises()

    await wrapper.get('[data-testid="audit-filter-from"]').setValue('2026-12-31')
    await wrapper.get('[data-testid="audit-filter-to"]').setValue('2026-12-30')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="audit-filter-error"]').text()).toContain('起始日期不能晚于结束日期')
    expect(wrapper.find('[data-audit-action="data.record.reviewed"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="audit-filter-summary"]').exists()).toBe(false)
  })

  it('shows a specific 422 state and can clear the rejected filter', async () => {
    vi.mocked(adminApi.auditLogs)
      .mockResolvedValueOnce(pageOf([makeLog()]))
      .mockRejectedValueOnce(
        new ApiError({
          status: 422,
          code: 'validation_failed',
          message: '动作筛选仅支持字母、数字、点、下划线和连字符，最多 64 个字符',
          requestId: 'req-422',
        }),
      )
      .mockResolvedValueOnce(pageOf([makeLog()]))

    const wrapper = mount(AuditPage)
    await flushPromises()
    await wrapper.get('[data-testid="audit-filter-action"]').setValue('rule.')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('筛选条件不正确')
    expect(wrapper.text()).toContain('req-422')

    await wrapper.get('[data-testid="audit-error-reset"]').trigger('click')
    await flushPromises()
    expect(adminApi.auditLogs).toHaveBeenLastCalledWith({ limit: 50, offset: 0 })
    expect(wrapper.find('[data-audit-action="data.record.reviewed"]').exists()).toBe(true)
  })

  it('exports the applied filters and disables export when no rows match', async () => {
    vi.mocked(adminApi.auditLogs).mockResolvedValue(pageOf([makeLog()]))
    const wrapper = mount(AuditPage)
    await flushPromises()

    await wrapper.get('[data-testid="audit-filter-action"]').setValue('rule.')
    await wrapper.get('[data-testid="audit-filter-actor"]').setValue('reviewer2@example.test')
    await wrapper.get('[data-testid="audit-filter-requestId"]').setValue('REQ-ALPHA-1')
    await wrapper.get('[data-testid="audit-filter-form"]').trigger('submit')
    await flushPromises()
    await wrapper.get('[data-testid="audit-export"]').trigger('click')

    expect(triggerBrowserDownload).toHaveBeenCalledWith(
      '/api/v1/admin/audit-logs/export?action=rule.&actor=reviewer2%40example.test&requestId=req-alpha-1',
    )
    expect(toasts.some((toast) => toast.title === '开始导出审计日志')).toBe(true)

    vi.mocked(adminApi.auditLogs).mockResolvedValueOnce(pageOf([]))
    await wrapper.get('[data-testid="audit-reset-filters"]').trigger('click')
    await flushPromises()
    const exportButton = wrapper.get('[data-testid="audit-export"]')
    expect(exportButton.attributes('disabled')).toBeDefined()
    await exportButton.trigger('click')
    expect(triggerBrowserDownload).toHaveBeenCalledTimes(1)
  })
})
