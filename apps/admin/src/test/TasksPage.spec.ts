import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { BackgroundTask, Role, SessionUser } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'

vi.mock('../api/admin', () => ({
  TASK_PAGE_SIZE: 20,
  adminApi: {
    tasks: vi.fn(),
    enqueueEcho: vi.fn(),
  },
}))

import { adminApi } from '../api/admin'
import { ApiError } from '../api/client'
import TasksPage from '../pages/TasksPage.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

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

function makeTask(overrides: Partial<BackgroundTask> = {}): BackgroundTask {
  return {
    id: 'task-echo-1',
    type: 'system.echo',
    status: 'queued',
    payload: { message: 'R0 echo 连通性验证' },
    result: null,
    ownerUserId: 'admin-1',
    attempts: 0,
    maxAttempts: 3,
    lastError: '',
    createdAt: '2026-12-30T05:00:00Z',
    updatedAt: '2026-12-30T05:00:00Z',
    completedAt: null,
    ...overrides,
  }
}

beforeEach(() => {
  // Only the poll interval is faked so flushPromises() (real setTimeout) still resolves.
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
  signIn([adminPermissions.tasksRead, adminPermissions.systemManage])
  vi.mocked(adminApi.tasks).mockReset()
  vi.mocked(adminApi.enqueueEcho).mockReset()
  toasts.splice(0)
})

afterEach(() => {
  vi.clearAllTimers()
  vi.useRealTimers()
  toasts.splice(0)
})

describe('TasksPage', () => {
  it('polls every 4 seconds and clears the interval when unmounted', async () => {
    vi.mocked(adminApi.tasks).mockResolvedValue({ items: [], total: 0 })

    const wrapper = mount(TasksPage)
    await flushPromises()
    expect(adminApi.tasks).toHaveBeenCalledTimes(1)
    expect(adminApi.tasks).toHaveBeenLastCalledWith({ limit: 20, offset: 0 })
    expect(wrapper.text()).toContain('每 4 秒自动刷新')

    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(adminApi.tasks).toHaveBeenCalledTimes(2)

    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(adminApi.tasks).toHaveBeenCalledTimes(3)

    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(12000)
    await flushPromises()
    expect(adminApi.tasks).toHaveBeenCalledTimes(3)
  })

  it('shows no-permission guidance when the API answers 403', async () => {
    vi.mocked(adminApi.tasks).mockRejectedValue(
      new ApiError({
        status: 403,
        code: 'forbidden',
        message: '当前账号没有所需权限',
        requestId: 'req-403',
      }),
    )

    const wrapper = mount(TasksPage)
    await flushPromises()
    expect(wrapper.text()).toContain('没有查看任务的权限')
    expect(wrapper.text()).toContain('admin.tasks.read')
    expect(wrapper.text()).toContain('req-403')
    wrapper.unmount()
  })

  it('submits a trimmed system.echo task with an idempotency key and shows the result', async () => {
    const queued = makeTask()
    vi.mocked(adminApi.tasks)
      .mockResolvedValueOnce({ items: [], total: 0 })
      .mockResolvedValue({ items: [queued], total: 1 })
    vi.mocked(adminApi.enqueueEcho).mockResolvedValue(queued)

    const wrapper = mount(TasksPage)
    await flushPromises()

    const textarea = wrapper.get('[data-testid="echo-message"]')
    await textarea.setValue('  R0 echo 连通性验证  ')
    expect(wrapper.get('[data-testid="echo-counter"]').text().replace(/\s+/g, ' ')).toBe('13 / 500')

    await wrapper.get('form.echo-form').trigger('submit')
    await flushPromises()

    expect(adminApi.enqueueEcho).toHaveBeenCalledTimes(1)
    const call = vi.mocked(adminApi.enqueueEcho).mock.calls[0]
    expect(call?.[0]).toEqual({
      type: 'system.echo',
      payload: { message: 'R0 echo 连通性验证' },
    })
    expect(typeof call?.[1]).toBe('string')
    expect(call?.[1]?.startsWith('admin-echo-')).toBe(true)

    const success = wrapper.get('[data-testid="echo-success"]').text()
    expect(success).toContain('R0 echo 连通性验证')
    expect(success).toContain('排队中')
    expect(success).toContain('0 / 3')

    // The composer resets, the list is refreshed, and the new task is rendered in the table.
    expect((wrapper.get('[data-testid="echo-message"]').element as HTMLTextAreaElement).value).toBe('')
    expect(adminApi.tasks).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('system.echo')
    expect(wrapper.find('[data-task-id="task-echo-1"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('shows validation feedback for an over-long message and does not call the API', async () => {
    vi.mocked(adminApi.tasks).mockResolvedValue({ items: [], total: 0 })
    const wrapper = mount(TasksPage)
    await flushPromises()

    await wrapper.get('[data-testid="echo-message"]').setValue('字'.repeat(501))
    expect(wrapper.get('[data-testid="echo-counter"]').text().replace(/\s+/g, ' ')).toBe('501 / 500')
    await wrapper.get('form.echo-form').trigger('submit')
    await flushPromises()

    expect(adminApi.enqueueEcho).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="echo-validation-error"]').text()).toContain('1 到 500')
    wrapper.unmount()
  })

  it('hides the submit form without admin.system.manage and explains read-only access', async () => {
    signIn([adminPermissions.tasksRead])
    vi.mocked(adminApi.tasks).mockResolvedValue({ items: [], total: 0 })

    const wrapper = mount(TasksPage)
    await flushPromises()
    expect(wrapper.find('[data-testid="echo-submit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="echo-message"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('仅可查看任务队列')
    expect(wrapper.text()).toContain('admin.system.manage')
    wrapper.unmount()
  })
})
