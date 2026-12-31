<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import {
  CalendarRange,
  CircleAlert,
  Info,
  Layers,
  Link2,
  LoaderCircle,
  MousePointerClick,
  RefreshCw,
  RotateCcw,
  SlidersHorizontal,
  Sparkles,
} from 'lucide-vue-next'

import {
  fetchBaziChart,
  type BaziChartResult,
  type BaziElementCounts,
  type BaziHiddenStem,
  type BaziPillar,
  type BaziPillarPosition,
  type BaziRelation,
} from '@/api/bazi'
import { getErrorMessage } from '@/lib/errors'
import {
  ELEMENT_LABELS,
  ELEMENT_ORDER,
  TIME_BASIS_OPTIONS,
  ZI_HOUR_MODE_OPTIONS,
  baziFormToInput,
  branchYinYang,
  createSampleBaziForm,
  elementEntries,
  formatSignedSeconds,
  formatZonedDateTime,
  isSampleBaziForm,
  stemYinYang,
  tenGodDescription,
  timeBasisLabel,
  validateBaziForm,
  ziHourModeLabel,
  type BaziFormState,
} from '@/lib/bazi'
import { formatUtcOffset } from '@/lib/profileFormat'
import { commonTimezones } from '@/lib/profileValidation'

interface SelectedTerm {
  position: BaziPillarPosition
  part: 'gan' | 'zhi' | 'hidden'
  hiddenIndex?: number
}

interface TermDetail {
  key: string
  pillarLabel: string
  kindLabel: string
  char: string
  wuXing: string
  yinYang: string
  shiShen: string
  tenGodNote: string
  description: string
  hiddenStems: BaziHiddenStem[] | null
  relations: BaziRelation[]
}

interface ElementGroup {
  key: string
  label: string
  counts: BaziElementCounts
}

const form = reactive<BaziFormState>(createSampleBaziForm())
const result = ref<BaziChartResult | null>(null)
const loading = ref(true)
const error = ref('')
const selected = ref<SelectedTerm | null>(null)
let requestSeq = 0

const sampleActive = computed(() => isSampleBaziForm(form))
const currentZiModeDescription = computed(
  () => ZI_HOUR_MODE_OPTIONS.find((option) => option.value === form.ziHourMode)?.description ?? '',
)
const currentTimeBasisDescription = computed(
  () => TIME_BASIS_OPTIONS.find((option) => option.value === form.timeBasis)?.description ?? '',
)
const pillars = computed<BaziPillar[]>(() =>
  result.value === null ? [] : [result.value.chart.year, result.value.chart.month, result.value.chart.day, result.value.chart.time],
)
const selectedPillar = computed<BaziPillar | null>(() => {
  const current = selected.value
  if (current === null) {
    return null
  }
  return pillars.value.find((pillar) => pillar.position === current.position) ?? null
})
const dayMasterText = computed(() => {
  const master = result.value?.chart.dayMaster
  return master ? `${master.gan}${master.wuXing}（${master.yinYang}）` : '—'
})
const monthCommandText = computed(() => {
  const command = result.value?.chart.monthCommand
  return command ? `月令 ${command.zhi}${command.wuXing} · 本气 ${command.mainHiddenStem} · ${command.mainShiShen}` : '—'
})
const selectedDetail = computed<TermDetail | null>(() => {
  const currentResult = result.value
  const current = selected.value
  const pillar = selectedPillar.value
  if (currentResult === null || current === null || pillar === null) {
    return null
  }
  const relations = currentResult.chart.relations.filter((relation) => relation.positions.includes(current.position))
  if (current.part === 'gan') {
    const isDayMaster = pillar.position === 'day'
    return {
      key: `${current.position}:gan`,
      pillarLabel: pillar.label,
      kindLabel: '天干',
      char: pillar.gan,
      wuXing: pillar.ganWuXing,
      yinYang: stemYinYang(pillar.gan),
      shiShen: pillar.ganShiShen,
      tenGodNote: isDayMaster ? '日主即命主所属天干；十神均以日主为参照。' : tenGodDescription(pillar.ganShiShen),
      description: `位于${pillar.label}，纳音${pillar.naYin}，十二长生（以日干为参照）为${pillar.changSheng}。`,
      hiddenStems: null,
      relations,
    }
  }
  if (current.part === 'zhi') {
    const mainHidden = pillar.hiddenStems[0]
    const mainShiShen = mainHidden?.shiShen ?? '—'
    return {
      key: `${current.position}:zhi`,
      pillarLabel: pillar.label,
      kindLabel: '地支',
      char: pillar.zhi,
      wuXing: pillar.zhiWuXing,
      yinYang: branchYinYang(pillar.zhi),
      shiShen: `主气 ${mainShiShen}`,
      tenGodNote: mainHidden ? tenGodDescription(mainHidden.shiShen) : '该地支未提供藏干十神。',
      description: `藏干：${pillar.hiddenStems.map((hidden) => `${hidden.gan}${hidden.wuXing}·${hidden.shiShen}`).join('、') || '—'}；空亡 ${pillar.xunKong}。`,
      hiddenStems: pillar.hiddenStems,
      relations,
    }
  }
  const hidden = pillar.hiddenStems[current.hiddenIndex ?? -1]
  if (hidden === undefined) {
    return null
  }
  return {
    key: `${current.position}:hidden:${current.hiddenIndex ?? ''}`,
    pillarLabel: pillar.label,
    kindLabel: '藏干',
    char: hidden.gan,
    wuXing: hidden.wuXing,
    yinYang: stemYinYang(hidden.gan),
    shiShen: hidden.shiShen,
    tenGodNote: tenGodDescription(hidden.shiShen),
    description: `为${pillar.zhi}中${hidden.isMain ? '本气' : '藏干'}，${hidden.touGan ? '已透出天干' : '未透出天干'}。`,
    hiddenStems: null,
    relations,
  }
})
const relationGroups = computed<{ label: string; items: BaziRelation[] }[]>(() => {
  const groups: { label: string; items: BaziRelation[] }[] = []
  for (const relation of result.value?.chart.relations ?? []) {
    let group = groups.find((item) => item.label === relation.kindLabel)
    if (group === undefined) {
      group = { label: relation.kindLabel, items: [] }
      groups.push(group)
    }
    group.items.push(relation)
  }
  return groups
})
const elementGroups = computed<ElementGroup[]>(() => {
  const elements = result.value?.chart.fiveElements
  if (elements === undefined) {
    return []
  }
  return [
    { key: 'heavenlyStems', label: '天干', counts: elements.heavenlyStems },
    { key: 'earthlyBranches', label: '地支', counts: elements.earthlyBranches },
    { key: 'hiddenStems', label: '藏干', counts: elements.hiddenStems },
    { key: 'total', label: '合计', counts: elements.total },
  ]
})

async function calculate(): Promise<void> {
  const validation = validateBaziForm(form)
  if (validation !== '') {
    requestSeq += 1
    loading.value = false
    result.value = null
    selected.value = null
    error.value = validation
    return
  }
  const seq = ++requestSeq
  loading.value = true
  error.value = ''
  result.value = null
  selected.value = null
  try {
    const payload = await fetchBaziChart(baziFormToInput(form))
    if (seq !== requestSeq) {
      return
    }
    result.value = payload
  } catch (cause) {
    if (seq !== requestSeq) {
      return
    }
    error.value = getErrorMessage(cause, '八字排盘失败，请稍后重试。')
  } finally {
    if (seq === requestSeq) {
      loading.value = false
    }
  }
}

function fillSample(): void {
  Object.assign(form, createSampleBaziForm())
  void calculate()
}

function onRuleChange(): void {
  if (result.value !== null) {
    void calculate()
  }
}

function selectPillar(position: BaziPillarPosition, part: 'gan' | 'zhi'): void {
  selected.value = { position, part }
}

function selectHidden(position: BaziPillarPosition, hiddenIndex: number): void {
  selected.value = { position, part: 'hidden', hiddenIndex }
}

function retry(): void {
  void calculate()
}

onMounted(() => {
  void calculate()
})

onBeforeUnmount(() => {
  requestSeq += 1
})
</script>

<template>
  <div class="bazi">
    <section class="bazi-hero" aria-labelledby="bazi-title">
      <div class="bazi-hero__glow" aria-hidden="true"></div>
      <div class="bazi-hero__body">
        <p class="bazi-hero__kicker">
          <Sparkles :size="14" :stroke-width="1.8" aria-hidden="true" />
          功能预览 · 八字排盘
        </p>
        <h1 id="bazi-title" class="bazi-hero__title">先看四柱与十神，再谈命局</h1>
        <p class="bazi-hero__lede">
          输入出生日期、时间与地点，查看四柱、藏干、十神、纳音、十二长生、空亡、透干与合冲刑害破等排盘事实。
          采用明确命名的预览规则包，可切换子时换日与时间口径；本页不判断旺衰、格局、喜用，也不构成命运结论。
        </p>
        <div class="bazi-hero__badges">
          <span class="bazi-badge">预览规则包 {{ result?.profile.id ?? 'bazi-preview-v1' }}</span>
          <span class="bazi-badge">未领域审核</span>
          <span class="bazi-badge bazi-badge--quiet">不判断旺衰 / 格局 / 喜用</span>
        </div>
      </div>
    </section>

    <form class="bazi-form" novalidate aria-labelledby="bazi-form-title" @submit.prevent="calculate">
      <header class="bazi-form__head">
        <div>
          <p class="eyebrow">出生资料与规则</p>
          <h2 id="bazi-form-title" class="bazi-form__title">输入出生时间，查看排盘事实</h2>
        </div>
        <div class="bazi-form__head-right">
          <span v-if="sampleActive" class="bazi-pill bazi-pill--sample">示例资料（非真实用户）</span>
          <SlidersHorizontal :size="20" :stroke-width="1.7" class="bazi-form__icon" aria-hidden="true" />
        </div>
      </header>

      <div class="bazi-form__grid">
        <label class="bazi-field" for="bazi-date">
          <span class="bazi-field__label">出生日期 <span class="bazi-required" aria-hidden="true">*</span></span>
          <input
            id="bazi-date"
            v-model="form.date"
            class="input bazi-input"
            type="date"
            min="1900-01-01"
            max="2100-12-31"
            required
            autocomplete="off"
          />
          <span class="bazi-field__help">公历 1900-01-01 至 2100-12-31；农历录入后续接入。</span>
        </label>

        <label class="bazi-field" for="bazi-time">
          <span class="bazi-field__label">出生时间 <span class="bazi-required" aria-hidden="true">*</span></span>
          <input
            id="bazi-time"
            v-model="form.time"
            class="input bazi-input"
            type="time"
            step="1"
            required
            autocomplete="off"
          />
          <span class="bazi-field__help">当前仅支持精确时间；未知、范围、仅时辰暂不排盘。</span>
        </label>

        <label class="bazi-field" for="bazi-timezone">
          <span class="bazi-field__label">IANA 时区 <span class="bazi-required" aria-hidden="true">*</span></span>
          <input
            id="bazi-timezone"
            v-model="form.timezone"
            class="input bazi-input"
            type="text"
            list="bazi-timezone-options"
            placeholder="例如 Asia/Shanghai"
            required
            autocomplete="off"
          />
          <datalist id="bazi-timezone-options">
            <option v-for="zone in commonTimezones" :key="zone" :value="zone" />
          </datalist>
          <span class="bazi-field__help">以出生地当时的法定民用时间与历史夏令时规则解析绝对时刻。</span>
        </label>

        <label class="bazi-field" for="bazi-longitude">
          <span class="bazi-field__label">出生地经度 <span class="bazi-field__optional">平太阳时 / 真太阳时必填</span></span>
          <input
            id="bazi-longitude"
            v-model="form.longitude"
            class="input bazi-input"
            type="text"
            inputmode="decimal"
            placeholder="东经为正、西经为负，如 121.47"
            autocomplete="off"
          />
          <span class="bazi-field__help">使用民用时间时可不填；选择平太阳时或真太阳时后必须填写，范围 -180 至 180。</span>
        </label>

        <label class="bazi-field" for="bazi-zi-mode">
          <span class="bazi-field__label">子时换日</span>
          <select id="bazi-zi-mode" v-model="form.ziHourMode" class="input bazi-input" @change="onRuleChange">
            <option v-for="option in ZI_HOUR_MODE_OPTIONS" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
          <span class="bazi-field__help">{{ currentZiModeDescription }}</span>
        </label>

        <label class="bazi-field" for="bazi-time-basis">
          <span class="bazi-field__label">时间口径（日 / 时边界钟）</span>
          <select id="bazi-time-basis" v-model="form.timeBasis" class="input bazi-input" @change="onRuleChange">
            <option v-for="option in TIME_BASIS_OPTIONS" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
          <span class="bazi-field__help">{{ currentTimeBasisDescription }}</span>
        </label>
      </div>

      <div class="bazi-form__actions">
        <button type="submit" class="btn btn--primary bazi-submit" :disabled="loading">
          <LoaderCircle v-if="loading" :size="16" class="spin" aria-hidden="true" />
          <CalendarRange v-else :size="16" :stroke-width="1.9" aria-hidden="true" />
          {{ loading ? '排盘中…' : '开始排盘' }}
        </button>
        <button type="button" class="btn btn--secondary" :disabled="loading" @click="fillSample">
          <RotateCcw :size="15" :stroke-width="1.8" aria-hidden="true" />恢复示例
        </button>
        <span class="bazi-form__hint">年/月柱固定按立春与十二节交节绝对时刻；子时与时间口径可切换，切换后自动重排。</span>
      </div>
    </form>

    <div v-if="loading" class="bazi-state" role="status" aria-live="polite">
      <LoaderCircle :size="22" class="spin" aria-hidden="true" />
      <p>正在按预览规则排盘…</p>
    </div>

    <div v-else-if="error" class="bazi-state bazi-state--error" role="alert">
      <CircleAlert :size="22" aria-hidden="true" />
      <div>
        <p>{{ error }}</p>
        <button type="button" class="btn btn--secondary btn--sm" @click="retry">
          <RefreshCw :size="14" :stroke-width="1.8" aria-hidden="true" />重试
        </button>
      </div>
    </div>

    <template v-else-if="result">
      <section class="bazi-profile" aria-labelledby="bazi-profile-title">
        <header class="bazi-profile__head">
          <div>
            <p class="eyebrow">预览规则包</p>
            <h2 id="bazi-profile-title" class="bazi-profile__title">{{ result.profile.name }}</h2>
          </div>
          <span class="bazi-profile__tag">{{ result.profile.id }} · {{ result.profile.ruleVersion }} · {{ result.profile.algorithmVersion }}</span>
        </header>
        <p class="bazi-profile__notice">
          <Info :size="14" :stroke-width="1.8" aria-hidden="true" />
          <span>{{ result.profile.notice }}</span>
        </p>
        <dl class="bazi-time-grid">
          <div>
            <dt>公历（民用时间）</dt>
            <dd>{{ formatZonedDateTime(result.time.civilDateTime) }}</dd>
          </div>
          <div>
            <dt>UTC 绝对时刻</dt>
            <dd>{{ formatZonedDateTime(result.time.utcInstant) }}</dd>
          </div>
          <div>
            <dt>时区 / 偏移</dt>
            <dd>{{ result.time.timezone }}（{{ formatUtcOffset(result.time.offsetSeconds) }}<template v-if="result.time.dst">，DST</template>）</dd>
          </div>
          <div>
            <dt>日 / 时边界钟</dt>
            <dd>{{ result.time.boundaryClock }}（{{ timeBasisLabel(result.time.boundaryClockBasis) }}）</dd>
          </div>
          <div>
            <dt>校正差值</dt>
            <dd>{{ formatSignedSeconds(result.time.correctionSeconds) }}</dd>
          </div>
          <div>
            <dt>均时差</dt>
            <dd>{{ formatSignedSeconds(result.time.equationOfTimeSeconds) }}</dd>
          </div>
          <div>
            <dt>年柱边界</dt>
            <dd>{{ result.time.yearBoundaryTerm.name }} · {{ formatZonedDateTime(result.time.yearBoundaryTerm.localDateTime) }}</dd>
          </div>
          <div>
            <dt>月柱边界</dt>
            <dd>{{ result.time.monthBoundaryTerm.name }} · {{ formatZonedDateTime(result.time.monthBoundaryTerm.localDateTime) }}</dd>
          </div>
          <div>
            <dt>子时换日</dt>
            <dd>{{ ziHourModeLabel(result.time.ziHourMode) }}</dd>
          </div>
          <div>
            <dt>时间口径</dt>
            <dd>{{ timeBasisLabel(result.time.timeBasis) }}</dd>
          </div>
        </dl>
        <details class="bazi-rules">
          <summary>规则说明与限制</summary>
          <dl>
            <div><dt>年柱换年</dt><dd>{{ result.profile.yearBoundary }}</dd></div>
            <div><dt>月柱换月</dt><dd>{{ result.profile.monthBoundary }}</dd></div>
            <div><dt>时辰边界</dt><dd>{{ result.profile.hourBoundary }}</dd></div>
            <div><dt>换日边界</dt><dd>{{ result.profile.dayBoundary }}</dd></div>
            <div><dt>均时差说明</dt><dd>{{ result.profile.trueSolarMethod }}</dd></div>
            <div><dt>节气来源</dt><dd>{{ result.profile.solarTermSource }}（参考时区 {{ result.time.solarTermZone }}）</dd></div>
          </dl>
        </details>
      </section>

      <section class="bazi-chart" aria-labelledby="bazi-chart-title">
        <header class="bazi-section-head">
          <div>
            <p class="eyebrow">四柱排盘</p>
            <h2 id="bazi-chart-title" class="bazi-section-title">八字命盘</h2>
          </div>
          <div class="bazi-chart__summary">
            <span>日主 <strong>{{ dayMasterText }}</strong></span>
            <span>{{ monthCommandText }}</span>
          </div>
        </header>

        <div class="bazi-pillars">
          <article
            v-for="pillar in pillars"
            :key="pillar.position"
            class="bazi-pillar"
            :class="{ 'bazi-pillar--day': pillar.position === 'day' }"
          >
            <header class="bazi-pillar__head">
              <span class="bazi-pillar__label">{{ pillar.label }}</span>
              <span class="bazi-pillar__ten-god">{{ pillar.ganShiShen }}</span>
            </header>
            <div class="bazi-glyphs">
              <button
                type="button"
                class="bazi-glyph"
                :class="{ 'is-selected': selected?.position === pillar.position && selected?.part === 'gan' }"
                :aria-pressed="selected?.position === pillar.position && selected?.part === 'gan'"
                :aria-label="`${pillar.label}天干${pillar.gan}，查看术语与关系`"
                @click="selectPillar(pillar.position, 'gan')"
              >
                <span class="bazi-glyph__char">{{ pillar.gan }}</span>
                <span class="bazi-glyph__meta">{{ pillar.ganWuXing }}</span>
              </button>
              <button
                type="button"
                class="bazi-glyph"
                :class="{ 'is-selected': selected?.position === pillar.position && selected?.part === 'zhi' }"
                :aria-pressed="selected?.position === pillar.position && selected?.part === 'zhi'"
                :aria-label="`${pillar.label}地支${pillar.zhi}，查看术语与关系`"
                @click="selectPillar(pillar.position, 'zhi')"
              >
                <span class="bazi-glyph__char">{{ pillar.zhi }}</span>
                <span class="bazi-glyph__meta">{{ pillar.zhiWuXing }}</span>
              </button>
            </div>

            <div class="bazi-hidden-list" :aria-label="`${pillar.label}藏干`">
              <button
                v-for="(hidden, index) in pillar.hiddenStems"
                :key="`${pillar.position}-${hidden.gan}`"
                type="button"
                class="bazi-hidden"
                :class="{ 'is-selected': selected?.position === pillar.position && selected?.part === 'hidden' && selected?.hiddenIndex === index }"
                :aria-pressed="selected?.position === pillar.position && selected?.part === 'hidden' && selected?.hiddenIndex === index"
                :aria-label="`${pillar.label}藏干${hidden.gan}，十神${hidden.shiShen}${hidden.touGan ? '，已透干' : ''}，查看术语与关系`"
                @click="selectHidden(pillar.position, index)"
              >
                <span class="bazi-hidden__gan">{{ hidden.gan }}</span>
                <span class="bazi-hidden__meta">{{ hidden.wuXing }} · {{ hidden.shiShen }}</span>
                <span v-if="hidden.touGan" class="bazi-hidden__tag">透</span>
              </button>
            </div>

            <dl class="bazi-pillar__meta">
              <div><dt>纳音</dt><dd>{{ pillar.naYin }}</dd></div>
              <div><dt>十二长生</dt><dd>{{ pillar.changSheng }}</dd></div>
              <div><dt>空亡</dt><dd>{{ pillar.xunKong }}</dd></div>
              <div><dt>旬</dt><dd>{{ pillar.xun }}</dd></div>
            </dl>
          </article>
        </div>
        <p class="bazi-chart__hint">
          <MousePointerClick :size="14" :stroke-width="1.8" aria-hidden="true" />
          点击上方天干、地支或藏干，查看术语说明与该柱在当前命盘中的关系。
        </p>
      </section>

      <div class="bazi-detail-grid">
        <section class="bazi-panel bazi-panel--term bazi-term" aria-labelledby="bazi-term-title">
          <header class="bazi-panel__head">
            <div>
              <p class="eyebrow">术语与当前关系</p>
              <h2 id="bazi-term-title" class="bazi-panel__title">查看选中元素</h2>
            </div>
            <MousePointerClick :size="19" :stroke-width="1.7" class="bazi-panel__icon" aria-hidden="true" />
          </header>
          <template v-if="selectedDetail">
            <div class="bazi-term__head">
              <div>
                <p class="bazi-term__kind">{{ selectedDetail.pillarLabel }} · {{ selectedDetail.kindLabel }}</p>
                <h3 class="bazi-term__title">{{ selectedDetail.char }}</h3>
              </div>
              <div class="bazi-term__badges">
                <span class="bazi-term__badge">{{ selectedDetail.wuXing }}</span>
                <span class="bazi-term__badge">{{ selectedDetail.yinYang }}</span>
                <span class="bazi-term__badge bazi-term__badge--ten-god">{{ selectedDetail.shiShen }}</span>
              </div>
            </div>
            <p class="bazi-term__ten-god">{{ selectedDetail.tenGodNote }}</p>
            <p class="bazi-term__desc">{{ selectedDetail.description }}</p>
            <div v-if="selectedDetail.hiddenStems" class="bazi-term__hidden">
              <p class="bazi-term__subtitle">本支藏干</p>
              <ul>
                <li v-for="hidden in selectedDetail.hiddenStems" :key="`${selectedDetail.key}-${hidden.gan}`">
                  <span>{{ hidden.gan }}</span>
                  <small>{{ hidden.wuXing }} · {{ hidden.shiShen }}<template v-if="hidden.touGan"> · 透干</template></small>
                </li>
              </ul>
            </div>
            <div class="bazi-term__relations">
              <p class="bazi-term__subtitle">该柱参与的干支关系</p>
              <ul v-if="selectedDetail.relations.length > 0">
                <li v-for="relation in selectedDetail.relations" :key="`${selectedDetail.key}-${relation.kind}-${relation.description}`">
                  <span class="bazi-relation__kind">{{ relation.kindLabel }}</span>
                  {{ relation.description }}
                </li>
              </ul>
              <p v-else class="bazi-empty">当前预览规则表未检出该柱参与的合冲刑害破等关系。</p>
            </div>
          </template>
          <p v-else class="bazi-empty bazi-empty--spacious">
            点击任一柱的天干、地支或藏干，查看五行阴阳、十神说明与该柱在当前命盘中的关系。
          </p>
        </section>

        <section class="bazi-panel bazi-panel--relations" aria-labelledby="bazi-relations-title">
          <header class="bazi-panel__head">
            <div>
              <p class="eyebrow">干支关系</p>
              <h2 id="bazi-relations-title" class="bazi-panel__title">合 · 冲 · 刑 · 害 · 破</h2>
            </div>
            <Link2 :size="19" :stroke-width="1.7" class="bazi-panel__icon" aria-hidden="true" />
          </header>
          <template v-if="relationGroups.length > 0">
            <div v-for="group in relationGroups" :key="group.label" class="bazi-relation-group">
              <h3 class="bazi-relation-group__title">{{ group.label }} <span>{{ group.items.length }}</span></h3>
              <ul>
                <li v-for="relation in group.items" :key="`${group.label}-${relation.description}`">{{ relation.description }}</li>
              </ul>
            </div>
          </template>
          <p v-else class="bazi-empty bazi-empty--spacious">当前预览规则表未检出合冲刑害破、三合或三会关系。</p>
          <p class="bazi-panel__note">关系按预览规则表扫描四柱干支及藏干；仅展示位置与字符，不对吉凶作判断。</p>
        </section>
      </div>

      <section class="bazi-panel bazi-panel--elements" aria-labelledby="bazi-elements-title">
        <header class="bazi-panel__head">
          <div>
            <p class="eyebrow">五行分布</p>
            <h2 id="bazi-elements-title" class="bazi-panel__title">按天干、地支本气与藏干计数</h2>
          </div>
          <Layers :size="19" :stroke-width="1.7" class="bazi-panel__icon" aria-hidden="true" />
        </header>
        <div class="bazi-element-table">
          <div class="bazi-element-row bazi-element-row--head">
            <span>来源</span>
            <span v-for="key in ELEMENT_ORDER" :key="key">{{ ELEMENT_LABELS[key] }}</span>
          </div>
          <div v-for="group in elementGroups" :key="group.key" class="bazi-element-row">
            <span>{{ group.label }}</span>
            <span v-for="entry in elementEntries(group.counts)" :key="`${group.key}-${entry.key}`" :class="{ 'is-zero': entry.value === 0 }">
              {{ entry.value }}
            </span>
          </div>
        </div>
        <p class="bazi-panel__note">仅作原始计数，不做旺衰、得令、格局、喜用或调候判断；不同流派可能有不同权重与结论。</p>
      </section>

      <section class="bazi-notices" aria-label="预览说明">
        <p v-for="notice in result.notices" :key="notice">
          <Info :size="14" :stroke-width="1.8" aria-hidden="true" />
          <span>{{ notice }}</span>
        </p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.bazi {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  max-width: 1280px;
  margin: 0 auto;
}

.bazi-hero {
  position: relative;
  overflow: hidden;
  border-radius: 22px;
  padding: 30px 32px 28px;
  color: var(--on-dark);
  background:
    radial-gradient(circle at 86% 18%, rgba(197, 160, 104, 0.3), transparent 28%),
    linear-gradient(135deg, var(--ink-950), var(--ink-800) 62%, #213e4f);
  box-shadow: 0 24px 54px -34px rgba(15, 28, 42, 0.7);
}

.bazi-hero__glow {
  position: absolute;
  top: -120px;
  right: 8%;
  width: 300px;
  height: 300px;
  border: 1px solid rgba(223, 195, 147, 0.28);
  border-radius: 50%;
  box-shadow: 0 0 0 38px rgba(223, 195, 147, 0.05), 0 0 0 80px rgba(223, 195, 147, 0.025);
  pointer-events: none;
}

.bazi-hero__body {
  position: relative;
  z-index: 1;
  max-width: 820px;
}

.bazi-hero__kicker {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin: 0;
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--brass-300);
}

.bazi-hero__title {
  margin: 16px 0 0;
  font-family: var(--font-serif);
  font-size: clamp(28px, 4vw, 42px);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: 0.045em;
}

.bazi-hero__lede {
  margin: 14px 0 0;
  max-width: 780px;
  font-size: 14px;
  line-height: 1.9;
  color: var(--on-dark-muted);
}

.bazi-hero__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 18px;
}

.bazi-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid rgba(223, 195, 147, 0.32);
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--brass-200);
  background: rgba(15, 28, 42, 0.28);
}

.bazi-badge--quiet {
  color: var(--on-dark-muted);
  border-color: rgba(245, 239, 226, 0.2);
}

.bazi-form,
.bazi-profile,
.bazi-panel,
.bazi-notices {
  border: 1px solid var(--line);
  border-radius: 18px;
  background: var(--surface-elevated);
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.bazi-form {
  padding: 22px;
}

.bazi-form__head,
.bazi-profile__head,
.bazi-panel__head,
.bazi-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
}

.bazi-form__title,
.bazi-profile__title,
.bazi-panel__title,
.bazi-section-title {
  margin: 5px 0 0;
  font-family: var(--font-serif);
  font-weight: 600;
  color: var(--text-strong);
}

.bazi-form__title {
  font-size: 22px;
}

.bazi-profile__title,
.bazi-section-title {
  font-size: 24px;
}

.bazi-panel__title {
  font-size: 19px;
}

.bazi-form__head-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.bazi-form__icon,
.bazi-panel__icon {
  flex: none;
  margin-top: 4px;
  color: var(--brass-500);
}

.bazi-pill {
  display: inline-flex;
  align-items: center;
  padding: 4px 9px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.bazi-pill--sample {
  color: var(--amber-600);
  border: 1px solid rgba(148, 101, 31, 0.25);
  background: var(--warning-bg);
}

.bazi-form__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px 18px;
  margin-top: 18px;
}

.bazi-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.bazi-field__label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.bazi-required {
  color: var(--cinnabar-600);
}

.bazi-field__optional {
  margin-left: 4px;
  font-weight: 400;
  font-size: 11px;
  color: var(--text-soft);
}

.bazi-input {
  width: 100%;
  min-height: 42px;
  padding: 8px 11px;
  font-size: 14px;
}

.bazi-field__help {
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--text-muted);
}

.bazi-form__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 9px;
  margin-top: 18px;
}

.bazi-submit {
  min-width: 132px;
}

.bazi-form__hint {
  flex: 1;
  min-width: 220px;
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--text-soft);
}

.bazi-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  min-height: 150px;
  padding: 30px;
  border: 1px dashed var(--line-strong);
  border-radius: 18px;
  color: var(--text-muted);
  background: var(--surface-elevated);
}

.bazi-state p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.7;
}

.bazi-state--error {
  border-color: rgba(162, 55, 39, 0.3);
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
}

.bazi-state--error > div {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.bazi-profile {
  padding: 20px 22px;
}

.bazi-profile__tag {
  flex: none;
  padding: 5px 9px;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--text-muted);
  background: var(--surface-sunken);
  white-space: nowrap;
}

.bazi-profile__notice {
  display: flex;
  gap: 8px;
  margin: 12px 0 0;
  padding: 10px 12px;
  border: 1px solid var(--cinnabar-100);
  border-radius: 11px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--cinnabar-800);
  background: var(--cinnabar-50);
}

.bazi-profile__notice svg {
  flex: none;
  margin-top: 2px;
}

.bazi-time-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(215px, 1fr));
  gap: 10px 16px;
  margin: 16px 0 0;
}

.bazi-time-grid > div {
  min-width: 0;
  padding: 9px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--surface-tint);
}

.bazi-time-grid dt,
.bazi-rules dt,
.bazi-pillar__meta dt {
  font-size: 10.5px;
  letter-spacing: 0.05em;
  color: var(--text-soft);
}

.bazi-time-grid dd {
  margin: 3px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--text);
  word-break: break-word;
}

.bazi-rules {
  margin-top: 12px;
  font-size: 12px;
  color: var(--text-muted);
}

.bazi-rules summary {
  cursor: pointer;
  color: var(--ink-600);
  font-weight: 600;
}

.bazi-rules dl {
  display: grid;
  gap: 7px;
  margin: 10px 0 0;
}

.bazi-rules dl > div {
  display: grid;
  grid-template-columns: 92px minmax(0, 1fr);
  gap: 10px;
  align-items: baseline;
}

.bazi-rules dd {
  margin: 0;
  line-height: 1.65;
}

.bazi-chart {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.bazi-section-head {
  padding: 4px 2px 0;
}

.bazi-chart__summary {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 6px 12px;
  padding-top: 20px;
  font-size: 12px;
  color: var(--text-muted);
}

.bazi-chart__summary strong {
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 600;
  color: var(--text-strong);
}

.bazi-pillars {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.bazi-pillar {
  min-width: 0;
  padding: 15px;
  border: 1px solid var(--line);
  border-radius: 16px;
  background: linear-gradient(180deg, var(--surface-elevated), var(--surface-tint));
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.bazi-pillar--day {
  border-color: var(--brass-300);
  box-shadow: 0 0 0 1px rgba(197, 160, 104, 0.26), 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.bazi-pillar__head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.bazi-pillar__label {
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 600;
  color: var(--text-strong);
}

.bazi-pillar__ten-god {
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
  border: 1px solid var(--cinnabar-100);
}

.bazi-glyphs {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  margin-top: 11px;
}

.bazi-glyph {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 7px 4px;
  border: 1px solid transparent;
  border-radius: 12px;
  background: rgba(255, 253, 248, 0.82);
  cursor: pointer;
  transition:
    border-color 0.18s var(--ease),
    background-color 0.18s var(--ease),
    transform 0.18s var(--ease);
}

.bazi-glyph:hover {
  border-color: var(--brass-300);
  transform: translateY(-1px);
}

.bazi-glyph.is-selected {
  border-color: var(--cinnabar-500);
  background: var(--cinnabar-50);
  box-shadow: 0 0 0 3px rgba(184, 69, 47, 0.1);
}

.bazi-glyph__char {
  font-family: var(--font-serif);
  font-size: 36px;
  font-weight: 600;
  line-height: 1.15;
  color: var(--text-strong);
}

.bazi-glyph__meta {
  font-size: 11px;
  color: var(--text-muted);
}

.bazi-hidden-list {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 10px;
}

.bazi-hidden {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 7px;
  border: 1px solid var(--line);
  border-radius: 8px;
  font-size: 11px;
  color: var(--text);
  background: var(--surface-sunken);
  cursor: pointer;
  transition:
    border-color 0.18s var(--ease),
    background-color 0.18s var(--ease);
}

.bazi-hidden:hover {
  border-color: var(--brass-400);
}

.bazi-hidden.is-selected {
  border-color: var(--cinnabar-500);
  background: var(--cinnabar-50);
}

.bazi-hidden__gan {
  font-family: var(--font-serif);
  font-size: 14px;
  font-weight: 600;
  color: var(--text-strong);
}

.bazi-hidden__meta {
  color: var(--text-soft);
  white-space: nowrap;
}

.bazi-hidden__tag {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  font-size: 9.5px;
  font-weight: 700;
  color: #fffaf0;
  background: var(--brass-500);
}

.bazi-pillar__meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 8px;
  margin: 12px 0 0;
  padding-top: 10px;
  border-top: 1px dashed var(--line);
}

.bazi-pillar__meta > div {
  min-width: 0;
}

.bazi-pillar__meta dd {
  margin: 2px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--text);
  word-break: break-word;
}

.bazi-chart__hint {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin: 0;
  padding: 0 2px;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--text-muted);
}

.bazi-chart__hint svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-500);
}

.bazi-detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  gap: 14px;
  align-items: start;
}

.bazi-panel {
  min-width: 0;
  padding: 19px;
}

.bazi-empty {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.75;
  color: var(--text-muted);
}

.bazi-empty--spacious {
  padding: 18px 0 4px;
}

.bazi-panel__note {
  margin: 12px 0 0;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--text-soft);
}

.bazi-term__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-top: 13px;
}

.bazi-term__kind {
  margin: 0;
  font-size: 11.5px;
  color: var(--text-muted);
}

.bazi-term__title {
  margin: 4px 0 0;
  font-family: var(--font-serif);
  font-size: 46px;
  font-weight: 600;
  line-height: 1.05;
  color: var(--text-strong);
}

.bazi-term__badges {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 5px;
}

.bazi-term__badge {
  display: inline-flex;
  padding: 3px 8px;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-size: 11px;
  color: var(--text);
  background: var(--surface-sunken);
}

.bazi-term__badge--ten-god {
  color: var(--cinnabar-700);
  border-color: var(--cinnabar-100);
  background: var(--cinnabar-50);
}

.bazi-term__ten-god {
  margin: 10px 0 0;
  padding: 9px 11px;
  border-left: 2px solid var(--brass-400);
  font-size: 12px;
  line-height: 1.75;
  color: var(--text);
  background: var(--surface-tint);
}

.bazi-term__desc {
  margin: 10px 0 0;
  font-size: 12.5px;
  line-height: 1.75;
  color: var(--text-muted);
}

.bazi-term__subtitle {
  margin: 14px 0 6px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.07em;
  color: var(--text-muted);
}

.bazi-term__hidden ul,
.bazi-term__relations ul,
.bazi-relation-group ul {
  display: flex;
  flex-direction: column;
  gap: 5px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.bazi-term__hidden li {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 12.5px;
  color: var(--text);
}

.bazi-term__hidden li > span {
  font-family: var(--font-serif);
  font-size: 17px;
  font-weight: 600;
  color: var(--text-strong);
}

.bazi-term__hidden small {
  font-size: 11.5px;
  color: var(--text-muted);
}

.bazi-term__relations li,
.bazi-relation-group li {
  font-size: 12px;
  line-height: 1.7;
  color: var(--text);
}

.bazi-relation__kind {
  display: inline-flex;
  margin-right: 2px;
  padding: 1px 6px;
  border-radius: 6px;
  font-size: 10.5px;
  font-weight: 600;
  color: var(--amber-600);
  background: var(--warning-bg);
}

.bazi-relation-group + .bazi-relation-group {
  margin-top: 12px;
}

.bazi-relation-group__title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 6px;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.05em;
  color: var(--text-muted);
}

.bazi-relation-group__title span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
}

.bazi-panel--elements {
  padding: 19px;
}

.bazi-element-table {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  overflow: hidden;
  background: var(--surface-elevated);
}

.bazi-element-row {
  display: grid;
  grid-template-columns: 110px repeat(5, minmax(0, 1fr));
  gap: 8px;
  align-items: center;
  padding: 8px 11px;
  border-bottom: 1px solid var(--line);
  font-size: 12.5px;
  color: var(--text);
}

.bazi-element-row:last-child {
  border-bottom: 0;
  font-weight: 600;
  color: var(--text-strong);
  background: var(--surface-tint);
}

.bazi-element-row--head {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
  color: var(--text-muted);
  background: var(--surface-sunken);
}

.bazi-element-row > span:not(:first-child) {
  text-align: center;
  font-family: var(--font-mono);
}

.bazi-element-row .is-zero {
  color: var(--text-soft);
}

.bazi-notices {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 14px 17px;
  color: var(--text-muted);
  background: var(--surface-tint);
}

.bazi-notices p {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin: 0;
  font-size: 11.5px;
  line-height: 1.75;
}

.bazi-notices svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-500);
}

@media (max-width: 1120px) {
  .bazi-pillars {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .bazi-form__grid {
    grid-template-columns: 1fr;
  }

  .bazi-detail-grid {
    grid-template-columns: 1fr;
  }

  .bazi-section-head {
    flex-direction: column;
    gap: 0;
  }

  .bazi-chart__summary {
    justify-content: flex-start;
    padding-top: 8px;
  }
}

@media (max-width: 640px) {
  .bazi {
    gap: 14px;
  }

  .bazi-hero {
    padding: 24px 20px;
    border-radius: 18px;
  }

  .bazi-form,
  .bazi-profile,
  .bazi-panel,
  .bazi-notices {
    padding: 16px;
    border-radius: 14px;
  }

  .bazi-form__head,
  .bazi-profile__head,
  .bazi-panel__head {
    flex-direction: column;
    gap: 8px;
  }

  .bazi-profile__tag {
    white-space: normal;
  }

  .bazi-pillars {
    grid-template-columns: 1fr;
  }

  .bazi-element-row {
    grid-template-columns: 80px repeat(5, minmax(0, 1fr));
    padding: 7px 8px;
    font-size: 12px;
  }

  .bazi-term__title {
    font-size: 40px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .bazi-glyph,
  .bazi-hidden {
    transition: none;
  }

  .bazi-glyph:hover {
    transform: none;
  }
}
</style>
