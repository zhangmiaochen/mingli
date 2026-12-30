<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import type {
  AlgorithmVersion,
  ValidationCategory,
  ValidationRun,
} from '@mingli/contracts'
import {
  Activity,
  BadgeCheck,
  Beaker,
  CircleAlert,
  Clock,
  FlaskConical,
  History,
  LoaderCircle,
  Play,
  RefreshCw,
  ShieldCheck,
} from 'lucide-vue-next'

import { rulesApi, VALIDATION_RUN_PAGE_SIZE } from '../../api/rules'
import { ApiError, toApiError } from '../../api/client'
import PaginationBar from '../PaginationBar.vue'
import StatePanel from '../StatePanel.vue'
import StatusBadge from '../StatusBadge.vue'
import { describeErrorDetails } from '../../lib/apiErrors'
import { formatDateTime } from '../../lib/format'
import {
  algorithmsForModule,
  categoryLabel,
  defaultAlgorithmVersion,
  formatDuration,
  moduleLabel,
  resultValueText,
  validationStatusMeta,
} from '../../lib/rulesCenter'
import { pushToast } from '../../stores/toast'

const props = defineProps<{
  algorithms: AlgorithmVersion[]
  canManage: boolean
}>()

const categories = ref<ValidationCategory[]>([])
const categoriesLoading = ref(true)
const categoriesError = ref<ApiError | null>(null)

const runs = ref<ValidationRun[]>([])
const runsTotal = ref(0)
const runsOffset = ref(0)
const runsLoading = ref(true)
const runsError = ref<ApiError | null>(null)
const categoryFilter = ref('')
const selectedRun = ref<ValidationRun | null>(null)

const runForm = reactive({ category: '', algorithmVersion: '' })
const runBusy = ref(false)
const runError = ref<ApiError | null>(null)

let runsSequence = 0
let disposed = false

const availableCategories = computed(() => categories.value.filter((item) => item.available))
const unconsumedAlgorithmText = computed(() =>
  props.algorithms
    .filter((algorithm) => algorithm.parametersConsumed !== true)
    .map((algorithm) => `${algorithm.name || algorithm.code}（${algorithm.module}）`)
    .join('、'),
)
const runAlgorithms = computed(() => algorithmsForModule(props.algorithms, runForm.category))
const runErrorLines = computed(() =>
  runError.value === null ? [] : describeErrorDetails(runError.value.details),
)
const selectedRunResults = computed(() => selectedRun.value?.results ?? [])
const categoryOptions = computed(() => {
  const fromCategories = categories.value.map((item) => item.category)
  return Array.from(new Set(fromCategories))
})
const filterChoices = computed(() => {
  const known = ['calendar', 'sample', 'bazi', 'ziwei', 'astrology', 'naming', 'compatibility', 'daily']
  return Array.from(new Set([...categoryOptions.value, ...known]))
})

function errorDescription(error: ApiError): string {
  const lines = describeErrorDetails(error.details)
  return lines.length > 0 ? `${error.message}（${lines.join('；')}）` : error.message
}

async function loadCategories(): Promise<void> {
  categoriesLoading.value = true
  categoriesError.value = null
  try {
    const result = await rulesApi.validations()
    if (disposed) return
    categories.value = result
    if (runForm.category === '' || !result.some((item) => item.category === runForm.category && item.available)) {
      const first = result.find((item) => item.available)
      if (first !== undefined) {
        runForm.category = first.category
        runForm.algorithmVersion = defaultAlgorithmVersion(props.algorithms, first.category)
      }
    }
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) categoriesError.value = apiError
  } finally {
    if (!disposed) categoriesLoading.value = false
  }
}

async function loadRuns(targetOffset = runsOffset.value, keepSelection = true): Promise<void> {
  const sequence = ++runsSequence
  runsLoading.value = true
  runsError.value = null
  runsOffset.value = targetOffset
  try {
    let response = await rulesApi.validationRuns({
      category: categoryFilter.value,
      limit: VALIDATION_RUN_PAGE_SIZE,
      offset: targetOffset,
    })
    if (response.items.length === 0 && response.total > 0 && targetOffset > 0) {
      const lastOffset = Math.max(0, Math.floor((response.total - 1) / VALIDATION_RUN_PAGE_SIZE) * VALIDATION_RUN_PAGE_SIZE)
      runsOffset.value = lastOffset
      response = await rulesApi.validationRuns({
        category: categoryFilter.value,
        limit: VALIDATION_RUN_PAGE_SIZE,
        offset: lastOffset,
      })
    }
    if (sequence !== runsSequence) return
    runs.value = response.items
    runsTotal.value = response.total
    if (!keepSelection || selectedRun.value === null) {
      selectedRun.value = response.items[0] ?? null
    } else {
      const refreshed = response.items.find((run) => run.id === selectedRun.value?.id)
      if (refreshed !== null && refreshed !== undefined) selectedRun.value = refreshed
    }
  } catch (caught) {
    if (sequence !== runsSequence) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) runsError.value = apiError
  } finally {
    if (sequence === runsSequence) runsLoading.value = false
  }
}

watch(categoryFilter, () => {
  selectedRun.value = null
  void loadRuns(0, false)
})

watch(
  () => runForm.category,
  (category) => {
    const versions = algorithmsForModule(props.algorithms, category)
    if (!versions.some((algorithm) => algorithm.version === runForm.algorithmVersion)) {
      runForm.algorithmVersion = defaultAlgorithmVersion(props.algorithms, category)
    }
  },
)

async function refresh(): Promise<void> {
  await Promise.all([loadCategories(), loadRuns(runsOffset.value)])
}

async function handleRun(): Promise<void> {
  if (runBusy.value || !props.canManage) return
  runError.value = null
  if (runForm.category === '') {
    runError.value = new ApiError({ status: 422, code: 'validation_failed', message: '请先选择可运行的验证类别。' })
    return
  }
  if (runForm.algorithmVersion === '') {
    runError.value = new ApiError({ status: 422, code: 'validation_failed', message: '算法版本不能为空。' })
    return
  }
  runBusy.value = true
  try {
    const result = await rulesApi.runValidation({
      category: runForm.category,
      algorithmVersion: runForm.algorithmVersion,
    })
    if (disposed) return
    selectedRun.value = result
    pushToast({
      tone: result.status === 'passed' ? 'success' : 'error',
      title: result.status === 'passed' ? '验证通过' : '验证未通过',
      message: `${categoryLabel(result.category)} · 算法 ${result.algorithmVersion}：${result.passed}/${result.total} 项通过，耗时 ${formatDuration(result.durationMs)}。`,
    })
    await Promise.all([loadRuns(0), loadCategories()])
    selectedRun.value = result
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) runError.value = apiError
  } finally {
    if (!disposed) runBusy.value = false
  }
}

function selectRun(run: ValidationRun): void {
  selectedRun.value = run
}

function filterByCategory(category: string): void {
  categoryFilter.value = categoryFilter.value === category ? '' : category
}

function statusTone(category: ValidationCategory): 'success' | 'neutral' {
  return category.available ? 'success' : 'neutral'
}

onMounted(() => {
  void Promise.all([loadCategories(), loadRuns(0, false)])
})

onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <div class="validation-center" data-testid="validation-center">
    <!-- Code-owned algorithm versions (read-only) -->
    <section class="panel algorithms-panel">
      <div class="panel__header">
        <div>
          <h2 class="panel__title">
            <BadgeCheck :size="17" aria-hidden="true" />
            代码算法版本
          </h2>
          <p class="panel__subtitle">
            算法由代码所有，后台只读展示，不提供修改或上传脚本；规则版本只能引用清单中的算法版本。共 {{ algorithms.length }} 个。
          </p>
        </div>
        <span class="readonly-chip">
          <ShieldCheck :size="12" aria-hidden="true" />
          只读 · 代码所有
        </span>
      </div>

      <div v-if="algorithms.length === 0" class="empty-wrap">
        <StatePanel compact :icon="Beaker" title="算法清单为空" description="后端算法版本清单尚未返回数据，无法校验规则版本与运行验证。" />
      </div>
      <div v-else class="table-wrap">
        <table class="data-table algorithms-table" data-testid="algorithms-list">
          <thead>
            <tr>
              <th>算法</th>
              <th>模块</th>
              <th>版本</th>
              <th>依赖</th>
              <th>默认 ruleKey</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="algorithm in algorithms" :key="`${algorithm.code}-${algorithm.version}`" :data-algorithm-code="algorithm.code">
              <td>
                <span class="algo-name">{{ algorithm.name || algorithm.code }}</span>
                <code class="algo-code">{{ algorithm.code }}</code>
                <span v-if="algorithm.description" class="algo-desc">{{ algorithm.description }}</span>
                <span v-if="algorithm.sourceRef" class="algo-source">来源：{{ algorithm.sourceRef }}</span>
              </td>
              <td>
                <span class="algo-module">{{ moduleLabel(algorithm.module) }}</span>
                <code class="algo-code">{{ algorithm.module }}</code>
              </td>
              <td><code class="algo-version">{{ algorithm.version }}</code></td>
              <td><code class="algo-dependency">{{ algorithm.dependency || '—' }}</code></td>
              <td><code class="algo-version">{{ algorithm.ruleKey || '—' }}</code></td>
              <td>
                <StatusBadge :tone="algorithm.status === 'published' ? 'success' : 'neutral'" :dot="false">
                  {{ algorithm.status === 'published' ? '已发布' : algorithm.status ?? '—' }}
                </StatusBadge>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- Categories + run form -->
    <section class="panel categories-panel">
      <div class="panel__header">
        <div>
          <h2 class="panel__title">
            <FlaskConical :size="17" aria-hidden="true" />
            验证中心
          </h2>
          <p class="panel__subtitle">
            calendar 与 sample 为可运行的真实黄金样例；其余类别为后续引擎阶段规划项。验证只执行代码内置的只读样例，不接受任意脚本。
          </p>
          <p v-if="unconsumedAlgorithmText !== ''" class="runtime-boundary" data-testid="validation-runtime-note">
            {{ unconsumedAlgorithmText }} 引擎当前仍使用代码内基线：验证为算法级代码黄金样例，后台新发布的参数尚未参与计算；R2 引擎完成参数消费与参数级验证后才会生效。
          </p>
        </div>
        <button type="button" class="btn btn--secondary btn--sm" :disabled="categoriesLoading || runsLoading" @click="refresh">
          <RefreshCw :size="14" :class="{ spin: categoriesLoading || runsLoading }" aria-hidden="true" />
          刷新
        </button>
      </div>

      <StatePanel
        v-if="categoriesError !== null && categories.length === 0 && !categoriesLoading"
        tone="danger"
        title="验证类别加载失败"
        :description="errorDescription(categoriesError)"
      >
        <button type="button" class="btn btn--primary" @click="loadCategories">
          <RefreshCw :size="16" aria-hidden="true" />
          重新加载
        </button>
      </StatePanel>

      <template v-else>
        <div v-if="categories.length === 0 && categoriesLoading" class="loading-line" role="status">
          <LoaderCircle :size="16" class="spin" aria-hidden="true" />
          正在读取验证类别…
        </div>

        <div v-else class="category-grid" data-testid="validation-categories">
          <article
            v-for="category in categories"
            :key="category.category"
            class="category-card"
            :class="{ 'category-card--planned': !category.available, 'is-filtered': categoryFilter === category.category }"
            :data-category="category.category"
          >
            <div class="category-card__head">
              <div class="category-card__title">
                <h3>{{ categoryLabel(category.category) }}</h3>
                <code>{{ category.category }}</code>
              </div>
              <StatusBadge :tone="statusTone(category)" :dot="false">
                {{ category.available ? '可运行' : '规划中' }}
              </StatusBadge>
            </div>
            <p class="category-card__desc">
              {{ category.description || (category.available ? '可运行代码内置只读黄金样例。' : '后续引擎阶段实现。') }}
            </p>
            <p v-if="category.available" class="category-card__algo">
              算法版本 <code>{{ category.algorithmVersion || '—' }}</code>
            </p>
            <div v-if="category.latestRun" class="category-card__latest" data-testid="category-latest-run">
              <span class="category-card__latest-label">最近运行</span>
              <StatusBadge :tone="validationStatusMeta(category.latestRun.status).tone" :dot="false">
                {{ validationStatusMeta(category.latestRun.status).label }}
              </StatusBadge>
              <span class="category-card__latest-meta">
                通过 {{ category.latestRun.passed }}/{{ category.latestRun.total }} · {{ formatDuration(category.latestRun.durationMs) }} · {{ formatDateTime(category.latestRun.createdAt) }}
              </span>
            </div>
            <p v-else class="category-card__latest category-card__latest--empty">尚无运行记录</p>
            <div class="category-card__foot">
              <button
                v-if="category.available"
                type="button"
                class="btn btn--ghost btn--sm"
                :data-testid="`category-history-${category.category}`"
                @click="filterByCategory(category.category)"
              >
                <History :size="13" aria-hidden="true" />
                {{ categoryFilter === category.category ? '取消筛选历史' : '筛选运行历史' }}
              </button>
              <span v-else class="category-card__planned-note">后续阶段开放</span>
            </div>
          </article>
        </div>

        <!-- Run form (manage only) -->
        <div v-if="canManage" class="run-form-wrap">
          <form class="run-form" novalidate @submit.prevent="handleRun">
            <div class="field">
              <label class="field__label" for="run-category">
                验证类别
                <span class="field__required" aria-hidden="true">*</span>
              </label>
              <select id="run-category" v-model="runForm.category" class="input" data-testid="run-category">
                <option value="">请选择可运行类别</option>
                <option v-for="category in availableCategories" :key="category.category" :value="category.category">
                  {{ categoryLabel(category.category) }}（{{ category.category }}）
                </option>
              </select>
              <p class="field__hint">仅 available 类别可运行；planned 类别不会出现在下拉中。</p>
            </div>
            <div class="field">
              <label class="field__label" for="run-algorithmVersion">
                算法版本
                <span class="field__required" aria-hidden="true">*</span>
              </label>
              <select id="run-algorithmVersion" v-model="runForm.algorithmVersion" class="input" data-testid="run-algorithmVersion">
                <option value="">请选择算法版本</option>
                <option v-for="algorithm in runAlgorithms" :key="`${algorithm.code}-${algorithm.version}`" :value="algorithm.version">
                  {{ algorithm.version }} · {{ algorithm.name }}
                </option>
              </select>
              <p class="field__hint">算法版本必须与代码清单匹配，否则后端返回 422 validation_failed。</p>
            </div>
            <div class="run-form__action">
              <button type="submit" class="btn btn--primary" :disabled="runBusy || runForm.category === ''" data-testid="run-submit">
                <LoaderCircle v-if="runBusy" :size="16" class="spin" aria-hidden="true" />
                <Play v-else :size="16" aria-hidden="true" />
                {{ runBusy ? '正在运行验证…' : '运行验证' }}
              </button>
            </div>
          </form>
          <p class="run-form__hint">
            <Activity :size="13" aria-hidden="true" />
            运行会执行代码内置的只读黄金样例并写入验证运行历史；不执行任意脚本，不修改任何资料或规则。
          </p>
          <div v-if="runError !== null" class="alert alert--danger" role="alert" data-testid="run-error">
            <CircleAlert :size="17" aria-hidden="true" />
            <div class="alert__body">
              <p class="alert__title">运行验证失败：{{ runError.message }}</p>
              <p v-for="(line, index) in runErrorLines" :key="index" class="alert__hint">{{ line }}</p>
              <p v-if="runError.requestId !== ''" class="alert__meta">
                错误代码：{{ runError.code }} · 请求编号：{{ runError.requestId }}
              </p>
            </div>
          </div>
        </div>
        <div v-else class="readonly-note">
          <CircleAlert :size="15" aria-hidden="true" />
          当前账号仅可查看验证类别与运行结果；运行验证需要 <code>admin.rules.manage</code> 权限。
        </div>
      </template>
    </section>

    <!-- Run history + selected result -->
    <section class="panel runs-panel">
      <div class="panel__header">
        <div>
          <h2 class="panel__title">
            <History :size="17" aria-hidden="true" />
            运行历史与结果
          </h2>
          <p class="panel__subtitle">
            共 {{ runsTotal }} 次运行。选择一条记录查看逐用例的期望/实际结果；发布审批只认最新一次运行且须晚于规则提交时间。
          </p>
        </div>
        <div class="filter-inline">
          <label class="field__label" for="runs-category">类别筛选</label>
          <select id="runs-category" v-model="categoryFilter" class="input input--sm" data-testid="runs-category">
            <option value="">全部类别</option>
            <option v-for="category in filterChoices" :key="category" :value="category">
              {{ categoryLabel(category) }}（{{ category }}）
            </option>
          </select>
        </div>
      </div>

      <div
        v-if="runsError !== null && runs.length > 0"
        class="alert alert--warning table-alert"
        role="status"
      >
        <CircleAlert :size="16" aria-hidden="true" />
        <div class="alert__body">运行历史刷新失败：{{ runsError.message }} 当前展示的是上一次成功加载的数据。</div>
      </div>

      <StatePanel
        v-if="runsError !== null && runs.length === 0 && !runsLoading"
        tone="danger"
        title="运行历史加载失败"
        :description="errorDescription(runsError)"
      >
        <button type="button" class="btn btn--primary" @click="loadRuns(0)">
          <RefreshCw :size="16" aria-hidden="true" />
          重新加载
        </button>
      </StatePanel>

      <template v-else>
        <div class="table-wrap" :class="{ 'is-loading': runsLoading }" :aria-busy="runsLoading">
          <table class="data-table runs-table" data-testid="runs-table">
            <thead>
              <tr>
                <th>类别</th>
                <th>算法版本</th>
                <th>状态</th>
                <th>通过 / 总数</th>
                <th>耗时</th>
                <th>运行人</th>
                <th>运行时间</th>
                <th class="col-actions">操作</th>
              </tr>
            </thead>
            <tbody v-if="runsLoading && runs.length === 0">
              <tr v-for="n in 3" :key="n" class="skeleton-row" aria-hidden="true">
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
                <td><span class="skeleton skeleton--cell"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-md"></span></td>
                <td><span class="skeleton skeleton--cell skeleton--cell-sm"></span></td>
              </tr>
            </tbody>
            <tbody v-else-if="runs.length === 0">
              <tr>
                <td colspan="8" class="empty-cell">
                  <StatePanel
                    compact
                    :icon="History"
                    title="暂无验证运行记录"
                    :description="canManage ? '可在上方选择类别与算法版本并点击“运行验证”，结果会出现在这里。' : '当前没有可查看的验证运行记录。'"
                  />
                </td>
              </tr>
            </tbody>
            <tbody v-else>
              <tr
                v-for="run in runs"
                :key="run.id"
                :data-run-id="run.id"
                :class="{ 'is-highlight': selectedRun?.id === run.id }"
              >
                <td>
                  <span class="run-category">{{ categoryLabel(run.category) }}</span>
                  <code class="run-category-code">{{ run.category }}</code>
                </td>
                <td><code class="run-algo">{{ run.algorithmVersion }}</code></td>
                <td>
                  <StatusBadge :tone="validationStatusMeta(run.status).tone">
                    {{ validationStatusMeta(run.status).label }}
                  </StatusBadge>
                </td>
                <td>
                  <span class="run-passed" :class="{ 'run-passed--fail': run.failed > 0 }">{{ run.passed }} / {{ run.total }}</span>
                  <span v-if="run.failed > 0" class="run-failed">失败 {{ run.failed }}</span>
                </td>
                <td><span class="run-duration">{{ formatDuration(run.durationMs) }}</span></td>
                <td><span class="run-by">{{ run.runByEmail ?? run.runBy ?? '—' }}</span></td>
                <td><span class="run-time">{{ formatDateTime(run.createdAt) }}</span></td>
                <td class="col-actions">
                  <button
                    type="button"
                    class="btn btn--ghost btn--sm"
                    :data-testid="`run-detail-${run.id}`"
                    @click="selectRun(run)"
                  >
                    详情
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <PaginationBar
          v-if="runsTotal > 0 && (!runsLoading || runs.length > 0)"
          :total="runsTotal"
          :limit="VALIDATION_RUN_PAGE_SIZE"
          :offset="runsOffset"
          :disabled="runsLoading"
          @change="(next) => loadRuns(next)"
        />

        <!-- Selected run detail -->
        <div class="run-result" data-testid="run-result">
          <div v-if="selectedRun === null" class="run-result__empty">
            <Beaker :size="16" aria-hidden="true" />
            选择上方任意运行记录或运行一次验证后，这里会展示逐用例结果。
          </div>
          <template v-else>
            <div class="run-result__head">
              <div class="run-result__title">
                <h3>
                  <Clock :size="15" aria-hidden="true" />
                  运行结果详情
                </h3>
                <StatusBadge :tone="validationStatusMeta(selectedRun.status).tone">
                  {{ validationStatusMeta(selectedRun.status).label }}
                </StatusBadge>
                <span class="run-result__summary">
                  {{ categoryLabel(selectedRun.category) }} · 算法 {{ selectedRun.algorithmVersion }} · 通过 {{ selectedRun.passed }}/{{ selectedRun.total }}
                  · 耗时 {{ formatDuration(selectedRun.durationMs) }}
                </span>
              </div>
              <button
                v-if="!canManage"
                type="button"
                class="btn btn--ghost btn--sm"
                @click="selectedRun !== null && selectRun(selectedRun)"
              >
                刷新视图
              </button>
            </div>

            <dl class="run-result__grid">
              <div>
                <dt>运行 ID</dt>
                <dd><code>{{ selectedRun.id }}</code></dd>
              </div>
              <div>
                <dt>运行人</dt>
                <dd>{{ selectedRun.runByEmail ?? selectedRun.runBy ?? '—' }}</dd>
              </div>
              <div>
                <dt>运行时间</dt>
                <dd>{{ formatDateTime(selectedRun.createdAt) }}</dd>
              </div>
              <div>
                <dt>用例统计</dt>
                <dd>共 {{ selectedRun.total }} 项 · 通过 {{ selectedRun.passed }} · 失败 {{ selectedRun.failed }}</dd>
              </div>
            </dl>

            <p v-if="selectedRunResults.length === 0" class="run-result__empty">
              该次运行未返回逐用例明细（可能来自列表摘要）。重新运行验证可获取完整 expected / actual 结果。
            </p>
            <div v-else class="table-wrap run-cases-wrap">
              <table class="data-table data-table--compact" data-testid="run-cases">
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
                  <tr v-for="(item, index) in selectedRunResults" :key="item.caseId ?? `${item.name}-${index}`">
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
          </template>
        </div>
      </template>
    </section>
  </div>
</template>

<style scoped>
.runtime-boundary {
  max-width: 920px;
  margin-top: 6px;
  color: #9a5b13;
  font-size: 12px;
  line-height: 1.7;
}

.validation-center {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel {
  overflow: hidden;
}

.readonly-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  color: #4f6679;
  font-size: 10.5px;
  font-weight: 600;
  white-space: nowrap;
  background: #f1f4f7;
  border: 1px solid #e2e8ed;
  border-radius: 3px;
}

.empty-wrap {
  padding: 20px;
}

.algorithms-table {
  min-width: 980px;
}

.algo-name {
  display: block;
  color: #1c3247;
  font-size: 13px;
  font-weight: 600;
}

.algo-code {
  color: #1f6f66;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.algo-desc {
  display: block;
  max-width: 340px;
  margin-top: 2px;
  color: #6b7e8f;
  font-size: 11px;
  line-height: 1.6;
}

.algo-source {
  display: block;
  max-width: 340px;
  margin-top: 1px;
  color: #8a9aa8;
  font-family: var(--font-mono);
  font-size: 10px;
  overflow-wrap: anywhere;
}

.algo-module {
  display: block;
  color: #33495c;
  font-size: 12.5px;
}

.algo-version {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 11px;
}

.algo-dependency {
  display: inline-block;
  max-width: 240px;
  color: #4e6274;
  font-family: var(--font-mono);
  font-size: 10.5px;
  overflow-wrap: anywhere;
}

.loading-line {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 24px 20px;
  color: #5d7183;
  font-size: 12.5px;
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  padding: 16px 20px;
}

.category-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding: 11px 12px;
  background: #fbfcfd;
  border: 1px solid #e3e9ee;
  border-radius: 6px;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease;
}

.category-card.is-filtered {
  background: #f3fbf9;
  border-color: #9dd2c9;
  box-shadow: inset 3px 0 0 #55b8aa;
}

.category-card--planned {
  background: #fafbfc;
  border-style: dashed;
}

.category-card__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 5px;
}

.category-card__title {
  display: flex;
  flex-basis: 100%;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 5px;
}

.category-card__title h3 {
  color: #1c3247;
  font-size: 13px;
  font-weight: 700;
}

.category-card__title code {
  color: #7f92a2;
  font-family: var(--font-mono);
  font-size: 10px;
}

.category-card__desc {
  flex: 1;
  color: #64788a;
  font-size: 11.5px;
  line-height: 1.65;
}

.category-card__algo {
  color: #7a8c9c;
  font-size: 11px;
}

.category-card__algo code {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.category-card__latest {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  padding-top: 5px;
  border-top: 1px dashed #e5ebf0;
}

.category-card__latest-label {
  color: #7a8c9c;
  font-size: 10.5px;
  font-weight: 600;
}

.category-card__latest-meta {
  color: #7a8c9c;
  font-size: 10.5px;
  line-height: 1.5;
}

.category-card__latest--empty {
  color: #a3b0bb;
  font-size: 11px;
}

.category-card__foot {
  display: flex;
  align-items: center;
  min-height: 30px;
}

.category-card__planned-note {
  color: #a3b0bb;
  font-size: 10.5px;
}

.run-form-wrap {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 14px 20px 16px;
  border-top: 1px solid #edf1f4;
  background: #fbfcfd;
}

.run-form {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 12px 16px;
}

.run-form .field {
  flex: 1 1 200px;
  max-width: 320px;
}

.run-form__action {
  display: flex;
  align-items: center;
  padding-bottom: 23px;
}

.run-form__hint {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  color: #8293a2;
  font-size: 11.5px;
  line-height: 1.6;
}

.run-form__hint > svg {
  flex: 0 0 auto;
  margin-top: 2px;
  color: #2a8a7f;
}

.readonly-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 12px 20px 14px;
  color: #667a8c;
  font-size: 12px;
  line-height: 1.7;
  border-top: 1px solid #edf1f4;
  background: #fbfcfd;
}

.readonly-note code {
  font-family: var(--font-mono);
  font-size: 11px;
}

.filter-inline {
  display: flex;
  align-items: center;
  gap: 7px;
}

.filter-inline .field__label {
  white-space: nowrap;
}

.input--sm {
  height: 32px;
  padding: 4px 8px;
  font-size: 12px;
}

.table-alert {
  margin: 12px 16px 0;
}

.table-wrap.is-loading {
  opacity: 0.55;
  pointer-events: none;
  transition: opacity 0.15s ease;
}

.runs-table {
  min-width: 980px;
}

.run-category {
  display: block;
  color: #1c3247;
  font-size: 12.5px;
  font-weight: 600;
}

.run-category-code {
  color: #7f92a2;
  font-family: var(--font-mono);
  font-size: 10px;
}

.run-algo {
  color: #2f5c70;
  font-family: var(--font-mono);
  font-size: 11px;
}

.run-passed {
  display: block;
  color: #1c684a;
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
}

.run-passed--fail {
  color: #983434;
}

.run-failed {
  display: block;
  color: #983434;
  font-size: 10.5px;
}

.run-duration,
.run-time {
  color: #4e6274;
  font-size: 12px;
  white-space: nowrap;
}

.run-duration {
  font-family: var(--font-mono);
  font-size: 11.5px;
}

.run-by {
  display: block;
  max-width: 200px;
  overflow: hidden;
  color: #4e6274;
  font-size: 11.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.col-actions {
  text-align: right !important;
  white-space: nowrap;
}

.empty-cell {
  padding: 18px 20px !important;
  background: #ffffff;
}

.is-highlight {
  background: #f3fbf9 !important;
  box-shadow: inset 3px 0 0 #55b8aa;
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

.run-result {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px 20px 18px;
  border-top: 1px solid #edf1f4;
  background: #fbfcfd;
}

.run-result__empty {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 14px;
  color: #7a8c9c;
  font-size: 12px;
  line-height: 1.7;
  background: #ffffff;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}

.run-result__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px 12px;
}

.run-result__title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.run-result__title h3 {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #3d5366;
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.run-result__summary {
  color: #64788a;
  font-size: 11.5px;
  line-height: 1.6;
}

.run-result__grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px 14px;
  margin: 0;
}

.run-result__grid dt {
  color: #7a8c9c;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.run-result__grid dd {
  margin: 2px 0 0;
  color: #263c4f;
  font-size: 12px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.run-result__grid code {
  font-family: var(--font-mono);
  font-size: 10.5px;
  word-break: break-all;
}

.run-cases-wrap {
  max-height: 360px;
  overflow: auto;
  background: #ffffff;
  border: 1px solid #e5ebf0;
  border-radius: 5px;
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
  max-width: 240px;
  max-height: 64px;
  overflow: auto;
  color: #33495c;
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.case-diff {
  color: #983434;
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.cell-empty {
  color: #a3b0bb;
  font-size: 11.5px;
}

.alert__hint {
  margin-top: 3px;
  font-weight: 600;
}

@media (max-width: 1100px) {
  .category-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .run-result__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .category-grid {
    grid-template-columns: minmax(0, 1fr);
    padding: 12px 14px;
  }

  .run-form-wrap {
    padding: 12px 14px 14px;
  }

  .run-form__action {
    padding-bottom: 0;
  }

  .run-result {
    padding: 14px;
  }

  .run-result__grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
