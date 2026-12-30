<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import {
  CalendarDays,
  Check,
  Clock3,
  CloudOff,
  Copy,
  Cpu,
  Database,
  FlaskConical,
  HardDrive,
  KeyRound,
  Layers,
  PackageCheck,
  ShieldAlert,
  ShieldCheck,
  UsersRound,
} from "lucide-vue-next";
import type { Status } from "../lib/platform";
import { formatClock, formatDateTime } from "../lib/format";
import { integrityLabel, keySourceLabel } from "../lib/domain";

const props = defineProps<{
  status: Status;
  syncedAt: Date | null;
}>();

const localTimeText = computed(() => formatDateTime(props.status.localTime));
const syncedText = computed(() => (props.syncedAt ? formatClock(props.syncedAt) : "—"));
const dataPackage = computed(() => props.status.dataPackage);
const packageIntegrity = computed(() => integrityLabel(dataPackage.value.integrity));
const packageOk = computed(() => dataPackage.value.installed && dataPackage.value.integrity === "verified");
const packageInvalid = computed(() => dataPackage.value.installed && dataPackage.value.integrity === "invalid");
const keySource = computed(() => keySourceLabel(props.status.encryptionKeySource));
const keySourceShort = computed(() => {
  if (props.status.encryptionKeySource === "environment") return "环境变量";
  if (props.status.encryptionKeySource === "file") return "desktop.key（0600）";
  return "未知";
});

type CopyState = "idle" | "copied" | "failed";
const copyState = ref<CopyState>("idle");
let copyTimer: number | undefined;

const copyTitle = computed(() => {
  if (copyState.value === "copied") return "已复制 SQLite 路径";
  if (copyState.value === "failed") return "复制失败，请手动选中路径复制";
  return "复制 SQLite 路径";
});

async function copyPath(): Promise<void> {
  const text = props.status.localDatabasePath;
  let ok = false;
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      ok = true;
    }
  } catch {
    ok = false;
  }
  if (!ok) {
    // WebView2 may deny the async clipboard API; fall back to the legacy path.
    try {
      const helper = document.createElement("textarea");
      helper.value = text;
      helper.setAttribute("readonly", "");
      helper.style.position = "fixed";
      helper.style.top = "-1000px";
      helper.style.opacity = "0";
      document.body.appendChild(helper);
      helper.select();
      ok = document.execCommand("copy");
      document.body.removeChild(helper);
    } catch {
      ok = false;
    }
  }
  copyState.value = ok ? "copied" : "failed";
  if (copyTimer !== undefined) window.clearTimeout(copyTimer);
  copyTimer = window.setTimeout(() => {
    copyState.value = "idle";
  }, 1800);
}

onBeforeUnmount(() => {
  if (copyTimer !== undefined) window.clearTimeout(copyTimer);
});
</script>

<template>
  <section class="card status-card" aria-labelledby="status-title">
    <header class="status-head">
      <div class="card-head">
        <span class="icon-tile ink" aria-hidden="true"><Database :size="17" /></span>
        <div>
          <h2 id="status-title">本地服务状态</h2>
          <p>PlatformService.Status() · Go 绑定实时返回 · 本地 SQLite / 离线</p>
        </div>
      </div>
      <div class="status-pills">
        <span class="pill pill-ok"><span class="dot" aria-hidden="true"></span>服务运行正常</span>
        <span class="pill pill-muted" title="最近同步时间">
          <Clock3 :size="11" aria-hidden="true" />最近同步 {{ syncedText }}
        </span>
      </div>
    </header>

    <div class="source-row" aria-label="数据来源">
      <span class="source-chip local">
        <ShieldCheck :size="12" aria-hidden="true" />
        本地来源：本机 SQLite · 离线可用
      </span>
      <span class="source-chip remote">
        <CloudOff :size="12" aria-hidden="true" />
        云端来源：R1 未实现（账号 / 上传 / 同步 / 回滚均禁用）
      </span>
    </div>

    <div class="metric-row">
      <div class="metric">
        <span class="metric-label"><UsersRound :size="13" aria-hidden="true" />本地档案</span>
        <div class="metric-value">
          {{ status.profileCount }}<small>份</small>
        </div>
        <span class="metric-sub">local_profiles · AES-256-GCM 加密</span>
      </div>
      <div class="metric">
        <span class="metric-label"><CalendarDays :size="13" aria-hidden="true" />历法快照</span>
        <div class="metric-value">
          {{ status.calendarRecordCount }}<small>条</small>
        </div>
        <span class="metric-sub">local_calendar_records · 只读不可变</span>
      </div>
      <div class="metric">
        <span class="metric-label"><FlaskConical :size="13" aria-hidden="true" />离线验证</span>
        <div class="metric-value">
          {{ status.verificationRunCount }}<small>次</small>
        </div>
        <span class="metric-sub">local_verification_runs · 内置黄金样例</span>
      </div>
      <div class="metric">
        <span class="metric-label"><Layers :size="13" aria-hidden="true" />R0 诊断</span>
        <div class="metric-value">
          {{ status.diagnosticCount }}<small>条</small>
        </div>
        <span class="metric-sub">local_diagnostics · R0 数据保留</span>
      </div>
    </div>

    <div class="package-strip" :class="{ ok: packageOk, invalid: packageInvalid }">
      <span class="package-icon" aria-hidden="true">
        <PackageCheck v-if="packageOk" :size="16" />
        <ShieldAlert v-else-if="packageInvalid" :size="16" />
        <PackageCheck v-else :size="16" />
      </span>
      <div class="package-text">
        <template v-if="dataPackage.installed">
          <div class="package-title">
            本地数据包 <strong>v{{ dataPackage.packageVersion }}</strong>
            <span class="r1-tag" :class="packageOk ? 'ok' : 'danger'">{{ packageIntegrity }}</span>
            <span class="r1-tag muted">本地下载 · 非云同步</span>
          </div>
          <div class="package-sub">
            {{ dataPackage.recordCount }} 条记录 / {{ dataPackage.datasetCount }} 个数据集 · 下载于 {{ formatDateTime(dataPackage.downloadedAt) }}
            <template v-if="dataPackage.integrityMessage"> · {{ dataPackage.integrityMessage }}</template>
          </div>
        </template>
        <template v-else>
          <div class="package-title">
            尚未安装本地数据包
            <span class="r1-tag muted">非云同步</span>
          </div>
          <div class="package-sub">需由用户在“本地数据包”页填写 URL 与 SHA-256，由 Go 下载并校验通过后才入库；R1 不内置、不预置任何数据包。</div>
        </template>
      </div>
    </div>

    <div class="path-row">
      <span class="path-label"><HardDrive :size="14" aria-hidden="true" />SQLite 路径</span>
      <code class="path" :title="status.localDatabasePath">{{ status.localDatabasePath }}</code>
      <button
        type="button"
        class="copy-btn"
        :class="copyState"
        :title="copyTitle"
        :aria-label="copyTitle"
        @click="copyPath"
      >
        <Check v-if="copyState === 'copied'" :size="14" aria-hidden="true" />
        <Copy v-else :size="14" aria-hidden="true" />
      </button>
    </div>

    <div class="meta-grid">
      <div class="meta-item" title="local_meta.schema_version 与 PRAGMA user_version">
        <span class="meta-label">Schema 版本</span>
        <span class="meta-value">v{{ status.schemaVersion }} · R1</span>
      </div>
      <div class="meta-item" title="离线模式：不监听端口，不调用 AI；仅用户发起的数据包下载使用网络">
        <span class="meta-label">离线模式</span>
        <span class="meta-value celadon">
          <span class="ok-dot" aria-hidden="true"></span>{{ status.offlineMode ? "已启用" : "未启用" }}
        </span>
      </div>
      <div class="meta-item" title="个人数据 AES-256-GCM 设备密钥来源">
        <span class="meta-label">加密密钥来源</span>
        <span class="meta-value key-source" :title="keySource"><KeyRound :size="11" aria-hidden="true" />{{ keySourceShort }}</span>
      </div>
      <div class="meta-item">
        <span class="meta-label">应用版本</span>
        <span class="meta-value">v{{ status.appVersion }}</span>
      </div>
      <div class="meta-item" title="pkg/core/calendar.AlgorithmVersion">
        <span class="meta-label">历法算法版本</span>
        <span class="meta-value mono">v{{ status.calendarAlgorithmVersion }}</span>
      </div>
      <div class="meta-item" title="pkg/core/calendar.RuleVersion">
        <span class="meta-label">历法规则版本</span>
        <span class="meta-value mono">v{{ status.calendarRuleVersion }}</span>
      </div>
      <div class="meta-item" title="历法依赖与内嵌时区数据">
        <span class="meta-label">历法库 / 时区数据</span>
        <span class="meta-value mono small" :title="`${status.calendarLibrary} · ${status.calendarTimezoneData}`">
          {{ status.calendarLibrary }} · {{ status.calendarTimezoneData }}
        </span>
      </div>
      <div class="meta-item">
        <span class="meta-label">本地时间</span>
        <span class="meta-value mono" :title="status.localTime">{{ localTimeText }}</span>
      </div>
    </div>

    <div class="core-foot">
      <span><Cpu :size="11" aria-hidden="true" />R0 工程核心 samplecalc：算法 v{{ status.algorithmVersion }} / 规则 v{{ status.ruleVersion }}</span>
      <span aria-hidden="true">·</span>
      <span>R1 历法核心 pkg/core/calendar：算法 v{{ status.calendarAlgorithmVersion }} / 规则 v{{ status.calendarRuleVersion }}</span>
    </div>
  </section>
</template>

<style scoped>
.status-card {
  padding: 14px 20px 11px;
}

.status-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 9px;
}

.status-pills {
  display: flex;
  flex: none;
  align-items: center;
  gap: 7px;
}

.pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 9px;
  border-radius: 999px;
  font-size: 10.5px;
  letter-spacing: 0.03em;
  white-space: nowrap;
}

.pill-ok {
  border: 1px solid rgba(76, 127, 113, 0.2);
  background: var(--celadon-soft);
  color: var(--celadon-dark);
  font-weight: 600;
}

.pill-ok .dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #3e9a77;
}

.pill-muted {
  border: 1px solid var(--line);
  background: rgba(255, 255, 255, 0.42);
  color: var(--ink-mute);
  font-family: var(--font-mono);
}

.source-row {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-bottom: 10px;
}

.source-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border: 1px solid var(--line);
  border-radius: 8px;
  font-size: 10.5px;
  line-height: 1.5;
}

.source-chip.local {
  border-color: rgba(76, 127, 113, 0.24);
  background: rgba(228, 238, 232, 0.62);
  color: var(--celadon-dark);
  font-weight: 600;
}

.source-chip.remote {
  border-style: dashed;
  background: rgba(244, 239, 227, 0.6);
  color: var(--ink-mute);
}

.metric-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 9px;
  margin-bottom: 9px;
}

.metric {
  position: relative;
  min-width: 0;
  padding: 8px 13px 7px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.74), rgba(249, 245, 237, 0.55));
}

.metric::before {
  content: "";
  position: absolute;
  top: 12px;
  bottom: 12px;
  left: 0;
  width: 2px;
  border-radius: 2px;
  background: var(--celadon);
  opacity: 0.75;
}

.metric:nth-child(1)::before {
  background: var(--cinnabar);
}

.metric:nth-child(3)::before {
  background: var(--gold);
}

.metric-label {
  display: flex;
  align-items: center;
  gap: 5px;
  color: var(--ink-mute);
  font-size: 10.5px;
  letter-spacing: 0.06em;
}

.metric-label svg {
  flex: none;
}

.metric-value {
  display: flex;
  align-items: baseline;
  gap: 4px;
  margin-top: 1px;
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 23px;
  font-variant-numeric: tabular-nums;
  font-weight: 700;
  letter-spacing: -0.01em;
  line-height: 1.15;
}

.metric-value small {
  color: var(--ink-mute);
  font-family: var(--font-sans);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0;
}

.metric-sub {
  display: block;
  margin-top: 1px;
  overflow: hidden;
  color: rgba(83, 97, 113, 0.64);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.01em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.package-strip {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-bottom: 8px;
  padding: 7px 11px;
  border: 1px dashed var(--line-strong);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.36);
}

.package-strip.ok {
  border-style: solid;
  border-color: rgba(76, 127, 113, 0.22);
  background: rgba(228, 238, 232, 0.45);
}

.package-strip.invalid {
  border-style: solid;
  border-color: rgba(176, 62, 42, 0.28);
  background: rgba(246, 231, 224, 0.55);
}

.package-icon {
  display: inline-flex;
  flex: none;
  align-items: center;
  margin-top: 1px;
  color: var(--ink-mute);
}

.package-strip.ok .package-icon {
  color: var(--celadon-dark);
}

.package-strip.invalid .package-icon {
  color: var(--cinnabar);
}

.package-text {
  min-width: 0;
}

.package-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.5;
}

.package-title strong {
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 700;
}

.package-sub {
  margin-top: 2px;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.path-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  padding: 5px 8px 5px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(244, 239, 227, 0.68);
}

.path-label {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 6px;
  color: var(--ink-soft);
  font-size: 11px;
  letter-spacing: 0.02em;
}

.path-label svg {
  flex: none;
  color: var(--ink-mute);
}

.path {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 11.5px;
  text-overflow: ellipsis;
  user-select: all;
  white-space: nowrap;
}

.copy-btn {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 27px;
  height: 27px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--ink-mute);
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.copy-btn:hover {
  border-color: var(--line);
  background: var(--card-strong);
  color: var(--ink);
}

.copy-btn.copied {
  color: var(--celadon-dark);
}

.copy-btn.failed {
  color: var(--cinnabar);
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.meta-item {
  min-width: 0;
  padding: 6px 10px 5px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.42);
}

.meta-label {
  display: block;
  margin-bottom: 2px;
  color: var(--ink-mute);
  font-size: 10px;
  letter-spacing: 0.06em;
}

.meta-value {
  display: flex;
  align-items: center;
  gap: 5px;
  overflow: hidden;
  color: var(--ink-2);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meta-value.mono {
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0;
}

.meta-value.mono.small {
  font-size: 10px;
}

.meta-value.celadon {
  color: var(--celadon-dark);
}

.meta-value.key-source {
  font-size: 10.5px;
}

.meta-value.key-source svg {
  flex: none;
  color: var(--gold);
}

.ok-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #3e9a77;
}

.core-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  margin-top: 9px;
  padding-top: 8px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10px;
  line-height: 1.6;
}

.core-foot span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

@media (max-width: 1080px) {
  .metric-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .meta-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .status-head {
    flex-wrap: wrap;
  }

  .metric-row {
    grid-template-columns: 1fr;
  }

  .path-label {
    font-size: 10.5px;
  }
}
</style>
