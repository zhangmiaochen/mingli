<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  CalendarDays,
  CalendarRange,
  ChevronRight,
  FlaskConical,
  LayoutDashboard,
  LoaderCircle,
  LockKeyhole,
  LogOut,
  Menu,
  PenLine,
  ShieldCheck,
  TriangleAlert,
  UsersRound,
  X,
} from 'lucide-vue-next'

import BrandMark from './BrandMark.vue'
import { plannedModules, platformStage } from '@/data/platform'
import { primaryRoleName, userInitial } from '@/lib/format'
import { navigate } from '@/router'
import { authState, logout } from '@/stores/auth'

type ActiveNav = 'overview' | 'profiles' | 'naming' | 'almanac' | 'bazi' | 'verify'

const props = defineProps<{ active: ActiveNav }>()

const sidebarRef = ref<HTMLElement | null>(null)
const menuButtonRef = ref<HTMLButtonElement | null>(null)
const closeButtonRef = ref<HTMLButtonElement | null>(null)
const mainRef = ref<HTMLElement | null>(null)
const drawerOpen = ref(false)

const pageLabel = computed(() => {
  if (props.active === 'verify') {
    return '工程验证'
  }
  if (props.active === 'profiles') {
    return '人物档案'
  }
  if (props.active === 'naming') {
    return '命名用字'
  }
  if (props.active === 'almanac') {
    return '每日黄历'
  }
  if (props.active === 'bazi') {
    return '八字排盘'
  }
  return '总览'
})
const user = computed(() => authState.user)
const displayName = computed(() => user.value?.displayName.trim() || user.value?.email || '访客')
const email = computed(() => user.value?.email ?? '')
const roleLabel = computed(() => primaryRoleName(user.value?.roles))
const initial = computed(() => userInitial(user.value))

const primaryNav = [
  { name: 'overview', label: '总览', href: '#/overview', icon: LayoutDashboard },
  { name: 'profiles', label: '人物档案', href: '#/profiles', icon: UsersRound },
  { name: 'naming', label: '命名用字', href: '#/naming', icon: PenLine },
  { name: 'almanac', label: '每日黄历', href: '#/almanac', icon: CalendarDays },
  { name: 'bazi', label: '八字排盘', href: '#/bazi', icon: CalendarRange },
  { name: 'verify', label: '工程验证', href: '#/verify', icon: FlaskConical },
] as const

function isActive(name: ActiveNav): boolean {
  return props.active === name
}

function focusMain(): void {
  mainRef.value?.focus()
}

function openDrawer(): void {
  drawerOpen.value = true
  void nextTick(() => {
    closeButtonRef.value?.focus()
  })
}

function closeDrawer(restoreFocus = true): void {
  if (!drawerOpen.value) {
    return
  }
  drawerOpen.value = false
  if (restoreFocus) {
    void nextTick(() => {
      menuButtonRef.value?.focus()
    })
  }
}

/** Escape closes the drawer; Tab is kept inside it while it is open on small screens. */
function onDrawerKeydown(event: KeyboardEvent): void {
  if (!drawerOpen.value) {
    return
  }
  if (event.key === 'Escape') {
    event.preventDefault()
    closeDrawer()
    return
  }
  if (event.key !== 'Tab' || sidebarRef.value === null) {
    return
  }
  const focusable = Array.from(sidebarRef.value.querySelectorAll<HTMLElement>('a[href], button:not([disabled])'))
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (first === undefined || last === undefined) {
    return
  }
  const current = document.activeElement
  if (event.shiftKey) {
    if (current === first || !sidebarRef.value.contains(current)) {
      event.preventDefault()
      last.focus()
    }
  } else if (current === last) {
    event.preventDefault()
    first.focus()
  }
}

async function handleLogout(): Promise<void> {
  if (authState.loggingOut) {
    return
  }
  try {
    await logout()
    navigate('login', { replace: true })
  } catch {
    // The store keeps the session and exposes logoutError; the topbar renders it with a retry action.
  }
}

function onWindowResize(): void {
  if (window.innerWidth >= 1024 && drawerOpen.value) {
    closeDrawer(false)
  }
}

watch(drawerOpen, (open) => {
  document.body.classList.toggle('has-drawer-open', open)
})

watch(
  () => props.active,
  () => {
    closeDrawer(false)
  },
)

onMounted(() => {
  window.addEventListener('resize', onWindowResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onWindowResize)
  document.body.classList.remove('has-drawer-open')
})
</script>

<template>
  <div class="shell">
    <a class="skip-link" href="#main-content" @click.prevent="focusMain">跳到主要内容</a>

    <aside
      id="app-sidebar"
      ref="sidebarRef"
      class="sidebar"
      :class="{ 'is-open': drawerOpen }"
      :role="drawerOpen ? 'dialog' : undefined"
      :aria-modal="drawerOpen ? 'true' : undefined"
      aria-label="侧边导航"
      @keydown="onDrawerKeydown"
    >
      <div class="sidebar__head">
        <a class="brand" href="#/overview" aria-label="综合命理与占星平台 · 返回总览" @click="closeDrawer(false)">
          <BrandMark :size="42" />
          <span class="brand__text">
            <span class="brand__name">综合命理与占星平台</span>
            <span class="brand__stage">{{ platformStage.brand }}</span>
          </span>
        </a>
        <button ref="closeButtonRef" type="button" class="sidebar__close" aria-label="关闭导航" @click="closeDrawer()">
          <X :size="20" aria-hidden="true" />
        </button>
      </div>

      <div class="sidebar__scroll">
        <div class="stage-note">
          <p class="stage-note__label"><span class="stage-note__dot" aria-hidden="true"></span>当前运行阶段</p>
          <p class="stage-note__value">{{ platformStage.full }}</p>
          <p class="stage-note__hint">人物档案、历法底座、命名用字、每日黄历与八字排盘预览已开放；完整命理与占星业务模块尚未开放。</p>
        </div>

        <nav class="nav" aria-label="主导航">
          <p class="nav__group">工作台</p>
          <ul class="nav__list">
            <li v-for="item in primaryNav" :key="item.name">
              <a
                class="nav-link"
                :class="{ 'is-active': isActive(item.name) }"
                :href="item.href"
                :aria-current="isActive(item.name) ? 'page' : undefined"
                @click="closeDrawer(false)"
              >
                <component :is="item.icon" :size="18" :stroke-width="1.8" aria-hidden="true" />
                <span class="nav-link__label">{{ item.label }}</span>
              </a>
            </li>
          </ul>

          <div class="nav__divider" aria-hidden="true"></div>

          <p class="nav__group nav__group--planned">
            <span>规划模块</span>
            <span class="nav__group-tag"><LockKeyhole :size="10" :stroke-width="2" aria-hidden="true" />尚未开放</span>
          </p>
          <ul class="nav__list nav__list--planned">
            <li v-for="module in plannedModules" :key="module.id">
              <button
                type="button"
                class="nav-link nav-link--disabled"
                disabled
                aria-disabled="true"
                :title="`${module.name} · ${module.stageTitle}`"
              >
                <component :is="module.icon" :size="17" :stroke-width="1.7" aria-hidden="true" />
                <span class="nav-link__label">{{ module.name }}</span>
                <span class="stage-tag nav-link__stage">{{ module.stage }}</span>
              </button>
            </li>
          </ul>
        </nav>
      </div>

      <div class="sidebar__foot">
        <div class="sidebar-trust">
          <ShieldCheck :size="16" :stroke-width="1.8" aria-hidden="true" />
          <p>登录态保存在 HttpOnly Cookie 中；CSRF 令牌仅驻留内存，不写入浏览器存储。</p>
        </div>
        <p class="sidebar__version">用户端 · R1 · Web 0.1.0</p>
      </div>
    </aside>

    <div v-if="drawerOpen" class="drawer-overlay" aria-hidden="true" @click="closeDrawer()"></div>

    <div class="shell__body">
      <header class="topbar">
        <div class="topbar__row">
          <div class="topbar__left">
            <button
              ref="menuButtonRef"
              type="button"
              class="topbar__menu"
              aria-label="打开导航菜单"
              aria-controls="app-sidebar"
              :aria-expanded="drawerOpen"
              @click="openDrawer"
            >
              <Menu :size="21" aria-hidden="true" />
            </button>
            <div class="topbar__crumb">
              <span class="topbar__crumb-root">工作台</span>
              <ChevronRight class="topbar__crumb-sep" :size="12" :stroke-width="1.8" aria-hidden="true" />
              <span class="topbar__crumb-current">{{ pageLabel }}</span>
            </div>
          </div>

          <div class="topbar__right">
            <span class="stage-pill"><span class="stage-pill__dot" aria-hidden="true"></span>{{ platformStage.pill }}</span>
            <div class="topbar__user" :title="`${displayName} · ${email}`">
              <span class="avatar topbar__avatar" aria-hidden="true">{{ initial }}</span>
              <span class="topbar__user-text">
                <span class="topbar__user-name">{{ displayName }}</span>
                <span class="topbar__user-role">{{ roleLabel }}</span>
              </span>
            </div>
            <button
              type="button"
              class="topbar__logout"
              :disabled="authState.loggingOut"
              :aria-label="authState.loggingOut ? '正在退出登录' : '退出登录'"
              @click="handleLogout"
            >
              <LoaderCircle v-if="authState.loggingOut" :size="17" class="spin" aria-hidden="true" />
              <LogOut v-else :size="16" :stroke-width="1.9" aria-hidden="true" />
              <span class="topbar__logout-label">{{ authState.loggingOut ? '退出中…' : '退出登录' }}</span>
            </button>
          </div>
        </div>

        <div v-if="authState.logoutError" class="topbar__alert" role="alert">
          <div class="topbar__alert-inner">
            <TriangleAlert :size="16" :stroke-width="1.9" aria-hidden="true" />
            <p class="topbar__alert-text">
              退出登录失败：{{ authState.logoutError }}
              <span v-if="authState.logoutRequestId" class="topbar__alert-meta">
                请求编号 <code>{{ authState.logoutRequestId }}</code>
              </span>
            </p>
            <button type="button" class="btn btn--secondary btn--sm" :disabled="authState.loggingOut" @click="handleLogout">
              重试
            </button>
          </div>
        </div>
      </header>

      <main id="main-content" ref="mainRef" class="shell__main" tabindex="-1">
        <slot />
      </main>

      <footer class="shell__footer">
        <p>综合命理与占星平台 · 当前运行阶段 {{ platformStage.full }}</p>
        <p class="shell__footer-note">已开放加密人物档案、历法底座、命名用字、每日黄历与八字排盘预览；完整命理与占星业务模块尚未开放。</p>
      </footer>
    </div>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
  min-height: 100vh;
}

.shell__body {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 100vh;
}

/* ------------------------------------------------------------- Sidebar */

.sidebar {
  position: sticky;
  top: 0;
  z-index: 60;
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  color: var(--on-dark);
  background-color: #16283b;
  background-image:
    radial-gradient(420px 320px at 14% 0%, rgba(197, 160, 104, 0.17), transparent 70%),
    radial-gradient(520px 420px at 104% 104%, rgba(184, 69, 47, 0.15), transparent 68%),
    linear-gradient(180deg, #1a2e43 0%, #132333 100%);
  border-right: 1px solid rgba(243, 235, 218, 0.1);
}

.sidebar::before {
  content: "";
  position: absolute;
  top: -150px;
  right: -230px;
  width: 400px;
  height: 400px;
  border: 1px solid rgba(223, 195, 147, 0.13);
  border-radius: 50%;
  box-shadow:
    0 0 0 46px rgba(223, 195, 147, 0.035),
    0 0 0 96px rgba(223, 195, 147, 0.018);
  pointer-events: none;
}

.sidebar > * {
  position: relative;
  z-index: 1;
}

.sidebar__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 24px 18px 16px 22px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
  border-radius: 12px;
  text-decoration: none;
}

.brand__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.brand__name {
  font-family: var(--font-serif);
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.02em;
  color: #fbf6ea;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.brand__stage {
  font-family: var(--font-mono);
  font-size: 10px;
  line-height: 1.5;
  letter-spacing: 0.16em;
  color: var(--brass-300);
}

.brand:focus-visible,
.sidebar__close:focus-visible,
.topbar__menu:focus-visible {
  outline-color: var(--focus-on-dark);
}

.sidebar__close {
  display: none;
  place-items: center;
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  color: var(--on-dark-muted);
}

.sidebar__close:hover {
  color: #fbf6ea;
  background: rgba(246, 240, 228, 0.08);
}

.sidebar__scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 2px 16px 14px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  scrollbar-width: thin;
  scrollbar-color: rgba(243, 235, 218, 0.22) transparent;
}

.stage-note {
  padding: 12px 14px;
  border: 1px solid var(--line-on-dark);
  border-radius: 14px;
  background: rgba(246, 240, 228, 0.045);
}

.stage-note__label {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 10.5px;
  letter-spacing: 0.16em;
  color: var(--on-dark-muted);
}

.stage-note__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--cinnabar-400);
  box-shadow: 0 0 0 3px rgba(207, 100, 75, 0.16);
}

.stage-note__value {
  margin-top: 4px;
  font-family: var(--font-serif);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: 0.03em;
  color: #fbf6ea;
}

.stage-note__hint {
  margin-top: 2px;
  font-size: 11.5px;
  line-height: 1.6;
  color: var(--on-dark-muted);
}

.nav {
  display: flex;
  flex-direction: column;
}

.nav__group {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 10px 7px;
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.16em;
  color: var(--on-dark-soft);
}

.nav__group--planned {
  padding-top: 13px;
}

.nav__group-tag {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 1px 7px;
  border: 1px solid rgba(243, 235, 218, 0.1);
  border-radius: 999px;
  background: rgba(243, 235, 218, 0.05);
  font-size: 9.5px;
  font-weight: 500;
  letter-spacing: 0.02em;
  color: var(--on-dark-soft);
}

.nav__list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nav__divider {
  height: 1px;
  margin: 15px 10px 2px;
  background: linear-gradient(90deg, transparent, rgba(243, 235, 218, 0.16) 20%, rgba(243, 235, 218, 0.16) 80%, transparent);
}

.nav-link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 9px 11px;
  border-radius: 10px;
  color: var(--on-dark-muted);
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.4;
  text-align: left;
  text-decoration: none;
  transition:
    background-color 0.18s var(--ease),
    color 0.18s var(--ease);
}

.nav-link svg {
  flex: none;
  opacity: 0.86;
}

.nav-link__label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nav-link:hover:not(:disabled) {
  color: #fbf6ea;
  background: rgba(246, 240, 228, 0.07);
}

.nav-link.is-active {
  color: #fdf8ee;
  font-weight: 600;
  background: linear-gradient(90deg, rgba(246, 240, 228, 0.14), rgba(246, 240, 228, 0.055));
}

.nav-link.is-active::before {
  content: "";
  position: absolute;
  top: 9px;
  bottom: 9px;
  left: 0;
  width: 2.5px;
  border-radius: 2px;
  background: var(--cinnabar-400);
}

.nav-link.is-active svg {
  color: var(--brass-300);
  opacity: 1;
}

.nav-link:focus-visible {
  outline-color: var(--focus-on-dark);
}

.nav-link--disabled,
.nav-link--disabled:hover {
  color: rgba(245, 239, 226, 0.46);
  cursor: not-allowed;
}

.nav-link--disabled svg {
  opacity: 0.58;
}

.nav-link__stage {
  flex: none;
  color: rgba(245, 239, 226, 0.58);
  border-color: rgba(243, 235, 218, 0.14);
  background: rgba(243, 235, 218, 0.045);
}

.sidebar__foot {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 13px 20px 18px;
  border-top: 1px solid rgba(243, 235, 218, 0.09);
}

.sidebar-trust {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 10.5px;
  line-height: 1.65;
  color: var(--on-dark-soft);
}

.sidebar-trust svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-300);
  opacity: 0.82;
}

.sidebar__version {
  font-family: var(--font-mono);
  font-size: 9.5px;
  line-height: 1.5;
  letter-spacing: 0.08em;
  color: rgba(245, 239, 226, 0.3);
}

/* --------------------------------------------------------------- Topbar */

.topbar {
  position: sticky;
  top: 0;
  z-index: 40;
  border-bottom: 1px solid var(--line);
  background: rgba(247, 242, 232, 0.86);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
}

.topbar__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  width: 100%;
  max-width: calc(var(--content-max) + 88px);
  min-height: var(--topbar-height);
  margin: 0 auto;
  padding: 0 var(--page-gutter);
}

.topbar__left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.topbar__menu {
  display: none;
  place-items: center;
}

.topbar__crumb {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
  font-size: 12.5px;
  line-height: 1.4;
  color: var(--text-muted);
  white-space: nowrap;
}

.topbar__crumb-sep {
  flex: none;
  opacity: 0.55;
}

.topbar__crumb-root {
  white-space: nowrap;
}

.topbar__crumb-current {
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.03em;
  color: var(--ink-800);
  white-space: nowrap;
}

.topbar__right {
  display: flex;
  align-items: center;
  gap: 13px;
  min-width: 0;
}

.stage-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 11px;
  border: 1px solid rgba(162, 55, 39, 0.22);
  border-radius: 999px;
  background: rgba(251, 241, 236, 0.82);
  color: var(--cinnabar-700);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.stage-pill__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--cinnabar-500);
  box-shadow: 0 0 0 3px rgba(184, 69, 47, 0.12);
}

.topbar__user {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
  padding-left: 13px;
  border-left: 1px solid var(--line);
}

.topbar__avatar {
  width: 34px;
  height: 34px;
  font-size: 14px;
}

.topbar__user-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.35;
}

.topbar__user-name {
  max-width: 148px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  font-weight: 600;
  color: var(--ink-800);
}

.topbar__user-role {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10.5px;
  letter-spacing: 0.02em;
  color: var(--text-muted);
}

.topbar__logout {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  gap: 6px;
  min-height: 36px;
  padding: 7px 11px;
  border: 1px solid var(--line-strong);
  border-radius: 9px;
  background: rgba(255, 253, 248, 0.72);
  color: var(--ink-700);
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.4;
  white-space: nowrap;
  transition:
    border-color 0.18s var(--ease),
    color 0.18s var(--ease),
    background-color 0.18s var(--ease);
}

.topbar__logout:hover:not(:disabled) {
  color: var(--cinnabar-700);
  border-color: var(--cinnabar-500);
  background: #fffdf9;
}

.topbar__logout:disabled {
  opacity: 0.65;
}

.topbar__alert {
  border-top: 1px solid rgba(162, 55, 39, 0.18);
  background: var(--cinnabar-50);
  color: #7a2a1e;
}

.topbar__alert-inner {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  max-width: calc(var(--content-max) + 88px);
  margin: 0 auto;
  padding: 8px var(--page-gutter);
  font-size: 12.5px;
  line-height: 1.55;
}

.topbar__alert-inner > svg {
  flex: none;
}

.topbar__alert-text {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.topbar__alert-meta {
  display: inline-block;
  margin-left: 6px;
  font-size: 11px;
  color: var(--text-muted);
}

.topbar__alert-meta code {
  font-size: 10.5px;
}

/* ----------------------------------------------------------- Main & foot */

.shell__main {
  flex: 1;
  width: 100%;
  padding: 30px var(--page-gutter) 40px;
  outline: none;
}

.shell__main:focus {
  outline: none;
}

.shell__footer {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  max-width: calc(var(--content-max) + 88px);
  margin: 0 auto;
  padding: 16px var(--page-gutter) 24px;
  border-top: 1px solid var(--line);
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--text-muted);
}

.shell__footer-note {
  font-size: 11px;
  color: var(--text-soft);
}

.drawer-overlay {
  display: none;
}

/* ----------------------------------------------------------- Responsive */

@media (max-width: 1023px) {
  .shell {
    display: block;
  }

  .sidebar {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 60;
    width: 300px;
    max-width: 86vw;
    height: 100vh;
    height: 100dvh;
    transform: translateX(-104%);
    visibility: hidden;
    box-shadow: var(--shadow-lg);
    transition:
      transform 0.28s var(--ease),
      visibility 0s linear 0.28s;
  }

  .sidebar.is-open {
    transform: none;
    visibility: visible;
    transition:
      transform 0.28s var(--ease),
      visibility 0s linear 0s;
  }

  .sidebar__close {
    display: inline-grid;
  }

  .drawer-overlay {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 55;
    background: rgba(10, 19, 30, 0.5);
    backdrop-filter: blur(2px);
    animation: overlay-in 0.2s var(--ease);
  }

  .topbar__menu {
    display: inline-grid;
    place-items: center;
    flex: none;
    width: 38px;
    height: 38px;
    border: 1px solid var(--line);
    border-radius: 10px;
    background: rgba(255, 253, 248, 0.62);
    color: var(--ink-700);
  }

  .topbar__menu:hover {
    background: #fffdf8;
  }

  .shell__main {
    padding-top: 24px;
  }
}

@keyframes overlay-in {
  from {
    opacity: 0;
  }
}

@media (max-width: 900px) {
  .stage-pill {
    display: none;
  }
}

@media (max-width: 720px) {
  .topbar__row {
    min-height: 64px;
    gap: 10px;
  }

  .topbar__crumb-root,
  .topbar__crumb-sep {
    display: none;
  }

  .topbar__crumb-current {
    font-size: 16px;
  }

  .topbar__right {
    gap: 9px;
  }

  .topbar__user {
    gap: 8px;
    padding-left: 0;
    border-left: 0;
  }

  .topbar__user-role {
    display: none;
  }

  .topbar__user-name {
    max-width: 110px;
  }

  .topbar__logout {
    min-height: 34px;
    padding: 7px 10px;
  }

  .shell__main {
    padding-top: 20px;
    padding-bottom: 30px;
  }

  .topbar__alert-inner {
    align-items: flex-start;
    flex-wrap: wrap;
    padding-top: 9px;
    padding-bottom: 9px;
  }

  .topbar__alert-inner .btn {
    margin-left: 25px;
  }
}

@media (max-width: 380px) {
  .topbar__row {
    gap: 8px;
  }

  .topbar__right {
    gap: 7px;
  }

  .topbar__user-name {
    max-width: 64px;
  }

  .topbar__logout {
    width: 36px;
    height: 36px;
    padding: 8px;
  }

  .topbar__logout-label {
    display: none;
  }

  .sidebar__head {
    padding: 22px 14px 14px 16px;
  }

  .brand {
    gap: 9px;
  }

  .brand__name {
    font-size: 14px;
  }
}

</style>
