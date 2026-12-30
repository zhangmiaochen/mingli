<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { BackgroundTask } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'
import {
  ChevronRight,
  CircleAlert,
  CircleCheck,
  ListChecks,
  LoaderCircle,
  RefreshCw,
  Send,
  ShieldCheck,
  SquareTerminal,
  TriangleAlert,
  X,
} from 'lucide-vue-next'

import { adminApi, TASK_PAGE_SIZE } from '../api/admin'
import { toApiError, type ApiError } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import PaginationBar from '../components/PaginationBar.vue'
import SlideOver from '../components/SlideOver.vue'
import StatePanel from '../components/StatePanel.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { formatClock, formatDateTime, formatNumber, shortId } from '../lib/format'
import { hasPermission } from '../lib/permissions'
import {
  ECHO_MESSAGE_MAX,
  TASK_REFRESH_INTERVAL_MS,
  attemptLabel,
  buildEchoInput,
  createIdempotencyKey,
  echoMessageLength,
  stringifyTaskJson,
  taskPayloadPreview,
  taskResultPreview,
  taskStatusMeta,
  taskSubmitErrorHint,
  taskTypeLabel,
  validateEchoMessage,
  type TaskStatusMeta,
} from '../lib/tasks'
import { authState } from '../stores/auth'
import { pushToast } from '../stores/toast'

const PAGE_SIZE = TASK_PAGE_SIZE
const REFRESH_SECONDS = TASK_REFRESH_INTERVAL_MS / 1000

const canRead = computed(() => hasPermission(authState.user?.permissions, adminPermissions.tasksRead))
const canSubmit = computed(() =>
  hasPermission(authState.user?.permissions, adminPermissions.systemManage),
)

// ---------------------------------------------------------------- list state
const tasks = ref<BackgroundTask[]>([])
const total = ref(0)
const offset = ref(0)
const loading = ref(true)
const refreshing = ref(false)
const loadError = ref<ApiError | null>(null)
const pollError = ref<ApiError | null>(null)
const lastSuccessAt = ref<Date | null>(null)
const highlightId = ref<string | null>(null)

// ------------------------------------------------------------ echo task state
const echoMessage = ref('')
const echoAttempted = ref(false)
const echoSubmitting = ref(false)
const echoError = ref<ApiError | null>(null)
const submittedTask = ref<BackgroundTask | null>(null)
let idempotencyKey: string | null = null

// --------------------------------------------------------------- detail state
const detailOpen = ref(false)
const detailTask = ref<BackgroundTask | null>(null)

// ---------------------------------------------------------------- timer state
let refreshTimer: ReturnType<typeof setInterval> | null = null
let inFlight = false
let disposed = false

interface TaskRow {
  task: BackgroundTask
  status: TaskStatusMeta
  payload: string
  result: string
  hasResult: boolean
  attempts: string
  created: string
}

const taskRows = computed<TaskRow[]>(() =>
  tasks.value.map((task) => ({
    task,
    status: taskStatusMeta(task.status),
    payload: taskPayloadPreview(task),
    result: taskResultPreview(task),
    hasResult: task.result !== null,
    attempts: attemptLabel(task),
    created: formatDateTime(task.createdAt),
  })),
)

const echoLength = computed(() => echoMessageLength(echoMessage.value))
const isOverLimit = computed(() => echoLength.value > ECHO_MESSAGE_MAX)
const echoProblem = computed(() => validateEchoMessage(echoMessage.value))
const echoErrorHint = computed(() =>
  echoError.value === null ? '' : taskSubmitErrorHint(echoError.value),
)
const latestSubmittedTask = computed<BackgroundTask | null>(() => {
  if (submittedTask.value === null) return null
  return tasks.value.find((task) => task.id === submittedTask.value?.id) ?? submittedTask.value
})
const latestSubmittedStatus = computed<TaskStatusMeta | null>(() =>
  latestSubmittedTask.value === null ? null : taskStatusMeta(latestSubmittedTask.value.status),
)

const lastUpdatedText = computed(() => formatClock(lastSuccessAt.value))
const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看任务的权限' : '任务列表加载失败',
)
const loadErrorDescription = computed(() => {
  if (loadError.value?.status === 403) {
    return '当前账号缺少 admin.tasks.read 权限，无法读取任务队列。请联系超级管理员分配相应角色。'
  }
  return `${loadError.value?.message ?? '加载失败，请稍后重试。'} 系统每 ${REFRESH_SECONDS} 秒会自动重试。`
})

type LoadMode = 'initial' | 'manual' | 'poll'

async function load(mode: LoadMode): Promise<void> {
  if (!canRead.value || inFlight) return
  inFlight = true
  const hasRows = tasks.value.length > 0
  if (mode === 'initial' || (mode === 'manual' && !hasRows)) loading.value = true
  if (mode === 'manual') refreshing.value = true
  if (mode !== 'poll') {
    loadError.value = null
    pollError.value = null
  }
  try {
    let response = await adminApi.tasks({ limit: PAGE_SIZE, offset: offset.value })
    // If the queue shrank while the operator was on a later page, clamp to the last page.
    if (response.items.length === 0 && response.total > 0 && offset.value > 0) {
      const lastOffset = Math.max(0, Math.floor((response.total - 1) / PAGE_SIZE) * PAGE_SIZE)
      offset.value = lastOffset
      response = await adminApi.tasks({ limit: PAGE_SIZE, offset: lastOffset })
    }
    if (disposed) return
    tasks.value = response.items
    total.value = response.total
    lastSuccessAt.value = new Date()
    loadError.value = null
    pollError.value = null
    if (submittedTask.value !== null) {
      const updatedSubmitted = response.items.find((task) => task.id === submittedTask.value?.id)
      if (updatedSubmitted !== undefined) submittedTask.value = updatedSubmitted
    }
    if (detailTask.value !== null) {
      const updatedDetail = response.items.find((task) => task.id === detailTask.value?.id)
      if (updatedDetail !== undefined) detailTask.value = updatedDetail
    }
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    // A 401 is handled globally: the auth store clears the session and returns to login.
    if (apiError.status === 401) return
    if (mode === 'poll' || tasks.value.length > 0) pollError.value = apiError
    else loadError.value = apiError
  } finally {
    inFlight = false
    if (!disposed) {
      loading.value = false
      refreshing.value = false
    }
  }
}

function startTimer(): void {
  stopTimer()
  if (!canRead.value) return
  refreshTimer = setInterval(() => {
    void load('poll')
  }, TASK_REFRESH_INTERVAL_MS)
}

function stopTimer(): void {
  if (refreshTimer !== null) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
}

function handlePageChange(nextOffset: number): void {
  if (loading.value || refreshing.value) return
  offset.value = nextOffset
  tasks.value = []
  void load('initial')
}

async function refreshNow(): Promise<void> {
  if (refreshing.value || loading.value) return
  await load('manual')
}

// --------------------------------------------------------------- echo submit
watch(echoMessage, () => {
  // A new message composition needs a new idempotency key; retries keep the old one.
  idempotencyKey = null
  echoError.value = null
})

async function handleSubmitEcho(): Promise<void> {
  if (echoSubmitting.value || !canSubmit.value) return
  echoAttempted.value = true
  echoError.value = null
  if (echoProblem.value !== undefined) return
  if (idempotencyKey === null) idempotencyKey = createIdempotencyKey()
  const input = buildEchoInput(echoMessage.value)
  echoSubmitting.value = true
  try {
    const task = await adminApi.enqueueEcho(input, idempotencyKey)
    submittedTask.value = task
    highlightId.value = task.id
    echoMessage.value = ''
    echoAttempted.value = false
    idempotencyKey = null
    pushToast({
      tone: 'success',
      title: '验证任务已提交',
      message: `system.echo 已入队（任务 ${shortId(task.id, 10)}），列表会自动刷新显示最新状态。`,
    })
    if (canRead.value) {
      offset.value = 0
      await load('manual')
    }
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) echoError.value = apiError
  } finally {
    echoSubmitting.value = false
  }
}

function openDetail(task: BackgroundTask): void {
  detailTask.value = task
  detailOpen.value = true
}

onMounted(() => {
  if (!canRead.value) {
    loading.value = false
    return
  }
  void load('initial')
  startTimer()
})

onBeforeUnmount(() => {
  disposed = true
  stopTimer()
})
</script>

<template>
  <div class="tasks-page">
    <PageHeader
      eyebrow="异步任务"
      title="任务队列"
      description="查看后台任务的执行状态与错误信息，并提交 system.echo 验证任务，确认「API 入队 → 工作进程消费 → 结果回写」链路正常。"
    >
      <template #actions>
        <template v-if="canRead">
          <span class="live-indicator">
            <span class="live-dot" aria-hidden="true"></span>
            每 {{ REFRESH_SECONDS }} 秒自动刷新 · 最后更新 {{ lastUpdatedText }}
          </span>
          <button
            type="button"
            class="btn btn--secondary"
            :disabled="loading || refreshing"
            data-testid="tasks-refresh"
            @click="refreshNow"
          >
            <RefreshCw :size="16" :class="{ spin: loading || refreshing }" aria-hidden="true" />
            {{ refreshing ? '刷新中…' : '立即刷新' }}
          </button>
        </template>
      </template>
    </PageHeader>

    <div class="hint-bar">
      <ShieldCheck :size="15" aria-hidden="true" />
      <p v-if="canSubmit">
        任务列表每 {{ REFRESH_SECONDS }} 秒自动刷新，离开页面即停止。提交验证任务需要 <code>admin.system.manage</code> 权限，并携带幂等键与 CSRF 校验。
      </p>
      <p v-else>
        当前账号仅可查看任务队列；提交验证任务需要 <code>admin.system.manage</code> 权限。
      </p>
    </div>

    <StatePanel
      v-if="!canRead"
      tone="warning"
      title="没有查看任务的权限"
      description="需要 admin.tasks.read 权限才能查看任务队列。请联系超级管理员为你的账号授予相应角色。"
    />

    <template v-else>
      <!-- Echo verification form -->
      <section v-if="canSubmit" class="panel echo-panel">
        <div class="panel__header">
          <div>
            <div class="echo-panel__title-row">
              <h2 class="panel__title">
                <SquareTerminal :size="17" aria-hidden="true" />
                提交验证任务
              </h2>
              <code class="type-chip">system.echo</code>
            </div>
            <p class="panel__subtitle">
              向队列提交一条回显任务，验证入队、消费与结果回写链路。R0 仅支持 system.echo 类型。
            </p>
          </div>
        </div>
        <div class="echo-body">
          <form class="echo-form" novalidate @submit.prevent="handleSubmitEcho">
            <div class="field">
              <div class="field__label-row">
                <label class="field__label" for="echo-message">
                  回显消息
                  <span class="field__required" aria-hidden="true">*</span>
                </label>
                <span
                  class="echo-counter"
                  :class="{ 'is-over': isOverLimit }"
                  data-testid="echo-counter"
                >
                  {{ echoLength }} / {{ ECHO_MESSAGE_MAX }}
                </span>
              </div>
              <textarea
                id="echo-message"
                v-model="echoMessage"
                class="textarea echo-textarea"
                :class="{ 'input--invalid': (echoAttempted && echoProblem !== undefined) || isOverLimit }"
                rows="3"
                placeholder="输入 1–500 个字符，例如：R0 echo 连通性验证"
                :disabled="echoSubmitting"
                :aria-invalid="(echoAttempted && echoProblem !== undefined) || isOverLimit"
                aria-describedby="echo-hint"
                data-testid="echo-message"
              ></textarea>
              <p id="echo-hint" class="field__hint">
                首尾空白会被去除；消息将原样回显，并在结果中标记 verified。
              </p>
              <p
                v-if="echoAttempted && echoProblem !== undefined"
                class="field__error"
                role="alert"
                data-testid="echo-validation-error"
              >
                <CircleAlert :size="13" aria-hidden="true" />
                {{ echoProblem }}
              </p>
            </div>
            <div class="echo-actions">
              <button
                type="submit"
                class="btn btn--primary"
                :disabled="echoSubmitting"
                data-testid="echo-submit"
              >
                <LoaderCircle v-if="echoSubmitting" :size="16" class="spin" aria-hidden="true" />
                <Send v-else :size="16" aria-hidden="true" />
                {{ echoSubmitting ? '正在提交…' : '提交验证任务' }}
              </button>
              <span class="echo-actions__hint">提交时携带幂等键，重复点击或网络重试不会重复入队。</span>
            </div>
          </form>

          <div v-if="echoError !== null" class="alert alert--danger" role="alert" data-testid="echo-error">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">验证任务提交失败</p>
              <p>{{ echoError.message }}</p>
              <p v-if="echoErrorHint !== ''" class="alert__hint">{{ echoErrorHint }}</p>
              <p v-if="echoError.requestId !== ''" class="alert__meta">
                错误代码：{{ echoError.code }} · 请求编号：{{ echoError.requestId }}
              </p>
            </div>
          </div>

          <div
            v-if="latestSubmittedTask !== null && latestSubmittedStatus !== null"
            class="echo-success"
            role="status"
            data-testid="echo-success"
          >
            <CircleCheck :size="18" class="echo-success__icon" aria-hidden="true" />
            <div class="echo-success__body">
              <p class="echo-success__title">验证任务已提交，正在跟踪执行状态</p>
              <p class="echo-success__meta">
                任务
                <code :title="latestSubmittedTask.id">{{ shortId(latestSubmittedTask.id, 14) }}</code>
                <span>·</span>
                <span>状态</span>
                <StatusBadge :tone="latestSubmittedStatus.tone">
                  {{ latestSubmittedStatus.label }}
                </StatusBadge>
                <span>·</span>
                <span>尝试 {{ attemptLabel(latestSubmittedTask) }}</span>
              </p>
              <p class="echo-success__message">消息：{{ taskPayloadPreview(latestSubmittedTask) }}</p>
              <p v-if="latestSubmittedTask.status === 'succeeded'" class="echo-success__result">
                回显结果：{{ taskResultPreview(latestSubmittedTask) }}（verified）
              </p>
            </div>
            <button
              type="button"
              class="icon-btn"
              aria-label="关闭提交结果提示"
              @click="submittedTask = null"
            >
              <X :size="16" aria-hidden="true" />
            </button>
          </div>
        </div>
      </section>

      <section class="panel tasks-panel">
        <div class="panel__header">
          <div>
            <h2 class="panel__title">
              <ListChecks :size="17" aria-hidden="true" />
              任务列表
            </h2>
            <p class="panel__subtitle">
              共 {{ formatNumber(total) }} 条任务，按创建时间倒序排列。点击「详情」查看完整 Payload / Result。
            </p>
          </div>
          <span v-if="lastSuccessAt !== null" class="panel-updated">
            最后更新 {{ lastUpdatedText }}
          </span>
        </div>

        <div
          v-if="pollError !== null && tasks.length > 0"
          class="alert alert--warning poll-alert"
          role="status"
          data-testid="tasks-poll-error"
        >
          <TriangleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">自动刷新失败：{{ pollError.message }}</p>
            <p>
              系统将在 {{ REFRESH_SECONDS }} 秒后自动重试，当前展示的是上一次成功加载的数据。
              <span v-if="pollError.requestId !== ''" class="alert__meta-inline">
                请求编号：{{ pollError.requestId }}
              </span>
            </p>
          </div>
          <button type="button" class="btn btn--secondary btn--sm" @click="refreshNow">
            <RefreshCw :size="14" aria-hidden="true" />
            立即重试
          </button>
        </div>

        <StatePanel
          v-if="loadError !== null && tasks.length === 0 && !loading"
          :tone="loadError.status === 403 ? 'warning' : 'danger'"
          :title="loadErrorTitle"
          :description="loadErrorDescription"
        >
          <button
            v-if="loadError.status !== 403"
            type="button"
            class="btn btn--primary"
            @click="load('manual')"
          >
            <RefreshCw :size="16" aria-hidden="true" />
            重新加载
          </button>
          <span v-if="loadError.requestId !== ''" class="error-ref">
            请求编号：{{ loadError.requestId }}
          </span>
        </StatePanel>

        <template v-else>
          <div
            class="table-wrap"
            :class="{ 'is-loading': loading || refreshing }"
            :aria-busy="loading || refreshing"
          >
            <table class="data-table tasks-table">
              <thead>
                <tr>
                  <th>任务</th>
                  <th>状态</th>
                  <th>尝试次数</th>
                  <th>Payload</th>
                  <th>Result</th>
                  <th>错误</th>
                  <th>创建时间</th>
                  <th class="col-actions">操作</th>
                </tr>
              </thead>
              <tbody v-if="loading && tasks.length === 0">
                <tr v-for="n in 5" :key="n" class="skeleton-row" aria-hidden="true">
                  <td><span class="skeleton skeleton--cell skeleton--cell-lg"></span></td>
                  <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                  <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                  <td><span class="skeleton skeleton--cell"></span></td>
                  <td><span class="skeleton skeleton--cell"></span></td>
                  <td><span class="skeleton skeleton--cell"></span></td>
                  <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                  <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                </tr>
              </tbody>
              <tbody v-else-if="tasks.length === 0">
                <tr>
                  <td colspan="8" class="empty-cell">
                    <StatePanel
                      compact
                      :icon="ListChecks"
                      title="暂无后台任务"
                      :description="canSubmit ? '可在上方提交一条 system.echo 验证任务，观察入队、执行与结果回写的完整链路。' : '当前队列为空。新任务提交后会自动出现在这里。'"
                    />
                  </td>
                </tr>
              </tbody>
              <tbody v-else>
                <tr
                  v-for="row in taskRows"
                  :key="row.task.id"
                  :class="{ 'is-highlight': row.task.id === highlightId }"
                  :data-task-id="row.task.id"
                >
                  <td>
                    <span class="task-type">{{ taskTypeLabel(row.task.type) }}</span>
                    <code class="task-code">{{ row.task.type }}</code>
                    <code class="task-id" :title="row.task.id">#{{ shortId(row.task.id, 10) }}</code>
                  </td>
                  <td>
                    <StatusBadge :tone="row.status.tone">{{ row.status.label }}</StatusBadge>
                  </td>
                  <td>
                    <span class="attempts-value">{{ row.attempts }}</span>
                  </td>
                  <td>
                    <span class="cell-clamp" :title="row.payload">{{ row.payload }}</span>
                  </td>
                  <td>
                    <span v-if="row.hasResult" class="cell-clamp cell-result" :title="row.result">
                      {{ row.result }}
                    </span>
                    <span v-else class="cell-empty">—</span>
                  </td>
                  <td>
                    <span
                      v-if="row.task.lastError !== ''"
                      class="cell-clamp task-error"
                      :title="row.task.lastError"
                    >
                      {{ row.task.lastError }}
                    </span>
                    <span v-else class="cell-empty">—</span>
                  </td>
                  <td>
                    <span class="task-created">{{ row.created }}</span>
                  </td>
                  <td class="col-actions">
                    <button
                      type="button"
                      class="btn btn--ghost btn--sm row-action"
                      :data-testid="`task-detail-${row.task.id}`"
                      @click="openDetail(row.task)"
                    >
                      详情
                      <ChevronRight :size="14" aria-hidden="true" />
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <PaginationBar
            v-if="total > 0 && (!loading || tasks.length > 0)"
            :total="total"
            :limit="PAGE_SIZE"
            :offset="offset"
            :disabled="loading || refreshing"
            @change="handlePageChange"
          />
        </template>
      </section>
    </template>

    <!-- Task detail drawer -->
    <SlideOver
      :open="detailOpen"
      size="lg"
      eyebrow="异步任务"
      title="任务详情"
      :description="detailTask !== null ? `${detailTask.type} · ${detailTask.id}` : undefined"
      @close="detailOpen = false"
    >
      <div v-if="detailTask !== null" class="task-detail">
        <div class="detail-head">
          <div class="detail-head__status">
            <StatusBadge :tone="taskStatusMeta(detailTask.status).tone">
              {{ taskStatusMeta(detailTask.status).label }}
            </StatusBadge>
            <span class="detail-head__desc">{{ taskStatusMeta(detailTask.status).description }}</span>
          </div>
          <p class="detail-head__type">
            {{ taskTypeLabel(detailTask.type) }}
            <code>{{ detailTask.type }}</code>
          </p>
        </div>

        <dl class="detail-grid">
          <div class="detail-grid__wide">
            <dt>任务 ID</dt>
            <dd><code class="detail-code">{{ detailTask.id }}</code></dd>
          </div>
          <div>
            <dt>尝试次数</dt>
            <dd>{{ attemptLabel(detailTask) }} <span class="detail-muted">attempts / maxAttempts</span></dd>
          </div>
          <div>
            <dt>所属管理员</dt>
            <dd><code class="detail-code">{{ detailTask.ownerUserId ?? '—' }}</code></dd>
          </div>
          <div>
            <dt>创建时间</dt>
            <dd>{{ formatDateTime(detailTask.createdAt) }}</dd>
          </div>
          <div>
            <dt>更新时间</dt>
            <dd>{{ formatDateTime(detailTask.updatedAt) }}</dd>
          </div>
          <div>
            <dt>完成时间</dt>
            <dd>
              {{ detailTask.completedAt !== null ? formatDateTime(detailTask.completedAt) : '尚未完成' }}
            </dd>
          </div>
        </dl>

        <section class="detail-section">
          <h3>Payload</h3>
          <pre class="code-block">{{ stringifyTaskJson(detailTask.payload) }}</pre>
        </section>

        <section class="detail-section">
          <h3>Result</h3>
          <pre v-if="detailTask.result !== null" class="code-block">{{ stringifyTaskJson(detailTask.result) }}</pre>
          <p v-else class="detail-empty">
            {{ detailTask.status === 'failed' ? '任务执行失败，没有产生结果。' : '任务尚未产生结果，列表会自动刷新最新状态。' }}
          </p>
        </section>

        <section v-if="detailTask.lastError !== ''" class="detail-section">
          <h3 class="detail-section__danger">最后错误</h3>
          <pre class="code-block code-block--error">{{ detailTask.lastError }}</pre>
        </section>
      </div>
      <template #footer>
        <button type="button" class="btn btn--secondary" @click="detailOpen = false">关闭</button>
      </template>
    </SlideOver>
  </div>
</template>

<style scoped>
.live-indicator {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: #64788a;
  font-size: 12px;
  white-space: nowrap;
}

.live-dot {
  width: 7px;
  height: 7px;
  background: #2a9d8f;
  border-radius: 50%;
  box-shadow: 0 0 0 0 rgba(42, 157, 143, 0.4);
  animation: live-pulse 2.2s ease-out infinite;
}

@keyframes live-pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(42, 157, 143, 0.4);
  }
  70% {
    box-shadow: 0 0 0 6px rgba(42, 157, 143, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(42, 157, 143, 0);
  }
}

.panel-updated {
  color: #8092a1;
  font-size: 11.5px;
  white-space: nowrap;
}

.error-ref {
  color: #7c8d9c;
  font-family: var(--font-mono);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}

.echo-panel {
  margin-bottom: 16px;
}

.echo-panel__title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.type-chip {
  padding: 1px 6px;
  color: #1f6f66;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 500;
  background: #eef8f6;
  border: 1px solid #d2ebe7;
  border-radius: 3px;
}

.echo-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 20px 20px;
}

.echo-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.echo-textarea {
  min-height: 86px;
  resize: vertical;
  line-height: 1.7;
}

.echo-counter {
  color: #6b7e8f;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.echo-counter.is-over {
  color: #b23c3c;
  font-weight: 700;
}

.echo-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.echo-actions__hint {
  color: #7d8f9e;
  font-size: 11.5px;
  line-height: 1.6;
}

.echo-success {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 12px 12px 14px;
  color: #2e5847;
  background: #edf8f2;
  border: 1px solid #c2e5d2;
  border-radius: 5px;
}

.echo-success__icon {
  flex: 0 0 auto;
  margin-top: 2px;
  color: #2f9d6f;
}

.echo-success__body {
  flex: 1;
  min-width: 0;
}

.echo-success__title {
  color: #1a5f44;
  font-size: 13px;
  font-weight: 700;
  line-height: 1.5;
}

.echo-success__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  color: #456a59;
  font-size: 12px;
  line-height: 1.6;
}

.echo-success__meta code {
  color: #1f5742;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.echo-success__message,
.echo-success__result {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.echo-success__message {
  color: #3f6152;
}

.echo-success__result {
  color: #1a5f44;
  font-weight: 600;
}

.tasks-panel {
  overflow: hidden;
}

.poll-alert {
  align-items: center;
  margin: 14px 16px 0;
}

.poll-alert .alert__body {
  flex: 1;
}

.alert__meta-inline {
  margin-left: 4px;
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.85;
  overflow-wrap: anywhere;
}

.tasks-table {
  min-width: 1120px;
}

.tasks-table td {
  vertical-align: top;
}

.tasks-table td.col-actions {
  padding-top: 9px;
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

.task-type {
  display: block;
  color: #1c3247;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
  white-space: nowrap;
}

.task-code {
  display: block;
  margin-top: 1px;
  color: #7f92a2;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.5;
  white-space: nowrap;
}

.task-id {
  display: block;
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.5;
  white-space: nowrap;
}

.attempts-value {
  color: #2b4053;
  font-family: var(--font-mono);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.cell-clamp {
  display: -webkit-box;
  max-width: 250px;
  overflow: hidden;
  color: #3c5265;
  font-size: 12px;
  line-height: 1.65;
  overflow-wrap: anywhere;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.cell-result {
  color: #2e604c;
}

.cell-empty {
  color: #a3b0bb;
  font-size: 12px;
}

.task-error {
  color: #a13a3a;
}

.task-created {
  color: #4e6274;
  font-size: 12px;
  white-space: nowrap;
}

.col-actions {
  width: 78px;
  text-align: right !important;
}

.row-action {
  margin-left: auto;
  color: #33566f;
}

.is-highlight {
  background: #f3fbf9 !important;
  box-shadow: inset 3px 0 0 #55b8aa;
}

.skeleton--cell {
  display: block;
  width: 84%;
  height: 13px;
}

.skeleton--cell-lg {
  width: 80%;
  height: 34px;
}

.skeleton--cell-sm {
  width: 52px;
}

.skeleton--cell-md {
  width: 92px;
}

.alert__hint {
  margin-top: 4px;
  font-weight: 600;
}

.task-detail {
  display: flex;
  flex-direction: column;
}

.detail-head {
  padding-bottom: 14px;
  margin-bottom: 16px;
  border-bottom: 1px solid #edf1f4;
}

.detail-head__status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.detail-head__desc {
  color: #6b7e8f;
  font-size: 12px;
}

.detail-head__type {
  margin-top: 8px;
  color: #33495c;
  font-size: 12.5px;
  font-weight: 600;
}

.detail-head__type code {
  margin-left: 5px;
  color: #1f6f66;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 500;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px 20px;
  margin: 0 0 20px;
}

.detail-grid__wide {
  grid-column: 1 / -1;
}

.detail-grid dt {
  color: #6b7e8f;
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.03em;
}

.detail-grid dd {
  margin: 4px 0 0;
  color: #263c4f;
  font-size: 12.5px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.detail-code {
  padding: 2px 5px;
  color: #20364b;
  font-family: var(--font-mono);
  font-size: 11.5px;
  word-break: break-all;
  background: #f2f5f8;
  border: 1px solid #e3e9ee;
  border-radius: 3px;
}

.detail-muted {
  color: #8a9aa8;
  font-size: 11px;
}

.detail-section + .detail-section {
  margin-top: 18px;
}

.detail-section h3 {
  margin-bottom: 7px;
  color: #43586b;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.detail-section__danger {
  color: #a13a3a !important;
}

.detail-empty {
  padding: 12px;
  color: #7a8c9c;
  font-size: 12.5px;
  line-height: 1.7;
  background: #f8fafb;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}

.code-block--error {
  color: #ffd9d9;
  background: #2a1a1c;
  border-color: #4a2a2d;
}

@media (max-width: 640px) {
  .echo-body {
    padding: 14px 16px 16px;
  }

  .poll-alert {
    flex-wrap: wrap;
    margin: 12px 12px 0;
  }

  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (prefers-reduced-motion: reduce) {
  .live-dot {
    animation: none;
  }
}
</style>
