import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import type { SessionUser } from '@mingli/contracts'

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

import { adminApi } from '../api/admin'
import App from '../App.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

const bareAdmin: SessionUser = {
  id: 'admin-bare',
  email: 'bare@example.test',
  displayName: '无模块管理员',
  status: 'active',
  createdAt: '2026-12-30T05:00:00Z',
  roles: [
    {
      code: 'ai_ops_admin',
      name: 'AI 运营管理员',
      scope: 'admin',
      description: '仅用于验证无模块权限空态',
    },
  ],
  permissions: [],
}

afterEach(() => {
  authState.status = 'checking'
  authState.user = null
  authState.notice = null
  toasts.splice(0)
  vi.clearAllMocks()
})

describe('App shell', () => {
  it('shows the no-permission empty state when the admin has no readable module, and still allows logout', async () => {
    vi.mocked(adminApi.me).mockResolvedValue({ user: bareAdmin, csrfToken: 'csrf-bare' })
    vi.mocked(adminApi.logout).mockResolvedValue(undefined)
    authState.status = 'checking'
    authState.user = null
    authState.notice = null

    const wrapper = mount(App)
    await flushPromises()

    expect(wrapper.text()).toContain('当前账号暂无可访问的后台模块')
    expect(wrapper.text()).toContain('无模块管理员')
    expect(wrapper.findAll('.sidebar .nav-item')).toHaveLength(0)
    expect(wrapper.text()).not.toContain('仪表盘')

    const logoutButtons = wrapper.findAll('button').filter((button) => button.text().includes('退出登录'))
    expect(logoutButtons.length).toBeGreaterThanOrEqual(2)
    await logoutButtons[0]?.trigger('click')
    await flushPromises()

    expect(adminApi.logout).toHaveBeenCalledTimes(1)
    expect(wrapper.get('h1').text()).toBe('登录管理后台')
    expect(wrapper.text()).toContain('已安全退出管理后台。')
    wrapper.unmount()
  })
})
