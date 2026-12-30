<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { AlgorithmVersion, RuleVersion } from '@mingli/contracts'
import {
  CircleAlert,
  FlaskConical,
  ListFilter,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  X,
} from 'lucide-vue-next'

import { rulesApi, RULE_PAGE_SIZE } from '../../api/rules'
import { toApiError, type ApiError } from '../../api/client'
import PaginationBar from '../PaginationBar.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import RuleDetailDrawer from './RuleDetailDrawer.vue'
import RuleFormDrawer from './RuleFormDrawer.vue'
import { formatDateTime } from '../../lib/format'
import {
  RULE_STATUSES,
  algorithmModules,
  isRuleEditable,
  moduleLabel,
  ruleStatusMeta,
} from '../../lib/rulesCenter'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  algorithms: AlgorithmVersion[]
  canManage: boolean
}>()

const PAGE_SIZE = RULE_PAGE_SIZE

const rules = ref<RuleVersion[]>([])
const total = ref(0)
const offset = ref(0)
const loading = ref(true)
const loadError = ref<ApiError | null>(null)

const moduleFilter = ref('')
const statusFilter = ref('')
const queryInput = ref('')
const appliedQuery = ref('')

const formOpen = ref(false)
const formMode = ref<'create' | 'edit'>('create')
const formRule = ref<RuleVersion | null>(null)

const detailOpen = ref(false)
const detailId = ref<string | null>(null)
const highlightId = ref<string | null>(null)

let loadSequence = 0

const moduleChoices = computed(() => {
  const modules = algorithmModules(props.algorithms)
  return modules.length > 0 ? modules : ['calendar', 'sample']
})
const unconsumedEngineText = computed(() =>
  props.algorithms
    .filter((algorithm) => algorithm.parametersConsumed !== true)
    .map((algorithm) => `${algorithm.name || algorithm.code}（${algorithm.module}）`)
    .join('、'),
)
const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看规则版本的权限' : '规则版本列表加载失败',
)
const loadErrorDescription = computed(() => {
  if (loadError.value?.status === 403) {
    return '当前账号缺少 admin.rules.read 权限，无法读取规则版本。请联系超级管理员分配相应角色。'
  }
  return `${loadError.value?.message ?? '加载失败，请稍后重试。'} 请稍后重试或检查后端规则中心。`
})

async function load(): Promise<void> {
  const sequence = ++loadSequence
  loading.value = true
  loadError.value = null
  try {
    let response = await rulesApi.rules({
      module: moduleFilter.value,
      status: statusFilter.value,
      query: appliedQuery.value,
      limit: PAGE_SIZE,
      offset: offset.value,
    })
    if (response.items.length === 0 && response.total > 0 && offset.value > 0) {
      offset.value = Math.max(0, Math.floor((response.total - 1) / PAGE_SIZE) * PAGE_SIZE)
      response = await rulesApi.rules({
        module: moduleFilter.value,
        status: statusFilter.value,
        query: appliedQuery.value,
        limit: PAGE_SIZE,
        offset: offset.value,
      })
    }
    if (sequence !== loadSequence) return
    rules.value = response.items
    total.value = response.total
  } catch (caught) {
    if (sequence !== loadSequence) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) {
      loadError.value = apiError
      if (rules.value.length === 0) total.value = 0
    }
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

watch([moduleFilter, statusFilter], () => {
  offset.value = 0
  void load()
})

watch(queryInput, () => {
  if (queryInput.value.trim() === '' && appliedQuery.value !== '') {
    appliedQuery.value = ''
    offset.value = 0
    void load()
  }
})

onMounted(() => {
  void load()
})

function applySearch(): void {
  appliedQuery.value = queryInput.value.trim()
  offset.value = 0
  void load()
}

function resetFilters(): void {
  const hadFilter = moduleFilter.value !== '' || statusFilter.value !== ''
  queryInput.value = ''
  appliedQuery.value = ''
  moduleFilter.value = ''
  statusFilter.value = ''
  offset.value = 0
  // The filter watcher reloads when a select actually changes; otherwise reload here.
  if (!hadFilter) void load()
}

function refresh(): void {
  void load()
}

function changePage(next: number): void {
  if (loading.value) return
  offset.value = next
  void load()
}

function openCreate(): void {
  if (!props.canManage) return
  formMode.value = 'create'
  formRule.value = null
  formOpen.value = true
}

function openEdit(rule: RuleVersion): void {
  if (!props.canManage || !isRuleEditable(rule.status)) return
  formMode.value = 'edit'
  formRule.value = rule
  formOpen.value = true
}

function openDetail(rule: RuleVersion): void {
  detailId.value = rule.id
  detailOpen.value = true
}

function editFromDetail(rule: RuleVersion): void {
  detailOpen.value = false
  formMode.value = 'edit'
  formRule.value = rule
  formOpen.value = true
}

async function handleSaved(saved: RuleVersion): Promise<void> {
  formOpen.value = false
  formRule.value = null
  highlightId.value = saved.id
  offset.value = 0
  pushToast({
    tone: 'success',
    title: formMode.value === 'create' ? '规则草稿已创建' : '规则草稿已保存',
    message: `${saved.ruleKey} v${saved.version} 当前状态：${ruleStatusMeta(saved.status).label}。`,
  })
  await load()
}

function handleDetailChanged(): void {
  void load()
}

function handleRolledBack(draft: RuleVersion): void {
  detailOpen.value = false
  detailId.value = null
  highlightId.value = draft.id
  offset.value = 0
  void load()
}
</script>

<template>
  <section class="panel rules-list-panel" data-testid="rules-list-panel">
    <div class="panel__header">
      <div>
        <h2 class="panel__title">
          <FlaskConical :size="17" aria-hidden="true" />
          规则版本
        </h2>
        <p class="panel__subtitle">
          规则参数以不可变版本管理：draft → in_review → published / rejected；发布须先运行并通过算法验证，并由另一位管理员审核。当前共 {{ total }} 个版本。
        </p>
      </div>
      <div class="panel-actions">
        <button type="button" class="btn btn--secondary btn--sm" :disabled="loading" @click="refresh">
          <RefreshCw :size="14" :class="{ spin: loading }" aria-hidden="true" />
          刷新
        </button>
        <button
          v-if="canManage"
          type="button"
          class="btn btn--primary btn--sm"
          data-testid="rule-create"
          @click="openCreate"
        >
          <Plus :size="14" aria-hidden="true" />
          新建草稿
        </button>
      </div>
    </div>

    <div v-if="unconsumedEngineText !== ''" class="hint-bar" data-testid="rules-runtime-note" role="note">
      <CircleAlert :size="15" aria-hidden="true" />
      <p>
        <strong>R1 运行边界：</strong>{{ unconsumedEngineText }} 引擎仍使用代码内基线。发布或回滚规则版本只会更新受治理的版本元数据，不会改变当前计算结果；R2 引擎完成参数消费与参数级验证后才会生效。
      </p>
    </div>

    <div class="filter-bar">
      <div class="filter-field">
        <label class="field__label" for="rules-module">模块</label>
        <select id="rules-module" v-model="moduleFilter" class="input" data-testid="rules-module">
          <option value="">全部模块</option>
          <option v-for="module in moduleChoices" :key="module" :value="module">
            {{ moduleLabel(module) }}（{{ module }}）
          </option>
        </select>
      </div>

      <div class="filter-field">
        <label class="field__label" for="rules-status">状态</label>
        <select id="rules-status" v-model="statusFilter" class="input" data-testid="rules-status">
          <option value="">全部状态</option>
          <option v-for="status in RULE_STATUSES" :key="status" :value="status">
            {{ ruleStatusMeta(status).label }}（{{ status }}）
          </option>
        </select>
      </div>

      <form class="filter-field filter-field--search" novalidate @submit.prevent="applySearch">
        <label class="field__label" for="rules-query">搜索</label>
        <div class="search-row">
          <input
            id="rules-query"
            v-model="queryInput"
            class="input"
            type="search"
            placeholder="按 ruleKey / 名称 / 说明搜索"
            data-testid="rules-query"
          />
          <button type="submit" class="btn btn--secondary btn--sm" data-testid="rules-search">
            <Search :size="14" aria-hidden="true" />
            搜索
          </button>
        </div>
      </form>

      <div class="filter-actions">
        <button type="button" class="btn btn--ghost btn--sm" data-testid="rules-reset" @click="resetFilters">
          <X :size="14" aria-hidden="true" />
          重置筛选
        </button>
      </div>
    </div>

    <div
      v-if="loadError !== null && rules.length > 0"
      class="alert alert--warning table-alert"
      role="status"
      data-testid="rules-load-warning"
    >
      <CircleAlert :size="16" aria-hidden="true" />
      <div class="alert__body">
        <p class="alert__title">刷新失败：{{ loadError.message }}</p>
        <p>当前展示的是上一次成功加载的数据，可点击“刷新”重试。</p>
      </div>
    </div>

    <StatePanel
      v-if="loadError !== null && rules.length === 0 && !loading"
      :tone="loadError.status === 403 ? 'warning' : 'danger'"
      :title="loadErrorTitle"
      :description="loadErrorDescription"
    >
      <button v-if="loadError.status !== 403" type="button" class="btn btn--primary" @click="refresh">
        <RefreshCw :size="16" aria-hidden="true" />
        重新加载
      </button>
      <span v-if="loadError.requestId !== ''" class="error-ref">请求编号：{{ loadError.requestId }}</span>
    </StatePanel>

    <template v-else>
      <div class="table-wrap" :class="{ 'is-loading': loading }" :aria-busy="loading">
        <table class="data-table rules-table" data-testid="rules-table">
          <thead>
            <tr>
              <th>规则</th>
              <th>模块</th>
              <th>版本</th>
              <th>算法版本</th>
              <th>状态</th>
              <th>更新时间</th>
              <th class="col-actions">操作</th>
            </tr>
          </thead>
          <tbody v-if="loading && rules.length === 0">
            <tr v-for="n in 4" :key="n" class="skeleton-row" aria-hidden="true">
              <td><span class="skeleton skeleton--cell skeleton--cell-lg"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
            </tr>
          </tbody>
          <tbody v-else-if="rules.length === 0">
            <tr>
              <td colspan="7" class="empty-cell">
                <StatePanel
                  compact
                  :icon="ListFilter"
                  :title="appliedQuery === '' && moduleFilter === '' && statusFilter === '' ? '暂无规则版本' : '没有匹配的规则版本'"
                  :description="appliedQuery === '' && moduleFilter === '' && statusFilter === '' ? (canManage ? '可点击“新建草稿”创建第一条规则；或调整筛选查看已有版本。' : '当前没有可查看的规则版本。') : '请调整模块、状态或搜索关键字后重试。'"
                />
              </td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr
              v-for="rule in rules"
              :key="rule.id"
              :data-rule-id="rule.id"
              :class="{ 'is-highlight': rule.id === highlightId }"
            >
              <td>
                <span class="rule-name">{{ rule.name || '—' }}</span>
                <code class="rule-key">{{ rule.ruleKey }}</code>
                <span v-if="rule.basedOnId" class="rule-based">基于历史版本回滚起草</span>
              </td>
              <td>
                <span class="rule-module">{{ moduleLabel(rule.module) }}</span>
                <code class="rule-module-code">{{ rule.module }}</code>
              </td>
              <td><span class="version-chip">v{{ rule.version }}</span></td>
              <td><code class="rule-algo">{{ rule.algorithmVersion }}</code></td>
              <td>
                <StatusBadge :tone="ruleStatusMeta(rule.status).tone">
                  {{ ruleStatusMeta(rule.status).label }}
                </StatusBadge>
              </td>
              <td>
                <span class="rule-time">{{ formatDateTime(rule.updatedAt ?? rule.createdAt) }}</span>
                <span v-if="rule.createdByEmail || rule.createdBy" class="rule-creator">{{ rule.createdByEmail ?? rule.createdBy }}</span>
              </td>
              <td class="col-actions">
                <div class="row-actions">
                  <button
                    type="button"
                    class="btn btn--ghost btn--sm"
                    :data-testid="`rule-detail-${rule.id}`"
                    @click="openDetail(rule)"
                  >
                    查看
                  </button>
                  <button
                    v-if="canManage && isRuleEditable(rule.status)"
                    type="button"
                    class="btn btn--ghost btn--sm"
                    :data-testid="`rule-edit-${rule.id}`"
                    @click="openEdit(rule)"
                  >
                    <Pencil :size="13" aria-hidden="true" />
                    编辑
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar
        v-if="total > 0 && (!loading || rules.length > 0)"
        :total="total"
        :limit="PAGE_SIZE"
        :offset="offset"
        :disabled="loading"
        @change="changePage"
      />
    </template>

    <RuleFormDrawer
      :open="formOpen"
      :mode="formMode"
      :rule="formRule"
      :algorithms="algorithms"
      @close="formOpen = false"
      @saved="handleSaved"
    />

    <RuleDetailDrawer
      :open="detailOpen"
      :rule-id="detailId"
      :algorithms="algorithms"
      :can-manage="canManage"
      @close="detailOpen = false"
      @changed="handleDetailChanged"
      @edit="editFromDetail"
      @rolled-back="handleRolledBack"
    />
  </section>
</template>

<style scoped>
.rules-list-panel {
  overflow: hidden;
}

.panel-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 10px 14px;
  padding: 14px 20px;
  border-bottom: 1px solid #edf1f4;
  background: #fbfcfd;
}

.filter-field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  flex: 0 1 170px;
  min-width: 140px;
}

.filter-field--search {
  flex: 2 1 280px;
}

.search-row {
  display: flex;
  gap: 6px;
}

.search-row .input {
  flex: 1;
  min-width: 0;
}

.filter-actions {
  display: flex;
  align-items: center;
  padding-bottom: 3px;
}

.table-alert {
  margin: 12px 16px 0;
}

.table-wrap.is-loading {
  opacity: 0.55;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.rules-table {
  min-width: 960px;
}

.rule-name {
  display: block;
  color: #1c3247;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
}

.rule-key {
  display: inline-block;
  margin-top: 1px;
  color: #1f6f66;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.rule-based {
  display: block;
  margin-top: 1px;
  color: #8a5d14;
  font-size: 10.5px;
}

.rule-module {
  display: block;
  color: #33495c;
  font-size: 12.5px;
}

.rule-module-code {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10px;
}

.version-chip {
  color: #3c5265;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.rule-algo {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 11px;
}

.rule-time {
  display: block;
  color: #4e6274;
  font-size: 12px;
  white-space: nowrap;
}

.rule-creator {
  display: block;
  max-width: 180px;
  overflow: hidden;
  color: #8a9aa8;
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.col-actions {
  text-align: right !important;
  white-space: nowrap;
}

.row-actions {
  display: inline-flex;
  gap: 2px;
}

.empty-cell {
  padding: 18px 20px !important;
  background: #ffffff;
}

.error-ref {
  color: #7c8d9c;
  font-family: var(--font-mono);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}

.skeleton--cell {
  display: block;
  width: 84%;
  height: 13px;
}

.skeleton--cell-lg {
  width: 78%;
  height: 34px;
}

.skeleton--cell-sm {
  width: 46px;
}

.skeleton--cell-md {
  width: 88px;
}

@media (max-width: 640px) {
  .filter-bar {
    padding: 12px 14px;
  }
}
</style>
