<script setup lang="ts">
import type { CalendarConversion } from '@mingli/contracts'
import { Check, Clock3, TriangleAlert } from 'lucide-vue-next'

import {
  formatGregorianDate,
  formatJulianDay,
  formatLunarDate,
  formatUtcOffset,
} from '@/lib/profileFormat'

defineProps<{ conversion: CalendarConversion }>()

function ganZhiText(item: CalendarConversion): string {
  const parts = [`年柱 ${item.ganZhi.year}`, `月柱 ${item.ganZhi.month}`, `日柱 ${item.ganZhi.day}`]
  if (item.ganZhi.time) {
    parts.push(`时柱 ${item.ganZhi.time}`)
  }
  return parts.join(' · ')
}
</script>

<template>
  <div class="calendar-summary">
    <div class="calendar-summary__top">
      <div>
        <p class="calendar-summary__label">公历 / 农历</p>
        <p class="calendar-summary__primary">{{ formatGregorianDate(conversion.solarDate) }} · {{ formatLunarDate(conversion.lunarDate) }}</p>
      </div>
      <span class="pill"><Check :size="12" :stroke-width="2" aria-hidden="true" />已换算</span>
    </div>
    <dl class="calendar-summary__facts">
      <div><dt>公历日期</dt><dd>{{ formatGregorianDate(conversion.solarDate) }}</dd></div>
      <div><dt>农历日期</dt><dd>{{ formatLunarDate(conversion.lunarDate) }}</dd></div>
      <div><dt>年 / 月 / 日干支</dt><dd>{{ ganZhiText(conversion) }}</dd></div>
      <div><dt>换日 / 子时规则</dt><dd>公历年月日基线，不含 R2 流派规则</dd></div>
    </dl>

    <div v-if="conversion.instant" class="calendar-summary__block">
      <p class="calendar-summary__block-title"><Clock3 :size="14" :stroke-width="1.9" aria-hidden="true" />精准时刻</p>
      <dl class="calendar-summary__mini">
        <div><dt>当地时刻</dt><dd>{{ conversion.instant.localDateTime }}</dd></div>
        <div><dt>UTC</dt><dd>{{ conversion.instant.utc }}</dd></div>
        <div><dt>时区偏移</dt><dd>{{ formatUtcOffset(conversion.instant.offsetSeconds) }} · {{ conversion.instant.abbreviation }}</dd></div>
        <div><dt>夏令时</dt><dd>{{ conversion.instant.dst ? '是' : '否' }}</dd></div>
        <div><dt>儒略日</dt><dd>{{ formatJulianDay(conversion.instant.julianDay) }}</dd></div>
      </dl>
    </div>
    <p v-else class="calendar-summary__uncertain">输入的时间不是精确时刻，因此未生成 UTC、时区偏移、夏令时判定、儒略日或时柱干支。</p>

    <p v-if="conversion.solarTermOnDate" class="calendar-summary__term">
      当日节气：<strong>{{ conversion.solarTermOnDate.name }}</strong>
      <span>（当地 {{ conversion.solarTermOnDate.localDateTime }}，参考时区 {{ conversion.solarTermOnDate.referenceZone }}）</span>
    </p>

    <ul v-if="conversion.warnings.length > 0" class="calendar-summary__warnings">
      <li v-for="warning in conversion.warnings" :key="warning">
        <TriangleAlert :size="14" :stroke-width="1.9" aria-hidden="true" />{{ warning }}
      </li>
    </ul>

    <p class="calendar-summary__source">
      算法 {{ conversion.provenance.algorithmVersion }} · 规则 {{ conversion.provenance.ruleVersion }} ·
      {{ conversion.provenance.calendarLibrary }} · {{ conversion.provenance.timezoneData }} ·
      干支基线 {{ conversion.ganZhi.basis }}
    </p>
  </div>
</template>

<style scoped>
.calendar-summary {
  padding: 16px;
  border: 1px solid rgba(47, 110, 98, 0.22);
  border-radius: var(--radius-md);
  background: linear-gradient(180deg, rgba(245, 250, 246, 0.92), rgba(250, 248, 241, 0.9));
}

.calendar-summary__top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.calendar-summary__label,
.calendar-summary__facts dt,
.calendar-summary__mini dt {
  font-size: 10.5px;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.calendar-summary__primary {
  margin-top: 3px;
  font-family: var(--font-serif);
  font-size: 16px;
  font-weight: 600;
  line-height: 1.6;
  color: var(--ink-900);
}

.calendar-summary__facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 18px;
  margin: 13px 0 0;
}

.calendar-summary__facts dd,
.calendar-summary__mini dd {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--ink-800);
  overflow-wrap: anywhere;
}

.calendar-summary__block {
  margin-top: 13px;
  padding: 11px 12px;
  border: 1px solid var(--line-soft);
  border-radius: 9px;
  background: rgba(255, 253, 248, 0.65);
}

.calendar-summary__block-title {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 7px;
  color: #2f675c;
  font-size: 11.5px;
  font-weight: 700;
}

.calendar-summary__mini {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 15px;
  margin: 0;
}

.calendar-summary__uncertain {
  margin-top: 12px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(160, 111, 36, 0.08);
  color: #7a531d;
  font-size: 12px;
  line-height: 1.65;
}

.calendar-summary__term {
  margin-top: 11px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--ink-800);
}

.calendar-summary__warnings {
  display: flex;
  flex-direction: column;
  gap: 5px;
  margin: 11px 0 0;
  padding: 0;
  list-style: none;
}

.calendar-summary__warnings li {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  color: #80501d;
  font-size: 12px;
  line-height: 1.6;
}

.calendar-summary__warnings svg {
  flex: none;
  margin-top: 2px;
}

.calendar-summary__source {
  margin-top: 12px;
  padding-top: 9px;
  border-top: 1px dashed var(--line);
  color: var(--text-muted);
  font-size: 10.5px;
  line-height: 1.65;
}

@media (max-width: 620px) {
  .calendar-summary__facts,
  .calendar-summary__mini {
    grid-template-columns: 1fr;
  }
  .calendar-summary__top {
    flex-direction: column;
  }
}
</style>
