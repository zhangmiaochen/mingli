import { ref } from 'vue'
import type { SampleCalculation } from '@mingli/contracts'

import { listSampleCalculations } from '@/api/sampleCalculations'
import { getErrorMessage, isUnauthorizedError } from '@/lib/errors'

export const SAMPLE_HISTORY_PAGE_SIZE = 8

/**
 * History state for the verification page. A generation token makes sure a
 * slow, stale response can never overwrite a newer refresh or load-more.
 */
export function useSampleHistory(pageSize = SAMPLE_HISTORY_PAGE_SIZE) {
  const items = ref<SampleCalculation[]>([])
  const total = ref(0)
  const loading = ref(false)
  const loadingMore = ref(false)
  const error = ref('')
  const moreError = ref('')
  let generation = 0

  async function loadFirst(): Promise<void> {
    const token = ++generation
    loading.value = true
    loadingMore.value = false
    error.value = ''
    moreError.value = ''
    try {
      const page = await listSampleCalculations({ limit: pageSize, offset: 0 })
      if (token !== generation) {
        return
      }
      items.value = page.items
      total.value = page.total
    } catch (caught) {
      if (token !== generation || isUnauthorizedError(caught)) {
        return
      }
      error.value = getErrorMessage(caught, '历史记录加载失败，请稍后重试。')
    } finally {
      if (token === generation) {
        loading.value = false
      }
    }
  }

  async function loadMore(): Promise<void> {
    if (loading.value || loadingMore.value || items.value.length >= total.value) {
      return
    }
    const token = generation
    const offset = items.value.length
    loadingMore.value = true
    moreError.value = ''
    try {
      const page = await listSampleCalculations({ limit: pageSize, offset })
      if (token !== generation) {
        return
      }
      const known = new Set(items.value.map((item) => item.id))
      items.value = [...items.value, ...page.items.filter((item) => !known.has(item.id))]
      total.value = page.total
    } catch (caught) {
      if (token !== generation || isUnauthorizedError(caught)) {
        return
      }
      moreError.value = getErrorMessage(caught, '加载更多记录失败，请稍后重试。')
    } finally {
      if (token === generation) {
        loadingMore.value = false
      }
    }
  }

  /** Insert a freshly created record immediately; the following refresh reconciles with the server. */
  function prepend(item: SampleCalculation): void {
    const existed = items.value.some((existing) => existing.id === item.id)
    items.value = [item, ...items.value.filter((existing) => existing.id !== item.id)]
    if (!existed) {
      total.value = Math.max(total.value + 1, items.value.length)
    }
  }

  return {
    items,
    total,
    loading,
    loadingMore,
    error,
    moreError,
    loadFirst,
    loadMore,
    prepend,
  }
}
