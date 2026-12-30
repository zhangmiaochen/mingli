<script setup lang="ts">
import { CircleAlert, CircleCheck, Info, X } from 'lucide-vue-next'

import { dismissToast, toasts } from '../stores/toast'

const icons = {
  success: CircleCheck,
  error: CircleAlert,
  info: Info,
}
</script>

<template>
  <div class="toast-stack" aria-live="polite" aria-atomic="false">
    <TransitionGroup name="toast">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="toast"
        :class="`toast--${toast.tone}`"
        :role="toast.tone === 'error' ? 'alert' : 'status'"
      >
        <component :is="icons[toast.tone]" :size="18" class="toast__icon" aria-hidden="true" />
        <div class="toast__body">
          <p class="toast__title">{{ toast.title }}</p>
          <p v-if="toast.message" class="toast__message">{{ toast.message }}</p>
        </div>
        <button type="button" class="toast__close" aria-label="关闭通知" @click="dismissToast(toast.id)">
          <X :size="15" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-stack {
  position: fixed;
  top: 76px;
  right: 24px;
  z-index: 300;
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: min(380px, calc(100vw - 32px));
  pointer-events: none;
}

.toast {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 13px 12px 13px 14px;
  background: #ffffff;
  border: 1px solid #dbe3ea;
  border-left: 3px solid #4d86ad;
  border-radius: 5px;
  box-shadow: 0 10px 28px rgba(15, 33, 52, 0.14), 0 2px 6px rgba(15, 33, 52, 0.06);
  pointer-events: auto;
}

.toast--success {
  border-left-color: #2f9d6f;
}

.toast--error {
  border-left-color: #cd5757;
}

.toast--info {
  border-left-color: #4d86ad;
}

.toast__icon {
  flex: 0 0 auto;
  margin-top: 1px;
  color: #4d86ad;
}

.toast--success .toast__icon {
  color: #24805c;
}

.toast--error .toast__icon {
  color: #b84545;
}

.toast__body {
  flex: 1;
  min-width: 0;
}

.toast__title {
  color: #16293b;
  font-size: 13px;
  font-weight: 700;
  line-height: 1.5;
}

.toast__message {
  margin-top: 2px;
  color: #5a6e80;
  font-size: 12.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.toast__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 24px;
  height: 24px;
  padding: 0;
  color: #7d8f9e;
  background: transparent;
  border: 0;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.toast__close:hover {
  color: #1c3247;
  background: #eef2f5;
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

@media (max-width: 640px) {
  .toast-stack {
    top: auto;
    bottom: 16px;
    right: 12px;
    left: 12px;
    width: auto;
  }
}

@media (prefers-reduced-motion: reduce) {
  .toast-enter-active,
  .toast-leave-active {
    transition: none;
  }
}
</style>
