<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import type {
  BirthInfo,
  BirthInfoPayload,
  ProfileDetail,
  ProfilePatch,
  ProfileShare,
  ShareAccess,
} from '@mingli/contracts'
import {
  ArrowLeft,
  CalendarClock,
  Check,
  Clock3,
  Edit3,
  LoaderCircle,
  MapPin,
  Plus,
  RefreshCw,
  Save,
  Share2,
  ShieldCheck,
  Trash2,
  TriangleAlert,
  UserRound,
  UsersRound,
  X,
} from 'lucide-vue-next'

import {
  addBirthInfo,
  deleteProfile,
  getProfile,
  listBirthInfos,
  listProfileShares,
  revokeProfileShare,
  shareProfile,
  updateProfile,
} from '@/api/profiles'
import BirthForm from '@/components/BirthForm.vue'
import CalendarSummary from '@/components/CalendarSummary.vue'
import { getErrorMessage, getRequestId } from '@/lib/errors'
import { formatDate } from '@/lib/format'
import {
  ACCESS_LABELS,
  ACCURACY_LABELS,
  GENDER_LABELS,
  RELATIONSHIP_LABELS,
  SHARE_ACCESS_LABELS,
  formatCalendarDate,
  formatClockDisplay,
  formatLunarDate,
  formatTimeSummary,
  profileInitial,
} from '@/lib/profileFormat'
import {
  createProfileMetaDraft,
  emptyProfileMetaErrors,
  genderOptions,
  profileFieldForServerMessage,
  profileMetaFromProfile,
  relationshipOptions,
  shareAccessOptions,
  shareFieldForServerMessage,
  toProfilePatch,
  validateProfileMeta,
  validateShareForm,
} from '@/lib/profileValidation'
import { navigate } from '@/router'
import { authState } from '@/stores/auth'

const props = withDefaults(defineProps<{ profileId: string; startEditing?: boolean }>(), {
  startEditing: false,
})

type LoadErrorKind = 'not_found' | 'generic'

function snapshotSummary(item: BirthInfo): string {
  const snapshot = item.calendar
  if (snapshot === undefined) return ''
  const instant = snapshot.instant?.utc ?? '未生成 UTC'
  return `${formatLunarDate(snapshot.lunarDate)} · ${instant} · 年柱 ${snapshot.ganZhi.year} · 算法 ${snapshot.provenance.algorithmVersion} / 规则 ${snapshot.provenance.ruleVersion}`
}

const profile = ref<ProfileDetail | null>(null)
const history = ref<BirthInfo[]>([])
const shares = ref<ProfileShare[]>([])
const loading = ref(true)
const loadError = ref('')
const loadErrorKind = ref<LoadErrorKind>('generic')
const loadRequestId = ref('')
const historyLoading = ref(false)
const historyError = ref('')
const sharesLoading = ref(false)
const sharesError = ref('')

const editing = ref(false)
const meta = reactive(createProfileMetaDraft())
const metaErrors = ref(emptyProfileMetaErrors())
const updateBusy = ref(false)
const updateError = ref('')
const updateRequestId = ref('')

const addingVersion = ref(false)
const versionFormKey = ref(0)
const versionBusy = ref(false)
const versionError = ref('')
const versionRequestId = ref('')

const notice = ref('')
const confirmDelete = ref(false)
const deleteBusy = ref(false)
const deleteError = ref('')
const deleteRequestId = ref('')

const shareEmail = ref('')
const shareAccess = ref<ShareAccess>('view')
const shareErrors = ref({ email: '', access: '' })
const shareBusy = ref(false)
const shareServerError = ref('')
const shareRequestId = ref('')
const revokeCandidate = ref('')
const revokingId = ref('')
const actionError = ref('')
const actionRequestId = ref('')

const canEdit = computed(() => profile.value !== null && (profile.value.access === 'owner' || profile.value.access === 'edit'))
const isOwner = computed(() => profile.value?.access === 'owner')
const current = computed(() => profile.value?.currentBirth ?? null)
const sortedHistory = computed(() => [...history.value].sort((left, right) => right.version - left.version))

function clearActionMessages(): void {
  notice.value = ''
  updateError.value = ''
  updateRequestId.value = ''
  versionError.value = ''
  versionRequestId.value = ''
  shareServerError.value = ''
  shareRequestId.value = ''
  actionError.value = ''
  actionRequestId.value = ''
}

async function loadHistory(): Promise<void> {
  if (profile.value === null) {
    return
  }
  historyLoading.value = true
  historyError.value = ''
  try {
    const page = await listBirthInfos(profile.value.id)
    history.value = page.items
  } catch (error) {
    historyError.value = getErrorMessage(error, '出生信息历史读取失败。')
  } finally {
    historyLoading.value = false
  }
}

async function loadShares(): Promise<void> {
  if (profile.value === null || profile.value.access !== 'owner') {
    shares.value = []
    return
  }
  sharesLoading.value = true
  sharesError.value = ''
  try {
    const page = await listProfileShares(profile.value.id)
    shares.value = page.items
  } catch (error) {
    sharesError.value = getErrorMessage(error, '分享列表读取失败。')
  } finally {
    sharesLoading.value = false
  }
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = ''
  loadRequestId.value = ''
  editing.value = false
  addingVersion.value = false
  confirmDelete.value = false
  clearActionMessages()
  try {
    const detail = await getProfile(props.profileId)
    profile.value = detail
    if (props.startEditing && detail.access !== 'view') {
      beginEditMeta()
    }
    await Promise.all([loadHistory(), loadShares()])
  } catch (error) {
    profile.value = null
    const message = getErrorMessage(error, '人物档案读取失败，请稍后重试。')
    loadError.value = message
    loadRequestId.value = getRequestId(error)
    loadErrorKind.value = /不存在|无权访问|not_found/i.test(message) ? 'not_found' : 'generic'
  } finally {
    loading.value = false
  }
}

function goList(): void {
  navigate('profiles')
}

function beginEditMeta(): void {
  if (profile.value === null || !canEdit.value) {
    return
  }
  Object.assign(meta, profileMetaFromProfile(profile.value))
  metaErrors.value = emptyProfileMetaErrors()
  updateError.value = ''
  updateRequestId.value = ''
  addingVersion.value = false
  editing.value = true
}

function cancelEditMeta(): void {
  editing.value = false
  metaErrors.value = emptyProfileMetaErrors()
  updateError.value = ''
  updateRequestId.value = ''
}

async function saveMeta(): Promise<void> {
  if (profile.value === null) {
    return
  }
  const validation = validateProfileMeta(meta)
  metaErrors.value = validation.errors
  if (!validation.ok || validation.values === null) {
    return
  }
  const patch: ProfilePatch = toProfilePatch(validation.values)
  updateBusy.value = true
  updateError.value = ''
  updateRequestId.value = ''
  notice.value = ''
  try {
    const updated = await updateProfile(profile.value.id, patch, authState.csrfToken)
    profile.value = updated
    editing.value = false
    notice.value = '档案识别信息已更新；出生信息版本保持不变。'
  } catch (error) {
    const message = getErrorMessage(error, '档案识别信息更新失败。')
    updateError.value = message
    updateRequestId.value = getRequestId(error)
    const field = profileFieldForServerMessage(message)
    if (field !== null) {
      metaErrors.value = { ...metaErrors.value, [field]: message }
    }
  } finally {
    updateBusy.value = false
  }
}

function openAddVersion(): void {
  if (!canEdit.value) {
    return
  }
  editing.value = false
  addingVersion.value = true
  versionFormKey.value += 1
  versionError.value = ''
  versionRequestId.value = ''
  notice.value = ''
}

function closeAddVersion(): void {
  if (versionBusy.value) {
    return
  }
  addingVersion.value = false
  versionError.value = ''
  versionRequestId.value = ''
}

async function handleVersionSubmit(birth: BirthInfoPayload): Promise<void> {
  if (profile.value === null) {
    return
  }
  versionBusy.value = true
  versionError.value = ''
  versionRequestId.value = ''
  notice.value = ''
  try {
    const updated = await addBirthInfo(profile.value.id, birth, authState.csrfToken)
    profile.value = updated
    addingVersion.value = false
    notice.value = `已保存新的出生信息版本 v${updated.currentVersion}；旧版本保持只读。`
    await loadHistory()
  } catch (error) {
    versionError.value = getErrorMessage(error, '出生信息版本保存失败。')
    versionRequestId.value = getRequestId(error)
  } finally {
    versionBusy.value = false
  }
}

function askDelete(): void {
  if (!isOwner.value) {
    return
  }
  confirmDelete.value = true
  deleteError.value = ''
  deleteRequestId.value = ''
  editing.value = false
  addingVersion.value = false
}

function cancelDelete(): void {
  if (deleteBusy.value) {
    return
  }
  confirmDelete.value = false
  deleteError.value = ''
  deleteRequestId.value = ''
}

async function handleDelete(): Promise<void> {
  if (profile.value === null) {
    return
  }
  deleteBusy.value = true
  deleteError.value = ''
  deleteRequestId.value = ''
  try {
    await deleteProfile(profile.value.id, authState.csrfToken)
    navigate('profiles', { replace: true })
  } catch (error) {
    deleteError.value = getErrorMessage(error, '删除档案失败，请稍后重试。')
    deleteRequestId.value = getRequestId(error)
  } finally {
    deleteBusy.value = false
  }
}

async function handleShare(): Promise<void> {
  if (profile.value === null) {
    return
  }
  const validation = validateShareForm(shareEmail.value, shareAccess.value)
  shareErrors.value = validation.errors
  shareServerError.value = ''
  shareRequestId.value = ''
  if (!validation.ok || validation.values === null) {
    return
  }
  shareBusy.value = true
  try {
    await shareProfile(profile.value.id, validation.values, authState.csrfToken)
    shareEmail.value = ''
    shareAccess.value = 'view'
    shareErrors.value = { email: '', access: '' }
    notice.value = '分享权限已保存。'
    await loadShares()
  } catch (error) {
    const message = getErrorMessage(error, '保存分享权限失败。')
    shareServerError.value = message
    shareRequestId.value = getRequestId(error)
    const field = shareFieldForServerMessage(message)
    if (field !== null) {
      shareErrors.value = { ...shareErrors.value, [field]: message }
    }
  } finally {
    shareBusy.value = false
  }
}

async function confirmRevoke(share: ProfileShare): Promise<void> {
  if (profile.value === null) {
    return
  }
  revokingId.value = share.granteeUserId
  actionError.value = ''
  actionRequestId.value = ''
  try {
    await revokeProfileShare(profile.value.id, share.granteeUserId, authState.csrfToken)
    shares.value = shares.value.filter((item) => item.granteeUserId !== share.granteeUserId)
    revokeCandidate.value = ''
    notice.value = `已撤销 ${share.email} 的访问权限。`
  } catch (error) {
    actionError.value = getErrorMessage(error, '撤销分享失败，请稍后重试。')
    actionRequestId.value = getRequestId(error)
  } finally {
    revokingId.value = ''
  }
}

function rawTimeLabel(calendar: BirthInfo['payload']['calendar']): string {
  if (calendar.timeAccuracy === 'exact' || calendar.timeAccuracy === 'approximate') {
    return formatClockDisplay(calendar.time) || '—'
  }
  if (calendar.timeAccuracy === 'range') {
    return `${formatClockDisplay(calendar.rangeStart)} – ${formatClockDisplay(calendar.rangeEnd)}`
  }
  if (calendar.timeAccuracy === 'shichen') {
    return calendar.shichen ? `${calendar.shichen}时` : '—'
  }
  return '未知 / 未记录'
}

function coordinatesText(birth: BirthInfo): string {
  const payload = birth.payload
  if (payload.latitude === null || payload.longitude === null) {
    return '未填写'
  }
  return `${payload.latitude}, ${payload.longitude}${payload.coordinateSource ? ` · ${payload.coordinateSource}` : ''}`
}

function placeText(birth: BirthInfo): string {
  const payload = birth.payload
  const parts = [payload.country, payload.province, payload.city, payload.placeName].filter((item) => item.trim() !== '')
  return parts.length > 0 ? parts.join(' / ') : '未填写'
}

function versionCreatedBy(birth: BirthInfo): string {
  if (birth.createdBy === '') {
    return '—'
  }
  return birth.createdBy === profile.value?.ownerUserId ? '档案所有者' : birth.createdBy
}

watch(
  () => props.profileId,
  () => {
    void load()
  },
)

onMounted(() => {
  void load()
})
</script>

<template>
  <div class="view profile-detail">
    <header class="detail-head">
      <button type="button" class="back-link" @click="goList">
        <ArrowLeft :size="15" :stroke-width="1.9" aria-hidden="true" />返回档案列表
      </button>

      <div v-if="profile" class="detail-head__row">
        <div class="detail-head__identity">
          <span class="avatar avatar--xl" aria-hidden="true">{{ profileInitial(profile.displayName) }}</span>
          <div>
            <p class="eyebrow">人物档案 · 出生信息 v{{ profile.currentVersion }}</p>
            <h1 class="detail-head__title">{{ profile.displayName }}</h1>
            <div class="detail-head__badges">
              <span class="access-badge" :class="`access-badge--${profile.access}`">
                <UserRound v-if="profile.access === 'owner'" :size="11" :stroke-width="1.9" aria-hidden="true" />
                <Share2 v-else :size="11" :stroke-width="1.9" aria-hidden="true" />
                {{ ACCESS_LABELS[profile.access] }}
              </span>
              <span class="detail-chip">{{ RELATIONSHIP_LABELS[profile.relationship] }}</span>
              <span class="detail-chip">{{ GENDER_LABELS[profile.gender] }}</span>
            </div>
          </div>
        </div>
        <div class="detail-head__actions">
          <button type="button" class="btn btn--ghost" :disabled="loading" @click="load">
            <RefreshCw :size="15" :stroke-width="1.9" :class="{ spin: loading }" aria-hidden="true" />刷新
          </button>
          <button v-if="canEdit && !editing" type="button" class="btn btn--secondary" @click="beginEditMeta()">
            <Edit3 :size="15" :stroke-width="1.8" aria-hidden="true" />编辑识别信息
          </button>
          <button v-if="canEdit && !addingVersion" type="button" class="btn btn--primary" @click="openAddVersion">
            <Plus :size="16" :stroke-width="2" aria-hidden="true" />新增出生信息版本
          </button>
          <button v-if="isOwner && !confirmDelete" type="button" class="btn btn--ghost detail-head__danger" @click="askDelete">
            <Trash2 :size="15" :stroke-width="1.8" aria-hidden="true" />删除档案
          </button>
        </div>
      </div>
    </header>

    <div v-if="loading" class="detail-loading" role="status" aria-live="polite">
      <span class="skeleton skeleton--line skeleton--line-lg"></span>
      <span class="skeleton skeleton--line"></span>
      <span class="skeleton skeleton--line skeleton--line-sm"></span>
      <p class="detail-loading__text"><LoaderCircle :size="14" class="spin" aria-hidden="true" />正在读取档案与出生信息…</p>
    </div>

    <section v-else-if="loadError" class="detail-error" role="alert">
      <span class="detail-error__icon" aria-hidden="true"><TriangleAlert :size="26" :stroke-width="1.7" /></span>
      <h2>{{ loadErrorKind === 'not_found' ? '没有找到这份档案' : '暂时无法读取档案' }}</h2>
      <p>{{ loadError }}</p>
      <p v-if="loadRequestId" class="detail-error__meta">请求编号 <code>{{ loadRequestId }}</code></p>
      <p v-if="loadErrorKind === 'not_found'" class="detail-error__hint">档案可能已被所有者删除或撤销分享；未授权的档案会按不存在处理。</p>
      <div class="detail-error__actions">
        <button type="button" class="btn btn--secondary" @click="load"><RefreshCw :size="15" stroke-width="1.9" aria-hidden="true" />重试</button>
        <button type="button" class="btn btn--ghost" @click="goList">返回档案列表</button>
      </div>
    </section>

    <template v-else-if="profile">
      <div v-if="notice" class="alert alert--info detail-notice" role="status">
        <Check :size="17" :stroke-width="2" aria-hidden="true" />
        <div class="alert__body">{{ notice }}</div>
        <button type="button" class="detail-notice__close" aria-label="关闭提示" @click="notice = ''"><X :size="14" aria-hidden="true" /></button>
      </div>

      <div v-if="profile.access === 'view'" class="alert alert--info">
        <ShieldCheck :size="17" :stroke-width="1.9" aria-hidden="true" />
        <div class="alert__body">你以<strong>只读共享</strong>身份查看这份档案，不能修改识别信息、新增版本或管理分享。</div>
      </div>
      <div v-else-if="profile.access === 'edit'" class="alert alert--warning">
        <ShieldCheck :size="17" :stroke-width="1.9" aria-hidden="true" />
        <div class="alert__body">你拥有<strong>可编辑共享</strong>权限，可以修改识别信息与新增出生信息版本；分享管理和删除仍由所有者决定。</div>
      </div>

      <section v-if="confirmDelete" class="delete-panel" role="alertdialog" aria-labelledby="delete-title">
        <div class="delete-panel__head">
          <span class="delete-panel__icon" aria-hidden="true"><Trash2 :size="18" :stroke-width="1.8" /></span>
          <div>
            <h2 id="delete-title">确认删除「{{ profile.displayName }}」？</h2>
            <p>档案、全部出生信息版本和分享关系将被永久删除，无法恢复。若其他成员正在使用，他们也会立即失去访问。</p>
          </div>
        </div>
        <p v-if="deleteError" class="field__error" role="alert">
          <TriangleAlert :size="14" aria-hidden="true" />删除失败：{{ deleteError }}
          <span v-if="deleteRequestId">（请求编号 {{ deleteRequestId }}）</span>
        </p>
        <div class="delete-panel__actions">
          <button type="button" class="btn btn--secondary" :disabled="deleteBusy" @click="cancelDelete">取消</button>
          <button type="button" class="btn btn--danger" :disabled="deleteBusy" @click="handleDelete">
            <LoaderCircle v-if="deleteBusy" :size="15" class="spin" aria-hidden="true" />
            <Trash2 v-else :size="15" :stroke-width="1.8" aria-hidden="true" />
            {{ deleteBusy ? '正在删除…' : '确认永久删除' }}
          </button>
        </div>
      </section>

      <div class="detail-grid">
        <div class="detail-main">
          <section v-if="editing" class="detail-card edit-card" aria-labelledby="edit-meta-title">
            <header class="detail-card__head">
              <div>
                <p class="eyebrow">编辑识别信息</p>
                <h2 id="edit-meta-title" class="section-title">只修改姓名、关系、性别和备注</h2>
              </div>
              <button type="button" class="icon-button" aria-label="关闭编辑" :disabled="updateBusy" @click="cancelEditMeta"><X :size="17" aria-hidden="true" /></button>
            </header>
            <p class="detail-card__hint">这里不会覆盖出生信息；修改出生日期或时间应新增一个版本。</p>
            <div v-if="updateError" class="alert alert--error" role="alert">
              <TriangleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
              <div class="alert__body">更新失败：{{ updateError }}<span v-if="updateRequestId" class="alert__meta">请求编号 <code>{{ updateRequestId }}</code></span></div>
            </div>
            <form class="meta-form" novalidate @submit.prevent="saveMeta">
              <div class="field">
                <label class="field__label" for="detail-display-name">名称或昵称 <span class="field__required" aria-hidden="true">*</span></label>
                <input id="detail-display-name" v-model="meta.displayName" class="input" type="text" maxlength="80" :aria-invalid="metaErrors.displayName !== ''" />
                <p v-if="metaErrors.displayName" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.displayName }}</p>
              </div>
              <div class="field">
                <label class="field__label" for="detail-relationship">与本人的关系 <span class="field__required" aria-hidden="true">*</span></label>
                <select id="detail-relationship" v-model="meta.relationship" class="input" :aria-invalid="metaErrors.relationship !== ''">
                  <option v-for="option in relationshipOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
                </select>
                <p v-if="metaErrors.relationship" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.relationship }}</p>
              </div>
              <div class="field">
                <label class="field__label" for="detail-gender">性别 <span class="field__optional">可选</span></label>
                <select id="detail-gender" v-model="meta.gender" class="input" :aria-invalid="metaErrors.gender !== ''">
                  <option v-for="option in genderOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
                </select>
                <p v-if="metaErrors.gender" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.gender }}</p>
              </div>
              <div class="field meta-form__full">
                <label class="field__label" for="detail-notes">备注 <span class="field__optional">可选</span></label>
                <textarea id="detail-notes" v-model="meta.notes" class="textarea" rows="3" maxlength="1000" :aria-invalid="metaErrors.notes !== ''" />
                <p v-if="metaErrors.notes" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.notes }}</p>
              </div>
              <div class="meta-form__actions">
                <button type="button" class="btn btn--ghost" :disabled="updateBusy" @click="cancelEditMeta">取消</button>
                <button type="submit" class="btn btn--primary" :disabled="updateBusy">
                  <LoaderCircle v-if="updateBusy" :size="15" class="spin" aria-hidden="true" />
                  <Save v-else :size="15" :stroke-width="1.9" aria-hidden="true" />
                  {{ updateBusy ? '正在保存…' : '保存识别信息' }}
                </button>
              </div>
            </form>
          </section>

          <section v-if="addingVersion" class="detail-card version-form-card" aria-labelledby="add-version-title">
            <header class="detail-card__head">
              <div>
                <p class="eyebrow">新增出生信息版本</p>
                <h2 id="add-version-title" class="section-title">当前 v{{ profile.currentVersion }}，将保存为 v{{ profile.currentVersion + 1 }}</h2>
              </div>
              <button type="button" class="icon-button" aria-label="关闭新增版本" :disabled="versionBusy" @click="closeAddVersion"><X :size="17" aria-hidden="true" /></button>
            </header>
            <p class="detail-card__hint">新版本保存后成为当前版本；v{{ profile.currentVersion }} 及更早版本继续只读保留。历史计算不会自动改变。</p>
            <BirthForm
              :key="versionFormKey"
              submit-label="保存为新版本"
              :busy="versionBusy"
              :server-error="versionError"
              :server-request-id="versionRequestId"
              @submit="handleVersionSubmit"
            />
          </section>

          <section class="detail-card birth-current" aria-labelledby="current-birth-title">
            <header class="detail-card__head">
              <div>
                <p class="eyebrow">当前出生信息</p>
                <h2 id="current-birth-title" class="section-title">版本 v{{ profile.currentBirth.version }} · {{ formatCalendarDate(profile.currentBirth.payload.calendar, true) }}</h2>
              </div>
              <span class="version-badge"><Check :size="11" :stroke-width="2" aria-hidden="true" />当前版本</span>
            </header>

            <template v-if="current">
              <div class="birth-meta-strip">
                <span><Clock3 :size="13" :stroke-width="1.8" aria-hidden="true" />{{ ACCURACY_LABELS[current.payload.calendar.timeAccuracy] }} · {{ formatTimeSummary(current.payload.calendar) }}</span>
                <span><MapPin :size="13" :stroke-width="1.8" aria-hidden="true" />{{ current.payload.calendar.timezone }}</span>
                <span><CalendarClock :size="13" :stroke-width="1.8" aria-hidden="true" />保存于 {{ formatDate(current.createdAt) }}</span>
              </div>

              <div v-if="profile.calendar" class="birth-calendar">
                <CalendarSummary :conversion="profile.calendar" />
              </div>
              <div v-else class="alert alert--warning">
                <TriangleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
                <div class="alert__body">历法预览暂不可用：{{ profile.calendarError || '未知原因' }}</div>
              </div>

              <dl class="birth-facts">
                <div><dt>原始历法</dt><dd>{{ current.payload.calendar.calendarType === 'lunar' ? '农历' : '公历' }} {{ current.payload.calendar.year }}-{{ current.payload.calendar.month }}-{{ current.payload.calendar.day }}<template v-if="current.payload.calendar.isLeapMonth">（闰月）</template></dd></div>
                <div><dt>原始时间记录</dt><dd>{{ ACCURACY_LABELS[current.payload.calendar.timeAccuracy] }} · {{ rawTimeLabel(current.payload.calendar) }}</dd></div>
                <div><dt>时区确认</dt><dd>{{ current.payload.timezoneConfirmed ? '用户已确认与出生地相符' : '尚未标记为已确认' }}</dd></div>
                <div><dt>出生地</dt><dd>{{ placeText(current) }}</dd></div>
                <div><dt>经纬度</dt><dd>{{ coordinatesText(current) }}</dd></div>
                <div><dt>当前版本</dt><dd>v{{ current.version }} · 保存于 {{ formatDate(current.createdAt) }} · {{ versionCreatedBy(current) }}</dd></div>
              </dl>
            </template>
          </section>

          <section class="detail-card history-card" aria-labelledby="history-title">
            <header class="detail-card__head">
              <div>
                <p class="eyebrow">不可变历史</p>
                <h2 id="history-title" class="section-title">出生信息版本 <small>共 {{ history.length }} 个</small></h2>
              </div>
              <button type="button" class="btn btn--ghost btn--sm" :disabled="historyLoading" @click="loadHistory">
                <RefreshCw :size="14" :stroke-width="1.9" :class="{ spin: historyLoading }" aria-hidden="true" />刷新
              </button>
            </header>
            <div v-if="historyError" class="alert alert--error" role="alert"><TriangleAlert :size="17" aria-hidden="true" /><div class="alert__body">{{ historyError }}</div></div>
            <div v-else-if="historyLoading && history.length === 0" class="history-empty"><LoaderCircle :size="16" class="spin" aria-hidden="true" />正在读取版本历史…</div>
            <ol v-else class="history-list">
              <li v-for="item in sortedHistory" :key="item.id" class="history-item" :class="{ 'is-current': item.version === profile.currentVersion }">
                <span class="history-item__node" aria-hidden="true"></span>
                <div class="history-item__body">
                  <div class="history-item__head">
                    <strong>v{{ item.version }}</strong>
                    <span v-if="item.version === profile.currentVersion" class="version-badge"><Check :size="11" :stroke-width="2" aria-hidden="true" />当前</span>
                    <span class="history-item__date">{{ formatDate(item.createdAt) }}</span>
                  </div>
                  <p class="history-item__summary">
                    {{ formatCalendarDate(item.payload.calendar, true) }} · {{ formatTimeSummary(item.payload.calendar) }} ·
                    {{ ACCURACY_LABELS[item.payload.calendar.timeAccuracy] }} · {{ item.payload.calendar.timezone }}
                  </p>
                  <details class="history-item__details">
                    <summary>查看该版本原始记录</summary>
                    <dl class="history-item__facts">
                      <div><dt>历法输入</dt><dd>{{ formatCalendarDate(item.payload.calendar) }}<template v-if="item.payload.calendar.isLeapMonth">（闰月）</template></dd></div>
                      <div><dt>时间准确度</dt><dd>{{ ACCURACY_LABELS[item.payload.calendar.timeAccuracy] }} · {{ rawTimeLabel(item.payload.calendar) }}</dd></div>
                      <div><dt>时区确认</dt><dd>{{ item.payload.timezoneConfirmed ? '已确认' : '未确认' }}</dd></div>
                      <div><dt>地点</dt><dd>{{ placeText(item) }}</dd></div>
                      <div><dt>经纬度</dt><dd>{{ coordinatesText(item) }}</dd></div>
                      <div><dt>记录者</dt><dd>{{ versionCreatedBy(item) }}</dd></div>
                      <div v-if="item.calendar"><dt>结果快照</dt><dd>{{ snapshotSummary(item) }}</dd></div>
                    </dl>
                  </details>
                </div>
              </li>
            </ol>
          </section>
        </div>

        <aside class="detail-side">
          <section class="detail-card side-card">
            <p class="eyebrow">档案识别</p>
            <dl class="side-facts">
              <div><dt>名称</dt><dd>{{ profile.displayName }}</dd></div>
              <div><dt>关系</dt><dd>{{ RELATIONSHIP_LABELS[profile.relationship] }}</dd></div>
              <div><dt>性别</dt><dd>{{ GENDER_LABELS[profile.gender] }}</dd></div>
              <div><dt>访问级别</dt><dd>{{ ACCESS_LABELS[profile.access] }}</dd></div>
              <div><dt>创建时间</dt><dd>{{ formatDate(profile.createdAt) }}</dd></div>
              <div><dt>最近更新</dt><dd>{{ formatDate(profile.updatedAt) }}</dd></div>
              <div><dt>所有者</dt><dd :title="profile.ownerUserId">{{ profile.access === 'owner' ? '当前账号' : profile.ownerUserId }}</dd></div>
              <div><dt>备注</dt><dd class="side-facts__notes">{{ profile.notes || '未填写' }}</dd></div>
            </dl>
            <p class="side-card__id">档案编号 <code>{{ profile.id }}</code></p>
          </section>

          <section v-if="isOwner" class="detail-card side-card share-card" aria-labelledby="share-title">
            <header class="section-head section-head--compact">
              <div>
                <p class="eyebrow">共享控制</p>
                <h2 id="share-title" class="section-title">邀请其他用户</h2>
              </div>
              <UsersRound :size="18" :stroke-width="1.8" aria-hidden="true" class="share-card__icon" />
            </header>
            <p class="detail-card__hint">被分享用户必须已注册且处于启用状态。仅查看不能修改；可编辑可修改识别信息和新增出生版本，但无法删除或重新分享。</p>

            <form class="share-form" novalidate @submit.prevent="handleShare">
              <div class="field">
                <label class="field__label" for="share-email">对方邮箱</label>
                <input id="share-email" v-model="shareEmail" class="input" type="email" autocomplete="off" placeholder="name@example.com" :aria-invalid="shareErrors.email !== ''" />
                <p v-if="shareErrors.email" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ shareErrors.email }}</p>
              </div>
              <div class="field">
                <label class="field__label" for="share-access">访问级别</label>
                <select id="share-access" v-model="shareAccess" class="input" :aria-invalid="shareErrors.access !== ''">
                  <option v-for="option in shareAccessOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
                </select>
                <p v-if="shareErrors.access" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ shareErrors.access }}</p>
              </div>
              <button type="submit" class="btn btn--primary btn--block" :disabled="shareBusy">
                <LoaderCircle v-if="shareBusy" :size="15" class="spin" aria-hidden="true" />
                <Share2 v-else :size="15" :stroke-width="1.8" aria-hidden="true" />
                {{ shareBusy ? '正在授权…' : '添加 / 更新分享' }}
              </button>
            </form>
            <div v-if="shareServerError" class="alert alert--error" role="alert">
              <TriangleAlert :size="16" :stroke-width="1.9" aria-hidden="true" />
              <div class="alert__body">{{ shareServerError }}<span v-if="shareRequestId" class="alert__meta">请求编号 <code>{{ shareRequestId }}</code></span></div>
            </div>

            <div class="share-list-head">
              <h3>已共享给</h3>
              <span>{{ shares.length }} 人</span>
            </div>
            <div v-if="sharesError" class="alert alert--error" role="alert">
              <TriangleAlert :size="16" aria-hidden="true" /><div class="alert__body">{{ sharesError }}</div>
            </div>
            <div v-else-if="sharesLoading && shares.length === 0" class="share-empty"><LoaderCircle :size="15" class="spin" aria-hidden="true" />读取中…</div>
            <p v-else-if="shares.length === 0" class="share-empty">尚未共享给其他用户。</p>
            <ul v-else class="share-list">
              <li v-for="share in shares" :key="share.granteeUserId" class="share-row">
                <div class="share-row__main">
                  <span class="avatar avatar--sm" aria-hidden="true">{{ share.displayName.slice(0, 1) || '用' }}</span>
                  <div class="share-row__identity">
                    <strong>{{ share.displayName || share.email }}</strong>
                    <span>{{ share.email }} · {{ SHARE_ACCESS_LABELS[share.access] }}</span>
                  </div>
                </div>
                <div v-if="revokeCandidate !== share.granteeUserId" class="share-row__actions">
                  <button type="button" class="btn btn--ghost btn--sm share-row__revoke" @click="revokeCandidate = share.granteeUserId; actionError = ''">撤销</button>
                </div>
                <div v-else class="share-row__confirm">
                  <span>确认撤销？</span>
                  <button type="button" class="btn btn--ghost btn--sm" :disabled="revokingId !== ''" @click="revokeCandidate = ''">取消</button>
                  <button type="button" class="btn btn--danger btn--sm" :disabled="revokingId !== ''" @click="confirmRevoke(share)">
                    <LoaderCircle v-if="revokingId === share.granteeUserId" :size="13" class="spin" aria-hidden="true" />
                    {{ revokingId === share.granteeUserId ? '撤销中…' : '确认' }}
                  </button>
                </div>
              </li>
            </ul>
            <div v-if="actionError" class="alert alert--error" role="alert">
              <TriangleAlert :size="16" aria-hidden="true" />
              <div class="alert__body">{{ actionError }}<span v-if="actionRequestId" class="alert__meta">请求编号 <code>{{ actionRequestId }}</code></span></div>
            </div>
          </section>

          <section v-else class="detail-card side-card side-card--privacy">
            <ShieldCheck :size="20" :stroke-width="1.8" aria-hidden="true" />
            <div>
              <h2>共享档案</h2>
              <p>这份档案由其他用户所有，你只能按被授予的权限访问。档案内容在服务端加密存储，每次读取都会校验归属与分享权限。</p>
            </div>
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>

<style scoped>
.profile-detail {
  max-width: 1180px;
  margin: 0 auto;
}

.detail-head {
  margin-bottom: 19px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 14px;
  padding: 2px 0;
  color: var(--text-muted);
  font-size: 12.5px;
  font-weight: 600;
}

.back-link:hover {
  color: var(--cinnabar-700);
}

.detail-head__row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
}

.detail-head__identity {
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 0;
}

.detail-head__title {
  margin-top: 3px;
  font-family: var(--font-serif);
  font-size: clamp(26px, 3vw, 36px);
  font-weight: 600;
  line-height: 1.35;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.detail-head__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.detail-head__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.detail-head__danger {
  color: var(--cinnabar-700);
}

.detail-chip {
  display: inline-flex;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.6;
}

.detail-loading {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 680px;
  padding: 32px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
}

.detail-loading__text {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-muted);
  font-size: 12px;
}

.detail-error {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  max-width: 680px;
  padding: 28px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
}

.detail-error__icon {
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  margin-bottom: 14px;
  border-radius: 50%;
  background: rgba(184, 69, 47, 0.09);
  color: var(--cinnabar-700);
}

.detail-error h2 {
  font-family: var(--font-serif);
  font-size: 23px;
  color: var(--ink-900);
}

.detail-error p {
  margin-top: 7px;
  font-size: 13px;
  line-height: 1.75;
  color: var(--text-muted);
}

.detail-error__meta {
  font-size: 11px !important;
}

.detail-error__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.detail-notice {
  position: relative;
  margin-bottom: 14px;
}

.detail-notice__close {
  display: grid;
  place-items: center;
  flex: none;
  margin-left: auto;
  width: 26px;
  height: 26px;
  border-radius: 6px;
  color: inherit;
}

.detail-notice__close:hover {
  background: rgba(21, 39, 58, 0.06);
}

.detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 330px;
  align-items: start;
  gap: 17px;
  margin-top: 15px;
}

.detail-main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.detail-side {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.detail-card {
  padding: 21px;
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--surface);
  box-shadow: var(--shadow-sm);
}

.detail-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.detail-card__hint {
  margin-bottom: 13px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-muted);
}

.section-title small {
  margin-left: 5px;
  font-family: var(--font-ui, inherit);
  font-size: 11.5px;
  font-weight: 400;
  color: var(--text-muted);
}

.edit-card,
.version-form-card {
  border-color: rgba(184, 69, 47, 0.26);
}

.icon-button {
  display: grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  color: var(--text-muted);
}

.icon-button:hover {
  background: var(--surface-sunken);
  color: var(--ink-900);
}

.meta-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.meta-form__full {
  grid-column: 1 / -1;
}

.meta-form__actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  grid-column: 1 / -1;
}

.version-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(47, 110, 98, 0.1);
  color: #2b6258;
  font-size: 10.5px;
  font-weight: 700;
  line-height: 1.6;
}

.birth-meta-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 17px;
  margin-bottom: 13px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--line-soft);
  color: var(--text-muted);
  font-size: 11.5px;
}

.birth-meta-strip span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.birth-calendar {
  margin-bottom: 14px;
}

.birth-facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 11px 20px;
  margin: 0;
}

.birth-facts dt,
.side-facts dt,
.history-item__facts dt {
  font-size: 10.5px;
  letter-spacing: 0.06em;
  color: var(--text-soft);
}

.birth-facts dd,
.side-facts dd,
.history-item__facts dd {
  margin-top: 2px;
  font-size: 12.5px;
  line-height: 1.65;
  color: var(--ink-800);
  overflow-wrap: anywhere;
}

.history-empty {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 14px 0 4px;
  color: var(--text-muted);
  font-size: 12.5px;
}

.history-list {
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: 0;
  list-style: none;
}

.history-item {
  position: relative;
  display: flex;
  gap: 12px;
  padding: 0 0 17px;
}

.history-item:not(:last-child)::before {
  content: "";
  position: absolute;
  top: 11px;
  bottom: -1px;
  left: 4px;
  width: 1px;
  background: var(--line);
}

.history-item:last-child {
  padding-bottom: 0;
}

.history-item__node {
  position: relative;
  z-index: 1;
  flex: none;
  width: 9px;
  height: 9px;
  margin-top: 5px;
  border: 2px solid var(--line-strong);
  border-radius: 50%;
  background: var(--surface);
}

.history-item.is-current .history-item__node {
  border-color: var(--cinnabar-600);
  background: var(--cinnabar-600);
}

.history-item__body {
  flex: 1;
  min-width: 0;
}

.history-item__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
}

.history-item__head strong {
  font-family: var(--font-serif);
  font-size: 16px;
  color: var(--ink-900);
}

.history-item__date {
  margin-left: auto;
  color: var(--text-soft);
  font-size: 11px;
}

.history-item__summary {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.7;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.history-item__details {
  margin-top: 6px;
  font-size: 11.5px;
}

.history-item__details summary {
  width: fit-content;
  color: var(--cinnabar-700);
  cursor: pointer;
}

.history-item__facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px 16px;
  margin: 10px 0 0;
  padding: 11px 12px;
  border-radius: 9px;
  background: var(--surface-sunken);
}

.side-card__id {
  margin-top: 13px;
  padding-top: 11px;
  border-top: 1px dashed var(--line);
  color: var(--text-soft);
  font-size: 10.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.side-card__id code {
  font-family: var(--font-mono);
  color: var(--text-muted);
}

.side-facts {
  display: flex;
  flex-direction: column;
  gap: 11px;
  margin: 11px 0 0;
}

.side-facts > div {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr);
  gap: 10px;
  align-items: baseline;
}

.side-facts dd {
  margin-top: 0;
}

.side-facts__notes {
  white-space: pre-wrap;
}

.share-card__icon {
  color: var(--cinnabar-700);
}

.share-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 15px;
}

.share-list-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin: 16px 0 8px;
  padding-top: 13px;
  border-top: 1px solid var(--line-soft);
}

.share-list-head h3 {
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 600;
  color: var(--ink-900);
}

.share-list-head span {
  font-size: 11px;
  color: var(--text-muted);
}

.share-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.share-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 0;
  border-bottom: 1px solid var(--line-soft);
}

.share-row:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.share-row__main {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.share-row__identity {
  min-width: 0;
}

.share-row__identity strong {
  display: block;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--ink-900);
  overflow-wrap: anywhere;
}

.share-row__identity span {
  display: block;
  margin-top: 1px;
  font-size: 11px;
  line-height: 1.5;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.share-row__actions {
  display: flex;
  justify-content: flex-end;
}

.share-row__revoke {
  color: var(--cinnabar-700);
}

.share-row__confirm {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 5px;
  font-size: 11px;
  color: var(--text-muted);
}

.share-empty {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 0;
  color: var(--text-muted);
  font-size: 12px;
}

.side-card--privacy {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  color: #2f675c;
  background: rgba(47, 110, 98, 0.05);
  border-color: rgba(47, 110, 98, 0.18);
  box-shadow: none;
}

.side-card--privacy > svg {
  flex: none;
  margin-top: 2px;
}

.side-card--privacy h2 {
  font-family: var(--font-serif);
  font-size: 16px;
  color: var(--ink-900);
}

.side-card--privacy p {
  margin-top: 5px;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 1.7;
}

.delete-panel {
  padding: 17px 19px;
  margin-bottom: 15px;
  border: 1px solid rgba(184, 69, 47, 0.28);
  border-radius: var(--radius-lg);
  background: linear-gradient(180deg, rgba(255, 247, 242, 0.98), rgba(250, 243, 234, 0.95));
}

.delete-panel__head {
  display: flex;
  align-items: flex-start;
  gap: 11px;
}

.delete-panel__icon {
  display: grid;
  place-items: center;
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: rgba(184, 69, 47, 0.1);
  color: var(--cinnabar-700);
}

.delete-panel h2 {
  font-family: var(--font-serif);
  font-size: 18px;
  color: var(--ink-900);
}

.delete-panel p {
  margin-top: 4px;
  color: var(--text-muted);
  font-size: 12.5px;
  line-height: 1.7;
}

.delete-panel__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 13px;
}

@media (max-width: 980px) {
  .detail-grid {
    grid-template-columns: 1fr;
  }
  .detail-side {
    order: 2;
  }
}

@media (max-width: 680px) {
  .detail-head__identity {
    align-items: flex-start;
  }
  .detail-head__actions {
    width: 100%;
  }
  .detail-head__actions .btn {
    flex: 1 1 auto;
  }
  .detail-card {
    padding: 16px 14px;
  }
  .meta-form,
  .birth-facts,
  .history-item__facts {
    grid-template-columns: 1fr;
  }
  .meta-form__full {
    grid-column: auto;
  }
  .birth-meta-strip {
    flex-direction: column;
    gap: 5px;
  }
  .side-facts > div {
    grid-template-columns: 65px minmax(0, 1fr);
  }
}
</style>
