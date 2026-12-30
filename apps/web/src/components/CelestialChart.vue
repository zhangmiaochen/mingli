<script setup lang="ts">
/**
 * Purely decorative astrolabe-like diagram for the login panel. It is not a
 * chart, ephemeris or business result of any kind — aria-hidden and static
 * except for two very slow ring rotations (disabled under reduced motion).
 */
const ticks = Array.from({ length: 72 }, (_, index) => {
  const angle = index * 5
  const major = index % 6 === 0
  return {
    angle,
    inner: major ? 230 : 238,
    opacity: major ? 0.56 : 0.28,
    width: major ? 1.3 : 0.8,
  }
})

const stars = [
  { cx: 104, cy: 196, r: 1.5, o: 0.7 },
  { cx: 164, cy: 122, r: 1.1, o: 0.5 },
  { cx: 478, cy: 248, r: 1.7, o: 0.65 },
  { cx: 438, cy: 438, r: 1.2, o: 0.55 },
  { cx: 188, cy: 476, r: 1.6, o: 0.6 },
  { cx: 352, cy: 92, r: 1.1, o: 0.5 },
  { cx: 522, cy: 364, r: 1, o: 0.45 },
  { cx: 82, cy: 362, r: 1.1, o: 0.45 },
  { cx: 382, cy: 516, r: 1.2, o: 0.5 },
  { cx: 532, cy: 122, r: 1.4, o: 0.55 },
]
</script>

<template>
  <svg class="chart" viewBox="0 0 600 600" fill="none" aria-hidden="true" focusable="false">
    <!-- concentric frames -->
    <circle cx="300" cy="300" r="270" stroke="#f3ebda" stroke-opacity="0.2" stroke-width="1" />
    <circle cx="300" cy="300" r="242" stroke="#f3ebda" stroke-opacity="0.11" stroke-width="1" />
    <polygon points="300,60 540,300 300,540 60,300" stroke="#f3ebda" stroke-opacity="0.09" stroke-width="1" />

    <!-- rotating tick ring -->
    <g class="chart__ticks">
      <line
        v-for="tick in ticks"
        :key="tick.angle"
        x1="300"
        :y1="300 - 244"
        x2="300"
        :y2="300 - tick.inner"
        stroke="#f3ebda"
        :stroke-opacity="tick.opacity"
        :stroke-width="tick.width"
        :transform="`rotate(${tick.angle} 300 300)`"
      />
    </g>

    <!-- outer orbit bands -->
    <ellipse
      cx="300"
      cy="300"
      rx="268"
      ry="112"
      transform="rotate(-26 300 300)"
      stroke="#dfc393"
      stroke-opacity="0.44"
      stroke-width="1"
      stroke-dasharray="2 8"
    />
    <ellipse
      cx="300"
      cy="300"
      rx="236"
      ry="92"
      transform="rotate(34 300 300)"
      stroke="#f3ebda"
      stroke-opacity="0.16"
      stroke-width="1"
    />
    <ellipse
      cx="300"
      cy="300"
      rx="196"
      ry="150"
      transform="rotate(68 300 300)"
      stroke="#f3ebda"
      stroke-opacity="0.1"
      stroke-width="1"
    />

    <!-- inner rings -->
    <circle cx="300" cy="300" r="150" stroke="#f3ebda" stroke-opacity="0.17" stroke-width="1" stroke-dasharray="1 6" />
    <circle cx="300" cy="300" r="92" stroke="#f3ebda" stroke-opacity="0.14" stroke-width="1" />
    <circle cx="300" cy="300" r="56" stroke="#dfc393" stroke-opacity="0.3" stroke-width="1" />

    <!-- constellation strokes -->
    <polyline
      points="128,238 168,196 220,212 246,168 302,148"
      stroke="#dfc393"
      stroke-opacity="0.4"
      stroke-width="1"
      stroke-linejoin="round"
    />
    <polyline
      points="408,436 446,400 490,414 512,372"
      stroke="#f3ebda"
      stroke-opacity="0.22"
      stroke-width="1"
      stroke-linejoin="round"
    />
    <g fill="#f3ebda">
      <circle cx="128" cy="238" r="2.2" fill-opacity="0.76" />
      <circle cx="168" cy="196" r="1.6" fill-opacity="0.6" />
      <circle cx="220" cy="212" r="2" fill-opacity="0.7" />
      <circle cx="246" cy="168" r="1.5" fill-opacity="0.6" />
      <circle cx="302" cy="148" r="2.4" fill-opacity="0.8" />
      <circle cx="408" cy="436" r="1.8" fill-opacity="0.55" />
      <circle cx="446" cy="400" r="1.4" fill-opacity="0.5" />
      <circle cx="490" cy="414" r="2" fill-opacity="0.6" />
      <circle cx="512" cy="372" r="1.5" fill-opacity="0.5" />
    </g>

    <!-- scattered stars -->
    <g fill="#f3ebda">
      <circle v-for="star in stars" :key="`${star.cx}-${star.cy}`" :cx="star.cx" :cy="star.cy" :r="star.r" :fill-opacity="star.o" />
    </g>

    <!-- cinnabar sun -->
    <circle cx="452" cy="132" r="54" fill="#c9563f" fill-opacity="0.07" />
    <circle cx="452" cy="132" r="30" fill="#c9563f" fill-opacity="0.12" />
    <circle cx="452" cy="132" r="15" fill="#cf644b" />
    <circle cx="452" cy="132" r="5" fill="#f3ebda" fill-opacity="0.72" />

    <!-- centre marker -->
    <circle cx="300" cy="300" r="4" fill="#f3ebda" fill-opacity="0.55" />
    <circle cx="300" cy="300" r="11" stroke="#dfc393" stroke-opacity="0.45" stroke-width="1" />
  </svg>
</template>

<style scoped>
.chart {
  width: 100%;
  height: 100%;
  overflow: visible;
}

.chart__ticks {
  transform-box: view-box;
  transform-origin: 300px 300px;
  animation: chart-turn 200s linear infinite;
}

@keyframes chart-turn {
  to {
    transform: rotate(360deg);
  }
}
</style>
