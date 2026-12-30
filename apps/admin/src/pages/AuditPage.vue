<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { AuditLog } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'
import {
  ChevronDown,
  ChevronUp,
  CircleAlert,
  Download,
  RefreshCw,
  ScrollText,
  Search,
  ShieldCheck,
  X,
} from 'lucide-vue-next'

import { adminApi, AUDIT_PAGE_SIZE, type AuditLogFilters } from '../api/admin'
import { toApiError, type ApiError } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import PaginationBar from '../components/PaginationBar.vue'
import StatePanel from '../components/StatePanel.vue'
import StatusBadge from '../components/StatusBadge.vue'
import {
  auditActionLabel,
  auditDateRangeToIso,
  auditDetailsCount,
  auditFilterError,
  auditResourceLabel,
  auditResultMeta,
  buildAuditExportUrl,
  hasAuditActionLabel,
  stringifyAuditDetails,
  type BadgeMeta,
} from '../lib/audit'
import { formatClock, formatDateTime, formatNumber, shortId } from '../lib/format'
import { triggerBrowserDownload } from '../lib/download'
import { hasPermission } from '../lib/permissions'
import { authState } from '../stores/auth'
import { pushToast } from '../stores/toast'

const PAGE_SIZE = AUDIT_PAGE_SIZE

const canRead = computed(() => hasPermission(authState.user?.permissions, adminPermissions.auditRead))

const logs = ref<AuditLog[]>([])
const total = ref(0)
const offset = ref(0)
const loading = ref(true)
const refreshing = ref(false)
const error = ref<ApiError | null>(null)
const expandedIds = ref<string[]>([])
const lastLoadedAt = ref<Date | null>(null)

// Draft inputs are separate from appliedFilters: typing must not change the
// query used by pagination until "筛选" is submitted.
const filterAction = ref('')
const filterResource = ref('')
const filterResult = ref('')
const filterActor = ref('')
const filterRequestId = ref('')
const filterFrom = ref('')
const filterTo = ref('')
const appliedFilters = ref<AuditLogFilters>({})
const appliedDateLabels = ref({ from: '', to: '' })
const filterFormError = ref('')

interface AuditRow {
  log: AuditLog
  actionLabel: string
  actionKnown: boolean
  result: BadgeMeta
  resourceLabel: string
  time: string
  detailsJson: string
  hasDetails: boolean
}

const rows = computed<AuditRow[]>(() =>
  logs.value.map((log) => ({
    log,
    actionLabel: auditActionLabel(log.action),
    actionKnown: hasAuditActionLabel(log.action),
    result: auditResultMeta(log.result),
    resourceLabel: auditResourceLabel(log.resourceType),
    time: formatDateTime(log.createdAt),
    detailsJson: stringifyAuditDetails(log.details),
    hasDetails: auditDetailsCount(log.details) > 0,
  })),
)

const lastLoadedText = computed(() => formatClock(lastLoadedAt.value))
const hasActiveFilters = computed(() => Object.keys(appliedFilters.value).length > 0)
const filterSummary = computed(() => {
  const filters = appliedFilters.value
  const parts: string[] = []
  if (filters.action !== undefined) parts.push(`动作含“${filters.action}”`)
  if (filters.resourceType !== undefined) parts.push(`资源：${auditResourceLabel(filters.resourceType)}`)
  if (filters.result !== undefined) parts.push(`结果：${auditResultMeta(filters.result).label}`)
  if (filters.actor !== undefined) parts.push(`操作者含“${filters.actor}”`)
  if (filters.requestId !== undefined) parts.push(`请求编号：${filters.requestId}`)
  const dateFrom = appliedDateLabels.value.from
  const dateTo = appliedDateLabels.value.to
  if (dateFrom !== '' && dateTo !== '') parts.push(`日期：${dateFrom} 至 ${dateTo}`)
  else if (dateFrom !== '') parts.push(`日期：${dateFrom} 起`)
  else if (dateTo !== '') parts.push(`日期：至 ${dateTo}`)
  return parts.join('；')
})
const emptyTitle = computed(() =>
  hasActiveFilters.value ? '没有匹配当前筛选条件的审计记录' : '暂无审计记录',
)
const emptyDescription = computed(() =>
  hasActiveFilters.value
    ? '请调整动作代码、资源类型、结果、操作者、请求编号或日期范围后重新筛选。'
    : '登录、用户与角色变更、资料与规则操作、任务提交等关键操作发生后会自动记录在这里。',
)
const errorTitle = computed(() =>
  error.value?.status === 403
    ? '没有查看审计日志的权限'
    : error.value?.status === 422
      ? '筛选条件不正确'
      : '审计日志加载失败',
)
const errorDescription = computed(() => {
  if (error.value?.status === 403) {
    return '当前账号缺少 admin.audit.read 权限，无法读取操作留痕。请联系超级管理员分配相应角色。'
  }
  return error.value?.message ?? '加载失败，请稍后重试。'
})

async function load(
  mode: 'initial' | 'page' | 'filter' | 'refresh',
  targetOffset = offset.value,
): Promise<void> {
  if (!canRead.value) {
    loading.value = false
    return
  }
  if (mode === 'refresh') {
    if (refreshing.value || loading.value) return
    refreshing.value = true
  }
  if (mode === 'page' && (loading.value || refreshing.value)) return
  if (mode === 'page') {
    logs.value = []
    expandedIds.value = []
  }
  if (mode === 'filter') {
    logs.value = []
    expandedIds.value = []
    loading.value = true
  }
  if (mode === 'initial') {
    loading.value = true
    expandedIds.value = []
  }
  offset.value = targetOffset
  error.value = null
  try {
    const response = await adminApi.auditLogs({
      limit: PAGE_SIZE,
      offset: targetOffset,
      ...appliedFilters.value,
    })
    logs.value = response.items
    total.value = response.total
    lastLoadedAt.value = new Date()
  } catch (caught) {
    error.value = toApiError(caught)
    if (logs.value.length === 0) total.value = 0
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function refreshAll(): void {
  void load('refresh', offset.value)
}

function retry(): void {
  void load('initial', offset.value)
}

function handlePageChange(nextOffset: number): void {
  void load('page', nextOffset)
}

function currentFilterValues(): AuditLogFilters {
  const filters: AuditLogFilters = {}
  const action = filterAction.value.trim().toLowerCase()
  if (action !== '') filters.action = action
  if (filterResource.value !== '') filters.resourceType = filterResource.value
  if (filterResult.value !== '') filters.result = filterResult.value
  const actor = filterActor.value.trim()
  if (actor !== '') filters.actor = actor
  const requestId = filterRequestId.value.trim().toLowerCase()
  if (requestId !== '') filters.requestId = requestId
  Object.assign(filters, auditDateRangeToIso(filterFrom.value, filterTo.value))
  return filters
}

function applyFilters(): void {
  if (loading.value || refreshing.value) return
  const invalid = auditFilterError({
    action: filterAction.value,
    actor: filterActor.value,
    requestId: filterRequestId.value,
    from: filterFrom.value,
    to: filterTo.value,
  })
  if (invalid !== '') {
    filterFormError.value = invalid
    return
  }
  filterFormError.value = ''
  appliedDateLabels.value = { from: filterFrom.value.trim(), to: filterTo.value.trim() }
  appliedFilters.value = currentFilterValues()
  void load('filter', 0)
}

function resetFilters(): void {
  if (loading.value || refreshing.value) return
  filterFormError.value = ''
  filterAction.value = ''
  filterResource.value = ''
  filterResult.value = ''
  filterActor.value = ''
  filterRequestId.value = ''
  filterFrom.value = ''
  filterTo.value = ''
  appliedDateLabels.value = { from: '', to: '' }
  appliedFilters.value = {}
  void load('filter', 0)
}

function exportAuditLogs(): void {
  if (!canRead.value || loading.value || refreshing.value || total.value === 0) return
  triggerBrowserDownload(buildAuditExportUrl(appliedFilters.value))
  pushToast({
    tone: 'info',
    title: '开始导出审计日志',
    message: '按当前已应用的筛选条件导出 CSV（最多 5000 条）；超出上限或结果为空时后端会拒绝，导出动作本身会写入一条 audit.exported 审计。',
  })
}

function toggleDetails(id: string): void {
  const index = expandedIds.value.indexOf(id)
  if (index >= 0) expandedIds.value.splice(index, 1)
  else expandedIds.value.push(id)
}

onMounted(() => {
  if (!canRead.value) {
    loading.value = false
    return
  }
  void load('initial', 0)
})
</script>

<template>
  <div class="audit-page">
    <PageHeader
      eyebrow="合规留痕"
      title="审计日志"
      description="关键管理操作的只读留痕。可按动作、资源、结果、操作者、请求编号与日期范围筛选；记录按时间倒序排列，每页加载最近 50 条，展开任意一行可查看 details 与完整标识。"
    >
      <template #actions>
        <span v-if="lastLoadedAt !== null" class="panel-updated">
          最后加载 {{ lastLoadedText }}
        </span>
        <button
          type="button"
          class="btn btn--secondary"
          :disabled="loading || refreshing || total === 0 || !canRead"
          data-testid="audit-export"
          @click="exportAuditLogs"
        >
          <Download :size="16" aria-hidden="true" />
          导出筛选结果（CSV）
        </button>
        <button
          type="button"
          class="btn btn--secondary"
          :disabled="loading || refreshing || !canRead"
          data-testid="audit-refresh"
          @click="refreshAll"
        >
          <RefreshCw :size="16" :class="{ spin: loading || refreshing }" aria-hidden="true" />
          {{ refreshing ? '刷新中…' : '刷新' }}
        </button>
      </template>
    </PageHeader>

    <div class="hint-bar">
      <ShieldCheck :size="15" aria-hidden="true" />
      <p>
        审计记录由服务端在关键操作发生时写入，页面仅提供只读查询。动作代码与操作者按包含匹配，资源类型、结果与请求编号为精确匹配（请求编号不区分大小写，可粘贴错误提示或 <code>X-Request-ID</code> 响应头中的编号，回溯同一请求写入的全部留痕）；日期按本机时区的自然日筛选并包含起止日期。每页最多 <code>50</code> 条，筛选后总数随条件更新。“导出筛选结果（CSV）”使用已应用的筛选条件，最多导出 <code>5000</code> 条（超出时后端拒绝，不会静默截断）；导出动作本身写入 <code>audit.exported</code> 审计，并在其 details 中记录导出文件的 SHA-256 与字节数（响应头 <code>X-Content-SHA256</code> 同值），可用于核验下载文件是否与留痕一致。
      </p>
    </div>

    <StatePanel
      v-if="!canRead"
      tone="warning"
      title="没有查看审计日志的权限"
      description="需要 admin.audit.read 权限才能查看操作留痕。请联系超级管理员为你的账号授予相应角色。"
    />

    <template v-else>
      <div v-if="error !== null && logs.length > 0" class="alert alert--danger stale-alert" role="alert">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">刷新失败，以下为上一次成功加载的数据</p>
          <p>{{ error.message }}</p>
          <p v-if="error.requestId !== ''" class="alert__meta">请求编号：{{ error.requestId }}</p>
        </div>
        <button type="button" class="btn btn--secondary btn--sm" @click="refreshAll">
          <RefreshCw :size="14" aria-hidden="true" />
          重试
        </button>
      </div>

      <StatePanel
        v-if="error !== null && logs.length === 0 && !loading"
        :tone="error.status === 403 ? 'warning' : 'danger'"
        :title="errorTitle"
        :description="errorDescription"
      >
        <button
          v-if="error.status === 422 && hasActiveFilters"
          type="button"
          class="btn btn--secondary"
          data-testid="audit-error-reset"
          @click="resetFilters"
        >
          <X :size="16" aria-hidden="true" />
          清除筛选并重试
        </button>
        <button v-if="error.status !== 403" type="button" class="btn btn--primary" @click="retry">
          <RefreshCw :size="16" aria-hidden="true" />
          重新加载
        </button>
        <span v-if="error.requestId !== ''" class="error-ref">请求编号：{{ error.requestId }}</span>
      </StatePanel>

      <section v-else class="panel audit-panel">
        <div class="panel__header">
          <div>
            <h2 class="panel__title">
              <ScrollText :size="17" aria-hidden="true" />
              操作记录
            </h2>
            <p class="panel__subtitle" data-testid="audit-total">
              {{ hasActiveFilters ? '筛选后共' : '共' }} {{ formatNumber(total) }} 条留痕，每页 {{ PAGE_SIZE }} 条，按时间倒序排列。
            </p>
          </div>
        </div>

        <form class="audit-filter-bar" novalidate data-testid="audit-filter-form" @submit.prevent="applyFilters">
          <div class="audit-filter-field audit-filter-field--action">
            <label class="field__label" for="audit-filter-action">动作代码包含</label>
            <input
              id="audit-filter-action"
              v-model="filterAction"
              class="input"
              type="search"
              maxlength="64"
              autocomplete="off"
              spellcheck="false"
              placeholder="如 rule / reviewed / data.import"
              data-testid="audit-filter-action"
            />
          </div>
          <div class="audit-filter-field audit-filter-field--narrow">
            <label class="field__label" for="audit-filter-resource">资源类型</label>
            <select
              id="audit-filter-resource"
              v-model="filterResource"
              class="input"
              data-testid="audit-filter-resource"
            >
              <option value="">全部</option>
              <option value="user">用户</option>
              <option value="profile">人物档案</option>
              <option value="reference_record">资料记录</option>
              <option value="reference_import">导入批次</option>
              <option value="data_source">数据来源</option>
              <option value="rule_version">规则版本</option>
              <option value="validation_run">验证运行</option>
              <option value="sample_calculation">工程记录</option>
              <option value="background_task">后台任务</option>
              <option value="session">会话</option>
            </select>
          </div>
          <div class="audit-filter-field audit-filter-field--narrow">
            <label class="field__label" for="audit-filter-result">结果</label>
            <select
              id="audit-filter-result"
              v-model="filterResult"
              class="input"
              data-testid="audit-filter-result"
            >
              <option value="">全部</option>
              <option value="success">成功</option>
              <option value="failure">失败</option>
              <option value="denied">已拒绝</option>
              <option value="error">异常</option>
            </select>
          </div>
          <div class="audit-filter-field">
            <label class="field__label" for="audit-filter-actor">操作者邮箱包含</label>
            <input
              id="audit-filter-actor"
              v-model="filterActor"
              class="input"
              type="search"
              maxlength="254"
              autocomplete="off"
              spellcheck="false"
              placeholder="如 root@example.test"
              data-testid="audit-filter-actor"
            />
          </div>
          <div class="audit-filter-field audit-filter-field--request">
            <label class="field__label" for="audit-filter-requestId">请求编号（精确）</label>
            <input
              id="audit-filter-requestId"
              v-model="filterRequestId"
              class="input"
              type="search"
              maxlength="64"
              autocomplete="off"
              spellcheck="false"
              placeholder="如 941011e0ca0c0ddec48f60b4"
              data-testid="audit-filter-requestId"
            />
          </div>
          <div class="audit-filter-field audit-filter-field--date">
            <label class="field__label" for="audit-filter-from">起始日期</label>
            <input
              id="audit-filter-from"
              v-model="filterFrom"
              class="input"
              type="date"
              aria-describedby="audit-filter-date-hint"
              data-testid="audit-filter-from"
            />
          </div>
          <div class="audit-filter-field audit-filter-field--date">
            <label class="field__label" for="audit-filter-to">结束日期</label>
            <input
              id="audit-filter-to"
              v-model="filterTo"
              class="input"
              type="date"
              aria-describedby="audit-filter-date-hint"
              data-testid="audit-filter-to"
            />
          </div>
          <div class="audit-filter-actions">
            <button
              type="submit"
              class="btn btn--secondary btn--sm"
              :disabled="loading || refreshing"
              data-testid="audit-apply-filters"
            >
              <Search :size="14" aria-hidden="true" />
              筛选
            </button>
            <button
              type="button"
              class="btn btn--ghost btn--sm"
              :disabled="loading || refreshing"
              data-testid="audit-reset-filters"
              @click="resetFilters"
            >
              <X :size="14" aria-hidden="true" />
              重置筛选
            </button>
          </div>
          <p id="audit-filter-date-hint" class="audit-filter-hint" data-testid="audit-filter-date-hint">
            日期范围按本机时区的自然日计算：包含起始日与结束日；只填起始日表示该日及之后，只填结束日表示该日及之前。
          </p>
          <p v-if="filterFormError !== ''" class="audit-filter-error" role="alert" data-testid="audit-filter-error">
            {{ filterFormError }}
          </p>
        </form>
        <p v-if="hasActiveFilters" class="audit-filter-summary" data-testid="audit-filter-summary">
          当前筛选：{{ filterSummary }}
        </p>

        <div
          class="table-wrap"
          :class="{ 'is-loading': loading || refreshing }"
          :aria-busy="loading || refreshing"
        >
          <table class="data-table audit-table">
            <thead>
              <tr>
                <th>时间</th>
                <th>操作者</th>
                <th>动作</th>
                <th>结果</th>
                <th>资源</th>
                <th>请求编号</th>
                <th class="col-details">详情</th>
              </tr>
            </thead>
            <tbody v-if="loading && logs.length === 0">
              <tr v-for="n in 6" :key="n" class="skeleton-row" aria-hidden="true">
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              </tr>
            </tbody>
            <tbody v-else-if="logs.length === 0">
              <tr>
                <td colspan="7" class="empty-cell">
                  <StatePanel
                    compact
                    :icon="ScrollText"
                    :title="emptyTitle"
                    :description="emptyDescription"
                  >
                    <button
                      v-if="hasActiveFilters"
                      type="button"
                      class="btn btn--secondary btn--sm"
                      @click="resetFilters"
                    >
                      <X :size="14" aria-hidden="true" />
                      清除筛选
                    </button>
                    <button v-else type="button" class="btn btn--secondary btn--sm" @click="refreshAll">
                      <RefreshCw :size="14" aria-hidden="true" />
                      刷新
                    </button>
                  </StatePanel>
                </td>
              </tr>
            </tbody>
            <tbody v-else>
              <template v-for="row in rows" :key="row.log.id">
                <tr :class="{ 'is-expanded': expandedIds.includes(row.log.id) }" :data-audit-action="row.log.action">
                  <td class="nowrap">
                    <span class="audit-time">{{ row.time }}</span>
                  </td>
                  <td>
                    <div class="actor-cell">
                      <span class="actor-email" :title="row.log.actorEmail">{{ row.log.actorEmail || '未知操作者' }}</span>
                      <span v-if="row.log.actorUserId !== null" class="actor-id" :title="row.log.actorUserId">
                        用户 {{ shortId(row.log.actorUserId, 10) }}
                      </span>
                    </div>
                  </td>
                  <td>
                    <div class="action-cell">
                      <span class="action-label">{{ row.actionLabel }}</span>
                      <code v-if="row.actionKnown" class="action-code">{{ row.log.action }}</code>
                    </div>
                  </td>
                  <td>
                    <StatusBadge :tone="row.result.tone">{{ row.result.label }}</StatusBadge>
                  </td>
                  <td>
                    <div class="resource-cell">
                      <span class="resource-label">{{ row.resourceLabel }}</span>
                      <code v-if="row.log.resourceId !== ''" class="resource-id" :title="row.log.resourceId">
                        {{ shortId(row.log.resourceId, 12) }}
                      </code>
                      <span v-else class="cell-empty">—</span>
                    </div>
                  </td>
                  <td>
                    <code class="request-id" :title="row.log.requestId">{{ row.log.requestId || '—' }}</code>
                  </td>
                  <td class="col-details">
                    <button
                      type="button"
                      class="btn btn--ghost btn--sm details-toggle"
                      :aria-expanded="expandedIds.includes(row.log.id)"
                      :aria-controls="`audit-details-${row.log.id}`"
                      :data-testid="`audit-toggle-${row.log.id}`"
                      @click="toggleDetails(row.log.id)"
                    >
                      {{ expandedIds.includes(row.log.id) ? '收起' : '展开' }}
                      <ChevronUp v-if="expandedIds.includes(row.log.id)" :size="14" aria-hidden="true" />
                      <ChevronDown v-else :size="14" aria-hidden="true" />
                    </button>
                  </td>
                </tr>
                <tr
                  v-if="expandedIds.includes(row.log.id)"
                  :id="`audit-details-${row.log.id}`"
                  class="details-row"
                >
                  <td colspan="7">
                    <div class="audit-details">
                      <div class="audit-details__json">
                        <p class="audit-details__label">附加信息 · details</p>
                        <pre v-if="row.hasDetails" class="code-block">{{ row.detailsJson }}</pre>
                        <p v-else class="audit-details__empty">该操作没有附加信息（details 为空对象）。</p>
                      </div>
                      <dl class="audit-details__meta">
                        <div>
                          <dt>动作标识</dt>
                          <dd><code>{{ row.log.action }}</code></dd>
                        </div>
                        <div>
                          <dt>操作者 ID</dt>
                          <dd><code>{{ row.log.actorUserId ?? '—' }}</code></dd>
                        </div>
                        <div>
                          <dt>资源 ID</dt>
                          <dd><code>{{ row.log.resourceId || '—' }}</code></dd>
                        </div>
                        <div>
                          <dt>请求编号 requestId</dt>
                          <dd><code>{{ row.log.requestId || '—' }}</code></dd>
                        </div>
                        <div>
                          <dt>记录 ID</dt>
                          <dd><code>{{ row.log.id }}</code></dd>
                        </div>
                      </dl>
                    </div>
                  </td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>

        <PaginationBar
          v-if="total > 0 && (!loading || logs.length > 0)"
          :total="total"
          :limit="PAGE_SIZE"
          :offset="offset"
          :disabled="loading || refreshing"
          @change="handlePageChange"
        />
      </section>
    </template>
  </div>
</template>

<style scoped>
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

.stale-alert {
  align-items: center;
  margin-bottom: 16px;
}

.stale-alert .alert__body {
  flex: 1;
}

.audit-panel {
  overflow: hidden;
}

.audit-filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 10px 14px;
  padding: 14px 20px;
  border-bottom: 1px solid #edf1f4;
  background: #fbfcfd;
}

.audit-filter-field {
  display: flex;
  flex: 1 1 180px;
  flex-direction: column;
  gap: 5px;
  min-width: 150px;
}

.audit-filter-field--action {
  flex: 1.5 1 240px;
}

.audit-filter-field--narrow {
  flex: 0 1 130px;
  min-width: 118px;
}

.audit-filter-field--date {
  flex: 0 1 150px;
  min-width: 138px;
}

.audit-filter-field--request {
  flex: 1.2 1 210px;
}

.audit-filter-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding-bottom: 3px;
}

.audit-filter-error {
  flex: 1 1 100%;
  margin: 0;
  color: #b42318;
  font-size: 12px;
  line-height: 1.6;
}

.audit-filter-hint {
  flex: 1 1 100%;
  margin: 0;
  color: #7c8d9c;
  font-size: 11.5px;
  line-height: 1.6;
}

.audit-filter-summary {
  margin: 0;
  padding: 9px 20px;
  border-bottom: 1px solid #edf1f4;
  background: #f8fafb;
  color: #52677a;
  font-size: 12px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.audit-table {
  min-width: 1080px;
}

.audit-table td {
  vertical-align: top;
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

@media (max-width: 720px) {
  .audit-filter-field,
  .audit-filter-field--action,
  .audit-filter-field--narrow,
  .audit-filter-field--date,
  .audit-filter-field--request {
    flex: 1 1 100%;
  }

  .audit-filter-actions {
    width: 100%;
  }
}

.nowrap {
  white-space: nowrap;
}

.audit-time {
  color: #52677a;
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.7;
  white-space: nowrap;
}

.actor-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 150px;
}

.actor-email {
  display: block;
  max-width: 220px;
  overflow: hidden;
  color: #263c4f;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.55;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.actor-id {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.5;
  white-space: nowrap;
}

.action-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 128px;
}

.action-label {
  color: #1c3247;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.55;
  white-space: nowrap;
}

.action-code {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.5;
  white-space: nowrap;
}

.resource-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 100px;
}

.resource-label {
  color: #33495c;
  font-size: 12.5px;
  line-height: 1.55;
  white-space: nowrap;
}

.resource-id {
  color: #7c8e9e;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.5;
  white-space: nowrap;
}

.cell-empty {
  color: #a3b0bb;
  font-size: 12px;
}

.request-id {
  display: inline-block;
  max-width: 190px;
  color: #4e6477;
  font-family: var(--font-mono);
  font-size: 11px;
  line-height: 1.6;
  word-break: break-all;
}

.col-details {
  width: 80px;
  text-align: right !important;
}

.details-toggle {
  margin-left: auto;
  color: #33566f;
}

.audit-table tr.is-expanded > td {
  background: #f8fafb;
  border-bottom-color: transparent;
}

.details-row > td {
  padding: 0 16px 16px !important;
  background: #f8fafb;
  border-bottom: 1px solid #e4eaef;
}

.audit-details {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
  gap: 18px;
  padding: 14px;
  background: #ffffff;
  border: 1px solid #e3e9ee;
  border-radius: 5px;
}

.audit-details__label {
  margin-bottom: 7px;
  color: #5a6e80;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
}

.audit-details__empty {
  padding: 12px;
  color: #7a8c9c;
  font-size: 12.5px;
  line-height: 1.7;
  background: #f8fafb;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}

.audit-details__meta {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 0;
}

.audit-details__meta dt {
  color: #788b9b;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.audit-details__meta dd {
  margin: 2px 0 0;
}

.audit-details__meta code {
  color: #33495c;
  font-family: var(--font-mono);
  font-size: 11px;
  line-height: 1.6;
  word-break: break-all;
  white-space: pre-wrap;
}

.skeleton--cell {
  display: block;
  width: 84%;
  height: 13px;
}

.skeleton--cell-sm {
  width: 48px;
}

.skeleton--cell-md {
  width: 96px;
}

@media (max-width: 760px) {
  .audit-details {
    grid-template-columns: minmax(0, 1fr);
  }

  .stale-alert {
    align-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
