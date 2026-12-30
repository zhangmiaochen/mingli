<script setup lang="ts">
import {
  CalendarDays,
  FlaskConical,
  HeartHandshake,
  LayoutDashboard,
  LockKeyhole,
  Orbit,
  PackageCheck,
  ShieldCheck,
  Signature,
  TrendingUp,
  UsersRound,
} from "lucide-vue-next";
import { APP_VERSION } from "../lib/platform";
import type { ViewKey } from "../lib/navigation";

defineProps<{
  active: ViewKey;
}>();

const emit = defineEmits<{
  select: [view: ViewKey];
}>();

const r1Modules = [
  { key: "overview", name: "R1 总览", icon: LayoutDashboard },
  { key: "profiles", name: "本地档案", icon: UsersRound },
  { key: "calendar", name: "离线历法", icon: CalendarDays },
  { key: "packages", name: "本地数据包", icon: PackageCheck },
  { key: "verification", name: "离线验证", icon: ShieldCheck },
] as const;

const plannedModules = [
  { name: "八字排盘", stage: "R2", icon: CalendarDays },
  { name: "占星盘", stage: "R2", icon: Orbit },
  { name: "姓名分析", stage: "R4", icon: Signature },
  { name: "合盘分析", stage: "R4", icon: HeartHandshake },
  { name: "运势推演", stage: "R2", icon: TrendingUp },
] as const;
</script>

<template>
  <aside class="sidebar">
    <div class="brand">
      <div class="seal" aria-hidden="true"><span>理</span></div>
      <div class="brand-text">
        <div class="brand-name">综合命理与占星平台</div>
        <div class="brand-sub">MINGLI · DESKTOP</div>
      </div>
    </div>

    <nav class="nav" aria-label="主导航">
      <div class="nav-label">R1 本地工作台</div>
      <button
        v-for="module in r1Modules"
        :key="module.key"
        type="button"
        class="nav-item"
        :class="{ active: active === module.key }"
        :aria-current="active === module.key ? 'page' : undefined"
        :title="`${module.name} · R1 本地离线`"
        @click="emit('select', module.key)"
      >
        <component :is="module.icon" :size="17" :stroke-width="1.8" aria-hidden="true" />
        <span class="nav-text">{{ module.name }}</span>
        <span class="nav-tag active-tag">R1</span>
      </button>

      <div class="nav-divider"><span>R0 工程验证</span></div>
      <button
        type="button"
        class="nav-item"
        :class="{ active: active === 'r0' }"
        :aria-current="active === 'r0' ? 'page' : undefined"
        title="工程底座 · R0 诊断与核心版本复用"
        @click="emit('select', 'r0')"
      >
        <FlaskConical :size="17" :stroke-width="1.8" aria-hidden="true" />
        <span class="nav-text">工程底座</span>
        <span class="nav-tag">R0</span>
      </button>

      <div class="nav-divider"><span>规划模块 · 禁用</span></div>
      <button
        v-for="module in plannedModules"
        :key="module.name"
        type="button"
        class="nav-item is-planned"
        disabled
        :title="`${module.name} · ${module.stage} 规划中，R1 暂不可用`"
      >
        <component :is="module.icon" :size="17" :stroke-width="1.7" aria-hidden="true" />
        <span class="nav-text">{{ module.name }}</span>
        <span class="nav-lock" aria-hidden="true"><LockKeyhole :size="11" /></span>
        <span class="nav-tag">{{ module.stage }}</span>
      </button>
    </nav>

    <div class="sidebar-foot">
      <div class="local-note">
        <div class="local-note-head">
          <ShieldCheck :size="15" aria-hidden="true" />
          <span>本地 SQLite · 离线运行</span>
        </div>
        <p>档案与出生信息使用 AES-256-GCM 加密后写入本机；数据包仅由用户提供的 URL 下载并校验。R1 无账号、无上传、无云同步。</p>
      </div>
      <div class="sidebar-meta">
        <span>R1 · 本地离线</span>
        <span>v{{ APP_VERSION }}</span>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  position: relative;
  display: flex;
  flex: none;
  flex-direction: column;
  width: 230px;
  height: 100%;
  padding: 22px 14px 15px;
  overflow: hidden;
  border-right: 1px solid rgba(10, 18, 26, 0.55);
  background:
    radial-gradient(420px 260px at 18% 0%, rgba(169, 135, 79, 0.2), transparent 66%),
    radial-gradient(360px 320px at 100% 100%, rgba(76, 127, 113, 0.22), transparent 70%),
    linear-gradient(180deg, #1b2a3a 0%, #152230 55%, #101b27 100%);
  color: #e9e3d6;
}

.sidebar::before {
  content: "";
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(255, 255, 255, 0.055) 0.6px, transparent 0.6px);
  background-size: 5px 5px;
  opacity: 0.55;
  pointer-events: none;
}

.sidebar::after {
  content: "";
  position: absolute;
  top: 36%;
  right: -86px;
  width: 196px;
  height: 196px;
  border: 1px solid rgba(233, 227, 214, 0.09);
  border-radius: 50%;
  box-shadow: 0 0 0 28px rgba(233, 227, 214, 0.026), 0 0 0 56px rgba(233, 227, 214, 0.018);
  pointer-events: none;
}

.brand,
.nav,
.sidebar-foot {
  position: relative;
  z-index: 1;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  margin-bottom: 13px;
  padding: 2px 6px 15px;
  border-bottom: 1px solid rgba(233, 227, 214, 0.09);
}

.seal {
  position: relative;
  display: grid;
  flex: none;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 9px;
  background: linear-gradient(145deg, #c24a33 0%, #a43624 55%, #8e2c1c 100%);
  box-shadow: inset 0 0 0 1px rgba(255, 240, 220, 0.35), inset 0 0 0 3px rgba(120, 30, 16, 0.35),
    0 6px 14px -6px rgba(0, 0, 0, 0.6);
  color: #fdf5e8;
  font-family: var(--font-serif);
  font-size: 23px;
  font-weight: 700;
  line-height: 1;
}

.seal::after {
  content: "";
  position: absolute;
  inset: 2px;
  border: 1px solid rgba(255, 238, 214, 0.28);
  border-radius: 6px;
  pointer-events: none;
}

.seal span {
  transform: translateY(-1px);
}

.brand-text {
  min-width: 0;
}

.brand-name {
  color: #f5efe2;
  font-family: var(--font-serif);
  font-size: 13.5px;
  font-weight: 700;
  line-height: 1.35;
  letter-spacing: 0.01em;
  white-space: nowrap;
}

.brand-sub {
  margin-top: 3px;
  color: rgba(233, 227, 214, 0.42);
  font-family: var(--font-mono);
  font-size: 8.5px;
  letter-spacing: 0.2em;
}

.nav {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
  padding-right: 2px;
}

.nav-label {
  padding: 1px 10px 5px;
  color: rgba(233, 227, 214, 0.38);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.2em;
}

.nav-item {
  position: relative;
  display: flex;
  flex: none;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 36px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: rgba(233, 227, 214, 0.72);
  font-size: 13px;
  text-align: left;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.nav-item > svg {
  flex: none;
  opacity: 0.85;
}

.nav-item:not(:disabled):hover {
  background: rgba(255, 255, 255, 0.055);
  color: #f6f0e5;
}

.nav-item.active {
  border-color: rgba(233, 227, 214, 0.11);
  background: linear-gradient(90deg, rgba(176, 62, 42, 0.3), rgba(176, 62, 42, 0.1) 55%, rgba(255, 255, 255, 0.035));
  color: #fbf6ec;
}

.nav-item.active::before {
  content: "";
  position: absolute;
  top: 8px;
  bottom: 8px;
  left: -1px;
  width: 3px;
  border-radius: 3px;
  background: #d5694f;
  box-shadow: 0 0 10px rgba(213, 105, 79, 0.55);
}

.nav-item.active > svg {
  color: #e8b98a;
  opacity: 1;
}

.nav-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nav-tag {
  flex: none;
  padding: 1px 6px;
  border: 1px solid rgba(233, 227, 214, 0.14);
  border-radius: 5px;
  background: rgba(255, 255, 255, 0.02);
  color: rgba(233, 227, 214, 0.48);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.04em;
}

.nav-tag.active-tag {
  border-color: rgba(213, 105, 79, 0.45);
  background: rgba(176, 62, 42, 0.22);
  color: #f0b9a4;
}

.nav-item.is-planned {
  color: rgba(233, 227, 214, 0.46);
  cursor: not-allowed;
}

.nav-item.is-planned > svg {
  opacity: 0.5;
}

.nav-item.is-planned:hover {
  background: rgba(255, 255, 255, 0.025);
}

.nav-lock {
  display: inline-flex;
  flex: none;
  color: rgba(233, 227, 214, 0.3);
}

.nav-divider {
  display: flex;
  flex: none;
  align-items: center;
  gap: 8px;
  margin: 11px 10px 5px;
  color: rgba(233, 227, 214, 0.34);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.16em;
  white-space: nowrap;
}

.nav-divider::after {
  content: "";
  flex: 1;
  height: 1px;
  background: rgba(233, 227, 214, 0.08);
}

.sidebar-foot {
  margin-top: auto;
  padding-top: 12px;
}

.local-note {
  padding: 10px 12px 10px;
  border: 1px solid rgba(233, 227, 214, 0.09);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.04);
}

.local-note-head {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #ecdfc8;
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.local-note-head svg {
  flex: none;
  color: #9cc4b6;
}

.local-note p {
  margin: 5px 0 0;
  color: rgba(233, 227, 214, 0.56);
  font-size: 10.5px;
  line-height: 1.6;
}

.sidebar-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  padding: 0 4px;
  color: rgba(233, 227, 214, 0.36);
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.1em;
}

@media (max-width: 1080px) {
  .sidebar {
    width: 204px;
    padding-right: 10px;
    padding-left: 10px;
  }

  .brand-name {
    font-size: 12.5px;
  }
}

/* Narrow browser previews: collapse to an icon rail so the content survives. */
@media (max-width: 860px) {
  .sidebar {
    width: 64px;
    padding: 16px 8px 12px;
  }

  .brand {
    justify-content: center;
    padding: 2px 0 14px;
  }

  .brand-text,
  .nav-text,
  .nav-tag,
  .nav-lock,
  .nav-label,
  .nav-divider span,
  .local-note p,
  .local-note-head span,
  .sidebar-meta {
    display: none;
  }

  .nav-item {
    justify-content: center;
    padding: 0;
  }

  .nav-divider {
    justify-content: center;
    margin: 10px 4px 6px;
  }

  .nav-divider::after {
    display: none;
  }

  .local-note {
    display: flex;
    justify-content: center;
    padding: 10px 0;
  }
}
</style>
