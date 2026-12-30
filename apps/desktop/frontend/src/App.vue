<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { CircleCheck, FlaskConical, RefreshCw, TriangleAlert } from "lucide-vue-next";
import AppSidebar from "./components/AppSidebar.vue";
import TopBar from "./components/TopBar.vue";
import StatusOverview from "./components/StatusOverview.vue";
import DiagnosticsPanel from "./components/DiagnosticsPanel.vue";
import ProfilesPanel from "./components/ProfilesPanel.vue";
import CalendarPanel from "./components/CalendarPanel.vue";
import DataPackagePanel from "./components/DataPackagePanel.vue";
import VerificationPanel from "./components/VerificationPanel.vue";
import ConnectionFallback from "./components/ConnectionFallback.vue";
import LoadingSkeleton from "./components/LoadingSkeleton.vue";
import {
  APP_VERSION,
  HISTORY_LIMIT,
  errorMessage,
  fetchChecks,
  fetchStatus,
  type CheckRecord,
  type Status,
} from "./lib/platform";
import { VIEW_META, type ViewKey } from "./lib/navigation";

type SyncMode = "initial" | "refresh" | "retry";

const activeView = ref<ViewKey>("overview");
const status = ref<Status | null>(null);
const records = ref<CheckRecord[]>([]);
const loading = ref(true);
const refreshing = ref(false);
const fatalError = ref<string | null>(null);
const syncError = ref<string | null>(null);
const listError = ref<string | null>(null);
const lastSyncedAt = ref<Date | null>(null);
const recentId = ref<string | null>(null);
const toastMessage = ref("");
const contentRef = ref<HTMLElement | null>(null);

const connected = computed(() => status.value !== null && fatalError.value === null);
const topVersion = computed(() => status.value?.appVersion ?? APP_VERSION);
const viewMeta = computed(() => VIEW_META[activeView.value]);
const isR0 = computed(() => activeView.value === "r0");

let recentTimer: number | undefined;
let toastTimer: number | undefined;

function showToast(message: string): void {
  toastMessage.value = message;
  if (toastTimer !== undefined) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    toastMessage.value = "";
  }, 3200);
}

function markRecent(id: string): void {
  recentId.value = id;
  if (recentTimer !== undefined) window.clearTimeout(recentTimer);
  recentTimer = window.setTimeout(() => {
    recentId.value = null;
  }, 2600);
}

function selectView(view: ViewKey): void {
  if (activeView.value === view) return;
  activeView.value = view;
  void nextTick(() => {
    if (contentRef.value) contentRef.value.scrollTop = 0;
  });
}

/** R1 panels call this after any mutation so Status (counts, package state) stays fresh. */
function handleChanged(): void {
  void syncFromService("refresh");
}

/**
 * Pulls Status + ListChecks over the generated Wails bindings.
 * - initial: show skeleton until the first answer arrives.
 * - refresh: keep the workbench visible, surface failures as a warning.
 * - retry: keep the fallback card visible with a spinner until it recovers.
 */
async function syncFromService(mode: SyncMode = "refresh"): Promise<void> {
  if (mode === "refresh") {
    if (refreshing.value || loading.value) return;
    refreshing.value = true;
  } else {
    loading.value = true;
  }
  try {
    const nextStatus = await fetchStatus();
    status.value = nextStatus;
    fatalError.value = null;
    syncError.value = null;
    try {
      records.value = await fetchChecks(HISTORY_LIMIT);
      listError.value = null;
    } catch (error) {
      listError.value = errorMessage(error);
    }
    lastSyncedAt.value = new Date();
  } catch (error) {
    const message = errorMessage(error);
    if (status.value) {
      // A refresh failed after a successful connection: never wipe good data.
      syncError.value = message;
    } else {
      fatalError.value = message;
    }
  } finally {
    loading.value = false;
    refreshing.value = false;
  }
}

/**
 * Called after RecordCheck succeeded. Insert optimistically so the new row is
 * visible even if the follow-up refresh fails, then reconcile with Go.
 */
async function handleRecorded(record: CheckRecord): Promise<void> {
  records.value = [record, ...records.value.filter((item) => item.id !== record.id)].slice(0, HISTORY_LIMIT);
  if (status.value) {
    status.value = {
      ...status.value,
      diagnosticCount: status.value.diagnosticCount + 1,
      localTime: new Date().toISOString(),
    };
  }
  markRecent(record.id);
  showToast("已写入本地诊断记录（R0 工程验证）");

  const [statusResult, listResult] = await Promise.allSettled([fetchStatus(), fetchChecks(HISTORY_LIMIT)]);
  if (statusResult.status === "fulfilled") {
    status.value = statusResult.value;
    syncError.value = null;
    lastSyncedAt.value = new Date();
  } else {
    syncError.value = `记录已写入，但状态刷新失败：${errorMessage(statusResult.reason)}`;
  }
  if (listResult.status === "fulfilled") {
    records.value = listResult.value;
    listError.value = null;
  } else {
    listError.value = `记录已写入，但历史列表刷新失败：${errorMessage(listResult.reason)}`;
  }
}

onMounted(() => {
  void syncFromService("initial");
});

onBeforeUnmount(() => {
  if (recentTimer !== undefined) window.clearTimeout(recentTimer);
  if (toastTimer !== undefined) window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="app-shell">
    <AppSidebar :active="activeView" @select="selectView" />

    <div class="workspace">
      <TopBar
        :version="topVersion"
        :connected="connected"
        :section-title="viewMeta.title"
        :section-stage="viewMeta.stage"
      />

      <main ref="contentRef" class="content">
        <div class="content-inner">
          <ConnectionFallback
            v-if="fatalError"
            :error="fatalError"
            :retrying="loading"
            @retry="syncFromService('retry')"
          />

          <LoadingSkeleton v-else-if="loading && !status" />

          <template v-else-if="status">
            <section class="hero">
              <div class="hero-main">
                <div class="hero-eyebrow">{{ viewMeta.eyebrow }}</div>
                <h1>{{ viewMeta.title }}</h1>
                <p class="hero-sub">{{ viewMeta.subtitle }}</p>
              </div>
              <div class="hero-actions">
                <button
                  type="button"
                  class="btn btn-ghost hero-refresh"
                  :disabled="refreshing || loading"
                  @click="syncFromService('refresh')"
                >
                  <RefreshCw :size="14" :class="{ spin: refreshing }" aria-hidden="true" />
                  {{ refreshing ? "刷新中…" : "刷新状态" }}
                </button>
              </div>

              <svg class="hero-orbit" viewBox="0 0 200 200" fill="none" aria-hidden="true">
                <circle cx="100" cy="100" r="88" stroke="currentColor" stroke-width="0.8" opacity="0.4" />
                <circle cx="100" cy="100" r="66" stroke="currentColor" stroke-width="0.7" stroke-dasharray="1.5 6" opacity="0.38" />
                <circle cx="100" cy="100" r="44" stroke="currentColor" stroke-width="0.7" opacity="0.26" />
                <path
                  d="M100 6v20M100 174v20M6 100h20M174 100h20M33.5 33.5l14.2 14.2M152.3 152.3l14.2 14.2M166.5 33.5l-14.2 14.2M47.7 152.3l-14.2 14.2"
                  stroke="currentColor"
                  stroke-width="0.8"
                  opacity="0.4"
                />
                <path d="M100 12 172 56v88L100 188 28 144V56Z" stroke="currentColor" stroke-width="0.6" opacity="0.18" />
                <circle cx="100" cy="12" r="2.6" fill="#b03e2a" />
                <circle cx="172" cy="56" r="1.8" fill="#a9874f" />
                <circle cx="28" cy="144" r="1.8" fill="#4c7f71" />
                <circle cx="62" cy="148" r="1.3" fill="currentColor" opacity="0.55" />
                <circle cx="150" cy="70" r="1.2" fill="currentColor" opacity="0.45" />
              </svg>
            </section>

            <div class="r0-banner" :class="{ 'is-r0': isR0 }" role="note">
              <FlaskConical :size="16" class="banner-icon" aria-hidden="true" />
              <span class="banner-text">{{ viewMeta.banner }}</span>
              <span class="banner-tag">{{ viewMeta.bannerTag }}</span>
            </div>

            <div v-if="syncError" class="sync-warning" role="alert">
              <TriangleAlert :size="15" aria-hidden="true" />
              <span class="sync-warning-text">刷新失败，当前显示的是上次同步的数据：{{ syncError }}</span>
              <button
                type="button"
                class="text-btn"
                :disabled="refreshing"
                @click="syncFromService('refresh')"
              >
                重试
              </button>
            </div>

            <template v-if="activeView === 'overview'">
              <StatusOverview :status="status" :synced-at="lastSyncedAt" />

              <section class="card scope-card" aria-labelledby="scope-title">
                <header class="r1-section-head">
                  <div class="card-head">
                    <span class="icon-tile cinnabar" aria-hidden="true"><TriangleAlert :size="16" /></span>
                    <div>
                      <h2 id="scope-title">R1 范围与来源边界</h2>
                      <p>当前生效范围、本地/云端来源与未实现模块一次说明</p>
                    </div>
                  </div>
                  <span class="r1-tag warn">非正式命理业务</span>
                </header>
                <div class="r1-section-body">
                  <div class="scope-grid">
                    <div class="scope-col local">
                      <div class="scope-col-title">当前可用 · 本地 SQLite / 离线</div>
                      <ul>
                        <li>本地档案与加密出生信息版本（AES-256-GCM，只增不改）</li>
                        <li>离线历法预览与只读快照（复用 <code>pkg/core/calendar</code>）</li>
                        <li>本地数据包下载、SHA-256 校验、版本历史与离线记录查询</li>
                        <li>Go 内置黄金样例离线验证与运行记录</li>
                        <li>R0 诊断记录（schema v1 → v2 迁移保留）</li>
                      </ul>
                    </div>
                    <div class="scope-col remote">
                      <div class="scope-col-title">未实现 / 禁用 · 云端与 R2+</div>
                      <ul>
                        <li>账号、上传、云同步、跨设备冲突与删除传播（R5 规划；R1 无云端来源）</li>
                        <li>云资料更新 / 远程资料库切换与回滚（R1 仅本地下载与历史审计）</li>
                        <li>八字、占星、紫微、姓名、合盘、运势等 R2/R4 业务算法</li>
                        <li>AI 解读、报告生成（不调用任何模型）</li>
                      </ul>
                    </div>
                  </div>
                  <p class="scope-foot">
                    页面中的“本地数据包”指用户提供的 URL 经 Go 下载并校验后保存在本机 SQLite 的数据，不是云同步，也不代表已具备 R2+ 业务计算能力。历法干支为 <code>lunar-calendar-v1</code> 基线，不是八字流派结论。
                  </p>
                </div>
              </section>

              <VerificationPanel @changed="handleChanged" @notify="showToast" />
            </template>

            <ProfilesPanel
              v-else-if="activeView === 'profiles'"
              @changed="handleChanged"
              @notify="showToast"
            />

            <CalendarPanel
              v-else-if="activeView === 'calendar'"
              @changed="handleChanged"
              @notify="showToast"
            />

            <DataPackagePanel
              v-else-if="activeView === 'packages'"
              @changed="handleChanged"
              @notify="showToast"
            />

            <VerificationPanel
              v-else-if="activeView === 'verification'"
              @changed="handleChanged"
              @notify="showToast"
            />

            <template v-else-if="activeView === 'r0'">
              <section class="card r0-info-card" aria-labelledby="r0-info-title">
                <header class="r1-section-head">
                  <div class="card-head">
                    <span class="icon-tile cinnabar" aria-hidden="true"><FlaskConical :size="17" /></span>
                    <div>
                      <h2 id="r0-info-title">R0 工程验证（R1 中保留）</h2>
                      <p>local_diagnostics 与 samplecalc 版本复用保持可用；R1 schema v2 迁移保留全部 R0 诊断数据</p>
                    </div>
                  </div>
                  <span class="r1-tag ok">R0 数据保留</span>
                </header>
                <div class="r1-section-body">
                  <div class="r0-metrics">
                    <div><span>应用版本</span><strong>v{{ status.appVersion }}</strong></div>
                    <div><span>Schema 版本</span><strong>v{{ status.schemaVersion }}（R0 v1 自动迁移）</strong></div>
                    <div><span>samplecalc 算法</span><strong>v{{ status.algorithmVersion }}</strong></div>
                    <div><span>samplecalc 规则</span><strong>v{{ status.ruleVersion }}</strong></div>
                    <div><span>诊断记录</span><strong>{{ status.diagnosticCount }} 条</strong></div>
                    <div><span>SQLite</span><strong class="r0-path" :title="status.localDatabasePath">{{ status.localDatabasePath }}</strong></div>
                  </div>
                  <p class="scope-foot">
                    R0 诊断记录仅用于证明本地 SQLite 读写与 Go 核心版本复用，不是命理/占星结果。R1 的档案、历法记录与数据包使用独立表，不会改写或清空 local_diagnostics。
                  </p>
                </div>
              </section>

              <DiagnosticsPanel
                :records="records"
                :status="status"
                :list-error="listError"
                :refreshing="refreshing"
                :recent-id="recentId"
                @recorded="handleRecorded"
                @refresh="syncFromService('refresh')"
              />
            </template>

            <footer class="page-foot">
              <span>综合命理与占星平台 · {{ isR0 ? "R0 工程验证" : "R1 本地工作台" }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ isR0 ? "本地 SQLite 诊断与 Go 核心版本复用" : "本地 SQLite · AES-256-GCM · 离线优先 · 无账号 / 无云同步 · 不调用 AI" }}</span>
              <span class="page-foot-spacer"></span>
              <span>非正式命理业务 · R2+ 禁用</span>
            </footer>
          </template>
        </div>
      </main>

      <Transition name="toast">
        <div v-if="toastMessage" class="toast" role="status">
          <CircleCheck :size="15" aria-hidden="true" />
          <span>{{ toastMessage }}</span>
        </div>
      </Transition>
    </div>
  </div>
</template>

<style scoped>
.app-shell {
  display: flex;
  width: 100%;
  height: 100vh;
  height: 100dvh;
  overflow: hidden;
  background: var(--paper);
}

.workspace {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  height: 100%;
  background-color: var(--paper);
  background-image:
    radial-gradient(900px 440px at 88% -10%, rgba(76, 127, 113, 0.11), transparent 62%),
    radial-gradient(820px 420px at -8% 102%, rgba(176, 62, 42, 0.075), transparent 62%),
    radial-gradient(700px 360px at 48% 8%, rgba(169, 135, 79, 0.085), transparent 70%);
}

.content {
  position: relative;
  z-index: 1;
  flex: 1;
  padding: 11px 28px 22px;
  overflow-x: hidden;
  overflow-y: auto;
}

.content-inner {
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
}

/* ---------- hero ---------- */

.hero {
  position: relative;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 9px;
}

.hero-main {
  min-width: 0;
}

.hero-eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 3px;
  color: var(--celadon-dark);
  font-family: var(--font-mono);
  font-size: 9.5px;
  letter-spacing: 0.22em;
}

.hero-eyebrow::before {
  content: "";
  width: 18px;
  height: 1px;
  background: var(--celadon);
}

.hero h1 {
  margin: 0;
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 26px;
  font-weight: 700;
  letter-spacing: 0.05em;
  line-height: 1.2;
}

.hero-sub {
  margin: 3px 0 0;
  color: var(--ink-soft);
  font-size: 12px;
}

.hero-actions {
  position: relative;
  z-index: 2;
  display: flex;
  flex: none;
  align-items: center;
  gap: 10px;
  padding-bottom: 1px;
}

.hero-refresh {
  height: 34px;
  padding: 0 13px;
  border-radius: 9px;
  font-size: 12px;
}

.hero-orbit {
  position: absolute;
  top: -28px;
  right: 102px;
  width: 154px;
  height: 154px;
  color: var(--ink);
  opacity: 0.42;
  pointer-events: none;
}

/* ---------- banner ---------- */

.r0-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  padding: 6px 13px;
  border: 1px solid rgba(76, 127, 113, 0.22);
  border-left: 3px solid var(--celadon);
  border-radius: 12px;
  background: linear-gradient(90deg, rgba(76, 127, 113, 0.1), rgba(76, 127, 113, 0.025));
  color: #334c47;
  font-size: 12.5px;
}

.r0-banner.is-r0 {
  border-color: rgba(176, 62, 42, 0.2);
  border-left-color: var(--cinnabar);
  background: linear-gradient(90deg, rgba(176, 62, 42, 0.085), rgba(176, 62, 42, 0.025));
  color: #5d3c31;
}

.banner-icon {
  flex: none;
  color: var(--celadon-dark);
}

.r0-banner.is-r0 .banner-icon {
  color: var(--cinnabar);
}

.banner-text {
  flex: 1;
  min-width: 0;
  line-height: 1.5;
}

.banner-tag {
  flex: none;
  padding: 2px 8px;
  border: 1px solid rgba(76, 127, 113, 0.28);
  border-radius: 999px;
  background: rgba(255, 253, 248, 0.6);
  color: var(--celadon-dark);
  font-size: 10.5px;
  letter-spacing: 0.06em;
  white-space: nowrap;
}

.r0-banner.is-r0 .banner-tag {
  border-color: rgba(176, 62, 42, 0.28);
  color: var(--cinnabar-dark);
}

/* ---------- non-fatal refresh warning ---------- */

.sync-warning {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
  padding: 8px 12px;
  border: 1px solid rgba(169, 135, 79, 0.32);
  border-radius: 10px;
  background: rgba(241, 233, 216, 0.75);
  color: #6e5322;
  font-size: 11.5px;
  line-height: 1.5;
}

.sync-warning > svg {
  flex: none;
}

.sync-warning-text {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.text-btn {
  flex: none;
  padding: 0 2px;
  border: 0;
  background: transparent;
  color: var(--cinnabar-dark);
  font-size: 11.5px;
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}

.text-btn:disabled {
  opacity: 0.5;
}

/* ---------- R1 overview cards ---------- */

.scope-card {
  margin-top: 16px;
  min-width: 0;
}

.scope-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.scope-col {
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: rgba(255, 255, 255, 0.4);
}

.scope-col.local {
  border-color: rgba(76, 127, 113, 0.22);
  background: rgba(228, 238, 232, 0.36);
}

.scope-col.remote {
  border-style: dashed;
  background: rgba(244, 239, 227, 0.55);
}

.scope-col-title {
  margin-bottom: 5px;
  color: var(--ink-2);
  font-family: var(--font-serif);
  font-size: 12.5px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.scope-col ul {
  margin: 0;
  padding-left: 16px;
  color: var(--ink-soft);
  font-size: 11px;
  line-height: 1.7;
}

.scope-col li + li {
  margin-top: 1px;
}

.scope-col code,
.scope-foot code {
  padding: 0 3px;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.6);
  font-family: var(--font-mono);
  font-size: 9.5px;
}

.scope-foot {
  margin: 9px 0 0;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.65;
}

.r0-info-card {
  min-width: 0;
}

.r0-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.r0-metrics > div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  padding: 7px 10px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.42);
}

.r0-metrics span {
  color: var(--ink-mute);
  font-size: 9.5px;
  letter-spacing: 0.05em;
}

.r0-metrics strong {
  overflow: hidden;
  color: var(--ink-2);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.r0-metrics .r0-path {
  font-family: var(--font-mono);
  font-size: 10px;
  font-weight: 500;
}

/* ---------- footer + toast ---------- */

.page-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10.5px;
  letter-spacing: 0.01em;
}

.page-foot-spacer {
  flex: 1;
}

.toast {
  position: absolute;
  right: 28px;
  bottom: 22px;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  background: #1d2b3a;
  box-shadow: 0 14px 34px -12px rgba(16, 26, 36, 0.55);
  color: #f6f0e5;
  font-size: 12.5px;
  letter-spacing: 0.01em;
}

.toast svg {
  flex: none;
  color: #9cc4b6;
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(6px);
}

/* ---------- responsive ---------- */

@media (max-width: 1180px) {
  .hero-orbit {
    right: 92px;
    opacity: 0.3;
  }
}

@media (max-width: 1080px) {
  .content {
    padding: 15px 20px 24px;
  }

  .hero h1 {
    font-size: 27px;
  }

  .hero-orbit {
    display: none;
  }

  .r0-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 860px) {
  .content {
    padding: 14px 16px 22px;
  }

  .r0-banner {
    flex-wrap: wrap;
  }

  .banner-tag {
    margin-left: 26px;
  }
}

@media (max-width: 560px) {
  .hero {
    flex-wrap: wrap;
    align-items: flex-start;
  }

  .hero-orbit {
    display: none;
  }

  .page-foot-spacer {
    display: none;
  }

  .scope-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .toast {
    right: 16px;
    bottom: 16px;
    left: 16px;
  }
}
</style>
