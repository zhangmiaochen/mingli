import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { resetRouterForTests, route } from '@/router'
import { authState, resetAuthStore } from '@/stores/auth'
import { makeRole, makeUser } from '@/test/factories'
import OverviewView from '@/views/OverviewView.vue'

function signIn(): void {
  resetAuthStore()
  authState.status = 'authenticated'
  authState.user = makeUser({
    displayName: '林知远',
    email: 'lin@example.test',
    createdAt: '2026-12-01T02:30:00Z',
    roles: [
      makeRole(),
      makeRole({
        code: 'super_admin',
        name: '超级管理员',
        scope: 'admin',
        description: '管理全部后台功能',
      }),
    ],
  })
  authState.csrfToken = 'csrf-overview'
}

beforeEach(() => {
  signIn()
  resetRouterForTests('#/overview')
})

afterEach(() => {
  resetRouterForTests('')
})

describe('OverviewView', () => {
  it('welcomes the signed-in user and shows the R0 stage and current roles', () => {
    const wrapper = mount(OverviewView)

    const heading = wrapper.find('h1')
    expect(heading.text()).toContain('欢迎回来')
    expect(heading.text()).toContain('林知远')
    expect(wrapper.find('.hero__kicker').text()).toContain('当前运行阶段：R0 工程底座')
    expect(wrapper.find('.profile__name').text()).toBe('林知远')
    expect(wrapper.find('.profile__email').text()).toBe('lin@example.test')
    expect(wrapper.find('.session-status').text()).toContain('已登录')

    const roles = wrapper.findAll('.role-chip').map((chip) => chip.text())
    expect(roles.join(' | ')).toContain('普通用户')
    expect(roles.join(' | ')).toContain('用户域')
    expect(roles.join(' | ')).toContain('超级管理员')
    expect(roles.join(' | ')).toContain('管理域')

    expect(wrapper.find('.session-notes').text()).toContain('HttpOnly Cookie')
    expect(wrapper.find('.session-notes').text()).toContain('/auth/me')
    expect(wrapper.find('.session-notes').text()).toContain('CSRF')
  })

  it('describes the R0 scope without claiming business results', () => {
    const wrapper = mount(OverviewView)

    expect(wrapper.find('.scope-card').text()).toContain('R0 工程底座在做什么')
    expect(wrapper.find('.scope-card').text()).toContain('只做底座，不做业务')
    expect(wrapper.find('.scope-card').text()).toContain('业务边界')
    expect(wrapper.find('.scope-card').text()).toContain('尚未开放')
  })

  it('renders the R0–R5 roadmap with only R0 marked as current', () => {
    const wrapper = mount(OverviewView)
    const items = wrapper.findAll('.roadmap__item')

    expect(items).toHaveLength(6)
    expect(items[0]?.classes()).toContain('is-current')
    expect(items[0]?.text()).toContain('R0')
    expect(items[0]?.text()).toContain('工程底座')
    expect(items[0]?.text()).toContain('当前阶段')

    for (const item of items.slice(1)) {
      expect(item.classes()).not.toContain('is-current')
      expect(item.text()).toContain('后续阶段')
    }
    const roadmapText = wrapper.find('.roadmap').text()
    expect(roadmapText).toContain('R2')
    expect(roadmapText).toContain('紫微斗数')
    expect(roadmapText).toContain('个人运势')
    expect(wrapper.find('.roadmap__note').text()).toContain('排期以评审结论为准')
  })

  it('explains session protection and pure-calculation independence', () => {
    const wrapper = mount(OverviewView)
    const boundary = wrapper.find('.boundary-card')

    expect(boundary.text()).toContain('纯计算独立性')
    expect(boundary.text()).toContain('不依赖账号、界面、后台任务或 AI 模型')
    expect(boundary.text()).toContain('输入快照')
    expect(boundary.text()).toContain('result = value * 3 + 7')
    expect(boundary.text()).toContain('不属于命理 / 占星业务')
  })

  it('offers only the engineering verification call to action', async () => {
    const wrapper = mount(OverviewView)

    // R0 exposes no business module links: only two buttons, both leading to verification.
    expect(wrapper.findAll('a')).toHaveLength(0)
    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(2)
    for (const button of buttons) {
      expect(button.text()).toContain('进入工程验证')
    }

    await wrapper.find('.hero__cta').trigger('click')
    expect(route.value.name).toBe('verify')
    expect(window.location.hash).toBe('#/verify')

    resetRouterForTests('#/overview')
    await wrapper.find('.next-card__btn').trigger('click')
    expect(route.value.name).toBe('verify')
  })
})
