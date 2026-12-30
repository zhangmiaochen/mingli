<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { X } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    description?: string
    eyebrow?: string
    size?: 'md' | 'lg'
  }>(),
  { size: 'md' },
)

const emit = defineEmits<{
  close: []
}>()

const titleId = useId()
const panelRef = ref<HTMLElement | null>(null)
let previouslyFocused: HTMLElement | null = null
let lockedScroll = false

const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'textarea:not([disabled])',
  'input:not([disabled])',
  'select:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

function focusableElements(): HTMLElement[] {
  const panel = panelRef.value
  if (panel === null) return []
  return Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
    (element) => !element.hasAttribute('hidden') && element.getAttribute('aria-hidden') !== 'true',
  )
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    event.preventDefault()
    emit('close')
    return
  }
  if (event.key !== 'Tab') return
  const focusable = focusableElements()
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (first === undefined || last === undefined) {
    event.preventDefault()
    panelRef.value?.focus()
    return
  }
  const active = document.activeElement
  if (event.shiftKey && (active === first || active === panelRef.value)) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && active === last) {
    event.preventDefault()
    first.focus()
  }
}

function restorePage(): void {
  if (lockedScroll) {
    document.body.style.overflow = ''
    lockedScroll = false
  }
  if (previouslyFocused !== null) {
    const target = previouslyFocused
    previouslyFocused = null
    if (target.isConnected) target.focus()
  }
}

watch(
  () => props.open,
  async (open) => {
    if (open) {
      previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null
      if (!lockedScroll) {
        document.body.style.overflow = 'hidden'
        lockedScroll = true
      }
      await nextTick()
      panelRef.value?.focus()
    } else {
      restorePage()
    }
  },
)

onBeforeUnmount(restorePage)
</script>

<template>
  <Teleport to="body">
    <Transition name="slideover">
      <div
        v-if="open"
        class="slideover"
        role="presentation"
        @keydown="onKeydown"
      >
        <div class="slideover__backdrop" aria-hidden="true" @click="emit('close')"></div>
        <section
          ref="panelRef"
          class="slideover__panel"
          :class="`slideover__panel--${size}`"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
        >
          <header class="slideover__header">
            <div class="slideover__heading">
              <p v-if="eyebrow" class="slideover__eyebrow">{{ eyebrow }}</p>
              <h2 :id="titleId" class="slideover__title">{{ title }}</h2>
              <p v-if="description" class="slideover__desc">{{ description }}</p>
            </div>
            <button type="button" class="icon-btn slideover__close" aria-label="关闭面板" @click="emit('close')">
              <X :size="18" aria-hidden="true" />
            </button>
          </header>

          <div class="slideover__body">
            <slot />
          </div>

          <footer v-if="$slots.footer" class="slideover__footer">
            <slot name="footer" />
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.slideover {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: flex;
  justify-content: flex-end;
}

.slideover__backdrop {
  position: absolute;
  inset: 0;
  background: rgba(8, 19, 31, 0.5);
  backdrop-filter: blur(2px);
}

.slideover__panel {
  position: relative;
  display: flex;
  flex-direction: column;
  width: min(520px, 100vw);
  height: 100%;
  max-height: 100dvh;
  background: #ffffff;
  border-left: 1px solid rgba(255, 255, 255, 0.4);
  box-shadow: -22px 0 56px rgba(8, 20, 33, 0.24);
  outline: none;
}

.slideover__panel--lg {
  width: min(640px, 100vw);
}

.slideover__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 22px 24px 16px;
  border-bottom: 1px solid #e8edf2;
  background: linear-gradient(180deg, #fbfcfd, #ffffff);
}

.slideover__heading {
  min-width: 0;
}

.slideover__eyebrow {
  margin-bottom: 5px;
  color: #1f7a70;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.16em;
}

.slideover__title {
  color: #0f2134;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.4;
}

.slideover__desc {
  margin-top: 6px;
  color: #617587;
  font-size: 12.5px;
  line-height: 1.65;
}

.slideover__close {
  flex: 0 0 auto;
  margin-top: -2px;
}

.slideover__body {
  flex: 1;
  min-height: 0;
  padding: 20px 24px 24px;
  overflow-y: auto;
}

.slideover__footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 24px 18px;
  background: #fbfcfd;
  border-top: 1px solid #e8edf2;
}

.slideover-enter-active,
.slideover-leave-active {
  transition: opacity 0.22s ease;
}

.slideover-enter-active .slideover__panel,
.slideover-leave-active .slideover__panel {
  transition: transform 0.24s cubic-bezier(0.22, 0.61, 0.36, 1);
}

.slideover-enter-from,
.slideover-leave-to {
  opacity: 0;
}

.slideover-enter-from .slideover__panel,
.slideover-leave-to .slideover__panel {
  transform: translateX(100%);
}

@media (max-width: 640px) {
  .slideover__header {
    padding: 18px 16px 14px;
  }

  .slideover__body {
    padding: 16px;
  }

  .slideover__footer {
    padding: 12px 16px 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .slideover-enter-active,
  .slideover-leave-active,
  .slideover-enter-active .slideover__panel,
  .slideover-leave-active .slideover__panel {
    transition: none;
  }
}
</style>
