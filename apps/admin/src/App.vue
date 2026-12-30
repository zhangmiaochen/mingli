<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { LoaderCircle, LogOut, RefreshCw } from 'lucide-vue-next'

import { toApiError } from './api/client'
import AppSidebar from './components/AppSidebar.vue'
import AppTopbar from './components/AppTopbar.vue'
import StatePanel from './components/StatePanel.vue'
import ToastStack from './components/ToastStack.vue'
import { NAV_ITEMS, type NavItem } from './lib/navigation'
import { accessiblePages, type AdminPage } from './lib/permissions'
import AuditPage from './pages/AuditPage.vue'
import DataPage from './pages/DataPage.vue'
import LoginPage from './pages/LoginPage.vue'
import OverviewPage from './pages/OverviewPage.vue'
import RulesPage from './pages/RulesPage.vue'
import TasksPage from './pages/TasksPage.vue'
import UsersPage from './pages/UsersPage.vue'
import { authState, logout, resetToLogin, restoreSession } from './stores/auth'
import { clearToasts, pushToast } from './stores/toast'

const currentPage = ref<AdminPage>('overview')
const mobileNavOpen = ref(false)
const loggingOut = ref(false)

const accessible = computed<AdminPage[]>(() => accessiblePages(authState.user?.permissions))
const activePage = computed<AdminPage | null>(() =>
  accessible.value.includes(currentPage.value)
    ? currentPage.value
    : (accessible.value[0] ?? null),
)
const visibleNav = computed<NavItem[]>(() =>
  NAV_ITEMS.filter((item) => accessible.value.includes(item.key)),
)
const activeMeta = computed(() => NAV_ITEMS.find((item) => item.key === activePage.value) ?? null)

// Keep the selected page valid when permissions change (for example after an admin
// edits their own roles): fall back to the first module the account may still open.
watch(
  accessible,
  (next) => {
    if (next.length > 0 && !next.includes(currentPage.value)) {
      currentPage.value = next[0] ?? 'overview'
    }
  },
  { immediate: true },
)

watch(
  () => authState.status,
  (status) => {
    // Notifications belong to the session that produced them; never carry them across accounts.
    clearToasts()
    if (status !== 'authenticated') {
      mobileNavOpen.value = false
      // Do not carry one administrator's last page across a logout/login as another account.
      currentPage.value = 'overview'
    }
  },
)

function handleNavigate(page: AdminPage): void {
  if (!accessible.value.includes(page)) return
  currentPage.value = page
  mobileNavOpen.value = false
  try {
    window.scrollTo({ top: 0, behavior: 'auto' })
  } catch {
    // Some embedded/test environments do not implement scrolling.
  }
}

async function handleLogout(): Promise<void> {
  if (loggingOut.value) return
  loggingOut.value = true
  try {
    await logout()
    pushToast({
      tone: 'success',
      title: '已安全退出',
      message: '管理员会话已注销，页面不保留任何会话令牌。',
    })
  } catch (error) {
    pushToast({ tone: 'error', title: '退出登录失败', message: toApiError(error).message })
  } finally {
    loggingOut.value = false
    mobileNavOpen.value = false
  }
}

function handleRetryRestore(): void {
  void restoreSession()
}

function handleBackToLogin(): void {
  resetToLogin()
}

function onGlobalKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && mobileNavOpen.value) mobileNavOpen.value = false
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
  void restoreSession()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
})
</script>

<template>
  <!-- Unauthenticated: the dedicated admin login screen. -->
  <LoginPage v-if="authState.status === 'unauthenticated'" />

  <!-- Restoring the admin session from the HttpOnly cookie. -->
  <div v-else-if="authState.status === 'checking'" class="auth-screen">
    <div class="auth-screen__panel" role="status" aria-live="polite">
      <span class="auth-mark" aria-hidden="true">命</span>
      <p class="auth-screen__eyebrow">运营管理后台 · ADMIN CONSOLE</p>
      <p class="auth-screen__title">正在校验管理员会话</p>
      <p class="auth-screen__desc">正在通过安全 Cookie 恢复登录状态，请稍候。</p>
      <span class="auth-screen__loading">
        <LoaderCircle :size="17" class="spin" aria-hidden="true" />
        正在验证管理员身份…
      </span>
    </div>
  </div>

  <!-- Session restoration failed for a non-auth reason (network / 5xx). -->
  <div v-else-if="authState.status === 'error'" class="auth-screen auth-screen--error">
    <div class="auth-screen__panel auth-screen__panel--error">
      <span class="auth-mark" aria-hidden="true">命</span>
      <p class="auth-screen__eyebrow">运营管理后台 · ADMIN CONSOLE</p>
      <StatePanel
        tone="danger"
        title="无法验证管理员会话"
        :description="`${authState.restoreError} 请检查管理服务与网络连接后重试。`"
      >
        <button type="button" class="btn btn--primary" @click="handleRetryRestore">
          <RefreshCw :size="16" aria-hidden="true" />
          重新校验会话
        </button>
        <button type="button" class="btn btn--secondary" @click="handleBackToLogin">
          使用管理员账号重新登录
        </button>
      </StatePanel>
    </div>
  </div>

  <!-- Authenticated console shell. -->
  <div v-else class="admin-shell">
    <a class="skip-link" href="#main-content">跳到主要内容</a>

    <AppSidebar
      :items="visibleNav"
      :active-page="activePage"
      :open="mobileNavOpen"
      :user="authState.user"
      :logging-out="loggingOut"
      @navigate="handleNavigate"
      @close="mobileNavOpen = false"
      @logout="handleLogout"
    />

    <div v-if="mobileNavOpen" class="nav-scrim" aria-hidden="true" @click="mobileNavOpen = false"></div>

    <div class="admin-main">
      <AppTopbar
        :page-label="activeMeta?.label ?? '管理后台'"
        :user="authState.user"
        @toggle-nav="mobileNavOpen = !mobileNavOpen"
      />
      <main id="main-content" class="admin-content" tabindex="-1">
        <OverviewPage v-if="activePage === 'overview'" @navigate="handleNavigate" />
        <UsersPage v-else-if="activePage === 'users'" />
        <DataPage v-else-if="activePage === 'data'" />
        <RulesPage v-else-if="activePage === 'rules'" />
        <TasksPage v-else-if="activePage === 'tasks'" />
        <AuditPage v-else-if="activePage === 'audit'" />
        <div v-else class="no-module">
          <StatePanel
            tone="warning"
            title="当前账号暂无可访问的后台模块"
            description="你的管理角色尚未包含任何后台模块权限。请联系超级管理员调整角色，或退出后使用其他管理员账号登录。"
          >
            <button type="button" class="btn btn--primary" :disabled="loggingOut" @click="handleLogout">
              <LoaderCircle v-if="loggingOut" :size="16" class="spin" aria-hidden="true" />
              <LogOut v-else :size="16" aria-hidden="true" />
              {{ loggingOut ? '正在退出…' : '退出登录' }}
            </button>
          </StatePanel>
        </div>
      </main>
    </div>
  </div>

  <ToastStack />
</template>

<style scoped>
.auth-screen {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 32px 24px;
  overflow: hidden;
  color: #dbe6ee;
  background:
    radial-gradient(820px 480px at 78% 18%, rgba(85, 184, 170, 0.14), transparent 62%),
    linear-gradient(155deg, #122a40 0%, #0d2033 48%, #091725 100%);
}

.auth-screen::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.026) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.026) 1px, transparent 1px);
  background-size: 44px 44px;
  -webkit-mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.7), transparent 74%);
  mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.7), transparent 74%);
}

.auth-screen--error {
  color: #24394c;
  background:
    radial-gradient(720px 420px at 100% 0%, rgba(85, 184, 170, 0.07), transparent 70%),
    #f3f6f8;
}

.auth-screen--error::before {
  display: none;
}

.auth-screen__panel {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  width: 100%;
  max-width: 560px;
  text-align: center;
}

.auth-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 46px;
  height: 46px;
  margin-bottom: 4px;
  color: #ffffff;
  font-family: var(--font-serif);
  font-size: 22px;
  font-weight: 700;
  background: linear-gradient(150deg, #2f9c8e, #1a6b62);
  border: 1px solid rgba(190, 235, 228, 0.4);
  border-radius: 6px;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.2);
}

.auth-screen__eyebrow {
  color: #8dd9cf;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.2em;
}

.auth-screen--error .auth-screen__eyebrow {
  color: #1f7a70;
}

.auth-screen__title {
  color: #f2f8fb;
  font-size: 20px;
  font-weight: 700;
  line-height: 1.4;
}

.auth-screen__desc {
  color: #9fb6c7;
  font-size: 12.5px;
  line-height: 1.7;
}

.auth-screen__loading {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin-top: 12px;
  color: #8dd9cf;
  font-size: 12px;
  letter-spacing: 0.02em;
}

.auth-screen__panel--error {
  max-width: 580px;
  gap: 12px;
}

.auth-screen__panel--error :deep(.state-panel) {
  width: 100%;
  margin-top: 4px;
  box-shadow: 0 12px 34px rgba(15, 33, 52, 0.08);
}

.admin-shell {
  min-height: 100vh;
}

.admin-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 100vh;
  margin-left: var(--admin-sidebar-width);
}

.admin-content {
  flex: 1;
  width: 100%;
  max-width: 1440px;
  padding: 26px 32px 48px;
  margin: 0 auto;
}

.admin-content:focus {
  outline: none;
}

.no-module {
  max-width: 720px;
  margin: 48px auto 0;
}

.skip-link {
  position: fixed;
  top: -60px;
  left: 16px;
  z-index: 500;
  padding: 9px 14px;
  color: #ffffff;
  font-size: 12.5px;
  font-weight: 600;
  text-decoration: none;
  background: #102438;
  border-radius: 4px;
  transition: top 0.15s ease;
}

.skip-link:focus {
  top: 12px;
}

.nav-scrim {
  position: fixed;
  inset: 0;
  z-index: 80;
  background: rgba(8, 19, 31, 0.5);
  backdrop-filter: blur(2px);
}

@media (min-width: 1024px) {
  .nav-scrim {
    display: none;
  }
}

@media (max-width: 1023px) {
  .admin-main {
    margin-left: 0;
  }

  .admin-content {
    padding: 22px 20px 40px;
  }
}

@media (max-width: 640px) {
  .admin-content {
    padding: 18px 14px 34px;
  }

  .no-module {
    margin-top: 24px;
  }
}
</style>
