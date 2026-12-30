<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'

import { formatNumber } from '../lib/format'

const props = withDefaults(
  defineProps<{
    total: number
    limit: number
    offset: number
    disabled?: boolean
  }>(),
  { disabled: false },
)

const emit = defineEmits<{
  change: [offset: number]
}>()

const from = computed(() => (props.total <= 0 ? 0 : Math.min(props.offset + 1, props.total)))
const to = computed(() => Math.min(props.offset + props.limit, props.total))
const page = computed(() => Math.floor(props.offset / props.limit) + 1)
const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.limit)))
const hasPrev = computed(() => props.offset > 0)
const hasNext = computed(() => props.offset + props.limit < props.total)

function goPrev(): void {
  if (hasPrev.value) emit('change', Math.max(0, props.offset - props.limit))
}

function goNext(): void {
  if (hasNext.value) emit('change', props.offset + props.limit)
}
</script>

<template>
  <div class="pagination">
    <p class="pagination__summary">
      共 <strong>{{ formatNumber(total) }}</strong> 条<template v-if="total > 0">，当前第 {{ from }}–{{ to }} 条</template>
    </p>
    <div class="pagination__controls">
      <button
        type="button"
        class="btn btn--secondary btn--sm"
        :disabled="disabled || !hasPrev"
        @click="goPrev"
      >
        <ChevronLeft :size="15" aria-hidden="true" />
        上一页
      </button>
      <span class="pagination__page">第 {{ page }} / {{ pageCount }} 页</span>
      <button
        type="button"
        class="btn btn--secondary btn--sm"
        :disabled="disabled || !hasNext"
        @click="goNext"
      >
        下一页
        <ChevronRight :size="15" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 16px;
  padding: 12px 20px;
  border-top: 1px solid #edf1f4;
  background: #fbfcfd;
}

.pagination__summary {
  color: #64788a;
  font-size: 12.5px;
}

.pagination__summary strong {
  color: #20364b;
  font-weight: 700;
}

.pagination__controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pagination__page {
  min-width: 86px;
  color: #4e6274;
  font-size: 12.5px;
  text-align: center;
}

@media (max-width: 560px) {
  .pagination {
    padding: 12px 14px;
  }
}
</style>
