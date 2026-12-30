<script setup lang="ts">
import { ChevronRight } from "lucide-vue-next";

withDefaults(
  defineProps<{
    version: string;
    connected: boolean;
    sectionTitle: string;
    sectionStage: string;
  }>(),
  { version: "0.2.0", connected: false, sectionTitle: "本地工作台", sectionStage: "R1 本地离线" },
);
</script>

<template>
  <header class="topbar">
    <div class="crumbs">
      <span class="crumb">工作台</span>
      <ChevronRight :size="13" :stroke-width="1.8" class="crumb-sep" aria-hidden="true" />
      <span class="crumb current">{{ sectionTitle }}</span>
      <span class="scope-tag">{{ sectionStage }}</span>
    </div>

    <div class="top-right">
      <div
        class="mode-chip"
        :class="{ disconnected: !connected }"
        role="status"
        :title="connected ? '本地服务已连接；除用户发起的数据包下载外不依赖网络' : '尚未连接本地服务'"
      >
        <span class="mode-dot" aria-hidden="true"></span>
        <span class="mode-name">本地模式</span>
        <span class="mode-sub">{{ connected ? "SQLite / 离线" : "未连接" }}</span>
      </div>
      <span class="version-chip" title="应用版本">v{{ version }}</span>
    </div>
  </header>
</template>

<style scoped>
.topbar {
  position: relative;
  z-index: 5;
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  height: 48px;
  padding: 0 28px;
  border-bottom: 1px solid rgba(28, 42, 57, 0.08);
  background: rgba(248, 244, 236, 0.7);
  backdrop-filter: blur(10px);
}

.crumbs {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  color: var(--ink-mute);
  font-size: 12px;
  white-space: nowrap;
}

.crumb.current {
  color: var(--ink);
  font-weight: 600;
}

.crumb-sep {
  flex: none;
  color: rgba(28, 42, 57, 0.3);
}

.scope-tag {
  margin-left: 9px;
  padding: 2px 8px;
  border: 1px solid rgba(76, 127, 113, 0.25);
  border-radius: 999px;
  background: rgba(76, 127, 113, 0.07);
  color: var(--celadon-dark);
  font-size: 10px;
  letter-spacing: 0.06em;
}

.top-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: none;
}

.mode-chip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 28px;
  padding: 0 11px;
  border: 1px solid rgba(76, 127, 113, 0.22);
  border-radius: 999px;
  background: rgba(228, 238, 232, 0.8);
}

.mode-dot {
  position: relative;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #3e9a77;
  box-shadow: 0 0 0 3px rgba(62, 154, 119, 0.16);
}

.mode-dot::after {
  content: "";
  position: absolute;
  inset: -4px;
  border: 1px solid rgba(62, 154, 119, 0.45);
  border-radius: 50%;
  animation: ping 2.4s ease-out infinite;
}

.mode-name {
  color: #2e5c4f;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.mode-sub {
  margin-left: 1px;
  padding-left: 7px;
  border-left: 1px solid rgba(76, 127, 113, 0.22);
  color: rgba(46, 92, 79, 0.66);
  font-size: 10.5px;
}

.mode-chip.disconnected {
  border-color: rgba(169, 135, 79, 0.28);
  background: rgba(241, 233, 216, 0.82);
}

.mode-chip.disconnected .mode-dot {
  background: #b78a3e;
  box-shadow: 0 0 0 3px rgba(183, 138, 62, 0.15);
}

.mode-chip.disconnected .mode-dot::after {
  border-color: rgba(183, 138, 62, 0.4);
}

.mode-chip.disconnected .mode-name {
  color: #7a5a24;
}

.mode-chip.disconnected .mode-sub {
  border-color: rgba(169, 135, 79, 0.25);
  color: rgba(122, 90, 36, 0.72);
}

.version-chip {
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: rgba(255, 253, 248, 0.72);
  color: var(--ink-soft);
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.02em;
}

@keyframes ping {
  0% {
    transform: scale(0.7);
    opacity: 0.9;
  }
  70%,
  100% {
    transform: scale(1.5);
    opacity: 0;
  }
}

@media (max-width: 1080px) {
  .topbar {
    padding: 0 20px;
  }
}

@media (max-width: 860px) {
  .topbar {
    padding: 0 16px;
  }

  .scope-tag {
    display: none;
  }
}

@media (max-width: 560px) {
  .mode-sub {
    display: none;
  }

  .crumb:first-child,
  .crumb-sep {
    display: none;
  }
}
</style>
