<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import {
  Check,
  Clock3,
  Copy,
  Cpu,
  Database,
  HardDrive,
  Layers,
  Scale,
} from "lucide-vue-next";
import type { Status } from "../lib/platform";
import { formatClock, formatDateTime } from "../lib/format";

const props = defineProps<{
  status: Status;
  syncedAt: Date | null;
}>();

const localTimeText = computed(() => formatDateTime(props.status.localTime));
const syncedText = computed(() => (props.syncedAt ? formatClock(props.syncedAt) : "—"));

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
          <p>PlatformService.Status() · Go 绑定实时返回</p>
        </div>
      </div>
      <div class="status-pills">
        <span class="pill pill-ok"><span class="dot" aria-hidden="true"></span>服务运行正常</span>
        <span class="pill pill-muted" title="最近同步时间">
          <Clock3 :size="11" aria-hidden="true" />最近同步 {{ syncedText }}
        </span>
      </div>
    </header>

    <div class="metric-row">
      <div class="metric">
        <span class="metric-label"><Layers :size="13" aria-hidden="true" />诊断记录</span>
        <div class="metric-value">
          {{ status.diagnosticCount }}<small>条</small>
        </div>
        <span class="metric-sub">local_diagnostics</span>
      </div>
      <div class="metric">
        <span class="metric-label"><Cpu :size="13" aria-hidden="true" />核心算法版本</span>
        <div class="metric-value">v{{ status.algorithmVersion }}</div>
        <span class="metric-sub">pkg/core/samplecalc · Go 核心复用</span>
      </div>
      <div class="metric">
        <span class="metric-label"><Scale :size="13" aria-hidden="true" />规则版本</span>
        <div class="metric-value">v{{ status.ruleVersion }}</div>
        <span class="metric-sub">samplecalc.RuleVersion</span>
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
      <div class="meta-item" title="local_meta.schema_version">
        <span class="meta-label">Schema 版本</span>
        <span class="meta-value">v{{ status.schemaVersion }}</span>
      </div>
      <div class="meta-item" title="离线模式：不开启网络端口，不调用 AI">
        <span class="meta-label">离线模式</span>
        <span class="meta-value celadon">
          <span class="ok-dot" aria-hidden="true"></span>{{ status.offlineMode ? "已启用" : "未启用" }}
        </span>
      </div>
      <div class="meta-item">
        <span class="meta-label">本地时间</span>
        <span class="meta-value mono" :title="status.localTime">{{ localTimeText }}</span>
      </div>
      <div class="meta-item">
        <span class="meta-label">应用版本</span>
        <span class="meta-value">v{{ status.appVersion }}</span>
      </div>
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
  margin-bottom: 10px;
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

.metric-row {
  display: grid;
  grid-template-columns: 1.1fr 1fr 1fr;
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
  font-size: 9.5px;
  letter-spacing: 0.02em;
  text-overflow: ellipsis;
  white-space: nowrap;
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

.meta-value.celadon {
  color: var(--celadon-dark);
}

.ok-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #3e9a77;
}

@media (max-width: 1080px) {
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
