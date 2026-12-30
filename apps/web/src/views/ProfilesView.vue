<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { Profile } from '@mingli/contracts'
import {
  ArrowRight,
  CalendarClock,
  Download,
  Plus,
  RefreshCw,
  Share2,
  TriangleAlert,
  UserRound,
  UsersRound,
} from 'lucide-vue-next'

import { listProfiles } from '@/api/profiles'
import { exportMyData } from '@/api/export'
import { getErrorMessage, getRequestId } from '@/lib/errors'
import { formatDate } from '@/lib/format'
import {
  ACCESS_LABELS,
  GENDER_LABELS,
  RELATIONSHIP_LABELS,
  formatCalendarDate,
  formatTimeSummary,
  profileInitial,
} from '@/lib/profileFormat'
import { navigate } from '@/router'

const profiles = ref<Profile[]>([])
const loading = ref(true)
const error = ref('')
const requestId = ref('')
const loadedAt = ref('')
const exporting = ref(false)
const exportError = ref('')
const exportRequestId = ref('')

const ownerCount = computed(() => profiles.value.filter((item) => item.access === 'owner').length)
const sharedCount = computed(() => profiles.value.filter((item) => item.access !== 'owner').length)

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  requestId.value = ''
  try {
    const page = await listProfiles()
    profiles.value = page.items
    loadedAt.value = new Date().toISOString()
  } catch (cause) {
    error.value = getErrorMessage(cause, '无法读取人物档案，请稍后重试。')
    requestId.value = getRequestId(cause)
  } finally {
    loading.value = false
  }
}

function createProfile(): void {
  navigate('profile-new')
}

function openProfile(profile: Profile): void {
  navigate('profile-detail', { id: profile.id })
}

async function exportData(): Promise<void> {
  if (exporting.value) return
  exporting.value = true
  exportError.value = ''
  exportRequestId.value = ''
  try {
    await exportMyData()
  } catch (cause) {
    exportError.value = getErrorMessage(cause, '导出失败，请稍后重试。')
    exportRequestId.value = getRequestId(cause)
  } finally {
    exporting.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="view profiles">
    <header class="page-head">
      <div>
        <p class="eyebrow"><span class="page-head__line" aria-hidden="true"></span>人物档案 · R1 基础底座</p>
        <h1 class="page-title">家庭档案簿</h1>
        <p class="page-lede">
          统一管理本人、伴侣、子女和其他成员的出生资料。每次修改出生信息都会生成新的只读版本，历史结果不会被覆盖。
        </p>
      </div>
      <div class="page-head__actions">
        <button
          type="button"
          class="btn btn--secondary"
          :disabled="exporting"
          :aria-busy="exporting"
          data-testid="export-data"
          title="导出本人拥有的档案、全部出生版本与历法快照、分享关系及工程记录；不包含共享给本人的档案。"
          @click="exportData"
        >
          <Download :size="15" :stroke-width="1.9" :class="{ spin: exporting }" aria-hidden="true" />
          {{ exporting ? '正在准备导出…' : '导出我的数据' }}
        </button>
        <button type="button" class="btn btn--secondary" :disabled="loading" @click="load">
          <RefreshCw :size="15" :stroke-width="1.9" :class="{ spin: loading }" aria-hidden="true" />刷新
        </button>
        <button type="button" class="btn btn--primary" @click="createProfile">
          <Plus :size="16" :stroke-width="2" aria-hidden="true" />新建档案
        </button>
      </div>
    </header>

    <p class="export-note">
      导出仅包含本人拥有的档案、全部出生版本与历法快照、已授予的分享关系和工程记录，不包含共享给本人的档案。文件为明文 JSON，请妥善保管。
    </p>

    <div v-if="exportError" class="alert alert--error" role="alert" data-testid="export-error">
      <TriangleAlert :size="18" :stroke-width="1.9" aria-hidden="true" />
      <div class="alert__body">
        <strong>导出失败：</strong>{{ exportError }}
        <span v-if="exportRequestId" class="alert__meta">请求编号 <code>{{ exportRequestId }}</code></span>
      </div>
    </div>

    <div class="profile-summary" aria-label="档案概览">
      <div class="summary-cell">
        <span class="summary-cell__label">可访问档案</span>
        <strong class="summary-cell__value">{{ loading ? '—' : profiles.length }}</strong>
        <span class="summary-cell__note">包括本人拥有与共享给我</span>
      </div>
      <div class="summary-cell">
        <span class="summary-cell__label">我拥有的档案</span>
        <strong class="summary-cell__value">{{ loading ? '—' : ownerCount }}</strong>
        <span class="summary-cell__note">可分享、撤销与删除</span>
      </div>
      <div class="summary-cell">
        <span class="summary-cell__label">共享给我的</span>
        <strong class="summary-cell__value">{{ loading ? '—' : sharedCount }}</strong>
        <span class="summary-cell__note">按授权级别查看或编辑</span>
      </div>
    </div>

    <div v-if="error" class="alert alert--error" role="alert">
      <TriangleAlert :size="18" :stroke-width="1.9" aria-hidden="true" />
      <div class="alert__body">
        <strong>档案读取失败：</strong>{{ error }}
        <span v-if="requestId" class="alert__meta">请求编号 <code>{{ requestId }}</code></span>
        <button type="button" class="btn btn--secondary btn--sm alert__retry" @click="load">重试</button>
      </div>
    </div>

    <div v-if="loading" class="profile-grid" aria-busy="true" aria-label="正在加载人物档案">
      <div v-for="index in 3" :key="index" class="profile-card profile-card--skeleton">
        <span class="skeleton skeleton--avatar"></span>
        <span class="skeleton skeleton--line skeleton--line-lg"></span>
        <span class="skeleton skeleton--line"></span>
        <span class="skeleton skeleton--line skeleton--line-sm"></span>
      </div>
    </div>

    <section v-else-if="profiles.length === 0 && !error" class="empty-state" aria-live="polite">
      <span class="empty-state__icon" aria-hidden="true"><UsersRound :size="32" :stroke-width="1.5" /></span>
      <p class="eyebrow">尚未建档</p>
      <h2 class="empty-state__title">从一位重要的人开始</h2>
      <p class="empty-state__text">创建一个合成或真实的个人档案，记录出生日期、时间准确度与出生地；不确定的时刻会被如实标记，不会默认补成某个钟点。</p>
      <button type="button" class="btn btn--primary" @click="createProfile">
        <Plus :size="16" :stroke-width="2" aria-hidden="true" />新建第一个人物档案
      </button>
    </section>

    <section v-else-if="!error" aria-labelledby="profile-list-title">
      <div class="list-head">
        <h2 id="profile-list-title" class="section-title">全部档案</h2>
        <span class="list-head__meta">
          共 {{ profiles.length }} 份
          <template v-if="loadedAt">· 更新于 {{ formatDate(loadedAt) }}</template>
        </span>
      </div>
      <ul class="profile-grid">
        <li v-for="profile in profiles" :key="profile.id" class="profile-card">
          <div class="profile-card__top">
            <span class="avatar avatar--lg profile-card__avatar" aria-hidden="true">{{ profileInitial(profile.displayName) }}</span>
            <div class="profile-card__identity">
              <div class="profile-card__title-row">
                <h3 class="profile-card__name">{{ profile.displayName }}</h3>
                <span class="access-badge" :class="`access-badge--${profile.access}`">
                  <Share2 v-if="profile.access !== 'owner'" :size="11" :stroke-width="1.9" aria-hidden="true" />
                  <UserRound v-else :size="11" :stroke-width="1.9" aria-hidden="true" />
                  {{ ACCESS_LABELS[profile.access] }}
                </span>
              </div>
              <p class="profile-card__relation">
                {{ RELATIONSHIP_LABELS[profile.relationship] }} · {{ GENDER_LABELS[profile.gender] }} · 出生信息 v{{ profile.currentVersion }}
              </p>
            </div>
          </div>

          <div class="profile-card__birth">
            <CalendarClock :size="16" :stroke-width="1.8" aria-hidden="true" />
            <div>
              <p class="profile-card__date">
                {{ formatCalendarDate(profile.currentBirth.payload.calendar, true) }}
                <span class="profile-card__sep">·</span>
                {{ formatTimeSummary(profile.currentBirth.payload.calendar) }}
              </p>
              <p class="profile-card__place">
                {{ profile.currentBirth.payload.calendar.timezone }}
                <template v-if="profile.currentBirth.payload.city"> · {{ profile.currentBirth.payload.city }}</template>
                <template v-else-if="profile.currentBirth.payload.placeName"> · {{ profile.currentBirth.payload.placeName }}</template>
              </p>
            </div>
          </div>

          <div class="profile-card__foot">
            <span class="profile-card__updated">最近更新 {{ formatDate(profile.updatedAt) }}</span>
            <button type="button" class="btn btn--ghost btn--sm profile-card__open" @click="openProfile(profile)">
              查看档案<ArrowRight :size="14" :stroke-width="1.9" aria-hidden="true" />
            </button>
          </div>
        </li>
      </ul>
      <div class="profiles__footnote">
        <Share2 :size="14" :stroke-width="1.8" aria-hidden="true" />
        <span>档案内容在服务端加密存储；仅所有者与被授权成员可以访问。</span>
        <a href="#/verify" class="text-link">查看 R0 工程验证</a>
      </div>
    </section>
  </div>
</template>

<style scoped>
.profiles {
  max-width: 1180px;
  margin: 0 auto;
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 22px;
}

.page-head__line {
  display: inline-block;
  width: 24px;
  height: 1px;
  margin-right: 8px;
  vertical-align: middle;
  background: var(--cinnabar-500);
}

.page-title {
  margin-top: 6px;
  font-family: var(--font-serif);
  font-size: clamp(28px, 3.2vw, 38px);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: -0.02em;
  color: var(--ink-900);
}

.page-lede {
  max-width: 700px;
  margin-top: 9px;
  font-size: 14px;
  line-height: 1.8;
  color: var(--text-muted);
}

.page-head__actions {
  display: flex;
  flex-wrap: wrap;
  flex: none;
  gap: 9px;
}

.export-note {
  margin: -8px 0 18px;
  max-width: 780px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-soft);
}

.profile-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  margin-bottom: 22px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.summary-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 16px 20px;
}

.summary-cell + .summary-cell {
  border-left: 1px solid var(--line-soft);
}

.summary-cell__label {
  font-size: 11px;
  letter-spacing: 0.1em;
  color: var(--text-soft);
}

.summary-cell__value {
  font-family: var(--font-serif);
  font-size: 28px;
  font-weight: 600;
  line-height: 1.25;
  color: var(--ink-900);
}

.summary-cell__note {
  font-size: 11.5px;
  color: var(--text-muted);
}

.alert__retry {
  margin-top: 7px;
}

.list-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.list-head__meta {
  font-size: 12px;
  color: var(--text-muted);
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 15px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.profile-card {
  display: flex;
  flex-direction: column;
  gap: 15px;
  min-width: 0;
  padding: 19px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-sm);
  transition:
    border-color 0.2s var(--ease),
    box-shadow 0.2s var(--ease),
    transform 0.2s var(--ease);
}

.profile-card:hover:not(.profile-card--skeleton) {
  border-color: rgba(184, 69, 47, 0.28);
  box-shadow: var(--shadow-md);
  transform: translateY(-1px);
}

.profile-card__top {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.profile-card__identity {
  min-width: 0;
}

.profile-card__title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
}

.profile-card__name {
  font-family: var(--font-serif);
  font-size: 18px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.profile-card__relation {
  margin-top: 2px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--text-muted);
}

.access-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.6;
  color: #266056;
  background: rgba(47, 110, 98, 0.09);
  border: 1px solid rgba(47, 110, 98, 0.15);
}

.access-badge--owner {
  color: #8b4a1f;
  background: rgba(170, 113, 49, 0.09);
  border-color: rgba(170, 113, 49, 0.18);
}

.access-badge--view {
  color: #5d6470;
  background: rgba(21, 39, 58, 0.055);
  border-color: rgba(21, 39, 58, 0.09);
}

.profile-card__birth {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 11px 12px;
  border-radius: 10px;
  background: var(--surface-sunken);
  color: var(--text-muted);
}

.profile-card__birth > svg {
  flex: none;
  margin-top: 1px;
  color: var(--cinnabar-600);
}

.profile-card__date {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.65;
  color: var(--ink-800);
}

.profile-card__sep {
  color: var(--text-soft);
}

.profile-card__place {
  margin-top: 2px;
  font-size: 11.5px;
  line-height: 1.6;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.profile-card__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: auto;
  padding-top: 11px;
  border-top: 1px solid var(--line-soft);
}

.profile-card__updated {
  font-size: 11px;
  color: var(--text-soft);
}

.profile-card__open {
  font-size: 12.5px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 44px 28px 48px;
  text-align: center;
  border: 1px dashed rgba(21, 39, 58, 0.2);
  border-radius: var(--radius-xl);
  background:
    radial-gradient(circle at 50% 0%, rgba(170, 113, 49, 0.07), transparent 45%),
    var(--surface);
}

.empty-state__icon {
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  margin-bottom: 17px;
  border-radius: 50%;
  background: var(--ink-900);
  color: var(--brass-300);
  box-shadow: 0 10px 26px rgba(21, 39, 58, 0.2);
}

.empty-state__title {
  margin-top: 5px;
  font-family: var(--font-serif);
  font-size: 23px;
  font-weight: 600;
  color: var(--ink-900);
}

.empty-state__text {
  max-width: 470px;
  margin: 7px 0 20px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--text-muted);
}

.profile-card--skeleton {
  gap: 12px;
}

.skeleton--avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
}

.skeleton--line {
  width: 72%;
  height: 10px;
  border-radius: 5px;
}

.skeleton--line-lg {
  width: 52%;
  height: 16px;
  margin-top: 2px;
}

.skeleton--line-sm {
  width: 38%;
}

.profiles__footnote {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
  margin-top: 19px;
  font-size: 11.5px;
  line-height: 1.6;
  color: var(--text-muted);
}

.text-link {
  margin-left: auto;
  color: var(--cinnabar-700);
  font-weight: 600;
  text-decoration: none;
}

.text-link:hover {
  text-decoration: underline;
}

@media (max-width: 900px) {
  .page-head {
    flex-direction: column;
    gap: 14px;
  }
  .profile-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 620px) {
  .profile-summary {
    grid-template-columns: 1fr;
  }
  .summary-cell + .summary-cell {
    border-left: 0;
    border-top: 1px solid var(--line-soft);
  }
  .profile-card {
    padding: 16px;
  }
  .list-head {
    flex-direction: column;
    gap: 3px;
  }
  .empty-state {
    padding: 34px 18px 37px;
  }
  .text-link {
    width: 100%;
    margin-left: 21px;
  }
}
</style>
