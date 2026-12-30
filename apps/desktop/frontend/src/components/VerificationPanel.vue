<script setup lang="ts">
import { onMounted, ref } from "vue";
import {
  CheckCircle2,
  CircleAlert,
  FlaskConical,
  History,
  LoaderCircle,
  Play,
  ShieldCheck,
  XCircle,
} from "lucide-vue-next";
import {
  errorMessage,
  listVerificationRuns,
  runOfflineVerification,
  type VerificationRun,
} from "../lib/platform";
import { formatDateTime } from "../lib/format";

const emit = defineEmits<{
  changed: [];
  notify: [message: string];
}>();

const runs = ref<VerificationRun[]>([]);
const selected = ref<VerificationRun | null>(null);
const loading = ref(true);
const running = ref(false);
const loadError = ref("");
const runError = ref("");

function categoryLabel(category: string): string {
  if (category === "calendar") return "历法";
  if (category === "sample") return "工程样例";
  return category;
}

async function loadRuns(selectLatest: boolean): Promise<void> {
  loading.value = true;
  try {
    const next = await listVerificationRuns(10);
    runs.value = next;
    loadError.value = "";
    if (selectLatest || !selected.value) {
      selected.value = next[0] ?? null;
    }
  } catch (error) {
    loadError.value = errorMessage(error);
  } finally {
    loading.value = false;
  }
}

async function run(): Promise<void> {
  if (running.value) return;
  running.value = true;
  runError.value = "";
  try {
    const result = await runOfflineVerification();
    selected.value = result;
    await loadRuns(false);
    emit("changed");
    emit(
      "notify",
      result.passed
        ? `离线验证通过：${result.passedCount}/${result.total} 项`
        : `离线验证完成但有失败：${result.failedCount} 项失败`,
    );
  } catch (error) {
    runError.value = errorMessage(error);
  } finally {
    running.value = false;
  }
}

onMounted(() => {
  void loadRuns(true);
});
</script>

<template>
  <section class="verification-wrap" aria-label="离线验证">
    <div class="card verify-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile celadon" aria-hidden="true"><ShieldCheck :size="17" /></span>
          <div>
            <h2>R1 离线验证</h2>
            <p>Go 服务内置只读黄金样例 · 断网可用 · 不接收脚本上传</p>
          </div>
        </div>
        <div class="verify-actions">
          <span class="r1-tag ok">内置样例</span>
          <button type="button" class="btn btn-primary verify-run" :disabled="running" @click="run">
            <LoaderCircle v-if="running" :size="15" class="spin" aria-hidden="true" />
            <Play v-else :size="15" aria-hidden="true" />
            {{ running ? "运行中…" : "运行离线验证" }}
          </button>
        </div>
      </header>

      <div class="r1-section-body">
        <div class="verify-note">
          <FlaskConical :size="14" aria-hidden="true" />
          <span>
            样例来自根模块 <code>pkg/core/calendar</code> 的测试基线与 <code>pkg/core/samplecalc</code> 工程向量；验收合格只代表 R1 历法底座与工程链路，不代表 R2/R4 命理业务。
          </span>
        </div>

        <div v-if="runError" class="r1-error verify-alert" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ runError }}</span>
        </div>

        <div v-if="loading && !selected" class="r1-empty">
          <strong>正在读取离线验证记录…</strong>
        </div>

        <template v-else-if="selected">
          <div class="summary" :class="{ passed: selected.passed, failed: !selected.passed }">
            <div class="summary-main">
              <span class="summary-icon" aria-hidden="true">
                <CheckCircle2 v-if="selected.passed" :size="26" />
                <XCircle v-else :size="26" />
              </span>
              <div>
                <div class="summary-title">{{ selected.passed ? "全部通过" : "存在失败用例" }}</div>
                <div class="summary-sub">
                  运行于 {{ formatDateTime(selected.runAt) }} · 应用 v{{ selected.appVersion }} · schema v{{ selected.schemaVersion }}
                </div>
              </div>
            </div>
            <div class="summary-counts">
              <div>
                <strong>{{ selected.passedCount }}</strong>
                <span>通过</span>
              </div>
              <div :class="{ danger: selected.failedCount > 0 }">
                <strong>{{ selected.failedCount }}</strong>
                <span>失败</span>
              </div>
              <div>
                <strong>{{ selected.total }}</strong>
                <span>用例</span>
              </div>
            </div>
          </div>

          <div class="version-row">
            <span class="r1-tag muted">历法算法 v{{ selected.algorithmVersion }} / 规则 v{{ selected.ruleVersion }}</span>
            <span class="r1-tag muted">samplecalc v{{ selected.sampleAlgorithmVersion }} / v{{ selected.sampleRuleVersion }}</span>
            <span class="r1-tag muted">run {{ selected.id.slice(0, 8) }}</span>
          </div>

          <ul class="item-list">
            <li
              v-for="item in selected.items ?? []"
              :key="item.id"
              class="verify-item"
              :class="{ failed: !item.passed }"
            >
              <div class="item-head">
                <CheckCircle2 v-if="item.passed" :size="15" class="item-ok" aria-hidden="true" />
                <XCircle v-else :size="15" class="item-fail" aria-hidden="true" />
                <span class="item-name">{{ item.name }}</span>
                <span class="r1-tag muted">{{ categoryLabel(item.category) }}</span>
                <span class="r1-tag" :class="item.passed ? 'ok' : 'danger'">{{ item.passed ? "通过" : "失败" }}</span>
              </div>
              <div class="item-lines">
                <div><span class="line-label">期望</span>{{ item.expected }}</div>
                <div><span class="line-label">实际</span>{{ item.actual }}</div>
              </div>
              <div class="item-id">{{ item.id }}</div>
            </li>
          </ul>
        </template>

        <div v-else class="r1-empty">
          <strong>尚未运行离线验证</strong>
          <span>点击“运行离线验证”，由 Go 服务执行内置样例并写入本机 SQLite；不需要网络。</span>
        </div>
      </div>
    </div>

    <div class="card history-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile ink" aria-hidden="true"><History :size="16" /></span>
          <div>
            <h2>运行历史</h2>
            <p>local_verification_runs · 最近 10 次</p>
          </div>
        </div>
      </header>
      <div class="r1-section-body">
        <div v-if="loadError" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ loadError }}</span>
          <button type="button" class="text-btn" @click="loadRuns(true)">重试</button>
        </div>
        <div v-else-if="runs.length === 0" class="r1-empty">
          <span>暂无持久化运行记录。</span>
        </div>
        <ul v-else class="run-list">
          <li v-for="item in runs" :key="item.id">
            <button
              type="button"
              class="run-row"
              :class="{ active: selected?.id === item.id }"
              @click="selected = item"
            >
              <span class="run-dot" :class="{ pass: item.passed, fail: !item.passed }" aria-hidden="true"></span>
              <span class="run-main">
                <span class="run-time">{{ formatDateTime(item.runAt) }}</span>
                <span class="run-sub">{{ item.passedCount }}/{{ item.total }} 通过 · v{{ item.appVersion }} · schema v{{ item.schemaVersion }}</span>
              </span>
              <span class="r1-tag" :class="item.passed ? 'ok' : 'danger'">{{ item.passed ? "通过" : "失败" }}</span>
            </button>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<style scoped>
.verification-wrap {
  display: grid;
  grid-template-columns: minmax(0, 1.65fr) minmax(250px, 0.75fr);
  gap: 16px;
  align-items: start;
  margin-top: 12px;
}

.verify-card,
.history-card {
  min-width: 0;
}

.verify-actions {
  display: flex;
  flex: none;
  align-items: center;
  gap: 8px;
}

.verify-run {
  height: 34px;
  padding: 0 13px;
  font-size: 12px;
}

.verify-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-bottom: 10px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(244, 239, 227, 0.62);
  color: var(--ink-soft);
  font-size: 11px;
  line-height: 1.6;
}

.verify-note svg {
  flex: none;
  margin-top: 1px;
  color: var(--celadon-dark);
}

.verify-note code {
  padding: 0 3px;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.6);
  font-family: var(--font-mono);
  font-size: 10px;
}

.verify-alert {
  margin-bottom: 10px;
}

.summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid rgba(76, 127, 113, 0.24);
  border-radius: 12px;
  background: linear-gradient(180deg, rgba(228, 238, 232, 0.72), rgba(251, 248, 241, 0.72));
}

.summary.failed {
  border-color: rgba(176, 62, 42, 0.28);
  background: linear-gradient(180deg, rgba(246, 231, 224, 0.72), rgba(251, 248, 241, 0.72));
}

.summary-main {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.summary-icon {
  display: inline-flex;
  flex: none;
  color: var(--celadon-dark);
}

.summary.failed .summary-icon {
  color: var(--cinnabar);
}

.summary-title {
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.summary-sub {
  margin-top: 2px;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.5;
}

.summary-counts {
  display: flex;
  flex: none;
  align-items: center;
  gap: 16px;
}

.summary-counts > div {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 40px;
}

.summary-counts strong {
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 21px;
  font-variant-numeric: tabular-nums;
  font-weight: 700;
  line-height: 1.15;
}

.summary-counts span {
  color: var(--ink-mute);
  font-size: 10px;
  letter-spacing: 0.05em;
}

.summary-counts > div.danger strong {
  color: var(--cinnabar);
}

.version-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 9px 0 10px;
}

.item-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.verify-item {
  padding: 8px 11px 7px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.44);
}

.verify-item.failed {
  border-color: rgba(176, 62, 42, 0.3);
  background: rgba(246, 231, 224, 0.45);
}

.item-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.item-ok {
  flex: none;
  color: var(--celadon-dark);
}

.item-fail {
  flex: none;
  color: var(--cinnabar);
}

.item-name {
  flex: 1;
  min-width: 140px;
  color: var(--ink-2);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
}

.item-lines {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 4px;
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.line-label {
  display: inline-block;
  min-width: 34px;
  margin-right: 4px;
  color: var(--ink-mute);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.06em;
}

.item-id {
  margin-top: 3px;
  color: rgba(120, 131, 143, 0.82);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.01em;
}

.run-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.run-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 9px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.42);
  text-align: left;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.run-row:hover {
  border-color: var(--line-strong);
  background: var(--card-strong);
}

.run-row.active {
  border-color: rgba(76, 127, 113, 0.4);
  background: rgba(228, 238, 232, 0.5);
}

.run-dot {
  flex: none;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--ink-mute);
}

.run-dot.pass {
  background: #3e9a77;
}

.run-dot.fail {
  background: var(--cinnabar);
}

.run-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.run-time {
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 600;
}

.run-sub {
  margin-top: 1px;
  color: var(--ink-mute);
  font-size: 9.5px;
  line-height: 1.45;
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
  .verification-wrap {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 760px) {
  .r1-section-head {
    flex-wrap: wrap;
  }

  .verify-actions {
    width: 100%;
    justify-content: space-between;
  }
}
</style>
