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
  it('welcomes the signed-in user and shows the R1 stage and current roles', () => {
    const wrapper = mount(OverviewView)

    const heading = wrapper.find('h1')
    expect(heading.text()).toContain('欢迎回来')
    expect(heading.text()).toContain('林知远')
    expect(wrapper.find('.hero__kicker').text()).toContain('当前运行阶段：R1 基础数据与计算底座')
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

  it('describes the R1 scope without claiming business results', () => {
    const wrapper = mount(OverviewView)

    expect(wrapper.find('.scope-card').text()).toContain('R1 基础数据与历法底座在做什么')
    expect(wrapper.find('.scope-card').text()).toContain('只做底座，不伪造业务结果')
    expect(wrapper.find('.scope-card').text()).toContain('人物档案')
    expect(wrapper.find('.scope-card').text()).toContain('历法预览')
    expect(wrapper.find('.scope-card').text()).toContain('不伪造业务结果')
  })

  it('renders the R0–R5 roadmap with R0 complete and only R1 marked as current', () => {
    const wrapper = mount(OverviewView)
    const items = wrapper.findAll('.roadmap__item')

    expect(items).toHaveLength(6)
    expect(items[0]?.classes()).not.toContain('is-current')
    expect(items[0]?.text()).toContain('R0')
    expect(items[0]?.text()).toContain('工程底座')
    expect(items[0]?.text()).toContain('已完成')
    expect(items[1]?.classes()).toContain('is-current')
    expect(items[1]?.text()).toContain('R1')
    expect(items[1]?.text()).toContain('进行中')

    for (const item of items.slice(2)) {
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

  it('offers profile management and engineering verification actions', async () => {
    const wrapper = mount(OverviewView)

    expect(wrapper.findAll('a')).toHaveLength(0)
    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(3)
    expect(wrapper.find('.hero__cta').text()).toContain('管理人物档案')

    await wrapper.find('.hero__cta').trigger('click')
    expect(route.value.name).toBe('profiles')
    expect(window.location.hash).toBe('#/profiles')

    resetRouterForTests('#/overview')
    await wrapper.find('.next-card__btn').trigger('click')
    expect(route.value.name).toBe('profiles')

    resetRouterForTests('#/overview')
    await wrapper.find('.hero__verify-link').trigger('click')
    expect(route.value.name).toBe('verify')
    expect(window.location.hash).toBe('#/verify')
  })
})
