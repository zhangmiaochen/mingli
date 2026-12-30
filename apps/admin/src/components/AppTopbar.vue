<script setup lang="ts">
import type { SessionUser } from '@mingli/contracts'
import { ChevronRight, Menu, ShieldCheck } from 'lucide-vue-next'

import { initials } from '../lib/format'

defineProps<{
  pageLabel: string
  user: SessionUser | null
}>()

const emit = defineEmits<{
  toggleNav: []
}>()
</script>

<template>
  <header class="topbar">
    <div class="topbar__left">
      <button
        type="button"
        class="icon-btn topbar__menu"
        aria-label="打开导航菜单"
        @click="emit('toggleNav')"
      >
        <Menu :size="20" aria-hidden="true" />
      </button>
      <nav class="breadcrumb" aria-label="面包屑">
        <span class="breadcrumb__root">管理后台</span>
        <ChevronRight :size="14" class="breadcrumb__sep" aria-hidden="true" />
        <span class="breadcrumb__current" aria-current="page">{{ pageLabel }}</span>
      </nav>
    </div>

    <div class="topbar__right">
      <span class="session-chip">
        <ShieldCheck :size="15" aria-hidden="true" />
        管理员独立会话
      </span>
      <span class="topbar__divider" aria-hidden="true"></span>
      <span class="topbar__user" :title="user?.email ?? ''">
        <span class="topbar__avatar" aria-hidden="true">{{ initials(user?.displayName) }}</span>
        <span class="topbar__user-name">{{ user?.displayName ?? '管理员' }}</span>
      </span>
    </div>
  </header>
</template>

<style scoped>
.topbar {
  position: sticky;
  top: 0;
  z-index: 40;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  height: 60px;
  padding: 0 32px;
  background: rgba(255, 255, 255, 0.94);
  border-bottom: 1px solid #e2e8ee;
  backdrop-filter: blur(8px);
}

.topbar__left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.topbar__menu {
  display: none;
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: 13px;
}

.breadcrumb__root {
  color: #788b9c;
  white-space: nowrap;
}

.breadcrumb__sep {
  flex: 0 0 auto;
  color: #a9b7c3;
}

.breadcrumb__current {
  overflow: hidden;
  color: #1c3247;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.topbar__right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 0 0 auto;
}

.session-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  color: #256f66;
  font-size: 11.5px;
  font-weight: 600;
  white-space: nowrap;
  background: #eef8f6;
  border: 1px solid #cfeae5;
  border-radius: 4px;
}

.topbar__divider {
  width: 1px;
  height: 20px;
  background: #e2e8ee;
}

.topbar__user {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.topbar__avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  color: #e8f5f2;
  font-size: 11px;
  font-weight: 700;
  background: #17324b;
  border-radius: 4px;
}

.topbar__user-name {
  max-width: 160px;
  overflow: hidden;
  color: #2b4053;
  font-size: 12.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 1023px) {
  .topbar {
    padding: 0 18px;
  }

  .topbar__menu {
    display: inline-flex;
  }
}

@media (max-width: 640px) {
  .topbar {
    height: 56px;
    padding: 0 12px;
  }

  .session-chip,
  .topbar__divider,
  .topbar__user-name {
    display: none;
  }
}
</style>
