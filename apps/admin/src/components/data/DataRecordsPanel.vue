<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { DataRecord, DataSource, DatasetImpact, DatasetSchema } from '@mingli/contracts'
import {
  Activity,
  CircleAlert,
  Database,
  Download,
  FileUp,
  FolderTree,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  X,
} from 'lucide-vue-next'

import { dataApi, RECORD_PAGE_SIZE } from '../../api/data'
import { toApiError, type ApiError } from '../../api/client'
import PaginationBar from '../PaginationBar.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import RecordDetailDrawer from './RecordDetailDrawer.vue'
import RecordFormDrawer from './RecordFormDrawer.vue'
import { authorizationMeta, recordTitle, reviewStatusMeta } from '../../lib/dataCenter'
import { triggerBrowserDownload } from '../../lib/download'
import { formatDateTime, formatNumber } from '../../lib/format'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  datasets: DatasetSchema[]
  sources: DataSource[]
  canManage: boolean
}>()

const emit = defineEmits<{
  openImports: []
  changed: []
}>()

const PAGE_SIZE = RECORD_PAGE_SIZE

const selectedDataset = ref(props.datasets[0]?.key ?? '')
const queryInput = ref('')
const appliedQuery = ref('')
const activeFilter = ref('')
const reviewFilter = ref('')
const records = ref<DataRecord[]>([])
const total = ref(0)
const offset = ref(0)
const loading = ref(true)
const loadError = ref<ApiError | null>(null)

const formOpen = ref(false)
const formMode = ref<'create' | 'edit'>('create')
const formRecord = ref<DataRecord | null>(null)
const detailOpen = ref(false)
const detailId = ref<string | null>(null)
const impact = ref<DatasetImpact | null>(null)
const impactLoading = ref(false)
const impactError = ref<ApiError | null>(null)

let loadSequence = 0
let impactSequence = 0

const currentSchema = computed(
  () => props.datasets.find((dataset) => dataset.key === selectedDataset.value) ?? null,
)
const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看资料记录的权限' : '资料记录加载失败',
)
const selectedDatasetName = computed(() => currentSchema.value?.name ?? selectedDataset.value)

function sourceLabel(record: DataRecord): string {
  const source = props.sources.find((item) => item.id === record.sourceId)
  if (source === undefined) return record.sourceId === '' ? '—' : record.sourceId
  return source.name
}

function sourceAuthorization(record: DataRecord): string {
  const source = props.sources.find((item) => item.id === record.sourceId)
  return source === undefined ? '' : authorizationMeta(source.authorizationStatus).label
}

async function load(): Promise<void> {
  const dataset = selectedDataset.value
  const sequence = ++loadSequence
  if (dataset === '') {
    records.value = []
    total.value = 0
    loading.value = false
    return
  }
  loading.value = true
  loadError.value = null
  try {
    let response = await dataApi.records({
      dataset,
      query: appliedQuery.value,
      active: activeFilter.value,
      reviewStatus: reviewFilter.value,
      limit: PAGE_SIZE,
      offset: offset.value,
    })
    // The dataset may shrink while the operator is on a later page: clamp to the last page.
    if (response.items.length === 0 && response.total > 0 && offset.value > 0) {
      offset.value = Math.max(0, Math.floor((response.total - 1) / PAGE_SIZE) * PAGE_SIZE)
      response = await dataApi.records({
        dataset,
        query: appliedQuery.value,
        active: activeFilter.value,
        reviewStatus: reviewFilter.value,
        limit: PAGE_SIZE,
        offset: offset.value,
      })
    }
    if (sequence !== loadSequence) return
    records.value = response.items
    total.value = response.total
  } catch (caught) {
    if (sequence !== loadSequence) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) {
      loadError.value = apiError
      if (records.value.length === 0) total.value = 0
    }
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

async function loadImpact(): Promise<void> {
  const dataset = selectedDataset.value
  const sequence = ++impactSequence
  impactError.value = null
  if (dataset === '') {
    impact.value = null
    impactLoading.value = false
    return
  }
  impactLoading.value = true
  try {
    const response = await dataApi.datasetImpact(dataset)
    if (sequence !== impactSequence) return
    impact.value = response
  } catch (caught) {
    if (sequence !== impactSequence) return
    impact.value = null
    impactError.value = toApiError(caught)
  } finally {
    if (sequence === impactSequence) impactLoading.value = false
  }
}

watch(
  [selectedDataset, activeFilter, reviewFilter],
  () => {
    offset.value = 0
    void load()
  },
  { immediate: true },
)

watch(selectedDataset, () => {
  appliedQuery.value = ''
  queryInput.value = ''
  detailOpen.value = false
  detailId.value = null
  void loadImpact()
})

onMounted(() => {
  void loadImpact()
})

watch(queryInput, () => {
  if (queryInput.value.trim() === '' && appliedQuery.value !== '') {
    appliedQuery.value = ''
    offset.value = 0
    void load()
  }
})

function applySearch(): void {
  appliedQuery.value = queryInput.value.trim()
  offset.value = 0
  void load()
}

function resetFilters(): void {
  queryInput.value = ''
  appliedQuery.value = ''
  activeFilter.value = ''
  reviewFilter.value = ''
  // Watchers on active/review trigger the reload; when they were already empty, run it here.
  offset.value = 0
  void load()
}

function refresh(): void {
  void load()
  void loadImpact()
}

function changePage(next: number): void {
  if (loading.value) return
  offset.value = next
  void load()
}

function openCreate(): void {
  if (!props.canManage) return
  formMode.value = 'create'
  formRecord.value = null
  formOpen.value = true
}

function openEdit(record: DataRecord): void {
  if (!props.canManage) return
  formMode.value = 'edit'
  formRecord.value = record
  formOpen.value = true
}

function openDetail(record: DataRecord): void {
  detailId.value = record.id
  detailOpen.value = true
}

function editFromDetail(record: DataRecord): void {
  detailOpen.value = false
  formMode.value = 'edit'
  formRecord.value = record
  formOpen.value = true
}

async function handleSaved(): Promise<void> {
  formOpen.value = false
  formRecord.value = null
  pushToast({
    tone: 'success',
    title: formMode.value === 'create' ? '记录已创建' : '记录已保存',
    message: '记录已写入新的不可变版本，列表正在刷新。',
  })
  offset.value = 0
  await load()
  emit('changed')
}

function handleDetailChanged(): void {
  void load()
  emit('changed')
}

function exportRecords(format: 'csv' | 'json' | 'xlsx'): void {
  if (!props.canManage || selectedDataset.value === '') return
  triggerBrowserDownload(dataApi.exportUrl(selectedDataset.value, format))
  pushToast({
    tone: 'info',
    title: `开始导出 ${format.toUpperCase()}`,
    message: `将下载数据集 ${selectedDataset.value} 当前启用（active）的记录；导出为同源 GET 下载。`,
  })
}

const EXPORTS: { format: 'csv' | 'json' | 'xlsx'; label: string }[] = [
  { format: 'csv', label: 'CSV' },
  { format: 'json', label: 'JSON' },
  { format: 'xlsx', label: 'XLSX' },
]
</script>

<template>
  <section class="panel records-panel" data-testid="records-panel">
    <div class="panel__header">
      <div>
        <h2 class="panel__title">
          <FolderTree :size="17" aria-hidden="true" />
          资料记录
        </h2>
        <p class="panel__subtitle">
          按数据集查看记录、审核状态与版本。当前数据集：{{ selectedDatasetName }}
          <template v-if="currentSchema !== null">
            · 预置 {{ currentSchema.fields.length }} 个字段
            <template v-if="currentSchema.recordCount !== undefined"> · 共 {{ formatNumber(currentSchema.recordCount) }} 条记录</template>
          </template>
        </p>
      </div>
      <div class="panel-actions">
        <button type="button" class="btn btn--secondary btn--sm" :disabled="loading" @click="refresh">
          <RefreshCw :size="14" :class="{ spin: loading }" aria-hidden="true" />
          刷新
        </button>
        <template v-if="canManage">
          <button
            type="button"
            class="btn btn--secondary btn--sm"
            data-testid="records-open-imports"
            @click="emit('openImports')"
          >
            <FileUp :size="14" aria-hidden="true" />
            导入资料
          </button>
          <button type="button" class="btn btn--primary btn--sm" data-testid="records-create" @click="openCreate">
            <Plus :size="14" aria-hidden="true" />
            新增记录
          </button>
        </template>
      </div>
    </div>

    <div class="filter-bar">
      <div class="filter-field">
        <label class="field__label" for="records-dataset">数据集</label>
        <select id="records-dataset" v-model="selectedDataset" class="input" data-testid="records-dataset">
          <option v-for="dataset in datasets" :key="dataset.key" :value="dataset.key">
            {{ dataset.name || dataset.key }}（{{ dataset.key }}）
          </option>
        </select>
      </div>

      <form class="filter-field filter-field--search" novalidate @submit.prevent="applySearch">
        <label class="field__label" for="records-query">搜索</label>
        <div class="search-row">
          <input
            id="records-query"
            v-model="queryInput"
            class="input"
            type="search"
            placeholder="按记录键 / 标题 / 内容关键字"
            data-testid="records-query"
          />
          <button type="submit" class="btn btn--secondary btn--sm" data-testid="records-search">
            <Search :size="14" aria-hidden="true" />
            搜索
          </button>
        </div>
      </form>

      <div class="filter-field filter-field--narrow">
        <label class="field__label" for="records-active">启用状态</label>
        <select id="records-active" v-model="activeFilter" class="input" data-testid="records-active">
          <option value="">全部</option>
          <option value="true">已启用</option>
          <option value="false">已停用</option>
        </select>
      </div>

      <div class="filter-field filter-field--narrow">
        <label class="field__label" for="records-review">审核状态</label>
        <select id="records-review" v-model="reviewFilter" class="input" data-testid="records-review">
          <option value="">全部</option>
          <option value="draft">草稿</option>
          <option value="in_review">待审核</option>
          <option value="approved">已通过</option>
          <option value="rejected">已驳回</option>
        </select>
      </div>

      <div class="filter-actions">
        <button type="button" class="btn btn--ghost btn--sm" data-testid="records-reset" @click="resetFilters">
          <X :size="14" aria-hidden="true" />
          重置筛选
        </button>
      </div>
    </div>

    <div v-if="canManage" class="export-bar">
      <span class="export-bar__label">
        <Download :size="14" aria-hidden="true" />
        导出当前启用记录（{{ selectedDataset }}）
      </span>
      <div class="export-bar__buttons">
        <button
          v-for="item in EXPORTS"
          :key="item.format"
          type="button"
          class="btn btn--secondary btn--sm"
          :data-testid="`export-${item.format}`"
          @click="exportRecords(item.format)"
        >
          {{ item.label }}
        </button>
      </div>
      <span class="export-bar__hint">同源 GET 下载，依赖管理员 Cookie；仅导出 active 记录。</span>
    </div>

    <section class="impact-bar" data-testid="records-impact-panel" aria-live="polite">
      <div class="impact-bar__head">
        <span class="impact-bar__title">
          <Activity :size="14" aria-hidden="true" />
          变更前影响分析
        </span>
        <span class="impact-bar__badge">自动重算：否</span>
        <button
          type="button"
          class="btn btn--ghost btn--sm"
          :disabled="impactLoading"
          data-testid="records-impact-refresh"
          @click="loadImpact"
        >
          <RefreshCw :size="13" :class="{ spin: impactLoading }" aria-hidden="true" />
          刷新影响
        </button>
      </div>
      <p v-if="impactLoading && impact === null" class="impact-bar__text">正在加载影响分析…</p>
      <p v-else-if="impactError !== null" class="impact-bar__text impact-bar__text--error">
        影响分析加载失败：{{ impactError.message }}（不阻塞记录查看）
      </p>
      <template v-else-if="impact !== null">
        <p class="impact-bar__text">
          引用该数据集的规则版本：{{ impact.rules.length }} 个（已发布 {{ impact.publishedRules }} 个）
          <template v-if="impact.modules.length > 0"> · 受影响模块：{{ impact.modules.join('、') }}</template>
          <template v-if="impact.affectedFields.length > 0"> · 受影响字段：{{ impact.affectedFields.join('、') }}</template>
        </p>
        <p v-if="impact.rules.length === 0" class="impact-bar__text impact-bar__text--muted">
          当前没有规则版本在 dataRefs 中引用该数据集。
        </p>
        <ul v-else class="impact-bar__rules">
          <li v-for="rule in impact.rules" :key="rule.id">
            {{ rule.ruleKey }}@{{ rule.version }}（{{ rule.status }} · {{ rule.module }}）
          </li>
        </ul>
        <p class="impact-bar__text">
          历史结果引用：{{ impact.history.supported ? impact.history.note : '暂不可统计。' + impact.history.note }}
        </p>
        <p class="impact-bar__text impact-bar__text--muted">{{ impact.note }}</p>
      </template>
    </section>

    <div
      v-if="loadError !== null && records.length > 0"
      class="alert alert--warning table-alert"
      role="status"
      data-testid="records-load-warning"
    >
      <CircleAlert :size="16" aria-hidden="true" />
      <div class="alert__body">
        <p class="alert__title">刷新失败：{{ loadError.message }}</p>
        <p>当前展示的是上一次成功加载的数据；可点击“刷新”重试。</p>
      </div>
    </div>

    <StatePanel
      v-if="loadError !== null && records.length === 0 && !loading"
      :tone="loadError.status === 403 ? 'warning' : 'danger'"
      :title="loadErrorTitle"
      :description="loadError.status === 403 ? '当前账号缺少 admin.data.read 权限，无法读取资料记录。' : `${loadError.message} 请稍后重试或检查后端资料中心。`"
    >
      <button v-if="loadError.status !== 403" type="button" class="btn btn--primary" @click="refresh">
        <RefreshCw :size="16" aria-hidden="true" />
        重新加载
      </button>
    </StatePanel>

    <template v-else>
      <div class="table-wrap" :class="{ 'is-loading': loading }" :aria-busy="loading">
        <table class="data-table records-table" data-testid="records-table">
          <thead>
            <tr>
              <th>记录键</th>
              <th>标题</th>
              <th>来源</th>
              <th>版本</th>
              <th>审核状态</th>
              <th>启用</th>
              <th>更新时间</th>
              <th class="col-actions">操作</th>
            </tr>
          </thead>
          <tbody v-if="loading && records.length === 0">
            <tr v-for="n in 4" :key="n" class="skeleton-row" aria-hidden="true">
              <td><span class="skeleton skeleton--cell"></span></td>
              <td><span class="skeleton skeleton--cell"></span></td>
              <td><span class="skeleton skeleton--cell"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
              <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
            </tr>
          </tbody>
          <tbody v-else-if="records.length === 0">
            <tr>
              <td colspan="8" class="empty-cell">
                <StatePanel
                  compact
                  :icon="Database"
                  :title="appliedQuery === '' ? '暂无资料记录' : '没有匹配的记录'"
                  :description="appliedQuery === '' ? (canManage ? '可点击“新增记录”手工录入，或到“导入批次”通过预览导入 CSV / XLSX / JSON。R1 数据集默认不预置任何虚构业务数据。' : '当前数据集下暂无记录。') : '请调整搜索关键字或筛选条件后重试。'"
                />
              </td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr v-for="record in records" :key="record.id" :data-record-id="record.id">
              <td>
                <code class="record-key" :title="record.key">{{ record.key }}</code>
              </td>
              <td>
                <span class="record-title" :title="recordTitle(record)">{{ recordTitle(record) }}</span>
              </td>
              <td>
                <span class="record-source" :title="record.sourceId">{{ sourceLabel(record) }}</span>
                <span v-if="sourceAuthorization(record) !== ''" class="record-source__auth">
                  授权：{{ sourceAuthorization(record) }}
                </span>
              </td>
              <td>
                <span class="version-chip">v{{ record.version }}</span>
              </td>
              <td>
                <StatusBadge :tone="reviewStatusMeta(record.reviewStatus).tone">
                  {{ reviewStatusMeta(record.reviewStatus).label }}
                </StatusBadge>
              </td>
              <td>
                <StatusBadge :tone="record.active ? 'success' : 'neutral'" :dot="false">
                  {{ record.active ? '启用' : '停用' }}
                </StatusBadge>
              </td>
              <td>
                <span class="record-time">{{ formatDateTime(record.updatedAt ?? record.createdAt) }}</span>
              </td>
              <td class="col-actions">
                <div class="row-actions">
                  <button
                    type="button"
                    class="btn btn--ghost btn--sm"
                    :data-testid="`record-detail-${record.id}`"
                    @click="openDetail(record)"
                  >
                    查看
                  </button>
                  <button
                    v-if="canManage && record.reviewStatus !== 'in_review'"
                    type="button"
                    class="btn btn--ghost btn--sm"
                    :data-testid="`record-edit-${record.id}`"
                    @click="openEdit(record)"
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
        v-if="total > 0 && (!loading || records.length > 0)"
        :total="total"
        :limit="PAGE_SIZE"
        :offset="offset"
        :disabled="loading"
        @change="changePage"
      />
    </template>

    <RecordFormDrawer
      :open="formOpen"
      :mode="formMode"
      :record="formRecord"
      :datasets="datasets"
      :sources="sources"
      :default-dataset="selectedDataset"
      @close="formOpen = false"
      @saved="handleSaved"
    />

    <RecordDetailDrawer
      :open="detailOpen"
      :record-id="detailId"
      :sources="sources"
      :can-manage="canManage"
      @close="detailOpen = false"
      @changed="handleDetailChanged"
      @edit="editFromDetail"
    />
  </section>
</template>

<style scoped>
.records-panel {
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
  min-width: 150px;
  flex: 1 1 160px;
}

.filter-field--search {
  flex: 2 1 280px;
}

.filter-field--narrow {
  flex: 0 1 130px;
  min-width: 120px;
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

.export-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  padding: 10px 20px;
  border-bottom: 1px solid #edf1f4;
  background: #f8fafb;
}

.export-bar__label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #4e6274;
  font-size: 12px;
  font-weight: 600;
}

.export-bar__buttons {
  display: flex;
  gap: 6px;
}

.export-bar__hint {
  color: #8595a3;
  font-size: 11px;
  line-height: 1.5;
}

.impact-bar {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 11px 20px;
  border-bottom: 1px solid #edf1f4;
  background: #f6fafb;
}

.impact-bar__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.impact-bar__title {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #2f5c70;
  font-size: 12px;
  font-weight: 700;
}

.impact-bar__badge {
  border-radius: 999px;
  padding: 2px 8px;
  background: #edf5f8;
  color: #2f5c70;
  font-size: 11px;
  font-weight: 600;
}

.impact-bar__text {
  margin: 0;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.impact-bar__text--muted {
  color: #7a8c9b;
}

.impact-bar__text--error {
  color: #9a5b13;
}

.impact-bar__rules {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  margin: 0;
  padding-left: 16px;
  color: #3f5566;
  font-size: 11.5px;
  line-height: 1.6;
}

.table-alert {
  margin: 12px 16px 0;
}

.table-wrap.is-loading {
  opacity: 0.55;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.records-table {
  min-width: 980px;
}

.record-key {
  display: inline-block;
  max-width: 220px;
  overflow: hidden;
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}

.record-title {
  display: -webkit-box;
  max-width: 200px;
  overflow: hidden;
  color: #33495c;
  font-size: 12.5px;
  line-height: 1.6;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.record-source {
  display: block;
  max-width: 180px;
  overflow: hidden;
  color: #3c5265;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.record-source__auth {
  display: block;
  margin-top: 1px;
  color: #8a9aa8;
  font-size: 10.5px;
}

.version-chip {
  color: #3c5265;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.record-time {
  color: #4e6274;
  font-size: 12px;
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

.skeleton--cell {
  display: block;
  width: 84%;
  height: 13px;
}

.skeleton--cell-sm {
  width: 46px;
}

.skeleton--cell-md {
  width: 92px;
}

@media (max-width: 640px) {
  .filter-bar,
  .export-bar {
    padding: 12px 14px;
  }
}
</style>
