<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import {
  ArrowRight,
  Calculator,
  Check,
  CircleAlert,
  CircleCheck,
  Copy,
  FlaskConical,
  History,
  Info,
  LoaderCircle,
  RefreshCw,
  TriangleAlert,
  WifiOff,
} from 'lucide-vue-next'
import type { SampleCalculation } from '@mingli/contracts'

import { createSampleCalculation } from '@/api/sampleCalculations'
import { useSampleHistory } from '@/composables/useSampleHistory'
import { getErrorMessage, getRequestId, isUnauthorizedError } from '@/lib/errors'
import { formatDateTime, formatInteger, shortDigest } from '@/lib/format'
import {
  SAMPLE_NOTE_MAX_LENGTH,
  countCharacters,
  validateSampleForm,
  type SampleFormErrors,
} from '@/lib/validation'
import { authState } from '@/stores/auth'

const value = ref('')
const note = ref('')
const errors = reactive<SampleFormErrors>({ value: '', note: '' })
const submitting = ref(false)
const formError = ref<{ message: string; requestId: string } | null>(null)
const lastResult = ref<SampleCalculation | null>(null)
const copied = ref(false)
const copyError = ref('')

const formCard = ref<HTMLElement | null>(null)
const resultCard = ref<HTMLElement | null>(null)
const resultHeading = ref<HTMLHeadingElement | null>(null)
const valueField = ref<HTMLInputElement | null>(null)
const noteField = ref<HTMLTextAreaElement | null>(null)
let copyTimer: number | null = null

const {
  items,
  total,
  loading,
  loadingMore,
  error: historyError,
  moreError,
  loadFirst,
  loadMore,
  prepend,
} = useSampleHistory()

const noteLength = computed(() => countCharacters(note.value.trim()))
const noteOverLimit = computed(() => noteLength.value > SAMPLE_NOTE_MAX_LENGTH)
const historyBusy = computed(() => loading.value || loadingMore.value)

function prefersReducedMotion(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function isNarrowViewport(): boolean {
  return typeof window.matchMedia === 'function' && window.matchMedia('(max-width: 900px)').matches
}

function revealElement(element: HTMLElement | null): void {
  if (element !== null && typeof element.scrollIntoView === 'function') {
    element.scrollIntoView({ behavior: prefersReducedMotion() ? 'auto' : 'smooth', block: 'start' })
  }
}

function onValueInput(): void {
  if (errors.value !== '') {
    errors.value = ''
  }
  if (formError.value !== null) {
    formError.value = null
  }
}

function onNoteInput(): void {
  if (errors.note !== '') {
    errors.note = ''
  }
  if (formError.value !== null) {
    formError.value = null
  }
}

async function fillExample(): Promise<void> {
  if (submitting.value) {
    return
  }
  value.value = '42'
  note.value = 'R0 工程验证样例'
  errors.value = ''
  errors.note = ''
  formError.value = null
  await nextTick()
  valueField.value?.focus()
}

async function startFirstSample(): Promise<void> {
  await nextTick()
  valueField.value?.focus({ preventScroll: true })
  revealElement(formCard.value)
}

async function handleSubmit(): Promise<void> {
  if (submitting.value) {
    return
  }
  formError.value = null

  const validation = validateSampleForm(value.value, note.value)
  errors.value = validation.errors.value
  errors.note = validation.errors.note

  if (!validation.ok || validation.values === null) {
    await nextTick()
    if (errors.value !== '') {
      valueField.value?.focus()
    } else {
      noteField.value?.focus()
    }
    return
  }

  const csrfToken = authState.csrfToken
  if (csrfToken === '') {
    formError.value = { message: '安全校验信息缺失，请刷新页面后重试。', requestId: '' }
    return
  }

  submitting.value = true
  try {
    const created = await createSampleCalculation(validation.values, csrfToken)
    lastResult.value = created
    copied.value = false
    copyError.value = ''
    prepend(created)
    await nextTick()
    resultHeading.value?.focus({ preventScroll: true })
    if (isNarrowViewport()) {
      revealElement(resultCard.value)
    }
    // Reconcile the optimistic prepend with the server's ordering and total.
    void loadFirst()
  } catch (error) {
    if (isUnauthorizedError(error)) {
      // The shared 401 handler ends the session and App.vue returns to login.
      return
    }
    formError.value = {
      message: getErrorMessage(error, '提交失败，请稍后重试。'),
      requestId: getRequestId(error),
    }
  } finally {
    submitting.value = false
  }
}

function handleRefresh(): void {
  void loadFirst()
}

function handleLoadMore(): void {
  void loadMore()
}

async function copyDigest(): Promise<void> {
  const digest = lastResult.value?.output.inputDigest
  if (!digest) {
    return
  }
  copyError.value = ''
  try {
    const clipboard = navigator.clipboard
    if (!clipboard || typeof clipboard.writeText !== 'function') {
      throw new Error('clipboard unavailable')
    }
    await clipboard.writeText(digest)
    copied.value = true
    if (copyTimer !== null) {
      window.clearTimeout(copyTimer)
    }
    copyTimer = window.setTimeout(() => {
      copied.value = false
      copyTimer = null
    }, 1800)
  } catch {
    copied.value = false
    copyError.value = '复制失败，请手动选择摘要复制。'
  }
}

onMounted(() => {
  void loadFirst()
})

onBeforeUnmount(() => {
  if (copyTimer !== null) {
    window.clearTimeout(copyTimer)
  }
})
</script>

<template>
  <div class="verify">
    <header class="view-head">
      <p class="eyebrow">工程验证</p>
      <h1 class="view-title">技术验证样例</h1>
      <p class="view-lede">
        用一个明确标注的技术样例，验证登录后的请求链路、CSRF 防护、结果记录与历史读取。它不代表任何命理或占星能力。
      </p>
    </header>

    <div class="tech-notice" role="note" aria-label="技术验证样例说明">
      <span class="tech-notice__icon" aria-hidden="true">
        <TriangleAlert :size="19" :stroke-width="1.9" />
      </span>
      <div class="tech-notice__body">
        <strong class="tech-notice__title">
          技术验证样例 <code class="tech-notice__formula">result = value * 3 + 7</code>，不属于命理 / 占星业务
        </strong>
        <p class="tech-notice__text">
          此页面只用于验证工程链路：提交整数、读取计算结果与版本信息、确认记录已保存。不会生成任何八字、紫微、占星、姓名或运势结论。
        </p>
      </div>
    </div>

    <div class="verify-grid">
      <section ref="formCard" class="card form-card" aria-labelledby="verify-form-title">
        <header class="card-head">
          <div>
            <p class="eyebrow">输入</p>
            <h2 id="verify-form-title" class="card-title">填写验证参数</h2>
          </div>
          <span class="formula-chip">result = value * 3 + 7</span>
        </header>

        <form class="verify-form" novalidate :aria-busy="submitting ? 'true' : undefined" @submit.prevent="handleSubmit">
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="sample-value">输入值 value <span class="field__required" aria-hidden="true">*</span></label>
              <span class="field__latin" aria-hidden="true">VALUE</span>
            </div>
            <input
              id="sample-value"
              ref="valueField"
              v-model="value"
              class="input value-input"
              type="text"
              name="value"
              inputmode="text"
              autocomplete="off"
              autocapitalize="none"
              spellcheck="false"
              placeholder="例如 42"
              :disabled="submitting"
              :aria-invalid="errors.value !== '' ? 'true' : undefined"
              :aria-describedby="errors.value !== '' ? 'sample-value-help sample-value-error' : 'sample-value-help'"
              aria-required="true"
              @input="onValueInput"
            />
            <p id="sample-value-help" class="field__help">整数，可为负数；范围 −1,000,000 至 1,000,000。支持全角数字输入。</p>
            <p v-if="errors.value !== ''" id="sample-value-error" class="field__error" role="alert">
              <CircleAlert :size="13" :stroke-width="2" aria-hidden="true" />{{ errors.value }}
            </p>
          </div>

          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="sample-note">备注 note <span class="field__optional">可选</span></label>
              <span class="field__latin" aria-hidden="true">NOTE</span>
            </div>
            <textarea
              id="sample-note"
              ref="noteField"
              v-model="note"
              class="textarea"
              name="note"
              rows="3"
              autocomplete="off"
              spellcheck="false"
              placeholder="例如：验证登录后写入链路（可选）"
              :disabled="submitting"
              :aria-invalid="errors.note !== '' ? 'true' : undefined"
              :aria-describedby="errors.note !== '' ? 'sample-note-help sample-note-error' : 'sample-note-help'"
              @input="onNoteInput"
            ></textarea>
            <div class="field-meta">
              <p id="sample-note-help" class="field__help">最多 200 个字符，提交前会去除首尾空白；内容会随记录一并保存。</p>
              <span class="char-count" :class="{ 'is-over': noteOverLimit }" aria-hidden="true">{{ noteLength }} / {{ SAMPLE_NOTE_MAX_LENGTH }}</span>
            </div>
            <p v-if="errors.note !== ''" id="sample-note-error" class="field__error" role="alert">
              <CircleAlert :size="13" :stroke-width="2" aria-hidden="true" />{{ errors.note }}
            </p>
          </div>

          <div v-if="formError !== null" class="alert alert--error form-alert" role="alert">
            <CircleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
            <div class="alert__body">
              <p>{{ formError.message }}</p>
              <p v-if="formError.requestId !== ''" class="alert__meta">
                请求编号 <code>{{ formError.requestId }}</code>
              </p>
            </div>
          </div>

          <div class="form-actions">
            <button type="submit" class="btn btn--primary btn--lg verify-submit" :disabled="submitting">
              <LoaderCircle v-if="submitting" :size="17" class="spin" aria-hidden="true" />
              <span>{{ submitting ? '正在提交…' : '提交验证' }}</span>
              <ArrowRight v-if="!submitting" :size="16" :stroke-width="1.9" aria-hidden="true" />
            </button>
            <button type="button" class="btn btn--ghost verify-example" :disabled="submitting" @click="fillExample">
              填入示例
            </button>
          </div>

          <p class="form-footnote">
            <Info :size="13" :stroke-width="1.8" aria-hidden="true" />
            <span>记录会保存到当前账号名下；下方历史只展示本人数据，按时间倒序排列。</span>
          </p>
        </form>
      </section>

      <section ref="resultCard" class="card result-card" aria-labelledby="result-title">
        <header class="card-head">
          <div>
            <p class="eyebrow">输出</p>
            <h2 id="result-title" ref="resultHeading" class="card-title" tabindex="-1">本次验证结果</h2>
          </div>
          <span class="result-status" :class="lastResult ? 'is-saved' : 'is-idle'">
            <span class="dot" aria-hidden="true"></span>{{ lastResult ? '已保存' : '等待提交' }}
          </span>
        </header>

        <template v-if="lastResult !== null">
          <div class="result-hero">
            <p class="result-label">result</p>
            <p class="result-value">{{ formatInteger(lastResult.output.result) }}</p>
            <p class="result-formula">
              <code>{{ lastResult.output.formula }}</code>
              <span>value = {{ formatInteger(lastResult.input.value) }}</span>
            </p>
          </div>

          <p class="result-snapshot">
            <span class="result-snapshot__label">输入快照</span>
            <span class="result-snapshot__item">value = <code>{{ formatInteger(lastResult.input.value) }}</code></span>
            <span class="result-snapshot__sep" aria-hidden="true">·</span>
            <span class="result-snapshot__item">
              note = <span :class="{ 'is-empty': lastResult.input.note === '' }">{{ lastResult.input.note !== '' ? lastResult.input.note : '（未填写）' }}</span>
            </span>
          </p>

          <div class="digest-box">
            <div class="digest-box__head">
              <span class="digest-box__label">输入摘要 <span class="digest-box__latin">INPUT DIGEST</span></span>
              <button
                type="button"
                class="copy-btn"
                :aria-label="copied ? '输入摘要已复制' : '复制输入摘要'"
                @click="copyDigest"
              >
                <Check v-if="copied" :size="12" :stroke-width="2" aria-hidden="true" />
                <Copy v-else :size="12" :stroke-width="1.8" aria-hidden="true" />
                {{ copied ? '已复制' : '复制' }}
              </button>
            </div>
            <code class="digest-box__value">{{ lastResult.output.inputDigest }}</code>
            <p v-if="copyError !== ''" class="copy-error" role="alert">{{ copyError }}</p>
          </div>

          <dl class="result-meta">
            <div class="result-meta__item">
              <dt>算法版本</dt>
              <dd><code>{{ lastResult.output.algorithmVersion }}</code></dd>
            </div>
            <div class="result-meta__item">
              <dt>规则版本</dt>
              <dd><code>{{ lastResult.output.ruleVersion }}</code></dd>
            </div>
            <div class="result-meta__item">
              <dt>记录时间</dt>
              <dd>{{ formatDateTime(lastResult.createdAt) }}</dd>
            </div>
            <div class="result-meta__item result-meta__item--wide">
              <dt>记录编号</dt>
              <dd class="result-id">{{ lastResult.id }}</dd>
            </div>
          </dl>

          <p class="result-saved">
            <CircleCheck :size="15" :stroke-width="1.9" aria-hidden="true" />
            已保存至历史记录，可在下方回看。
          </p>
        </template>

        <div v-else class="result-empty">
          <span class="result-empty__icon" aria-hidden="true"><Calculator :size="24" :stroke-width="1.6" /></span>
          <h3 class="result-empty__title">尚未提交验证</h3>
          <p class="result-empty__text">填写左侧的 value 与备注并提交，结果、算法版本、规则版本和输入摘要会显示在这里。</p>
          <p class="result-empty__hint"><code>result = value * 3 + 7</code></p>
        </div>
      </section>
    </div>

    <section class="card history-card" aria-labelledby="history-title" :aria-busy="loading ? 'true' : undefined">
      <header class="card-head history-head">
        <div>
          <p class="eyebrow">记录</p>
          <h2 id="history-title" class="card-title">
            历史记录<span class="history-count">{{ formatInteger(total) }} 条</span>
          </h2>
          <p class="history-sub">按时间倒序，仅展示当前账号的验证记录。</p>
        </div>
        <button
          type="button"
          class="btn btn--secondary btn--sm history-refresh"
          :disabled="historyBusy"
          :aria-label="loading ? '正在刷新历史记录' : '刷新历史记录'"
          @click="handleRefresh"
        >
          <RefreshCw :size="14" :class="{ spin: loading }" aria-hidden="true" />
          {{ loading ? '刷新中…' : '刷新' }}
        </button>
      </header>

      <div v-if="historyError !== '' && items.length > 0" class="alert alert--error history-alert" role="alert">
        <CircleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
        <div class="alert__body">
          <p>刷新失败：{{ historyError }}</p>
          <p class="alert__meta">以下为最近一次成功加载的记录，可能不是最新。</p>
        </div>
        <button type="button" class="btn btn--ghost btn--sm" :disabled="loading" @click="handleRefresh">重试</button>
      </div>

      <div v-if="loading && items.length === 0" class="history-skeleton" role="status" aria-live="polite">
        <span class="visually-hidden">正在加载历史记录…</span>
        <div v-for="row in 3" :key="row" class="skeleton-row" aria-hidden="true">
          <span class="skeleton skeleton--time"></span>
          <span class="skeleton skeleton--note"></span>
          <span class="skeleton skeleton--result"></span>
        </div>
      </div>

      <div v-else-if="items.length === 0 && historyError !== ''" class="history-state history-state--error" role="alert">
        <span class="history-state__icon" aria-hidden="true"><WifiOff :size="23" :stroke-width="1.7" /></span>
        <h3 class="history-state__title">历史记录加载失败</h3>
        <p class="history-state__text">{{ historyError }}</p>
        <button type="button" class="btn btn--secondary btn--sm" :disabled="loading" @click="handleRefresh">
          <RefreshCw :size="14" :stroke-width="1.8" aria-hidden="true" />重新加载
        </button>
      </div>

      <div v-else-if="items.length === 0" class="history-state history-state--empty">
        <span class="history-state__icon" aria-hidden="true"><History :size="23" :stroke-width="1.7" /></span>
        <h3 class="history-state__title">还没有验证记录</h3>
        <p class="history-state__text">提交第一条技术验证样例后，记录会按时间顺序出现在这里。</p>
        <button type="button" class="btn btn--secondary btn--sm" @click="startFirstSample">
          <FlaskConical :size="14" :stroke-width="1.8" aria-hidden="true" />填写第一条验证
        </button>
      </div>

      <template v-else>
        <div class="history-table-wrap">
          <table class="history-table">
            <caption class="visually-hidden">当前账号的历史技术验证记录，按时间倒序</caption>
            <colgroup>
              <col class="col-time" />
              <col class="col-value" />
              <col class="col-note" />
              <col class="col-result" />
              <col class="col-version" />
              <col class="col-digest" />
            </colgroup>
            <thead>
              <tr>
                <th scope="col">时间</th>
                <th scope="col" class="is-num">value</th>
                <th scope="col">备注</th>
                <th scope="col" class="is-num">result</th>
                <th scope="col">版本</th>
                <th scope="col">输入摘要</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id" :class="{ 'is-current': lastResult?.id === item.id }">
                <td class="cell-time" data-label="记录时间">
                  <span class="cell-time__value">{{ formatDateTime(item.createdAt) }}</span>
                  <span v-if="lastResult?.id === item.id" class="row-flag">本次</span>
                </td>
                <td class="cell-value" data-label="value">
                  <code>{{ formatInteger(item.input.value) }}</code>
                </td>
                <td class="cell-note" data-label="备注">
                  <span class="cell-note__text" :title="item.input.note">{{ item.input.note !== '' ? item.input.note : '—' }}</span>
                </td>
                <td class="cell-result" data-label="result">
                  <code>{{ formatInteger(item.output.result) }}</code>
                </td>
                <td class="cell-version" data-label="版本">
                  <span>算法 <code>{{ item.output.algorithmVersion }}</code></span>
                  <span>规则 <code>{{ item.output.ruleVersion }}</code></span>
                </td>
                <td class="cell-digest" data-label="输入摘要">
                  <code class="digest-short" :title="item.output.inputDigest">{{ shortDigest(item.output.inputDigest, 16) }}</code>
                  <code class="digest-full">{{ item.output.inputDigest }}</code>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="moreError !== ''" class="alert alert--error history-more-error" role="alert">
          <CircleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
          <div class="alert__body"><p>{{ moreError }}</p></div>
          <button type="button" class="btn btn--ghost btn--sm" :disabled="loadingMore" @click="handleLoadMore">重试</button>
        </div>

        <footer class="history-foot">
          <p class="history-foot__count">已显示 <strong>{{ items.length }}</strong> / {{ formatInteger(total) }} 条</p>
          <button
            v-if="items.length < total"
            type="button"
            class="btn btn--ghost btn--sm history-more"
            :disabled="historyBusy"
            @click="handleLoadMore"
          >
            <LoaderCircle v-if="loadingMore" :size="14" class="spin" aria-hidden="true" />
            {{ loadingMore ? '加载中…' : '加载更多' }}
          </button>
        </footer>
      </template>
    </section>
  </div>
</template>

<style scoped>
.verify {
  animation: view-in 0.42s var(--ease-out) both;
}

.view-head {
  margin-bottom: 16px;
}

.view-title {
  margin-top: 8px;
  font-family: var(--font-serif);
  font-size: clamp(26px, 2.9vw, 34px);
  font-weight: 600;
  line-height: 1.35;
  letter-spacing: 0.03em;
  color: var(--ink-900);
}

.view-lede {
  max-width: 660px;
  margin-top: 8px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--text-muted);
}

/* ------------------------------------------------------- Technical notice */

.tech-notice {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid rgba(162, 55, 39, 0.24);
  border-left: 3px solid var(--cinnabar-600);
  border-radius: 12px;
  background: linear-gradient(90deg, #fbf1ec 0%, #fbf7ef 82%);
  box-shadow: var(--shadow-xs);
}

.tech-notice__icon {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  color: #fdf8ee;
  background: linear-gradient(180deg, #b3422d, #9c3425);
  box-shadow: 0 8px 16px -10px rgba(162, 55, 39, 0.65);
}

.tech-notice__body {
  min-width: 0;
}

.tech-notice__title {
  display: block;
  font-size: 13.5px;
  font-weight: 700;
  line-height: 1.75;
  letter-spacing: 0.005em;
  color: #71271c;
}

.tech-notice__formula {
  display: inline-block;
  padding: 0 6px;
  border: 1px solid rgba(162, 55, 39, 0.22);
  border-radius: 5px;
  background: rgba(255, 253, 248, 0.7);
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--cinnabar-700);
  white-space: nowrap;
}

.tech-notice__text {
  margin-top: 3px;
  font-size: 12px;
  line-height: 1.72;
  color: #7b564b;
}

/* ------------------------------------------------------------------ Grid */

.verify-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.02fr) minmax(0, 0.98fr);
  gap: 20px;
  align-items: start;
  margin-top: 18px;
}

.card {
  padding: 24px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: linear-gradient(180deg, rgba(255, 253, 248, 0.97), rgba(251, 247, 240, 0.94));
  box-shadow: var(--shadow-sm);
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 17px;
}

.card-head > div {
  min-width: 0;
}

.card-title {
  margin-top: 5px;
  font-family: var(--font-serif);
  font-size: 20px;
  font-weight: 600;
  line-height: 1.42;
  letter-spacing: 0.02em;
  color: var(--ink-900);
}

.card-title:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 4px;
  border-radius: 4px;
}

.formula-chip {
  flex: none;
  padding: 4px 8px;
  border: 1px solid rgba(169, 132, 79, 0.3);
  border-radius: 7px;
  background: rgba(236, 220, 189, 0.34);
  font-family: var(--font-mono);
  font-size: 9.5px;
  font-weight: 500;
  line-height: 1.6;
  letter-spacing: 0.01em;
  color: #6f4d1c;
  white-space: nowrap;
}

/* ------------------------------------------------------------------ Form */

.verify-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.value-input {
  min-height: 48px;
  font-family: var(--font-mono);
  font-size: 19px;
  font-weight: 500;
  letter-spacing: 0.01em;
}

.field-meta {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.char-count {
  flex: none;
  padding-top: 1px;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.6;
  color: var(--text-soft);
  white-space: nowrap;
}

.char-count.is-over {
  color: var(--cinnabar-700);
  font-weight: 600;
}

.form-alert {
  margin-top: -2px;
}

.form-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 3px;
}

.verify-submit {
  flex: 1;
  min-height: 46px;
  letter-spacing: 0.04em;
}

.verify-example {
  flex: none;
  min-height: 46px;
}

.form-footnote {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin-top: -3px;
  font-size: 11px;
  line-height: 1.7;
  color: var(--text-soft);
}

.form-footnote svg {
  flex: none;
  margin-top: 2px;
}

/* ---------------------------------------------------------------- Result */

.result-card {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  scroll-margin-top: 92px;
}

.form-card {
  scroll-margin-top: 92px;
}

.result-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
  padding: 3px 9px;
  border: 1px solid transparent;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.6;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.result-status.is-idle {
  color: var(--text-muted);
  border-color: var(--line);
  background: rgba(247, 242, 233, 0.7);
}

.result-status.is-saved {
  color: var(--success);
  background: var(--success-bg);
}

.result-empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 26px 14px 36px;
  text-align: center;
}

.result-empty__icon {
  display: inline-grid;
  place-items: center;
  width: 58px;
  height: 58px;
  margin-bottom: 7px;
  border: 1px dashed rgba(169, 132, 79, 0.5);
  border-radius: 50%;
  background: #f6f0e4;
  color: var(--brass-500);
}

.result-empty__title {
  font-family: var(--font-serif);
  font-size: 16px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.02em;
  color: var(--ink-800);
}

.result-empty__text {
  max-width: 270px;
  font-size: 12px;
  line-height: 1.75;
  color: var(--text-muted);
}

.result-empty__hint {
  margin-top: 5px;
}

.result-empty__hint code {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(21, 39, 58, 0.05);
  font-size: 10.5px;
  color: var(--text-muted);
}

.result-hero {
  padding: 2px 0 14px;
  border-bottom: 1px dashed var(--line);
}

.result-label {
  font-family: var(--font-mono);
  font-size: 9.5px;
  font-weight: 500;
  line-height: 1.5;
  letter-spacing: 0.16em;
  color: var(--cinnabar-600);
}

.result-value {
  margin-top: 2px;
  font-family: var(--font-mono);
  font-size: clamp(34px, 3.8vw, 44px);
  font-weight: 600;
  line-height: 1.22;
  letter-spacing: -0.01em;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.result-formula {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 10px;
  margin-top: 7px;
  font-size: 11px;
  line-height: 1.6;
  color: var(--text-muted);
}

.result-formula code {
  padding: 1px 6px;
  border-radius: 5px;
  background: rgba(21, 39, 58, 0.05);
  font-size: 10px;
  color: var(--ink-700);
}

.result-formula__snapshot {
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.result-snapshot {
  margin-top: 11px;
  font-size: 11.5px;
  line-height: 1.75;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.result-snapshot__label {
  display: inline-block;
  margin-right: 7px;
  padding: 0 5px;
  border-radius: 4px;
  background: rgba(21, 39, 58, 0.055);
  font-size: 9.5px;
  font-weight: 600;
  letter-spacing: 0.06em;
  color: var(--text-muted);
}

.result-snapshot code {
  font-size: 10.5px;
  color: var(--ink-800);
}

.result-snapshot__item .is-empty {
  color: var(--text-soft);
}

.result-snapshot__sep {
  margin: 0 5px;
  color: var(--text-soft);
}

.digest-box {
  margin-top: 11px;
  padding: 9px 11px 10px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: rgba(248, 244, 236, 0.75);
}

.digest-box__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 4px;
}

.digest-box__label {
  font-size: 10px;
  font-weight: 600;
  line-height: 1.6;
  letter-spacing: 0.06em;
  color: var(--text-muted);
}

.digest-box__latin {
  margin-left: 4px;
  font-family: var(--font-mono);
  font-size: 8px;
  font-weight: 400;
  letter-spacing: 0.12em;
  color: var(--text-soft);
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  padding: 2px 6px;
  border-radius: 6px;
  font-size: 10px;
  font-weight: 500;
  line-height: 1.7;
  color: var(--ink-600);
  transition:
    background-color 0.18s var(--ease),
    color 0.18s var(--ease);
}

.copy-btn:hover {
  color: var(--ink-900);
  background: rgba(21, 39, 58, 0.06);
}

.digest-box__value {
  display: block;
  font-size: 10.5px;
  line-height: 1.7;
  color: var(--ink-700);
  overflow-wrap: anywhere;
  word-break: break-all;
}

.copy-error {
  margin-top: 4px;
  font-size: 10.5px;
  line-height: 1.5;
  color: var(--cinnabar-700);
}

.result-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 11px 16px;
  margin-top: 13px;
}

.result-meta__item {
  min-width: 0;
}

.result-meta__item dt {
  font-size: 10px;
  font-weight: 500;
  line-height: 1.5;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.result-meta__item dd {
  margin-top: 2px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--ink-800);
  overflow-wrap: anywhere;
}

.result-meta__item dd code {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--ink-800);
}

.result-meta__item--wide {
  grid-column: 1 / -1;
}

.result-id {
  font-family: var(--font-mono);
  font-size: 10px !important;
  line-height: 1.7 !important;
  color: var(--text-muted) !important;
  overflow-wrap: anywhere;
}

.result-saved {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 13px;
  padding-top: 11px;
  border-top: 1px dashed var(--line);
  font-size: 11px;
  line-height: 1.6;
  color: var(--moss-600);
}

.result-saved svg {
  flex: none;
}

/* --------------------------------------------------------------- History */

.history-card {
  margin-top: 20px;
  scroll-margin-top: 90px;
}

.history-head {
  margin-bottom: 12px;
}

.history-count {
  display: inline-flex;
  align-items: center;
  margin-left: 8px;
  padding: 1px 8px;
  border-radius: 999px;
  background: #f2ede2;
  font-family: var(--font-sans);
  font-size: 10px;
  font-weight: 500;
  line-height: 1.8;
  letter-spacing: 0.02em;
  color: var(--text-muted);
  vertical-align: middle;
}

.history-sub {
  margin-top: 4px;
  font-size: 11.5px;
  line-height: 1.6;
  color: var(--text-soft);
}

.history-refresh {
  flex: none;
}

.history-alert,
.history-more-error {
  margin-bottom: 12px;
}

.history-more-error {
  margin-top: 12px;
  margin-bottom: 0;
}

.history-skeleton {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 2px 0 6px;
}

.skeleton-row {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr) 86px;
  gap: 20px;
  align-items: center;
  padding: 13px 0;
  border-bottom: 1px dashed var(--line);
}

.skeleton-row:last-child {
  border-bottom: 0;
}

.skeleton--time {
  width: 72%;
  height: 11px;
}

.skeleton--note {
  width: 100%;
  height: 11px;
}

.skeleton--result {
  justify-self: end;
  width: 64%;
  height: 14px;
}

.history-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 28px 16px 34px;
  text-align: center;
}

.history-state__icon {
  display: inline-grid;
  place-items: center;
  width: 54px;
  height: 54px;
  margin-bottom: 12px;
  border: 1px dashed rgba(169, 132, 79, 0.48);
  border-radius: 50%;
  background: #f6f0e4;
  color: var(--brass-500);
}

.history-state--error .history-state__icon {
  border-color: rgba(162, 55, 39, 0.3);
  background: var(--cinnabar-50);
  color: var(--cinnabar-600);
}

.history-state__title {
  font-family: var(--font-serif);
  font-size: 16px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.02em;
  color: var(--ink-800);
}

.history-state__text {
  max-width: 320px;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.75;
  color: var(--text-muted);
}

.history-state .btn {
  margin-top: 14px;
}

.history-table-wrap {
  margin: 0 -4px;
  padding: 0 4px;
  overflow-x: auto;
}

.history-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}

.col-time {
  width: 162px;
}

.col-value {
  width: 86px;
}

.col-result {
  width: 90px;
}

.col-version {
  width: 98px;
}

.col-digest {
  width: 140px;
}

.history-table th {
  padding: 0 8px 9px;
  border-bottom: 1px solid var(--line);
  font-family: var(--font-sans);
  font-size: 10px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.1em;
  color: var(--text-soft);
  text-align: left;
  white-space: nowrap;
}

.history-table th:first-child,
.history-table td:first-child {
  padding-left: 4px;
}

.history-table th:last-child,
.history-table td:last-child {
  padding-right: 4px;
}

.history-table th.is-num,
.history-table td.cell-value,
.history-table td.cell-result {
  text-align: right;
}

.history-table td {
  padding: 12px 8px;
  border-bottom: 1px dashed var(--line);
  vertical-align: top;
  font-size: 12px;
  line-height: 1.6;
  color: var(--ink-700);
}

.history-table tbody tr:last-child td {
  border-bottom: 0;
}

.history-table tbody tr {
  transition: background-color 0.18s var(--ease);
}

.history-table tbody tr:hover {
  background: rgba(248, 244, 236, 0.6);
}

.history-table tbody tr.is-current {
  background: rgba(251, 241, 236, 0.62);
}

.cell-time {
  overflow-wrap: anywhere;
}

.cell-time__value {
  font-family: var(--font-mono);
  font-size: 10px;
  line-height: 1.7;
  color: var(--text-muted);
  white-space: nowrap;
}

.row-flag {
  display: inline-flex;
  align-items: center;
  margin-left: 5px;
  padding: 0 5px;
  border-radius: 4px;
  background: var(--cinnabar-600);
  color: #fdf8ee;
  font-size: 9px;
  font-weight: 600;
  line-height: 1.7;
  letter-spacing: 0.02em;
  white-space: nowrap;
  vertical-align: middle;
}

.cell-value code {
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 500;
  color: var(--ink-700);
  white-space: nowrap;
}

.cell-result code {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-900);
  white-space: nowrap;
}

.cell-note__text {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.cell-version {
  display: flex;
  flex-direction: column;
  gap: 1px;
  font-size: 10px;
  line-height: 1.7;
  color: var(--text-soft);
  white-space: nowrap;
}

.cell-version code {
  font-family: var(--font-mono);
  font-size: 9.5px;
  color: var(--text-muted);
}

.cell-digest code {
  font-family: var(--font-mono);
  font-size: 10px;
  line-height: 1.7;
  color: var(--text-muted);
  word-break: break-all;
}

.digest-full {
  display: none;
}

.history-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  margin-top: 13px;
  padding-top: 11px;
  border-top: 1px dashed var(--line);
}

.history-foot__count {
  font-size: 11px;
  line-height: 1.6;
  color: var(--text-soft);
}

.history-foot__count strong {
  font-weight: 600;
  color: var(--ink-700);
}

/* ----------------------------------------------------------- Responsive */

@media (max-width: 1140px) {
  .verify-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 1180px) {
  .history-table-wrap {
    margin: 0;
    padding: 0;
    overflow-x: visible;
  }

  .history-table,
  .history-table tbody,
  .history-table tr,
  .history-table td {
    display: block;
    width: 100%;
  }

  .history-table colgroup,
  .history-table thead {
    display: none;
  }

  .history-table tbody {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .history-table tbody tr {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      "time time"
      "value result"
      "note note"
      "version version"
      "digest digest";
    gap: 9px 14px;
    padding: 12px 14px;
    border: 1px solid var(--line);
    border-radius: 13px;
    background: rgba(252, 249, 243, 0.78);
  }

  .history-table tbody tr.is-current {
    border-color: rgba(162, 55, 39, 0.28);
    background: rgba(251, 241, 236, 0.62);
  }

  .history-table td,
  .history-table th {
    padding: 0;
    border: 0;
    text-align: left;
  }

  .history-table td::before {
    content: attr(data-label);
    display: block;
    margin-bottom: 1px;
    font-family: var(--font-sans);
    font-size: 9px;
    font-weight: 600;
    line-height: 1.6;
    letter-spacing: 0.1em;
    color: var(--text-soft);
  }

  .history-table .cell-time {
    grid-area: time;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 5px 7px;
    padding-bottom: 8px;
    border-bottom: 1px dashed var(--line);
  }

  .history-table .cell-time::before {
    display: none;
  }

  .history-table .cell-time__value {
    font-size: 10.5px;
  }

  .history-table .cell-value {
    grid-area: value;
    text-align: left;
  }

  .history-table .cell-value code {
    font-size: 14px;
    font-weight: 600;
  }

  .history-table .cell-result {
    grid-area: result;
    text-align: right;
  }

  .history-table .cell-result code {
    font-size: 20px;
    font-weight: 600;
  }

  .history-table .cell-note {
    grid-area: note;
  }

  .history-table .cell-note__text {
    -webkit-line-clamp: 3;
    font-size: 12px;
  }

  .history-table .cell-version {
    grid-area: version;
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 2px 12px;
    font-size: 10.5px;
  }

  .history-table .cell-version::before {
    margin: 0 2px 0 0;
    display: inline;
  }

  .history-table .cell-digest {
    grid-area: digest;
  }

  .history-table .cell-digest code {
    font-size: 10px;
  }

  .digest-short {
    display: none;
  }

  .digest-full {
    display: inline;
  }
}

@media (max-width: 760px) {
  .tech-notice {
    padding: 12px 13px;
    gap: 10px;
  }

  .tech-notice__icon {
    width: 30px;
    height: 30px;
    border-radius: 9px;
  }

  .tech-notice__title {
    font-size: 12.5px;
  }

  .tech-notice__text {
    font-size: 11.5px;
  }

  .card {
    padding: 18px;
    border-radius: 16px;
  }

  .card-title {
    font-size: 18.5px;
  }

  .card-head {
    margin-bottom: 14px;
  }

  .verify-grid {
    gap: 16px;
    margin-top: 16px;
  }

  .history-card {
    margin-top: 16px;
    scroll-margin-top: 82px;
  }

  .form-card,
  .result-card {
    scroll-margin-top: 82px;
  }

  .result-meta {
    gap: 10px 12px;
  }

  .result-value {
    font-size: 36px;
  }

  .skeleton-row {
    grid-template-columns: 86px minmax(0, 1fr) 56px;
    gap: 12px;
  }

  .history-table tbody tr {
    padding: 11px 12px;
  }

  .history-state {
    padding: 24px 10px 28px;
  }
}

@media (max-width: 380px) {
  .formula-chip {
    display: none;
  }

  .verify-example {
    padding-left: 10px;
    padding-right: 10px;
  }

  .result-value {
    font-size: 32px;
  }
}
</style>
