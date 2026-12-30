<script setup lang="ts">
import { LoaderCircle } from "lucide-vue-next";
</script>

<template>
  <div class="skeleton" aria-busy="true" aria-live="polite" aria-label="正在连接本地服务">
    <div class="sk-hero">
      <div class="sk sk-eyebrow"></div>
      <div class="sk sk-title"></div>
      <div class="sk sk-sub"></div>
    </div>
    <div class="sk sk-banner"></div>

    <div class="sk-card">
      <div class="sk-head">
        <div class="sk sk-tile"></div>
        <div class="sk-stack">
          <div class="sk sk-line w-28"></div>
          <div class="sk sk-line w-44"></div>
        </div>
      </div>
      <div class="sk-metrics">
        <div class="sk sk-metric"></div>
        <div class="sk sk-metric"></div>
        <div class="sk sk-metric"></div>
      </div>
      <div class="sk sk-line w-100 tall"></div>
      <div class="sk-meta">
        <div class="sk sk-meta-item"></div>
        <div class="sk sk-meta-item"></div>
        <div class="sk sk-meta-item"></div>
        <div class="sk sk-meta-item"></div>
      </div>
    </div>

    <div class="sk-cols">
      <div class="sk sk-panel"></div>
      <div class="sk sk-panel"></div>
    </div>

    <p class="sk-caption">
      <LoaderCircle :size="14" class="spin" aria-hidden="true" />
      正在连接本地服务，读取 SQLite 与加密数据状态…
    </p>
  </div>
</template>

<style scoped>
.skeleton {
  padding-bottom: 8px;
}

.sk {
  border-radius: 8px;
  background: linear-gradient(90deg, rgba(28, 42, 57, 0.06) 25%, rgba(28, 42, 57, 0.11) 37%, rgba(28, 42, 57, 0.06) 63%);
  background-size: 400% 100%;
  animation: shimmer 1.6s ease-in-out infinite;
}

.sk-hero {
  margin-bottom: 14px;
}

.sk-eyebrow {
  width: 112px;
  height: 8px;
  margin-bottom: 11px;
  border-radius: 4px;
}

.sk-title {
  width: 188px;
  height: 30px;
  margin-bottom: 9px;
  border-radius: 9px;
}

.sk-sub {
  width: 336px;
  max-width: 80%;
  height: 11px;
  border-radius: 5px;
}

.sk-banner {
  height: 40px;
  margin-bottom: 14px;
  border-radius: 12px;
}

.sk-card {
  padding: 18px 20px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(251, 248, 241, 0.7);
}

.sk-head {
  display: flex;
  align-items: center;
  gap: 11px;
  margin-bottom: 14px;
}

.sk-tile {
  width: 34px;
  height: 34px;
  border-radius: 10px;
}

.sk-stack {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.sk-line {
  height: 10px;
  border-radius: 5px;
}

.sk-line.tall {
  height: 34px;
  margin-bottom: 11px;
  border-radius: 10px;
}

.w-28 {
  width: 118px;
}

.w-44 {
  width: 188px;
}

.w-100 {
  width: 100%;
}

.sk-metrics {
  display: grid;
  grid-template-columns: 1.1fr 1fr 1fr;
  gap: 10px;
  margin-bottom: 11px;
}

.sk-metric {
  height: 76px;
  border-radius: 12px;
}

.sk-meta {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 9px;
}

.sk-meta-item {
  height: 44px;
  border-radius: 10px;
}

.sk-cols {
  display: grid;
  grid-template-columns: minmax(300px, 352px) minmax(0, 1fr);
  gap: 16px;
  margin-top: 16px;
}

.sk-panel {
  height: 300px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: rgba(251, 248, 241, 0.55);
}

.sk-caption {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  margin: 18px 0 0;
  color: var(--ink-mute);
  font-size: 11.5px;
  letter-spacing: 0.02em;
}

@keyframes shimmer {
  0% {
    background-position: 100% 50%;
  }
  100% {
    background-position: 0 50%;
  }
}

@media (max-width: 1180px) {
  .sk-cols {
    grid-template-columns: minmax(0, 1fr);
  }

  .sk-panel {
    height: 200px;
  }
}

@media (max-width: 1080px) {
  .sk-meta {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
