<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  Clock3,
  Compass,
  Info,
  LoaderCircle,
  Moon,
  RefreshCw,
  Sparkles,
  Star,
} from 'lucide-vue-next'

import { fetchAlmanacDay, type AlmanacDay, type AlmanacDayResponse } from '@/api/almanac'
import { getErrorMessage } from '@/lib/errors'
import {
  ALMANAC_MAX_DATE,
  ALMANAC_MIN_DATE,
  clampIsoDate,
  formatGregorianDate,
  hourDetail,
  isIsoDate,
  lunarDateLabel,
  pengTabooLines,
  shiftIsoDate,
  todayIsoDate,
  weekdayLabel,
} from '@/lib/almanac'

const today = todayIsoDate()
const date = ref(today)
const data = ref<AlmanacDayResponse | null>(null)
const loading = ref(true)
const error = ref('')
let requestSeq = 0

const almanac = computed<AlmanacDay | null>(() => data.value?.almanac ?? null)
const atMin = computed(() => date.value <= ALMANAC_MIN_DATE)
const atMax = computed(() => date.value >= ALMANAC_MAX_DATE)
const selectedGregorian = computed(() => formatGregorianDate(data.value?.date ?? date.value))
const selectedWeekday = computed(() => data.value?.almanac?.weekDay ?? weekdayLabel(data.value?.date ?? date.value))
const calendarLunar = computed(() => {
  const calendar = data.value?.calendar
  if (calendar === undefined) {
    return ''
  }
  return lunarDateLabel({
    year: calendar.lunarDate.year,
    yearGanzhi: calendar.ganZhi.year,
    month: calendar.lunarDate.month,
    day: calendar.lunarDate.day,
    isLeapMonth: calendar.lunarDate.isLeapMonth,
  })
})
const luckyDirections = computed<[string, string][]>(() =>
  almanac.value === null ? [] : Object.entries(almanac.value.luckyDirection),
)
const pengLines = computed(() => (almanac.value === null ? [] : pengTabooLines(almanac.value.pengTaboo)))
const todayLevelText = computed(() => {
  const value = almanac.value?.todayLevelName.trim() ?? ''
  if (value === '' || value === '无') {
    return '数据源未给出日级说明（标记为“无”）。'
  }
  return value
})
const sourceUrl = computed(() => {
  const url = data.value?.source.url ?? ''
  return /^https?:\/\//.test(url) ? url : ''
})
const commitShort = computed(() => (data.value?.source.commit ?? '').slice(0, 7))

async function loadDay(target: string): Promise<void> {
  const seq = ++requestSeq
  loading.value = true
  error.value = ''
  data.value = null
  try {
    const payload = await fetchAlmanacDay(target)
    if (seq !== requestSeq) {
      return
    }
    data.value = payload
  } catch (cause) {
    if (seq !== requestSeq) {
      return
    }
    error.value = getErrorMessage(cause, '黄历数据加载失败，请稍后重试。')
  } finally {
    if (seq === requestSeq) {
      loading.value = false
    }
  }
}

function applyDate(next: string): void {
  const normalized = clampIsoDate(next)
  if (normalized === date.value) {
    return
  }
  date.value = normalized
  void loadDay(normalized)
}

function goPrevious(): void {
  if (atMin.value) {
    return
  }
  applyDate(shiftIsoDate(date.value, -1))
}

function goNext(): void {
  if (atMax.value) {
    return
  }
  applyDate(shiftIsoDate(date.value, 1))
}

function goToday(): void {
  const next = clampIsoDate(today)
  if (next === date.value) {
    if (data.value === null && !loading.value) {
      void loadDay(next)
    }
    return
  }
  date.value = next
  void loadDay(next)
}

function onDateInput(event: Event): void {
  const input = event.target as HTMLInputElement
  if (!isIsoDate(input.value)) {
    input.value = date.value
    return
  }
  const next = clampIsoDate(input.value)
  input.value = next
  applyDate(next)
}

function retryLoad(): void {
  void loadDay(date.value)
}

function joinOrDash(values: string[]): string {
  return values.length === 0 ? '—' : values.join('、')
}

onMounted(() => {
  void loadDay(date.value)
})

onBeforeUnmount(() => {
  requestSeq += 1
})
</script>

<template>
  <div class="almanac">
    <section class="almanac-hero" aria-labelledby="almanac-title">
      <div class="almanac-hero__glow" aria-hidden="true"></div>
      <div class="almanac-hero__body">
        <p class="almanac-hero__kicker">
          <Sparkles :size="14" :stroke-width="1.8" aria-hidden="true" />
          功能预览 · 每日黄历
        </p>
        <h1 id="almanac-title" class="almanac-hero__title">先看历法，再查黄历参考</h1>
        <p class="almanac-hero__lede">
          选择任意一天，查看 R1 历法底座给出的农历、年柱、月柱与日柱；2025–2026 年另附
          LunarData 黄历参考，包括宜忌、冲煞、神煞与吉时。黄历字段未经领域审核，只作功能预览，
          不构成择日或吉凶保证。
        </p>
        <div class="almanac-hero__badges">
          <span class="almanac-badge">参考数据</span>
          <span class="almanac-badge">未经领域审核</span>
          <span class="almanac-badge almanac-badge--quiet">不作择日建议</span>
        </div>
      </div>
    </section>

    <section class="almanac-datebar" aria-label="选择查询日期">
      <div class="almanac-datebar__controls">
        <button
          type="button"
          class="btn btn--secondary almanac-icon-btn"
          :disabled="atMin"
          aria-label="前一日"
          title="前一日"
          @click="goPrevious"
        >
          <ChevronLeft :size="18" :stroke-width="2" aria-hidden="true" />
        </button>
        <label class="almanac-datefield" for="almanac-date">
          <span class="almanac-datefield__label">查看日期</span>
          <input
            id="almanac-date"
            class="input almanac-datefield__input"
            type="date"
            :value="date"
            :min="ALMANAC_MIN_DATE"
            :max="ALMANAC_MAX_DATE"
            @change="onDateInput"
          />
        </label>
        <button
          type="button"
          class="btn btn--secondary almanac-icon-btn"
          :disabled="atMax"
          aria-label="后一日"
          title="后一日"
          @click="goNext"
        >
          <ChevronRight :size="18" :stroke-width="2" aria-hidden="true" />
        </button>
        <button type="button" class="btn btn--secondary almanac-today-btn" @click="goToday">
          <CalendarDays :size="15" :stroke-width="1.9" aria-hidden="true" />今日
        </button>
      </div>
      <p class="almanac-datebar__hint">
        R1 历法支持 1900-01-01 至 2100-12-31。
        <template v-if="data">
          黄历参考覆盖 {{ data.range.from }} 至 {{ data.range.to }}（{{ data.range.days }} 天）。
        </template>
        <template v-else>黄历参考覆盖范围加载后显示。</template>
      </p>
    </section>

    <div v-if="loading" class="almanac-state" role="status" aria-live="polite">
      <LoaderCircle :size="22" class="spin" aria-hidden="true" />
      <p>正在读取 {{ formatGregorianDate(date) }} 的历法与黄历参考…</p>
    </div>

    <div v-else-if="error" class="almanac-state almanac-state--error" role="alert">
      <CircleAlert :size="22" aria-hidden="true" />
      <div>
        <p>{{ error }}</p>
        <button type="button" class="btn btn--secondary btn--sm" @click="retryLoad">
          <RefreshCw :size="14" :stroke-width="1.8" aria-hidden="true" />重试
        </button>
      </div>
    </div>

    <template v-else-if="data">
      <section class="almanac-day" aria-labelledby="almanac-day-title">
        <header class="almanac-day__head">
          <div>
            <p class="eyebrow">所选日期 · R1 历法基础</p>
            <h2 id="almanac-day-title" class="almanac-day__date">{{ selectedGregorian }}</h2>
            <p class="almanac-day__weekday">{{ selectedWeekday }}</p>
          </div>
          <span
            class="almanac-status"
            :class="data.available ? 'almanac-status--ready' : 'almanac-status--calendar'"
          >
            {{ data.available ? '黄历参考可用' : '仅 R1 历法' }}
          </span>
        </header>

        <dl class="almanac-day__facts">
          <div>
            <dt>农历</dt>
            <dd>{{ calendarLunar }}</dd>
          </div>
          <div>
            <dt>年柱</dt>
            <dd>{{ data.calendar.ganZhi.year }}</dd>
          </div>
          <div>
            <dt>月柱</dt>
            <dd>{{ data.calendar.ganZhi.month }}</dd>
          </div>
          <div>
            <dt>日柱</dt>
            <dd>{{ data.calendar.ganZhi.day }}</dd>
          </div>
          <div v-if="almanac">
            <dt>节气</dt>
            <dd>{{ almanac.solarTerm.name }}</dd>
          </div>
          <div v-if="almanac">
            <dt>生肖</dt>
            <dd>{{ almanac.lunar.zodiac }}</dd>
          </div>
        </dl>

        <p class="almanac-day__notice">
          <Info :size="14" :stroke-width="1.8" aria-hidden="true" />
          <span>{{ data.calendarNotice }}</span>
        </p>
        <ul v-if="data.calendar.warnings.length > 0" class="almanac-warnings">
          <li v-for="warning in data.calendar.warnings" :key="warning">{{ warning }}</li>
        </ul>
      </section>

      <section v-if="!data.available" class="almanac-unavailable" aria-labelledby="almanac-unavailable-title">
        <Info :size="20" :stroke-width="1.8" aria-hidden="true" />
        <div>
          <h2 id="almanac-unavailable-title">该日期仅有 R1 历法基础</h2>
          <p>{{ data.unavailableReason || '该日期不在当前黄历参考范围内，仅显示 R1 历法基础。' }}</p>
        </div>
      </section>

      <section v-if="almanac" class="almanac-reference" aria-labelledby="almanac-reference-title">
        <header class="almanac-reference__head">
          <div>
            <p class="eyebrow">黄历参考 · 未审核</p>
            <h2 id="almanac-reference-title" class="almanac-section-title">当日黄历参考</h2>
          </div>
          <span class="almanac-warning-pill">
            <CircleAlert :size="13" :stroke-width="1.9" aria-hidden="true" />
            仅供功能预览，不作择日建议
          </span>
        </header>

        <div class="almanac-cards">
          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">值神 · 十二建除</span>
              <Star :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <p class="almanac-card__value">{{ almanac.twelveOfficer.god }}</p>
            <p class="almanac-card__sub">
              建除十二神：{{ almanac.twelveOfficer.name }} · {{ almanac.twelveOfficer.isYellowRoad ? '黄道日' : '非黄道日' }}
            </p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">冲煞</span>
            </header>
            <p class="almanac-card__value">冲{{ almanac.zodiacClash }}</p>
            <p class="almanac-card__sub">{{ almanac.clashDetail }} · 煞{{ almanac.clashDirection }}</p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">节气</span>
            </header>
            <p class="almanac-card__value">{{ almanac.solarTerm.name }}</p>
            <p class="almanac-card__sub">下一节气：{{ almanac.solarTerm.nextName }} · {{ almanac.solarTerm.nextDate }}</p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">日柱纳音</span>
            </header>
            <p class="almanac-card__value">{{ almanac.dayGanzhi.nayin }}</p>
            <p class="almanac-card__sub">日柱 {{ almanac.dayGanzhi.full }} · 月柱 {{ almanac.monthGanzhi.full }}</p>
          </article>
        </div>

        <div class="almanac-grid">
          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">宜 / 忌</span>
              <Sparkles :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <div class="almanac-yiji">
              <div>
                <h3 class="almanac-subtitle almanac-subtitle--good">宜</h3>
                <ul v-if="almanac.auspicious.length > 0" class="almanac-chip-list">
                  <li v-for="item in almanac.auspicious" :key="item" class="almanac-chip almanac-chip--good">{{ item }}</li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
              <div>
                <h3 class="almanac-subtitle almanac-subtitle--bad">忌</h3>
                <ul v-if="almanac.inauspicious.length > 0" class="almanac-chip-list">
                  <li v-for="item in almanac.inauspicious" :key="item" class="almanac-chip almanac-chip--bad">{{ item }}</li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
            </div>
            <p class="almanac-card__note">宜忌列表照录数据源，未经领域审核；出现“诸事不宜”时按原文展示。</p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">吉神 / 凶神</span>
              <Star :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <div class="almanac-split">
              <div>
                <h3 class="almanac-subtitle">吉神</h3>
                <ul v-if="almanac.goodGods.length > 0" class="almanac-chip-list">
                  <li v-for="item in almanac.goodGods" :key="item" class="almanac-chip almanac-chip--neutral">{{ item }}</li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
              <div>
                <h3 class="almanac-subtitle">凶神</h3>
                <ul v-if="almanac.badGods.length > 0" class="almanac-chip-list">
                  <li v-for="item in almanac.badGods" :key="item" class="almanac-chip almanac-chip--neutral">{{ item }}</li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
            </div>
            <p class="almanac-card__note">神煞名称与分类照录数据源，不代表本平台对吉凶的结论。</p>
          </article>
        </div>

        <div class="almanac-grid">
          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">吉时 / 凶时</span>
              <Clock3 :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <div class="almanac-split">
              <div>
                <h3 class="almanac-subtitle almanac-subtitle--good">吉时</h3>
                <ul v-if="almanac.auspiciousHours.length > 0" class="almanac-chip-list">
                  <li v-for="hour in almanac.auspiciousHours" :key="hour" class="almanac-chip almanac-chip--good">
                    {{ hourDetail(hour, almanac.hourGanzhi) }}
                  </li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
              <div>
                <h3 class="almanac-subtitle almanac-subtitle--bad">凶时</h3>
                <ul v-if="almanac.inauspiciousHours.length > 0" class="almanac-chip-list">
                  <li v-for="hour in almanac.inauspiciousHours" :key="hour" class="almanac-chip almanac-chip--bad">
                    {{ hourDetail(hour, almanac.hourGanzhi) }}
                  </li>
                </ul>
                <p v-else class="almanac-empty">未提供</p>
              </div>
            </div>
            <p class="almanac-card__note">时辰吉凶与交节边界未经领域审核，此处只照录数据源给出的时辰与对应干支。</p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">吉方参考</span>
              <Compass :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <dl v-if="luckyDirections.length > 0" class="almanac-directions">
              <div v-for="item in luckyDirections" :key="item[0]">
                <dt>{{ item[0] }}</dt>
                <dd>{{ item[1] }}</dd>
              </div>
            </dl>
            <p v-else class="almanac-empty">未提供</p>
            <p class="almanac-card__note">方位名称与结果照录数据源，未经审核，不作择日建议。</p>
          </article>
        </div>

        <div class="almanac-grid">
          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">彭祖百忌</span>
              <Info :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <ul v-if="pengLines.length > 0" class="almanac-peng">
              <li v-for="line in pengLines" :key="line">{{ line }}</li>
            </ul>
            <p v-else class="almanac-empty">未提供</p>
            <p class="almanac-card__note">上游原文使用繁体，本页数据经 OpenCC 转为简体。</p>
          </article>

          <article class="almanac-card">
            <header class="almanac-card__head">
              <span class="almanac-card__label">更多参考</span>
              <Moon :size="16" :stroke-width="1.7" aria-hidden="true" />
            </header>
            <dl class="almanac-more">
              <div>
                <dt>月相</dt>
                <dd>
                  {{ almanac.moonPhase.name }}
                  <template v-if="almanac.moonPhase.desc"> · {{ almanac.moonPhase.desc }}</template>
                </dd>
              </div>
              <div>
                <dt>星宿</dt>
                <dd>{{ almanac.twentyEightMansion || '—' }}</dd>
              </div>
              <div>
                <dt>胎神</dt>
                <dd>{{ almanac.fetalGod || '—' }}</dd>
              </div>
              <div>
                <dt>季节</dt>
                <dd>{{ almanac.season || '—' }}</dd>
              </div>
              <div>
                <dt>西座</dt>
                <dd>{{ almanac.westernZodiac || '—' }}</dd>
              </div>
              <div>
                <dt>幸运色</dt>
                <dd>{{ joinOrDash(almanac.luckyColors) }}</dd>
              </div>
              <div>
                <dt>不宜色</dt>
                <dd>{{ joinOrDash(almanac.unluckyColors) }}</dd>
              </div>
              <div>
                <dt>幸运数字</dt>
                <dd>{{ joinOrDash(almanac.luckyNumbers) }}</dd>
              </div>
              <div>
                <dt>不宜数字</dt>
                <dd>{{ joinOrDash(almanac.unluckyNumbers) }}</dd>
              </div>
              <div class="almanac-more__wide">
                <dt>日级参考</dt>
                <dd>{{ todayLevelText }}</dd>
              </div>
            </dl>
          </article>
        </div>
      </section>

      <footer class="almanac-source" aria-label="数据来源与说明">
        <div class="almanac-source__main">
          <p class="eyebrow eyebrow--plain">数据来源与边界</p>
          <p class="almanac-source__notice">{{ data.notice }}</p>
        </div>
        <dl class="almanac-source__meta">
          <div>
            <dt>参考数据</dt>
            <dd>
              <a v-if="sourceUrl" :href="sourceUrl" target="_blank" rel="noopener noreferrer">{{ data.source.name }}</a>
              <template v-else>{{ data.source.name }}</template>
              · {{ data.source.license }}
            </dd>
          </div>
          <div>
            <dt>数据提交</dt>
            <dd>{{ commitShort }}<template v-if="data.source.conversion"> · {{ data.source.conversion }}</template></dd>
          </div>
          <div>
            <dt>参考范围</dt>
            <dd>{{ data.range.from }} 至 {{ data.range.to }}（{{ data.range.days }} 天）</dd>
          </div>
          <div>
            <dt>接口版本</dt>
            <dd>{{ data.schemaVersion }}</dd>
          </div>
        </dl>
        <p class="almanac-source__disclaimer">
          <Info :size="14" :stroke-width="1.8" aria-hidden="true" />
          <span>
            本页仅用于功能预览与历法参考，不构成择日、医疗、法律或投资建议。黄历宜忌、神煞、冲煞与吉时均未经领域审核，
            不保证完整、准确或适用于个人情况；2025–2026 以外的日期只展示 R1 历法基础。
          </span>
        </p>
      </footer>
    </template>
  </div>
</template>

<style scoped>
.almanac {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
}

.almanac-hero {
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

.almanac-hero__glow {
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

.almanac-hero__body {
  position: relative;
  z-index: 1;
  max-width: 780px;
}

.almanac-hero__kicker {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin: 0;
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--brass-300);
}

.almanac-hero__title {
  margin: 16px 0 0;
  font-family: var(--font-serif);
  font-size: clamp(28px, 4vw, 42px);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: 0.045em;
}

.almanac-hero__lede {
  margin: 14px 0 0;
  max-width: 740px;
  font-size: 14px;
  line-height: 1.9;
  color: var(--on-dark-muted);
}

.almanac-hero__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 18px;
}

.almanac-badge {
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

.almanac-badge--quiet {
  color: var(--on-dark-muted);
  border-color: rgba(245, 239, 226, 0.2);
}

.almanac-datebar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
  padding: 14px 18px;
  border: 1px solid var(--line);
  border-radius: 18px;
  background: var(--surface-elevated);
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.almanac-datebar__controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.almanac-icon-btn {
  width: 42px;
  height: 42px;
  padding: 0;
}

.almanac-datefield {
  display: flex;
  align-items: center;
  gap: 8px;
}

.almanac-datefield__label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
  white-space: nowrap;
}

.almanac-datefield__input {
  width: 166px;
  min-height: 42px;
  padding: 8px 10px;
  font-size: 14px;
}

.almanac-today-btn {
  min-height: 42px;
  padding: 8px 13px;
  font-size: 13px;
}

.almanac-datebar__hint {
  flex: 1;
  min-width: 220px;
  margin: 0;
  font-size: 12px;
  line-height: 1.65;
  color: var(--text-muted);
}

.almanac-state {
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

.almanac-state p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.7;
}

.almanac-state--error {
  border-color: rgba(162, 55, 39, 0.3);
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
}

.almanac-state--error > div {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.almanac-day {
  padding: 24px;
  border: 1px solid var(--line);
  border-radius: 20px;
  background: linear-gradient(180deg, var(--surface-elevated), var(--surface-tint));
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.almanac-day__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.almanac-day__date {
  margin: 7px 0 0;
  font-family: var(--font-serif);
  font-size: clamp(28px, 3.4vw, 36px);
  font-weight: 600;
  line-height: 1.25;
  letter-spacing: 0.03em;
  color: var(--text-strong);
}

.almanac-day__weekday {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--text-muted);
}

.almanac-status {
  flex: none;
  padding: 5px 11px;
  border: 1px solid var(--line);
  border-radius: 999px;
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.almanac-status--ready {
  color: var(--moss-600);
  border-color: rgba(47, 102, 83, 0.22);
  background: var(--moss-100);
}

.almanac-status--calendar {
  color: var(--amber-600);
  border-color: rgba(148, 101, 31, 0.25);
  background: var(--warning-bg);
}

.almanac-day__facts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(145px, 1fr));
  gap: 10px;
  margin: 20px 0 0;
}

.almanac-day__facts > div {
  padding: 11px 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(255, 253, 248, 0.76);
}

.almanac-day__facts dt {
  font-size: 11px;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.almanac-day__facts dd {
  margin: 4px 0 0;
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--text-strong);
}

.almanac-day__notice {
  display: flex;
  gap: 8px;
  margin: 14px 0 0;
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-muted);
}

.almanac-day__notice svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-500);
}

.almanac-warnings {
  margin: 10px 0 0;
  padding-left: 20px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--amber-600);
}

.almanac-unavailable {
  display: flex;
  gap: 12px;
  padding: 17px 20px;
  border: 1px solid rgba(148, 101, 31, 0.28);
  border-radius: 16px;
  color: var(--amber-600);
  background: var(--warning-bg);
}

.almanac-unavailable > svg {
  flex: none;
  margin-top: 2px;
}

.almanac-unavailable h2 {
  margin: 0;
  font-family: var(--font-serif);
  font-size: 18px;
  font-weight: 600;
  color: var(--text-strong);
}

.almanac-unavailable p {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.75;
  color: var(--text);
}

.almanac-reference {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.almanac-reference__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 10px;
  padding: 4px 2px 0;
}

.almanac-section-title {
  margin: 5px 0 0;
  font-family: var(--font-serif);
  font-size: 24px;
  font-weight: 600;
  letter-spacing: 0.03em;
  color: var(--text-strong);
}

.almanac-warning-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border: 1px solid var(--cinnabar-100);
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--cinnabar-700);
  background: var(--cinnabar-50);
}

.almanac-cards {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.almanac-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  align-items: start;
}

.almanac-card {
  min-width: 0;
  padding: 18px;
  border: 1px solid var(--line);
  border-radius: 16px;
  background: var(--surface-elevated);
  box-shadow: 0 18px 40px -34px rgba(15, 28, 42, 0.45);
}

.almanac-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
  color: var(--brass-500);
}

.almanac-card__label {
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.09em;
  color: var(--text-muted);
}

.almanac-card__value {
  margin: 0;
  font-family: var(--font-serif);
  font-size: 26px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--text-strong);
}

.almanac-card__sub {
  margin: 8px 0 0;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--text-muted);
}

.almanac-card__note {
  margin: 12px 0 0;
  font-size: 11.5px;
  line-height: 1.7;
  color: var(--text-soft);
}

.almanac-yiji,
.almanac-split {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.almanac-subtitle {
  margin: 0 0 8px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}

.almanac-subtitle--good {
  color: var(--moss-600);
}

.almanac-subtitle--bad {
  color: var(--cinnabar-700);
}

.almanac-chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.almanac-chip {
  padding: 3px 8px;
  border: 1px solid transparent;
  border-radius: 7px;
  font-size: 12px;
  line-height: 1.55;
}

.almanac-chip--good {
  color: var(--moss-600);
  border-color: rgba(47, 102, 83, 0.14);
  background: var(--moss-100);
}

.almanac-chip--bad {
  color: var(--cinnabar-700);
  border-color: var(--cinnabar-100);
  background: var(--cinnabar-50);
}

.almanac-chip--neutral {
  color: var(--text);
  border-color: var(--line);
  background: var(--surface-sunken);
}

.almanac-empty {
  margin: 0;
  font-size: 12px;
  color: var(--text-soft);
}

.almanac-directions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  margin: 0;
}

.almanac-directions > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  background: var(--surface-sunken);
}

.almanac-directions dt {
  font-size: 11.5px;
  color: var(--text-soft);
}

.almanac-directions dd {
  margin: 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-strong);
}

.almanac-peng {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.almanac-peng li {
  padding-left: 12px;
  border-left: 2px solid var(--brass-300);
  font-family: var(--font-kai);
  font-size: 16px;
  line-height: 1.8;
  color: var(--text-strong);
}

.almanac-more {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px 18px;
  margin: 0;
}

.almanac-more > div {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding-bottom: 6px;
  border-bottom: 1px dashed var(--line);
}

.almanac-more dt {
  flex: none;
  width: 62px;
  font-size: 11.5px;
  color: var(--text-soft);
}

.almanac-more dd {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--text);
}

.almanac-more__wide {
  grid-column: 1 / -1;
}

.almanac-source {
  padding: 18px 20px;
  border: 1px solid var(--line);
  border-radius: 16px;
  background: var(--surface-tint);
}

.almanac-source__main {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.almanac-source__notice {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.8;
  color: var(--text);
}

.almanac-source__meta {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 10px 18px;
  margin: 16px 0 0;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.almanac-source__meta dt {
  font-size: 11px;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.almanac-source__meta dd {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.65;
  color: var(--text);
  word-break: break-word;
}

.almanac-source__meta a {
  color: var(--cinnabar-700);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.almanac-source__disclaimer {
  display: flex;
  gap: 8px;
  margin: 14px 0 0;
  padding-top: 13px;
  border-top: 1px dashed var(--line);
  font-size: 11.5px;
  line-height: 1.75;
  color: var(--text-muted);
}

.almanac-source__disclaimer svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-500);
}

@media (max-width: 1080px) {
  .almanac-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 880px) {
  .almanac-grid {
    grid-template-columns: 1fr;
  }

  .almanac-day__head {
    flex-direction: column;
    align-items: flex-start;
  }
}

@media (max-width: 640px) {
  .almanac {
    gap: 14px;
  }

  .almanac-hero {
    padding: 24px 20px;
    border-radius: 18px;
  }

  .almanac-datebar {
    padding: 12px 14px;
    border-radius: 16px;
  }

  .almanac-datefield {
    flex: 1 1 100%;
    order: 3;
  }

  .almanac-datefield__input {
    flex: 1;
    width: auto;
    min-width: 0;
  }

  .almanac-today-btn {
    flex: 1;
  }

  .almanac-datebar__hint {
    min-width: 0;
  }

  .almanac-cards {
    grid-template-columns: 1fr;
  }

  .almanac-yiji,
  .almanac-split,
  .almanac-more {
    grid-template-columns: 1fr;
  }

  .almanac-more__wide {
    grid-column: auto;
  }

  .almanac-day,
  .almanac-card,
  .almanac-source {
    padding: 16px;
    border-radius: 14px;
  }

  .almanac-section-title {
    font-size: 21px;
  }

  .almanac-card__value {
    font-size: 23px;
  }

  .almanac-source__meta {
    grid-template-columns: 1fr;
  }
}
</style>
