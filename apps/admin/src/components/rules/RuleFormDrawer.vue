<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { AlgorithmVersion, RuleVersion } from '@mingli/contracts'
import { CircleAlert, LoaderCircle, Save } from 'lucide-vue-next'

import { rulesApi } from '../../api/rules'
import { toApiError, type ApiError } from '../../api/client'
import SlideOver from '../SlideOver.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import {
  PARAMS_MAX_BYTES,
  algorithmModules,
  algorithmsForModule,
  buildRuleInput,
  defaultAlgorithmVersion,
  emptyRuleForm,
  moduleLabel,
  ruleFormValues,
  type RuleFormErrors,
  type RuleFormValues,
} from '../../lib/rulesCenter'

const props = defineProps<{
  open: boolean
  mode: 'create' | 'edit'
  rule: RuleVersion | null
  algorithms: AlgorithmVersion[]
}>()

const emit = defineEmits<{
  close: []
  saved: [rule: RuleVersion]
}>()

const values = reactive<RuleFormValues>(emptyRuleForm([]))
const errors = ref<RuleFormErrors>({})
const attempted = ref(false)
const saving = ref(false)
const submitError = ref<ApiError | null>(null)

const isEdit = computed(() => props.mode === 'edit' && props.rule !== null)
const modules = computed(() => algorithmModules(props.algorithms))
const moduleAlgorithms = computed(() => algorithmsForModule(props.algorithms, values.module))
const errorLines = computed(() =>
  submitError.value === null ? [] : describeErrorDetails(submitError.value.details),
)
const title = computed(() =>
  isEdit.value && props.rule !== null ? `编辑规则草稿 · ${props.rule.ruleKey} v${props.rule.version}` : '新建规则草稿',
)
const description = computed(() =>
  isEdit.value
    ? '仅 draft / rejected 状态可编辑；rejected 保存后自动回到 draft。参数仅作为 JSON 数据保存，不会执行任何脚本。'
    : '规则参数以 JSON 对象保存，不执行脚本。保存为 draft 后，需提交审核、运行验证并由另一管理员审批才会发布。',
)

function initialise(): void {
  errors.value = {}
  submitError.value = null
  attempted.value = false
  if (props.mode === 'edit' && props.rule !== null) {
    Object.assign(values, ruleFormValues(props.rule))
  } else {
    Object.assign(values, emptyRuleForm(props.algorithms))
  }
}

watch(
  () => [props.open, props.mode, props.rule?.id ?? '', props.algorithms.length] as const,
  ([open]) => {
    if (open) initialise()
  },
  { immediate: true },
)

function onModuleChange(): void {
  // Keep the algorithm version consistent with the selected module's code list.
  const versions = algorithmsForModule(props.algorithms, values.module)
  if (!versions.some((algorithm) => algorithm.version === values.algorithmVersion)) {
    values.algorithmVersion = defaultAlgorithmVersion(props.algorithms, values.module)
  }
  errors.value = { ...errors.value, module: undefined, algorithmVersion: undefined }
  if (attempted.value) {
    // Clear stale validation hints once the operator fixes the module.
    const { module: _module, algorithmVersion: _algorithmVersion, ...rest } = errors.value
    errors.value = rest
  }
}

function close(): void {
  if (saving.value) return
  emit('close')
}

async function handleSubmit(): Promise<void> {
  if (saving.value) return
  attempted.value = true
  submitError.value = null
  const built = buildRuleInput(values, props.algorithms)
  errors.value = built.errors
  if (built.input === null) return
  saving.value = true
  try {
    let saved: RuleVersion
    if (isEdit.value && props.rule !== null) {
      saved = await rulesApi.updateRule(props.rule.id, built.input)
    } else {
      saved = await rulesApi.createRule(built.input)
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
    eyebrow="规则与验证 · 规则版本"
    :title="title"
    :description="description"
    @close="close"
  >
    <form class="rule-form" novalidate @submit.prevent="handleSubmit">
      <div class="form-row">
        <div class="field">
          <label class="field__label" for="rule-ruleKey">
            ruleKey
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="rule-ruleKey"
            v-model="values.ruleKey"
            class="input"
            :class="{ 'input--invalid': attempted && errors.ruleKey !== undefined }"
            type="text"
            autocomplete="off"
            placeholder="例如 sample.formula"
            :disabled="saving"
            data-testid="rule-ruleKey"
          />
          <p v-if="attempted && errors.ruleKey !== undefined" class="field__error" role="alert" data-testid="rule-ruleKey-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.ruleKey }}
          </p>
          <p v-else class="field__hint">小写字母开头，仅允许小写字母、数字、点、下划线、连字符；同一 ruleKey 下版本唯一。</p>
        </div>

        <div class="field">
          <label class="field__label" for="rule-name">
            规则名称
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="rule-name"
            v-model="values.name"
            class="input"
            :class="{ 'input--invalid': attempted && errors.name !== undefined }"
            type="text"
            placeholder="例如：工程验证样例公式"
            :disabled="saving"
            data-testid="rule-name"
          />
          <p v-if="attempted && errors.name !== undefined" class="field__error" role="alert" data-testid="rule-name-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.name }}
          </p>
        </div>
      </div>

      <div class="form-row">
        <div class="field">
          <label class="field__label" for="rule-module">
            所属模块
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <select
            id="rule-module"
            v-model="values.module"
            class="input"
            :class="{ 'input--invalid': attempted && errors.module !== undefined }"
            :disabled="saving"
            data-testid="rule-module"
            @change="onModuleChange"
          >
            <option v-for="module in modules" :key="module" :value="module">
              {{ moduleLabel(module) }}（{{ module }}）
            </option>
          </select>
          <p v-if="attempted && errors.module !== undefined" class="field__error" role="alert" data-testid="rule-module-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.module }}
          </p>
          <p v-else class="field__hint">模块必须来自代码算法清单（由后端只读提供）。</p>
        </div>

        <div class="field">
          <label class="field__label" for="rule-version">
            规则版本
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="rule-version"
            v-model="values.version"
            class="input"
            :class="{ 'input--invalid': attempted && errors.version !== undefined }"
            type="text"
            autocomplete="off"
            placeholder="语义化版本，例如 1.0.0"
            :disabled="saving"
            data-testid="rule-version"
          />
          <p v-if="attempted && errors.version !== undefined" class="field__error" role="alert" data-testid="rule-version-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.version }}
          </p>
          <p v-else class="field__hint">格式 x.y.z；同一 ruleKey 下不可重复。</p>
        </div>
      </div>

      <div class="form-row">
        <div class="field">
          <label class="field__label" for="rule-algorithmVersion">
            算法版本
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <select
            id="rule-algorithmVersion"
            v-model="values.algorithmVersion"
            class="input"
            :class="{ 'input--invalid': attempted && errors.algorithmVersion !== undefined }"
            :disabled="saving"
            data-testid="rule-algorithmVersion"
          >
            <option value="">请选择算法版本</option>
            <option v-for="algorithm in moduleAlgorithms" :key="`${algorithm.code}-${algorithm.version}`" :value="algorithm.version">
              {{ algorithm.version }} · {{ algorithm.name }}
            </option>
          </select>
          <p v-if="attempted && errors.algorithmVersion !== undefined" class="field__error" role="alert" data-testid="rule-algorithmVersion-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.algorithmVersion }}
          </p>
          <p v-else class="field__hint">必须与所选模块的代码算法版本一致；算法由代码所有，后台不可修改。</p>
        </div>

        <div class="field">
          <label class="field__label" for="rule-scope">
            适用范围 scope
            <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="rule-scope"
            v-model="values.scope"
            class="input"
            :class="{ 'input--invalid': attempted && errors.scope !== undefined }"
            type="text"
            placeholder="例如：sample / calendar / 全域"
            :disabled="saving"
            data-testid="rule-scope"
          />
          <p v-if="attempted && errors.scope !== undefined" class="field__error" role="alert" data-testid="rule-scope-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.scope }}
          </p>
        </div>
      </div>

      <div class="field">
        <label class="field__label" for="rule-description">规则说明</label>
        <textarea
          id="rule-description"
          v-model="values.description"
          class="textarea"
          rows="2"
          placeholder="这条规则约束什么、参数含义与边界，可选"
          :disabled="saving"
          data-testid="rule-description"
        ></textarea>
      </div>

      <div class="field">
        <div class="field__label-row">
          <label class="field__label" for="rule-params">
            params（JSON 对象）
          </label>
          <span class="field-type">仅数据 · ≤ {{ PARAMS_MAX_BYTES / 1024 }}KB</span>
        </div>
        <textarea
          id="rule-params"
          v-model="values.paramsText"
          class="textarea textarea--json"
          :class="{ 'input--invalid': attempted && errors.params !== undefined }"
          rows="7"
          spellcheck="false"
          placeholder="{ }"
          :disabled="saving"
          :aria-invalid="attempted && errors.params !== undefined"
          data-testid="rule-params"
        ></textarea>
        <p v-if="attempted && errors.params !== undefined" class="field__error" role="alert" data-testid="rule-params-error">
          <CircleAlert :size="13" aria-hidden="true" />
          {{ errors.params }}
        </p>
        <p v-else class="field__hint">
          必须是 JSON 对象（不能是数组、null 或基本类型），规范化后不超过 16KB。参数只会作为数据保存，不会被执行。
        </p>
      </div>

      <div class="form-row">
        <div class="field">
          <label class="field__label" for="rule-dataRefs">引用数据集 dataRefs</label>
          <input
            id="rule-dataRefs"
            v-model="values.dataRefsText"
            class="input"
            :class="{ 'input--invalid': attempted && errors.dataRefs !== undefined }"
            type="text"
            placeholder="hanzi, classics 或 [&quot;hanzi&quot;]"
            :disabled="saving"
            data-testid="rule-dataRefs"
          />
          <p v-if="attempted && errors.dataRefs !== undefined" class="field__error" role="alert" data-testid="rule-dataRefs-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.dataRefs }}
          </p>
          <p v-else class="field__hint">逗号分隔或 JSON 字符串数组，可留空。</p>
        </div>

        <div class="field">
          <label class="field__label" for="rule-affectedFields">影响字段 affectedFields</label>
          <input
            id="rule-affectedFields"
            v-model="values.affectedFieldsText"
            class="input"
            :class="{ 'input--invalid': attempted && errors.affectedFields !== undefined }"
            type="text"
            placeholder="例如：calendar.ganZhi.year 或样本输出"
            :disabled="saving"
            data-testid="rule-affectedFields"
          />
          <p v-if="attempted && errors.affectedFields !== undefined" class="field__error" role="alert" data-testid="rule-affectedFields-error">
            <CircleAlert :size="13" aria-hidden="true" />
            {{ errors.affectedFields }}
          </p>
          <p v-else class="field__hint">逗号分隔或 JSON 字符串数组，用于影响分析展示。</p>
        </div>
      </div>

      <div class="field">
        <label class="field__label" for="rule-changeNote">变更说明 changeNote</label>
        <textarea
          id="rule-changeNote"
          v-model="values.changeNote"
          class="textarea"
          rows="2"
          placeholder="本次新增/修改的原因，建议填写以便审计追溯"
          :disabled="saving"
          data-testid="rule-changeNote"
        ></textarea>
      </div>

      <div v-if="submitError !== null" class="alert alert--danger" role="alert" data-testid="rule-form-error">
        <CircleAlert :size="17" aria-hidden="true" />
        <div class="alert__body">
          <p class="alert__title">{{ isEdit ? '保存规则草稿失败' : '创建规则草稿失败' }}</p>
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
      <button type="button" class="btn btn--primary" :disabled="saving" data-testid="rule-save" @click="handleSubmit">
        <LoaderCircle v-if="saving" :size="16" class="spin" aria-hidden="true" />
        <Save v-else :size="16" aria-hidden="true" />
        {{ saving ? '正在保存…' : isEdit ? '保存草稿' : '创建草稿' }}
      </button>
    </template>
  </SlideOver>
</template>

<style scoped>
.rule-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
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
