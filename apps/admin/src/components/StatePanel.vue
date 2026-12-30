<script setup lang="ts">
import type { Component } from 'vue'
import { computed } from 'vue'
import { CircleCheck, Inbox, Info, ShieldAlert, TriangleAlert } from 'lucide-vue-next'

import type { Tone } from '../lib/ui'

const props = withDefaults(
  defineProps<{
    tone?: Tone
    title: string
    description?: string
    icon?: Component
    compact?: boolean
  }>(),
  { tone: 'neutral', compact: false },
)

const fallbackIcon = computed<Component>(() => {
  switch (props.tone) {
    case 'danger':
      return ShieldAlert
    case 'warning':
      return TriangleAlert
    case 'success':
      return CircleCheck
    case 'info':
    case 'running':
      return Info
    default:
      return Inbox
  }
})

const resolvedIcon = computed<Component>(() => props.icon ?? fallbackIcon.value)
const role = computed(() => (props.tone === 'danger' ? 'alert' : 'status'))
</script>

<template>
  <div
    class="state-panel"
    :class="[`state-panel--${tone}`, { 'state-panel--compact': compact }]"
    :role="role"
  >
    <span class="state-panel__icon" aria-hidden="true">
      <component :is="resolvedIcon" :size="22" :stroke-width="1.8" />
    </span>
    <p class="state-panel__title">{{ title }}</p>
    <p v-if="description" class="state-panel__desc">{{ description }}</p>
    <div v-if="$slots.default" class="state-panel__actions">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.state-panel {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 48px 24px;
  text-align: center;
  background: #ffffff;
  border: 1px solid #dde4ea;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(15, 33, 52, 0.04);
}

.state-panel--compact {
  padding: 30px 20px;
  border-style: dashed;
  box-shadow: none;
  background: #fbfcfd;
}

.state-panel__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  margin-bottom: 4px;
  border-radius: 6px;
  color: #4a5d6f;
  background: #eef2f5;
  border: 1px solid #dfe6ec;
}

.state-panel--compact .state-panel__icon {
  width: 38px;
  height: 38px;
}

.state-panel--danger .state-panel__icon {
  color: #a13a3a;
  background: #fbeceb;
  border-color: #f0cfcc;
}

.state-panel--warning .state-panel__icon {
  color: #8a5d14;
  background: #fbf3e3;
  border-color: #efdcb8;
}

.state-panel--success .state-panel__icon {
  color: #1c684a;
  background: #e8f5ef;
  border-color: #c4e4d3;
}

.state-panel--info .state-panel__icon {
  color: #2b5c7d;
  background: #eaf2f8;
  border-color: #cfe1ee;
}

.state-panel__title {
  color: #16293b;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
}

.state-panel__desc {
  max-width: 520px;
  color: #64788a;
  font-size: 13px;
  line-height: 1.7;
}

.state-panel__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-top: 10px;
}
</style>
