<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type {
  AlgorithmVersion,
  RuleImpact,
  RuleVersion,
  ValidationRun,
} from '@mingli/contracts'
import {
  Activity,
  CircleAlert,
  CircleCheck,
  CircleX,
  Clock,
  FlaskConical,
  Info,
  LoaderCircle,
  Pencil,
  Play,
  PowerOff,
  RefreshCw,
  RotateCcw,
  Send,
  ShieldAlert,
  ShieldCheck,
  UserRound,
} from 'lucide-vue-next'

import { rulesApi } from '../../api/rules'
import { toApiError, type ApiError } from '../../api/client'
import SlideOver from '../SlideOver.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import { changeValueText, type RecordFieldChangeKind } from '../../lib/recordDiff'
import {
  diffRuleVersions,
  previousRuleVersion,
  type RuleVersionDiff,
} from '../../lib/ruleDiff'
import { formatDateTime } from '../../lib/format'
import {
  categoryLabel,
  formatDuration,
  impactHistoryRows,
  isRuleEditable,
  moduleLabel,
  resultValueText,
  ruleStatusMeta,
  validationGate,
  validationRequiredHint,
  validationStatusMeta,
} from '../../lib/rulesCenter'
import { authState } from '../../stores/auth'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  open: boolean
  ruleId: string | null
  algorithms: AlgorithmVersion[]
  canManage: boolean
}>()

const emit = defineEmits<{
  close: []
  changed: []
  edit: [rule: RuleVersion]
  rolledBack: [rule: RuleVersion]
}>()

const rule = ref<RuleVersion | null>(null)
const siblings = ref<RuleVersion[]>([])
const versionsLoading = ref(false)
const versionsError = ref<ApiError | null>(null)
const runs = ref<ValidationRun[]>([])
const lastRun = ref<ValidationRun | null>(null)
const loading = ref(false)
const loadError = ref<ApiError | null>(null)
const runsLoading = ref(false)
const runsError = ref<ApiError | null>(null)

const impact = ref<RuleImpact | null>(null)
const impactOpen = ref(false)
const impactLoading = ref(false)
const impactError = ref<ApiError | null>(null)

const reviewNote = ref('')
const noteError = ref('')
const retireOpen = ref(false)
const retireNote = ref('')
const retireError = ref('')
const rollbackOpen = ref(false)
const rollbackNote = ref('')
const rollbackNoteError = ref('')

const busy = ref<string | null>(null)
const actionError = ref<ApiError | null>(null)
let disposed = false

const statusMeta = computed(() => ruleStatusMeta(rule.value?.status ?? ''))
const editable = computed(() => rule.value !== null && isRuleEditable(rule.value.status))
const gate = computed(() =>
  rule.value === null
    ? { state: 'missing' as const, canApprove: false, message: '', latestRun: null }
    : validationGate(rule.value, runs.value),
)
const gateCanApprove = computed(() => gate.value.canApprove && runsError.value === null)
const gateMessage = computed(() => {
  if (runsError.value !== null) {
    return `验证运行记录加载失败（${runsError.value.message}），无法确认最新验证状态，审核按钮保持禁用。`
  }
  return gate.value.message
})
const gateTone = computed(() => {
  if (runsError.value !== null) return 'warning'
  switch (gate.value.state) {
    case 'passed':
      return 'success'
    case 'failed':
      return 'danger'
    default:
      return 'warning'
  }
})
const latestRun = computed<ValidationRun | null>(() => lastRun.value ?? gate.value.latestRun ?? null)
const latestRunResults = computed(() => latestRun.value?.results ?? [])
const errorLines = computed(() =>
  actionError.value === null ? [] : describeErrorDetails(actionError.value.details),
)
const actionHint = computed(() => {
  const error = actionError.value
  if (error === null) return ''
  if (error.code === 'validation_required') return validationRequiredHint(error)
  if (error.code === 'conflict') {
    return '当前状态不允许该操作（可能已被其他管理员变更），请刷新详情后重试。'
  }
  return ''
})
const isSelfReviewer = computed(() => {
  const current = rule.value
  const user = authState.user
  if (current === null || user === null || user === undefined) return false
  return (
    current.createdBy === user.id ||
    current.createdByEmail === user.email ||
    current.submittedBy === user.id ||
    current.submittedByEmail === user.email
  )
})
const paramsText = computed(() => JSON.stringify(rule.value?.params ?? {}, null, 2))
const previousVersion = computed<RuleVersion | null>(() =>
  rule.value === null ? null : previousRuleVersion(rule.value, siblings.value),
)
const versionDiff = computed<RuleVersionDiff | null>(() => {
  const current = rule.value
  const previous = previousVersion.value
  if (current === null || previous === null) return null
  return diffRuleVersions(current, previous)
})
const ruleAlgorithm = computed(() => {
  const current = rule.value
  if (current === null) return undefined
  return props.algorithms.find(
    (item) => item.module === current.module && item.version === current.algorithmVersion,
  )
})
const paramsNotConsumed = computed(
  () => ruleAlgorithm.value !== undefined && ruleAlgorithm.value.parametersConsumed !== true,
)
const isPublished = computed(() => rule.value?.status === 'published')
const isRetired = computed(() => rule.value?.status === 'retired')
const canRollbackDraft = computed(
  () => rule.value !== null && (isPublished.value || isRetired.value) && props.canManage,
)
const canRunValidation = computed(
  () => props.canManage && rule.value !== null && (rule.value.module === 'calendar' || rule.value.module === 'sample'),
)

interface LifecycleRow {
  key: string
  label: string
  who: string
  at: string
  note: string
}

const lifecycle = computed<LifecycleRow[]>(() => {
  const current = rule.value
  if (current === null) return []
  return [
    {
      key: 'created',
      label: '创建',
      who: current.createdByEmail ?? current.createdBy ?? '—',
      at: current.createdAt ?? '',
      note: '',
    },
    {
      key: 'submitted',
      label: '提交审核',
      who: current.submittedByEmail ?? current.submittedBy ?? '—',
      at: current.submittedAt ?? '',
      note: '',
    },
    {
      key: 'reviewed',
      label: '审核',
      who: current.reviewedByEmail ?? current.reviewedBy ?? '—',
      at: current.reviewedAt ?? '',
      note: current.reviewNote ?? '',
    },
    {
      key: 'published',
      label: '发布',
      who: current.publishedByEmail ?? current.publishedBy ?? '—',
      at: current.publishedAt ?? '',
      note: '',
    },
    {
      key: 'retired',
      label: '停用',
      who: current.retiredByEmail ?? current.retiredBy ?? '—',
      at: current.retiredAt ?? '',
      note: current.retireNote ?? '',
    },
  ]
})
const impactRows = computed(() => (impact.value === null ? [] : impactHistoryRows(impact.value)))
const impactRaw = computed(() =>
  impact.value?.history === undefined && impact.value?.references !== undefined
    ? JSON.stringify(impact.value.references, null, 2)
    : '',
)

const DIFF_KIND_LABELS: Record<RecordFieldChangeKind, string> = {
  added: '新增',
  removed: '移除',
  changed: '修改',
}
const META_FIELD_LABELS: Record<string, string> = {
  name: '名称',
  module: '模块',
  algorithmVersion: '算法版本',
  scope: '适用范围',
  description: '规则说明',
  dataRefs: '引用数据集',
  affectedFields: '影响字段',
}

function diffKindLabel(kind: RecordFieldChangeKind): string {
  return DIFF_KIND_LABELS[kind]
}

function metaFieldLabel(field: string): string {
  return META_FIELD_LABELS[field] ?? field
}

function resetState(): void {
  rule.value = null
  siblings.value = []
  versionsLoading.value = false
  versionsError.value = null
  runs.value = []
  lastRun.value = null
  loadError.value = null
  runsError.value = null
  impact.value = null
  impactOpen.value = false
  impactError.value = null
  reviewNote.value = ''
  noteError.value = ''
  retireOpen.value = false
  retireNote.value = ''
  retireError.value = ''
  rollbackOpen.value = false
  rollbackNote.value = ''
  rollbackNoteError.value = ''
  actionError.value = null
}

async function loadRuns(current: RuleVersion): Promise<void> {
  runsLoading.value = true
  runsError.value = null
  try {
    const response = await rulesApi.validationRuns({ category: current.module, limit: 20, offset: 0 })
    if (disposed) return
    // Keep a just-executed local run if the history endpoint is briefly behind.
    const local = lastRun.value
    runs.value =
      local !== null && !response.items.some((run) => run.id === local.id)
        ? [local, ...response.items]
        : response.items
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) runsError.value = apiError
  } finally {
    if (!disposed) runsLoading.value = false
  }
}

async function loadVersions(current: RuleVersion): Promise<void> {
  versionsLoading.value = true
  versionsError.value = null
  try {
    const items = await rulesApi.versions(current.id)
    if (disposed || props.ruleId !== current.id || rule.value?.id !== current.id) return
    // Trust the exact ruleKey even if a tolerant backend returned extra rows.
    siblings.value = items.filter((item) => item.ruleKey === current.ruleKey)
  } catch (caught) {
    if (disposed || props.ruleId !== current.id || rule.value?.id !== current.id) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) versionsError.value = apiError
  } finally {
    if (!disposed && props.ruleId === current.id) versionsLoading.value = false
  }
}

function retryVersions(): void {
  const current = rule.value
  if (current !== null && !versionsLoading.value) void loadVersions(current)
}

async function loadRule(): Promise<void> {
  const id = props.ruleId
  if (id === null || id === '') return
  loading.value = true
  loadError.value = null
  try {
    const current = await rulesApi.rule(id)
    if (disposed) return
    rule.value = current
    // Sibling versions load in the background so a slow history request never
    // blocks viewing, validating or approving the current version.
    void loadVersions(current)
    if (current.status === 'in_review') await loadRuns(current)
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
  } finally {
    if (!disposed) loading.value = false
  }
}

watch(
  () => [props.open, props.ruleId] as const,
  ([open, id]) => {
    if (!open || id === null || id === '') return
    disposed = false
    resetState()
    void loadRule()
  },
  { immediate: true },
)

function close(): void {
  if (busy.value !== null) return
  emit('close')
}

function refresh(): void {
  actionError.value = null
  impact.value = null
  impactOpen.value = false
  void loadRule()
}

function startEdit(): void {
  if (rule.value === null || busy.value !== null) return
  emit('edit', rule.value)
}

async function loadImpact(): Promise<void> {
  const current = rule.value
  if (current === null || impactLoading.value) return
  impactLoading.value = true
  impactError.value = null
  impactOpen.value = true
  actionError.value = null
  try {
    const result = await rulesApi.impact(current.id)
    if (disposed) return
    impact.value = result
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) impactError.value = apiError
  } finally {
    if (!disposed) impactLoading.value = false
  }
}

async function afterMutation(message: string, title: string): Promise<void> {
  pushToast({ tone: 'success', title, message })
  impact.value = null
  impactOpen.value = false
  await loadRule()
  emit('changed')
}

async function handleSubmit(): Promise<void> {
  const current = rule.value
  if (current === null || busy.value !== null || !props.canManage) return
  busy.value = 'submit'
  actionError.value = null
  try {
    await rulesApi.submitRule(current.id)
    await afterMutation(`规则 ${current.ruleKey} v${current.version} 已提交审核，等待另一位管理员审核。`, '已提交审核')
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    busy.value = null
  }
}

async function handleReview(decision: 'approve' | 'reject'): Promise<void> {
  const current = rule.value
  if (current === null || busy.value !== null || !props.canManage) return
  actionError.value = null
  noteError.value = ''
  if (decision === 'approve') {
    if (!gateCanApprove.value) return
    if (reviewNote.value.trim() === '') {
      noteError.value = '通过审核需要填写审核备注'
      return
    }
  }
  busy.value = decision
  try {
    await rulesApi.reviewRule(current.id, { decision, note: reviewNote.value.trim() })
    reviewNote.value = ''
    await afterMutation(
      decision === 'approve'
        ? `规则 ${current.ruleKey} v${current.version} 已通过审核并发布；同 ruleKey 的原发布版本已自动停用。`
        : `规则 ${current.ruleKey} v${current.version} 已驳回，可修改后重新提交。`,
      decision === 'approve' ? '审核已通过并发布' : '规则已驳回',
    )
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    busy.value = null
  }
}

async function handleRunValidation(): Promise<void> {
  const current = rule.value
  if (current === null || busy.value !== null || !canRunValidation.value) return
  busy.value = 'validate'
  actionError.value = null
  runsError.value = null
  try {
    const result = await rulesApi.runValidation({
      category: current.module,
      algorithmVersion: current.algorithmVersion,
    })
    if (disposed) return
    lastRun.value = result
    runs.value = [result, ...runs.value.filter((run) => run.id !== result.id)]
    pushToast({
      tone: result.status === 'passed' ? 'success' : 'error',
      title: result.status === 'passed' ? '验证通过' : '验证未通过',
      message: `${categoryLabel(current.module)}验证：${result.passed}/${result.total} 项通过，耗时 ${formatDuration(result.durationMs)}。`,
    })
    // Refresh the history so the approval gate evaluates the newest run.
    await loadRuns(current)
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    if (!disposed) busy.value = null
  }
}

async function handleRetire(): Promise<void> {
  const current = rule.value
  if (current === null || busy.value !== null || !props.canManage) return
  actionError.value = null
  retireError.value = ''
  if (retireNote.value.trim() === '') {
    retireError.value = '停用当前发布版本必须填写停用备注'
    return
  }
  busy.value = 'retire'
  try {
    await rulesApi.retireRule(current.id, retireNote.value.trim())
    retireOpen.value = false
    retireNote.value = ''
    await afterMutation(`规则 ${current.ruleKey} v${current.version} 已停用，历史版本保留。`, '规则已停用')
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    busy.value = null
  }
}

async function handleRollback(): Promise<void> {
  const current = rule.value
  if (current === null || busy.value !== null || !props.canManage) return
  actionError.value = null
  rollbackNoteError.value = ''
  if (rollbackNote.value.trim() === '') {
    rollbackNoteError.value = '基于此版本起草回滚必须填写回滚备注'
    return
  }
  busy.value = 'rollback'
  try {
    const draft = await rulesApi.rollbackRule(current.id, rollbackNote.value.trim())
    rollbackOpen.value = false
    rollbackNote.value = ''
    pushToast({
      tone: 'success',
      title: '已基于此版本创建回滚草稿',
      message: `新草稿 ${draft.ruleKey} v${draft.version} 已生成；请继续编辑、提交审核、运行验证并完成审批。`,
    })
    // The parent closes this drawer and reloads the list for the new draft.
    emit('rolledBack', draft)
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    busy.value = null
  }
}

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <SlideOver
    :open="open"
    size="lg"
    eyebrow="规则与验证 · 规则版本"
    :title="rule !== null ? `规则详情 · ${rule.ruleKey} v${rule.version}` : '规则详情'"
    :description="rule !== null ? `${rule.name} · ${moduleLabel(rule.module)} · 算法 ${rule.algorithmVersion}` : '规则生命周期、影响分析、验证与审批'"
    @close="close"
  >
    <div v-if="loading && rule === null" class="loading-line" role="status">
      <LoaderCircle :size="16" class="spin" aria-hidden="true" />
      正在读取规则版本…
    </div>

    <StatePanel
      v-else-if="loadError !== null && rule === null"
      :tone="loadError.status === 403 ? 'warning' : 'danger'"
      title="规则版本加载失败"
      :description="loadError.message"
    >
      <button v-if="loadError.status !== 403" type="button" class="btn btn--secondary" @click="refresh">
        <RefreshCw :size="15" aria-hidden="true" />
        重新加载
      </button>
    </StatePanel>

    <div v-else-if="rule !== null" class="rule-detail" data-testid="rule-detail">
      <div class="detail-head">
        <div class="detail-head__badges">
          <StatusBadge :tone="statusMeta.tone">{{ statusMeta.label }}</StatusBadge>
          <span class="detail-head__module">{{ moduleLabel(rule.module) }}（{{ rule.module }}）</span>
          <span class="detail-head__version">v{{ rule.version }}</span>
        </div>
        <p class="detail-head__desc">{{ statusMeta.description }}</p>
        <div class="head-actions">
          <button type="button" class="btn btn--secondary btn--sm" data-testid="rule-impact-toggle" @click="loadImpact">
            <Activity :size="14" aria-hidden="true" />
            {{ impactOpen ? '刷新影响分析' : '影响分析' }}
          </button>
          <button
            v-if="canManage && editable"
            type="button"
            class="btn btn--secondary btn--sm"
            :disabled="busy !== null"
            data-testid="rule-edit"
            @click="startEdit"
          >
            <Pencil :size="14" aria-hidden="true" />
            编辑草稿
          </button>
          <button
            v-if="canManage && rule.status === 'draft'"
            type="button"
            class="btn btn--primary btn--sm"
            :disabled="busy !== null"
            data-testid="rule-submit"
            @click="handleSubmit"
          >
            <LoaderCircle v-if="busy === 'submit'" :size="14" class="spin" aria-hidden="true" />
            <Send v-else :size="14" aria-hidden="true" />
            {{ busy === 'submit' ? '正在提交…' : '提交审核' }}
          </button>
          <button type="button" class="btn btn--ghost btn--sm" :disabled="loading" @click="refresh">
            <RefreshCw :size="14" :class="{ spin: loading }" aria-hidden="true" />
            刷新
          </button>
        </div>
      </div>

      <dl class="detail-grid">
        <div class="detail-grid__wide">
          <dt>规则 ID</dt>
          <dd><code class="detail-code">{{ rule.id }}</code></dd>
        </div>
        <div>
          <dt>ruleKey</dt>
          <dd><code class="detail-code">{{ rule.ruleKey }}</code></dd>
        </div>
        <div>
          <dt>名称</dt>
          <dd>{{ rule.name }}</dd>
        </div>
        <div>
          <dt>适用范围 scope</dt>
          <dd>{{ rule.scope || '—' }}</dd>
        </div>
        <div>
          <dt>算法版本</dt>
          <dd><code class="detail-code">{{ rule.algorithmVersion }}</code></dd>
        </div>
        <div v-if="rule.basedOnId">
          <dt>基于版本 ID</dt>
          <dd><code class="detail-code">{{ rule.basedOnId }}</code></dd>
        </div>
        <div class="detail-grid__wide">
          <dt>规则说明</dt>
          <dd>{{ rule.description || '—' }}</dd>
        </div>
        <div class="detail-grid__wide">
          <dt>变更说明 changeNote</dt>
          <dd>{{ rule.changeNote || '—' }}</dd>
        </div>
      </dl>

      <section class="detail-section">
        <h3>参数 params</h3>
        <pre class="code-block" data-testid="rule-params-view">{{ paramsText }}</pre>
        <p class="section-note">参数仅作为 JSON 数据保存，不会执行任何脚本；发布前仍需通过验证与审批。</p>
        <p v-if="paramsNotConsumed" class="section-note section-note--warning" data-testid="rule-params-not-consumed">
          当前 R1 引擎尚未读取上述参数：发布或回滚本版本的参数不会改变现有计算行为。本版本目前仅作为受治理的规则元数据；R2 引擎完成参数级验证与消费后才会生效。
        </p>
      </section>

      <section class="detail-section" data-testid="rule-version-diff">
        <div class="section-head">
          <h3>与上一版本对比</h3>
          <span v-if="versionsLoading" class="version-diff-status" data-testid="rule-version-diff-loading">加载历史版本…</span>
        </div>
        <div
          v-if="versionsError !== null"
          class="alert alert--warning"
          role="status"
          data-testid="rule-version-diff-error"
        >
          <CircleAlert :size="16" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">历史版本加载失败：{{ versionsError.message }}</p>
            <p>不影响当前版本的查看、验证与审批；可重试加载对比。</p>
          </div>
          <button
            type="button"
            class="btn btn--secondary btn--sm"
            data-testid="rule-version-diff-retry"
            @click="retryVersions"
          >
            重试
          </button>
        </div>
        <template v-else-if="!versionsLoading">
          <p
            v-if="previousVersion === null || versionDiff === null"
            class="section-note"
            data-testid="rule-version-diff-none"
          >
            该 ruleKey 没有更早的语义版本可对比（当前版本为该规则键的首个版本）。
          </p>
          <template v-else>
            <p class="section-note" data-testid="rule-version-diff-previous">
              对比基准：上一版本 v{{ previousVersion.version }}（{{ ruleStatusMeta(previousVersion.status).label }}）；按同 ruleKey 的语义版本选取，仅比较参数与治理字段，不改变任何版本内容。
            </p>
            <p
              v-if="versionDiff.paramChanges.length === 0 && versionDiff.metaChanges.length === 0"
              class="section-note"
              data-testid="rule-version-diff-same"
            >
              参数与治理字段与上一版本相同。
            </p>
            <template v-else>
              <div class="rule-diff-group" data-testid="rule-param-diff">
                <h4>参数变化 <span class="rule-diff-count">{{ versionDiff.paramChanges.length }}</span></h4>
                <p v-if="versionDiff.paramChanges.length === 0" class="section-note">参数与上一版本相同。</p>
                <ul v-else class="rule-diff-list">
                  <li v-for="change in versionDiff.paramChanges" :key="change.field" class="rule-diff-item">
                    <span class="rule-diff-kind" :class="`rule-diff-kind--${change.kind}`">{{ diffKindLabel(change.kind) }}</span>
                    <code class="rule-diff-code">{{ change.field }}</code>
                    <span class="rule-diff-values">
                      <template v-if="change.kind !== 'added'">
                        <code class="rule-diff-before">{{ changeValueText(change, 'before') }}</code>
                      </template>
                      <template v-if="change.kind === 'changed'"> → </template>
                      <template v-if="change.kind !== 'removed'">
                        <code class="rule-diff-after">{{ changeValueText(change, 'after') }}</code>
                      </template>
                    </span>
                  </li>
                </ul>
              </div>
              <div class="rule-diff-group" data-testid="rule-meta-diff">
                <h4>治理字段变化 <span class="rule-diff-count">{{ versionDiff.metaChanges.length }}</span></h4>
                <p v-if="versionDiff.metaChanges.length === 0" class="section-note">
                  名称、模块、算法版本、适用范围、规则说明、引用数据集与影响字段均与上一版本相同。
                </p>
                <ul v-else class="rule-diff-list">
                  <li v-for="change in versionDiff.metaChanges" :key="change.field" class="rule-diff-item">
                    <span class="rule-diff-kind" :class="`rule-diff-kind--${change.kind}`">{{ diffKindLabel(change.kind) }}</span>
                    <span class="rule-diff-field">{{ metaFieldLabel(change.field) }}</span>
                    <span class="rule-diff-values">
                      <template v-if="change.kind !== 'added'">
                        <code class="rule-diff-before">{{ changeValueText(change, 'before') }}</code>
                      </template>
                      <template v-if="change.kind === 'changed'"> → </template>
                      <template v-if="change.kind !== 'removed'">
                        <code class="rule-diff-after">{{ changeValueText(change, 'after') }}</code>
                      </template>
                    </span>
                  </li>
                </ul>
              </div>
            </template>
          </template>
        </template>
      </section>

      <section class="detail-section">
        <h3>影响范围声明</h3>
        <div class="tag-rows">
          <div class="tag-row">
            <span class="tag-row__label">引用数据集</span>
            <span v-if="rule.dataRefs.length === 0" class="cell-empty">—</span>
            <span v-for="item in rule.dataRefs" v-else :key="item" class="tag-chip">{{ item }}</span>
          </div>
          <div class="tag-row">
            <span class="tag-row__label">影响字段</span>
            <span v-if="rule.affectedFields.length === 0" class="cell-empty">—</span>
            <span v-for="item in rule.affectedFields" v-else :key="item" class="tag-chip">{{ item }}</span>
          </div>
        </div>
      </section>

      <!-- Impact analysis -->
      <section v-if="impactOpen" class="impact-box" data-testid="impact-panel">
        <div class="section-head">
          <h3>
            <Activity :size="14" aria-hidden="true" />
            影响分析
          </h3>
          <button v-if="!impactLoading" type="button" class="btn btn--ghost btn--sm" @click="loadImpact">
            <RefreshCw :size="13" aria-hidden="true" />
            重新分析
          </button>
        </div>

        <div v-if="impactLoading && impact === null" class="loading-line" role="status">
          <LoaderCircle :size="15" class="spin" aria-hidden="true" />
          正在计算影响范围…
        </div>

        <div v-else-if="impactError !== null && impact === null" class="alert alert--danger" role="alert" data-testid="impact-error">
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">影响分析失败：{{ impactError.message }}</p>
            <p v-for="(line, index) in describeErrorDetails(impactError.details)" :key="index" class="alert__hint">{{ line }}</p>
          </div>
        </div>

        <template v-else-if="impact !== null">
          <div class="alert alert--info" data-testid="impact-note">
            <Info :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">历史结果只读，不自动重算</p>
              <p>
                {{ impact.note || '历史结果保持只读。重算需要新建记录（新的档案版本或新的计算记录），本规则版本不会自动改写任何历史结果。' }}
              </p>
            </div>
          </div>

          <div class="impact-summary">
            <div class="impact-kv">
              <span>autoRecompute</span>
              <strong data-testid="impact-auto-recompute">false（不自动重算）</strong>
            </div>
            <div class="impact-kv">
              <span>ruleKey / version</span>
              <strong><code>{{ impact.ruleKey }}</code> / v{{ impact.version }}</strong>
            </div>
            <div class="impact-kv">
              <span>模块</span>
              <strong>{{ moduleLabel(impact.module) }}（{{ impact.module }}）</strong>
            </div>
            <div class="impact-kv">
              <span>同 ruleKey 当前发布版本</span>
              <strong data-testid="impact-current-published">
                <template v-if="impact.currentPublished !== undefined && impact.currentPublished !== null && impact.currentPublished.version">
                  v{{ impact.currentPublished.version }}
                  <span class="muted">（{{ impact.currentPublished.status || 'published' }}<template v-if="impact.currentPublished.id"> · {{ impact.currentPublished.id }}</template>）</span>
                </template>
                <template v-else>无已发布版本</template>
              </strong>
            </div>
            <div class="impact-kv">
              <span>受影响字段</span>
              <strong>
                <span v-if="impact.affectedFields.length === 0" class="cell-empty">—</span>
                <span v-for="item in impact.affectedFields" v-else :key="item" class="tag-chip">{{ item }}</span>
              </strong>
            </div>
            <div class="impact-kv">
              <span>数据引用 dataRefs</span>
              <strong>
                <span v-if="impact.dataRefs.length === 0" class="cell-empty">—</span>
                <span v-for="item in impact.dataRefs" v-else :key="item" class="tag-chip">{{ item }}</span>
              </strong>
            </div>
          </div>

          <div class="impact-history">
            <h4>历史引用统计</h4>
            <dl v-if="impactRows.length > 0" class="impact-history__grid">
              <div v-for="row in impactRows" :key="row.label">
                <dt>{{ row.label }}</dt>
                <dd>{{ row.value }}</dd>
              </div>
            </dl>
            <pre v-else-if="impactRaw !== ''" class="code-block">{{ impactRaw }}</pre>
            <p v-else class="section-note">后端未返回历史引用统计。</p>
            <p v-if="impact.history?.note" class="section-note">{{ impact.history.note }}</p>
          </div>

          <div v-if="impact.affectedProfileFields !== undefined && impact.affectedProfileFields.length > 0" class="impact-history">
            <h4>受影响的档案字段</h4>
            <div class="tag-rows">
              <span v-for="item in impact.affectedProfileFields" :key="item" class="tag-chip">{{ item }}</span>
            </div>
            <p class="section-note">历法结果在保存出生信息版本时已固化加密快照与算法/规则版本；历史快照不会被本规则版本自动改写，重算必须显式创建新版本。</p>
          </div>
        </template>
      </section>

      <!-- In-review: validation + approval -->
      <template v-if="rule.status === 'in_review'">
        <section class="validation-box" data-testid="validation-box">
          <div class="section-head">
            <h3>
              <FlaskConical :size="14" aria-hidden="true" />
              算法验证（发布门禁）
            </h3>
            <button
              v-if="canRunValidation"
              type="button"
              class="btn btn--primary btn--sm"
              :disabled="busy !== null || runsLoading"
              data-testid="rule-run-validation"
              @click="handleRunValidation"
            >
              <LoaderCircle v-if="busy === 'validate' || runsLoading" :size="14" class="spin" aria-hidden="true" />
              <Play v-else :size="14" aria-hidden="true" />
              {{ busy === 'validate' ? '正在运行验证…' : '运行验证' }}
            </button>
          </div>
          <p class="section-note">
            审核通过前，必须存在该模块 + 算法版本在本版本提交之后的最新一次验证且结果为通过。运行类别固定为
            <code>{{ rule.module }}</code>（{{ categoryLabel(rule.module) }}），算法版本 <code>{{ rule.algorithmVersion }}</code>。
            后端同样会强制校验。
          </p>

          <div class="alert" :class="`alert--${gateTone}`" role="status" data-testid="validation-gate">
            <CircleAlert v-if="gateTone !== 'success'" :size="17" aria-hidden="true" />
            <ShieldCheck v-else :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">
                {{ gateTone === 'success' ? '验证门禁已满足' : runsError !== null ? '验证状态未知' : '尚未满足发布门禁' }}
              </p>
              <p>{{ gateMessage }}</p>
            </div>
          </div>

          <p v-if="runsError !== null" class="section-note">
            运行记录加载失败：{{ runsError.message }}。
            <button type="button" class="link-btn" @click="rule !== null && loadRuns(rule)">重试加载</button>
          </p>

          <div v-if="latestRun !== null" class="run-summary" data-testid="latest-run">
            <div class="run-summary__head">
              <StatusBadge :tone="validationStatusMeta(latestRun.status).tone">
                {{ validationStatusMeta(latestRun.status).label }}
              </StatusBadge>
              <span class="run-summary__meta">
                {{ categoryLabel(latestRun.category) }} · 算法 {{ latestRun.algorithmVersion }} · 通过 {{ latestRun.passed }}/{{ latestRun.total }}
                · 耗时 {{ formatDuration(latestRun.durationMs) }}
                <template v-if="latestRun.runByEmail || latestRun.runBy"> · 运行人 {{ latestRun.runByEmail ?? latestRun.runBy }}</template>
                <template v-if="latestRun.createdAt"> · {{ formatDateTime(latestRun.createdAt) }}</template>
              </span>
            </div>
            <p v-if="latestRunResults.length === 0" class="section-note">该次运行未返回逐用例明细。</p>
            <div v-else class="table-wrap run-cases-wrap">
              <table class="data-table data-table--compact" data-testid="validation-cases">
                <thead>
                  <tr>
                    <th>用例</th>
                    <th>结果</th>
                    <th>期望 expected</th>
                    <th>实际 actual</th>
                    <th>差异</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(item, index) in latestRunResults" :key="item.caseId ?? `${item.name}-${index}`">
                    <td>
                      <span class="case-name">{{ item.name }}</span>
                      <code v-if="item.caseId" class="case-id">{{ item.caseId }}</code>
                    </td>
                    <td>
                      <StatusBadge :tone="item.passed ? 'success' : 'danger'" :dot="false">
                        {{ item.passed ? '通过' : '失败' }}
                      </StatusBadge>
                    </td>
                    <td><code class="case-value">{{ resultValueText(item.expected) }}</code></td>
                    <td><code class="case-value">{{ resultValueText(item.actual) }}</code></td>
                    <td>
                      <span v-if="item.differences !== undefined && item.differences.length > 0" class="case-diff">
                        {{ item.differences.join('；') }}
                      </span>
                      <span v-else-if="item.message" class="case-diff">{{ item.message }}</span>
                      <span v-else class="cell-empty">—</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div v-if="latestRun === null && !runsLoading && runsError === null" class="section-note">
            尚无验证运行记录。点击“运行验证”执行代码内置的只读黄金样例，通过后才能审核。
          </div>
        </section>

        <section v-if="canManage" class="review-box" data-testid="approval-box">
          <h3 class="review-box__title">
            <ShieldCheck :size="14" aria-hidden="true" />
            审核与发布
          </h3>
          <p v-if="isSelfReviewer" class="review-box__warn" data-testid="self-review-hint">
            <ShieldAlert :size="14" aria-hidden="true" />
            当前账号是该版本的创建人或提交人：审核人不能与创建人/提交人相同（仅针对通过审核），后端会以 403 forbidden 拒绝自审；请由另一位管理员审核通过。驳回（撤回）仍可由本人执行。
          </p>
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="rule-review-note">审核备注</label>
              <span class="field__hint">通过时必填；驳回时可选</span>
            </div>
            <textarea
              id="rule-review-note"
              v-model="reviewNote"
              class="textarea"
              rows="2"
              placeholder="记录审核依据，例如验证通过、参数评审结论等"
              :disabled="busy !== null"
              data-testid="rule-review-note"
            ></textarea>
            <p v-if="noteError !== ''" class="field__error" role="alert" data-testid="rule-review-note-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ noteError }}
            </p>
          </div>
          <div class="action-row">
            <button
              type="button"
              class="btn btn--primary btn--sm"
              :disabled="!gateCanApprove || busy !== null"
              :title="gateCanApprove ? '通过审核并发布' : gateMessage"
              data-testid="rule-approve"
              @click="handleReview('approve')"
            >
              <LoaderCircle v-if="busy === 'approve'" :size="14" class="spin" aria-hidden="true" />
              <CircleCheck v-else :size="14" aria-hidden="true" />
              {{ busy === 'approve' ? '正在通过…' : '通过审核并发布' }}
            </button>
            <button
              type="button"
              class="btn btn--secondary btn--sm"
              :disabled="busy !== null"
              data-testid="rule-reject"
              @click="handleReview('reject')"
            >
              <LoaderCircle v-if="busy === 'reject'" :size="14" class="spin" aria-hidden="true" />
              <CircleX v-else :size="14" aria-hidden="true" />
              {{ busy === 'reject' ? '正在驳回…' : '驳回' }}
            </button>
            <span v-if="!gateCanApprove" class="action-hint" data-testid="approve-disabled-hint">
              必须先运行并通过验证，通过审核按钮才会启用。
            </span>
          </div>
        </section>
      </template>

      <!-- Retire (published only) -->
      <section v-if="canManage && isPublished" class="retire-box" data-testid="retire-box">
        <div v-if="!retireOpen" class="retire-box__idle">
          <div>
            <h3 class="retire-box__title">
              <PowerOff :size="14" aria-hidden="true" />
              停用当前发布版本
            </h3>
            <p class="section-note">停用后该版本变为 retired，历史保留；若有其他版本，需要重新发布新版本才会生效。</p>
          </div>
          <button type="button" class="btn btn--secondary btn--sm" data-testid="retire-open" @click="retireOpen = true">
            停用当前版本…
          </button>
        </div>
        <div v-else class="confirm-box" data-testid="retire-confirm-box">
          <h3 class="retire-box__title">确认停用 v{{ rule.version }}？</h3>
          <p class="section-note">停用是受审计的状态变更，必须填写备注；停用后如需恢复，只能基于历史版本起草新的回滚草稿并重新走审批。</p>
          <div class="field">
            <label class="field__label" for="rule-retire-note">停用备注（必填）</label>
            <textarea
              id="rule-retire-note"
              v-model="retireNote"
              class="textarea"
              :class="{ 'input--invalid': retireError !== '' }"
              rows="2"
              placeholder="说明停用原因，例如发现参数问题或已被新版本取代"
              :disabled="busy !== null"
              data-testid="retire-note"
            ></textarea>
            <p v-if="retireError !== ''" class="field__error" role="alert" data-testid="retire-note-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ retireError }}
            </p>
          </div>
          <div class="action-row">
            <button
              type="button"
              class="btn btn--primary btn--sm"
              :disabled="busy !== null"
              data-testid="retire-confirm"
              @click="handleRetire"
            >
              <LoaderCircle v-if="busy === 'retire'" :size="14" class="spin" aria-hidden="true" />
              <PowerOff v-else :size="14" aria-hidden="true" />
              {{ busy === 'retire' ? '正在停用…' : '确认停用' }}
            </button>
            <button type="button" class="btn btn--secondary btn--sm" :disabled="busy !== null" @click="retireOpen = false">
              取消
            </button>
          </div>
        </div>
      </section>

      <!-- Rollback draft (published / retired) -->
      <section v-if="canRollbackDraft" class="rollback-box" data-testid="rule-rollback-box">
        <div v-if="!rollbackOpen" class="retire-box__idle">
          <div>
            <h3 class="retire-box__title">
              <RotateCcw :size="14" aria-hidden="true" />
              基于此版本起草回滚
            </h3>
            <p class="section-note">
              复制 v{{ rule.version }} 的参数、范围、数据引用与算法版本，自动生成同 ruleKey 的下一个补丁版本草稿；仍需提交审核、运行验证并审批后才会发布。
            </p>
          </div>
          <button type="button" class="btn btn--secondary btn--sm" data-testid="rollback-open" @click="rollbackOpen = true">
            <RotateCcw :size="14" aria-hidden="true" />
            基于此版本起草回滚…
          </button>
        </div>
        <div v-else class="confirm-box" data-testid="rollback-confirm-box">
          <h3 class="retire-box__title">确认基于 v{{ rule.version }} 起草回滚？</h3>
          <p class="section-note">
            将创建一个新的草稿版本（复制当前版本的参数与影响范围），不会修改或删除此历史版本，也不会自动发布。
          </p>
          <div class="field">
            <label class="field__label" for="rule-rollback-note">回滚备注（必填）</label>
            <textarea
              id="rule-rollback-note"
              v-model="rollbackNote"
              class="textarea"
              :class="{ 'input--invalid': rollbackNoteError !== '' }"
              rows="2"
              placeholder="说明回滚原因与来源，例如：v1.2.0 参数导致偏差，回退到 v1.1.0"
              :disabled="busy !== null"
              data-testid="rollback-note"
            ></textarea>
            <p v-if="rollbackNoteError !== ''" class="field__error" role="alert" data-testid="rollback-note-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ rollbackNoteError }}
            </p>
          </div>
          <div class="action-row">
            <button
              type="button"
              class="btn btn--primary btn--sm"
              :disabled="busy !== null"
              data-testid="rollback-confirm"
              @click="handleRollback"
            >
              <LoaderCircle v-if="busy === 'rollback'" :size="14" class="spin" aria-hidden="true" />
              <RotateCcw v-else :size="14" aria-hidden="true" />
              {{ busy === 'rollback' ? '正在生成草稿…' : '确认起草回滚' }}
            </button>
            <button type="button" class="btn btn--secondary btn--sm" :disabled="busy !== null" @click="rollbackOpen = false">
              取消
            </button>
          </div>
        </div>
      </section>

      <div v-if="actionError !== null" class="alert alert--danger" role="alert" data-testid="rule-action-error">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">操作失败：{{ actionError.message }}</p>
          <p v-if="actionHint !== ''" class="alert__hint">{{ actionHint }}</p>
          <p v-for="(line, index) in errorLines" :key="index" class="alert__hint">{{ line }}</p>
          <p v-if="actionError.requestId !== ''" class="alert__meta">
            错误代码：{{ actionError.code }} · 请求编号：{{ actionError.requestId }}
          </p>
        </div>
      </div>

      <section class="detail-section">
        <h3>
          <Clock :size="14" aria-hidden="true" />
          生命周期与人员
        </h3>
        <ol class="timeline" data-testid="rule-lifecycle">
          <li v-for="item in lifecycle" :key="item.key" class="timeline__item" :class="{ 'is-empty': item.at === '' }">
            <span class="timeline__dot" aria-hidden="true"></span>
            <div class="timeline__body">
              <p class="timeline__label">
                {{ item.label }}
                <span v-if="item.at === ''" class="timeline__empty">未发生</span>
              </p>
              <p class="timeline__meta">
                <UserRound :size="11" aria-hidden="true" />
                {{ item.who }}
                <span>·</span>
                <span>{{ item.at === '' ? '—' : formatDateTime(item.at) }}</span>
              </p>
              <p v-if="item.note !== ''" class="timeline__note">{{ item.key === 'retired' ? '停用备注' : '审核备注' }}：{{ item.note }}</p>
            </div>
          </li>
        </ol>
      </section>

      <p class="audit-note">
        状态机：draft → in_review → published / rejected；rejected 可编辑回 draft；published 不可编辑，发布新版本会自动停用同 ruleKey 的旧 published 版本；retired 只读。所有关键动作写入审计日志。
      </p>
    </div>

    <template #footer>
      <button type="button" class="btn btn--secondary" :disabled="busy !== null" @click="close">关闭</button>
    </template>
  </SlideOver>
</template>

<style scoped>
.loading-line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 28px 4px;
  color: #5d7183;
  font-size: 12.5px;
}

.rule-detail {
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

.detail-head__module {
  color: #3f5669;
  font-size: 12px;
  font-weight: 600;
}

.detail-head__version {
  color: #5c7184;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.detail-head__desc {
  margin-top: 6px;
  color: #6b7e8f;
  font-size: 12px;
  line-height: 1.65;
}

.head-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 10px;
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

.detail-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.detail-section h3,
.section-head h3,
.review-box__title,
.retire-box__title {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #43586b;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.section-note {
  color: #8092a1;
  font-size: 11.5px;
  line-height: 1.65;
}

.section-note--warning {
  color: #9a5b13;
}

.section-note code {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 10.5px;
  background: #eef3f6;
  border-radius: 3px;
  padding: 0 3px;
}

.link-btn {
  padding: 0;
  color: #1f7a70;
  font-size: inherit;
  font-weight: 600;
  background: transparent;
  border: 0;
  text-decoration: underline;
}

.tag-rows {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
}

.tag-row__label {
  flex: 0 0 82px;
  color: #6b7e8f;
  font-size: 11.5px;
  font-weight: 600;
}

.tag-chip {
  display: inline-block;
  max-width: 100%;
  padding: 1px 6px;
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
  background: #eef3f6;
  border: 1px solid #d9e5ec;
  border-radius: 3px;
}

.cell-empty {
  color: #a3b0bb;
  font-size: 11.5px;
}

/* ----------------------------------------------------------------- impact */
.impact-box,
.validation-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  background: #fbfcfd;
  border: 1px solid #e3e9ee;
  border-radius: 6px;
}

.impact-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 14px;
}

.impact-kv {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.impact-kv > span {
  color: #7a8c9c;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.impact-kv > strong {
  color: #263c4f;
  font-size: 12px;
  font-weight: 600;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.impact-kv code {
  font-family: var(--font-mono);
  font-size: 11px;
}

.muted {
  color: #8a9aa8;
  font-weight: 500;
}

.impact-history {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.impact-history h4 {
  color: #3d5366;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.impact-history__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 14px;
  margin: 0;
}

.impact-history__grid > div {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 6px 8px;
  background: #ffffff;
  border: 1px solid #e9eef2;
  border-radius: 4px;
}

.impact-history__grid dt {
  color: #7a8c9c;
  font-size: 10.5px;
  font-weight: 600;
}

.impact-history__grid dd {
  margin: 0;
  color: #263c4f;
  font-size: 12px;
  font-weight: 600;
}

/* ------------------------------------------------------ validation / review */
.alert__hint {
  margin-top: 3px;
  font-weight: 600;
}

.alert code {
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.run-summary {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 9px 10px;
  background: #ffffff;
  border: 1px solid #e5ebf0;
  border-radius: 5px;
}

.run-summary__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.run-summary__meta {
  color: #64788a;
  font-size: 11px;
  line-height: 1.6;
}

.run-cases-wrap {
  max-height: 260px;
  overflow: auto;
  border: 1px solid #e5ebf0;
  border-radius: 4px;
}

.run-cases-wrap .data-table th {
  position: sticky;
  top: 0;
  z-index: 1;
}

.run-cases-wrap .data-table td {
  vertical-align: top;
}

.case-name {
  display: block;
  color: #263c4f;
  font-size: 12px;
  font-weight: 600;
}

.case-id {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10px;
}

.case-value {
  display: block;
  max-width: 200px;
  overflow: hidden;
  color: #33495c;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.6;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.case-diff {
  color: #983434;
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.review-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  background: #fafcfd;
  border: 1px solid #dfe8ee;
  border-radius: 6px;
}

.review-box__warn {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  color: #7a5412;
  font-size: 11.5px;
  line-height: 1.65;
}

.review-box__warn > svg {
  flex: 0 0 auto;
  margin-top: 2px;
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.action-hint {
  color: #8a9aa8;
  font-size: 11px;
  line-height: 1.5;
}

/* -------------------------------------------------------- retire / rollback */
.retire-box,
.rollback-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  border: 1px solid;
  border-radius: 6px;
}

.retire-box {
  background: #fdf9f4;
  border-color: #eedcba;
}

.retire-box .retire-box__title {
  color: #7a5412;
}

.rollback-box {
  background: #f8fafc;
  border-color: #dfe8ee;
}

.retire-box__idle {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 14px;
}

.confirm-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* ------------------------------------------------------------- lifecycle */
.timeline {
  display: flex;
  flex-direction: column;
  gap: 0;
  margin: 0;
  list-style: none;
}

.timeline__item {
  display: flex;
  gap: 9px;
  padding-bottom: 11px;
}

.timeline__item:last-child {
  padding-bottom: 0;
}

.timeline__dot {
  flex: 0 0 auto;
  width: 8px;
  height: 8px;
  margin-top: 5px;
  background: #2f9c8e;
  border-radius: 50%;
  box-shadow: 0 0 0 2px #dff3ef;
}

.timeline__item.is-empty .timeline__dot {
  background: #c7d1da;
  box-shadow: 0 0 0 2px #eef2f5;
}

.timeline__body {
  flex: 1;
  min-width: 0;
}

.timeline__label {
  color: #263c4f;
  font-size: 12px;
  font-weight: 700;
}

.timeline__empty {
  margin-left: 5px;
  color: #a3b0bb;
  font-size: 10.5px;
  font-weight: 500;
}

.timeline__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin-top: 2px;
  color: #6b7e8f;
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.timeline__note {
  margin-top: 2px;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.65;
}

.audit-note {
  padding: 9px 11px;
  color: #7a8c9c;
  font-size: 11px;
  line-height: 1.7;
  background: #f8fafb;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}

.version-diff-status {
  color: #7a8c9c;
  font-size: 11px;
}

.rule-diff-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  background: #f8fafb;
  border: 1px solid #e6edf2;
  border-radius: 6px;
}

.rule-diff-group h4 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: #43586b;
  font-size: 11px;
  font-weight: 700;
}

.rule-diff-count {
  padding: 1px 5px;
  color: #4f6679;
  font-size: 10px;
  font-weight: 600;
  background: #eef3f7;
  border-radius: 999px;
}

.rule-diff-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.rule-diff-item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 7px;
  margin: 0;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.rule-diff-kind {
  padding: 1px 7px;
  color: #2f5c70;
  font-size: 10.5px;
  font-weight: 600;
  background: #eef4f8;
  border-radius: 999px;
}

.rule-diff-kind--added {
  color: #1c684a;
  background: #eaf7f0;
}

.rule-diff-kind--removed {
  color: #a13a3a;
  background: #fdf0ef;
}

.rule-diff-kind--changed {
  color: #8a6216;
  background: #fdf6e7;
}

.rule-diff-code {
  padding: 1px 4px;
  color: #20364b;
  font-family: var(--font-mono);
  font-size: 11px;
  background: #f2f5f8;
  border-radius: 3px;
}

.rule-diff-field {
  color: #2f5c70;
  font-weight: 600;
}

.rule-diff-before {
  color: #a13a3a;
  font-family: var(--font-mono);
  font-size: 11px;
  word-break: break-word;
}

.rule-diff-after {
  color: #1c684a;
  font-family: var(--font-mono);
  font-size: 11px;
  word-break: break-word;
}

@media (max-width: 640px) {
  .detail-grid,
  .impact-summary,
  .impact-history__grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
