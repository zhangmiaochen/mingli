import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AuthSession } from '@mingli/contracts'

vi.mock('@/api/auth', () => ({
  fetchSessionRequest: vi.fn(),
  loginRequest: vi.fn(),
  logoutRequest: vi.fn(),
}))

vi.mock('@/api/sampleCalculations', () => ({
  listSampleCalculations: vi.fn(),
  createSampleCalculation: vi.fn(),
}))

import { fetchSessionRequest } from '@/api/auth'
import { ApiError } from '@/api/http'
import { listSampleCalculations } from '@/api/sampleCalculations'
import { resetRouterForTests } from '@/router'
import { authState, handleUnauthorized, resetAuthStore } from '@/stores/auth'
import App from '@/App.vue'
import { makeSession } from '@/test/factories'

const fetchSessionMock = vi.mocked(fetchSessionRequest)
const listMock = vi.mocked(listSampleCalculations)

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function networkError(): ApiError {
  return new ApiError({ status: 0, code: 'network_error', message: '无法连接服务，请检查网络后重试' })
}

beforeEach(() => {
  vi.clearAllMocks()
  resetAuthStore()
  fetchSessionMock.mockReset()
  listMock.mockReset()
  listMock.mockResolvedValue({ items: [], total: 0 })
  resetRouterForTests('#/overview')
  localStorage.clear()
  sessionStorage.clear()
})

afterEach(() => {
  resetRouterForTests('')
})

describe('App · session restore', () => {
  it('shows the boot screen while /auth/me is pending and never flashes the login form', async () => {
    const gate = deferred<AuthSession>()
    fetchSessionMock.mockReturnValueOnce(gate.promise)

    const wrapper = mount(App)

    expect(wrapper.text()).toContain('正在恢复会话')
    expect(wrapper.find('#login-email').exists()).toBe(false)
    expect(wrapper.find('.shell').exists()).toBe(false)
    expect(wrapper.find('.overview').exists()).toBe(false)

    gate.resolve(makeSession())
    await flushPromises()

    expect(wrapper.find('#login-email').exists()).toBe(false)
    expect(wrapper.find('.overview').exists()).toBe(true)
    expect(wrapper.find('.hero__title').text()).toContain('测试管理员')
    expect(wrapper.find('.shell').exists()).toBe(true)
    expect(window.location.hash).toBe('#/overview')
    expect(fetchSessionMock).toHaveBeenCalledTimes(1)
  })

  it('sends a guest deep-linking to verification to login and remembers the target', async () => {
    resetRouterForTests('#/verify')
    fetchSessionMock.mockRejectedValueOnce(
      new ApiError({ status: 401, code: 'unauthenticated', message: '请先登录' }),
    )

    const wrapper = mount(App)
    await flushPromises()
    await nextTick()

    expect(wrapper.find('#login-email').exists()).toBe(true)
    expect(wrapper.find('.boot').exists()).toBe(false)
    expect(window.location.hash).toBe('#/login?redirect=%2Fverify')
    expect(wrapper.find('.login-redirect').text()).toContain('工程验证')
    expect(wrapper.find('.login-notice').exists()).toBe(false)
    expect(listMock).not.toHaveBeenCalled()
  })

  it('sends a guest on the overview to a clean login URL', async () => {
    fetchSessionMock.mockRejectedValueOnce(
      new ApiError({ status: 401, code: 'unauthenticated', message: '请先登录' }),
    )

    const wrapper = mount(App)
    await flushPromises()
    await nextTick()

    expect(wrapper.find('#login-email').exists()).toBe(true)
    expect(window.location.hash).toBe('#/login')
  })

  it('returns a signed-in visitor from the login URL to the requested page', async () => {
    resetRouterForTests('#/login?redirect=%2Fverify')
    fetchSessionMock.mockResolvedValueOnce(makeSession())

    const wrapper = mount(App)
    await flushPromises()
    await nextTick()

    expect(window.location.hash).toBe('#/verify')
    expect(wrapper.find('.verify').exists()).toBe(true)
    expect(wrapper.find('#login-email').exists()).toBe(false)
    expect(listMock).toHaveBeenCalledTimes(1)
    expect(listMock).toHaveBeenCalledWith({ limit: 8, offset: 0 })
  })

  it('redirects to login with a notice when a protected request returns 401', async () => {
    resetRouterForTests('#/verify')
    fetchSessionMock.mockResolvedValueOnce(makeSession())
    const wrapper = mount(App)
    await flushPromises()
    await nextTick()
    expect(wrapper.find('.verify').exists()).toBe(true)

    handleUnauthorized()
    await flushPromises()
    await nextTick()

    expect(authState.status).toBe('guest')
    expect(wrapper.find('#login-email').exists()).toBe(true)
    expect(window.location.hash).toBe('#/login?redirect=%2Fverify')
    expect(wrapper.find('.login-notice').text()).toContain('登录状态已失效')
  })
})

describe('App · restore failure', () => {
  it('shows a retryable error screen instead of guessing the session state', async () => {
    fetchSessionMock.mockRejectedValueOnce(networkError())

    const wrapper = mount(App)
    await flushPromises()

    expect(wrapper.text()).toContain('暂时无法确认登录状态')
    expect(wrapper.text()).toContain('无法连接服务，请检查网络后重试')
    expect(wrapper.find('#login-email').exists()).toBe(false)
    expect(wrapper.find('.shell').exists()).toBe(false)

    fetchSessionMock.mockResolvedValueOnce(makeSession())
    const retry = wrapper.findAll('button').find((button) => button.text().includes('重新连接'))
    expect(retry).toBeDefined()
    await retry?.trigger('click')
    await flushPromises()

    expect(authState.status).toBe('authenticated')
    expect(wrapper.find('.overview').exists()).toBe(true)
    expect(wrapper.find('.hero__title').text()).toContain('测试管理员')
  })

  it('lets the user continue to the login form manually', async () => {
    fetchSessionMock.mockRejectedValueOnce(networkError())

    const wrapper = mount(App)
    await flushPromises()

    const goToLogin = wrapper.findAll('button').find((button) => button.text().includes('前往登录页'))
    expect(goToLogin).toBeDefined()
    await goToLogin?.trigger('click')
    await flushPromises()
    await nextTick()

    expect(authState.status).toBe('guest')
    expect(wrapper.find('#login-email').exists()).toBe(true)
    expect(wrapper.find('.boot-error').exists()).toBe(false)
  })
})
