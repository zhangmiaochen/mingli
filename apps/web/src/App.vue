<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { ArrowRight, LoaderCircle, RefreshCw } from 'lucide-vue-next'

import AppShell from '@/components/AppShell.vue'
import BrandMark from '@/components/BrandMark.vue'
import { navigate, navigateTo, pathForRoute, postLoginTarget, route, startRouter } from '@/router'
import { authState, dismissRestoreError, restoreSession } from '@/stores/auth'
import LoginView from '@/views/LoginView.vue'
import AlmanacView from '@/views/AlmanacView.vue'
import BaziView from '@/views/BaziView.vue'
import NamingView from '@/views/NamingView.vue'
import OverviewView from '@/views/OverviewView.vue'
import ProfileCreateView from '@/views/ProfileCreateView.vue'
import ProfileDetailView from '@/views/ProfileDetailView.vue'
import ProfilesView from '@/views/ProfilesView.vue'
import VerifyView from '@/views/VerifyView.vue'

let stopRouter: (() => void) | null = null

onMounted(() => {
  stopRouter = startRouter()
  // One /auth/me call on mount. The boot screen stays up until it settles.
  void restoreSession()
})

onBeforeUnmount(() => {
  stopRouter?.()
  stopRouter = null
})

// Single navigation authority: guests are pushed to login (remembering the verify
// page), and a signed-in visitor on /login is sent on to the requested page.
watch(
  [() => authState.status, () => route.value],
  ([status, current]) => {
    if (status === 'guest' && current.name !== 'login') {
      navigate('login', { redirect: current.name === 'overview' ? undefined : pathForRoute(current), replace: true })
      return
    }
    if (status === 'authenticated' && current.name === 'login') {
      navigateTo(postLoginTarget(current.redirect), { replace: true })
    }
  },
  { immediate: true },
)

const activeNav = computed<'overview' | 'profiles' | 'naming' | 'almanac' | 'bazi' | 'verify'>(() => {
  if (route.value.name === 'naming') {
    return 'naming'
  }
  if (route.value.name === 'almanac') {
    return 'almanac'
  }
  if (route.value.name === 'bazi') {
    return 'bazi'
  }
  if (route.value.name === 'verify') {
    return 'verify'
  }
  if (route.value.name === 'profiles' || route.value.name === 'profile-new' || route.value.name === 'profile-detail' || route.value.name === 'profile-edit') {
    return 'profiles'
  }
  return 'overview'
})

function retryRestore(): void {
  void restoreSession(true)
}

function goToLogin(): void {
  dismissRestoreError()
  navigate('login', { replace: true })
}
</script>

<template>
  <!-- Session restore: no login form is rendered until /auth/me has answered. -->
  <div v-if="authState.status === 'checking'" class="boot" role="status" aria-live="polite">
    <div class="boot__inner">
      <div class="boot__mark"><BrandMark :size="58" /></div>
      <p class="boot__brand">综合命理与占星平台</p>
      <p class="boot__stage">R1 · 数据与历法底座</p>
      <div class="boot__bar" aria-hidden="true"><span></span></div>
      <p class="boot__text">正在恢复会话…</p>
    </div>
  </div>

  <div v-else-if="authState.status === 'error'" class="boot boot--error">
    <div class="boot-error" role="alert">
      <BrandMark :size="52" />
      <p class="eyebrow boot-error__eyebrow">会话恢复</p>
      <h1 class="boot-error__title">暂时无法确认登录状态</h1>
      <p class="boot-error__text">{{ authState.restoreError || '无法连接服务，请检查网络后重试。' }}</p>
      <div class="boot-error__actions">
        <button type="button" class="btn btn--primary" @click="retryRestore">
          <RefreshCw :size="16" :stroke-width="1.9" aria-hidden="true" />重新连接
        </button>
        <button type="button" class="btn btn--ghost" @click="goToLogin">
          前往登录页<ArrowRight :size="16" :stroke-width="1.9" aria-hidden="true" />
        </button>
      </div>
      <p class="boot-error__hint">在会话状态确认之前，不会进入工作台，也不会显示登录表单，以免误判登录状态。</p>
    </div>
  </div>

  <template v-else-if="authState.status === 'authenticated'">
    <AppShell v-if="route.name !== 'login'" :active="activeNav">
      <OverviewView v-if="route.name === 'overview'" />
      <ProfilesView v-else-if="route.name === 'profiles'" />
      <NamingView v-else-if="route.name === 'naming'" />
      <AlmanacView v-else-if="route.name === 'almanac'" />
      <BaziView v-else-if="route.name === 'bazi'" />
      <ProfileCreateView v-else-if="route.name === 'profile-new'" />
      <ProfileDetailView
        v-else-if="(route.name === 'profile-detail' || route.name === 'profile-edit') && route.id"
        :key="`${route.id}:${route.name}`"
        :profile-id="route.id"
        :start-editing="route.name === 'profile-edit'"
      />
      <VerifyView v-else />
    </AppShell>
    <div v-else class="boot" role="status" aria-live="polite">
      <div class="boot__inner">
        <LoaderCircle :size="26" class="spin boot__spinner" aria-hidden="true" />
        <p class="boot__text">正在进入工作台…</p>
      </div>
    </div>
  </template>

  <template v-else>
    <LoginView v-if="route.name === 'login'" />
    <div v-else class="boot" role="status" aria-live="polite">
      <div class="boot__inner">
        <LoaderCircle :size="26" class="spin boot__spinner" aria-hidden="true" />
        <p class="boot__text">正在前往登录页…</p>
      </div>
    </div>
  </template>
</template>

<style scoped>
.boot {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 100vh;
  padding: 32px;
  overflow: hidden;
}

.boot::before {
  content: "";
  position: absolute;
  top: 50%;
  left: 50%;
  width: min(86vw, 660px);
  aspect-ratio: 1;
  border: 1px solid rgba(21, 39, 58, 0.09);
  border-radius: 50%;
  box-shadow:
    0 0 0 64px rgba(21, 39, 58, 0.024),
    0 0 0 136px rgba(21, 39, 58, 0.012);
  transform: translate(-50%, -50%);
  pointer-events: none;
}

.boot::after {
  content: "";
  position: absolute;
  top: 50%;
  left: 50%;
  width: min(50vw, 380px);
  aspect-ratio: 1;
  border: 1px dashed rgba(169, 132, 79, 0.32);
  border-radius: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
}

.boot__inner {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.boot__mark {
  margin-bottom: 15px;
  animation: boot-breathe 2.4s ease-in-out infinite;
}

@keyframes boot-breathe {
  50% {
    transform: translateY(-4px);
  }
}

.boot__brand {
  font-family: var(--font-serif);
  font-size: 22px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.08em;
  color: var(--ink-900);
}

.boot__stage {
  margin-top: 5px;
  font-family: var(--font-mono);
  font-size: 9.5px;
  line-height: 1.6;
  letter-spacing: 0.24em;
  color: var(--cinnabar-600);
}

.boot__bar {
  position: relative;
  width: 132px;
  height: 2px;
  margin-top: 26px;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(21, 39, 58, 0.1);
}

.boot__bar span {
  position: absolute;
  top: 0;
  left: 0;
  width: 46%;
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, transparent, var(--cinnabar-500), var(--brass-400), transparent);
  animation: boot-sweep 1.5s var(--ease) infinite;
}

@keyframes boot-sweep {
  from {
    transform: translateX(-110%);
  }
  to {
    transform: translateX(240%);
  }
}

.boot__text {
  margin-top: 14px;
  font-size: 12px;
  line-height: 1.6;
  letter-spacing: 0.06em;
  color: var(--text-muted);
}

.boot__spinner {
  margin-bottom: 12px;
  color: var(--cinnabar-600);
}

/* ------------------------------------------------------- Restore error */

.boot--error::before,
.boot--error::after {
  display: none;
}

.boot-error {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  max-width: 468px;
  padding: 34px 30px 28px;
  text-align: center;
  border: 1px solid var(--line);
  border-radius: var(--radius-xl);
  background: linear-gradient(180deg, rgba(255, 253, 248, 0.98), rgba(250, 245, 236, 0.96));
  box-shadow: var(--shadow-md);
}

.boot-error__eyebrow {
  margin-top: 18px;
}

.boot-error__title {
  margin-top: 8px;
  font-family: var(--font-serif);
  font-size: 23px;
  font-weight: 600;
  line-height: 1.42;
  letter-spacing: 0.03em;
  color: var(--ink-900);
}

.boot-error__text {
  max-width: 340px;
  margin-top: 9px;
  font-size: 13px;
  line-height: 1.75;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.boot-error__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  margin-top: 20px;
}

.boot-error__hint {
  margin-top: 18px;
  padding-top: 14px;
  border-top: 1px dashed var(--line);
  font-size: 10.5px;
  line-height: 1.7;
  color: var(--text-soft);
}

@media (max-width: 480px) {
  .boot {
    padding: 20px;
  }

  .boot-error {
    padding: 28px 20px 22px;
    border-radius: 18px;
  }

  .boot-error__title {
    font-size: 21px;
  }
}
</style>
