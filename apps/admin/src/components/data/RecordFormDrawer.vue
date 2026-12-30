<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { DataRecord, DataSource, DatasetSchema } from '@mingli/contracts'
import { CircleAlert, LoaderCircle, Save, ShieldAlert } from 'lucide-vue-next'

import { dataApi } from '../../api/data'
import { toApiError, type ApiError } from '../../api/client'
import SlideOver from '../SlideOver.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import {
  authorizationMeta,
  buildRecordPayload,
  fieldTypeLabel,
  recordFormValues,
  validateRecordIdentity,
} from '../../lib/dataCenter'

const props = defineProps<{
  open: boolean
  mode: 'create' | 'edit'
  record: DataRecord | null
  datasets: DatasetSchema[]
  sources: DataSource[]
  defaultDataset: string
}>()

const emit = defineEmits<{
  close: []
  saved: [record: DataRecord]
}>()

const form = reactive({
  datasetId: '',
  key: '',
  sourceId: '',
})

const values = reactive<Record<string, string>>({})
const keyError = ref('')
const sourceError = ref('')
const fieldErrors = ref<Record<string, string>>({})
const submitError = ref<ApiError | null>(null)
const saving = ref(false)
const attempted = ref(false)

const isEdit = computed(() => props.mode === 'edit' && props.record !== null)
const schema = computed<DatasetSchema | null>(
  () => props.datasets.find((dataset) => dataset.key === form.datasetId) ?? null,
)
const selectedSource = computed<DataSource | null>(
  () => props.sources.find((source) => source.id === form.sourceId) ?? null,
)
const sourceAuth = computed(() => authorizationMeta(selectedSource.value?.authorizationStatus ?? ''))
const errorLines = computed(() =>
  submitError.value === null ? [] : describeErrorDetails(submitError.value.details),
)
const title = computed(() =>
  isEdit.value && props.record !== null ? `编辑记录 · ${props.record.key}` : '新增资料记录',
)
const description = computed(() =>
  schema.value === null
    ? '请选择数据集后填写记录。'
    : `数据集 ${schema.value.name || schema.value.key} · ${schema.value.fields.length} 个字段。保存后会生成新的不可变版本。`,
)
const canSubmit = computed(() => !saving.value && schema.value !== null)

function resetValues(): void {
  for (const key of Object.keys(values)) delete values[key]
  fieldErrors.value = {}
}

function applyCreateDefaults(): void {
  const dataset =
    props.datasets.find((item) => item.key === props.defaultDataset) ?? props.datasets[0] ?? null
  form.datasetId = dataset?.key ?? ''
  form.key = ''
  const preferred =
    props.sources.find((source) => source.authorizationStatus === 'authorized') ?? props.sources[0] ?? null
  form.sourceId = preferred?.id ?? ''
  resetValues()
}

function initialise(): void {
  keyError.value = ''
  sourceError.value = ''
  fieldErrors.value = {}
  submitError.value = null
  attempted.value = false
  if (props.mode === 'edit' && props.record !== null) {
    const record = props.record
    form.datasetId = record.dataset
    form.key = record.key
    form.sourceId = record.sourceId
    resetValues()
    const target = props.datasets.find((dataset) => dataset.key === record.dataset)
    if (target !== undefined) Object.assign(values, recordFormValues(target.fields, record.payload))
  } else {
    applyCreateDefaults()
  }
}

watch(
  () => [props.open, props.mode, props.record?.id ?? '', props.defaultDataset] as const,
  ([open]) => {
    if (open) initialise()
  },
  { immediate: true },
)

function onDatasetChange(): void {
  // Switching dataset in create mode discards values typed for the previous schema.
  resetValues()
  keyError.value = ''
  submitError.value = null
}

function close(): void {
  if (saving.value) return
  emit('close')
}

async function handleSubmit(): Promise<void> {
  if (!canSubmit.value) return
  attempted.value = true
  submitError.value = null
  const identity = validateRecordIdentity(form.key, form.sourceId)
  keyError.value = identity.keyError
  sourceError.value = identity.sourceError
  if (schema.value === null) return
  const base = isEdit.value && props.record !== null ? props.record.payload : {}
  const built = buildRecordPayload(schema.value.fields, values, base)
  fieldErrors.value = built.fieldErrors
  if (identity.keyError !== '' || identity.sourceError !== '' || built.payload === null) return
  saving.value = true
  try {
    let saved: DataRecord
    if (isEdit.value && props.record !== null) {
      saved = await dataApi.updateRecord(props.record.id, {
        key: form.key.trim(),
        sourceId: form.sourceId,
        payload: built.payload,
      })
    } else {
      saved = await dataApi.createRecord({
        datasetId: form.datasetId,
        key: form.key.trim(),
        sourceId: form.sourceId,
        payload: built.payload,
      })
    }
    emit('saved', saved)
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) submitError.value = apiError
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <SlideOver
    :open="open"
    size="lg"
    eyebrow="基础资料 · 资料记录"
    :title="title"
    :description="description"
    @close="close"
  >
    <form class="record-form" novalidate @submit.prevent="handleSubmit">
      <div class="form-row">
        <div class="field">
          <div class="field__label-row">
            <label class="field__label" for="record-dataset">
              数据集
              <span class="field__required" aria-hidden="true">*</span>
            </label>
            <code v-if="schema?.schemaVersion" class="field-type">schema {{ schema.schemaVersion }}</code>
          </div>
          <select
            id="record-dataset"
            v-model="form.datasetId"
            class="input"
            :disabled="isEdit || saving"
            data-testid="record-dataset"
            @change="onDatasetChange"
          >
            <option v-for="dataset in datasets" :key="dataset.key" :value="dataset.key">
              {{ dataset.name || dataset.key }}（{{ dataset.key }}）
            </option>
          </select>
          <p class="field__hint">记录归属的数据集创建后不可更改。</p>
        </div>

        <div class="field">
          <div class="field__label-row">
            <label class="field__label" for="record-key">
              记录键 key
              <span class="field__required" aria-hidden="true">*</span>
            </label>
          </div>
          <input
            id="record-key"
            v-model="form.key"
            class="input"
            :class="{ 'input--invalid': attempted && keyError !== '' }"
            type="text"
            autocomplete="off"
            placeholder="例如：hanzi:天 或 sample record key"
            :disabled="saving"
            :aria-invalid="attempted && keyError !== ''"
            data-testid="record-key"
          />
          <p v-if="attempted && keyError !== ''" class="field__error" role="alert" data-testid="record-key-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ keyError }}
          </p>
          <p v-else class="field__hint">同一数据集内唯一；汉字数据集要求记录键等于单字 char。</p>
        </div>
      </div>

      <div class="field">
        <div class="field__label-row">
          <label class="field__label" for="record-source">
            数据来源
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <span v-if="selectedSource !== null" class="field-type">{{ sourceAuth.label }}</span>
        </div>
        <select
          id="record-source"
          v-model="form.sourceId"
          class="input"
          :class="{ 'input--invalid': attempted && sourceError !== '' }"
          :disabled="saving"
          :aria-invalid="attempted && sourceError !== ''"
          data-testid="record-source"
        >
          <option value="">请选择数据来源</option>
          <option v-for="source in sources" :key="source.id" :value="source.id">
            {{ source.name }}（{{ source.code }} · {{ authorizationMeta(source.authorizationStatus).label }}）
          </option>
        </select>
        <p v-if="attempted && sourceError !== ''" class="field__error" role="alert" data-testid="record-source-error">
          <CircleAlert :size="13" aria-hidden="true" />
          {{ sourceError }}
        </p>
        <p v-else-if="sources.length === 0" class="field__hint">
          尚未登记数据来源。请先到「数据来源」页签新增来源，再保存记录。
        </p>
        <p v-else class="field__hint">
          来源 ID 会随记录保存，并作为审核时的授权依据。
        </p>
        <div
          v-if="selectedSource !== null"
          class="auth-hint"
          :class="`auth-hint--${sourceAuth.tone}`"
          data-testid="record-source-auth-hint"
        >
          <ShieldAlert :size="14" aria-hidden="true" />
          <span>{{ sourceAuth.description }}{{ selectedSource.authorizationStatus === 'authorized' ? '' : ` ${sourceAuth.approvalHint}` }}</span>
        </div>
      </div>

      <div v-if="schema !== null" class="schema-fields">
        <div class="schema-fields__head">
          <h3 class="schema-fields__title">记录字段</h3>
          <span class="schema-fields__hint">按数据集 schema 动态渲染；JSON 字段会校验合法性并保留对象结构。</span>
        </div>

        <p v-if="schema.fields.length === 0" class="field__hint">
          该数据集尚未定义字段，保存时仅提交 key 与 sourceId。
        </p>

        <div v-for="field in schema.fields" :key="field.key" class="field">
          <div class="field__label-row">
            <label class="field__label" :for="`record-field-${field.key}`">
              {{ field.label || field.key }}
              <span v-if="field.required" class="field__required" aria-hidden="true">*</span>
              <code class="field-key">{{ field.key }}</code>
            </label>
            <span class="field-type">{{ fieldTypeLabel(field.type) }}</span>
          </div>

          <select
            v-if="field.type === 'select'"
            :id="`record-field-${field.key}`"
            v-model="values[field.key]"
            class="input"
            :class="{ 'input--invalid': attempted && fieldErrors[field.key] !== undefined }"
            :disabled="saving"
            :data-testid="`record-field-${field.key}`"
          >
            <option value="">请选择{{ field.required ? '' : '（可选）' }}</option>
            <option v-for="option in field.options ?? []" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>

          <textarea
            v-else-if="field.type === 'json' || field.type === 'textarea'"
            :id="`record-field-${field.key}`"
            v-model="values[field.key]"
            class="textarea"
            :class="[
              { 'input--invalid': attempted && fieldErrors[field.key] !== undefined },
              { 'textarea--json': field.type === 'json' },
            ]"
            :rows="field.type === 'json' ? 6 : 3"
            :disabled="saving"
            :placeholder="field.type === 'json' ? '{ } 或 [ ]，必须是合法 JSON' : ''"
            :aria-invalid="attempted && fieldErrors[field.key] !== undefined"
            :data-testid="`record-field-${field.key}`"
          ></textarea>

          <input
            v-else
            :id="`record-field-${field.key}`"
            v-model="values[field.key]"
            class="input"
            :class="{ 'input--invalid': attempted && fieldErrors[field.key] !== undefined }"
            :type="field.type === 'number' ? 'number' : 'text'"
            :step="field.type === 'number' ? 'any' : undefined"
            :disabled="saving"
            :aria-invalid="attempted && fieldErrors[field.key] !== undefined"
            :data-testid="`record-field-${field.key}`"
          />
          <p v-if="field.help" class="field__hint">{{ field.help }}</p>
          <p
            v-if="attempted && fieldErrors[field.key] !== undefined"
            class="field__error"
            role="alert"
            :data-testid="`record-field-error-${field.key}`"
          >
            <CircleAlert :size="13" aria-hidden="true" />
            {{ fieldErrors[field.key] }}
          </p>
        </div>
      </div>

      <div v-if="submitError !== null" class="alert alert--danger" role="alert" data-testid="record-form-error">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">{{ isEdit ? '保存修改失败' : '创建记录失败' }}</p>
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
      <button
        type="button"
        class="btn btn--primary"
        :disabled="!canSubmit"
        data-testid="record-save"
        @click="handleSubmit"
      >
        <LoaderCircle v-if="saving" :size="16" class="spin" aria-hidden="true" />
        <Save v-else :size="16" aria-hidden="true" />
        {{ saving ? '正在保存…' : isEdit ? '保存修改' : '创建记录' }}
      </button>
    </template>
  </SlideOver>
</template>

<style scoped>
.record-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.field-key {
  margin-left: 5px;
  color: #7f92a2;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 500;
}

.field-type {
  flex: 0 0 auto;
  padding: 1px 5px;
  color: #4f6679;
  font-family: var(--font-mono);
  font-size: 10px;
  background: #f1f4f7;
  border: 1px solid #e2e8ed;
  border-radius: 3px;
}

.textarea--json {
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.65;
  tab-size: 2;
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

.schema-fields {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 14px;
  border-top: 1px dashed #dbe3e9;
}

.schema-fields__head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 4px 12px;
}

.schema-fields__title {
  color: #21384c;
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.schema-fields__hint {
  color: #8293a2;
  font-size: 11px;
  line-height: 1.6;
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
