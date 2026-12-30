<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import type {
  DataSource,
  DatasetSchema,
  ImportBatch,
  ImportPreview,
  ImportPreviewError,
} from '@mingli/contracts'
import {
  Activity,
  ArrowRight,
  CheckCircle2,
  CircleAlert,
  CircleCheck,
  Download,
  FileSpreadsheet,
  FileUp,
  History,
  LoaderCircle,
  RefreshCw,
  RotateCcw,
  Upload,
  X,
} from 'lucide-vue-next'

import { dataApi, IMPORT_PAGE_SIZE } from '../../api/data'
import { ApiError, toApiError } from '../../api/client'
import { triggerBrowserDownload, triggerTextDownload } from '../../lib/download'
import PaginationBar from '../PaginationBar.vue'
import SlideOver from '../SlideOver.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import {
  applyBlockedReason,
  detectImportFormat,
  formatFileSize,
  importMappingOptions,
  importStatusMeta,
  validateImportFile,
} from '../../lib/dataCenter'
import { formatDateTime, formatNumber, shortId } from '../../lib/format'
import { buildErrorReportCsv, errorReportFileName } from '../../lib/importReport'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  datasets: DatasetSchema[]
  sources: DataSource[]
  canManage: boolean
}>()

const emit = defineEmits<{
  imported: []
}>()

// ------------------------------------------------------------- upload state
const datasetId = ref(props.datasets[0]?.key ?? '')
const sourceId = ref('')
const skipInvalidRows = ref(false)
const file = ref<File | null>(null)
const fileError = ref('')
const formError = ref('')
const fileInputKey = ref(0)

const mapping = reactive<Record<string, string>>({})
const preview = ref<ImportPreview | null>(null)
const previewError = ref<ApiError | null>(null)
const previewBusy = ref(false)
const blockedMessage = ref('')
const applyBusy = ref(false)
const applyError = ref<ApiError | null>(null)
const appliedBatch = ref<ImportBatch | null>(null)

let disposed = false

// -------------------------------------------------------------- batch state
const batches = ref<ImportBatch[]>([])
const batchTotal = ref(0)
const batchOffset = ref(0)
const batchLoading = ref(true)
const batchError = ref<ApiError | null>(null)

const detailOpen = ref(false)
const detailId = ref<string | null>(null)
const detail = ref<ImportBatch | null>(null)
const detailLoading = ref(false)
const detailError = ref<ApiError | null>(null)
const rollbackOpen = ref(false)
const rollbackBusy = ref(false)
const rollbackError = ref<ApiError | null>(null)

let batchSequence = 0
let detailSequence = 0

const schema = computed<DatasetSchema | null>(
  () => props.datasets.find((dataset) => dataset.key === datasetId.value) ?? null,
)
const mappingOptions = computed(() => importMappingOptions(schema.value?.fields ?? []))
const selectedSourceName = computed(
  () => props.sources.find((source) => source.id === sourceId.value)?.name ?? '',
)

const compactMapping = (input: Record<string, string>): Record<string, string> => {
  const out: Record<string, string> = {}
  for (const [column, target] of Object.entries(input)) {
    if (target !== '') out[column] = target
  }
  return out
}

// The API returns its mapping map with Go's sorted JSON keys while the form
// rebuilds entries in file-column order. Compare by sorted column/target pairs
// so an untouched fresh preview is never reported as dirty because of key order.
function mappingKey(input: Record<string, string>): string {
  return JSON.stringify(
    Object.keys(input)
      .filter((column) => input[column] !== '')
      .sort()
      .map((column) => [column, input[column]]),
  )
}
const previewMappingKey = computed(() =>
  preview.value === null ? '' : mappingKey(preview.value.mapping),
)
const currentMappingKey = computed(() => mappingKey(mapping))
const mappingDirty = computed(
  () => preview.value !== null && previewMappingKey.value !== currentMappingKey.value,
)
const skipDirty = computed(() => {
  const current = preview.value
  if (current === null || current.skipInvalidRows === undefined) return false
  return current.skipInvalidRows !== skipInvalidRows.value
})
const previewStale = computed(() => mappingDirty.value || skipDirty.value)
const applyErrorLines = computed(() =>
  applyError.value === null ? [] : describeErrorDetails(applyError.value.details),
)
const rollbackErrorLines = computed(() =>
  rollbackError.value === null ? [] : describeErrorDetails(rollbackError.value.details),
)
const detailErrorLines = computed(() =>
  detailError.value === null ? [] : describeErrorDetails(detailError.value.details),
)
const batchSkippedErrors = computed<ImportPreviewError[]>(() =>
  (detail.value?.rows ?? []).flatMap((row) => row.errors ?? []),
)

function onFileChange(event: Event): void {
  const input = event.target as HTMLInputElement
  const chosen = input.files?.[0] ?? null
  fileError.value = ''
  formError.value = ''
  blockedMessage.value = ''
  appliedBatch.value = null
  preview.value = null
  previewError.value = null
  applyError.value = null
  if (chosen === null) {
    file.value = null
    return
  }
  const problem = validateImportFile(chosen)
  if (problem !== null) {
    file.value = null
    fileError.value = problem
    input.value = ''
    return
  }
  file.value = chosen
  for (const key of Object.keys(mapping)) delete mapping[key]
}

const TEMPLATE_FORMATS: { format: 'csv' | 'xlsx'; label: string }[] = [
  { format: 'csv', label: 'CSV 模板' },
  { format: 'xlsx', label: 'XLSX 模板' },
]

function downloadTemplate(format: 'csv' | 'xlsx'): void {
  if (!props.canManage || datasetId.value === '') return
  triggerBrowserDownload(dataApi.importTemplateUrl(datasetId.value, format))
  pushToast({
    tone: 'info',
    title: `开始下载 ${format.toUpperCase()} 导入模板`,
    message: `模板仅包含 ${datasetId.value} 的表头与字段说明，不包含任何业务数据。`,
  })
}

function downloadPreviewErrorReport(): void {
  const current = preview.value
  if (current === null || current.errors.length === 0) return
  const filename = errorReportFileName('errors', current.datasetId || datasetId.value)
  triggerTextDownload(filename, buildErrorReportCsv(current.errors))
  pushToast({
    tone: 'info',
    title: '已生成错误行报告',
    message: `共 ${current.errors.length} 条错误明细（${current.errorRows} 行错误）已导出为 ${filename}；请修正源文件后重新预览。`,
  })
}

function downloadBatchSkippedReport(): void {
  const current = detail.value
  if (current === null) return
  const errors = batchSkippedErrors.value
  if (errors.length === 0) return
  const filename = errorReportFileName('skipped', current.datasetId)
  triggerTextDownload(filename, buildErrorReportCsv(errors))
  pushToast({
    tone: 'info',
    title: '已生成跳过行报告',
    message: `批次 ${shortId(current.id, 12)} 的 ${errors.length} 条跳过错误明细已导出为 ${filename}。`,
  })
}

// Changing the dataset or default source invalidates the current preview.
watch([datasetId, sourceId], () => {
  preview.value = null
  previewError.value = null
  blockedMessage.value = ''
  appliedBatch.value = null
  for (const key of Object.keys(mapping)) delete mapping[key]
})

function buildPreviewMapping(raw: Record<string, string>): Record<string, string> {
  const out: Record<string, string> = {}
  for (const column of preview.value?.columns ?? []) out[column] = raw[column] ?? ''
  return out
}

async function runPreview(): Promise<void> {
  if (previewBusy.value || applyBusy.value || !props.canManage) return
  formError.value = ''
  previewError.value = null
  blockedMessage.value = ''
  applyError.value = null
  appliedBatch.value = null
  if (datasetId.value === '') {
    formError.value = '请先选择要导入的数据集。'
    return
  }
  if (file.value === null) {
    formError.value = '请先选择要导入的 .csv、.xlsx 或 .json 文件。'
    return
  }
  const format = detectImportFormat(file.value.name)
  if (format === null) {
    fileError.value = '仅支持 .csv、.xlsx、.json 文件，请重新选择。'
    return
  }
  // The first preview lets the backend auto-map; after that we send the explicit
  // (complete) mapping so ignored columns stay ignored.
  const explicitMapping = preview.value !== null || Object.keys(mapping).length > 0
  previewBusy.value = true
  try {
    const result = await dataApi.previewImport({
      file: file.value,
      datasetId: datasetId.value,
      format,
      mapping: explicitMapping ? compactMapping(mapping) : undefined,
      sourceId: sourceId.value === '' ? undefined : sourceId.value,
      skipInvalidRows: skipInvalidRows.value,
    })
    if (disposed) return
    preview.value = result
    for (const key of Object.keys(mapping)) delete mapping[key]
    Object.assign(mapping, buildPreviewMapping(result.mapping))
    if (result.columns.length === 0) {
      previewError.value = new ApiError({
        status: 422,
        code: 'empty_columns',
        message: '预览未识别到任何源列，请检查文件首行表头或文件格式。',
      })
    }
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) previewError.value = apiError
  } finally {
    if (!disposed) previewBusy.value = false
  }
}

async function handleApply(): Promise<void> {
  if (applyBusy.value || previewBusy.value || !props.canManage) return
  const current = preview.value
  const chosen = file.value
  if (current === null || chosen === null) return
  applyError.value = null
  blockedMessage.value = ''
  appliedBatch.value = null
  const format = detectImportFormat(chosen.name)
  if (format === null) return
  if (previewStale.value) {
    blockedMessage.value = '映射或“跳过错误行”选项已调整，请先重新预览，再确认导入。'
    return
  }
  const blocked = applyBlockedReason(current.errorRows, skipInvalidRows.value)
  if (blocked !== '') {
    blockedMessage.value = blocked
    return
  }
  if (current.canApply === false) {
    blockedMessage.value = '当前预览标记为不可导入，请根据预览提示调整映射或文件后重新预览。'
    return
  }
  applyBusy.value = true
  try {
    const batch = await dataApi.applyImport({
      file: chosen,
      datasetId: datasetId.value,
      format,
      mapping: compactMapping(mapping),
      sourceId: sourceId.value === '' ? undefined : sourceId.value,
      previewDigest: current.previewDigest,
      skipInvalidRows: skipInvalidRows.value,
    })
    if (disposed) return
    appliedBatch.value = batch
    pushToast({
      tone: 'success',
      title: '导入已完成',
      message: `批次 ${shortId(batch.id, 12)} 已写入：导入 ${batch.appliedRows ?? 0} 行，跳过 ${batch.skippedRows ?? 0} 行。`,
    })
    preview.value = null
    previewError.value = null
    blockedMessage.value = ''
    file.value = null
    fileError.value = ''
    fileInputKey.value += 1
    for (const key of Object.keys(mapping)) delete mapping[key]
    emit('imported')
    await loadBatches(0)
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) applyError.value = apiError
  } finally {
    if (!disposed) applyBusy.value = false
  }
}

// ------------------------------------------------------------------ batches

async function loadBatches(targetOffset = batchOffset.value): Promise<void> {
  const sequence = ++batchSequence
  batchLoading.value = true
  batchError.value = null
  batchOffset.value = targetOffset
  try {
    let response = await dataApi.imports({ limit: IMPORT_PAGE_SIZE, offset: targetOffset })
    if (response.items.length === 0 && response.total > 0 && targetOffset > 0) {
      const lastOffset = Math.max(0, Math.floor((response.total - 1) / IMPORT_PAGE_SIZE) * IMPORT_PAGE_SIZE)
      batchOffset.value = lastOffset
      response = await dataApi.imports({ limit: IMPORT_PAGE_SIZE, offset: lastOffset })
    }
    if (sequence !== batchSequence) return
    batches.value = response.items
    batchTotal.value = response.total
  } catch (caught) {
    if (sequence !== batchSequence) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) batchError.value = apiError
  } finally {
    if (sequence === batchSequence) batchLoading.value = false
  }
}

async function loadDetail(id: string): Promise<void> {
  const sequence = ++detailSequence
  detailLoading.value = true
  detailError.value = null
  try {
    const batch = await dataApi.importDetail(id)
    if (sequence !== detailSequence) return
    detail.value = batch
  } catch (caught) {
    if (sequence !== detailSequence) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) detailError.value = apiError
  } finally {
    if (sequence === detailSequence) detailLoading.value = false
  }
}

function openBatchDetail(id: string, withRollback = false): void {
  detailId.value = id
  detail.value = null
  detailError.value = null
  rollbackError.value = null
  rollbackOpen.value = withRollback
  detailOpen.value = true
  void loadDetail(id)
}

function closeDetail(): void {
  if (rollbackBusy.value) return
  detailOpen.value = false
  rollbackOpen.value = false
}

async function handleRollback(): Promise<void> {
  const batch = detail.value
  if (batch === null || rollbackBusy.value || !props.canManage) return
  rollbackBusy.value = true
  rollbackError.value = null
  try {
    const updated = await dataApi.rollbackImport(batch.id)
    detail.value = updated
    rollbackOpen.value = false
    if (appliedBatch.value?.id === updated.id) appliedBatch.value = null
    pushToast({
      tone: 'success',
      title: '批次已回滚',
      message: `恢复 ${updated.rollback?.restored.length ?? 0} 条、停用 ${updated.rollback?.retired.length ?? 0} 条、跳过 ${updated.rollback?.skipped.length ?? 0} 条冲突记录。`,
    })
    emit('imported')
    await loadBatches()
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) rollbackError.value = apiError
  } finally {
    rollbackBusy.value = false
  }
}

function batchActionLabel(action: string | undefined): string {
  switch (action) {
    case 'created':
      return '新建'
    case 'updated':
      return '更新'
    default:
      return action === undefined || action === '' ? '—' : action
  }
}

function batchRowStatusLabel(status: string | undefined): string {
  switch (status) {
    case 'applied':
      return '已写入'
    case 'skipped':
      return '已跳过'
    default:
      return status === undefined || status === '' ? '—' : status
  }
}

function rollbackStatusLabel(status: string | undefined): string {
  switch (status) {
    case 'restored':
      return '已恢复'
    case 'retired':
      return '已停用'
    case 'skipped':
      return '已跳过（冲突）'
    case '':
    case undefined:
      return '—'
    default:
      return status
  }
}

function rollbackReasonLabel(reason: string | undefined): string {
  switch (reason) {
    case 'version_conflict':
      return '版本冲突'
    default:
      return reason === undefined || reason === '' ? '—' : reason
  }
}

function canRollback(batch: ImportBatch | null): boolean {
  return props.canManage && batch !== null && batch.status !== 'rolled_back'
}

onMounted(() => {
  void loadBatches(0)
})

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <section class="imports-panel-wrap" data-testid="imports-panel">
    <!-- Import composer -->
    <section class="panel import-panel">
      <div class="panel__header">
        <div>
          <h2 class="panel__title">
            <Upload :size="17" aria-hidden="true" />
            导入资料
          </h2>
          <p class="panel__subtitle">
            先预览、再确认：上传 .csv / .xlsx / .json，调整列映射并查看行级错误与新增/更新影响，携带预览摘要确认后才会写入。
          </p>
        </div>
        <span class="limit-chip">单文件 ≤ 5 MiB · ≤ 500 行</span>
      </div>

      <div v-if="!canManage" class="readonly-note">
        <CircleAlert :size="15" aria-hidden="true" />
        当前账号仅可查看导入批次；上传、预览、确认导入与回滚需要 <code>admin.data.manage</code> 权限。
      </div>

      <div v-else class="import-body">
        <div class="template-bar" data-testid="import-template-bar">
          <span class="template-bar__label">
            <Download :size="14" aria-hidden="true" />
            导入模板（{{ datasetId }}）
          </span>
          <div class="template-bar__buttons">
            <button
              v-for="item in TEMPLATE_FORMATS"
              :key="item.format"
              type="button"
              class="btn btn--ghost btn--sm"
              :disabled="datasetId === ''"
              :data-testid="`import-template-${item.format}`"
              @click="downloadTemplate(item.format)"
            >
              {{ item.label }}
            </button>
          </div>
          <span class="template-bar__hint">仅表头与字段说明，不含业务数据；XLSX 的“字段说明”工作表不会被导入。</span>
        </div>

        <div class="import-form">
          <div class="field">
            <label class="field__label" for="import-dataset">
              目标数据集
              <span class="field__required" aria-hidden="true">*</span>
            </label>
            <select id="import-dataset" v-model="datasetId" class="input" data-testid="import-dataset">
              <option v-for="dataset in datasets" :key="dataset.key" :value="dataset.key">
                {{ dataset.name || dataset.key }}（{{ dataset.key }}）
              </option>
            </select>
            <p class="field__hint">
              {{ schema === null ? '请选择数据集。' : `字段：${schema.fields.map((field) => field.key).join('、') || '未定义'}` }}
            </p>
          </div>

          <div class="field">
            <label class="field__label" for="import-file">
              数据文件
              <span class="field__required" aria-hidden="true">*</span>
            </label>
            <label class="file-picker" :class="{ 'file-picker--error': fileError !== '' }">
              <FileSpreadsheet :size="17" aria-hidden="true" />
              <span class="file-picker__text">
                {{ file !== null ? `${file.name}（${formatFileSize(file.size)}）` : '选择 .csv / .xlsx / .json 文件' }}
              </span>
              <span class="file-picker__action">{{ file !== null ? '重新选择' : '浏览' }}</span>
              <input
                :key="fileInputKey"
                id="import-file"
                class="file-picker__input"
                type="file"
                accept=".csv,.xlsx,.json"
                data-testid="import-file"
                @change="onFileChange"
              />
            </label>
            <p v-if="fileError !== ''" class="field__error" role="alert" data-testid="import-file-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ fileError }}
            </p>
            <p v-else class="field__hint">首行须为表头；CSV / XLSX 表头可用字段 key 或中文 label，JSON 为对象数组。</p>
          </div>

          <div class="field">
            <label class="field__label" for="import-source">默认来源（可选）</label>
            <select id="import-source" v-model="sourceId" class="input" data-testid="import-source">
              <option value="">不设置默认来源（由文件 sourceId 列提供）</option>
              <option v-for="source in sources" :key="source.id" :value="source.id">
                {{ source.name }}（{{ source.code }}）
              </option>
            </select>
            <p class="field__hint">
              {{ sourceId === '' ? '未设置默认来源时，每一行必须映射或包含 sourceId。' : `默认来源：${selectedSourceName}；文件中的 sourceId 可覆盖它。` }}
            </p>
          </div>

          <div class="field field--check">
            <label class="check-row">
              <input
                v-model="skipInvalidRows"
                type="checkbox"
                data-testid="import-skip"
              />
              <span>
                <strong>跳过错误行</strong>
                <span class="check-row__hint">仅导入校验通过的行；未勾选时，存在错误行将拒绝导入。更改后需重新预览。</span>
              </span>
            </label>
          </div>
        </div>

        <div class="import-actions">
          <button
            type="button"
            class="btn btn--primary"
            :disabled="previewBusy || applyBusy"
            data-testid="import-preview"
            @click="runPreview"
          >
            <LoaderCircle v-if="previewBusy" :size="16" class="spin" aria-hidden="true" />
            <FileUp v-else :size="16" aria-hidden="true" />
            {{ previewBusy ? '正在预览…' : preview !== null ? '重新预览' : '预览导入' }}
          </button>
          <span class="import-actions__hint">预览只做校验与影响分析，不会写入数据库。</span>
        </div>

        <div v-if="formError !== ''" class="alert alert--danger" role="alert" data-testid="import-form-error">
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">{{ formError }}</div>
        </div>

        <div v-if="previewError !== null" class="alert alert--danger" role="alert" data-testid="import-preview-error">
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">预览失败：{{ previewError.message }}</p>
            <p v-for="(line, index) in describeErrorDetails(previewError.details)" :key="index" class="alert__hint">{{ line }}</p>
            <p v-if="previewError.requestId !== ''" class="alert__meta">
              错误代码：{{ previewError.code }} · 请求编号：{{ previewError.requestId }}
            </p>
          </div>
        </div>

        <div v-if="preview !== null" class="preview" data-testid="import-preview-result">
          <div class="preview__head">
            <h3 class="preview__title">
              <CheckCircle2 :size="16" aria-hidden="true" />
              预览结果
              <span class="preview__file">{{ preview.fileName ?? file?.name ?? '' }}</span>
            </h3>
            <span class="preview__id" :title="preview.previewDigest">摘要 {{ shortId(preview.previewDigest, 16) }}</span>
          </div>

          <div class="stat-grid" data-testid="preview-summary">
            <div class="stat-card">
              <span class="stat-card__label">总行数</span>
              <strong class="stat-card__value">{{ formatNumber(preview.totalRows) }}</strong>
            </div>
            <div class="stat-card stat-card--ok">
              <span class="stat-card__label">有效行</span>
              <strong class="stat-card__value">{{ formatNumber(preview.validRows) }}</strong>
            </div>
            <div class="stat-card" :class="preview.errorRows > 0 ? 'stat-card--danger' : ''">
              <span class="stat-card__label">错误行</span>
              <strong class="stat-card__value">{{ formatNumber(preview.errorRows) }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">预计新增</span>
              <strong class="stat-card__value">{{ formatNumber(preview.impact.create) }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">预计更新</span>
              <strong class="stat-card__value">{{ formatNumber(preview.impact.update) }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">将跳过</span>
              <strong class="stat-card__value">
                {{ formatNumber(preview.impact.skippedRows ?? (skipInvalidRows ? preview.errorRows : 0)) }}
              </strong>
            </div>
          </div>

          <div v-if="preview.dataImpact" class="import-impact" data-testid="import-data-impact">
            <div class="import-impact__head">
              <span class="import-impact__title">
                <Activity :size="14" aria-hidden="true" />
                变更前规则影响
              </span>
              <span class="import-impact__badge">自动重算：否</span>
            </div>
            <p class="import-impact__text">
              引用该数据集的规则版本：{{ preview.dataImpact.rules.length }} 个（已发布
              {{ preview.dataImpact.publishedRules }} 个）
              <template v-if="preview.dataImpact.modules.length > 0">
                · 受影响模块：{{ preview.dataImpact.modules.join('、') }}
              </template>
              <template v-if="preview.dataImpact.affectedFields.length > 0">
                · 受影响字段：{{ preview.dataImpact.affectedFields.join('、') }}
              </template>
            </p>
            <p
              v-if="preview.dataImpact.rules.length === 0"
              class="import-impact__text import-impact__text--muted"
            >
              当前没有规则版本在 dataRefs 中引用该数据集。
            </p>
            <ul v-else class="import-impact__rules">
              <li v-for="rule in preview.dataImpact.rules" :key="rule.id">
                {{ rule.ruleKey }}@{{ rule.version }}（{{ rule.status }} · {{ rule.module }}）
              </li>
            </ul>
            <p class="import-impact__text">
              历史结果引用：{{
                preview.dataImpact.history.supported
                  ? preview.dataImpact.history.note
                  : '暂不可统计。' + preview.dataImpact.history.note
              }}
            </p>
            <p class="import-impact__text import-impact__text--muted">{{ preview.dataImpact.note }}</p>
          </div>

          <div class="mapping-block">
            <div class="mapping-block__head">
              <h4>列映射</h4>
              <span class="mapping-block__hint">
                每个源列选择目标（记录键 / 来源 / 字段 / 忽略）；映射提供后即为完整映射，未列出的源列视为忽略。调整后需重新预览。
              </span>
            </div>
            <div v-if="preview.columns.length === 0" class="preview-empty">预览未返回源列，无法编辑映射。</div>
            <div v-else class="mapping-grid">
              <div v-for="column in preview.columns" :key="column" class="mapping-row">
                <code class="mapping-row__column" :title="column">{{ column }}</code>
                <ArrowRight :size="13" aria-hidden="true" class="mapping-row__arrow" />
                <select
                  v-model="mapping[column]"
                  class="input mapping-row__select"
                  :data-testid="`mapping-${column}`"
                  aria-label="映射目标"
                >
                  <option v-for="option in mappingOptions" :key="option.value" :value="option.value">
                    {{ option.label }}
                  </option>
                </select>
              </div>
            </div>
          </div>

          <div v-if="previewStale" class="alert alert--warning" role="status" data-testid="import-stale-warning">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              映射或“跳过错误行”选项已调整，当前预览摘要已失效。请点击“重新预览”生成新的摘要后再确认导入。
            </div>
          </div>

          <div
            v-if="preview.errorRows > 0 && !skipInvalidRows"
            class="alert alert--warning"
            role="alert"
            data-testid="import-error-warning"
          >
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">存在 {{ preview.errorRows }} 行错误，当前不会导入</p>
              <p>请修正文件或映射后重新预览；或勾选“跳过错误行”并重新预览，仅导入通过校验的有效行。</p>
            </div>
          </div>
          <div
            v-else-if="preview.errorRows > 0 && skipInvalidRows"
            class="alert alert--info"
            role="status"
            data-testid="import-skip-notice"
          >
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              将跳过 {{ preview.errorRows }} 行错误，仅导入 {{ preview.validRows }} 行有效数据；跳过明细会写入批次记录。
            </div>
          </div>

          <div v-if="preview.rows.length > 0" class="preview-table-block">
            <div class="mapping-block__head">
              <h4>有效行预检 <span class="count-chip">前 {{ preview.rows.length }} 行<template v-if="preview.rowsTruncated">（已截断）</template></span></h4>
              <span class="mapping-block__hint">预览不写入数据库；行号从数据行 1 开始。</span>
            </div>
            <div class="table-wrap preview-table-wrap">
              <table class="data-table data-table--compact" data-testid="import-rows">
                <thead>
                  <tr>
                    <th>行号</th>
                    <th>记录键</th>
                    <th>动作</th>
                    <th>来源</th>
                    <th>当前版本</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in preview.rows" :key="`${row.row}-${row.key}`">
                    <td><span class="mono-num">{{ row.row }}</span></td>
                    <td><code class="key-code">{{ row.key || '—' }}</code></td>
                    <td>
                      <StatusBadge :tone="row.action === 'update' ? 'info' : 'success'" :dot="false">
                        {{ row.action === 'update' ? '更新' : row.action === 'create' ? '新增' : row.action ?? '—' }}
                      </StatusBadge>
                    </td>
                    <td><code class="key-code">{{ row.sourceId || '默认来源' }}</code></td>
                    <td>
                      <span v-if="row.currentVersion !== undefined" class="mono-num">v{{ row.currentVersion }}</span>
                      <span v-else class="cell-empty">—</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-if="preview.errorRows > 0" class="preview-table-block">
            <div class="mapping-block__head">
              <h4>错误行明细 <span class="count-chip count-chip--danger">{{ preview.errorRows }} 行错误</span></h4>
              <div class="mapping-block__tools">
                <span class="mapping-block__hint">同一行可能存在多条错误，均需修正或跳过。</span>
                <button
                  v-if="preview.errors.length > 0"
                  type="button"
                  class="btn btn--secondary btn--sm"
                  data-testid="import-errors-download"
                  @click="downloadPreviewErrorReport"
                >
                  <Download :size="14" aria-hidden="true" />
                  下载错误行报告（CSV）
                </button>
              </div>
            </div>
            <div v-if="preview.errors.length === 0" class="preview-empty">
              后端返回了错误行计数但未附带错误明细，请重新预览或检查文件格式。
            </div>
            <div v-else class="table-wrap preview-table-wrap error-table-wrap">
              <table class="data-table data-table--compact" data-testid="import-errors">
                <thead>
                  <tr>
                    <th>行号</th>
                    <th>列</th>
                    <th>字段</th>
                    <th>错误代码</th>
                    <th>错误信息</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(error, index) in preview.errors" :key="`${error.row}-${index}`">
                    <td><span class="mono-num">{{ error.row }}</span></td>
                    <td><span class="cell-muted">{{ error.column ?? '—' }}</span></td>
                    <td><code v-if="error.field" class="key-code">{{ error.field }}</code><span v-else class="cell-muted">—</span></td>
                    <td><code v-if="error.code" class="error-code">{{ error.code }}</code><span v-else class="cell-muted">—</span></td>
                    <td><span class="error-message">{{ error.message }}</span></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-if="blockedMessage !== ''" class="alert alert--warning" role="alert" data-testid="import-blocked">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">暂不能确认导入</p>
              <p>{{ blockedMessage }}</p>
            </div>
          </div>

          <div v-if="applyError !== null" class="alert alert--danger" role="alert" data-testid="import-apply-error">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">导入失败：{{ applyError.message }}</p>
              <p v-for="(line, index) in applyErrorLines" :key="index" class="alert__hint">{{ line }}</p>
              <p v-if="applyError.requestId !== ''" class="alert__meta">
                错误代码：{{ applyError.code }} · 请求编号：{{ applyError.requestId }}
              </p>
            </div>
          </div>

          <div class="apply-bar">
            <div class="apply-bar__text">
              <p class="apply-bar__title">确认导入</p>
              <p class="apply-bar__hint">
                确认后将携带预览摘要
                <code>{{ shortId(preview.previewDigest, 18) }}</code>
                写入批次；本次跳过 {{ skipInvalidRows ? preview.errorRows : 0 }} 行、导入 {{ preview.validRows }} 行。
                <template v-if="preview.validRows === 0"> 没有可导入的有效行。</template>
              </p>
            </div>
            <button
              type="button"
              class="btn btn--primary"
              :disabled="applyBusy || previewBusy"
              data-testid="import-apply"
              @click="handleApply"
            >
              <LoaderCircle v-if="applyBusy" :size="16" class="spin" aria-hidden="true" />
              <Upload v-else :size="16" aria-hidden="true" />
              {{ applyBusy ? '正在导入…' : '确认导入' }}
            </button>
          </div>
        </div>

        <div v-if="appliedBatch !== null" class="applied-card" role="status" data-testid="import-applied">
          <CircleCheck :size="18" aria-hidden="true" />
          <div class="applied-card__body">
            <p class="applied-card__title">导入已完成，批次已生成</p>
            <p class="applied-card__meta">
              批次 <code>{{ appliedBatch.id }}</code>
              <span>·</span>
              <StatusBadge :tone="importStatusMeta(appliedBatch.status).tone">
                {{ importStatusMeta(appliedBatch.status).label }}
              </StatusBadge>
              <span>· 导入 {{ appliedBatch.appliedRows ?? 0 }} 行 · 跳过 {{ appliedBatch.skippedRows ?? 0 }} 行</span>
            </p>
            <p class="applied-card__hint">回滚可在下方“导入批次”列表中查看详情时执行；历史版本会保留。</p>
          </div>
          <button
            type="button"
            class="btn btn--secondary btn--sm"
            data-testid="import-applied-detail"
            @click="openBatchDetail(appliedBatch.id)"
          >
            查看批次
          </button>
        </div>
      </div>
    </section>

    <!-- Batch list -->
    <section class="panel batches-panel">
      <div class="panel__header">
        <div>
          <h2 class="panel__title">
            <History :size="17" aria-hidden="true" />
            导入批次
          </h2>
          <p class="panel__subtitle">
            每次确认导入都会生成批次与行明细。回滚仅作用于本批次且当前版本仍等于批次写入版本的记录；冲突记录会跳过并报告。
          </p>
        </div>
        <button type="button" class="btn btn--secondary btn--sm" :disabled="batchLoading" @click="loadBatches()">
          <RefreshCw :size="14" :class="{ spin: batchLoading }" aria-hidden="true" />
          刷新
        </button>
      </div>

      <div
        v-if="batchError !== null && batches.length > 0"
        class="alert alert--warning table-alert"
        role="status"
      >
        <CircleAlert :size="16" aria-hidden="true" />
        <div class="alert__body">批次列表刷新失败：{{ batchError.message }} 当前展示的是上一次成功加载的数据。</div>
      </div>

      <StatePanel
        v-if="batchError !== null && batches.length === 0 && !batchLoading"
        tone="danger"
        title="导入批次加载失败"
        :description="batchError.message"
      >
        <button type="button" class="btn btn--primary" @click="loadBatches()">
          <RefreshCw :size="16" aria-hidden="true" />
          重新加载
        </button>
      </StatePanel>

      <template v-else>
        <div class="table-wrap" :class="{ 'is-loading': batchLoading }" :aria-busy="batchLoading">
          <table class="data-table batches-table" data-testid="batches-table">
            <thead>
              <tr>
                <th>批次</th>
                <th>数据集 / 文件</th>
                <th>状态</th>
                <th>行数</th>
                <th>导入 / 跳过</th>
                <th>创建</th>
                <th class="col-actions">操作</th>
              </tr>
            </thead>
            <tbody v-if="batchLoading && batches.length === 0">
              <tr v-for="n in 3" :key="n" class="skeleton-row" aria-hidden="true">
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              </tr>
            </tbody>
            <tbody v-else-if="batches.length === 0">
              <tr>
                <td colspan="7" class="empty-cell">
                  <StatePanel
                    compact
                    :icon="History"
                    title="暂无导入批次"
                    description="完成一次预览并确认导入后，批次会出现在这里；可查看行明细、回滚状态与冲突明细。"
                  />
                </td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr v-for="batch in batches" :key="batch.id" :data-batch-id="batch.id" :class="{ 'is-highlight': appliedBatch?.id === batch.id }">
                <td>
                  <code class="batch-id" :title="batch.id">{{ shortId(batch.id, 12) }}</code>
                  <span class="batch-format">{{ (batch.format ?? '—').toUpperCase() }}</span>
                </td>
                <td>
                  <span class="batch-dataset">{{ batch.datasetId }}</span>
                  <span class="batch-file" :title="batch.fileName">{{ batch.fileName ?? '—' }}</span>
                </td>
                <td>
                  <StatusBadge :tone="importStatusMeta(batch.status).tone">
                    {{ importStatusMeta(batch.status).label }}
                  </StatusBadge>
                </td>
                <td>
                  <span class="batch-count">总 {{ batch.totalRows ?? '—' }}</span>
                  <span class="batch-count-sub">有效 {{ batch.validRows ?? '—' }} · 错误 {{ batch.errorRows ?? '—' }}</span>
                </td>
                <td>
                  <span class="batch-count">导入 {{ batch.appliedRows ?? '—' }}</span>
                  <span class="batch-count-sub">跳过 {{ batch.skippedRows ?? '—' }}</span>
                </td>
                <td>
                  <span class="batch-creator">{{ batch.createdByEmail ?? batch.createdBy ?? '—' }}</span>
                  <span class="batch-time">{{ formatDateTime(batch.createdAt) }}</span>
                </td>
                <td class="col-actions">
                  <div class="row-actions">
                    <button
                      type="button"
                      class="btn btn--ghost btn--sm"
                      :data-testid="`batch-detail-${batch.id}`"
                      @click="openBatchDetail(batch.id)"
                    >
                      详情
                    </button>
                    <button
                      v-if="canManage && batch.status !== 'rolled_back'"
                      type="button"
                      class="btn btn--ghost btn--sm batch-rollback-btn"
                      :data-testid="`batch-rollback-${batch.id}`"
                      @click="openBatchDetail(batch.id, true)"
                    >
                      <RotateCcw :size="13" aria-hidden="true" />
                      回滚
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <PaginationBar
          v-if="batchTotal > 0 && (!batchLoading || batches.length > 0)"
          :total="batchTotal"
          :limit="IMPORT_PAGE_SIZE"
          :offset="batchOffset"
          :disabled="batchLoading"
          @change="loadBatches"
        />
      </template>
    </section>

    <!-- Batch detail / rollback drawer -->
    <SlideOver
      :open="detailOpen"
      size="lg"
      eyebrow="基础资料 · 导入批次"
      :title="detail !== null ? `批次详情 · ${shortId(detail.id, 14)}` : '批次详情'"
      :description="detail !== null ? `${detail.datasetId} · ${detail.fileName ?? '—'}` : '行明细、状态与回滚'"
      @close="closeDetail"
    >
      <div v-if="detailLoading && detail === null" class="loading-line" role="status">
        <LoaderCircle :size="16" class="spin" aria-hidden="true" />
        正在读取批次明细…
      </div>

      <StatePanel
        v-else-if="detailError !== null && detail === null"
        tone="danger"
        title="批次详情加载失败"
        :description="detailError.message"
      >
        <button v-if="detailError.status !== 403" type="button" class="btn btn--secondary" @click="detailId !== null && loadDetail(detailId)">
          <RefreshCw :size="15" aria-hidden="true" />
          重新加载
        </button>
      </StatePanel>

      <div v-else-if="detail !== null" class="batch-detail" data-testid="batch-detail">
        <div class="detail-head">
          <div class="detail-head__badges">
            <StatusBadge :tone="importStatusMeta(detail.status).tone">
              {{ importStatusMeta(detail.status).label }}
            </StatusBadge>
            <span class="detail-head__desc">{{ importStatusMeta(detail.status).description }}</span>
          </div>
          <p class="detail-head__id"><code>{{ detail.id }}</code></p>
        </div>

        <dl class="detail-grid">
          <div>
            <dt>数据集</dt>
            <dd><code class="detail-code">{{ detail.datasetId }}</code></dd>
          </div>
          <div>
            <dt>格式</dt>
            <dd>{{ (detail.format ?? '—').toUpperCase() }}</dd>
          </div>
          <div class="detail-grid__wide">
            <dt>文件</dt>
            <dd>
              {{ detail.fileName ?? '—' }}
              <span class="detail-sub">
                <template v-if="detail.fileSize !== undefined">{{ formatFileSize(detail.fileSize) }} · </template>
                SHA-256 <code class="detail-code">{{ detail.fileSha256 ?? '—' }}</code>
              </span>
            </dd>
          </div>
          <div>
            <dt>总行数 / 有效 / 错误</dt>
            <dd>{{ detail.totalRows ?? '—' }} / {{ detail.validRows ?? '—' }} / {{ detail.errorRows ?? '—' }}</dd>
          </div>
          <div>
            <dt>导入 / 跳过</dt>
            <dd>{{ detail.appliedRows ?? '—' }} / {{ detail.skippedRows ?? '—' }}</dd>
          </div>
          <div>
            <dt>默认来源</dt>
            <dd><code class="detail-code">{{ detail.sourceId ?? '—' }}</code></dd>
          </div>
          <div>
            <dt>跳过错误行</dt>
            <dd>{{ detail.skipInvalidRows ? '是' : '否' }}</dd>
          </div>
          <div>
            <dt>创建</dt>
            <dd>
              {{ detail.createdByEmail ?? detail.createdBy ?? '—' }}
              <span class="detail-sub">{{ formatDateTime(detail.createdAt) }}</span>
            </dd>
          </div>
          <div>
            <dt>回滚</dt>
            <dd>
              <template v-if="detail.rolledBackAt !== undefined || detail.rolledBackBy !== undefined">
                {{ detail.rolledBackByEmail ?? detail.rolledBackBy ?? '—' }}
                <span class="detail-sub">{{ formatDateTime(detail.rolledBackAt) }}</span>
              </template>
              <span v-else class="cell-empty">未回滚</span>
            </dd>
          </div>
          <div class="detail-grid__wide">
            <dt>预览摘要 previewDigest</dt>
            <dd><code class="detail-code">{{ detail.previewDigest ?? '—' }}</code></dd>
          </div>
        </dl>

        <!-- Rollback trigger / confirmation -->
        <section v-if="canRollback(detail)" class="rollback-box" data-testid="rollback-box">
          <div v-if="!rollbackOpen" class="rollback-box__idle">
            <div>
              <h3 class="rollback-box__title">回滚此批次</h3>
              <p class="rollback-box__desc">
                仅恢复当前版本仍等于本批次写入版本的记录；被后续批次或人工修改的记录会被跳过并标记版本冲突。回滚不会物理删除历史。
              </p>
            </div>
            <button
              type="button"
              class="btn btn--secondary btn--sm"
              :disabled="rollbackBusy"
              data-testid="rollback-open"
              @click="rollbackOpen = true"
            >
              <RotateCcw :size="14" aria-hidden="true" />
              回滚此批次…
            </button>
          </div>

          <div v-else class="rollback-confirm" data-testid="rollback-confirm">
            <h3 class="rollback-box__title">
              <RotateCcw :size="15" aria-hidden="true" />
              确认回滚批次 {{ shortId(detail.id, 12) }}？
            </h3>
            <p class="rollback-box__desc">
              将把本批次新建的记录停用，并将更新过的记录恢复到批次前版本。若某记录已被后续批次或人工修改，则跳过并报告冲突。此操作不可撤销，但会保留历史版本并记录审计。
            </p>
            <div class="action-row">
              <button
                type="button"
                class="btn btn--primary btn--sm"
                :disabled="rollbackBusy"
                data-testid="rollback-confirm-button"
                @click="handleRollback"
              >
                <LoaderCircle v-if="rollbackBusy" :size="14" class="spin" aria-hidden="true" />
                <RotateCcw v-else :size="14" aria-hidden="true" />
                {{ rollbackBusy ? '正在回滚…' : '确认回滚' }}
              </button>
              <button
                type="button"
                class="btn btn--secondary btn--sm"
                :disabled="rollbackBusy"
                data-testid="rollback-cancel"
                @click="rollbackOpen = false"
              >
                <X :size="14" aria-hidden="true" />
                取消
              </button>
            </div>
          </div>

          <div v-if="rollbackError !== null" class="alert alert--danger" role="alert" data-testid="rollback-error">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">回滚失败：{{ rollbackError.message }}</p>
              <p v-for="(line, index) in rollbackErrorLines" :key="index" class="alert__hint">{{ line }}</p>
              <p v-if="rollbackError.requestId !== ''" class="alert__meta">
                错误代码：{{ rollbackError.code }} · 请求编号：{{ rollbackError.requestId }}
              </p>
            </div>
          </div>
        </section>

        <section v-if="detail.rollback !== undefined" class="rollback-result" data-testid="rollback-result">
          <h3 class="rollback-box__title">
            <CheckCircle2 :size="15" aria-hidden="true" />
            回滚结果
          </h3>
          <div class="stat-grid stat-grid--small">
            <div class="stat-card stat-card--ok">
              <span class="stat-card__label">恢复</span>
              <strong class="stat-card__value">{{ detail.rollback.restored.length }}</strong>
            </div>
            <div class="stat-card">
              <span class="stat-card__label">停用（本批次新建）</span>
              <strong class="stat-card__value">{{ detail.rollback.retired.length }}</strong>
            </div>
            <div class="stat-card" :class="detail.rollback.skipped.length > 0 ? 'stat-card--danger' : ''">
              <span class="stat-card__label">跳过（冲突）</span>
              <strong class="stat-card__value">{{ detail.rollback.skipped.length }}</strong>
            </div>
          </div>

          <div v-if="detail.rollback.restored.length > 0" class="rollback-list">
            <h4>已恢复记录</h4>
            <p v-for="entry in detail.rollback.restored" :key="entry.recordId" class="rollback-list__item rollback-list__item--ok">
              <code>{{ entry.key }}</code>
              <span>→ 版本 v{{ entry.version ?? '—' }}</span>
            </p>
          </div>
          <div v-if="detail.rollback.retired.length > 0" class="rollback-list">
            <h4>已停用（本批次新建）</h4>
            <p v-for="entry in detail.rollback.retired" :key="entry.recordId" class="rollback-list__item">
              <code>{{ entry.key }}</code>
              <span>→ 版本 v{{ entry.version ?? '—' }}（停用）</span>
            </p>
          </div>
          <div v-if="detail.rollback.skipped.length > 0" class="rollback-list">
            <h4 class="rollback-list__danger">跳过（版本冲突或已无法回滚）</h4>
            <p v-for="entry in detail.rollback.skipped" :key="entry.recordId" class="rollback-list__item rollback-list__item--danger">
              <code>{{ entry.key }}</code>
              <span>
                原因：{{ rollbackReasonLabel(entry.reason) }}
                <template v-if="entry.expectedVersion !== undefined || entry.currentVersion !== undefined">
                  · 期望 v{{ entry.expectedVersion ?? '—' }}，当前 v{{ entry.currentVersion ?? '—' }}
                </template>
              </span>
            </p>
          </div>
        </section>

        <div v-if="detailError !== null && detail !== null" class="alert alert--warning" role="status">
          <CircleAlert :size="16" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">刷新批次详情失败：{{ detailError.message }}</p>
            <p v-for="(line, index) in detailErrorLines" :key="index">{{ line }}</p>
          </div>
        </div>

        <section class="detail-section">
          <div class="section-head">
            <h3>行明细 <span class="count-chip">{{ detail.rows?.length ?? 0 }} 行</span></h3>
            <div class="section-head__tools">
              <button
                v-if="batchSkippedErrors.length > 0"
                type="button"
                class="btn btn--secondary btn--sm"
                data-testid="batch-skipped-report"
                @click="downloadBatchSkippedReport"
              >
                <Download :size="14" aria-hidden="true" />
                下载跳过行报告（CSV）
              </button>
              <button type="button" class="btn btn--secondary btn--sm" :disabled="detailLoading" @click="detailId !== null && loadDetail(detailId)">
                <RefreshCw :size="14" :class="{ spin: detailLoading }" aria-hidden="true" />
                刷新详情
              </button>
            </div>
          </div>
          <p v-if="detail.rows === undefined || detail.rows.length === 0" class="detail-empty">
            该批次没有行明细（可能全部行均未写入），或详情接口未返回 rows。
          </p>
          <div v-else class="table-wrap">
            <table class="data-table data-table--compact batch-rows-table" data-testid="batch-rows">
              <thead>
                <tr>
                  <th>行号</th>
                  <th>记录键</th>
                  <th>写入状态</th>
                  <th>动作</th>
                  <th>版本</th>
                  <th>回滚状态</th>
                  <th>错误 / 说明</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, index) in detail.rows" :key="`${row.row}-${row.id ?? index}`">
                  <td><span class="mono-num">{{ row.row }}</span></td>
                  <td><code class="key-code">{{ row.key ?? '—' }}</code></td>
                  <td>
                    <StatusBadge :tone="row.status === 'applied' ? 'success' : 'neutral'" :dot="false">
                      {{ batchRowStatusLabel(row.status) }}
                    </StatusBadge>
                  </td>
                  <td>{{ batchActionLabel(row.action) }}</td>
                  <td>
                    <span v-if="row.beforeVersion !== undefined || row.afterVersion !== undefined" class="mono-num">
                      {{ row.beforeVersion ?? '—' }} → {{ row.afterVersion ?? '—' }}
                    </span>
                    <span v-else class="cell-muted">—</span>
                  </td>
                  <td>
                    <template v-if="row.rollbackStatus !== undefined && row.rollbackStatus !== ''">
                      <span class="rollback-status" :class="`rollback-status--${row.rollbackStatus}`">
                        {{ rollbackStatusLabel(row.rollbackStatus) }}<template v-if="row.rollbackVersion !== undefined"> v{{ row.rollbackVersion }}</template>
                      </span>
                      <span v-if="row.rollbackReason !== undefined && row.rollbackReason !== ''" class="cell-muted">
                        {{ rollbackReasonLabel(row.rollbackReason) }}<template v-if="row.rollbackObservedVersion !== undefined">（当前 v{{ row.rollbackObservedVersion }}）</template>
                      </span>
                    </template>
                    <span v-else class="cell-muted">—</span>
                  </td>
                  <td>
                    <template v-if="row.errors !== undefined && row.errors.length > 0">
                      <p v-for="(error, errorIndex) in row.errors" :key="errorIndex" class="row-error">
                        {{ error.field ?? error.column ?? '行' }}：{{ error.message }}
                      </p>
                    </template>
                    <span v-else class="cell-muted">—</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>

      <template #footer>
        <button type="button" class="btn btn--secondary" :disabled="rollbackBusy" @click="closeDetail">关闭</button>
      </template>
    </SlideOver>
  </section>
</template>

<style scoped>
.imports-panel-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.import-panel,
.batches-panel {
  overflow: hidden;
}

.limit-chip {
  padding: 2px 7px;
  color: #4f6679;
  font-family: var(--font-mono);
  font-size: 10.5px;
  white-space: nowrap;
  background: #f1f4f7;
  border: 1px solid #e2e8ed;
  border-radius: 3px;
}

.readonly-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 14px 20px;
  color: #667a8c;
  font-size: 12.5px;
  line-height: 1.7;
}

.readonly-note code {
  font-family: var(--font-mono);
  font-size: 11px;
}

.import-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 16px 20px 20px;
}

.template-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  padding: 9px 12px;
  border: 1px dashed #d6e0e8;
  border-radius: 6px;
  background: #f8fafb;
}

.template-bar__label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #33566b;
  font-size: 12px;
  font-weight: 600;
}

.template-bar__buttons {
  display: flex;
  gap: 6px;
}

.template-bar__hint {
  color: #8293a2;
  font-size: 11px;
  line-height: 1.5;
}

.import-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px 18px;
}

.field--check {
  justify-content: flex-end;
}

.check-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 11px;
  font-size: 12.5px;
  line-height: 1.6;
  background: #f8fafb;
  border: 1px solid #e3e9ee;
  border-radius: 5px;
  cursor: pointer;
}

.check-row input {
  margin-top: 3px;
  accent-color: #1f7a70;
}

.check-row strong {
  display: block;
  color: #2a4053;
  font-weight: 700;
}

.check-row__hint {
  display: block;
  margin-top: 2px;
  color: #7a8c9c;
  font-size: 11px;
  line-height: 1.6;
}

.file-picker {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 38px;
  padding: 6px 10px;
  color: #4e6274;
  background: #ffffff;
  border: 1px dashed #c3d0da;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.file-picker:hover {
  background: #f9fbfc;
  border-color: #93b4c4;
}

.file-picker--error {
  background: #fffafa;
  border-color: #cd6a6a;
}

.file-picker__text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-picker__action {
  flex: 0 0 auto;
  color: #1f7a70;
  font-size: 11.5px;
  font-weight: 700;
}

.file-picker__input {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  cursor: pointer;
}

.import-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.import-actions__hint {
  color: #8293a2;
  font-size: 11.5px;
}

.preview {
  display: flex;
  flex-direction: column;
  gap: 13px;
  padding-top: 14px;
  border-top: 1px dashed #dbe3e9;
}

.preview__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 12px;
}

.preview__title {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #21384c;
  font-size: 13px;
  font-weight: 700;
}

.preview__title > svg {
  color: #2f9d6f;
}

.preview__file {
  color: #7a8c9c;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 500;
}

.preview__id {
  color: #8595a3;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 8px;
}

.stat-grid--small {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.stat-card {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 9px 10px;
  background: #f8fafb;
  border: 1px solid #e5ebf0;
  border-radius: 5px;
}

.stat-card__label {
  color: #7a8c9c;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.stat-card__value {
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 18px;
  font-weight: 700;
  line-height: 1.3;
}

.stat-card--ok {
  background: #f0f9f5;
  border-color: #c6e7d5;
}

.stat-card--ok .stat-card__value {
  color: #1c684a;
}

.stat-card--danger {
  background: #fdf3f2;
  border-color: #f0cbc8;
}

.stat-card--danger .stat-card__value {
  color: #a13a3a;
}

.import-impact {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 10px 12px;
  border: 1px solid #d7e7ee;
  border-radius: 6px;
  background: #f6fafb;
}

.import-impact__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.import-impact__title {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #2f5c70;
  font-size: 12px;
  font-weight: 700;
}

.import-impact__badge {
  border-radius: 999px;
  padding: 2px 8px;
  background: #edf5f8;
  color: #2f5c70;
  font-size: 11px;
  font-weight: 600;
}

.import-impact__text {
  margin: 0;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.import-impact__text--muted {
  color: #7a8c9b;
}

.import-impact__rules {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  margin: 0;
  padding-left: 16px;
  color: #3f5566;
  font-size: 11.5px;
  line-height: 1.6;
}

.mapping-block,
.preview-table-block {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.mapping-block__head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 3px 12px;
}

.mapping-block__head h4 {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: #3d5366;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.mapping-block__hint {
  color: #8293a2;
  font-size: 11px;
  line-height: 1.6;
}

.mapping-block__tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
}

.count-chip {
  padding: 1px 5px;
  color: #4f6679;
  font-family: var(--font-mono);
  font-size: 10px;
  font-weight: 500;
  background: #eef2f5;
  border-radius: 3px;
}

.count-chip--danger {
  color: #983434;
  background: #fbeceb;
}

.mapping-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px 14px;
}

.mapping-row {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  padding: 5px 8px;
  background: #fbfcfd;
  border: 1px solid #e8edf1;
  border-radius: 4px;
}

.mapping-row__column {
  flex: 0 1 42%;
  min-width: 60px;
  overflow: hidden;
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mapping-row__arrow {
  flex: 0 0 auto;
  color: #a3b1bd;
}

.mapping-row__select {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 4px 8px;
  font-size: 12px;
}

.preview-empty {
  padding: 11px 12px;
  color: #7a8c9c;
  font-size: 12px;
  line-height: 1.7;
  background: #f8fafb;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}

.preview-table-wrap {
  max-height: 260px;
  overflow: auto;
  border: 1px solid #e5ebf0;
  border-radius: 5px;
}

.error-table-wrap {
  max-height: 240px;
}

.preview-table-wrap .data-table th {
  position: sticky;
  top: 0;
  z-index: 1;
}

.mono-num {
  color: #3c5265;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

.key-code {
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 11px;
  word-break: break-all;
}

.cell-empty,
.cell-muted {
  color: #a3b0bb;
  font-size: 11.5px;
}

.error-code {
  color: #983434;
  font-family: var(--font-mono);
  font-size: 10px;
  word-break: break-all;
}

.error-message {
  color: #7a3232;
  font-size: 12px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.apply-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 16px;
  padding: 12px 14px;
  background: #f8fafb;
  border: 1px solid #e3e9ee;
  border-radius: 6px;
}

.apply-bar__title {
  color: #21384c;
  font-size: 12.5px;
  font-weight: 700;
}

.apply-bar__hint {
  margin-top: 2px;
  color: #748898;
  font-size: 11.5px;
  line-height: 1.65;
}

.apply-bar__hint code {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 10.5px;
  background: #eef3f6;
  border-radius: 3px;
  padding: 0 3px;
}

.applied-card {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 12px 13px;
  color: #2e5847;
  background: #edf8f2;
  border: 1px solid #c2e5d2;
  border-radius: 5px;
}

.applied-card > svg {
  flex: 0 0 auto;
  margin-top: 2px;
  color: #2f9d6f;
}

.applied-card__body {
  flex: 1;
  min-width: 0;
}

.applied-card__title {
  color: #1a5f44;
  font-size: 13px;
  font-weight: 700;
}

.applied-card__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  color: #456a59;
  font-size: 12px;
}

.applied-card__meta code {
  font-family: var(--font-mono);
  font-size: 11px;
}

.applied-card__hint {
  margin-top: 3px;
  color: #5a7a69;
  font-size: 11.5px;
}

.table-alert {
  margin: 12px 16px 0;
}

.table-wrap.is-loading {
  opacity: 0.55;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.batches-table {
  min-width: 1040px;
}

.batch-id {
  display: inline-block;
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 600;
}

.batch-format {
  margin-left: 5px;
  padding: 0 4px;
  color: #5c7184;
  font-family: var(--font-mono);
  font-size: 9.5px;
  background: #eef2f5;
  border-radius: 2px;
}

.batch-dataset {
  display: block;
  color: #2a4053;
  font-size: 12.5px;
  font-weight: 600;
}

.batch-file {
  display: block;
  max-width: 220px;
  overflow: hidden;
  color: #7a8c9c;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.batch-count {
  display: block;
  color: #33495c;
  font-size: 12px;
}

.batch-count-sub {
  display: block;
  margin-top: 1px;
  color: #8a9aa8;
  font-size: 10.5px;
}

.batch-creator {
  display: block;
  color: #33495c;
  font-size: 12px;
  overflow-wrap: anywhere;
}

.batch-time {
  display: block;
  color: #7a8c9c;
  font-size: 11px;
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

.batch-rollback-btn {
  color: #8d5a19;
}

.is-highlight {
  background: #f3fbf9 !important;
  box-shadow: inset 3px 0 0 #55b8aa;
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
  width: 88px;
}

.loading-line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 28px 4px;
  color: #5d7183;
  font-size: 12.5px;
}

/* ------------------------------------------------------------ batch detail */
.batch-detail {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.detail-head {
  padding-bottom: 12px;
  border-bottom: 1px solid #edf1f4;
}

.detail-head__badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.detail-head__desc {
  color: #6b7e8f;
  font-size: 12px;
}

.detail-head__id {
  margin-top: 5px;
  color: #5c7184;
  font-family: var(--font-mono);
  font-size: 11px;
  overflow-wrap: anywhere;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 18px;
  margin: 0;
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
  font-size: 11px;
  word-break: break-all;
  background: #f2f5f8;
  border: 1px solid #e3e9ee;
  border-radius: 3px;
}

.detail-sub {
  display: block;
  margin-top: 2px;
  color: #8092a1;
  font-size: 11.5px;
}

.rollback-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  background: #fdfaf4;
  border: 1px solid #eedcba;
  border-radius: 6px;
}

.rollback-box__idle {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 14px;
}

.rollback-box__title {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #7a5412;
  font-size: 12.5px;
  font-weight: 700;
}

.rollback-box__desc {
  margin-top: 3px;
  color: #82683a;
  font-size: 11.5px;
  line-height: 1.7;
}

.rollback-confirm {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.rollback-result {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  background: #f6faf8;
  border: 1px solid #cfe5d8;
  border-radius: 6px;
}

.rollback-result .rollback-box__title {
  color: #1c684a;
}

.rollback-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.rollback-list h4 {
  color: #4e6274;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.rollback-list__danger {
  color: #983434 !important;
}

.rollback-list__item {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 8px;
  padding: 4px 7px;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.6;
  background: #ffffff;
  border: 1px solid #e7ecf0;
  border-radius: 3px;
}

.rollback-list__item code {
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
}

.rollback-list__item--ok {
  border-color: #cfe5d8;
}

.rollback-list__item--danger {
  color: #8d3030;
  background: #fdf6f5;
  border-color: #f0cbc8;
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.detail-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.section-head__tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.section-head h3 {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #43586b;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.batch-rows-table {
  min-width: 760px;
}

.row-error {
  color: #7a3232;
  font-size: 11.5px;
  line-height: 1.6;
}

.rollback-status {
  display: inline-block;
  padding: 1px 5px;
  font-size: 10.5px;
  font-weight: 600;
  border-radius: 3px;
}

.rollback-status--restored {
  color: #1c684a;
  background: #e8f5ef;
}

.rollback-status--retired {
  color: #4a5d6f;
  background: #eef2f5;
}

.rollback-status--skipped {
  color: #983434;
  background: #fbeceb;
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

.alert__hint {
  margin-top: 3px;
  font-weight: 600;
}

@media (max-width: 900px) {
  .stat-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .import-form {
    grid-template-columns: minmax(0, 1fr);
  }

  .mapping-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 640px) {
  .import-body {
    padding: 14px 16px 16px;
  }

  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
