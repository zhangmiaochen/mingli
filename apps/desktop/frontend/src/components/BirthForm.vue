<script setup lang="ts">
import { computed } from "vue";
import { CalendarDays, Clock3, MapPin } from "lucide-vue-next";
import { MAX_BIRTH_PLACE_RUNES, type BirthInput, type CalendarInput } from "../lib/platform";
import {
  ACCURACY_OPTIONS,
  CALENDAR_TYPE_OPTIONS,
  SHICHEN_OPTIONS,
  TIMEZONE_SUGGESTIONS,
} from "../lib/domain";

const props = withDefaults(
  defineProps<{
    modelValue: BirthInput;
    idPrefix: string;
    showPlace?: boolean;
    disabled?: boolean;
  }>(),
  { showPlace: true, disabled: false },
);

const emit = defineEmits<{
  "update:modelValue": [value: BirthInput];
}>();

const calendar = computed(() => props.modelValue.calendar);

function stringFromEvent(event: Event): string {
  return (event.target as HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement).value;
}

function checkedFromEvent(event: Event): boolean {
  return (event.target as HTMLInputElement).checked;
}

function intFromEvent(event: Event): number {
  const parsed = Number.parseInt(stringFromEvent(event), 10);
  return Number.isFinite(parsed) ? parsed : 0;
}

function numberOrNullFromEvent(event: Event): number | null {
  const raw = stringFromEvent(event).trim();
  if (raw === "") return null;
  const parsed = Number(raw);
  return Number.isFinite(parsed) ? parsed : null;
}

function setCalendar<K extends keyof CalendarInput>(key: K, value: CalendarInput[K]): void {
  emit("update:modelValue", {
    ...props.modelValue,
    calendar: { ...props.modelValue.calendar, [key]: value },
  });
}

function setCalendarType(value: string): void {
  emit("update:modelValue", {
    ...props.modelValue,
    calendar: {
      ...props.modelValue.calendar,
      calendarType: value,
      isLeapMonth: value === "lunar" ? props.modelValue.calendar.isLeapMonth : false,
    },
  });
}

/** Switching accuracy clears every time field so stale values cannot leak into the new meaning. */
function setAccuracy(value: string): void {
  emit("update:modelValue", {
    ...props.modelValue,
    calendar: {
      ...props.modelValue.calendar,
      timeAccuracy: value,
      time: "",
      rangeStart: "",
      rangeEnd: "",
      shichen: "",
    },
  });
}

function setBirth<K extends keyof BirthInput>(key: K, value: BirthInput[K]): void {
  emit("update:modelValue", { ...props.modelValue, [key]: value });
}
</script>

<template>
  <div class="birth-form">
    <div class="bf-section">
      <div class="bf-section-title">
        <CalendarDays :size="14" aria-hidden="true" />
        <span>历法日期</span>
        <span class="bf-section-note">必填 · 农历可选闰月</span>
      </div>
      <div class="bf-grid date-grid">
        <div class="r1-field">
          <label :for="`${idPrefix}-calendar-type`">历法类型</label>
          <select
            :id="`${idPrefix}-calendar-type`"
            class="control"
            :value="calendar.calendarType"
            :disabled="disabled"
            @change="setCalendarType(stringFromEvent($event))"
          >
            <option v-for="option in CALENDAR_TYPE_OPTIONS" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-year`">年</label>
          <input
            :id="`${idPrefix}-year`"
            class="control"
            type="number"
            inputmode="numeric"
            min="1"
            max="9999"
            placeholder="例如 2024"
            :value="calendar.year || ''"
            :disabled="disabled"
            @input="setCalendar('year', intFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-month`">月</label>
          <input
            :id="`${idPrefix}-month`"
            class="control"
            type="number"
            inputmode="numeric"
            min="1"
            max="12"
            placeholder="1–12"
            :value="calendar.month || ''"
            :disabled="disabled"
            @input="setCalendar('month', intFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-day`">日</label>
          <input
            :id="`${idPrefix}-day`"
            class="control"
            type="number"
            inputmode="numeric"
            min="1"
            max="31"
            placeholder="1–31"
            :value="calendar.day || ''"
            :disabled="disabled"
            @input="setCalendar('day', intFromEvent($event))"
          />
        </div>
      </div>
      <label v-if="calendar.calendarType === 'lunar'" class="bf-check">
        <input
          type="checkbox"
          :checked="calendar.isLeapMonth"
          :disabled="disabled"
          @change="setCalendar('isLeapMonth', checkedFromEvent($event))"
        />
        <span>该月为闰月</span>
        <small>公历日期不能标记闰月；无效闰月会被 Go 核心拒绝</small>
      </label>
    </div>

    <div class="bf-section">
      <div class="bf-section-title">
        <Clock3 :size="14" aria-hidden="true" />
        <span>出生时间与准确度</span>
        <span class="bf-section-note">未知不补全 · DST 交由 Go 核心校验</span>
      </div>
      <div class="r1-field">
        <label :for="`${idPrefix}-accuracy`">时间准确度</label>
        <select
          :id="`${idPrefix}-accuracy`"
          class="control"
          :value="calendar.timeAccuracy"
          :disabled="disabled"
          @change="setAccuracy(stringFromEvent($event))"
        >
          <option value="" disabled>请选择时间准确度</option>
          <option v-for="option in ACCURACY_OPTIONS" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
      </div>

      <div v-if="calendar.timeAccuracy === 'exact' || calendar.timeAccuracy === 'approximate'" class="r1-field bf-time-field">
        <label :for="`${idPrefix}-time`">
          {{ calendar.timeAccuracy === "exact" ? "精确时间" : "约数时间" }}
          <small>{{ calendar.timeAccuracy === "exact" ? "HH:MM 或 HH:MM:SS" : "不会生成精确 UTC 时刻" }}</small>
        </label>
        <input
          :id="`${idPrefix}-time`"
          class="control"
          type="time"
          step="1"
          :value="calendar.time"
          :disabled="disabled"
          @input="setCalendar('time', stringFromEvent($event))"
        />
      </div>

      <div v-else-if="calendar.timeAccuracy === 'range'" class="bf-grid range-grid">
        <div class="r1-field">
          <label :for="`${idPrefix}-range-start`">范围开始</label>
          <input
            :id="`${idPrefix}-range-start`"
            class="control"
            type="time"
            step="1"
            :value="calendar.rangeStart"
            :disabled="disabled"
            @input="setCalendar('rangeStart', stringFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-range-end`">范围结束</label>
          <input
            :id="`${idPrefix}-range-end`"
            class="control"
            type="time"
            step="1"
            :value="calendar.rangeEnd"
            :disabled="disabled"
            @input="setCalendar('rangeEnd', stringFromEvent($event))"
          />
        </div>
      </div>

      <div v-else-if="calendar.timeAccuracy === 'shichen'" class="r1-field bf-time-field">
        <label :for="`${idPrefix}-shichen`">出生时辰 <small>不换算为默认钟点</small></label>
        <select
          :id="`${idPrefix}-shichen`"
          class="control"
          :value="calendar.shichen"
          :disabled="disabled"
          @change="setCalendar('shichen', stringFromEvent($event))"
        >
          <option value="" disabled>请选择时辰</option>
          <option v-for="option in SHICHEN_OPTIONS" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
      </div>

      <div v-else-if="calendar.timeAccuracy === 'unknown'" class="bf-note">
        时间未知：不会生成 UTC 时刻、时区偏移、DST 判定或时柱，也不会使用 12:00 等默认值。出生日期仍会用于历法日期与年月日干支基线。
      </div>
      <div v-else-if="calendar.timeAccuracy === 'approximate'" class="bf-note">
        约数时间：保存录入的钟点作为约数，但不会生成精确 UTC 时刻、时区偏移、DST 判定或时柱。
      </div>
      <div v-else-if="calendar.timeAccuracy === 'range'" class="bf-note">
        时间范围：仅保留开始/结束区间，不生成单一 UTC 时刻或时柱；依赖具体时刻的 R2 规则需另行提示不确定性。
      </div>
      <div v-else-if="calendar.timeAccuracy === 'shichen'" class="bf-note">
        仅知时辰：不会把时辰换算成默认钟点，也不生成 UTC 时刻或时区偏移。
      </div>
      <div v-else class="bf-note muted">请选择时间准确度；未选择时 Go 端会拒绝保存与预览。</div>

      <div class="r1-field bf-timezone-field">
        <label :for="`${idPrefix}-timezone`">IANA 时区 <small>必填，不默认</small></label>
        <input
          :id="`${idPrefix}-timezone`"
          class="control r1-mono"
          type="text"
          :list="`${idPrefix}-timezones`"
          placeholder="例如 Asia/Shanghai"
          autocomplete="off"
          spellcheck="false"
          :value="calendar.timezone"
          :disabled="disabled"
          @input="setCalendar('timezone', stringFromEvent($event))"
        />
        <datalist :id="`${idPrefix}-timezones`">
          <option v-for="zone in TIMEZONE_SUGGESTIONS" :key="zone" :value="zone"></option>
        </datalist>
        <span class="r1-hint">请填写真实 IANA 时区（如 Asia/Shanghai、America/New_York）；时区数据由 Go time/tzdata 内嵌，DST 缺口/重叠由 Go 核心拒绝。</span>
      </div>
    </div>

    <div v-if="showPlace" class="bf-section">
      <div class="bf-section-title">
        <MapPin :size="14" aria-hidden="true" />
        <span>出生地点与坐标</span>
        <span class="bf-section-note">可选 · 加密保存 · 仅属于档案版本</span>
      </div>
      <div class="bf-grid two-grid">
        <div class="r1-field">
          <label :for="`${idPrefix}-country`">国家</label>
          <input
            :id="`${idPrefix}-country`"
            class="control"
            type="text"
            maxlength="120"
            placeholder="可选，例如 中国"
            :value="modelValue.country"
            :disabled="disabled"
            @input="setBirth('country', stringFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-province`">省份 / 州</label>
          <input
            :id="`${idPrefix}-province`"
            class="control"
            type="text"
            maxlength="120"
            placeholder="可选"
            :value="modelValue.province"
            :disabled="disabled"
            @input="setBirth('province', stringFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-city`">城市</label>
          <input
            :id="`${idPrefix}-city`"
            class="control"
            type="text"
            maxlength="120"
            placeholder="可选"
            :value="modelValue.city"
            :disabled="disabled"
            @input="setBirth('city', stringFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-place`">地点名称</label>
          <input
            :id="`${idPrefix}-place`"
            class="control"
            type="text"
            maxlength="120"
            placeholder="可选，例如 某市某医院（合成示例）"
            :value="modelValue.placeName"
            :disabled="disabled"
            @input="setBirth('placeName', stringFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-latitude`">纬度 <small>-90 到 90</small></label>
          <input
            :id="`${idPrefix}-latitude`"
            class="control"
            type="number"
            step="any"
            min="-90"
            max="90"
            placeholder="可选，与经度同时填写"
            :value="modelValue.latitude ?? ''"
            :disabled="disabled"
            @input="setBirth('latitude', numberOrNullFromEvent($event))"
          />
        </div>
        <div class="r1-field">
          <label :for="`${idPrefix}-longitude`">经度 <small>-180 到 180</small></label>
          <input
            :id="`${idPrefix}-longitude`"
            class="control"
            type="number"
            step="any"
            min="-180"
            max="180"
            placeholder="可选，与纬度同时填写"
            :value="modelValue.longitude ?? ''"
            :disabled="disabled"
            @input="setBirth('longitude', numberOrNullFromEvent($event))"
          />
        </div>
        <div class="r1-field span-2">
          <label :for="`${idPrefix}-coordinate-source`">坐标来源 <small>可选</small></label>
          <input
            :id="`${idPrefix}-coordinate-source`"
            class="control"
            type="text"
            :maxlength="MAX_BIRTH_PLACE_RUNES"
            placeholder="例如：用户手工填写 / 合成测试数据"
            :value="modelValue.coordinateSource"
            :disabled="disabled"
            @input="setBirth('coordinateSource', stringFromEvent($event))"
          />
        </div>
      </div>
      <label class="bf-check">
        <input
          type="checkbox"
          :checked="modelValue.timezoneConfirmed"
          :disabled="disabled"
          @change="setBirth('timezoneConfirmed', checkedFromEvent($event))"
        />
        <span>已确认该 IANA 时区与出生地相符</span>
        <small>未确认时仅作为待核对资料保存，不会由程序自动推断时区</small>
      </label>
    </div>

    <p class="bf-foot">
      <template v-if="showPlace">
        以上字段属于个人数据：由 Go 端校验后使用 AES-256-GCM 加密入库，档案名称、备注、地点与出生时间不以明文保存。
      </template>
      <template v-else>
        历法预览与快照只使用上方日期、时间准确度、时间与时区；地点属于档案版本，不进入历法快照。保存时输入与结果均加密。
      </template>
    </p>
  </div>
</template>

<style scoped>
.birth-form {
  display: flex;
  flex-direction: column;
  gap: 13px;
  min-width: 0;
}

.bf-section {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 11px 12px 12px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.38);
}

.bf-section-title {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--ink-2);
  font-family: var(--font-serif);
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.bf-section-title svg {
  flex: none;
  color: var(--celadon-dark);
}

.bf-section-note {
  margin-left: auto;
  color: var(--ink-mute);
  font-family: var(--font-sans);
  font-size: 9.5px;
  font-weight: 400;
  letter-spacing: 0.01em;
  text-align: right;
}

.bf-grid {
  display: grid;
  gap: 9px;
}

.date-grid {
  grid-template-columns: 1.15fr 1fr 0.8fr 0.8fr;
}

.two-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.range-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.span-2 {
  grid-column: span 2;
}

.bf-check {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: var(--ink-soft);
  font-size: 11.5px;
  line-height: 1.5;
  cursor: pointer;
}

.bf-check input {
  flex: none;
  width: 14px;
  height: 14px;
  accent-color: var(--celadon);
}

.bf-check small {
  flex-basis: 100%;
  padding-left: 20px;
  color: var(--ink-mute);
  font-size: 10px;
  font-weight: 400;
}

.bf-time-field {
  max-width: 230px;
}

.bf-timezone-field {
  margin-top: 2px;
}

.bf-note {
  padding: 8px 10px;
  border: 1px solid rgba(169, 135, 79, 0.26);
  border-radius: 9px;
  background: rgba(241, 233, 216, 0.62);
  color: #6e5322;
  font-size: 11px;
  line-height: 1.6;
}

.bf-note.muted {
  border-color: var(--line);
  background: rgba(244, 239, 227, 0.7);
  color: var(--ink-mute);
}

.bf-foot {
  margin: 0;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.6;
}

@media (max-width: 620px) {
  .date-grid,
  .two-grid,
  .range-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .span-2 {
    grid-column: span 2;
  }

  .bf-section-note {
    display: none;
  }
}
</style>
