<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import {
  CalendarDays,
  CheckCircle2,
  CircleAlert,
  Clock3,
  Eye,
  History,
  LoaderCircle,
  LockKeyhole,
  RefreshCw,
  RotateCcw,
  Save,
  Search,
} from "lucide-vue-next";
import BirthForm from "./BirthForm.vue";
import {
  convertCalendar,
  errorMessage,
  getCalendarRecord,
  listCalendarRecords,
  listProfiles,
  saveCalendarRecord,
  type BirthInput,
  type CalendarRecord,
  type CalendarRecordSummary,
  type CalendarResult,
  type ProfileSummary,
} from "../lib/platform";
import {
  accuracyLabel,
  civilDateText,
  describeCalendarInput,
  emptyBirthInput,
  ganZhiText,
  lunarText,
  offsetText,
} from "../lib/domain";
import { formatDateTime } from "../lib/format";

const CALENDAR_RECORD_LIMIT = 50;

const emit = defineEmits<{
  changed: [];
  notify: [message: string];
}>();

const profiles = ref<ProfileSummary[]>([]);
const profileError = ref("");
const form = ref<BirthInput>(emptyBirthInput());
const profileId = ref("");

const preview = ref<CalendarResult | null>(null);
const previewError = ref("");
const converting = ref(false);

const saving = ref(false);
const saveError = ref("");
const saveSuccess = ref("");

const records = ref<CalendarRecordSummary[]>([]);
const recordsLoading = ref(false);
const recordsError = ref("");
const filterProfileId = ref("");
const filterDate = ref("");

const detail = ref<CalendarRecord | null>(null);
const detailError = ref("");
const detailLoading = ref(false);
const activeDetailId = ref("");

const detailWarnings = computed(() => detail.value?.result.warnings ?? []);
const previewWarnings = computed(() => preview.value?.warnings ?? []);
const detailInstant = computed(() => detail.value?.result.instant ?? null);

function profileName(id: string): string {
  if (!id) return "未关联档案";
  const found = profiles.value.find((item) => item.id === id);
  return found ? found.displayName : "未知档案";
}

async function loadProfiles(): Promise<void> {
  try {
    profiles.value = await listProfiles();
    profileError.value = "";
  } catch (error) {
    profileError.value = errorMessage(error);
  }
}

async function loadRecords(): Promise<void> {
  recordsLoading.value = true;
  recordsError.value = "";
  try {
    records.value = await listCalendarRecords({
      profileId: filterProfileId.value,
      from: "",
      to: "",
      localDate: filterDate.value,
      limit: CALENDAR_RECORD_LIMIT,
    });
  } catch (error) {
    recordsError.value = errorMessage(error);
  } finally {
    recordsLoading.value = false;
  }
}

async function convert(): Promise<void> {
  if (converting.value) return;
  converting.value = true;
  previewError.value = "";
  saveError.value = "";
  saveSuccess.value = "";
  try {
    preview.value = await convertCalendar(form.value.calendar);
  } catch (error) {
    preview.value = null;
    previewError.value = errorMessage(error);
  } finally {
    converting.value = false;
  }
}

async function save(): Promise<void> {
  if (saving.value) return;
  saving.value = true;
  saveError.value = "";
  saveSuccess.value = "";
  try {
    const saved = await saveCalendarRecord(form.value.calendar, profileId.value);
    preview.value = saved.result;
    previewError.value = "";
    detail.value = saved;
    detailError.value = "";
    activeDetailId.value = saved.id;
    saveSuccess.value = `已保存只读历法记录 ${saved.id.slice(0, 8)}：输入快照与结果快照已加密写入本机 SQLite；后续规则升级不会改写这条记录。`;
    await loadRecords();
    emit("changed");
    emit("notify", "已保存不可变历法记录（加密快照）");
  } catch (error) {
    saveError.value = errorMessage(error);
  } finally {
    saving.value = false;
  }
}

async function selectRecord(id: string): Promise<void> {
  if (detailLoading.value) return;
  activeDetailId.value = id;
  detailLoading.value = true;
  detailError.value = "";
  try {
    detail.value = await getCalendarRecord(id);
  } catch (error) {
    detail.value = null;
    detailError.value = errorMessage(error);
  } finally {
    detailLoading.value = false;
  }
}

function resetFilters(): void {
  filterProfileId.value = "";
  filterDate.value = "";
  void loadRecords();
}

onMounted(() => {
  void loadProfiles();
  void loadRecords();
});
</script>

<template>
  <div class="calendar-view">
    <section class="calendar-top-grid">
      <form class="card r1-form-card" novalidate @submit.prevent="convert">
        <header class="card-head">
          <span class="icon-tile cinnabar" aria-hidden="true"><CalendarDays :size="17" /></span>
          <div>
            <h2>离线历法转换</h2>
            <p>输入同 <code>pkg/core/calendar.Input</code> · 复用根模块 Go 核心 · 不复制算法</p>
          </div>
        </header>

        <BirthForm v-model="form" id-prefix="calendar" :show-place="false" :disabled="converting || saving" />

        <div class="associate-row">
          <div class="r1-field">
            <label for="calendar-profile">
              关联本地档案
              <small>可选 · 仅保存档案引用</small>
            </label>
            <select id="calendar-profile" v-model="profileId" class="control" :disabled="converting || saving">
              <option value="">不关联档案</option>
              <option v-for="item in profiles" :key="item.id" :value="item.id">
                {{ item.displayName }}（{{ item.birthVersionCount }} 个出生版本）
              </option>
            </select>
          </div>
          <p class="r1-hint associate-hint">
            历法快照只包含历法输入与结果；出生地点保存在档案的出生版本中。删除关联档案会级联删除其历法记录。
            <template v-if="profileError"> 读取档案列表失败：{{ profileError }}</template>
          </p>
        </div>

        <div v-if="previewError" class="r1-error action-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>历法转换失败：{{ previewError }}</span>
        </div>
        <div v-if="saveError" class="r1-error action-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>保存失败：{{ saveError }}</span>
        </div>
        <div v-if="saveSuccess" class="r1-success action-error" role="status">
          <CheckCircle2 :size="15" aria-hidden="true" />
          <span>{{ saveSuccess }}</span>
        </div>

        <div class="r1-actions">
          <button type="submit" class="btn btn-primary" :disabled="converting || saving">
            <LoaderCircle v-if="converting" :size="15" class="spin" aria-hidden="true" />
            <Eye v-else :size="15" aria-hidden="true" />
            {{ converting ? "转换中…" : "离线预览" }}
          </button>
          <button type="button" class="btn btn-ghost" :disabled="converting || saving" @click="save">
            <LoaderCircle v-if="saving" :size="15" class="spin" aria-hidden="true" />
            <Save v-else :size="15" aria-hidden="true" />
            {{ saving ? "保存中…" : "保存为只读记录" }}
          </button>
          <span class="r1-hint">保存会由 Go 核心重新转换并写入快照；不会覆盖任何历史记录。</span>
        </div>
      </form>

      <section class="card preview-card" aria-live="polite">
        <header class="card-head">
          <span class="icon-tile celadon" aria-hidden="true"><Clock3 :size="17" /></span>
          <div>
            <h2>离线预览</h2>
            <p>仅本机计算，不写入数据库 · 不联网、不调用 AI</p>
          </div>
        </header>

        <div v-if="previewError" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ previewError }}</span>
        </div>

        <template v-else-if="preview">
          <div class="preview-tags">
            <span class="r1-tag ok">{{ accuracyLabel(preview.input.timeAccuracy) }}</span>
            <span class="r1-tag muted">{{ preview.input.calendarType === "lunar" ? "农历输入" : "公历输入" }}</span>
            <span class="r1-tag muted">{{ preview.input.timezone }}</span>
            <span class="r1-tag warn">未保存 · 非命理业务结论</span>
          </div>

          <div class="result-grid">
            <div class="result-item">
              <span class="result-label">公历日期</span>
              <span class="result-value mono">{{ civilDateText(preview.solarDate.year, preview.solarDate.month, preview.solarDate.day) }}</span>
            </div>
            <div class="result-item">
              <span class="result-label">农历日期</span>
              <span class="result-value">{{ lunarText(preview.lunarDate) }}（{{ preview.lunarDate.isLeapMonth ? "闰月" : "非闰月" }}）</span>
            </div>
            <div class="result-item span-2">
              <span class="result-label">干支基线 <small>lunar-calendar-v1 · 非八字流派规则</small></span>
              <span class="result-value">{{ ganZhiText(preview.ganZhi) }}</span>
            </div>
            <div class="result-item span-2">
              <span class="result-label">UTC 时刻与夏令时</span>
              <template v-if="preview.instant">
                <span class="result-value mono">{{ preview.instant.utc }}</span>
                <span class="result-sub">
                  当地 {{ preview.instant.localDateTime }} · 偏移 {{ offsetText(preview.instant.offsetSeconds) }}（{{ preview.instant.abbreviation }}）·
                  DST={{ preview.instant.dst ? "是" : "否" }} · 儒略日 {{ preview.instant.julianDay.toFixed(5) }}
                </span>
              </template>
              <span v-else class="result-value uncertain">未生成 UTC 时刻</span>
              <span v-if="!preview.instant" class="result-sub">时间不确定（{{ accuracyLabel(preview.input.timeAccuracy) }}）；不会使用 12:00 等默认钟点补齐。</span>
            </div>
            <div class="result-item span-2">
              <span class="result-label">当日节气</span>
              <template v-if="preview.solarTermOnDate">
                <span class="result-value">{{ preview.solarTermOnDate.name }} · {{ preview.solarTermOnDate.instantUtc }}</span>
                <span class="result-sub">
                  用户时区当地日期 {{ preview.solarTermOnDate.localDateTime }} · 参考时区 {{ preview.solarTermOnDate.referenceZone }}（{{ preview.solarTermOnDate.referenceTime }}）
                </span>
              </template>
              <span v-else class="result-value uncertain">当日没有节气交接</span>
            </div>
          </div>

          <div v-if="previewWarnings.length > 0" class="warnings-box" role="note">
            <div class="warnings-title">时间不确定度提示</div>
            <ul>
              <li v-for="(warning, index) in previewWarnings" :key="index">{{ warning }}</li>
            </ul>
          </div>

          <div class="provenance-row">
            <span class="r1-tag muted">算法 v{{ preview.provenance.algorithmVersion }}</span>
            <span class="r1-tag muted">规则 v{{ preview.provenance.ruleVersion }}</span>
            <span class="r1-tag muted">{{ preview.provenance.calendarLibrary }}</span>
            <span class="r1-tag muted">{{ preview.provenance.timezoneData }}</span>
            <span class="r1-tag muted">节气参考 {{ preview.provenance.solarTermZone }}</span>
          </div>
          <p class="preview-foot">
            R1 仅提供历法基础与工程验证；干支为 <code>lunar-calendar-v1</code> 基线，不是 R2 八字流派结论。占星、紫微、姓名、合盘等模块保持禁用。
          </p>
        </template>

        <div v-else class="r1-empty">
          <strong>尚未预览</strong>
          <span>填写左侧日期、时间准确度与时区后点击“离线预览”。未知时间不会生成 UTC 时刻；DST 缺口或回拨重叠会由 Go 核心拒绝。</span>
        </div>
      </section>
    </section>

    <section class="card records-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile ink" aria-hidden="true"><History :size="16" /></span>
          <div>
            <h2>本地历法记录</h2>
            <p>local_calendar_records · 只读加密快照 · 按保存时间倒序 · 最多 {{ CALENDAR_RECORD_LIMIT }} 条</p>
          </div>
        </div>
        <button
          type="button"
          class="r1-icon-btn"
          :disabled="recordsLoading"
          title="刷新历法记录"
          aria-label="刷新历法记录"
          @click="loadRecords"
        >
          <RefreshCw :size="15" :class="{ spin: recordsLoading }" aria-hidden="true" />
        </button>
      </header>

      <div class="r1-section-body">
        <form class="filter-row" @submit.prevent="loadRecords">
          <div class="r1-field">
            <label for="calendar-filter-profile">按关联档案查询</label>
            <select id="calendar-filter-profile" v-model="filterProfileId" class="control">
              <option value="">全部档案</option>
              <option v-for="item in profiles" :key="item.id" :value="item.id">{{ item.displayName }}</option>
            </select>
          </div>
          <div class="r1-field">
            <label for="calendar-filter-date">按公历日期查询 <small>YYYY-MM-DD</small></label>
            <input id="calendar-filter-date" v-model="filterDate" class="control" type="date" />
          </div>
          <div class="filter-actions">
            <button type="submit" class="btn btn-ghost" :disabled="recordsLoading">
              <Search :size="14" aria-hidden="true" />查询
            </button>
            <button type="button" class="btn btn-ghost" :disabled="recordsLoading" @click="resetFilters">
              <RotateCcw :size="14" aria-hidden="true" />重置
            </button>
          </div>
        </form>
        <p class="r1-hint filter-hint">日期查询按快照解析出的公历日期匹配（农历输入会换算为公历后匹配）；档案与日期均由 Go 端校验。</p>

        <div v-if="recordsError" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>读取本地历法记录失败：{{ recordsError }}</span>
          <button type="button" class="text-btn" @click="loadRecords">重试</button>
        </div>

        <div v-else-if="recordsLoading && records.length === 0" class="r1-empty">
          <strong>正在解密本地历法记录…</strong>
        </div>

        <div v-else-if="records.length === 0" class="r1-empty">
          <strong>没有符合条件的历法记录</strong>
          <span>在上方预览后点击“保存为只读记录”，或调整档案/日期筛选条件。</span>
        </div>

        <div v-else class="record-list">
          <button
            v-for="record in records"
            :key="record.id"
            type="button"
            class="record-row"
            :class="{ active: activeDetailId === record.id }"
            @click="selectRecord(record.id)"
          >
            <span class="record-main">
              <span class="record-title">{{ describeCalendarInput(record.input) }}</span>
              <span class="record-sub">
                公历 {{ civilDateText(record.solarDate.year, record.solarDate.month, record.solarDate.day) }} · 农历 {{ lunarText(record.lunarDate) }} ·
                {{ ganZhiText(record.ganZhi) }}
              </span>
              <span class="record-sub">
                {{ record.hasInstant ? `UTC ${record.instantUtc}` : "UTC 未生成（时间不确定）" }} · 关联：{{ profileName(record.profileId) }}
              </span>
            </span>
            <span class="record-side">
              <span class="r1-tag muted"><LockKeyhole :size="10" aria-hidden="true" />只读快照</span>
              <span class="record-time">{{ formatDateTime(record.createdAt) }}</span>
            </span>
          </button>
        </div>
      </div>
    </section>

    <section v-if="detailError || detail || detailLoading" class="card detail-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile celadon" aria-hidden="true"><LockKeyhole :size="16" /></span>
          <div>
            <h2>历法快照详情</h2>
            <p>直接读取保存时的加密快照，不重新计算；历史结果只读、不覆盖</p>
          </div>
        </div>
        <span v-if="detail" class="r1-tag ok">只读 · 不可修改 · {{ detail.id.slice(0, 8) }}</span>
      </header>
      <div class="r1-section-body">
        <div v-if="detailError" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>读取历法快照失败（不返回部分数据）：{{ detailError }}</span>
        </div>
        <div v-else-if="detailLoading && !detail" class="r1-empty">
          <strong>正在解密历法快照…</strong>
        </div>
        <template v-else-if="detail">
          <div class="preview-tags">
            <span class="r1-tag ok">保存于 {{ formatDateTime(detail.createdAt) }}</span>
            <span class="r1-tag muted">关联：{{ profileName(detail.profileId) }}</span>
            <span class="r1-tag muted">记录 {{ detail.id }}</span>
          </div>
          <div class="detail-grid">
            <div class="detail-block">
              <div class="block-title">输入快照</div>
              <dl class="kv-list">
                <dt>历法类型</dt><dd>{{ detail.input.calendarType === "lunar" ? "农历" : "公历" }}（isLeapMonth={{ detail.input.isLeapMonth ? "true" : "false" }}）</dd>
                <dt>日期</dt><dd>{{ detail.input.year }}-{{ detail.input.month }}-{{ detail.input.day }}</dd>
                <dt>时间准确度</dt><dd>{{ detail.input.timeAccuracy }}（{{ accuracyLabel(detail.input.timeAccuracy) }}）</dd>
                <dt>时间 / 范围 / 时辰</dt>
                <dd>
                  {{ detail.input.time || "—" }} / {{ detail.input.rangeStart || "—" }}–{{ detail.input.rangeEnd || "—" }} / {{ detail.input.shichen || "—" }}
                </dd>
                <dt>IANA 时区</dt><dd>{{ detail.input.timezone }}</dd>
              </dl>
            </div>
            <div class="detail-block">
              <div class="block-title">结果快照</div>
              <dl class="kv-list">
                <dt>公历 / 农历</dt>
                <dd>{{ civilDateText(detail.result.solarDate.year, detail.result.solarDate.month, detail.result.solarDate.day) }} / {{ lunarText(detail.result.lunarDate) }}</dd>
                <dt>干支</dt><dd>{{ ganZhiText(detail.result.ganZhi) }}（{{ detail.result.ganZhi.basis }}）</dd>
                <dt>UTC 时刻</dt>
                <dd v-if="detailInstant">{{ detailInstant.utc }}（偏移 {{ offsetText(detailInstant.offsetSeconds) }}，DST={{ detailInstant.dst ? "是" : "否" }}）</dd>
                <dd v-else>未生成（时间不确定）</dd>
                <dt>节气</dt>
                <dd>{{ detail.result.solarTermOnDate ? `${detail.result.solarTermOnDate.name} · ${detail.result.solarTermOnDate.instantUtc}` : "当日无节气" }}</dd>
                <dt>warnings</dt>
                <dd>
                  <template v-if="detailWarnings.length > 0">
                    <span v-for="(warning, index) in detailWarnings" :key="index" class="warning-line">{{ warning }}</span>
                  </template>
                  <template v-else>无</template>
                </dd>
              </dl>
            </div>
            <div class="detail-block span-2">
              <div class="block-title">来源版本（随快照固化）</div>
              <div class="provenance-grid">
                <div><span>算法版本</span><strong>{{ detail.provenance.algorithmVersion }}</strong></div>
                <div><span>规则版本</span><strong>{{ detail.provenance.ruleVersion }}</strong></div>
                <div><span>历法库</span><strong>{{ detail.provenance.calendarLibrary }}</strong></div>
                <div><span>时区数据</span><strong>{{ detail.provenance.timezoneData }}</strong></div>
                <div><span>节气参考时区</span><strong>{{ detail.provenance.solarTermZone }}</strong></div>
                <div><span>数据版本</span><strong>{{ detail.provenance.dataVersion }}</strong></div>
              </div>
            </div>
          </div>
          <p class="preview-foot">
            历史记录为只读快照：规则或资料升级不会改写已保存结果；如需按新版本重算，请重新预览并保存为新记录（新 ID）。
          </p>
        </template>
      </div>
    </section>
  </div>
</template>

<style scoped>
.calendar-view {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
}

.calendar-top-grid {
  display: grid;
  grid-template-columns: minmax(340px, 0.95fr) minmax(0, 1.05fr);
  gap: 16px;
  align-items: start;
}

.associate-row {
  display: flex;
  flex-direction: column;
  gap: 5px;
  margin-top: 12px;
}

.associate-hint {
  margin: 0;
}

.action-error {
  margin-top: 11px;
}

.preview-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 15px 18px 14px;
}

.preview-card > .card-head {
  margin-bottom: 11px;
}

.preview-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 10px;
}

.result-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.result-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  padding: 8px 11px 7px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.44);
}

.result-item.span-2 {
  grid-column: span 2;
}

.result-label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  color: var(--ink-mute);
  font-size: 10px;
  letter-spacing: 0.05em;
}

.result-label small {
  color: rgba(120, 131, 143, 0.82);
  font-size: 9px;
  letter-spacing: 0;
}

.result-value {
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 700;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.result-value.mono {
  font-family: var(--font-mono);
  font-size: 14px;
  letter-spacing: -0.01em;
}

.result-value.uncertain {
  color: #7a5a24;
  font-size: 13px;
}

.result-sub {
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.warnings-box {
  margin-top: 10px;
  padding: 8px 11px 7px;
  border: 1px solid rgba(169, 135, 79, 0.28);
  border-radius: 10px;
  background: rgba(241, 233, 216, 0.62);
  color: #6e5322;
}

.warnings-title {
  margin-bottom: 2px;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.warnings-box ul {
  margin: 0;
  padding-left: 16px;
  font-size: 10.5px;
  line-height: 1.6;
}

.provenance-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.preview-foot {
  margin: 9px 0 0;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.6;
}

.preview-foot code {
  padding: 0 3px;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.6);
  font-family: var(--font-mono);
  font-size: 10px;
}

.records-card,
.detail-card {
  min-width: 0;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 9px;
  margin-bottom: 5px;
}

.filter-row .r1-field {
  flex: 1 1 180px;
}

.filter-actions {
  display: flex;
  flex: none;
  align-items: center;
  gap: 7px;
}

.filter-actions .btn {
  height: 36px;
  padding: 0 12px;
  font-size: 12px;
}

.filter-hint {
  margin: 0 0 10px;
}

.record-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.record-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 11px;
  width: 100%;
  padding: 9px 11px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.42);
  text-align: left;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.record-row:hover {
  border-color: var(--line-strong);
  background: var(--card-strong);
}

.record-row.active {
  border-color: rgba(76, 127, 113, 0.42);
  background: rgba(228, 238, 232, 0.5);
}

.record-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.record-title {
  color: var(--ink);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.record-sub {
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.record-side {
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: flex-end;
  gap: 5px;
}

.record-time {
  color: var(--ink-mute);
  font-family: var(--font-mono);
  font-size: 9.5px;
  white-space: nowrap;
}

.detail-card {
  border-color: rgba(76, 127, 113, 0.22);
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.detail-block {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.42);
}

.detail-block.span-2 {
  grid-column: span 2;
}

.block-title {
  margin-bottom: 6px;
  color: var(--ink-2);
  font-family: var(--font-serif);
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.kv-list {
  display: grid;
  grid-template-columns: 108px minmax(0, 1fr);
  gap: 4px 9px;
  margin: 0;
}

.kv-list dt {
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.6;
}

.kv-list dd {
  margin: 0;
  color: var(--ink-2);
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.warning-line {
  display: block;
  color: #6e5322;
}

.provenance-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 7px;
}

.provenance-grid > div {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 6px 8px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(244, 239, 227, 0.55);
}

.provenance-grid span {
  color: var(--ink-mute);
  font-size: 9.5px;
  letter-spacing: 0.04em;
}

.provenance-grid strong {
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 10px;
  font-weight: 600;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.text-btn {
  flex: none;
  margin-left: auto;
  padding: 0 2px;
  border: 0;
  background: transparent;
  color: var(--cinnabar-dark);
  font-size: 11.5px;
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}

@media (max-width: 1180px) {
  .calendar-top-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 760px) {
  .result-grid,
  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .result-item.span-2,
  .detail-block.span-2 {
    grid-column: span 1;
  }

  .provenance-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .record-row {
    flex-direction: column;
  }

  .record-side {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
    width: 100%;
  }

  .preview-card {
    padding-right: 13px;
    padding-left: 13px;
  }
}
</style>
