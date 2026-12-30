<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { BirthInfoPayload, CalendarConversion, TimeAccuracy } from '@mingli/contracts'
import {
  CalendarSearch,
  Check,
  Clock3,
  LoaderCircle,
  MapPin,
  TriangleAlert,
} from 'lucide-vue-next'

import { previewCalendar } from '@/api/profiles'
import { getErrorMessage, getRequestId } from '@/lib/errors'
import {
  ACCURACY_HINTS,
  birthDraftFromPayload,
  calendarTypeOptions,
  commonTimezones,
  createBirthDraft,
  emptyBirthErrors,
  shichenOptions,
  timeAccuracyOptions,
  validateBirthCalendar,
  validateBirthForm,
  type BirthDraft,
  type BirthFieldKey,
} from '@/lib/profileValidation'
import {
  formatGregorianDate,
  formatJulianDay,
  formatLunarDate,
  formatTimeSummary,
  formatUtcOffset,
} from '@/lib/profileFormat'

const props = withDefaults(
  defineProps<{
    initial?: BirthInfoPayload | null
    submitLabel?: string
    busy?: boolean
    serverError?: string
    serverRequestId?: string
    showProfileMeta?: boolean
  }>(),
  {
    initial: null,
    submitLabel: '保存出生信息',
    busy: false,
    serverError: '',
    serverRequestId: '',
    showProfileMeta: false,
  },
)

const emit = defineEmits<{
  submit: [payload: BirthInfoPayload]
}>()

const draft = reactive<BirthDraft>(
  props.initial ? birthDraftFromPayload(props.initial) : createBirthDraft(),
)
const errors = ref(emptyBirthErrors())
const submittedOnce = ref(false)
const preview = ref<CalendarConversion | null>(null)
const previewError = ref('')
const previewRequestId = ref('')
const previewBusy = ref(false)

const needsClock = computed(() => draft.timeAccuracy === 'exact' || draft.timeAccuracy === 'approximate')
const needsRange = computed(() => draft.timeAccuracy === 'range')
const needsShichen = computed(() => draft.timeAccuracy === 'shichen')
const timeLabel = computed(() => (draft.timeAccuracy === 'exact' ? '出生时间' : '约数时间'))
const accuracyHint = computed(() => ACCURACY_HINTS[draft.timeAccuracy])

function fillFromInitial(value: BirthInfoPayload | null): void {
  Object.assign(draft, value ? birthDraftFromPayload(value) : createBirthDraft())
  errors.value = emptyBirthErrors()
  submittedOnce.value = false
  preview.value = null
  previewError.value = ''
  previewRequestId.value = ''
}

watch(
  () => props.initial,
  (value) => fillFromInitial(value),
)

watch(
  draft,
  () => {
    preview.value = null
    previewError.value = ''
    previewRequestId.value = ''
    if (submittedOnce.value) {
      errors.value = validateBirthForm(draft).errors
    }
  },
  { deep: true },
)

function onCalendarTypeChange(): void {
  if (draft.calendarType !== 'lunar') {
    draft.isLeapMonth = false
  }
}

function onAccuracyChange(): void {
  if (draft.timeAccuracy === 'exact' || draft.timeAccuracy === 'approximate') {
    draft.rangeStart = ''
    draft.rangeEnd = ''
    draft.shichen = ''
  } else if (draft.timeAccuracy === 'range') {
    draft.time = ''
    draft.shichen = ''
  } else if (draft.timeAccuracy === 'shichen') {
    draft.time = ''
    draft.rangeStart = ''
    draft.rangeEnd = ''
  } else {
    draft.time = ''
    draft.rangeStart = ''
    draft.rangeEnd = ''
    draft.shichen = ''
  }
}

function fieldError(key: BirthFieldKey): string {
  return errors.value[key]
}

function invalid(key: BirthFieldKey): boolean {
  return errors.value[key] !== ''
}

async function runPreview(): Promise<void> {
  const result = validateBirthCalendar(draft)
  errors.value = result.errors
  preview.value = null
  previewError.value = ''
  previewRequestId.value = ''
  if (!result.ok || result.input === null) {
    return
  }
  previewBusy.value = true
  try {
    preview.value = await previewCalendar(result.input)
  } catch (error) {
    previewError.value = getErrorMessage(error, '历法预览失败，请稍后重试。')
    previewRequestId.value = getRequestId(error)
  } finally {
    previewBusy.value = false
  }
}

function submit(): void {
  const result = validateBirthForm(draft)
  errors.value = result.errors
  submittedOnce.value = true
  if (!result.ok || result.payload === null) {
    return
  }
  emit('submit', result.payload)
}

function ganZhiText(item: CalendarConversion): string {
  const parts = [`年柱 ${item.ganZhi.year}`, `月柱 ${item.ganZhi.month}`, `日柱 ${item.ganZhi.day}`]
  if (item.ganZhi.time) {
    parts.push(`时柱 ${item.ganZhi.time}`)
  }
  return parts.join(' · ')
}

function accuracyLabel(value: TimeAccuracy): string {
  return timeAccuracyOptions.find((option) => option.value === value)?.label ?? value
}
</script>

<template>
  <form class="birth-form" novalidate @submit.prevent="submit">
    <div v-if="props.serverError" class="alert alert--error" role="alert">
      <TriangleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
      <div class="alert__body">
        <strong>保存未完成：</strong>{{ props.serverError }}
        <span v-if="props.serverRequestId" class="alert__meta">请求编号 <code>{{ props.serverRequestId }}</code></span>
      </div>
    </div>

    <section v-if="props.showProfileMeta" class="form-section" aria-labelledby="birth-meta-title">
      <header class="form-section__head">
        <span class="form-section__num" aria-hidden="true">00</span>
        <div>
          <h2 id="birth-meta-title" class="form-section__title">档案识别信息</h2>
          <p class="form-section__desc">创建档案时一起保存；之后只修改这些识别信息，不覆盖出生信息版本。</p>
        </div>
      </header>
      <slot name="meta" />
    </section>

    <section class="form-section" aria-labelledby="birth-calendar-title">
      <header class="form-section__head">
        <span class="form-section__num" aria-hidden="true">01</span>
        <div>
          <h2 id="birth-calendar-title" class="form-section__title">历法与时点</h2>
          <p class="form-section__desc">日期、历法类型和时间准确度均按原始资料记录；不知道时刻时，不用默认时间补齐。</p>
        </div>
      </header>

      <div class="form-grid">
        <div class="field form-grid__full">
          <span class="field__label">历法类型 <span class="field__required" aria-hidden="true">*</span></span>
          <div class="segmented" role="radiogroup" aria-label="历法类型">
            <button
              v-for="option in calendarTypeOptions"
              :key="option.value"
              type="button"
              role="radio"
              class="segmented__item"
              :class="{ 'is-selected': draft.calendarType === option.value }"
              :aria-checked="draft.calendarType === option.value"
              @click="draft.calendarType = option.value; onCalendarTypeChange()"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="field form-grid__date">
          <label class="field__label" for="birth-year">
            出生年份 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="birth-year"
            v-model="draft.year"
            class="input"
            type="text"
            inputmode="numeric"
            placeholder="例如 1990"
            :aria-invalid="invalid('date')"
          />
        </div>
        <div class="field form-grid__date">
          <label class="field__label" for="birth-month">
            月份 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="birth-month"
            v-model="draft.month"
            class="input"
            type="text"
            inputmode="numeric"
            placeholder="1–12"
            :aria-invalid="invalid('date')"
          />
        </div>
        <div class="field form-grid__date">
          <label class="field__label" for="birth-day">
            日期 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="birth-day"
            v-model="draft.day"
            class="input"
            type="text"
            inputmode="numeric"
            placeholder="1–31"
            :aria-invalid="invalid('date')"
          />
        </div>
        <div class="field form-grid__full">
          <label class="checkbox">
            <input v-model="draft.isLeapMonth" type="checkbox" :disabled="draft.calendarType !== 'lunar'" />
            <span>农历闰月（仅农历日期可用）</span>
          </label>
          <p v-if="fieldError('date')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('date') }}</p>
        </div>

        <div class="field">
          <label class="field__label" for="birth-accuracy">
            时间准确度 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <select id="birth-accuracy" v-model="draft.timeAccuracy" class="input" @change="onAccuracyChange">
            <option v-for="option in timeAccuracyOptions" :key="option.value" :value="option.value">
              {{ option.label }}{{ option.hint ? ` · ${option.hint}` : '' }}
            </option>
          </select>
        </div>

        <div class="field form-grid__accuracy-note">
          <span class="field__help">{{ accuracyHint }}</span>
        </div>

        <div v-if="needsClock" class="field">
          <label class="field__label" for="birth-time">
            {{ timeLabel }} <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="birth-time"
            v-model="draft.time"
            class="input"
            type="time"
            step="1"
            :aria-invalid="invalid('time')"
          />
          <p v-if="fieldError('time')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('time') }}</p>
        </div>

        <template v-if="needsRange">
          <div class="field">
            <label class="field__label" for="birth-range-start">
              范围开始 <span class="field__required" aria-hidden="true">*</span>
            </label>
            <input
              id="birth-range-start"
              v-model="draft.rangeStart"
              class="input"
              type="time"
              step="1"
              :aria-invalid="invalid('range')"
            />
          </div>
          <div class="field">
            <label class="field__label" for="birth-range-end">
              范围结束 <span class="field__required" aria-hidden="true">*</span>
            </label>
            <input
              id="birth-range-end"
              v-model="draft.rangeEnd"
              class="input"
              type="time"
              step="1"
              :aria-invalid="invalid('range')"
            />
          </div>
          <p v-if="fieldError('range')" class="field__error form-grid__full"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('range') }}</p>
        </template>

        <div v-if="needsShichen" class="field">
          <label class="field__label" for="birth-shichen">
            出生时辰 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <select id="birth-shichen" v-model="draft.shichen" class="input" :aria-invalid="invalid('shichen')">
            <option value="">请选择时辰</option>
            <option v-for="option in shichenOptions" :key="option.value" :value="option.value">
              {{ option.label }}（{{ option.range }}）
            </option>
          </select>
          <p v-if="fieldError('shichen')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('shichen') }}</p>
        </div>

        <div class="field form-grid__full">
          <label class="field__label" for="birth-timezone">
            IANA 时区 <span class="field__required" aria-hidden="true">*</span>
          </label>
          <input
            id="birth-timezone"
            v-model="draft.timezone"
            class="input"
            type="text"
            list="profile-timezone-options"
            placeholder="例如 Asia/Shanghai"
            autocomplete="off"
            spellcheck="false"
            :aria-invalid="invalid('timezone')"
          />
          <datalist id="profile-timezone-options">
            <option v-for="zone in commonTimezones" :key="zone" :value="zone" />
          </datalist>
          <p class="field__help">以你确认的出生地时区与当时民用时间为准；时区可手动输入任意有效 IANA 名称。</p>
          <p v-if="fieldError('timezone')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('timezone') }}</p>
        </div>

        <div class="field form-grid__full">
          <label class="checkbox">
            <input v-model="draft.timezoneConfirmed" type="checkbox" />
            <span>我已核对并确认该时区与出生地相符</span>
          </label>
        </div>
      </div>

      <div class="preview-bar">
        <button type="button" class="btn btn--secondary" :disabled="previewBusy || props.busy" @click="runPreview">
          <LoaderCircle v-if="previewBusy" :size="15" class="spin" aria-hidden="true" />
          <CalendarSearch v-else :size="15" :stroke-width="1.9" aria-hidden="true" />
          {{ previewBusy ? '正在校验历法…' : '预览历法' }}
        </button>
        <span class="preview-bar__hint">只调用历法转换，不保存档案；不会把未知时间当作精确时刻。</span>
      </div>

      <div v-if="previewError" class="alert alert--error" role="alert">
        <TriangleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
        <div class="alert__body">
          历法校验未通过：{{ previewError }}
          <span v-if="previewRequestId" class="alert__meta">请求编号 <code>{{ previewRequestId }}</code></span>
        </div>
      </div>

      <div v-if="preview" class="calendar-preview" aria-live="polite">
        <header class="calendar-preview__head">
          <div>
            <p class="eyebrow">历法校验结果</p>
            <h3 class="calendar-preview__title">{{ formatGregorianDate(preview.solarDate) }} · {{ formatLunarDate(preview.lunarDate) }}</h3>
          </div>
          <span class="pill"><Check :size="12" :stroke-width="2" aria-hidden="true" />历法转换成功</span>
        </header>
        <dl class="calendar-preview__facts">
          <div>
            <dt>公历</dt>
            <dd>{{ formatGregorianDate(preview.solarDate) }}</dd>
          </div>
          <div>
            <dt>农历</dt>
            <dd>{{ formatLunarDate(preview.lunarDate) }}</dd>
          </div>
          <div>
            <dt>年月日干支</dt>
            <dd>{{ ganZhiText(preview) }}</dd>
          </div>
          <div>
            <dt>原始时间记录</dt>
            <dd>{{ accuracyLabel(preview.input.timeAccuracy) }} · {{ formatTimeSummary(preview.input) }}</dd>
          </div>
        </dl>

        <div v-if="preview.instant" class="calendar-preview__instant">
          <p class="calendar-preview__instant-title"><Clock3 :size="14" :stroke-width="1.9" aria-hidden="true" />精准时刻与夏令时</p>
          <dl class="calendar-preview__mini">
            <div><dt>当地时间</dt><dd>{{ preview.instant.localDateTime }}</dd></div>
            <div><dt>UTC</dt><dd>{{ preview.instant.utc }}</dd></div>
            <div><dt>时区偏移</dt><dd>{{ formatUtcOffset(preview.instant.offsetSeconds) }}（{{ preview.instant.abbreviation }}）</dd></div>
            <div><dt>夏令时</dt><dd>{{ preview.instant.dst ? '是，正在实行夏令时' : '否' }}</dd></div>
            <div><dt>儒略日</dt><dd>{{ formatJulianDay(preview.instant.julianDay) }}</dd></div>
          </dl>
        </div>
        <p v-else class="calendar-preview__uncertain">本次输入不是精确时刻，未生成 UTC、时区偏移、夏令时判定、儒略日或时柱干支。</p>

        <div v-if="preview.solarTermOnDate" class="calendar-preview__term">
          当日节气：<strong>{{ preview.solarTermOnDate.name }}</strong>，当地时刻 {{ preview.solarTermOnDate.localDateTime }}（参考时区 {{ preview.solarTermOnDate.referenceZone }}）
        </div>

        <ul v-if="preview.warnings.length > 0" class="calendar-preview__warnings">
          <li v-for="warning in preview.warnings" :key="warning">
            <TriangleAlert :size="14" :stroke-width="1.9" aria-hidden="true" />{{ warning }}
          </li>
        </ul>

        <p class="calendar-preview__provenance">
          算法 {{ preview.provenance.algorithmVersion }} · 规则 {{ preview.provenance.ruleVersion }} ·
          {{ preview.provenance.calendarLibrary }} · {{ preview.provenance.timezoneData }} ·
          年/月/日干支基线 {{ preview.ganZhi.basis }}；不代表 R2 八字流派规则。
        </p>
      </div>
    </section>

    <section class="form-section" aria-labelledby="birth-place-title">
      <header class="form-section__head">
        <span class="form-section__num" aria-hidden="true">02</span>
        <div>
          <h2 id="birth-place-title" class="form-section__title">出生地点与坐标</h2>
          <p class="form-section__desc">地点资料为可选记录；经纬度需同时填写或同时留空。系统不会用默认城市替换你的输入。</p>
        </div>
      </header>

      <div class="form-grid">
        <div class="field">
          <label class="field__label" for="birth-country">国家 <span class="field__optional">可选</span></label>
          <input id="birth-country" v-model="draft.country" class="input" type="text" autocomplete="country-name" :aria-invalid="invalid('country')" />
          <p v-if="fieldError('country')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('country') }}</p>
        </div>
        <div class="field">
          <label class="field__label" for="birth-province">省 / 州 <span class="field__optional">可选</span></label>
          <input id="birth-province" v-model="draft.province" class="input" type="text" :aria-invalid="invalid('province')" />
          <p v-if="fieldError('province')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('province') }}</p>
        </div>
        <div class="field">
          <label class="field__label" for="birth-city">城市 <span class="field__optional">可选</span></label>
          <input id="birth-city" v-model="draft.city" class="input" type="text" :aria-invalid="invalid('city')" />
          <p v-if="fieldError('city')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('city') }}</p>
        </div>
        <div class="field">
          <label class="field__label" for="birth-place">具体地点 <span class="field__optional">可选</span></label>
          <input id="birth-place" v-model="draft.placeName" class="input" type="text" :aria-invalid="invalid('placeName')" />
          <p v-if="fieldError('placeName')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('placeName') }}</p>
        </div>
        <div class="field">
          <label class="field__label" for="birth-latitude">纬度 <span class="field__optional">可选</span></label>
          <input id="birth-latitude" v-model="draft.latitude" class="input" type="text" inputmode="decimal" placeholder="-90 至 90" :aria-invalid="invalid('coordinates')" />
        </div>
        <div class="field">
          <label class="field__label" for="birth-longitude">经度 <span class="field__optional">可选</span></label>
          <input id="birth-longitude" v-model="draft.longitude" class="input" type="text" inputmode="decimal" placeholder="-180 至 180" :aria-invalid="invalid('coordinates')" />
        </div>
        <div v-if="fieldError('coordinates')" class="field form-grid__full">
          <p class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('coordinates') }}</p>
        </div>
        <div class="field form-grid__full">
          <label class="field__label" for="birth-coordinate-source">坐标来源 <span class="field__optional">可选</span></label>
          <input
            id="birth-coordinate-source"
            v-model="draft.coordinateSource"
            class="input"
            type="text"
            placeholder="例如：地图拾取、本人确认、资料出处"
            :aria-invalid="invalid('coordinateSource')"
          />
          <p v-if="fieldError('coordinateSource')" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ fieldError('coordinateSource') }}</p>
        </div>
      </div>
    </section>

    <div class="birth-form__actions">
      <slot name="actions-prefix" />
      <button type="submit" class="btn btn--primary" :disabled="props.busy">
        <LoaderCircle v-if="props.busy" :size="16" class="spin" aria-hidden="true" />
        <MapPin v-else :size="16" :stroke-width="1.9" aria-hidden="true" />
        {{ props.busy ? '正在保存…' : props.submitLabel }}
      </button>
    </div>
  </form>
</template>

<style scoped>
.birth-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.form-section {
  padding: 22px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.form-section__head {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  margin-bottom: 18px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--line-soft);
}

.form-section__num {
  flex: none;
  display: inline-grid;
  place-items: center;
  width: 31px;
  height: 31px;
  border-radius: 50%;
  background: var(--ink-900);
  color: var(--brass-300);
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.form-section__title {
  font-family: var(--font-serif);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--ink-900);
}

.form-section__desc {
  margin-top: 3px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--text-muted);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-grid__full {
  grid-column: 1 / -1;
}

.form-grid__date {
  grid-column: span 1;
}

.form-grid__accuracy-note {
  justify-content: flex-end;
  padding-bottom: 10px;
}

.segmented {
  display: inline-flex;
  gap: 4px;
  padding: 4px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: var(--surface-sunken);
}

.segmented__item {
  min-width: 86px;
  min-height: 38px;
  padding: 6px 18px;
  border-radius: 8px;
  color: var(--text-muted);
  font-size: 13.5px;
  font-weight: 600;
}

.segmented__item:hover {
  color: var(--ink-900);
}

.segmented__item.is-selected {
  background: #fffdf8;
  color: var(--ink-900);
  box-shadow: 0 1px 4px rgba(21, 39, 58, 0.12);
}

.checkbox {
  display: inline-flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--ink-800);
  cursor: pointer;
}

.checkbox input {
  flex: none;
  width: 16px;
  height: 16px;
  margin-top: 2px;
  accent-color: var(--cinnabar-600);
}

.checkbox input:disabled + span {
  color: var(--text-soft);
}

.preview-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 11px;
  margin-top: 17px;
  padding-top: 15px;
  border-top: 1px dashed var(--line);
}

.preview-bar__hint {
  font-size: 12px;
  line-height: 1.6;
  color: var(--text-muted);
}

.calendar-preview {
  margin-top: 15px;
  padding: 17px;
  border: 1px solid rgba(47, 110, 98, 0.24);
  border-radius: var(--radius-md);
  background: linear-gradient(180deg, rgba(245, 250, 246, 0.95), rgba(249, 247, 239, 0.9));
}

.calendar-preview__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.calendar-preview__title {
  margin-top: 4px;
  font-family: var(--font-serif);
  font-size: 17px;
  line-height: 1.55;
  color: var(--ink-900);
}

.calendar-preview__facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 18px;
  margin: 15px 0 0;
}

.calendar-preview__facts dt,
.calendar-preview__mini dt {
  font-size: 11px;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.calendar-preview__facts dd,
.calendar-preview__mini dd {
  margin-top: 2px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.calendar-preview__instant {
  margin-top: 15px;
  padding: 12px 13px;
  border-radius: 10px;
  background: rgba(255, 253, 248, 0.7);
  border: 1px solid var(--line-soft);
}

.calendar-preview__instant-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 700;
  color: var(--jade-700, #25645a);
}

.calendar-preview__mini {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px 16px;
  margin: 0;
}

.calendar-preview__uncertain {
  margin-top: 13px;
  padding: 9px 11px;
  border-radius: 8px;
  background: rgba(160, 111, 36, 0.08);
  color: #7a531d;
  font-size: 12.5px;
  line-height: 1.65;
}

.calendar-preview__term {
  margin-top: 13px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--ink-800);
}

.calendar-preview__warnings {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
}

.calendar-preview__warnings li {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  color: #80501d;
  font-size: 12.5px;
  line-height: 1.6;
}

.calendar-preview__warnings svg {
  flex: none;
  margin-top: 2px;
}

.calendar-preview__provenance {
  margin-top: 13px;
  padding-top: 10px;
  border-top: 1px dashed var(--line);
  font-size: 11px;
  line-height: 1.65;
  color: var(--text-muted);
}

.birth-form__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  align-items: center;
  gap: 10px;
}

@media (max-width: 720px) {
  .form-section {
    padding: 17px 15px;
  }
  .form-grid,
  .calendar-preview__facts,
  .calendar-preview__mini {
    grid-template-columns: 1fr;
  }
  .form-grid__date {
    grid-column: span 1;
  }
  .form-section__head {
    gap: 10px;
  }
  .calendar-preview__head {
    flex-direction: column;
  }
}
</style>
