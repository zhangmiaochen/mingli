import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { SampleCalculation } from '@mingli/contracts'

vi.mock('@/api/sampleCalculations', () => ({
  listSampleCalculations: vi.fn(),
  createSampleCalculation: vi.fn(),
}))

import { createSampleCalculation, listSampleCalculations } from '@/api/sampleCalculations'
import { ApiError } from '@/api/http'
import { authState, resetAuthStore } from '@/stores/auth'
import { makeSample, makeUser } from '@/test/factories'
import VerifyView from '@/views/VerifyView.vue'

const listMock = vi.mocked(listSampleCalculations)
const createMock = vi.mocked(createSampleCalculation)

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

async function mountLoaded() {
  const wrapper = mount(VerifyView)
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.clearAllMocks()
  resetAuthStore()
  authState.status = 'authenticated'
  authState.user = makeUser()
  authState.csrfToken = 'csrf-test-token'
  listMock.mockReset()
  listMock.mockResolvedValue({ items: [], total: 0 })
  createMock.mockReset()
})

describe('VerifyView · technical sample framing', () => {
  it('prominently labels the sample as non-business and shows the empty history state', async () => {
    const wrapper = await mountLoaded()

    expect(wrapper.find('h1').text()).toBe('技术验证样例')
    const notice = wrapper.find('.tech-notice')
    expect(notice.exists()).toBe(true)
    expect(notice.text()).toContain('技术验证样例')
    expect(notice.text()).toContain('result = value * 3 + 7')
    expect(notice.text()).toContain('不属于命理 / 占星业务')

    const empty = wrapper.find('.history-state--empty')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('还没有验证记录')
    expect(wrapper.find('.history-count').text()).toContain('0 条')
    expect(listMock).toHaveBeenCalledWith({ limit: 8, offset: 0 })
  })

  it('fills the example values from the shortcut button', async () => {
    const wrapper = await mountLoaded()
    await wrapper.find('.verify-example').trigger('click')
    await flushPromises()

    const value = wrapper.find('#sample-value').element as HTMLInputElement
    const note = wrapper.find('#sample-note').element as HTMLTextAreaElement
    expect(value.value).toBe('42')
    expect(note.value).toBe('R0 工程验证样例')
    expect(wrapper.find('.char-count').text()).toBe('9 / 200')
  })
})

describe('VerifyView · history', () => {
  it('renders records with result, versions and digest, and supports refresh', async () => {
    const first = makeSample()
    const second = makeSample({
      id: 'sample_2',
      input: { value: 7, note: '' },
      output: { ...makeSample().output, result: 28, inputDigest: 'f'.repeat(64) },
    })
    const refreshed = makeSample({
      id: 'sample_3',
      input: { value: 5, note: '刷新后' },
      output: { ...makeSample().output, result: 22 },
    })
    listMock.mockResolvedValueOnce({ items: [first, second], total: 2 })
    listMock.mockResolvedValueOnce({ items: [refreshed], total: 1 })

    const wrapper = await mountLoaded()
    let rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0]?.text()).toContain('R0 工程验证样例')
    expect(rows[0]?.text()).toContain('133')
    expect(rows[0]?.text()).toContain('0.1.0')
    expect(rows[0]?.text()).toContain('1.0.0')
    expect(rows[0]?.text()).toContain(first.output.inputDigest.slice(0, 16))
    expect(rows[1]?.text()).toContain('28')
    expect(rows[1]?.text()).toContain('—')
    expect(wrapper.find('.history-foot__count').text()).toContain('已显示')
    expect(wrapper.find('.history-foot__count').text()).toContain('2')
    expect(wrapper.find('.history-more').exists()).toBe(false)

    await wrapper.find('.history-refresh').trigger('click')
    await flushPromises()

    expect(listMock).toHaveBeenCalledTimes(2)
    rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(1)
    expect(rows[0]?.text()).toContain('刷新后')
    expect(rows[0]?.text()).toContain('22')
    expect(wrapper.find('.history-count').text()).toContain('1 条')
  })

  it('loads more records with the next offset and hides the button at the end', async () => {
    const first = makeSample()
    const second = makeSample({ id: 'sample_2', input: { value: 1, note: '第二条' } })
    listMock.mockResolvedValueOnce({ items: [first], total: 2 })
    listMock.mockResolvedValueOnce({ items: [second], total: 2 })

    const wrapper = await mountLoaded()
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    const more = wrapper.find('.history-more')
    expect(more.exists()).toBe(true)

    await more.trigger('click')
    await flushPromises()

    expect(listMock).toHaveBeenLastCalledWith({ limit: 8, offset: 1 })
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.find('.history-more').exists()).toBe(false)
    expect(wrapper.find('.history-foot__count').text()).toContain('2')
  })

  it('shows an error state with retry when the initial load fails', async () => {
    listMock.mockReset()
    listMock.mockRejectedValueOnce(
      new ApiError({ status: 500, code: 'internal_error', message: '服务器内部错误', requestId: 'req_list_500' }),
    )
    listMock.mockResolvedValueOnce({ items: [makeSample()], total: 1 })

    const wrapper = await mountLoaded()

    expect(wrapper.find('.history-state--empty').exists()).toBe(false)
    const errorState = wrapper.find('.history-state--error')
    expect(errorState.exists()).toBe(true)
    expect(errorState.text()).toContain('历史记录加载失败')
    expect(errorState.text()).toContain('服务器内部错误')

    await errorState.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.find('.history-state--error').exists()).toBe(false)
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
  })

  it('keeps the last good records and offers a retry when refresh fails', async () => {
    listMock.mockResolvedValueOnce({ items: [makeSample()], total: 1 })
    listMock.mockRejectedValueOnce(
      new ApiError({ status: 0, code: 'network_error', message: '无法连接服务，请检查网络后重试' }),
    )
    listMock.mockResolvedValueOnce({ items: [makeSample({ input: { value: 1, note: '重试成功' } })], total: 1 })

    const wrapper = await mountLoaded()
    await wrapper.find('.history-refresh').trigger('click')
    await flushPromises()

    const alert = wrapper.find('.history-alert')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('刷新失败')
    expect(alert.text()).toContain('无法连接服务')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)

    await alert.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.find('.history-alert').exists()).toBe(false)
    expect(wrapper.find('tbody').text()).toContain('重试成功')
  })
})

describe('VerifyView · form validation', () => {
  it('validates empty, non-integer, out-of-range and over-long values before calling the API', async () => {
    const wrapper = await mountLoaded()

    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('#sample-value-error').text()).toContain('请输入 value')
    expect(createMock).not.toHaveBeenCalled()

    await wrapper.find('#sample-value').setValue('1.5')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('#sample-value-error').text()).toContain('整数')

    await wrapper.find('#sample-value').setValue('1000001')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('#sample-value-error').text()).toContain('−1,000,000 至 1,000,000')

    await wrapper.find('#sample-value').setValue('42')
    await wrapper.find('#sample-note').setValue('字'.repeat(201))
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('#sample-note-error').text()).toContain('不能超过 200 个字符')
    expect(wrapper.find('.char-count').classes()).toContain('is-over')
    expect(createMock).not.toHaveBeenCalled()
    expect(wrapper.find('#sample-value').attributes('aria-invalid')).toBeUndefined()
  })
})

describe('VerifyView · submit', () => {
  it('submits value and trimmed note with the CSRF token, renders the result and refreshes history', async () => {
    const created = makeSample({
      id: 'sample_new',
      input: { value: -3, note: '验证链路' },
      output: { ...makeSample().output, result: -2 },
    })
    const gate = deferred<SampleCalculation>()
    listMock.mockResolvedValueOnce({ items: [], total: 0 })
    listMock.mockResolvedValueOnce({ items: [created], total: 1 })
    createMock.mockReturnValueOnce(gate.promise)

    const wrapper = await mountLoaded()
    await wrapper.find('#sample-value').setValue('-3')
    await wrapper.find('#sample-note').setValue('  验证链路  ')
    await wrapper.find('form').trigger('submit')
    await wrapper.vm.$nextTick()

    const submit = wrapper.find('.verify-submit')
    expect(submit.attributes('disabled')).toBeDefined()
    expect(submit.text()).toContain('正在提交')
    expect(wrapper.find('#sample-value').attributes('disabled')).toBeDefined()
    expect(createMock).toHaveBeenCalledWith({ value: -3, note: '验证链路' }, 'csrf-test-token')
    expect(wrapper.find('.result-empty').exists()).toBe(true)

    gate.resolve(created)
    await flushPromises()

    const resultCard = wrapper.find('.result-card')
    expect(resultCard.find('.result-value').text()).toBe('-2')
    expect(resultCard.text()).toContain('算法版本')
    expect(resultCard.text()).toContain('规则版本')
    expect(resultCard.text()).toContain('输入摘要')
    expect(resultCard.text()).toContain('0.1.0')
    expect(resultCard.text()).toContain('1.0.0')
    expect(resultCard.text()).toContain(created.output.inputDigest)
    expect(resultCard.text()).toContain('result = value * 3 + 7')
    expect(resultCard.text()).toContain('已保存至历史记录')
    expect(wrapper.find('.result-status').text()).toContain('已保存')
    expect(submit.attributes('disabled')).toBeUndefined()
    expect(submit.text()).toContain('提交验证')

    expect(listMock).toHaveBeenCalledTimes(2)
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(1)
    expect(rows[0]?.classes()).toContain('is-current')
    expect(rows[0]?.text()).toContain('本次')
    expect(rows[0]?.text()).toContain('-2')
  })

  it('shows a readable API error with request id and keeps the inputs and previous state', async () => {
    createMock.mockRejectedValueOnce(
      new ApiError({
        status: 422,
        code: 'validation_failed',
        message: '输入数值超出允许范围',
        requestId: 'req_create_422',
      }),
    )

    const wrapper = await mountLoaded()
    await wrapper.find('#sample-value').setValue('42')
    await wrapper.find('#sample-note').setValue('保留输入')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    const alert = wrapper.find('.form-alert')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('输入数值超出允许范围')
    expect(alert.text()).toContain('req_create_422')
    expect(wrapper.find('.result-empty').exists()).toBe(true)
    expect(wrapper.find('.result-status').text()).toContain('等待提交')
    expect((wrapper.find('#sample-value').element as HTMLInputElement).value).toBe('42')
    expect((wrapper.find('#sample-note').element as HTMLTextAreaElement).value).toBe('保留输入')
    expect(wrapper.find('.verify-submit').attributes('disabled')).toBeUndefined()
  })

  it('refuses to submit when the CSRF token is missing from memory', async () => {
    authState.csrfToken = ''
    const wrapper = await mountLoaded()
    await wrapper.find('#sample-value').setValue('42')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(createMock).not.toHaveBeenCalled()
    expect(wrapper.find('.form-alert').text()).toContain('安全校验信息缺失')
  })

  it('copies the full input digest to the clipboard', async () => {
    const created = makeSample({ id: 'sample_copy' })
    createMock.mockResolvedValueOnce(created)
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } })

    try {
      const wrapper = await mountLoaded()
      await wrapper.find('#sample-value').setValue('42')
      await wrapper.find('form').trigger('submit')
      await flushPromises()

      await wrapper.find('.copy-btn').trigger('click')
      await flushPromises()

      expect(writeText).toHaveBeenCalledWith(created.output.inputDigest)
      expect(wrapper.find('.copy-btn').text()).toContain('已复制')
    } finally {
      Reflect.deleteProperty(navigator, 'clipboard')
    }
  })
})
