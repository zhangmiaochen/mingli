import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AuthSession } from '@mingli/contracts'

vi.mock('@/api/auth', () => ({
  fetchSessionRequest: vi.fn(),
  loginRequest: vi.fn(),
  logoutRequest: vi.fn(),
}))

import { loginRequest } from '@/api/auth'
import { ApiError } from '@/api/http'
import { resetRouterForTests } from '@/router'
import { authState, resetAuthStore } from '@/stores/auth'
import { makeSession } from '@/test/factories'
import LoginView from '@/views/LoginView.vue'

const loginMock = vi.mocked(loginRequest)

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

async function fillForm(wrapper: VueWrapper, email: string, password: string): Promise<void> {
  await wrapper.find('#login-email').setValue(email)
  await wrapper.find('#login-password').setValue(password)
}

beforeEach(() => {
  vi.clearAllMocks()
  resetAuthStore()
  authState.status = 'guest'
  resetRouterForTests('#/login')
})

describe('LoginView', () => {
  it('renders the brand, form fields and a masked password with a reveal toggle', async () => {
    const wrapper = mount(LoginView)

    expect(wrapper.text()).toContain('综合命理与占星平台')
    expect(wrapper.find('h1').text()).toBe('登录工作台')
    expect(wrapper.find('#login-email').attributes('type')).toBe('email')
    expect(wrapper.find('#login-password').attributes('type')).toBe('password')

    const reveal = wrapper.find('.login-reveal')
    expect(reveal.attributes('aria-label')).toBe('显示密码')
    expect(reveal.attributes('aria-pressed')).toBe('false')

    await reveal.trigger('click')
    expect(wrapper.find('#login-password').attributes('type')).toBe('text')
    expect(wrapper.find('.login-reveal').attributes('aria-label')).toBe('隐藏密码')
    expect(wrapper.find('.login-reveal').attributes('aria-pressed')).toBe('true')

    await wrapper.find('.login-reveal').trigger('click')
    expect(wrapper.find('#login-password').attributes('type')).toBe('password')
  })

  it('validates empty fields locally and never calls the API', async () => {
    const wrapper = mount(LoginView)

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(loginMock).not.toHaveBeenCalled()
    const errors = wrapper.findAll('.field__error').map((node) => node.text())
    expect(errors).toHaveLength(2)
    expect(errors[0]).toContain('请输入邮箱')
    expect(errors[1]).toContain('请输入密码')
    expect(wrapper.find('#login-email').attributes('aria-invalid')).toBe('true')
    expect(wrapper.find('#login-password').attributes('aria-invalid')).toBe('true')
  })

  it('rejects a malformed email address before submitting', async () => {
    const wrapper = mount(LoginView)
    await fillForm(wrapper, 'not-an-email', 'StrongPassw0rd-2026!')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(loginMock).not.toHaveBeenCalled()
    expect(wrapper.find('#login-email-error').text()).toContain('有效的邮箱地址')
  })

  it('shows a loading state while logging in, then stores the session', async () => {
    const gate = deferred<AuthSession>()
    loginMock.mockReturnValueOnce(gate.promise)
    const wrapper = mount(LoginView)
    await fillForm(wrapper, '  root@example.test  ', 'StrongPassw0rd-2026!')

    await wrapper.find('form').trigger('submit')
    await wrapper.vm.$nextTick()

    const submit = wrapper.find('.login-submit')
    expect(submit.attributes('disabled')).toBeDefined()
    expect(submit.text()).toContain('正在登录')
    expect(wrapper.find('#login-email').attributes('disabled')).toBeDefined()
    expect(loginMock).toHaveBeenCalledWith({
      email: 'root@example.test',
      password: 'StrongPassw0rd-2026!',
    })

    gate.resolve(makeSession())
    await flushPromises()

    expect(authState.status).toBe('authenticated')
    expect(authState.csrfToken).toBe('csrf-token-for-tests')
    expect(wrapper.find('.login-submit').attributes('disabled')).toBeUndefined()
    expect(wrapper.find('.login-submit').text()).toContain('登录')
    expect(localStorage.length).toBe(0)
    expect(sessionStorage.length).toBe(0)
  })

  it('shows a readable server error with its request id and re-enables the form', async () => {
    loginMock.mockRejectedValueOnce(
      new ApiError({
        status: 401,
        code: 'invalid_credentials',
        message: '邮箱或密码错误',
        requestId: 'req_login_401',
      }),
    )
    const wrapper = mount(LoginView)
    await fillForm(wrapper, 'root@example.test', 'wrong-password')

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const alert = wrapper.find('.form-alert')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('邮箱或密码错误')
    expect(alert.text()).toContain('req_login_401')
    expect(wrapper.find('.login-submit').attributes('disabled')).toBeUndefined()
    expect(wrapper.find('#login-email').attributes('disabled')).toBeUndefined()
    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()

    // Editing any field clears the stale server error.
    await wrapper.find('#login-email').setValue('root2@example.test')
    expect(wrapper.find('.form-alert').exists()).toBe(false)
  })

  it('falls back to a readable Chinese message for an unexpected failure', async () => {
    loginMock.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mount(LoginView)
    await fillForm(wrapper, 'root@example.test', 'StrongPassw0rd-2026!')

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('.form-alert').text()).toContain('登录失败，请稍后重试')
  })

  it('shows the expired-session notice from the auth store', () => {
    authState.notice = '登录状态已失效，请重新登录。'
    const wrapper = mount(LoginView)

    const notice = wrapper.find('.login-notice')
    expect(notice.exists()).toBe(true)
    expect(notice.classes()).toContain('alert--warning')
    expect(notice.text()).toContain('登录状态已失效，请重新登录')
  })

  it('mentions that login returns to the verification page when redirected from it', () => {
    resetRouterForTests('#/login?redirect=%2Fverify')
    const wrapper = mount(LoginView)

    expect(wrapper.find('.login-redirect').text()).toContain('工程验证')
  })
})
