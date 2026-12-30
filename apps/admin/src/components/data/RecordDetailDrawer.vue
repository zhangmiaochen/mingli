<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { DataRecord, DataRecordVersion, DataSource } from '@mingli/contracts'
import {
  CircleAlert,
  CircleCheck,
  CircleX,
  History,
  LoaderCircle,
  Pencil,
  Power,
  PowerOff,
  RefreshCw,
  Send,
  ShieldAlert,
} from 'lucide-vue-next'

import { dataApi } from '../../api/data'
import { toApiError, type ApiError } from '../../api/client'
import SlideOver from '../SlideOver.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import {
  authorizationMeta,
  recordTitle,
  reviewStatusMeta,
} from '../../lib/dataCenter'
import { formatDateTime } from '../../lib/format'
import { changeValueText, diffRecordPayloads, type RecordFieldChange } from '../../lib/recordDiff'
import { authState } from '../../stores/auth'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  open: boolean
  recordId: string | null
  sources: DataSource[]
  canManage: boolean
}>()

const emit = defineEmits<{
  close: []
  changed: []
  edit: [record: DataRecord]
}>()

const detail = ref<DataRecord | null>(null)
const versions = ref<DataRecordVersion[]>([])
const loading = ref(false)
const loadError = ref<ApiError | null>(null)
const historyError = ref<ApiError | null>(null)

const reviewNote = ref('')
const noteError = ref('')
const actionError = ref<ApiError | null>(null)
const busy = ref<string | null>(null)
let disposed = false

const source = computed<DataSource | null>(
  () => props.sources.find((item) => item.id === detail.value?.sourceId) ?? null,
)
const sourceAuth = computed(() => authorizationMeta(source.value?.authorizationStatus ?? ''))
const statusMeta = computed(() => reviewStatusMeta(detail.value?.reviewStatus ?? ''))
const errorLines = computed(() =>
  actionError.value === null ? [] : describeErrorDetails(actionError.value.details),
)
// Versions arrive newest first; each entry is compared with the next older one.
const historyDiffs = computed<RecordFieldChange[][]>(() =>
  versions.value.map((version, index) => {
    const previous = versions.value[index + 1]
    return previous === undefined ? [] : diffRecordPayloads(previous.payload, version.payload)
  }),
)
function historyDiffAt(index: number): RecordFieldChange[] {
  return historyDiffs.value[index] ?? []
}
function changeKindLabel(kind: RecordFieldChange['kind']): string {
  return kind === 'added' ? '新增' : kind === 'removed' ? '删除' : '修改'
}
const actionHint = computed(() => {
  const error = actionError.value
  if (error === null) return ''
  if (error.code === 'source_not_authorized') {
    return `当前来源授权状态为“${sourceAuth.value.label}”，需先将来源更新为“已授权”后才能审核通过。`
  }
  if (error.code === 'self_review_forbidden') {
    return '审核人不能是该版本的创建人或内容作者，请使用另一位具备审核权限的管理员账号。'
  }
  return ''
})
const currentUserIsAuthor = computed(() => {
  const record = detail.value
  const user = authState.user
  if (record === null || user === undefined || user === null) return false
  return record.createdBy === user.id || record.createdByEmail === user.email
})
const payloadText = computed(() => JSON.stringify(detail.value?.payload ?? {}, null, 2))
const approvalGate = computed(() => {
  const record = detail.value
  if (record === null) return ''
  if (record.reviewStatus !== 'in_review') return ''
  if (source.value !== null && source.value.authorizationStatus !== 'authorized') {
    return sourceAuth.value.approvalHint
  }
  return ''
})

function historyActionLabel(action: string | undefined): string {
  switch (action) {
    case 'created':
      return '创建'
    case 'updated':
      return '编辑'
    case 'submitted':
      return '提交审核'
    case 'reviewed':
      return '审核'
    case 'retired':
      return '停用'
    case 'reactivated':
      return '启用'
    case 'imported':
      return '导入'
    case 'rolled_back':
      return '导入回滚'
    default:
      return action === undefined || action === '' ? '版本' : action
  }
}

function authorLabel(version: DataRecordVersion): string {
  return version.createdByEmail ?? version.createdBy ?? '—'
}

async function load(): Promise<void> {
  const id = props.recordId
  if (id === null || id === '') return
  loading.value = true
  loadError.value = null
  historyError.value = null
  disposed = false
  try {
    const record = await dataApi.record(id)
    if (disposed) return
    detail.value = record
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
    if (!disposed) loading.value = false
    return
  }
  if (!disposed) loading.value = false
  try {
    const history = await dataApi.recordHistory(id)
    if (disposed) return
    versions.value = history
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) historyError.value = apiError
  }
}

watch(
  () => [props.open, props.recordId] as const,
  ([open, id]) => {
    if (!open || id === null || id === '') return
    detail.value = null
    versions.value = []
    reviewNote.value = ''
    noteError.value = ''
    actionError.value = null
    void load()
  },
  { immediate: true },
)

function close(): void {
  if (busy.value !== null) return
  emit('close')
}

function startEdit(): void {
  if (detail.value === null || busy.value !== null) return
  emit('edit', detail.value)
}

async function runAction(kind: 'submit' | 'approve' | 'reject' | 'retire' | 'reactivate'): Promise<void> {
  const record = detail.value
  if (record === null || busy.value !== null || !props.canManage) return
  actionError.value = null
  noteError.value = ''
  if (kind === 'approve' && reviewNote.value.trim() === '') {
    noteError.value = '审核通过需要填写审核备注'
    return
  }
  busy.value = kind
  try {
    if (kind === 'submit') {
      await dataApi.submitRecord(record.id)
      pushToast({ tone: 'success', title: '已提交审核', message: `记录 ${record.key} 已提交，等待另一位管理员审核。` })
    } else if (kind === 'approve' || kind === 'reject') {
      const comment = reviewNote.value.trim()
      await dataApi.reviewRecord(record.id, {
        action: kind,
        comment: comment === '' ? undefined : comment,
      })
      reviewNote.value = ''
      pushToast({
        tone: 'success',
        title: kind === 'approve' ? '审核已通过' : '记录已驳回',
        message: `记录 ${record.key} 的审核结果已保存。`,
      })
    } else if (kind === 'retire') {
      await dataApi.retireRecord(record.id)
      pushToast({ tone: 'success', title: '记录已停用', message: `记录 ${record.key} 已停用，历史版本保留。` })
    } else {
      await dataApi.reactivateRecord(record.id)
      pushToast({ tone: 'success', title: '记录已启用', message: `记录 ${record.key} 已重新启用。` })
    }
    await load()
    emit('changed')
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) actionError.value = apiError
  } finally {
    busy.value = null
  }
}

function retry(): void {
  void load()
}

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <SlideOver
    :open="open"
    size="lg"
    eyebrow="基础资料 · 资料记录"
    :title="detail !== null ? `记录详情 · ${recordTitle(detail)}` : '记录详情'"
    :description="detail !== null ? `${detail.dataset} · 版本 v${detail.version}` : '记录内容、版本历史与审核操作'"
    @close="close"
  >
    <div v-if="loading && detail === null" class="loading-line" role="status">
      <LoaderCircle :size="16" class="spin" aria-hidden="true" />
      正在读取记录与版本历史…
    </div>

    <StatePanel
      v-else-if="loadError !== null && detail === null"
      :tone="loadError.status === 403 ? 'warning' : 'danger'"
      title="记录加载失败"
      :description="loadError.message"
    >
      <button v-if="loadError.status !== 403" type="button" class="btn btn--secondary" @click="retry">
        <RefreshCw :size="15" aria-hidden="true" />
        重新加载
      </button>
    </StatePanel>

    <div v-else-if="detail !== null" class="record-detail" data-testid="record-detail">
      <div class="detail-head">
        <div class="detail-head__badges">
          <StatusBadge :tone="statusMeta.tone">{{ statusMeta.label }}</StatusBadge>
          <StatusBadge :tone="detail.active ? 'success' : 'neutral'">
            {{ detail.active ? '已启用' : '已停用' }}
          </StatusBadge>
          <span class="detail-head__version">v{{ detail.version }}</span>
        </div>
        <p class="detail-head__desc">{{ statusMeta.description }}</p>
      </div>

      <dl class="detail-grid">
        <div class="detail-grid__wide">
          <dt>记录 ID</dt>
          <dd><code class="detail-code">{{ detail.id }}</code></dd>
        </div>
        <div>
          <dt>记录键 key</dt>
          <dd><code class="detail-code">{{ detail.key }}</code></dd>
        </div>
        <div>
          <dt>所属数据集</dt>
          <dd><code class="detail-code">{{ detail.datasetId }}</code></dd>
        </div>
        <div class="detail-grid__wide">
          <dt>数据来源</dt>
          <dd class="source-line">
            <template v-if="source !== null">
              <span>{{ source.name }}</span>
              <code class="detail-code">{{ source.code }}</code>
              <StatusBadge
                :tone="sourceAuth.tone"
                data-testid="source-auth-badge"
              >
                {{ sourceAuth.label }}
              </StatusBadge>
            </template>
            <template v-else>
              <span class="detail-empty-inline">未找到来源（{{ detail.sourceId || '—' }}）</span>
              <StatusBadge tone="warning">未知</StatusBadge>
            </template>
          </dd>
        </div>
        <div>
          <dt>创建</dt>
          <dd>
            {{ detail.createdByEmail ?? detail.createdBy ?? '—' }}
            <span class="detail-sub">{{ formatDateTime(detail.createdAt) }}</span>
          </dd>
        </div>
        <div>
          <dt>最后修改</dt>
          <dd>
            {{ detail.updatedByEmail ?? detail.updatedBy ?? '—' }}
            <span class="detail-sub">{{ formatDateTime(detail.updatedAt) }}</span>
          </dd>
        </div>
      </dl>

      <div
        v-if="source !== null && source.authorizationStatus !== 'authorized'"
        class="alert alert--warning"
        data-testid="record-source-warning"
      >
        <ShieldAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">来源尚未完成授权登记（{{ sourceAuth.label }}）</p>
          <p>{{ sourceAuth.approvalHint }} 记录可以保存、导入与提交审核，但审核通过会被后端拒绝并返回 422 <code>source_not_authorized</code>。</p>
        </div>
      </div>

      <section class="detail-section">
        <div class="section-head">
          <h3>当前版本 Payload（v{{ detail.version }}）</h3>
          <button
            v-if="canManage && detail.reviewStatus !== 'in_review'"
            type="button"
            class="btn btn--secondary btn--sm"
            :disabled="busy !== null"
            data-testid="record-edit"
            @click="startEdit"
          >
            <Pencil :size="14" aria-hidden="true" />
            编辑记录
          </button>
        </div>
        <pre class="code-block" data-testid="record-payload">{{ payloadText }}</pre>
        <p class="section-note">编辑、审核、停用与启用都会追加新的不可变版本，旧版本不会被覆盖。</p>
      </section>

      <section v-if="canManage" class="detail-section">
        <h3>记录操作</h3>
        <div class="action-row">
          <button
            v-if="detail.reviewStatus === 'draft' || detail.reviewStatus === 'rejected'"
            type="button"
            class="btn btn--primary btn--sm"
            :disabled="busy !== null"
            data-testid="record-submit"
            @click="runAction('submit')"
          >
            <LoaderCircle v-if="busy === 'submit'" :size="14" class="spin" aria-hidden="true" />
            <Send v-else :size="14" aria-hidden="true" />
            {{ busy === 'submit' ? '正在提交…' : '提交审核' }}
          </button>
          <button
            v-if="detail.active"
            type="button"
            class="btn btn--secondary btn--sm"
            :disabled="busy !== null"
            data-testid="record-retire"
            @click="runAction('retire')"
          >
            <LoaderCircle v-if="busy === 'retire'" :size="14" class="spin" aria-hidden="true" />
            <PowerOff v-else :size="14" aria-hidden="true" />
            {{ busy === 'retire' ? '正在停用…' : '停用记录' }}
          </button>
          <button
            v-else
            type="button"
            class="btn btn--secondary btn--sm"
            :disabled="busy !== null"
            data-testid="record-reactivate"
            @click="runAction('reactivate')"
          >
            <LoaderCircle v-if="busy === 'reactivate'" :size="14" class="spin" aria-hidden="true" />
            <Power v-else :size="14" aria-hidden="true" />
            {{ busy === 'reactivate' ? '正在启用…' : '启用记录' }}
          </button>
        </div>
        <p v-if="detail.reviewStatus === 'in_review'" class="section-note">
          当前版本待审核：请在下方填写审核备注后通过或驳回。
        </p>
      </section>

      <section
        v-if="canManage && detail.reviewStatus === 'in_review'"
        class="review-box"
        data-testid="record-review-box"
      >
        <h3 class="review-box__title">审核当前版本</h3>
        <p v-if="approvalGate !== ''" class="review-box__gate">
          <ShieldAlert :size="14" aria-hidden="true" />
          {{ approvalGate }}
        </p>
        <p v-if="currentUserIsAuthor" class="review-box__gate" data-testid="self-review-hint">
          <ShieldAlert :size="14" aria-hidden="true" />
          当前账号是该版本的创建人，审核人不能与创建人相同；提交后后端会以 422 self_review_forbidden 拒绝。
        </p>
        <div class="field">
          <label class="field__label" for="record-review-note">审核备注</label>
          <textarea
            id="record-review-note"
            v-model="reviewNote"
            class="textarea"
            rows="2"
            placeholder="通过审核时必填；驳回时可选，建议说明驳回原因"
            :disabled="busy !== null"
            data-testid="record-review-note"
          ></textarea>
          <p v-if="noteError !== ''" class="field__error" role="alert" data-testid="record-review-note-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ noteError }}
          </p>
        </div>
        <div class="action-row">
          <button
            type="button"
            class="btn btn--primary btn--sm"
            :disabled="busy !== null"
            data-testid="record-review-approve"
            @click="runAction('approve')"
          >
            <LoaderCircle v-if="busy === 'approve'" :size="14" class="spin" aria-hidden="true" />
            <CircleCheck v-else :size="14" aria-hidden="true" />
            {{ busy === 'approve' ? '正在通过…' : '通过审核' }}
          </button>
          <button
            type="button"
            class="btn btn--secondary btn--sm"
            :disabled="busy !== null"
            data-testid="record-review-reject"
            @click="runAction('reject')"
          >
            <LoaderCircle v-if="busy === 'reject'" :size="14" class="spin" aria-hidden="true" />
            <CircleX v-else :size="14" aria-hidden="true" />
            {{ busy === 'reject' ? '正在驳回…' : '驳回' }}
          </button>
        </div>
      </section>

      <div v-if="actionError !== null" class="alert alert--danger" role="alert" data-testid="record-action-error">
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
        <div class="section-head">
          <h3>
            <History :size="14" aria-hidden="true" />
            版本历史
            <span class="section-count">{{ versions.length }}</span>
          </h3>
        </div>
        <p v-if="historyError !== null" class="alert alert--warning" role="status">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>版本历史加载失败：{{ historyError.message }}</span>
        </p>
        <p v-else-if="versions.length === 0" class="detail-empty">暂无历史版本记录。</p>
        <ol v-else class="history-list" data-testid="record-history">
          <li v-for="(version, index) in versions" :key="`${version.version}-${version.action ?? ''}-${version.id ?? ''}`" class="history-item">
            <div class="history-item__head">
              <span class="history-version">v{{ version.version }}</span>
              <span class="history-action">{{ historyActionLabel(version.action) }}</span>
              <StatusBadge v-if="version.reviewStatus" :tone="reviewStatusMeta(version.reviewStatus).tone" :dot="false">
                {{ reviewStatusMeta(version.reviewStatus).label }}
              </StatusBadge>
              <StatusBadge v-if="version.active !== undefined" :tone="version.active ? 'success' : 'neutral'" :dot="false">
                {{ version.active ? '启用' : '停用' }}
              </StatusBadge>
            </div>
            <p class="history-meta">
              {{ authorLabel(version) }} · {{ formatDateTime(version.createdAt) }}
              <template v-if="version.reviewedAt">
                · 审核 {{ version.reviewedByEmail ?? version.reviewedBy ?? '—' }} {{ formatDateTime(version.reviewedAt) }}
              </template>
            </p>
            <p v-if="version.reviewComment" class="history-comment">审核备注：{{ version.reviewComment }}</p>
            <p class="history-diff" data-testid="record-history-diff">
              <template v-if="index + 1 < versions.length">
                与 v{{ versions[index + 1]?.version }} 相比：
                <template v-if="historyDiffAt(index).length === 0">Payload 无字段变化</template>
                <span
                  v-for="change in historyDiffAt(index)"
                  :key="change.field"
                  class="history-diff__chip"
                  :class="`history-diff__chip--${change.kind}`"
                >
                  {{ change.field }} {{ changeKindLabel(change.kind) }}
                </span>
              </template>
              <template v-else>初始版本（无更早版本可比较）</template>
            </p>
            <details v-if="historyDiffAt(index).length > 0" class="history-diff-detail">
              <summary>查看字段变化值</summary>
              <ul>
                <li v-for="change in historyDiffAt(index)" :key="change.field">
                  <code class="key-code">{{ change.field }}</code>：
                  <code class="history-diff__before">{{ changeValueText(change, 'before') }}</code>
                  →
                  <code class="history-diff__after">{{ changeValueText(change, 'after') }}</code>
                </li>
              </ul>
            </details>
            <details class="history-payload">
              <summary>查看该版本 Payload</summary>
              <pre class="code-block">{{ JSON.stringify(version.payload, null, 2) }}</pre>
            </details>
          </li>
        </ol>
      </section>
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

.record-detail {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.detail-head {
  padding-bottom: 14px;
  border-bottom: 1px solid #edf1f4;
}

.detail-head__badges {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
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

.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 13px 20px;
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

.source-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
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

.detail-sub {
  display: block;
  color: #8092a1;
  font-size: 11.5px;
}

.detail-empty-inline {
  color: #8092a1;
}

.alert code {
  font-family: var(--font-mono);
  font-size: 11px;
}

.alert__hint {
  margin-top: 3px;
  font-weight: 600;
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

.detail-section h3,
.review-box__title {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #43586b;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.section-count {
  padding: 0 5px;
  color: #5c7184;
  font-family: var(--font-mono);
  font-size: 10.5px;
  background: #eef2f5;
  border-radius: 3px;
}

.section-note {
  color: #8092a1;
  font-size: 11.5px;
  line-height: 1.65;
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.review-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 13px 14px;
  background: #fafcfd;
  border: 1px solid #e3e9ee;
  border-radius: 6px;
}

.review-box__gate {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  color: #7a5412;
  font-size: 11.5px;
  line-height: 1.65;
}

.review-box__gate > svg {
  flex: 0 0 auto;
  margin-top: 2px;
}

.history-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 0;
  list-style: none;
}

.history-item {
  padding: 10px 12px;
  background: #fbfcfd;
  border: 1px solid #e7ecf0;
  border-radius: 5px;
}

.history-item__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
}

.history-version {
  color: #1c3247;
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 700;
}

.history-action {
  color: #3f5669;
  font-size: 12px;
  font-weight: 600;
}

.history-meta {
  margin-top: 4px;
  color: #7a8c9c;
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.history-comment {
  margin-top: 3px;
  color: #4e6274;
  font-size: 11.5px;
  line-height: 1.6;
}

.history-diff {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 6px;
  margin-top: 5px;
  color: #4e6274;
  font-size: 11px;
  line-height: 1.6;
}

.history-diff__chip {
  display: inline-block;
  border-radius: 999px;
  padding: 1px 7px;
  background: #eef4f8;
  color: #2f5c70;
  font-size: 10.5px;
  font-weight: 600;
}

.history-diff__chip--added {
  background: #eaf7f0;
  color: #1c684a;
}

.history-diff__chip--removed {
  background: #fdf0ef;
  color: #a13a3a;
}

.history-diff__chip--changed {
  background: #fdf6e7;
  color: #8a6216;
}

.history-diff-detail {
  margin-top: 4px;
}

.history-diff-detail summary {
  color: #2f6c7a;
  font-size: 11px;
  cursor: pointer;
}

.history-diff-detail ul {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 5px 0 0;
  padding-left: 16px;
  color: #4e6274;
  font-size: 11px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.history-diff__before {
  color: #a13a3a;
}

.history-diff__after {
  color: #1c684a;
}

.history-payload {
  margin-top: 6px;
}

.history-payload summary {
  color: #2f6c7a;
  font-size: 11.5px;
  cursor: pointer;
}

.history-payload .code-block {
  margin-top: 6px;
  max-height: 220px;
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

@media (max-width: 640px) {
  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
