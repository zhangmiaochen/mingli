import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/bazi', () => ({ fetchBaziChart: vi.fn() }))

import { fetchBaziChart } from '@/api/bazi'
import { makeBaziFixture } from '@/test/baziFixture'
import BaziView from '@/views/BaziView.vue'

const fetchMock = vi.mocked(fetchBaziChart)

beforeEach(() => {
  vi.clearAllMocks()
  fetchMock.mockReset()
})

describe('BaziView', () => {
  it('loads the sample chart on mount and shows pillars, hidden stems, relations and rule notices', async () => {
    fetchMock.mockResolvedValueOnce(makeBaziFixture())
    const wrapper = mount(BaziView)
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledWith({
      date: '1990-05-15',
      time: '14:30',
      timezone: 'Asia/Shanghai',
      longitude: 121.47,
      ziHourMode: 'A',
      timeBasis: 'civil',
    })
    expect(wrapper.find('.bazi-hero__title').text()).toContain('先看四柱与十神')
    expect((wrapper.find('#bazi-date').element as HTMLInputElement).value).toBe('1990-05-15')
    expect((wrapper.find('#bazi-timezone').element as HTMLInputElement).value).toBe('Asia/Shanghai')
    expect((wrapper.find('#bazi-longitude').element as HTMLInputElement).value).toBe('121.47')
    expect(wrapper.find('.bazi-pill--sample').text()).toContain('示例资料')

    expect(wrapper.findAll('.bazi-pillar')).toHaveLength(4)
    const pillars = wrapper.find('.bazi-pillars').text()
    for (const text of ['年柱', '月柱', '日柱', '时柱', '庚', '午', '辛', '巳', '辰', '癸', '未']) {
      expect(pillars).toContain(text)
    }
    expect(wrapper.find('.bazi-chart__summary').text()).toContain('庚金（阳）')
    expect(wrapper.find('.bazi-chart__summary').text()).toContain('月令 巳火')
    expect(wrapper.findAll('.bazi-hidden')).toHaveLength(11)
    expect(wrapper.findAll('.bazi-hidden__tag')).toHaveLength(2)

    expect(wrapper.findAll('.bazi-relation-group')).toHaveLength(2)
    expect(wrapper.find('.bazi-panel--relations').text()).toContain('地支六合')
    expect(wrapper.find('.bazi-panel--relations').text()).toContain('地支三会')
    expect(wrapper.find('.bazi-panel--relations').text()).toContain('年午与时未形成地支六合')
    expect(wrapper.findAll('.bazi-element-row')).toHaveLength(5)

    expect(wrapper.find('.bazi-profile__notice').text()).toContain('未经领域审核')
    expect(wrapper.find('.bazi-profile__notice').text()).toContain('不判断旺衰')
    const profileText = wrapper.find('.bazi-profile').text()
    expect(profileText).toContain('1990-05-15 14:30:00 (UTC+09:00)')
    expect(profileText).toContain('立春')
    expect(profileText).toContain('bazi-preview-v1')
    expect(wrapper.find('.bazi-notices').text()).toContain('仅提供四柱')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('点击任一柱')
  })

  it('shows term details and current-chart relations when a stem, branch or hidden stem is selected', async () => {
    fetchMock.mockResolvedValueOnce(makeBaziFixture())
    const wrapper = mount(BaziView)
    await flushPromises()

    const yearPillar = wrapper.findAll('.bazi-pillar')[0]!
    await yearPillar.findAll('.bazi-glyph')[1]!.trigger('click')
    const term = wrapper.find('.bazi-panel--term')
    expect(term.text()).toContain('年柱 · 地支')
    expect(term.text()).toContain('本支藏干')
    expect(term.text()).toContain('年午与时未形成地支六合')
    expect(term.text()).toContain('月巳、年午、时未形成地支三会火局')
    expect(term.text()).toContain('空亡')
    expect(yearPillar.findAll('.bazi-glyph')[1]!.attributes('aria-pressed')).toBe('true')

    const dayPillar = wrapper.findAll('.bazi-pillar')[2]!
    await dayPillar.findAll('.bazi-glyph')[0]!.trigger('click')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('日柱 · 天干')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('日主即命主所属天干')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('纳音白蜡金')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('未检出该柱参与')

    await dayPillar.findAll('.bazi-hidden')[0]!.trigger('click')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('日柱 · 藏干')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('偏印')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('生日主、同阴阳')
    expect(wrapper.find('.bazi-panel--term').text()).toContain('未透出天干')
  })

  it('recalculates when rule selectors change and restores the sample', async () => {
    fetchMock.mockResolvedValue(makeBaziFixture())
    const wrapper = mount(BaziView)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await wrapper.find('#bazi-zi-mode').setValue('B')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expect(fetchMock).toHaveBeenLastCalledWith(expect.objectContaining({ ziHourMode: 'B' }))

    await wrapper.find('#bazi-time-basis').setValue('true_solar')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(fetchMock).toHaveBeenLastCalledWith(expect.objectContaining({ timeBasis: 'true_solar', longitude: 121.47 }))

    await wrapper.find('#bazi-date').setValue('2024-02-04')
    expect(wrapper.find('.bazi-pill--sample').exists()).toBe(false)
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(4)
    expect(fetchMock).toHaveBeenLastCalledWith(expect.objectContaining({ date: '2024-02-04', ziHourMode: 'B', timeBasis: 'true_solar' }))

    await wrapper.find('.bazi-form__actions .btn--secondary').trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(5)
    expect(fetchMock).toHaveBeenLastCalledWith(expect.objectContaining({ date: '1990-05-15', ziHourMode: 'A', timeBasis: 'civil' }))
    expect(wrapper.find('.bazi-pill--sample').exists()).toBe(true)
  })

  it('validates the form without calling the API when the date is missing or solar time lacks longitude', async () => {
    fetchMock.mockResolvedValue(makeBaziFixture())
    const wrapper = mount(BaziView)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await wrapper.find('#bazi-date').setValue('')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('.bazi-state--error').text()).toContain('请填写 1900-01-01')
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await wrapper.find('#bazi-date').setValue('1990-05-15')
    await wrapper.find('#bazi-longitude').setValue('')
    await wrapper.find('#bazi-time-basis').setValue('true_solar')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('.bazi-state--error').text()).toContain('必须填写出生地经度')
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('shows a readable error and retries loading', async () => {
    fetchMock.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mount(BaziView)
    await flushPromises()

    const error = wrapper.find('.bazi-state--error')
    expect(error.exists()).toBe(true)
    expect(error.text()).toContain('八字排盘失败')
    expect(wrapper.find('.bazi-pillars').exists()).toBe(false)

    fetchMock.mockResolvedValueOnce(makeBaziFixture())
    await error.find('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.bazi-state--error').exists()).toBe(false)
    expect(wrapper.findAll('.bazi-pillar')).toHaveLength(4)
    expect(wrapper.find('.bazi-pill--sample').exists()).toBe(true)
  })
})
