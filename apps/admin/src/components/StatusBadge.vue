<script setup lang="ts">
import type { Tone } from '../lib/ui'

withDefaults(
  defineProps<{
    tone?: Tone
    dot?: boolean
  }>(),
  { tone: 'neutral', dot: true },
)
</script>

<template>
  <span class="badge" :class="`badge--${tone}`">
    <span v-if="dot" class="badge__dot" aria-hidden="true"></span>
    <slot />
  </span>
</template>

<style scoped>
.badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 2px 8px;
  border: 1px solid transparent;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  line-height: 18px;
  letter-spacing: 0.01em;
  white-space: nowrap;
  vertical-align: middle;
}

.badge__dot {
  width: 6px;
  height: 6px;
  flex: 0 0 auto;
  border-radius: 50%;
  background: currentColor;
}

.badge--neutral {
  color: #4a5d6f;
  background: #eef2f5;
  border-color: #dfe6ec;
}

.badge--neutral .badge__dot {
  background: #8597a7;
}

.badge--info {
  color: #2b5c7d;
  background: #eaf2f8;
  border-color: #cfe1ee;
}

.badge--info .badge__dot {
  background: #4d86ad;
}

.badge--success {
  color: #1c684a;
  background: #e8f5ef;
  border-color: #c4e4d3;
}

.badge--success .badge__dot {
  background: #2f9d6f;
}

.badge--warning {
  color: #815610;
  background: #fbf3e3;
  border-color: #efdcb8;
}

.badge--warning .badge__dot {
  background: #cf9427;
}

.badge--danger {
  color: #983434;
  background: #fbeceb;
  border-color: #f0cfcc;
}

.badge--danger .badge__dot {
  background: #cd5757;
}

.badge--running {
  color: #14685f;
  background: #e2f4f1;
  border-color: #bfe5df;
}

.badge--running .badge__dot {
  background: #2a9d8f;
  box-shadow: 0 0 0 0 rgba(42, 157, 143, 0.45);
  animation: badge-pulse 1.8s ease-out infinite;
}

@keyframes badge-pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(42, 157, 143, 0.45);
  }
  70% {
    box-shadow: 0 0 0 5px rgba(42, 157, 143, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(42, 157, 143, 0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .badge--running .badge__dot {
    animation: none;
  }
}
</style>
