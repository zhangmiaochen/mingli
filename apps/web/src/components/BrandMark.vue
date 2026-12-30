<script setup lang="ts">
const { size = 40 } = defineProps<{ size?: number }>()
</script>

<template>
  <svg
    class="brand-mark"
    :width="size"
    :height="size"
    viewBox="0 0 64 64"
    fill="none"
    aria-hidden="true"
    focusable="false"
  >
    <rect x="2" y="2" width="60" height="60" rx="17" fill="#17293c" stroke="#f3ebda" stroke-opacity="0.22" stroke-width="1.2" />
    <circle cx="32" cy="32" r="21" stroke="#f3ebda" stroke-opacity="0.38" stroke-width="1.1" />
    <circle cx="32" cy="32" r="15.5" stroke="#f3ebda" stroke-opacity="0.24" stroke-width="1" stroke-dasharray="1.4 4" />
    <path d="M32 12 L35.4 28.6 L52 32 L35.4 35.4 L32 52 L28.6 35.4 L12 32 L28.6 28.6 Z" fill="#f3ebda" />
    <circle cx="46.5" cy="18.5" r="4.4" fill="#c1452f" />
    <circle cx="32" cy="32" r="2.2" fill="#c1452f" />
    <circle cx="19.5" cy="21.5" r="0.9" fill="#f3ebda" fill-opacity="0.6" />
    <circle cx="46" cy="45" r="1" fill="#f3ebda" fill-opacity="0.4" />
  </svg>
</template>

<style scoped>
.brand-mark {
  display: block;
  flex: none;
  filter: drop-shadow(0 6px 14px rgba(10, 20, 32, 0.22));
}
</style>
