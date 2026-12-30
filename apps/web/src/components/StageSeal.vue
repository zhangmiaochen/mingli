<script setup lang="ts">
/** Decorative stage emblem for the overview hero. The real stage label is in the hero copy. */
const ticks = Array.from({ length: 48 }, (_, index) => ({
  angle: index * 7.5,
  major: index % 4 === 0,
}))
</script>

<template>
  <div class="stage-seal" aria-hidden="true">
    <svg class="stage-seal__svg" viewBox="0 0 320 320" fill="none" focusable="false">
      <circle cx="160" cy="160" r="150" stroke="currentColor" stroke-opacity="0.2" stroke-width="1" />
      <circle cx="160" cy="160" r="138" stroke="currentColor" stroke-opacity="0.24" stroke-width="1" stroke-dasharray="1.5 6" />
      <circle cx="160" cy="160" r="104" stroke="currentColor" stroke-opacity="0.16" stroke-width="1" />
      <ellipse
        cx="160"
        cy="160"
        rx="150"
        ry="58"
        transform="rotate(-28 160 160)"
        stroke="#dfc393"
        stroke-opacity="0.58"
        stroke-width="1.1"
      />
      <ellipse
        cx="160"
        cy="160"
        rx="128"
        ry="44"
        transform="rotate(36 160 160)"
        stroke="currentColor"
        stroke-opacity="0.2"
        stroke-width="1"
      />
      <g>
        <line
          v-for="tick in ticks"
          :key="tick.angle"
          x1="160"
          :y1="tick.major ? 16 : 20"
          x2="160"
          y2="26"
          stroke="currentColor"
          :stroke-opacity="tick.major ? 0.52 : 0.26"
          :stroke-width="tick.major ? 1.3 : 0.8"
          :transform="`rotate(${tick.angle} 160 160)`"
        />
      </g>
      <!-- cinnabar sun on the outer orbit -->
      <circle cx="262" cy="92" r="20" fill="#cf644b" fill-opacity="0.12" />
      <circle cx="262" cy="92" r="8.5" fill="#d2624a" />
      <circle cx="262" cy="92" r="2.8" fill="#f8f1e2" fill-opacity="0.8" />
      <!-- scattered stars -->
      <g fill="currentColor">
        <circle cx="62" cy="226" r="2" fill-opacity="0.5" />
        <circle cx="94" cy="118" r="1.5" fill-opacity="0.42" />
        <circle cx="236" cy="238" r="1.8" fill-opacity="0.42" />
        <circle cx="204" cy="44" r="1.3" fill-opacity="0.5" />
        <circle cx="72" cy="160" r="1.1" fill-opacity="0.36" />
        <circle cx="188" cy="272" r="1.2" fill-opacity="0.34" />
      </g>
    </svg>
    <span class="stage-seal__top">CURRENT STAGE</span>
    <div class="stage-seal__center">
      <span class="stage-seal__label">当前阶段</span>
      <span class="stage-seal__code">R1</span>
      <span class="stage-seal__caption">数据底座</span>
    </div>
    <span class="stage-seal__bottom">DATA &amp; CALENDAR FOUNDATION</span>
  </div>
</template>

<style scoped>
.stage-seal {
  position: relative;
  width: 100%;
  aspect-ratio: 1;
  color: var(--on-dark);
  user-select: none;
}

.stage-seal__svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}

.stage-seal__center {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  text-align: center;
}

.stage-seal__label {
  font-size: 10.5px;
  font-weight: 500;
  letter-spacing: 0.3em;
  color: var(--brass-300);
  margin-bottom: 4px;
  padding-left: 0.3em;
}

.stage-seal__code {
  font-family: var(--font-serif);
  font-size: clamp(46px, 6.2vw, 66px);
  font-weight: 600;
  line-height: 1;
  letter-spacing: 0.03em;
  color: #fbf6ea;
  text-shadow: 0 10px 30px rgba(8, 18, 30, 0.5);
}

.stage-seal__caption {
  margin-top: 8px;
  padding-left: 0.28em;
  font-family: var(--font-serif);
  font-size: 13px;
  letter-spacing: 0.28em;
  color: var(--on-dark);
}

.stage-seal__top,
.stage-seal__bottom {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  font-family: var(--font-mono);
  font-size: 8px;
  letter-spacing: 0.24em;
  color: var(--brass-300);
  opacity: 0.78;
  white-space: nowrap;
}

.stage-seal__top {
  top: 13%;
}

.stage-seal__bottom {
  bottom: 11.5%;
}
</style>
