<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import type { Role, User } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'
import {
  CircleAlert,
  CircleCheck,
  CircleX,
  Eye,
  EyeOff,
  Info,
  KeyRound,
  LoaderCircle,
  Mail,
  RefreshCw,
  ShieldCheck,
  SlidersHorizontal,
  UserPlus,
  UserRound,
  Users,
} from 'lucide-vue-next'

import { adminApi, USER_PAGE_SIZE } from '../api/admin'
import { toApiError, type ApiError } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import PaginationBar from '../components/PaginationBar.vue'
import RoleCheckList from '../components/RoleCheckList.vue'
import SlideOver from '../components/SlideOver.vue'
import StatePanel from '../components/StatePanel.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { formatDate, formatNumber, initials, shortId } from '../lib/format'
import { hasPermission } from '../lib/permissions'
import type { Tone } from '../lib/ui'
import {
  buildCreateUserPayload,
  getPasswordRuleStates,
  hasFieldErrors,
  normalizeRoleCodes,
  validateCreateUser,
  validateRoleCodes,
  type CreateUserFieldErrors,
  type CreateUserFormValues,
} from '../lib/userForm'
import { createUserErrorHint, updateRolesErrorHint } from '../lib/userErrors'
import { authState, refreshSession } from '../stores/auth'
import { pushToast } from '../stores/toast'

const PAGE_SIZE = USER_PAGE_SIZE

const canRead = computed(() => hasPermission(authState.user?.permissions, adminPermissions.usersRead))
const canManage = computed(() => hasPermission(authState.user?.permissions, adminPermissions.usersManage))

// ---------------------------------------------------------------- list state
const users = ref<User[]>([])
const total = ref(0)
const offset = ref(0)
const loading = ref(true)
const refreshing = ref(false)
const loadError = ref<ApiError | null>(null)

const roles = ref<Role[]>([])
const rolesLoading = ref(false)
const rolesError = ref<ApiError | null>(null)
const rolesReady = computed(() => roles.value.length > 0 && rolesError.value === null && !rolesLoading.value)

const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看用户的权限' : '用户列表加载失败',
)
const loadErrorDescription = computed(() => {
  if (loadError.value?.status === 403) {
    return '当前账号缺少 admin.users.read 权限，无法读取用户列表。请联系超级管理员分配相应角色。'
  }
  return loadError.value?.message ?? '加载失败，请稍后重试。'
})

async function loadRoles(): Promise<void> {
  if (rolesLoading.value) return
  rolesLoading.value = true
  rolesError.value = null
  try {
    const response = await adminApi.roles()
    roles.value = response.items
  } catch (caught) {
    rolesError.value = toApiError(caught)
  } finally {
    rolesLoading.value = false
  }
}

async function loadUsers(mode: 'initial' | 'page' | 'refresh', targetOffset = offset.value): Promise<void> {
  if (mode !== 'refresh') loading.value = true
  loadError.value = null
  offset.value = targetOffset
  if (mode !== 'refresh') users.value = []
  try {
    let response = await adminApi.users({ limit: PAGE_SIZE, offset: targetOffset })
    // The list may shrink while the operator is on a later page: fall back to the last page.
    if (response.items.length === 0 && response.total > 0 && targetOffset > 0) {
      const lastOffset = Math.max(0, Math.floor((response.total - 1) / PAGE_SIZE) * PAGE_SIZE)
      offset.value = lastOffset
      response = await adminApi.users({ limit: PAGE_SIZE, offset: lastOffset })
    }
    users.value = response.items
    total.value = response.total
  } catch (caught) {
    loadError.value = toApiError(caught)
    // A failed refresh keeps the last successful rows and total visible.
    if (users.value.length === 0) total.value = 0
  } finally {
    loading.value = false
  }
}

async function refreshAll(): Promise<void> {
  if (refreshing.value || loading.value || !canRead.value) return
  refreshing.value = true
  try {
    await Promise.all([loadUsers('refresh', offset.value), loadRoles()])
  } finally {
    refreshing.value = false
  }
}

function handlePageChange(nextOffset: number): void {
  if (loading.value) return
  void loadUsers('page', nextOffset)
}

onMounted(() => {
  if (!canRead.value) {
    loading.value = false
    return
  }
  void Promise.all([loadUsers('initial', 0), loadRoles()])
})

// ------------------------------------------------------------------ helpers
const userStatusMeta: Record<string, { label: string; tone: Tone }> = {
  active: { label: '正常', tone: 'success' },
  disabled: { label: '已停用', tone: 'danger' },
}

function statusMeta(status: string): { label: string; tone: Tone } {
  return userStatusMeta[status] ?? { label: status === '' ? '未知' : status, tone: 'neutral' }
}

function roleTone(role: Role): Tone {
  if (role.code === 'super_admin') return 'warning'
  return role.scope === 'admin' ? 'info' : 'neutral'
}

function applyDefaultRole(): void {
  const preferred =
    roles.value.find((role) => role.code === 'user') ??
    roles.value.find((role) => role.scope === 'user') ??
    roles.value[0]
  if (preferred !== undefined) createForm.roleCodes = [preferred.code]
}

// ---------------------------------------------------------------- create flow
const createOpen = ref(false)
const createAttempted = ref(false)
const createSaving = ref(false)
const createError = ref<ApiError | null>(null)
const passwordVisible = ref(false)
const createTouched = reactive({ email: false, displayName: false, password: false })
const createForm = reactive<CreateUserFormValues>({
  email: '',
  displayName: '',
  password: '',
  roleCodes: [],
})

const createErrors = computed<CreateUserFieldErrors>(() => validateCreateUser(createForm))
const createShownErrors = computed<CreateUserFieldErrors>(() => {
  const errors = createErrors.value
  const shown: CreateUserFieldErrors = {}
  if ((createAttempted.value || createTouched.email) && errors.email !== undefined) shown.email = errors.email
  if ((createAttempted.value || createTouched.displayName) && errors.displayName !== undefined) {
    shown.displayName = errors.displayName
  }
  if ((createAttempted.value || createTouched.password) && errors.password !== undefined) {
    shown.password = errors.password
  }
  if (createAttempted.value && errors.roleCodes !== undefined) shown.roleCodes = errors.roleCodes
  return shown
})
const passwordRuleStates = computed(() => getPasswordRuleStates(createForm.email, createForm.password))
const createErrorHint = computed(() =>
  createError.value === null ? '' : createUserErrorHint(createError.value),
)

function clearCreateServerError(): void {
  createError.value = null
}

function openCreate(): void {
  if (!canManage.value) return
  createAttempted.value = false
  createTouched.email = false
  createTouched.displayName = false
  createTouched.password = false
  createError.value = null
  passwordVisible.value = false
  createForm.email = ''
  createForm.displayName = ''
  createForm.password = ''
  createForm.roleCodes = []
  applyDefaultRole()
  createOpen.value = true
  if (roles.value.length === 0) {
    void loadRoles().then(() => {
      if (createOpen.value && createForm.roleCodes.length === 0) applyDefaultRole()
    })
  }
}

function requestCloseCreate(): void {
  if (createSaving.value) return
  createOpen.value = false
}

async function handleCreate(): Promise<void> {
  if (createSaving.value) return
  createAttempted.value = true
  createError.value = null
  if (hasFieldErrors(createErrors.value)) return
  createSaving.value = true
  try {
    const created = await adminApi.createUser(buildCreateUserPayload(createForm))
    createOpen.value = false
    const roleNames = created.roles.map((role) => role.name).join('、')
    pushToast({
      tone: 'success',
      title: '用户已创建',
      message: `${created.displayName}（${created.email}）已加入平台${roleNames === '' ? '' : `，角色：${roleNames}`}。`,
    })
    await loadUsers('page', 0)
  } catch (caught) {
    createError.value = toApiError(caught)
  } finally {
    createSaving.value = false
  }
}

// ------------------------------------------------------------------ edit flow
const editOpen = ref(false)
const editUser = ref<User | null>(null)
const editRoleCodes = ref<string[]>([])
const editAttempted = ref(false)
const editSaving = ref(false)
const editError = ref<ApiError | null>(null)

const editRoleProblem = computed(() => validateRoleCodes(editRoleCodes.value))
const editErrorHint = computed(() =>
  editError.value === null ? '' : updateRolesErrorHint(editError.value),
)
const editErrorTitle = computed(() =>
  editError.value?.code === 'last_super_admin' ? '无法移除最后一个超级管理员' : '角色更新失败',
)

function openEdit(user: User): void {
  if (!canManage.value) return
  editUser.value = user
  editRoleCodes.value = user.roles.map((role) => role.code)
  editAttempted.value = false
  editError.value = null
  editOpen.value = true
  if (roles.value.length === 0) void loadRoles()
}

function requestCloseEdit(): void {
  if (editSaving.value) return
  editOpen.value = false
}

async function handleSaveRoles(): Promise<void> {
  if (editSaving.value || editUser.value === null) return
  editAttempted.value = true
  editError.value = null
  if (editRoleProblem.value !== undefined || !rolesReady.value) return
  const target = editUser.value
  editSaving.value = true
  try {
    const updated = await adminApi.updateUserRoles(target.id, normalizeRoleCodes(editRoleCodes.value))
    const index = users.value.findIndex((item) => item.id === updated.id)
    if (index >= 0) users.value.splice(index, 1, updated)
    const isSelf = updated.id === authState.user?.id
    editOpen.value = false
    pushToast({
      tone: 'success',
      title: '角色已更新',
      message: `${updated.displayName} 的新角色已保存并即时生效。`,
    })
    if (isSelf) {
      try {
        await refreshSession()
      } catch {
        pushToast({
          tone: 'error',
          title: '会话刷新失败',
          message: '角色已保存，但最新权限未能加载，请刷新页面或重新登录。',
        })
      }
    }
  } catch (caught) {
    editError.value = toApiError(caught)
  } finally {
    editSaving.value = false
  }
}

// Re-focus the first invalid field after a failed create submit.
async function focusFirstCreateError(): Promise<void> {
  await nextTick()
  if (createShownErrors.value.email !== undefined) {
    document.getElementById('create-email')?.focus()
  } else if (createShownErrors.value.displayName !== undefined) {
    document.getElementById('create-display-name')?.focus()
  } else if (createShownErrors.value.password !== undefined) {
    document.getElementById('create-password')?.focus()
  }
}

async function handleCreateSubmit(): Promise<void> {
  await handleCreate()
  if (createError.value === null && createAttempted.value && hasFieldErrors(createErrors.value)) {
    await focusFirstCreateError()
  }
}
</script>

<template>
  <div class="users-page">
    <PageHeader
      eyebrow="访问控制"
      title="用户与角色"
      description="创建平台账号并按角色分配访问范围。角色决定后台可见模块，服务端会对每次写操作强制校验权限与 CSRF。"
    >
      <template #actions>
        <button
          type="button"
          class="btn btn--secondary"
          :disabled="loading || refreshing || !canRead"
          @click="refreshAll"
        >
          <RefreshCw :size="16" :class="{ spin: loading || refreshing }" aria-hidden="true" />
          {{ refreshing ? '刷新中…' : '刷新' }}
        </button>
        <button
          v-if="canManage"
          type="button"
          class="btn btn--primary"
          data-testid="open-create-user"
          @click="openCreate"
        >
          <UserPlus :size="16" aria-hidden="true" />
          创建用户
        </button>
      </template>
    </PageHeader>

    <div class="hint-bar">
      <ShieldCheck :size="15" aria-hidden="true" />
      <p v-if="canManage">
        当前账号可管理用户与角色：创建账号与调整角色均需 <code>admin.users.manage</code> 权限，并经过 CSRF 校验；服务端会阻止移除最后一个有效的超级管理员。
      </p>
      <p v-else>
        当前账号为只读访问：可查看用户列表与角色，但创建用户与调整角色需要 <code>admin.users.manage</code> 权限。
      </p>
    </div>

    <StatePanel
      v-if="!canRead"
      tone="warning"
      title="没有查看用户的权限"
      description="需要 admin.users.read 权限才能查看用户列表与角色目录。请联系超级管理员为你的账号授予相应角色。"
    />

    <template v-else>
      <div v-if="loadError !== null && users.length > 0" class="alert alert--danger stale-alert" role="alert">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">刷新失败，以下为上一次成功加载的数据</p>
          <p>{{ loadError.message }}</p>
          <p v-if="loadError.requestId !== ''" class="alert__meta">请求编号：{{ loadError.requestId }}</p>
        </div>
        <button type="button" class="btn btn--secondary btn--sm" @click="refreshAll">
          <RefreshCw :size="14" aria-hidden="true" />
          重试
        </button>
      </div>

      <StatePanel
        v-if="loadError !== null && users.length === 0 && !loading"
        :tone="loadError.status === 403 ? 'warning' : 'danger'"
        :title="loadErrorTitle"
        :description="loadErrorDescription"
      >
        <button
          v-if="loadError.status !== 403"
          type="button"
          class="btn btn--primary"
          @click="loadUsers('page', offset)"
        >
          <RefreshCw :size="16" aria-hidden="true" />
          重试
        </button>
        <span v-if="loadError.requestId !== ''" class="error-ref">请求编号：{{ loadError.requestId }}</span>
      </StatePanel>

      <section v-else class="panel users-panel">
        <div class="panel__header">
          <div>
            <h2 class="panel__title">
              <Users :size="17" aria-hidden="true" />
              平台账号
            </h2>
            <p class="panel__subtitle">共 {{ formatNumber(total) }} 个账号，按创建时间倒序排列。</p>
          </div>
        </div>

        <div
          class="table-wrap"
          :class="{ 'is-loading': loading || refreshing }"
          :aria-busy="loading || refreshing"
        >
          <table class="data-table users-table">
            <thead>
              <tr>
                <th>姓名</th>
                <th>邮箱</th>
                <th>状态</th>
                <th>角色</th>
                <th>创建时间</th>
                <th v-if="canManage" class="col-actions">操作</th>
              </tr>
            </thead>
            <tbody v-if="loading && users.length === 0">
              <tr v-for="n in 5" :key="n" class="skeleton-row" aria-hidden="true">
                <td><span class="skeleton skeleton--cell skeleton--cell-lg"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td v-if="canManage"><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              </tr>
            </tbody>
            <tbody v-else-if="users.length === 0">
              <tr>
                <td :colspan="canManage ? 6 : 5" class="empty-cell">
                  <StatePanel
                    compact
                    :icon="Users"
                    title="暂无用户"
                    :description="canManage ? '还没有平台账号。点击“创建用户”添加第一个账号。' : '当前还没有可展示的用户账号。'"
                  >
                    <button
                      v-if="canManage"
                      type="button"
                      class="btn btn--primary btn--sm"
                      @click="openCreate"
                    >
                      <UserPlus :size="14" aria-hidden="true" />
                      创建第一个用户
                    </button>
                  </StatePanel>
                </td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr v-for="user in users" :key="user.id" :data-user-email="user.email">
                <td>
                  <div class="user-cell">
                    <span class="user-avatar" aria-hidden="true">{{ initials(user.displayName) }}</span>
                    <div class="user-cell__copy">
                      <span class="user-cell__name">
                        {{ user.displayName }}
                        <span v-if="user.id === authState.user?.id" class="self-tag">当前账号</span>
                      </span>
                      <span class="user-cell__id" :title="user.id">ID {{ shortId(user.id, 10) }}</span>
                    </div>
                  </div>
                </td>
                <td>
                  <span class="user-email" :title="user.email">{{ user.email }}</span>
                </td>
                <td>
                  <StatusBadge :tone="statusMeta(user.status).tone">
                    {{ statusMeta(user.status).label }}
                  </StatusBadge>
                </td>
                <td>
                  <div class="role-badges">
                    <StatusBadge
                      v-for="role in user.roles"
                      :key="role.code"
                      :tone="roleTone(role)"
                      :dot="false"
                      :title="role.description"
                    >
                      {{ role.name }}
                    </StatusBadge>
                    <span v-if="user.roles.length === 0" class="muted">未分配</span>
                  </div>
                </td>
                <td class="nowrap">
                  <span class="date-text">{{ formatDate(user.createdAt) }}</span>
                </td>
                <td v-if="canManage" class="col-actions">
                  <button
                    type="button"
                    class="btn btn--secondary btn--sm"
                    :data-testid="`edit-roles-${user.email}`"
                    @click="openEdit(user)"
                  >
                    <SlidersHorizontal :size="14" aria-hidden="true" />
                    调整角色
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <PaginationBar
          v-if="total > 0 && (!loading || users.length > 0)"
          :total="total"
          :limit="PAGE_SIZE"
          :offset="offset"
          :disabled="loading || refreshing"
          @change="handlePageChange"
        />
      </section>
    </template>

    <!-- Create user drawer -->
    <SlideOver
      :open="createOpen"
      eyebrow="新建账号"
      title="创建用户"
      description="为新成员创建平台账号并分配初始角色。保存后账号即时可用，初始密码不会再次显示。"
      @close="requestCloseCreate"
    >
      <form id="create-user-form" class="form-stack" novalidate @submit.prevent="handleCreateSubmit">
        <div v-if="createError !== null" class="alert alert--danger" role="alert" data-testid="create-user-error">
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">创建用户失败</p>
            <p>{{ createError.message }}</p>
            <p v-if="createErrorHint !== ''" class="alert__hint">{{ createErrorHint }}</p>
            <p v-if="createError.requestId !== ''" class="alert__meta">
              错误代码：{{ createError.code }} · 请求编号：{{ createError.requestId }}
            </p>
          </div>
        </div>

        <div class="field">
          <label class="field__label" for="create-email">
            邮箱
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <div class="field__control">
            <Mail :size="16" class="field__icon" aria-hidden="true" />
            <input
              id="create-email"
              v-model="createForm.email"
              class="input input--with-icon"
              :class="{ 'input--invalid': createShownErrors.email !== undefined }"
              type="email"
              name="email"
              inputmode="email"
              autocomplete="off"
              autocapitalize="none"
              spellcheck="false"
              placeholder="name@example.com"
              :disabled="createSaving"
              :aria-invalid="createShownErrors.email !== undefined"
              :aria-describedby="createShownErrors.email !== undefined ? 'create-email-error' : 'create-email-hint'"
              data-testid="create-email"
              @blur="createTouched.email = true"
              @input="clearCreateServerError"
            />
          </div>
          <p v-if="createShownErrors.email !== undefined" id="create-email-error" class="field__error" role="alert">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ createShownErrors.email }}
          </p>
          <p v-else id="create-email-hint" class="field__hint">将作为登录账号，保存时统一转为小写。</p>
        </div>

        <div class="field">
          <label class="field__label" for="create-display-name">
            显示名
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <div class="field__control">
            <UserRound :size="16" class="field__icon" aria-hidden="true" />
            <input
              id="create-display-name"
              v-model="createForm.displayName"
              class="input input--with-icon"
              :class="{ 'input--invalid': createShownErrors.displayName !== undefined }"
              type="text"
              name="displayName"
              autocomplete="off"
              maxlength="80"
              placeholder="例如：运营管理员"
              :disabled="createSaving"
              :aria-invalid="createShownErrors.displayName !== undefined"
              :aria-describedby="createShownErrors.displayName !== undefined ? 'create-display-name-error' : 'create-display-name-hint'"
              data-testid="create-display-name"
              @blur="createTouched.displayName = true"
              @input="clearCreateServerError"
            />
          </div>
          <p
            v-if="createShownErrors.displayName !== undefined"
            id="create-display-name-error"
            class="field__error"
            role="alert"
          >
            <CircleAlert :size="13" aria-hidden="true" />
            {{ createShownErrors.displayName }}
          </p>
          <p v-else id="create-display-name-hint" class="field__hint">1–80 个字符，用于后台显示与操作留痕。</p>
        </div>

        <div class="field">
          <div class="field__label-row">
            <label class="field__label" for="create-password">
              初始密码
              <span class="field__required" aria-hidden="true">*</span>
            </label>
            <span class="field__hint">创建后无法再次查看</span>
          </div>
          <div class="field__control">
            <KeyRound :size="16" class="field__icon" aria-hidden="true" />
            <input
              id="create-password"
              v-model="createForm.password"
              class="input input--with-icon input--with-action"
              :class="{ 'input--invalid': createShownErrors.password !== undefined }"
              :type="passwordVisible ? 'text' : 'password'"
              name="password"
              autocomplete="new-password"
              placeholder="设置初始密码"
              :disabled="createSaving"
              :aria-invalid="createShownErrors.password !== undefined"
              :aria-describedby="createShownErrors.password !== undefined ? 'create-password-error' : 'password-rules'"
              data-testid="create-password"
              @blur="createTouched.password = true"
              @input="clearCreateServerError"
            />
            <button
              type="button"
              class="field__action"
              :aria-label="passwordVisible ? '隐藏密码' : '显示密码'"
              :aria-pressed="passwordVisible"
              @click="passwordVisible = !passwordVisible"
            >
              <EyeOff v-if="passwordVisible" :size="16" aria-hidden="true" />
              <Eye v-else :size="16" aria-hidden="true" />
            </button>
          </div>
          <p v-if="createShownErrors.password !== undefined" id="create-password-error" class="field__error" role="alert">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ createShownErrors.password }}
          </p>
          <div id="password-rules" class="password-rules">
            <p class="password-rules__title">密码规则</p>
            <ul class="password-rules__list">
              <li v-for="rule in passwordRuleStates" :key="rule.key" :class="{ 'is-met': rule.met }">
                <CircleCheck v-if="rule.met" :size="14" aria-hidden="true" />
                <CircleX v-else :size="14" aria-hidden="true" />
                <span>{{ rule.label }}</span>
                <span class="sr-only">{{ rule.met ? '（已满足）' : '（未满足）' }}</span>
              </li>
            </ul>
          </div>
        </div>

        <div class="field">
          <div class="field__label-row">
            <span class="field__label">
              初始角色
              <span class="field__required" aria-hidden="true">*</span>
            </span>
            <span class="field__hint">至少选择一个角色</span>
          </div>
          <div v-if="rolesLoading" class="role-loading" aria-hidden="true">
            <span class="skeleton skeleton--row"></span>
            <span class="skeleton skeleton--row"></span>
          </div>
          <div v-else-if="rolesError !== null" class="alert alert--warning" role="alert">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">角色目录加载失败</p>
              <p>{{ rolesError.message }}</p>
              <p v-if="rolesError.requestId !== ''" class="alert__meta">请求编号：{{ rolesError.requestId }}</p>
            </div>
            <button type="button" class="btn btn--secondary btn--sm" @click="loadRoles">
              <RefreshCw :size="14" aria-hidden="true" />
              重试
            </button>
          </div>
          <StatePanel
            v-else-if="roles.length === 0"
            compact
            title="暂无可分配的角色"
            description="角色目录为空，无法创建用户。请联系系统管理员检查内置角色数据。"
          />
          <RoleCheckList v-else v-model="createForm.roleCodes" :roles="roles" :disabled="createSaving" />
          <p v-if="createShownErrors.roleCodes !== undefined" class="field__error" role="alert">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ createShownErrors.roleCodes }}
          </p>
        </div>
      </form>

      <template #footer>
        <button type="button" class="btn btn--secondary" :disabled="createSaving" @click="requestCloseCreate">
          取消
        </button>
        <button
          type="submit"
          form="create-user-form"
          class="btn btn--primary"
          :disabled="createSaving || rolesLoading || rolesError !== null || roles.length === 0"
          data-testid="create-user-submit"
        >
          <LoaderCircle v-if="createSaving" :size="16" class="spin" aria-hidden="true" />
          <UserPlus v-else :size="16" aria-hidden="true" />
          {{ createSaving ? '正在创建…' : '创建用户' }}
        </button>
      </template>
    </SlideOver>

    <!-- Edit roles drawer -->
    <SlideOver
      :open="editOpen"
      eyebrow="角色授权"
      title="调整用户角色"
      :description="editUser !== null ? `${editUser.displayName} · ${editUser.email}` : undefined"
      @close="requestCloseEdit"
    >
      <div v-if="editUser !== null" class="form-stack">
        <div class="edit-summary">
          <span class="user-avatar" aria-hidden="true">{{ initials(editUser.displayName) }}</span>
          <div class="edit-summary__copy">
            <p class="edit-summary__name">
              {{ editUser.displayName }}
              <span v-if="editUser.id === authState.user?.id" class="self-tag">当前账号</span>
            </p>
            <p class="edit-summary__meta">
              {{ editUser.email }} · 当前角色：{{ editUser.roles.map((role) => role.name).join('、') || '未分配' }}
            </p>
          </div>
        </div>

        <div v-if="editUser.id === authState.user?.id" class="alert alert--info" role="note">
          <Info :size="17" aria-hidden="true" />
          <div class="alert__body">
            你正在调整自己的角色。保存后当前会话的权限会立即刷新；系统会阻止移除最后一个有效的超级管理员。
          </div>
        </div>

        <div
          v-if="editError !== null"
          class="alert alert--danger"
          role="alert"
          data-testid="edit-roles-error"
        >
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">{{ editErrorTitle }}</p>
            <p>{{ editError.message }}</p>
            <p v-if="editErrorHint !== ''" class="alert__hint">{{ editErrorHint }}</p>
            <p v-if="editError.requestId !== ''" class="alert__meta">
              错误代码：{{ editError.code }} · 请求编号：{{ editError.requestId }}
            </p>
          </div>
        </div>

        <div class="field">
          <div class="field__label-row">
            <span class="field__label">
              分配角色
              <span class="field__required" aria-hidden="true">*</span>
            </span>
            <span class="field__hint">至少选择一个角色</span>
          </div>
          <div v-if="rolesLoading" class="role-loading" aria-hidden="true">
            <span class="skeleton skeleton--row"></span>
            <span class="skeleton skeleton--row"></span>
          </div>
          <div v-else-if="rolesError !== null" class="alert alert--warning" role="alert">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">角色目录加载失败</p>
              <p>{{ rolesError.message }}</p>
              <p v-if="rolesError.requestId !== ''" class="alert__meta">请求编号：{{ rolesError.requestId }}</p>
            </div>
            <button type="button" class="btn btn--secondary btn--sm" @click="loadRoles">
              <RefreshCw :size="14" aria-hidden="true" />
              重试
            </button>
          </div>
          <StatePanel
            v-else-if="roles.length === 0"
            compact
            title="暂无可分配的角色"
            description="角色目录为空，无法调整角色。请联系系统管理员检查内置角色数据。"
          />
          <RoleCheckList v-else v-model="editRoleCodes" :roles="roles" :disabled="editSaving" />
          <p v-if="editAttempted && editRoleProblem !== undefined" class="field__error" role="alert">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ editRoleProblem }}
          </p>
          <p v-else class="field__hint">
            角色保存后即时生效。移除管理角色会同时撤销对应的后台访问权限。
          </p>
        </div>
      </div>

      <template #footer>
        <button type="button" class="btn btn--secondary" :disabled="editSaving" @click="requestCloseEdit">
          取消
        </button>
        <button
          type="button"
          class="btn btn--primary"
          :disabled="editSaving || !rolesReady"
          data-testid="edit-roles-save"
          @click="handleSaveRoles"
        >
          <LoaderCircle v-if="editSaving" :size="16" class="spin" aria-hidden="true" />
          <SlidersHorizontal v-else :size="16" aria-hidden="true" />
          {{ editSaving ? '正在保存…' : '保存角色' }}
        </button>
      </template>
    </SlideOver>
  </div>
</template>

<style scoped>
.error-ref {
  color: #7c8d9c;
  font-family: var(--font-mono);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}

.stale-alert {
  align-items: center;
  margin-bottom: 16px;
}

.stale-alert .alert__body {
  flex: 1;
}

.users-panel {
  overflow: hidden;
}

.users-table {
  min-width: 880px;
}

.table-wrap.is-loading {
  opacity: 0.55;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.empty-cell {
  padding: 18px 20px !important;
  background: #ffffff;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 176px;
}

.user-avatar {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  color: #2c536e;
  font-size: 12.5px;
  font-weight: 700;
  background: #eef4f7;
  border: 1px solid #dee8ee;
  border-radius: 5px;
}

.user-cell__copy {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.user-cell__name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: #16293b;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
}

.user-cell__id {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.45;
}

.self-tag {
  display: inline-flex;
  align-items: center;
  padding: 1px 5px;
  color: #1f6f66;
  font-size: 10px;
  font-weight: 600;
  line-height: 1.5;
  white-space: nowrap;
  background: #e9f6f3;
  border: 1px solid #c9e9e3;
  border-radius: 3px;
}

.user-email {
  display: inline-block;
  max-width: 250px;
  overflow-wrap: anywhere;
  color: #33495c;
  font-size: 12.5px;
}

.role-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 130px;
}

.muted {
  color: #8a9aa8;
  font-size: 12px;
}

.date-text {
  color: #4e6274;
  font-size: 12.5px;
}

.nowrap {
  white-space: nowrap;
}

.col-actions {
  width: 116px;
  text-align: right !important;
}

.skeleton--cell {
  display: block;
  width: 84%;
  height: 13px;
}

.skeleton--cell-lg {
  width: 70%;
  height: 30px;
}

.skeleton--cell-sm {
  width: 54px;
}

.skeleton--cell-md {
  width: 100px;
}

.form-stack {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.password-rules {
  padding: 10px 12px;
  margin-top: 2px;
  background: #f7f9fb;
  border: 1px solid #e4eaef;
  border-radius: 5px;
}

.password-rules__title {
  margin-bottom: 6px;
  color: #4e6274;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.password-rules__list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 5px 12px;
  padding: 0;
  margin: 0;
  list-style: none;
}

.password-rules__list li {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  color: #7a8b9b;
  font-size: 11.5px;
  line-height: 1.55;
}

.password-rules__list li :deep(svg) {
  flex: 0 0 auto;
  margin-top: 2px;
  color: #b48787;
}

.password-rules__list li.is-met {
  color: #1c684a;
}

.password-rules__list li.is-met :deep(svg) {
  color: #2f9d6f;
}

.role-loading {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.edit-summary {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 12px;
  background: #f8fafb;
  border: 1px solid #e6ecf1;
  border-radius: 5px;
}

.edit-summary__copy {
  min-width: 0;
}

.edit-summary__name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: #16293b;
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.5;
}

.edit-summary__meta {
  margin-top: 2px;
  color: #6b7e8f;
  font-size: 12px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.alert__hint {
  margin-top: 4px;
  font-weight: 600;
}

@media (max-width: 640px) {
  .password-rules__list {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
