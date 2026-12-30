import type { BackgroundTask, TaskEnqueueInput } from '@mingli/contracts'

import type { ApiError } from '../api/client'
import type { Tone } from './ui'

export const ECHO_TASK_TYPE = 'system.echo' as const
export const ECHO_MESSAGE_MAX = 500
export const TASK_REFRESH_INTERVAL_MS = 4000

export interface TaskStatusMeta {
  label: string
  tone: Tone
  description: string
}

const TASK_STATUS_META: Record<string, TaskStatusMeta> = {
  queued: { label: '排队中', tone: 'warning', description: '任务已入队，等待工作进程领取。' },
  running: { label: '运行中', tone: 'running', description: '工作进程正在执行该任务。' },
  succeeded: { label: '已成功', tone: 'success', description: '任务执行完成并已回写结果。' },
  failed: { label: '已失败', tone: 'danger', description: '任务执行失败，已达到重试上限或无法继续重试。' },
  canceled: { label: '已取消', tone: 'neutral', description: '任务已被取消，不再执行。' },
}

export function taskStatusMeta(status: string): TaskStatusMeta {
  const meta = TASK_STATUS_META[status]
  if (meta !== undefined) return meta
  return {
    label: status === '' ? '未知状态' : status,
    tone: 'neutral',
    description: '未识别的任务状态，请以服务端记录为准。',
  }
}

export function taskTypeLabel(type: string): string {
  return type === ECHO_TASK_TYPE ? '系统回显' : type === '' ? '未知任务' : type
}

/** Message after the same trimming the backend applies before validating. */
export function normalizeEchoMessage(raw: string): string {
  return raw.trim()
}

export function echoMessageLength(raw: string): number {
  return Array.from(normalizeEchoMessage(raw)).length
}

export function validateEchoMessage(raw: string): string | undefined {
  const message = normalizeEchoMessage(raw)
  if (message === '') return '请输入要回显的消息内容。'
  if (Array.from(message).length > ECHO_MESSAGE_MAX) {
    return `消息长度必须在 1 到 ${ECHO_MESSAGE_MAX} 个字符之间。`
  }
  return undefined
}

export function buildEchoInput(raw: string): TaskEnqueueInput {
  return { type: ECHO_TASK_TYPE, payload: { message: normalizeEchoMessage(raw) } }
}

/**
 * Idempotency key per message composition. It is regenerated when the message is
 * edited and reused on retry so an ambiguous network failure cannot double-enqueue.
 */
export function createIdempotencyKey(): string {
  const cryptoApi = globalThis.crypto
  if (cryptoApi !== undefined && typeof cryptoApi.randomUUID === 'function') {
    return `admin-echo-${cryptoApi.randomUUID()}`
  }
  return `admin-echo-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}

export function taskPayloadPreview(task: BackgroundTask): string {
  const message = task.payload.message
  if (typeof message === 'string') return message
  try {
    return JSON.stringify(task.payload)
  } catch {
    return '—'
  }
}

export function taskResultPreview(task: BackgroundTask): string {
  if (task.result === null || task.result === undefined) return '—'
  const message = task.result.message
  if (typeof message === 'string') return message
  try {
    return JSON.stringify(task.result)
  } catch {
    return '—'
  }
}

export function stringifyTaskJson(value: unknown): string {
  if (value === null || value === undefined) return 'null'
  try {
    return JSON.stringify(value, null, 2) ?? 'null'
  } catch {
    return String(value)
  }
}

export function attemptLabel(task: Pick<BackgroundTask, 'attempts' | 'maxAttempts'>): string {
  return `${task.attempts} / ${task.maxAttempts}`
}

export function taskSubmitErrorHint(error: ApiError): string {
  switch (error.code) {
    case 'forbidden':
      return '当前账号缺少 admin.system.manage 权限，无法提交验证任务。'
    case 'validation_failed':
      return '消息长度需为 1–500 字（首尾空白会被去除），请调整后重试。'
    case 'csrf_invalid':
      return '安全校验失败，请刷新页面后重试。'
    case 'network_error':
      return '无法确认任务是否已入队。请保持消息不变后重试，系统会复用同一个幂等键。'
    default:
      return error.status >= 500 ? '服务暂时不可用，任务可能尚未入队，请稍后重试。' : ''
  }
}
