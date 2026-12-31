import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/auth', () => ({
  fetchSessionRequest: vi.fn(),
  loginRequest: vi.fn(),
  logoutRequest: vi.fn(),
}))

import { logoutRequest } from '@/api/auth'
import { ApiError } from '@/api/http'
import { resetRouterForTests } from '@/router'
import { authState, resetAuthStore } from '@/stores/auth'
import AppShell from '@/components/AppShell.vue'
import { makeRole, makeUser } from '@/test/factories'

const logoutMock = vi.mocked(logoutRequest)

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function signIn(): void {
  resetAuthStore()
  authState.status = 'authenticated'
  authState.user = makeUser({
    displayName: '林知远',
    email: 'lin@example.test',
    roles: [makeRole({ code: 'super_admin', name: '超级管理员', scope: 'admin' })],
  })
  authState.csrfToken = 'csrf-shell-token'
}

beforeEach(() => {
  vi.clearAllMocks()
  signIn()
  logoutMock.mockReset()
  resetRouterForTests('#/overview')
})

describe('AppShell · navigation', () => {
  it('renders brand, active page, disabled business modules with stages, and the current user', () => {
    const wrapper = mount(AppShell, {
      props: { active: 'overview' },
      slots: { default: '<p class="slot-content">页面内容</p>' },
    })

    expect(wrapper.find('.brand__name').text()).toBe('综合命理与占星平台')
    expect(wrapper.find('.slot-content').text()).toBe('页面内容')

    const activeLink = wrapper.find('a.nav-link.is-active')
    expect(activeLink.text()).toContain('总览')
    expect(activeLink.attributes('href')).toBe('#/overview')
    expect(activeLink.attributes('aria-current')).toBe('page')

    const verifyLink = wrapper.find('a.nav-link[href="#/verify"]')
    expect(verifyLink.exists()).toBe(true)
    expect(verifyLink.attributes('aria-current')).toBeUndefined()
    const profilesLink = wrapper.find('a.nav-link[href="#/profiles"]')
    expect(profilesLink.exists()).toBe(true)
    expect(profilesLink.text()).toContain('人物档案')
    const namingLink = wrapper.find('a.nav-link[href="#/naming"]')
    expect(namingLink.exists()).toBe(true)
    expect(namingLink.text()).toContain('命名用字')
    const almanacLink = wrapper.find('a.nav-link[href="#/almanac"]')
    expect(almanacLink.exists()).toBe(true)
    expect(almanacLink.text()).toContain('每日黄历')
    const baziLink = wrapper.find('a.nav-link[href="#/bazi"]')
    expect(baziLink.exists()).toBe(true)
    expect(baziLink.text()).toContain('八字排盘')

    const disabled = wrapper.findAll('.nav-link--disabled')
    expect(disabled).toHaveLength(5)
    for (const item of disabled) {
      expect(item.attributes('disabled')).toBeDefined()
      expect(item.attributes('aria-disabled')).toBe('true')
      expect(item.attributes('title')).toContain('计划于')
    }
    const plannedText = disabled.map((item) => item.text()).join('|')
    for (const name of ['紫微斗数', '占星本命', '姓名测评', '合盘', '运势']) {
      expect(plannedText).toContain(name)
    }
    expect(wrapper.findAll('.nav-link__stage').map((node) => node.text())).toEqual([
      'R4',
      'R2',
      'R2',
      'R2 / R4',
      'R4',
    ])
    expect(wrapper.text()).toContain('尚未开放')

    expect(wrapper.find('.topbar__user-name').text()).toBe('林知远')
    expect(wrapper.find('.topbar__user-role').text()).toBe('超级管理员')
    expect(wrapper.find('.topbar__avatar').text()).toBe('林')
    expect(wrapper.find('.topbar__logout').text()).toContain('退出登录')
    expect(wrapper.find('.stage-pill').text()).toContain('R1')
    expect(wrapper.find('.stage-pill').text()).toContain('数据底座')
    expect(wrapper.find('.shell__footer').text()).toContain('R1 基础数据与计算底座')
    expect(wrapper.find('.shell__footer').text()).toContain('人物档案')
    expect(wrapper.find('.shell__footer').text()).toContain('八字排盘预览')
    expect(wrapper.find('.shell__footer').text()).toContain('命理与占星业务模块尚未开放')
  })

  it('marks the engineering verification link as current on the verify page', () => {
    const wrapper = mount(AppShell, { props: { active: 'verify' } })

    const activeLink = wrapper.find('a.nav-link.is-active')
    expect(activeLink.attributes('href')).toBe('#/verify')
    expect(activeLink.text()).toContain('工程验证')
    expect(wrapper.find('.topbar__crumb-current').text()).toBe('工程验证')
  })

  it('marks the naming link as current on the naming page', () => {
    const wrapper = mount(AppShell, { props: { active: 'naming' } })

    const activeLink = wrapper.find('a.nav-link.is-active')
    expect(activeLink.attributes('href')).toBe('#/naming')
    expect(activeLink.text()).toContain('命名用字')
    expect(wrapper.find('.topbar__crumb-current').text()).toBe('命名用字')
  })

  it('marks the almanac link as current on the almanac page', () => {
    const wrapper = mount(AppShell, { props: { active: 'almanac' } })

    const activeLink = wrapper.find('a.nav-link.is-active')
    expect(activeLink.attributes('href')).toBe('#/almanac')
    expect(activeLink.text()).toContain('每日黄历')
    expect(wrapper.find('.topbar__crumb-current').text()).toBe('每日黄历')
  })

  it('marks the bazi link as current on the bazi page', () => {
    const wrapper = mount(AppShell, { props: { active: 'bazi' } })

    const activeLink = wrapper.find('a.nav-link.is-active')
    expect(activeLink.attributes('href')).toBe('#/bazi')
    expect(activeLink.text()).toContain('八字排盘')
    expect(wrapper.find('.topbar__crumb-current').text()).toBe('八字排盘')
  })
})

describe('AppShell · logout', () => {
  it('shows a loading state, sends the CSRF token, clears the session and goes to login', async () => {
    const gate = deferred<void>()
    logoutMock.mockReturnValueOnce(gate.promise)
    const wrapper = mount(AppShell, { props: { active: 'overview' } })

    await wrapper.find('.topbar__logout').trigger('click')
    await nextTick()

    const button = wrapper.find('.topbar__logout')
    expect(button.attributes('disabled')).toBeDefined()
    expect(button.text()).toContain('退出中')
    expect(logoutMock).toHaveBeenCalledWith('csrf-shell-token')

    gate.resolve(undefined)
    await flushPromises()

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.csrfToken).toBe('')
    expect(authState.loggingOut).toBe(false)
    expect(authState.notice).toBe('已安全退出当前账号。')
    expect(wrapper.find('.topbar__alert').exists()).toBe(false)
    expect(window.location.hash).toBe('#/login')
  })

  it('keeps the user signed in on failure, shows the error with request id, and allows a retry', async () => {
    logoutMock.mockRejectedValueOnce(
      new ApiError({
        status: 500,
        code: 'internal_error',
        message: '服务器内部错误',
        requestId: 'req_logout_500',
      }),
    )
    const wrapper = mount(AppShell, { props: { active: 'overview' } })

    await wrapper.find('.topbar__logout').trigger('click')
    await flushPromises()

    expect(authState.status).toBe('authenticated')
    expect(authState.user?.displayName).toBe('林知远')
    expect(authState.csrfToken).toBe('csrf-shell-token')
    expect(authState.loggingOut).toBe(false)
    expect(window.location.hash).toBe('#/overview')

    const alert = wrapper.find('.topbar__alert')
    expect(alert.exists()).toBe(true)
    expect(alert.attributes('role')).toBe('alert')
    expect(alert.text()).toContain('退出登录失败')
    expect(alert.text()).toContain('服务器内部错误')
    expect(alert.text()).toContain('req_logout_500')
    expect(wrapper.find('.topbar__logout').attributes('disabled')).toBeUndefined()

    logoutMock.mockResolvedValueOnce(undefined)
    await alert.find('button').trigger('click')
    await flushPromises()

    expect(authState.status).toBe('guest')
    expect(authState.user).toBeNull()
    expect(authState.notice).toBe('已安全退出当前账号。')
    expect(wrapper.find('.topbar__alert').exists()).toBe(false)
    expect(window.location.hash).toBe('#/login')
  })
})

describe('AppShell · mobile drawer', () => {
  it('opens as a modal navigation, moves focus, closes on Escape and returns focus', async () => {
    const wrapper = mount(AppShell, { props: { active: 'overview' }, attachTo: document.body })
    const menuButton = wrapper.find('.topbar__menu')
    expect(menuButton.attributes('aria-controls')).toBe('app-sidebar')
    expect(menuButton.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find('.drawer-overlay').exists()).toBe(false)

    await menuButton.trigger('click')
    await nextTick()
    await nextTick()

    const sidebar = wrapper.find('.sidebar')
    expect(sidebar.classes()).toContain('is-open')
    expect(sidebar.attributes('role')).toBe('dialog')
    expect(sidebar.attributes('aria-modal')).toBe('true')
    expect(menuButton.attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('.drawer-overlay').exists()).toBe(true)
    expect(document.body.classList.contains('has-drawer-open')).toBe(true)
    expect(document.activeElement).toBe(wrapper.find('.sidebar__close').element)

    await wrapper.find('.sidebar__close').trigger('keydown', { key: 'Escape' })
    await nextTick()
    await nextTick()

    expect(wrapper.find('.sidebar').classes()).not.toContain('is-open')
    expect(wrapper.find('.sidebar').attributes('role')).toBeUndefined()
    expect(wrapper.find('.drawer-overlay').exists()).toBe(false)
    expect(menuButton.attributes('aria-expanded')).toBe('false')
    expect(document.body.classList.contains('has-drawer-open')).toBe(false)
    expect(document.activeElement).toBe(menuButton.element)
  })

  it('closes when the overlay is clicked', async () => {
    const wrapper = mount(AppShell, { props: { active: 'overview' }, attachTo: document.body })
    await wrapper.find('.topbar__menu').trigger('click')
    await nextTick()
    expect(wrapper.find('.sidebar').classes()).toContain('is-open')

    await wrapper.find('.drawer-overlay').trigger('click')
    await nextTick()

    expect(wrapper.find('.sidebar').classes()).not.toContain('is-open')
    expect(wrapper.find('.drawer-overlay').exists()).toBe(false)
    expect(document.body.classList.contains('has-drawer-open')).toBe(false)
  })

  it('keeps Tab focus inside the open drawer', async () => {
    const wrapper = mount(AppShell, { props: { active: 'overview' }, attachTo: document.body })
    await wrapper.find('.topbar__menu').trigger('click')
    await nextTick()
    await nextTick()

    const first = wrapper.find('.sidebar .brand')
    const last = wrapper.find('.sidebar a.nav-link[href="#/verify"]')
    expect(document.activeElement).toBe(wrapper.find('.sidebar__close').element)

    const firstElement = first.element as HTMLElement
    const lastElement = last.element as HTMLElement
    lastElement.focus()
    await last.trigger('keydown', { key: 'Tab' })
    expect(document.activeElement).toBe(firstElement)

    firstElement.focus()
    await first.trigger('keydown', { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(lastElement)
  })
})

describe('AppShell · skip link', () => {
  it('moves focus to the main content without changing the hash route', async () => {
    const wrapper = mount(AppShell, { props: { active: 'verify' }, attachTo: document.body })
    expect(window.location.hash).toBe('#/overview')

    await wrapper.find('.skip-link').trigger('click')

    expect(document.activeElement).toBe(wrapper.find('#main-content').element)
    expect(window.location.hash).toBe('#/overview')
  })
})
