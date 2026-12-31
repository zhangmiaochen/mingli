<script setup lang="ts">
import { computed } from 'vue'
import {
  ArrowRight,
  FlaskConical,
  KeyRound,
  LockKeyhole,
  LogOut,
  RefreshCw,
  ShieldCheck,
  UsersRound,
} from 'lucide-vue-next'

import StageSeal from '@/components/StageSeal.vue'
import {
  independencePoints,
  platformStage,
  roadmapPhases,
  scopeItems,
} from '@/data/platform'
import {
  formatDate,
  roleScopeLabel,
  userInitial,
  userStatusLabel,
} from '@/lib/format'
import { navigate } from '@/router'
import { authState } from '@/stores/auth'

const user = computed(() => authState.user)
const displayName = computed(() => user.value?.displayName.trim() || user.value?.email || '朋友')
const email = computed(() => user.value?.email ?? '—')
const roles = computed(() => user.value?.roles ?? [])
const initial = computed(() => userInitial(user.value))
const accountStatus = computed(() => (user.value ? userStatusLabel(user.value.status) : '—'))
const createdAt = computed(() => (user.value ? formatDate(user.value.createdAt) : '—'))
const userId = computed(() => user.value?.id ?? '—')

function goVerify(): void {
  navigate('verify')
}

function goProfiles(): void {
  navigate('profiles')
}
</script>

<template>
  <div class="view overview">
    <section class="hero" aria-labelledby="overview-greeting">
      <div class="hero__glow" aria-hidden="true"></div>
      <div class="hero__content">
        <p class="hero__kicker"><span class="hero__kicker-line" aria-hidden="true"></span>{{ platformStage.currentLabel }}</p>
        <h1 id="overview-greeting" class="hero__title">欢迎回来，<span class="hero__name">{{ displayName }}</span></h1>
        <p class="hero__lede">
          这里是综合命理与占星平台的用户端工作台。R1 已开放加密人物档案、出生信息版本、历法预览与家庭共享；命名用字、每日黄历与八字排盘预览已开放（初稿/参考/预览规则包，均待领域审核）；完整命理与占星业务模块尚未开放。
        </p>
        <div class="hero__actions">
          <button type="button" class="btn btn--primary btn--lg hero__cta" @click="goProfiles">
            <UsersRound :size="18" :stroke-width="1.8" aria-hidden="true" />
            管理人物档案
            <ArrowRight :size="16" :stroke-width="1.9" aria-hidden="true" />
          </button>
          <button type="button" class="btn btn--ghost hero__verify-link" @click="goVerify">
            <FlaskConical :size="16" :stroke-width="1.8" aria-hidden="true" />进入工程验证
          </button>
          <span class="hero__security">
            <ShieldCheck :size="15" :stroke-width="1.8" aria-hidden="true" />
            会话凭证由 HttpOnly Cookie 保护
          </span>
        </div>
        <dl class="hero__facts">
          <div>
            <dt>当前阶段</dt>
            <dd>{{ platformStage.full }}</dd>
          </div>
          <div>
            <dt>开放入口</dt>
            <dd>总览 / 人物档案 / 命名用字 / 每日黄历 / 八字排盘 / 工程验证</dd>
          </div>
          <div>
            <dt>业务模块</dt>
            <dd>命名用字（初稿） / 每日黄历（参考） / 八字排盘（预览）</dd>
          </div>
        </dl>
      </div>
      <div class="hero__emblem">
        <StageSeal />
      </div>
    </section>

    <div class="overview-grid">
      <div class="overview-main">
        <section class="card scope-card" aria-labelledby="scope-title">
          <header class="section-head">
            <div>
              <p class="eyebrow">阶段范围</p>
              <h2 id="scope-title" class="section-title">R1 基础数据与历法底座在做什么</h2>
            </div>
            <span class="pill scope-card__pill">
              <LockKeyhole :size="12" :stroke-width="1.9" aria-hidden="true" />
              只做底座，不伪造业务结果
            </span>
          </header>
          <ul class="scope-grid">
            <li v-for="item in scopeItems" :key="item.title" class="scope-item">
              <span class="scope-item__icon" aria-hidden="true">
                <component :is="item.icon" :size="18" :stroke-width="1.8" />
              </span>
              <div class="scope-item__body">
                <h3 class="scope-item__title">{{ item.title }}</h3>
                <p class="scope-item__desc">{{ item.description }}</p>
              </div>
            </li>
          </ul>
        </section>

        <section class="card roadmap-card" aria-labelledby="roadmap-title">
          <header class="section-head">
            <div>
              <p class="eyebrow">路线图</p>
              <h2 id="roadmap-title" class="section-title">阶段路线</h2>
            </div>
            <span class="pill roadmap-card__pill">依据《开发计划 V1.0》</span>
          </header>
          <ol class="roadmap">
            <li
              v-for="phase in roadmapPhases"
              :key="phase.code"
              class="roadmap__item"
              :class="{ 'is-current': phase.current }"
            >
              <div class="roadmap__rail" aria-hidden="true">
                <span class="roadmap__node"></span>
              </div>
              <div class="roadmap__body">
                <div class="roadmap__head">
                  <span class="roadmap__code">{{ phase.code }}</span>
                  <h3 class="roadmap__title">{{ phase.title }}</h3>
                  <span class="roadmap__status" :class="phase.current ? 'is-current' : 'is-future'">{{ phase.status }}</span>
                </div>
                <p class="roadmap__desc">{{ phase.description }}</p>
              </div>
            </li>
          </ol>
          <p class="roadmap__note">
            后续阶段按阶段门推进，排期以评审结论为准；未开放模块不会展示演示结果或可点击入口。
          </p>
        </section>
      </div>

      <aside class="overview-side" aria-label="会话与计算边界">
        <section class="card profile-card" aria-labelledby="profile-title">
          <header class="section-head section-head--compact">
            <div>
              <p class="eyebrow">当前会话</p>
              <h2 id="profile-title" class="section-title">登录身份</h2>
            </div>
            <span class="session-status"><span class="dot" aria-hidden="true"></span>已登录</span>
          </header>

          <div class="profile">
            <span class="avatar avatar--lg" aria-hidden="true">{{ initial }}</span>
            <div class="profile__text">
              <p class="profile__name">{{ displayName }}</p>
              <p class="profile__email">{{ email }}</p>
            </div>
          </div>

          <dl class="profile-meta">
            <div class="profile-meta__row profile-meta__row--roles">
              <dt>角色</dt>
              <dd>
                <span v-for="role in roles" :key="role.code" class="role-chip" :title="role.description">
                  {{ role.name }}<small>{{ roleScopeLabel(role.scope) }}</small>
                </span>
                <span v-if="roles.length === 0" class="profile-meta__empty">未分配角色</span>
              </dd>
            </div>
            <div class="profile-meta__row">
              <dt>账号状态</dt>
              <dd class="profile-meta__value">{{ accountStatus }}</dd>
            </div>
            <div class="profile-meta__row">
              <dt>创建时间</dt>
              <dd class="profile-meta__value">{{ createdAt }}</dd>
            </div>
            <div class="profile-meta__row">
              <dt>用户 ID</dt>
              <dd class="profile-meta__value profile-meta__value--mono" :title="userId">{{ userId }}</dd>
            </div>
          </dl>

          <div class="session-notes">
            <h3 class="session-notes__title">会话如何被保护</h3>
            <ul>
              <li>
                <ShieldCheck :size="14" :stroke-width="1.8" aria-hidden="true" />
                <span>登录态保存在 <strong>HttpOnly Cookie</strong>，页面脚本无法读取。</span>
              </li>
              <li>
                <KeyRound :size="14" :stroke-width="1.8" aria-hidden="true" />
                <span>CSRF 令牌在登录与会话恢复时下发，只保存在内存中。</span>
              </li>
              <li>
                <RefreshCw :size="14" :stroke-width="1.8" aria-hidden="true" />
                <span>页面挂载时调用 <code>/auth/me</code> 恢复会话，确认身份前不渲染工作台。</span>
              </li>
              <li>
                <LogOut :size="14" :stroke-width="1.8" aria-hidden="true" />
                <span>退出登录需携带 CSRF 令牌；若失败会保留会话并提示重试。</span>
              </li>
            </ul>
          </div>
        </section>

        <section class="card boundary-card" aria-labelledby="boundary-title">
          <header class="section-head section-head--compact">
            <div>
              <p class="eyebrow">计算边界</p>
              <h2 id="boundary-title" class="section-title">纯计算独立性</h2>
            </div>
            <span class="boundary-card__mark" aria-hidden="true">f(x)</span>
          </header>
          <p class="boundary-card__lead">
            历法、档案版本与后续命理算法都以独立、可复算的纯计算核心建设：不依赖账号、界面、后台任务或 AI 模型。
          </p>
          <p class="boundary-card__text">R0 的技术样例继续验证「输入快照 → 版本化计算 → 结果记录」；R1 的历法底座已接上真实公历、农历、节气与夏令时边界。</p>
          <ul class="boundary-list">
            <li v-for="point in independencePoints" :key="point.text">
              <component :is="point.icon" :size="15" :stroke-width="1.8" aria-hidden="true" />
              <span>{{ point.text }}</span>
            </li>
          </ul>
          <p class="boundary-card__foot">当前样例 result = value * 3 + 7 仅用于技术验证，不属于命理 / 占星业务。</p>
        </section>

        <section class="card next-card" aria-labelledby="next-title">
          <p class="eyebrow">下一步</p>
          <h2 id="next-title" class="section-title next-card__title">记录一位重要的人</h2>
          <p class="next-card__text">建立加密人物档案，如实记录出生时间准确度与出生地，再核对历法转换结果。</p>
          <button type="button" class="btn btn--secondary btn--block next-card__btn" @click="goProfiles">
            进入人物档案
            <ArrowRight :size="16" :stroke-width="1.9" aria-hidden="true" />
          </button>
        </section>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.overview {
  animation: view-in 0.42s var(--ease-out) both;
}

/* ------------------------------------------------------------------ Hero */

.hero {
  position: relative;
  display: flex;
  align-items: center;
  gap: clamp(12px, 2vw, 28px);
  padding: clamp(26px, 3.2vw, 42px);
  overflow: hidden;
  color: var(--on-dark);
  border: 1px solid rgba(243, 235, 218, 0.1);
  border-radius: var(--radius-xl);
  background-color: var(--ink-850);
  background-image:
    repeating-linear-gradient(90deg, rgba(243, 235, 218, 0.022) 0 1px, transparent 1px 96px),
    radial-gradient(620px 420px at 88% 12%, rgba(197, 160, 104, 0.24), transparent 64%),
    radial-gradient(560px 420px at 2% 108%, rgba(184, 69, 47, 0.2), transparent 68%),
    linear-gradient(150deg, #1d334a 0%, #162b40 48%, #112232 100%);
  box-shadow: var(--shadow-md);
}

.hero::before {
  content: "";
  position: absolute;
  top: -180px;
  right: -120px;
  width: 520px;
  height: 520px;
  border: 1px solid rgba(223, 195, 147, 0.14);
  border-radius: 50%;
  box-shadow:
    0 0 0 58px rgba(223, 195, 147, 0.03),
    0 0 0 120px rgba(223, 195, 147, 0.016);
  pointer-events: none;
}

.hero__glow {
  position: absolute;
  right: 8%;
  bottom: -55%;
  width: 360px;
  height: 360px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(207, 100, 75, 0.28), transparent 68%);
  filter: blur(10px);
  pointer-events: none;
}

.hero__content {
  position: relative;
  z-index: 2;
  flex: 1;
  min-width: 0;
}

.hero__kicker {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-size: 11.5px;
  font-weight: 500;
  line-height: 1.5;
  letter-spacing: 0.14em;
  color: var(--brass-300);
}

.hero__kicker-line {
  width: 22px;
  height: 1px;
  background: currentColor;
  opacity: 0.7;
}

.hero__title {
  margin-top: 14px;
  font-family: var(--font-serif);
  font-size: clamp(26px, 2.9vw, 36px);
  font-weight: 600;
  line-height: 1.38;
  letter-spacing: 0.025em;
  color: #fbf6ea;
  overflow-wrap: anywhere;
}

.hero__name {
  color: #f4d7b2;
}

.hero__lede {
  max-width: 560px;
  margin-top: 12px;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--on-dark-muted);
}

.hero__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px 16px;
  margin-top: 22px;
}

.hero__cta {
  letter-spacing: 0.04em;
}

.hero__verify-link {
  color: rgba(251, 246, 234, 0.86);
}

.hero__verify-link:hover {
  color: #fffaf0;
  background: rgba(251, 246, 234, 0.1);
}

.hero__security {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  line-height: 1.5;
  color: var(--on-dark-soft);
}

.hero__security svg {
  color: var(--brass-300);
  opacity: 0.9;
}

.hero__facts {
  display: flex;
  flex-wrap: wrap;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid rgba(243, 235, 218, 0.12);
}

.hero__facts > div {
  padding-right: 26px;
  margin-right: 26px;
  border-right: 1px solid rgba(243, 235, 218, 0.12);
}

.hero__facts > div:last-child {
  padding-right: 0;
  margin-right: 0;
  border-right: 0;
}

.hero__facts dt {
  font-size: 10px;
  line-height: 1.5;
  letter-spacing: 0.16em;
  color: var(--on-dark-soft);
}

.hero__facts dd {
  margin-top: 3px;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.5;
  color: #f6f0e4;
  white-space: nowrap;
}

.hero__facts dd.is-muted {
  color: #e8b69f;
}

.hero__emblem {
  position: relative;
  z-index: 1;
  flex: none;
  width: clamp(210px, 21vw, 276px);
}

/* ----------------------------------------------------------------- Cards */

.overview-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.42fr) minmax(300px, 0.9fr);
  gap: 20px;
  align-items: start;
  margin-top: 20px;
}

.overview-main,
.overview-side {
  display: flex;
  flex-direction: column;
  gap: 20px;
  min-width: 0;
}

.card {
  padding: 24px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: linear-gradient(180deg, rgba(255, 253, 248, 0.97), rgba(251, 247, 240, 0.94));
  box-shadow: var(--shadow-sm);
}

.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px 14px;
  margin-bottom: 18px;
}

.section-head--compact {
  margin-bottom: 14px;
}

.section-head > div {
  min-width: 0;
}

.section-title {
  margin-top: 5px;
  font-family: var(--font-serif);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.42;
  letter-spacing: 0.02em;
  color: var(--ink-900);
}

.scope-card__pill {
  color: var(--cinnabar-700);
  border-color: rgba(162, 55, 39, 0.2);
  background: var(--cinnabar-50);
}

.roadmap-card__pill {
  font-weight: 500;
  color: var(--text-soft);
  background: rgba(247, 242, 233, 0.7);
}

/* ----------------------------------------------------------- Scope items */

.scope-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.scope-item {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  padding: 13px;
  border: 1px solid rgba(21, 39, 58, 0.07);
  border-radius: 13px;
  background: rgba(248, 244, 236, 0.72);
}

.scope-item__icon {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 9px;
  background: rgba(21, 39, 58, 0.055);
  color: var(--ink-700);
}

.scope-item:nth-child(4) .scope-item__icon {
  background: var(--cinnabar-50);
  color: var(--cinnabar-700);
}

.scope-item__body {
  min-width: 0;
}

.scope-item__title {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.55;
  color: var(--ink-800);
}

.scope-item__desc {
  margin-top: 3px;
  font-size: 12px;
  line-height: 1.72;
  color: var(--text-muted);
}

/* ---------------------------------------------------------------- Roadmap */

.roadmap {
  display: flex;
  flex-direction: column;
}

.roadmap__item {
  display: flex;
  gap: 12px;
}

.roadmap__rail {
  position: relative;
  display: flex;
  justify-content: center;
  flex: none;
  width: 16px;
}

.roadmap__rail::before {
  content: "";
  position: absolute;
  top: 20px;
  bottom: -6px;
  width: 1px;
  background: linear-gradient(180deg, var(--line-strong), var(--line));
}

.roadmap__item:last-child .roadmap__rail::before {
  display: none;
}

.roadmap__node {
  position: relative;
  z-index: 1;
  width: 11px;
  height: 11px;
  margin-top: 6px;
  border: 1.5px solid var(--brass-500);
  border-radius: 50%;
  background: var(--surface-elevated);
  box-shadow: 0 0 0 3px var(--surface);
}

.roadmap__item.is-current .roadmap__node {
  border-color: var(--cinnabar-600);
  background: var(--cinnabar-500);
  box-shadow: 0 0 0 3px rgba(184, 69, 47, 0.14);
}

.roadmap__body {
  flex: 1;
  min-width: 0;
  padding-bottom: 15px;
}

.roadmap__item:last-child .roadmap__body {
  padding-bottom: 0;
}

.roadmap__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px 8px;
}

.roadmap__code {
  padding: 1px 6px;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: rgba(255, 253, 248, 0.6);
  font-family: var(--font-mono);
  font-size: 9.5px;
  font-weight: 600;
  line-height: 1.7;
  letter-spacing: 0.06em;
  color: var(--brass-500);
}

.roadmap__item.is-current .roadmap__code {
  color: var(--cinnabar-700);
  border-color: rgba(162, 55, 39, 0.24);
  background: var(--cinnabar-50);
}

.roadmap__title {
  font-family: var(--font-serif);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.02em;
  color: var(--ink-800);
}

.roadmap__status {
  margin-left: auto;
  padding: 1px 7px;
  border: 1px solid transparent;
  border-radius: 999px;
  font-size: 10px;
  font-weight: 500;
  line-height: 1.7;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.roadmap__status.is-current {
  color: var(--cinnabar-700);
  border-color: rgba(162, 55, 39, 0.2);
  background: var(--cinnabar-50);
}

.roadmap__status.is-future {
  color: var(--text-soft);
}

.roadmap__desc {
  margin-top: 2px;
  padding-right: 6px;
  font-size: 12px;
  line-height: 1.72;
  color: var(--text-muted);
}

.roadmap__note {
  margin-top: 15px;
  padding-top: 12px;
  border-top: 1px dashed var(--line);
  font-size: 11px;
  line-height: 1.7;
  color: var(--text-soft);
}

/* ------------------------------------------------------------ Session card */

.session-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex: none;
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--success-bg);
  color: var(--success);
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.6;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.profile {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: rgba(248, 244, 236, 0.72);
}

.profile__text {
  min-width: 0;
}

.profile__name {
  font-family: var(--font-serif);
  font-size: 17px;
  font-weight: 600;
  line-height: 1.45;
  letter-spacing: 0.01em;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.profile__email {
  font-size: 11.5px;
  line-height: 1.55;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.profile-meta {
  margin-top: 12px;
}

.profile-meta__row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px dashed var(--line);
  font-size: 12px;
}

.profile-meta__row:last-child {
  padding-bottom: 2px;
  border-bottom: 0;
}

.profile-meta__row dt {
  flex: none;
  width: 62px;
  padding-top: 2px;
  font-size: 11px;
  line-height: 1.5;
  letter-spacing: 0.04em;
  color: var(--text-soft);
}

.profile-meta__row dd {
  flex: 1;
  min-width: 0;
  color: var(--ink-800);
}

.profile-meta__value {
  line-height: 1.6;
}

.profile-meta__value--mono {
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.7;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.profile-meta__empty {
  font-size: 11.5px;
  color: var(--text-soft);
}

.role-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin: 0 6px 4px 0;
  padding: 1px 8px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: rgba(255, 253, 248, 0.72);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.75;
  color: var(--ink-700);
}

.role-chip small {
  font-size: 9px;
  font-weight: 400;
  letter-spacing: 0.03em;
  color: var(--text-soft);
}

.session-notes {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--line);
}

.session-notes__title {
  margin-bottom: 8px;
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.12em;
  color: var(--text-soft);
}

.session-notes ul {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.session-notes li {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 11.5px;
  line-height: 1.68;
  color: var(--text-muted);
}

.session-notes li svg {
  flex: none;
  margin-top: 2px;
  color: var(--brass-500);
}

.session-notes code {
  padding: 1px 4px;
  border-radius: 4px;
  background: rgba(21, 39, 58, 0.055);
  font-size: 10px;
  color: var(--ink-700);
}

.session-notes strong {
  font-weight: 600;
  color: var(--ink-700);
}

/* ---------------------------------------------------------- Boundary card */

.boundary-card__mark {
  flex: none;
  font-family: var(--font-serif);
  font-size: 19px;
  font-style: italic;
  line-height: 1.4;
  color: var(--brass-500);
  opacity: 0.72;
}

.boundary-card__lead {
  font-size: 12.5px;
  line-height: 1.82;
  color: var(--ink-700);
}

.boundary-card__text {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.75;
  color: var(--text-muted);
}

.boundary-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 13px;
  padding-top: 12px;
  border-top: 1px dashed var(--line);
}

.boundary-list li {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--text-muted);
}

.boundary-list svg {
  flex: none;
  margin-top: 2px;
  color: var(--cinnabar-600);
}

.boundary-card__foot {
  margin-top: 12px;
  padding: 8px 10px;
  border: 1px solid rgba(162, 55, 39, 0.14);
  border-radius: 9px;
  background: var(--cinnabar-50);
  font-size: 10.5px;
  line-height: 1.7;
  color: #7a2a1e;
}

/* -------------------------------------------------------------- Next card */

.next-card {
  background:
    radial-gradient(340px 200px at 100% 0%, rgba(197, 160, 104, 0.2), transparent 70%),
    linear-gradient(160deg, #fbf6ec 0%, #f4ecdd 100%);
}

.next-card__title {
  margin-top: 5px;
}

.next-card__text {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.75;
  color: var(--text-muted);
}

.next-card__btn {
  margin-top: 14px;
}

/* ----------------------------------------------------------- Responsive */

@media (max-width: 1180px) {
  .overview-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .overview-side {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: start;
  }

  .next-card {
    grid-column: 1 / -1;
  }
}

@media (max-width: 860px) {
  .hero {
    display: block;
  }

  .hero__emblem {
    position: absolute;
    top: -40px;
    right: -62px;
    width: 250px;
    opacity: 0.18;
    pointer-events: none;
  }

  .hero__content {
    position: relative;
    z-index: 2;
  }
}

@media (max-width: 760px) {
  .overview-side {
    display: flex;
  }

  .card {
    padding: 18px;
    border-radius: 16px;
  }

  .hero {
    padding: 22px 18px;
    border-radius: 18px;
  }

  .hero__facts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 11px 16px;
    margin-top: 20px;
    padding-top: 14px;
  }

  .hero__facts > div {
    padding-right: 0;
    margin-right: 0;
    border-right: 0;
  }

  .overview-grid {
    gap: 16px;
    margin-top: 16px;
  }

  .overview-main,
  .overview-side {
    gap: 16px;
  }

  .scope-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 480px) {
  .hero__title {
    font-size: 25px;
  }

  .hero__actions {
    align-items: stretch;
    gap: 10px;
  }

  .hero__cta {
    width: 100%;
  }

  .hero__emblem {
    top: -52px;
    right: -78px;
    width: 220px;
    opacity: 0.14;
  }

  .section-title {
    font-size: 18px;
  }

  .scope-item {
    padding: 11px;
  }
}

@media (max-width: 360px) {
  .hero__title {
    font-size: 23px;
  }
}
</style>
