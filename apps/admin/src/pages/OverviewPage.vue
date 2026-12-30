<script setup lang="ts">
import type { Component } from 'vue'
import { computed, onMounted, ref } from 'vue'
import type { AdminOverview } from '@mingli/contracts'
import {
  Activity,
  ArrowRight,
  CircleAlert,
  CircleCheck,
  CircleX,
  Clock3,
  KeyRound,
  Layers,
  ListChecks,
  RefreshCw,
  ScrollText,
  Server,
  ShieldCheck,
  Users,
} from 'lucide-vue-next'

import { adminApi } from '../api/admin'
import { toApiError, type ApiError } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import StatePanel from '../components/StatePanel.vue'
import StatusBadge from '../components/StatusBadge.vue'
import {
  auditActionLabel,
  auditResourceLabel,
  auditResultMeta,
  hasAuditActionLabel,
} from '../lib/audit'
import { formatDateTime, formatNumber, shortId } from '../lib/format'
import { canAccessPage, type AdminPage } from '../lib/permissions'
import { runtimeDatabaseLabel, runtimeEnvironmentMeta } from '../lib/runtime'
import { authState } from '../stores/auth'

interface StatItem {
  key: string
  label: string
  value: number
  icon: Component
  tone: 'ink' | 'celadon' | 'amber' | 'green' | 'red'
  hint: string
}

interface QuickLink {
  page: AdminPage
  label: string
  caption: string
  icon: Component
}

const emit = defineEmits<{
  navigate: [page: AdminPage]
}>()

const overview = ref<AdminOverview | null>(null)
const loading = ref(true)
const refreshing = ref(false)
const error = ref<ApiError | null>(null)

const stats = computed<StatItem[]>(() => {
  const counts = overview.value?.counts
  if (counts === undefined) return []
  return [
    { key: 'users', label: '总用户', value: counts.users, icon: Users, tone: 'ink', hint: '全部已注册账号' },
    { key: 'admins', label: '管理员', value: counts.admins, icon: ShieldCheck, tone: 'celadon', hint: '持有有效管理角色的账号' },
    { key: 'activeSessions', label: '活跃会话', value: counts.activeSessions, icon: KeyRound, tone: 'ink', hint: '未过期且未注销的会话' },
    { key: 'tasksQueued', label: '排队中任务', value: counts.tasksQueued, icon: Clock3, tone: 'amber', hint: '等待工作进程领取' },
    { key: 'tasksRunning', label: '运行中任务', value: counts.tasksRunning, icon: Activity, tone: 'celadon', hint: '正在由工作进程执行' },
    { key: 'tasksSucceeded', label: '已成功任务', value: counts.tasksSucceeded, icon: CircleCheck, tone: 'green', hint: '已完成并回写结果' },
    { key: 'tasksFailed', label: '已失败任务', value: counts.tasksFailed, icon: CircleX, tone: 'red', hint: '执行失败或达到重试上限' },
    { key: 'sampleCalculations', label: '工程记录', value: counts.sampleCalculations, icon: Layers, tone: 'ink', hint: '工程试算记录累计条数' },
    { key: 'auditLogs', label: '审计条数', value: counts.auditLogs, icon: ScrollText, tone: 'ink', hint: '不可变操作留痕累计条数' },
  ]
})

const runtime = computed(() => overview.value?.runtime ?? null)
const environmentMeta = computed(() => runtimeEnvironmentMeta(runtime.value?.environment ?? ''))
const databaseLabel = computed(() => runtimeDatabaseLabel(runtime.value?.database ?? ''))
const recentAudit = computed(() => overview.value?.recentAudit ?? [])

const forbidden = computed(() => error.value?.status === 403)
const errorTitle = computed(() =>
  forbidden.value ? '没有查看仪表盘的权限' : '仪表盘数据加载失败',
)
const errorDescription = computed(() =>
  forbidden.value
    ? '当前账号缺少 admin.dashboard.read 权限，请联系超级管理员分配相应管理角色。'
    : (error.value?.message ?? '加载失败，请稍后重试。'),
)

const canViewAudit = computed(() => canAccessPage(authState.user?.permissions, 'audit'))

const quickLinks = computed<QuickLink[]>(() => {
  const permissions = authState.user?.permissions
  const links: QuickLink[] = []
  if (canAccessPage(permissions, 'users')) {
    links.push({ page: 'users', label: '用户与角色', caption: '创建账号、调整角色与访问范围', icon: Users })
  }
  if (canAccessPage(permissions, 'tasks')) {
    links.push({ page: 'tasks', label: '任务队列', caption: '查看执行状态、提交 system.echo 验证', icon: ListChecks })
  }
  if (canAccessPage(permissions, 'audit')) {
    links.push({ page: 'audit', label: '审计日志', caption: '追溯登录、授权与任务操作', icon: ScrollText })
  }
  return links
})

async function load(mode: 'initial' | 'refresh'): Promise<void> {
  if (mode === 'initial') loading.value = true
  else refreshing.value = true
  error.value = null
  try {
    overview.value = await adminApi.overview()
  } catch (caught) {
    error.value = toApiError(caught)
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

onMounted(() => {
  void load('initial')
})
</script>

<template>
  <div class="overview">
    <PageHeader
      eyebrow="运营总览"
      title="仪表盘"
      description="账号、任务与留痕的即时概况。所有数字均由服务端实时汇总，用于快速判断平台运行状态。"
    >
      <template #actions>
        <span v-if="overview" class="updated-at">
          <Clock3 :size="14" aria-hidden="true" />
          数据时间 {{ formatDateTime(overview.generatedAt) }}
        </span>
        <button
          type="button"
          class="btn btn--secondary"
          :disabled="loading || refreshing"
          data-testid="overview-refresh"
          @click="load('refresh')"
        >
          <RefreshCw :size="16" :class="{ spin: loading || refreshing }" aria-hidden="true" />
          {{ refreshing ? '刷新中…' : '刷新数据' }}
        </button>
      </template>
    </PageHeader>

    <!-- First load: skeleton cards keep the layout stable. -->
    <template v-if="loading && overview === null">
      <div class="stat-grid" aria-hidden="true">
        <div v-for="n in 9" :key="n" class="stat-card stat-card--skeleton">
          <span class="skeleton skeleton--label"></span>
          <span class="skeleton skeleton--number"></span>
          <span class="skeleton skeleton--hint"></span>
        </div>
      </div>
      <div class="overview-grid overview-grid--single">
        <section class="panel runtime-panel" aria-hidden="true">
          <div class="skeleton-panel">
            <span class="skeleton skeleton--title"></span>
            <div class="skeleton-panel__grid">
              <span v-for="n in 6" :key="n" class="skeleton skeleton--block"></span>
            </div>
          </div>
        </section>
      </div>
      <section class="panel" aria-hidden="true">
        <div class="skeleton-panel">
          <span class="skeleton skeleton--title"></span>
          <span v-for="n in 4" :key="n" class="skeleton skeleton--row"></span>
        </div>
      </section>
    </template>

    <!-- No data and the request failed: dedicated error / no-permission state. -->
    <StatePanel
      v-else-if="error !== null && overview === null"
      :tone="forbidden ? 'warning' : 'danger'"
      :title="errorTitle"
      :description="errorDescription"
    >
      <button v-if="!forbidden" type="button" class="btn btn--primary" @click="load('initial')">
        <RefreshCw :size="16" aria-hidden="true" />
        重新加载
      </button>
      <span v-if="error.requestId !== ''" class="error-ref">请求编号：{{ error.requestId }}</span>
    </StatePanel>

    <template v-else-if="overview !== null">
      <div v-if="error !== null" class="alert alert--danger stale-alert" role="alert">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">刷新失败，以下为上一次成功加载的数据</p>
          <p>{{ error.message }}</p>
          <p v-if="error.requestId !== ''" class="alert__meta">请求编号：{{ error.requestId }}</p>
        </div>
        <button type="button" class="btn btn--secondary btn--sm" @click="load('refresh')">
          <RefreshCw :size="14" aria-hidden="true" />
          重试
        </button>
      </div>

      <div class="stat-grid" aria-label="平台统计">
        <article
          v-for="stat in stats"
          :key="stat.key"
          class="stat-card"
          :class="`stat-card--${stat.tone}`"
          :data-stat="stat.key"
        >
          <div class="stat-card__top">
            <p class="stat-card__label">{{ stat.label }}</p>
            <span class="stat-card__icon" aria-hidden="true">
              <component :is="stat.icon" :size="18" :stroke-width="1.8" />
            </span>
          </div>
          <p class="stat-card__value" :data-testid="`stat-${stat.key}`">{{ formatNumber(stat.value) }}</p>
          <p class="stat-card__hint">{{ stat.hint }}</p>
        </article>
      </div>

      <div class="overview-grid" :class="{ 'overview-grid--single': quickLinks.length === 0 }">
        <section class="panel runtime-panel">
          <div class="panel__header">
            <div>
              <h2 class="panel__title">
                <Server :size="17" aria-hidden="true" />
                运行环境
              </h2>
              <p class="panel__subtitle">服务端上报的版本、数据库与环境标识，用于核对部署一致性。</p>
            </div>
          </div>
          <dl v-if="runtime !== null" class="runtime-grid">
            <div class="runtime-item">
              <dt>应用版本</dt>
              <dd><code class="runtime-code">{{ runtime.appVersion || '—' }}</code></dd>
            </div>
            <div class="runtime-item">
              <dt>构建提交</dt>
              <dd><code class="runtime-code">{{ runtime.commit || '—' }}</code></dd>
            </div>
            <div class="runtime-item">
              <dt>算法版本</dt>
              <dd><code class="runtime-code">{{ runtime.algorithmVersion || '—' }}</code></dd>
            </div>
            <div class="runtime-item">
              <dt>规则版本</dt>
              <dd><code class="runtime-code">{{ runtime.ruleVersion || '—' }}</code></dd>
            </div>
            <div class="runtime-item">
              <dt>数据库</dt>
              <dd>
                <span class="runtime-strong">{{ databaseLabel }}</span>
                <code v-if="runtime.database !== databaseLabel" class="runtime-code">{{ runtime.database }}</code>
              </dd>
            </div>
            <div class="runtime-item">
              <dt>运行环境</dt>
              <dd>
                <StatusBadge :tone="environmentMeta.tone">{{ environmentMeta.label }}</StatusBadge>
                <code v-if="runtime.environment !== environmentMeta.label" class="runtime-code">{{ runtime.environment || '—' }}</code>
              </dd>
            </div>
          </dl>
        </section>

        <aside v-if="quickLinks.length > 0" class="panel quick-panel" aria-label="快捷入口">
          <div class="panel__header">
            <div>
              <h2 class="panel__title">快捷入口</h2>
              <p class="panel__subtitle">仅展示当前账号有权访问的模块。</p>
            </div>
          </div>
          <div class="quick-links">
            <button
              v-for="link in quickLinks"
              :key="link.page"
              type="button"
              class="quick-link"
              @click="emit('navigate', link.page)"
            >
              <span class="quick-link__icon" aria-hidden="true">
                <component :is="link.icon" :size="17" :stroke-width="1.8" />
              </span>
              <span class="quick-link__copy">
                <strong>{{ link.label }}</strong>
                <small>{{ link.caption }}</small>
              </span>
              <ArrowRight :size="15" class="quick-link__arrow" aria-hidden="true" />
            </button>
          </div>
        </aside>
      </div>

      <section class="panel audit-preview">
        <div class="panel__header">
          <div>
            <h2 class="panel__title">
              <ScrollText :size="17" aria-hidden="true" />
              最近审计
            </h2>
            <p class="panel__subtitle">最近 6 条关键操作留痕，按时间倒序排列。</p>
          </div>
          <button
            v-if="canViewAudit"
            type="button"
            class="btn btn--ghost btn--sm"
            @click="emit('navigate', 'audit')"
          >
            查看全部审计
            <ArrowRight :size="15" aria-hidden="true" />
          </button>
        </div>

        <div v-if="recentAudit.length === 0" class="audit-preview__empty">
          <StatePanel
            compact
            title="暂无审计记录"
            description="登录、用户与角色变更、任务提交等关键操作发生后会自动记录在这里。"
          />
        </div>
        <div v-else class="table-wrap">
          <table class="data-table data-table--compact">
            <thead>
              <tr>
                <th>时间</th>
                <th>操作者</th>
                <th>动作</th>
                <th>结果</th>
                <th>资源</th>
                <th>请求编号</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in recentAudit" :key="entry.id">
                <td class="nowrap mono-sm">{{ formatDateTime(entry.createdAt) }}</td>
                <td>
                  <span class="audit-actor" :title="entry.actorEmail">{{ entry.actorEmail || '—' }}</span>
                </td>
                <td>
                  <span class="audit-action">{{ auditActionLabel(entry.action) }}</span>
                  <code v-if="hasAuditActionLabel(entry.action)" class="audit-action__raw">{{ entry.action }}</code>
                </td>
                <td>
                  <StatusBadge :tone="auditResultMeta(entry.result).tone">
                    {{ auditResultMeta(entry.result).label }}
                  </StatusBadge>
                </td>
                <td>
                  <span class="audit-resource">{{ auditResourceLabel(entry.resourceType) }}</span>
                  <code v-if="entry.resourceId !== ''" class="cell-code" :title="entry.resourceId">
                    {{ shortId(entry.resourceId, 10) }}
                  </code>
                </td>
                <td>
                  <code class="cell-code" :title="entry.requestId">{{ shortId(entry.requestId, 12) }}</code>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.updated-at {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #6a7e90;
  font-size: 12.5px;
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

.stat-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 18px;
}

.stat-card {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: 124px;
  padding: 16px 18px 14px;
  overflow: hidden;
  background: #ffffff;
  border: 1px solid #dde4ea;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(15, 33, 52, 0.045);
}

.stat-card::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 3px;
  background: #c8d3dc;
}

.stat-card--celadon::after {
  background: #55b8aa;
}

.stat-card--amber::after {
  background: #d6a74a;
}

.stat-card--green::after {
  background: #4aa581;
}

.stat-card--red::after {
  background: #cf7070;
}

.stat-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.stat-card__label {
  color: #526679;
  font-size: 12.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.stat-card__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  color: #5d7285;
  background: #f0f4f7;
  border: 1px solid #e4eaef;
  border-radius: 5px;
}

.stat-card--celadon .stat-card__icon {
  color: #1f7a70;
  background: #ecf7f5;
  border-color: #cfeae5;
}

.stat-card--amber .stat-card__icon {
  color: #96691a;
  background: #fbf5e9;
  border-color: #f0e2c8;
}

.stat-card--green .stat-card__icon {
  color: #267a5b;
  background: #ecf6f1;
  border-color: #cfe7da;
}

.stat-card--red .stat-card__icon {
  color: #a24545;
  background: #fbeff0;
  border-color: #f0d5d5;
}

.stat-card__value {
  margin-top: 8px;
  color: #0f2134;
  font-family: var(--font-sans);
  font-size: 30px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.stat-card__hint {
  margin-top: 7px;
  color: #7a8c9c;
  font-size: 11.5px;
  line-height: 1.5;
}

.stat-card--skeleton {
  gap: 12px;
  justify-content: center;
  min-height: 124px;
}

.stat-card--skeleton::after {
  display: none;
}

.overview-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.58fr) minmax(260px, 1fr);
  gap: 16px;
  align-items: stretch;
  margin-bottom: 16px;
}

.overview-grid--single {
  grid-template-columns: minmax(0, 1fr);
}

.runtime-panel {
  min-width: 0;
}

.runtime-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px 24px;
  padding: 20px;
  margin: 0;
}

.runtime-item {
  min-width: 0;
}

.runtime-item dt {
  color: #6b7e8f;
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.03em;
}

.runtime-item dd {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
  min-width: 0;
  margin: 5px 0 0;
}

.runtime-strong {
  color: #16293b;
  font-size: 13px;
  font-weight: 600;
}

.runtime-code {
  max-width: 100%;
  padding: 2px 6px;
  color: #20364b;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.6;
  word-break: break-all;
  background: #f2f5f8;
  border: 1px solid #e3e9ee;
  border-radius: 3px;
}

.quick-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.quick-links {
  display: flex;
  flex-direction: column;
  padding: 8px;
}

.quick-link {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 10px;
  color: #24394c;
  text-align: left;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 5px;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.quick-link:hover {
  background: #f6f9fa;
  border-color: #e6ecf1;
}

.quick-link__icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  color: #236f66;
  background: #eef8f6;
  border: 1px solid #d5ece7;
  border-radius: 5px;
}

.quick-link__copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.quick-link__copy strong {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
}

.quick-link__copy small {
  color: #778a9a;
  font-size: 11.5px;
  line-height: 1.5;
}

.quick-link__arrow {
  flex: 0 0 auto;
  color: #96a6b4;
  transition: transform 0.15s ease, color 0.15s ease;
}

.quick-link:hover .quick-link__arrow {
  color: #1f7a70;
  transform: translateX(2px);
}

.audit-preview {
  margin-top: 0;
}

.audit-preview__empty {
  padding: 20px;
}

.audit-actor {
  display: block;
  max-width: 210px;
  overflow: hidden;
  color: #33495c;
  font-size: 12.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.audit-action {
  display: block;
  color: #1c3247;
  font-size: 12.5px;
  font-weight: 600;
  white-space: nowrap;
}

.audit-action__raw {
  display: block;
  margin-top: 1px;
  color: #8798a7;
  font-family: var(--font-mono);
  font-size: 10.5px;
  white-space: nowrap;
}

.audit-resource {
  margin-right: 6px;
  color: #3c5265;
  font-size: 12.5px;
  white-space: nowrap;
}

.nowrap {
  white-space: nowrap;
}

.mono-sm {
  color: #52677a;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.cell-code {
  color: #5b7082;
  font-family: var(--font-mono);
  font-size: 11.5px;
  white-space: nowrap;
}

.skeleton-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 20px;
}

.skeleton-panel__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

@media (max-width: 1200px) {
  .overview-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 900px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .stat-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
  }

  .stat-card {
    min-height: 104px;
    padding: 14px 16px 12px;
  }

  .stat-card__value {
    font-size: 26px;
  }

  .runtime-grid {
    grid-template-columns: minmax(0, 1fr);
    padding: 16px;
  }

  .stale-alert {
    align-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
