import { describe, expect, it } from 'vitest'
import type { BackgroundTask } from '@mingli/contracts'

import { ApiError } from '../api/client'
import {
  ECHO_MESSAGE_MAX,
  attemptLabel,
  buildEchoInput,
  createIdempotencyKey,
  echoMessageLength,
  stringifyTaskJson,
  taskPayloadPreview,
  taskResultPreview,
  taskStatusMeta,
  taskSubmitErrorHint,
  taskTypeLabel,
  validateEchoMessage,
} from '../lib/tasks'

function makeTask(overrides: Partial<BackgroundTask> = {}): BackgroundTask {
  return {
    id: 'task-0001',
    type: 'system.echo',
    status: 'queued',
    payload: { message: 'hello worker' },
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

function apiError(status: number, code: string): ApiError {
  return new ApiError({ status, code, message: 'server message', requestId: 'req-1' })
}

describe('taskStatusMeta', () => {
  it('maps every backend task status to a Chinese label and badge tone', () => {
    expect(taskStatusMeta('queued')).toMatchObject({ label: '排队中', tone: 'warning' })
    expect(taskStatusMeta('running')).toMatchObject({ label: '运行中', tone: 'running' })
    expect(taskStatusMeta('succeeded')).toMatchObject({ label: '已成功', tone: 'success' })
    expect(taskStatusMeta('failed')).toMatchObject({ label: '已失败', tone: 'danger' })
    expect(taskStatusMeta('canceled')).toMatchObject({ label: '已取消', tone: 'neutral' })
  })

  it('falls back to the raw status for unknown values without crashing', () => {
    expect(taskStatusMeta('paused')).toMatchObject({ label: 'paused', tone: 'neutral' })
    expect(taskStatusMeta('')).toMatchObject({ label: '未知状态', tone: 'neutral' })
  })

  it('offers an explanation for the detail drawer', () => {
    for (const status of ['queued', 'running', 'succeeded', 'failed', 'canceled', 'paused']) {
      expect(taskStatusMeta(status).description.length).toBeGreaterThan(0)
    }
  })
})

describe('echo message validation', () => {
  it('trims before counting, matching the backend', () => {
    expect(echoMessageLength('  hi  ')).toBe(2)
    expect(echoMessageLength('   ')).toBe(0)
    expect(echoMessageLength('hello')).toBe(5)
  })

  it('requires 1–500 characters after trimming', () => {
    expect(validateEchoMessage('')).toBe('请输入要回显的消息内容。')
    expect(validateEchoMessage('   \n\t ')).toBe('请输入要回显的消息内容。')
    expect(validateEchoMessage('  hello  ')).toBeUndefined()
    expect(validateEchoMessage('字'.repeat(ECHO_MESSAGE_MAX))).toBeUndefined()
    expect(validateEchoMessage('字'.repeat(ECHO_MESSAGE_MAX + 1))).toBe(
      '消息长度必须在 1 到 500 个字符之间。',
    )
  })

  it('counts Unicode code points, so 500 emoji are allowed', () => {
    const emoji = '😀'
    // JS .length would report 1000 for 500 emoji; the backend counts runes.
    expect(emoji.repeat(ECHO_MESSAGE_MAX).length).toBe(1000)
    expect(echoMessageLength(emoji.repeat(ECHO_MESSAGE_MAX))).toBe(ECHO_MESSAGE_MAX)
    expect(validateEchoMessage(emoji.repeat(ECHO_MESSAGE_MAX))).toBeUndefined()
    expect(validateEchoMessage(emoji.repeat(ECHO_MESSAGE_MAX + 1))).toBeDefined()
  })

  it('builds the system.echo payload with a trimmed message', () => {
    expect(buildEchoInput('  R0 echo 连通性验证  ')).toEqual({
      type: 'system.echo',
      payload: { message: 'R0 echo 连通性验证' },
    })
  })
})

describe('task presentation helpers', () => {
  it('labels the echo task type and falls back to the raw type', () => {
    expect(taskTypeLabel('system.echo')).toBe('系统回显')
    expect(taskTypeLabel('report.export')).toBe('report.export')
    expect(taskTypeLabel('')).toBe('未知任务')
  })

  it('formats attempts as attempts / maxAttempts', () => {
    expect(attemptLabel(makeTask({ attempts: 2, maxAttempts: 3 }))).toBe('2 / 3')
    expect(attemptLabel(makeTask({ attempts: 0, maxAttempts: 3 }))).toBe('0 / 3')
  })

  it('previews payload and result from echo tasks', () => {
    const queued = makeTask()
    expect(taskPayloadPreview(queued)).toBe('hello worker')
    expect(taskResultPreview(queued)).toBe('—')

    const succeeded = makeTask({
      status: 'succeeded',
      result: { message: 'hello worker', verified: true },
      attempts: 1,
    })
    expect(taskResultPreview(succeeded)).toBe('hello worker')
  })

  it('falls back to JSON when payload has no message', () => {
    expect(taskPayloadPreview(makeTask({ payload: { foo: 'bar' } }))).toBe('{"foo":"bar"}')
  })

  it('pretty-prints JSON for the detail drawer', () => {
    expect(stringifyTaskJson({ message: 'hi', verified: true })).toBe(
      '{\n  "message": "hi",\n  "verified": true\n}',
    )
    expect(stringifyTaskJson(null)).toBe('null')
  })
})

describe('idempotency key', () => {
  it('creates unique, bounded keys suitable for the Idempotency-Key header', () => {
    const first = createIdempotencyKey()
    const second = createIdempotencyKey()
    expect(first.startsWith('admin-echo-')).toBe(true)
    expect(first).not.toBe(second)
    expect(first.length).toBeGreaterThan(12)
    expect(first.length).toBeLessThanOrEqual(120)
  })
})

describe('taskSubmitErrorHint', () => {
  it('explains permission failures', () => {
    expect(taskSubmitErrorHint(apiError(403, 'forbidden'))).toContain('admin.system.manage')
  })

  it('explains validation and CSRF failures', () => {
    expect(taskSubmitErrorHint(apiError(422, 'validation_failed'))).toContain('1–500')
    expect(taskSubmitErrorHint(apiError(403, 'csrf_invalid'))).toContain('安全校验失败')
  })

  it('tells the operator to keep the message so the idempotency key is reused', () => {
    expect(taskSubmitErrorHint(apiError(0, 'network_error'))).toContain('幂等键')
    expect(taskSubmitErrorHint(apiError(503, 'internal_error'))).toContain('服务暂时不可用')
  })

  it('returns no extra hint for generic client errors', () => {
    expect(taskSubmitErrorHint(apiError(400, 'invalid_request'))).toBe('')
  })
})
