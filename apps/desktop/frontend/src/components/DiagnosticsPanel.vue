<script setup lang="ts">
import { computed, ref } from "vue";
import {
  CircleAlert,
  History,
  Inbox,
  LoaderCircle,
  PenLine,
  RefreshCw,
  Save,
} from "lucide-vue-next";
import {
  MAX_NOTE_RUNES,
  countRunes,
  errorMessage,
  recordCheck,
  type CheckRecord,
  type Status,
} from "../lib/platform";
import { splitDateTime } from "../lib/format";

const props = defineProps<{
  records: CheckRecord[];
  status: Status | null;
  listError: string | null;
  refreshing: boolean;
  recentId: string | null;
}>();

const emit = defineEmits<{
  recorded: [record: CheckRecord];
  refresh: [];
}>();

const quickNotes = ["SQLite 读写正常", "离线模式确认", "核心版本复用验证"] as const;

const note = ref("");
const submitting = ref(false);
const formError = ref("");

const trimmed = computed(() => note.value.trim());
const runeCount = computed(() => countRunes(trimmed.value));
const overLimit = computed(() => runeCount.value > MAX_NOTE_RUNES);
const canSubmit = computed(() => !submitting.value && runeCount.value > 0 && !overLimit.value);

function applyQuickNote(text: string): void {
  note.value = text;
  formError.value = "";
}

function timeParts(value: string): { date: string; time: string } {
  return splitDateTime(value);
}

async function submit(): Promise<void> {
  if (submitting.value) return;
  const value = trimmed.value;
  if (value.length === 0) {
    formError.value = "请先填写诊断备注";
    return;
  }
  if (countRunes(value) > MAX_NOTE_RUNES) {
    formError.value = `诊断备注不能超过 ${MAX_NOTE_RUNES} 个字符`;
    return;
  }
  submitting.value = true;
  formError.value = "";
  try {
    // The Go service trims and validates again; never trust the client alone.
    const record = await recordCheck(value);
    note.value = "";
    emit("recorded", record);
  } catch (error) {
    formError.value = errorMessage(error);
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <section class="diag-grid" aria-label="诊断记录">
    <form class="card form-card" novalidate @submit.prevent="submit">
      <header class="card-head">
        <span class="icon-tile cinnabar" aria-hidden="true"><PenLine :size="16" /></span>
        <div>
          <h2>记录一条诊断</h2>
          <p>写入本机 SQLite 诊断表，验证本地读写链路。</p>
        </div>
      </header>

      <label class="field-label" for="diagnostic-note">
        <span>诊断备注</span>
        <span class="req">1–{{ MAX_NOTE_RUNES }} 个字符 · 必填</span>
      </label>
      <div class="textarea-wrap" :class="{ over: overLimit }">
        <textarea
          id="diagnostic-note"
          v-model="note"
          rows="3"
          name="note"
          placeholder="例如：SQLite 读写正常，离线模式确认"
          spellcheck="false"
          autocomplete="off"
          @keydown.ctrl.enter.prevent="submit"
          @keydown.meta.enter.prevent="submit"
        ></textarea>
        <span class="counter" :class="{ warn: overLimit }" aria-live="polite">
          {{ runeCount }} / {{ MAX_NOTE_RUNES }}
        </span>
      </div>
      <div class="field-foot">
        <span v-if="overLimit" class="field-error" role="alert">
          已超出 {{ runeCount - MAX_NOTE_RUNES }} 个字符，请精简后再写入
        </span>
        <span v-else>仅保存在本机 · 不联网 · 不涉及命理数据</span>
        <span v-if="!overLimit" class="shortcut" aria-hidden="true">
          <kbd>Ctrl</kbd> + <kbd>Enter</kbd>
        </span>
      </div>

      <div class="quick-row" role="group" aria-label="快捷填入诊断备注">
        <button
          v-for="item in quickNotes"
          :key="item"
          type="button"
          class="chip"
          @click="applyQuickNote(item)"
        >
          {{ item }}
        </button>
      </div>

      <div v-if="formError" class="inline-error" role="alert">
        <CircleAlert :size="15" aria-hidden="true" />
        <span>{{ formError }}</span>
      </div>

      <div class="form-actions">
        <button type="submit" class="btn btn-primary" :disabled="!canSubmit">
          <LoaderCircle v-if="submitting" :size="15" class="spin" aria-hidden="true" />
          <Save v-else :size="15" aria-hidden="true" />
          {{ submitting ? "写入中…" : "写入诊断记录" }}
        </button>
      </div>
    </form>

    <div class="card history-card">
      <header class="history-head">
        <div class="card-head">
          <span class="icon-tile celadon" aria-hidden="true"><History :size="16" /></span>
          <div>
            <h2>诊断历史</h2>
            <p>local_diagnostics · 按写入时间倒序 · 最多显示 50 条</p>
          </div>
        </div>
        <div class="history-actions">
          <span class="count-pill">共 {{ status ? status.diagnosticCount : records.length }} 条</span>
          <button
            type="button"
            class="icon-btn"
            :disabled="refreshing"
            title="刷新历史记录"
            aria-label="刷新历史记录"
            @click="emit('refresh')"
          >
            <RefreshCw :size="15" :class="{ spin: refreshing }" aria-hidden="true" />
          </button>
        </div>
      </header>

      <div v-if="listError" class="inline-error list-error" role="alert">
        <CircleAlert :size="15" aria-hidden="true" />
        <span>{{ listError }}</span>
        <button type="button" class="text-btn" @click="emit('refresh')">重试</button>
      </div>

      <div v-if="records.length === 0" class="empty">
        <div class="empty-icon" aria-hidden="true"><Inbox :size="22" /></div>
        <div class="empty-title">还没有诊断记录</div>
        <p>在左侧写下第一条备注，验证本机 SQLite 的写入与回读链路。</p>
      </div>

      <template v-else>
        <div class="table-wrap">
          <table class="history-table">
            <thead>
              <tr>
                <th scope="col">写入时间</th>
                <th scope="col">诊断备注</th>
                <th scope="col">记录 ID</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="record in props.records"
                :key="record.id"
                :class="{ fresh: record.id === recentId }"
              >
                <td class="cell-time">
                  <span class="time-date">{{ timeParts(record.createdAt).date }}</span>
                  <span class="time-clock">{{ timeParts(record.createdAt).time }}</span>
                </td>
                <td class="cell-note">{{ record.note }}</td>
                <td class="cell-id">
                  <code class="id-chip" :title="`完整记录 ID：${record.id}`">
                    {{ record.id.slice(0, 8) }}
                  </code>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <footer class="history-foot">
          <span>显示最近 {{ records.length }} 条</span>
          <span aria-hidden="true">·</span>
          <span>最新写入在最上方</span>
        </footer>
      </template>
    </div>
  </section>
</template>

<style scoped>
.diag-grid {
  display: grid;
  grid-template-columns: minmax(300px, 352px) minmax(0, 1fr);
  gap: 16px;
  align-items: start;
  margin-top: 12px;
}

.form-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 14px 18px 12px;
}

.form-card .card-head {
  margin-bottom: 8px;
}

.field-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
  color: var(--ink-soft);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.req {
  color: var(--ink-mute);
  font-size: 10px;
  font-weight: 400;
  letter-spacing: 0.02em;
}

.textarea-wrap {
  position: relative;
  border: 1px solid var(--line-strong);
  border-radius: 11px;
  background: var(--card-strong);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.textarea-wrap:focus-within {
  border-color: rgba(76, 127, 113, 0.65);
  box-shadow: 0 0 0 3px rgba(76, 127, 113, 0.12);
}

.textarea-wrap.over {
  border-color: rgba(176, 62, 42, 0.6);
}

.textarea-wrap.over:focus-within {
  box-shadow: 0 0 0 3px rgba(176, 62, 42, 0.12);
}

textarea {
  display: block;
  width: 100%;
  min-height: 64px;
  max-height: 140px;
  padding: 9px 12px 22px;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--ink);
  font-size: 13px;
  line-height: 1.6;
  resize: vertical;
}

textarea::placeholder {
  color: rgba(120, 131, 143, 0.8);
}

.counter {
  position: absolute;
  right: 9px;
  bottom: 7px;
  padding: 1px 5px;
  border-radius: 5px;
  background: rgba(255, 253, 248, 0.88);
  color: var(--ink-mute);
  font-family: var(--font-mono);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}

.counter.warn {
  background: var(--cinnabar-soft);
  color: var(--cinnabar);
  font-weight: 600;
}

.field-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 17px;
  margin-top: 6px;
  color: var(--ink-mute);
  font-size: 10.5px;
}

.field-error {
  color: var(--cinnabar);
  font-weight: 500;
}

.shortcut {
  flex: none;
  color: var(--ink-mute);
  font-size: 10px;
  white-space: nowrap;
}

.quick-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 5px;
}

.chip {
  padding: 3px 9px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.5);
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.4;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.chip:hover {
  border-color: rgba(76, 127, 113, 0.4);
  background: var(--card-strong);
  color: var(--celadon-dark);
}

.inline-error {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-top: 10px;
  padding: 8px 10px;
  border: 1px solid rgba(176, 62, 42, 0.22);
  border-radius: 9px;
  background: var(--cinnabar-soft);
  color: #7c2f20;
  font-size: 11.5px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.inline-error > svg {
  flex: none;
  margin-top: 1px;
}

.form-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 9px;
}

.form-actions .btn {
  flex: 1;
  height: 38px;
}

kbd {
  padding: 1px 4px;
  border: 1px solid var(--line-strong);
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.6);
  color: var(--ink-soft);
  font-family: var(--font-mono);
  font-size: 9.5px;
}

/* ---------- history ---------- */

.history-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding-top: 16px;
}

.history-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 0 18px 12px;
}

.history-actions {
  display: flex;
  flex: none;
  align-items: center;
  gap: 8px;
}

.count-pill {
  display: inline-flex;
  align-items: center;
  height: 24px;
  padding: 0 9px;
  border: 1px solid rgba(76, 127, 113, 0.18);
  border-radius: 999px;
  background: rgba(76, 127, 113, 0.08);
  color: var(--celadon-dark);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  white-space: nowrap;
}

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.55);
  color: var(--ink-soft);
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.icon-btn:hover:not(:disabled) {
  border-color: var(--line-strong);
  background: var(--card-strong);
  color: var(--ink);
}

.icon-btn:disabled {
  opacity: 0.55;
}

.list-error {
  margin: 0 18px 10px;
  align-items: center;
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

.table-wrap {
  max-height: 330px;
  overflow: auto;
  border-top: 1px solid var(--line);
}

.history-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}

.history-table th {
  position: sticky;
  top: 0;
  z-index: 2;
  padding: 8px 18px;
  border-bottom: 1px solid var(--line);
  background: #f9f5ed;
  color: var(--ink-mute);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-align: left;
}

.history-table th:nth-child(1),
.history-table td:nth-child(1) {
  width: 118px;
}

.history-table th:nth-child(3),
.history-table td:nth-child(3) {
  width: 84px;
}

.history-table td {
  padding: 8px 18px;
  border-bottom: 1px solid rgba(28, 42, 57, 0.07);
  font-size: 12.5px;
  vertical-align: top;
}

.history-table tbody tr:last-child td {
  border-bottom: 0;
}

.history-table tbody tr {
  transition: background 0.18s ease;
}

.history-table tbody tr:hover {
  background: rgba(76, 127, 113, 0.045);
}

.history-table tbody tr.fresh {
  animation: fresh-row 2.6s ease-out;
}

@keyframes fresh-row {
  0% {
    background: rgba(176, 62, 42, 0.16);
  }
  100% {
    background: transparent;
  }
}

.cell-time {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.time-date {
  display: block;
  color: var(--ink-soft);
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: -0.01em;
}

.time-clock {
  display: block;
  margin-top: 1px;
  color: var(--ink);
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
}

.cell-note {
  color: var(--ink-2);
  line-height: 1.55;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.cell-id {
  font-family: var(--font-mono);
  font-size: 10px;
}

.id-chip {
  display: inline-block;
  padding: 2px 5px;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: rgba(28, 42, 57, 0.045);
  color: var(--ink-mute);
  font-size: 10px;
  letter-spacing: 0.01em;
}

.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 38px 24px 40px;
  border-top: 1px solid var(--line);
  text-align: center;
}

.empty-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  margin-bottom: 10px;
  border: 1px dashed rgba(76, 127, 113, 0.28);
  border-radius: 13px;
  background: rgba(76, 127, 113, 0.08);
  color: var(--celadon-dark);
}

.empty-title {
  color: var(--ink-2);
  font-family: var(--font-serif);
  font-size: 14px;
  font-weight: 700;
}

.empty p {
  max-width: 280px;
  margin: 5px 0 0;
  color: var(--ink-mute);
  font-size: 11.5px;
  line-height: 1.6;
}

.history-foot {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 9px 18px 11px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10.5px;
}

@media (max-width: 1180px) {
  .diag-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 1080px) {
  .history-table th:nth-child(1),
  .history-table td:nth-child(1) {
    width: 108px;
  }

  .history-table th:nth-child(3),
  .history-table td:nth-child(3) {
    width: 76px;
  }

  .history-table th,
  .history-table td {
    padding-right: 14px;
    padding-left: 14px;
  }

  .history-head {
    padding-right: 14px;
    padding-left: 14px;
  }

  .history-foot {
    padding-right: 14px;
    padding-left: 14px;
  }
}
</style>
