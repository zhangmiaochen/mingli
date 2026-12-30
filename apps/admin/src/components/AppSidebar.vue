<script setup lang="ts">
import type { SessionUser } from '@mingli/contracts'
import { LoaderCircle, LogOut, ShieldCheck, X } from 'lucide-vue-next'

import { initials } from '../lib/format'
import type { NavItem } from '../lib/navigation'
import type { AdminPage } from '../lib/permissions'

defineProps<{
  items: readonly NavItem[]
  activePage: AdminPage | null
  open: boolean
  user: SessionUser | null
  loggingOut: boolean
}>()

const emit = defineEmits<{
  navigate: [page: AdminPage]
  close: []
  logout: []
}>()
</script>

<template>
  <aside class="sidebar" :class="{ 'is-open': open }" aria-label="管理后台导航">
    <div class="sidebar__top">
      <div class="sidebar__brand">
        <span class="brand-mark" aria-hidden="true"><span>命</span></span>
        <span class="brand-copy">
          <span class="brand-copy__name">综合命理与占星平台</span>
          <span class="brand-copy__sub">运营管理后台 · ADMIN</span>
        </span>
        <button type="button" class="sidebar__close" aria-label="关闭导航" @click="emit('close')">
          <X :size="18" />
        </button>
      </div>

      <div class="sidebar__divider" aria-hidden="true"></div>

      <nav class="sidebar__nav" aria-label="后台模块">
        <p class="sidebar__section">工作台</p>
        <button
          v-for="item in items"
          :key="item.key"
          type="button"
          class="nav-item"
          :class="{ 'is-active': item.key === activePage }"
          :aria-current="item.key === activePage ? 'page' : undefined"
          @click="emit('navigate', item.key)"
        >
          <span class="nav-item__icon">
            <component :is="item.icon" :size="18" :stroke-width="1.8" aria-hidden="true" />
          </span>
          <span class="nav-item__copy">
            <span class="nav-item__label">{{ item.label }}</span>
            <span class="nav-item__caption">{{ item.caption }}</span>
          </span>
        </button>
        <p v-if="items.length === 0" class="sidebar__empty">当前账号暂无可访问模块。</p>
      </nav>
    </div>

    <div class="sidebar__bottom">
      <div class="sidebar__security">
        <ShieldCheck :size="17" aria-hidden="true" />
        <div>
          <p>管理员独立会话</p>
          <span>Cookie 隔离 · CSRF 保护 · 留痕</span>
        </div>
      </div>

      <div v-if="user" class="sidebar-user">
        <div class="sidebar-user__main">
          <span class="sidebar-user__avatar" aria-hidden="true">{{ initials(user.displayName) }}</span>
          <div class="sidebar-user__copy">
            <p class="sidebar-user__name" :title="user.displayName">{{ user.displayName }}</p>
            <p class="sidebar-user__email" :title="user.email">{{ user.email }}</p>
          </div>
        </div>
        <button type="button" class="sidebar-logout" :disabled="loggingOut" @click="emit('logout')">
          <LoaderCircle v-if="loggingOut" :size="16" class="spin" aria-hidden="true" />
          <LogOut v-else :size="16" aria-hidden="true" />
          {{ loggingOut ? '正在退出…' : '退出登录' }}
        </button>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  z-index: 60;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  width: var(--admin-sidebar-width);
  overflow: hidden;
  color: #dbe6ee;
  background:
    radial-gradient(120% 55% at 0% 0%, #1a3550 0%, #102438 42%, #0b1a29 100%);
  border-right: 1px solid rgba(255, 255, 255, 0.06);
}

.sidebar::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.024) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.024) 1px, transparent 1px);
  background-size: 32px 32px;
  -webkit-mask-image: linear-gradient(to bottom, rgba(0, 0, 0, 0.8), transparent 58%);
  mask-image: linear-gradient(to bottom, rgba(0, 0, 0, 0.8), transparent 58%);
}

.sidebar__top,
.sidebar__bottom {
  position: relative;
  z-index: 1;
}

.sidebar__top {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding: 22px 16px 12px;
  overflow-y: auto;
}

.sidebar__brand {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 0 6px 4px;
}

.brand-mark {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  color: #ffffff;
  font-family: var(--font-serif);
  font-size: 19px;
  font-weight: 700;
  background: linear-gradient(150deg, #2f9c8e, #1a6b62);
  border: 1px solid rgba(190, 235, 228, 0.36);
  border-radius: 5px;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.18);
}

.brand-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.brand-copy__name {
  color: #f1f6f9;
  font-size: 13.5px;
  font-weight: 700;
  line-height: 1.4;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.brand-copy__sub {
  margin-top: 3px;
  color: #8ea6b8;
  font-size: 10px;
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: 0.1em;
  white-space: nowrap;
}

.sidebar__close {
  display: none;
}

.sidebar__divider {
  height: 1px;
  margin: 16px 6px 14px;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.13), rgba(255, 255, 255, 0.02));
}

.sidebar__section {
  padding: 0 8px;
  margin: 0 0 8px;
  color: #7b93a7;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.16em;
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  padding: 9px 10px;
  margin-bottom: 4px;
  color: #b7c7d4;
  text-align: left;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 5px;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.nav-item:hover {
  color: #f2f7fa;
  background: rgba(255, 255, 255, 0.05);
}

.nav-item:focus-visible {
  outline: 2px solid #7dd2c6;
  outline-offset: 2px;
}

.nav-item.is-active {
  color: #f2fbf9;
  background: linear-gradient(90deg, rgba(74, 184, 171, 0.22), rgba(74, 184, 171, 0.06));
  border-color: rgba(108, 201, 190, 0.24);
}

.nav-item.is-active::before {
  content: '';
  position: absolute;
  top: 9px;
  bottom: 9px;
  left: -1px;
  width: 3px;
  background: #55b8aa;
  border-radius: 0 2px 2px 0;
}

.nav-item__icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: #9fb4c5;
  background: rgba(255, 255, 255, 0.045);
  border-radius: 4px;
}

.nav-item.is-active .nav-item__icon {
  color: #8ad9cf;
  background: rgba(85, 184, 170, 0.16);
}

.nav-item__copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.nav-item__label {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.45;
}

.nav-item__caption {
  color: #8198ab;
  font-size: 11px;
  line-height: 1.4;
}

.nav-item.is-active .nav-item__caption {
  color: #9fc9c3;
}

.sidebar__empty {
  padding: 8px;
  color: #8ea6b8;
  font-size: 12px;
  line-height: 1.6;
}

.sidebar__bottom {
  padding: 12px 16px 18px;
  border-top: 1px solid rgba(255, 255, 255, 0.07);
}

.sidebar__security {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 10px 11px;
  margin-bottom: 12px;
  color: #7dc9be;
  background: rgba(8, 20, 33, 0.36);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 5px;
}

.sidebar__security p {
  color: #dfe9f0;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.45;
}

.sidebar__security span {
  display: block;
  margin-top: 2px;
  color: #829aad;
  font-size: 10.5px;
  line-height: 1.45;
}

.sidebar-user {
  padding-top: 2px;
}

.sidebar-user__main {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sidebar-user__avatar {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  color: #b7e6df;
  font-size: 12.5px;
  font-weight: 700;
  background: rgba(85, 184, 170, 0.16);
  border: 1px solid rgba(85, 184, 170, 0.3);
  border-radius: 5px;
}

.sidebar-user__copy {
  flex: 1;
  min-width: 0;
}

.sidebar-user__name,
.sidebar-user__email {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-user__name {
  color: #f1f6f9;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.5;
}

.sidebar-user__email {
  color: #8ea6b8;
  font-size: 11px;
  line-height: 1.5;
}

.sidebar-logout {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  width: 100%;
  height: 34px;
  margin-top: 10px;
  color: #c6d5e0;
  font-size: 12.5px;
  font-weight: 600;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.sidebar-logout:hover:not(:disabled) {
  color: #ffffff;
  background: rgba(255, 255, 255, 0.09);
  border-color: rgba(255, 255, 255, 0.2);
}

.sidebar-logout:disabled {
  cursor: default;
  opacity: 0.65;
}

.sidebar-logout:focus-visible {
  outline: 2px solid #7dd2c6;
  outline-offset: 2px;
}

@media (max-width: 1023px) {
  .sidebar {
    z-index: 90;
    width: min(288px, 86vw);
    visibility: hidden;
    box-shadow: 18px 0 50px rgba(5, 15, 25, 0.35);
    transform: translateX(-102%);
    transition: transform 0.24s ease, visibility 0.24s ease;
  }

  .sidebar.is-open {
    visibility: visible;
    transform: translateX(0);
  }

  .sidebar__close {
    display: inline-flex;
    flex: 0 0 auto;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    padding: 0;
    margin-left: auto;
    color: #b7c7d4;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 4px;
    cursor: pointer;
  }

  .sidebar__close:hover {
    color: #ffffff;
    background: rgba(255, 255, 255, 0.1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .sidebar {
    transition: none;
  }
}
</style>
