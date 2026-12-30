import { reactive } from 'vue'

export type ToastTone = 'success' | 'error' | 'info'

export interface Toast {
  id: number
  tone: ToastTone
  title: string
  message?: string
}

export interface ToastInput {
  tone: ToastTone
  title: string
  message?: string
}

const MAX_VISIBLE_TOASTS = 4
const DEFAULT_DURATION_MS = 4800

export const toasts = reactive<Toast[]>([])

let nextId = 1
const timers = new Map<number, ReturnType<typeof setTimeout>>()

export function dismissToast(id: number): void {
  const index = toasts.findIndex((toast) => toast.id === id)
  if (index >= 0) toasts.splice(index, 1)
  const timer = timers.get(id)
  if (timer !== undefined) {
    clearTimeout(timer)
    timers.delete(id)
  }
}

export function pushToast(input: ToastInput, duration = DEFAULT_DURATION_MS): number {
  const id = nextId
  nextId += 1
  toasts.push({ id, ...input })
  timers.set(
    id,
    setTimeout(() => dismissToast(id), duration),
  )
  while (toasts.length > MAX_VISIBLE_TOASTS) {
    const oldest = toasts[0]
    if (oldest === undefined) break
    dismissToast(oldest.id)
  }
  return id
}

/** Drops every visible toast and its timer; used when the admin session changes. */
export function clearToasts(): void {
  for (const timer of timers.values()) clearTimeout(timer)
  timers.clear()
  toasts.splice(0, toasts.length)
}
