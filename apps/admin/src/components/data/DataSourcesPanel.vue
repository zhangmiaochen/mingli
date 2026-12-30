<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import type { DataSource, DataSourceInput } from '@mingli/contracts'
import {
  CircleAlert,
  Database,
  ExternalLink,
  LoaderCircle,
  Pencil,
  Plus,
  Save,
  ShieldAlert,
  ShieldCheck,
} from 'lucide-vue-next'

import { dataApi } from '../../api/data'
import { toApiError, type ApiError } from '../../api/client'
import SlideOver from '../SlideOver.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import {
  AUTHORIZATION_STATUSES,
  DATASET_SOURCE_KINDS,
  authorizationMeta,
  buildSourceInput,
  emptySourceForm,
  sourceFormValues,
  sourceKindLabel,
  validateSourceForm,
  type SourceFormErrors,
  type SourceFormValues,
} from '../../lib/dataCenter'
import { formatDateTime } from '../../lib/format'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  sources: DataSource[]
  canManage: boolean
}>()

const emit = defineEmits<{
  changed: []
}>()

const formOpen = ref(false)
const editing = ref<DataSource | null>(null)
const values = reactive<SourceFormValues>(emptySourceForm())
const errors = ref<SourceFormErrors>({})
const attempted = ref(false)
const saving = ref(false)
const submitError = ref<ApiError | null>(null)

const isEdit = computed(() => editing.value !== null)
const title = computed(() => (isEdit.value ? `编辑数据来源 · ${editing.value?.code ?? ''}` : '新增数据来源'))
const errorLines = computed(() =>
  submitError.value === null ? [] : describeErrorDetails(submitError.value.details),
)
const authPreview = computed(() => authorizationMeta(values.authorizationStatus))

function reset(values_: SourceFormValues): void {
  Object.assign(values, values_)
  errors.value = {}
  submitError.value = null
  attempted.value = false
}

function openCreate(): void {
  if (!props.canManage) return
  editing.value = null
  reset(emptySourceForm())
  formOpen.value = true
}

function openEdit(source: DataSource): void {
  if (!props.canManage) return
  editing.value = source
  reset(sourceFormValues(source))
  formOpen.value = true
}

function close(): void {
  if (saving.value) return
  formOpen.value = false
}

async function handleSubmit(): Promise<void> {
  if (saving.value || !props.canManage) return
  attempted.value = true
  submitError.value = null
  const nextErrors = validateSourceForm(values)
  errors.value = nextErrors
  if (Object.keys(nextErrors).length > 0) return
  saving.value = true
  try {
    const input = buildSourceInput(values)
    let saved: DataSource
    if (editing.value !== null) {
      // `code` is immutable after creation; never send it in the PATCH body.
      const patch: Partial<DataSourceInput> = { ...input }
      delete patch.code
      saved = await dataApi.updateSource(editing.value.id, patch)
    } else {
      saved = await dataApi.createSource(input)
    }
    pushToast({
      tone: 'success',
      title: editing.value === null ? '数据来源已创建' : '数据来源已更新',
      message: `${saved.name}（${saved.code || 'synthetic'}）授权状态：${authorizationMeta(saved.authorizationStatus).label}。`,
    })
    formOpen.value = false
    emit('changed')
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) submitError.value = apiError
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="panel sources-panel" data-testid="sources-panel">
    <div class="panel__header">
      <div>
        <h2 class="panel__title">
          <Database :size="17" aria-hidden="true" />
          数据来源
        </h2>
        <p class="panel__subtitle">
          登记资料来源、许可与授权状态。记录通过审核前，其来源必须为“已授权”；选择“已授权”时必须填写许可名称，以及许可链接或备注中的授权依据。来源不物理删除。
        </p>
      </div>
      <button
        v-if="canManage"
        type="button"
        class="btn btn--primary btn--sm"
        data-testid="source-create"
        @click="openCreate"
      >
        <Plus :size="14" aria-hidden="true" />
        新增来源
      </button>
    </div>

    <div
      v-if="sources.length === 0"
      class="empty-wrap"
    >
      <StatePanel
        compact
        :icon="Database"
        title="尚未登记数据来源"
        :description="canManage ? '新增一个来源并登记授权状态后，便可在资料记录与导入批次中选择它。' : '当前没有可查看的数据来源。请联系具备 admin.data.manage 权限的管理员登记来源。'"
      />
    </div>

    <div v-else class="table-wrap">
      <table class="data-table sources-table" data-testid="sources-table">
        <thead>
          <tr>
            <th>来源</th>
            <th>类型</th>
            <th>出版方 / 许可</th>
            <th>授权状态</th>
            <th>来源版本</th>
            <th>更新时间</th>
            <th v-if="canManage" class="col-actions">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="source in sources" :key="source.id" :data-source-id="source.id">
            <td>
              <span class="source-name">{{ source.name }}</span>
              <code class="source-code">{{ source.code }}</code>
              <span class="source-id" :title="source.id">ID {{ source.id }}</span>
              <span v-if="source.notes !== ''" class="source-notes" :title="source.notes">{{ source.notes }}</span>
            </td>
            <td>
              <span class="kind-label">{{ sourceKindLabel(source.kind) }}</span>
              <code class="kind-code">{{ source.kind }}</code>
            </td>
            <td>
              <span class="publisher">{{ source.publisher || '—' }}</span>
              <span class="license">
                {{ source.licenseName || '未登记许可名称' }}
                <a
                  v-if="source.licenseUrl !== ''"
                  :href="source.licenseUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="license-link"
                >
                  <ExternalLink :size="11" aria-hidden="true" />
                  许可链接
                </a>
              </span>
            </td>
            <td>
              <StatusBadge :tone="authorizationMeta(source.authorizationStatus).tone">
                {{ authorizationMeta(source.authorizationStatus).label }}
              </StatusBadge>
              <span class="auth-desc">{{ authorizationMeta(source.authorizationStatus).description }}</span>
            </td>
            <td>
              <span class="source-version">{{ source.sourceVersion || '—' }}</span>
              <span v-if="source.recordCount !== undefined" class="record-count">引用 {{ source.recordCount }} 条记录</span>
            </td>
            <td>
              <span class="source-time">{{ formatDateTime(source.updatedAt ?? source.createdAt) }}</span>
            </td>
            <td v-if="canManage" class="col-actions">
              <button
                type="button"
                class="btn btn--ghost btn--sm"
                :data-testid="`source-edit-${source.id}`"
                @click="openEdit(source)"
              >
                <Pencil :size="13" aria-hidden="true" />
                编辑
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <SlideOver
      :open="formOpen"
      eyebrow="基础资料 · 数据来源"
      :title="title"
      :description="isEdit ? '来源编码创建后不可修改；授权状态会影响引用该来源的记录能否通过审核。' : '登记来源信息与授权状态，供资料记录与导入批次选择。'"
      @close="close"
    >
      <form class="source-form" novalidate @submit.prevent="handleSubmit">
        <div class="form-row">
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-code">
                来源编码 code
                <span class="field__required" aria-hidden="true">*</span>
              </label>
            </div>
            <input
              id="source-code"
              v-model="values.code"
              class="input"
              :class="{ 'input--invalid': attempted && errors.code !== undefined }"
              type="text"
              autocomplete="off"
              placeholder="例如 synthetic.classics.v1"
              :disabled="isEdit || saving"
              data-testid="source-code"
            />
            <p v-if="attempted && errors.code !== undefined" class="field__error" role="alert" data-testid="source-code-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ errors.code }}
            </p>
            <p v-else class="field__hint">{{ isEdit ? '来源编码创建后不可修改。' : '字母或数字开头，仅允许字母、数字、点、下划线与连字符，长度不超过 64。' }}</p>
          </div>

          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-name">
                来源名称
                <span class="field__required" aria-hidden="true">*</span>
              </label>
            </div>
            <input
              id="source-name"
              v-model="values.name"
              class="input"
              :class="{ 'input--invalid': attempted && errors.name !== undefined }"
              type="text"
              placeholder="例如：合成测试典籍来源"
              :disabled="saving"
              data-testid="source-name"
            />
            <p v-if="attempted && errors.name !== undefined" class="field__error" role="alert" data-testid="source-name-error">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ errors.name }}
            </p>
          </div>
        </div>

        <div class="form-row">
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-kind">
                来源类型
                <span class="field__required" aria-hidden="true">*</span>
              </label>
            </div>
            <select
              id="source-kind"
              v-model="values.kind"
              class="input"
              :disabled="saving"
              data-testid="source-kind"
            >
              <option v-for="kind in DATASET_SOURCE_KINDS" :key="kind" :value="kind">
                {{ sourceKindLabel(kind) }}（{{ kind }}）
              </option>
            </select>
            <p v-if="errors.kind !== undefined" class="field__error" role="alert">{{ errors.kind }}</p>
          </div>

          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-auth">
                授权状态
                <span class="field__required" aria-hidden="true">*</span>
              </label>
              <StatusBadge :tone="authPreview.tone">{{ authPreview.label }}</StatusBadge>
            </div>
            <select
              id="source-auth"
              v-model="values.authorizationStatus"
              class="input"
              :disabled="saving"
              data-testid="source-auth"
            >
              <option v-for="status in AUTHORIZATION_STATUSES" :key="status" :value="status">
                {{ authorizationMeta(status).label }}（{{ status }}）
              </option>
            </select>
            <div class="auth-hint" :class="`auth-hint--${authPreview.tone}`" data-testid="source-auth-hint">
              <ShieldAlert v-if="values.authorizationStatus !== 'authorized'" :size="14" aria-hidden="true" />
              <ShieldCheck v-else :size="14" aria-hidden="true" />
              <span>{{ authPreview.description }}{{ values.authorizationStatus === 'authorized' ? '' : ` ${authPreview.approvalHint}` }}</span>
            </div>
          </div>
        </div>

        <div class="form-row">
          <div class="field">
            <label class="field__label" for="source-publisher">出版方 / 维护方</label>
            <input
              id="source-publisher"
              v-model="values.publisher"
              class="input"
              type="text"
              placeholder="可选"
              :disabled="saving"
              data-testid="source-publisher"
            />
          </div>
          <div class="field">
            <label class="field__label" for="source-version">来源版本</label>
            <input
              id="source-version"
              v-model="values.sourceVersion"
              class="input"
              type="text"
              placeholder="例如 2024.1 / v1"
              :disabled="saving"
              data-testid="source-version"
            />
          </div>
        </div>

        <div class="form-row">
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-license-name">许可名称</label>
              <span v-if="errors.licenseName !== undefined" class="field__error-inline">{{ errors.licenseName }}</span>
            </div>
            <input
              id="source-license-name"
              v-model="values.licenseName"
              class="input"
              :class="{ 'input--invalid': attempted && errors.licenseName !== undefined }"
              type="text"
              placeholder="例如 CC BY 4.0 / 内部授权"
              :disabled="saving"
              data-testid="source-licenseName"
            />
            <p v-if="attempted && errors.licenseName !== undefined" class="field__error" role="alert">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ errors.licenseName }}
            </p>
          </div>
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="source-license-url">许可链接</label>
              <span v-if="errors.licenseUrl !== undefined" class="field__error-inline">{{ errors.licenseUrl }}</span>
            </div>
            <input
              id="source-license-url"
              v-model="values.licenseUrl"
              class="input"
              :class="{ 'input--invalid': attempted && errors.licenseUrl !== undefined }"
              type="url"
              placeholder="https://…"
              :disabled="saving"
              data-testid="source-licenseUrl"
            />
            <p v-if="attempted && errors.licenseUrl !== undefined" class="field__error" role="alert">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ errors.licenseUrl }}
            </p>
          </div>
        </div>

        <div class="field">
          <label class="field__label" for="source-notes">备注</label>
          <textarea
            id="source-notes"
            v-model="values.notes"
            class="textarea"
            rows="3"
            placeholder="授权范围、限制说明或登记依据，可选"
            :disabled="saving"
            data-testid="source-notes"
          ></textarea>
          <p v-if="attempted && errors.notes !== undefined" class="field__error" role="alert">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.notes }}
          </p>
        </div>

        <div v-if="submitError !== null" class="alert alert--danger" role="alert" data-testid="source-form-error">
          <CircleAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">{{ isEdit ? '保存数据来源失败' : '创建数据来源失败' }}</p>
            <p>{{ submitError.message }}</p>
            <p v-for="(line, index) in errorLines" :key="index" class="alert__hint">{{ line }}</p>
            <p v-if="submitError.requestId !== ''" class="alert__meta">
              错误代码：{{ submitError.code }} · 请求编号：{{ submitError.requestId }}
            </p>
          </div>
        </div>
      </form>

      <template #footer>
        <button type="button" class="btn btn--secondary" :disabled="saving" @click="close">取消</button>
        <button type="button" class="btn btn--primary" :disabled="saving" data-testid="source-save" @click="handleSubmit">
          <LoaderCircle v-if="saving" :size="16" class="spin" aria-hidden="true" />
          <Save v-else :size="16" aria-hidden="true" />
          {{ saving ? '正在保存…' : isEdit ? '保存修改' : '创建来源' }}
        </button>
      </template>
    </SlideOver>
  </section>
</template>

<style scoped>
.sources-panel {
  overflow: hidden;
}

.empty-wrap {
  padding: 20px;
}

.sources-table {
  min-width: 1040px;
}

.source-name {
  display: block;
  color: #1c3247;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
}

.source-code {
  display: inline-block;
  margin-top: 2px;
  color: #1f6f66;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.source-id {
  display: block;
  max-width: 190px;
  margin-top: 1px;
  overflow: hidden;
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.source-notes {
  display: -webkit-box;
  max-width: 240px;
  margin-top: 3px;
  overflow: hidden;
  color: #7a8c9c;
  font-size: 11px;
  line-height: 1.55;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.kind-label {
  display: block;
  color: #33495c;
  font-size: 12.5px;
}

.kind-code {
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10px;
}

.publisher {
  display: block;
  color: #33495c;
  font-size: 12.5px;
}

.license {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 2px;
  color: #7a8c9c;
  font-size: 11px;
}

.license-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: 11px;
}

.auth-desc {
  display: block;
  max-width: 210px;
  margin-top: 3px;
  color: #8a9aa8;
  font-size: 10.5px;
  line-height: 1.5;
}

.source-version {
  display: block;
  color: #33495c;
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.record-count {
  display: block;
  margin-top: 2px;
  color: #8a9aa8;
  font-size: 10.5px;
}

.source-time {
  color: #4e6274;
  font-size: 12px;
  white-space: nowrap;
}

.col-actions {
  text-align: right !important;
  white-space: nowrap;
}

.source-form {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.auth-hint {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 10px;
  font-size: 11.5px;
  line-height: 1.65;
  border: 1px solid;
  border-radius: 4px;
}

.auth-hint > svg {
  flex: 0 0 auto;
  margin-top: 2px;
}

.auth-hint--success {
  color: #1c6644;
  background: #edf8f2;
  border-color: #bfe3d0;
}

.auth-hint--warning {
  color: #7a5412;
  background: #fdf9ef;
  border-color: #eedcba;
}

.auth-hint--danger {
  color: #8d3030;
  background: #fdf3f2;
  border-color: #f0cbc8;
}

.auth-hint--neutral {
  color: #4a5d6f;
  background: #f3f6f8;
  border-color: #dfe6ec;
}

.field__error-inline {
  color: #a13a3a;
  font-size: 11px;
}

.alert__hint {
  margin-top: 3px;
  font-weight: 600;
}

@media (max-width: 640px) {
  .form-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
