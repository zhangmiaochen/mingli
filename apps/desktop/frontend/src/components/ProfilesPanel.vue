<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import {
  CalendarDays,
  CheckCircle2,
  CircleAlert,
  Clock3,
  LockKeyhole,
  MapPin,
  Plus,
  Save,
  Trash2,
  UserPlus,
  UsersRound,
  X,
} from "lucide-vue-next";
import BirthForm from "./BirthForm.vue";
import {
  addBirthVersion,
  countRunes,
  createProfile,
  deleteProfile,
  errorMessage,
  getProfile,
  listProfiles,
  MAX_PROFILE_NAME_RUNES,
  MAX_PROFILE_NOTES_RUNES,
  type BirthInput,
  type ProfileDetail,
  type ProfileInput,
  type ProfileSummary,
} from "../lib/platform";
import {
  GENDER_OPTIONS,
  RELATIONSHIP_OPTIONS,
  accuracyLabel,
  cloneBirthInput,
  describeCalendarInput,
  describePlace,
  emptyBirthInput,
  emptyProfileInput,
  genderLabel,
  relationshipLabel,
} from "../lib/domain";
import { formatDateTime } from "../lib/format";

const emit = defineEmits<{
  changed: [];
  notify: [message: string];
}>();

type PanelMode = "empty" | "create" | "detail";

const profiles = ref<ProfileSummary[]>([]);
const selectedId = ref<string | null>(null);
const detail = ref<ProfileDetail | null>(null);
const mode = ref<PanelMode>("empty");
const previousId = ref<string | null>(null);

const loadingList = ref(true);
const loadingDetail = ref(false);
const listError = ref("");
const detailError = ref("");

const creating = ref(false);
const actionError = ref("");
const newProfile = ref<ProfileInput>(emptyProfileInput());
const newBirth = ref<BirthInput>(emptyBirthInput());

const addingVersion = ref(false);
const versionError = ref("");
const versionSuccess = ref("");
const newVersionBirth = ref<BirthInput>(emptyBirthInput());

const deleting = ref(false);
const confirmDelete = ref(false);

const nameCount = computed(() => countRunes(newProfile.value.displayName.trim()));
const notesCount = computed(() => countRunes(newProfile.value.notes.trim()));
const canCreate = computed(
  () =>
    !creating.value &&
    newProfile.value.displayName.trim().length > 0 &&
    nameCount.value <= MAX_PROFILE_NAME_RUNES &&
    notesCount.value <= MAX_PROFILE_NOTES_RUNES,
);

function resetNewProfile(): void {
  newProfile.value = emptyProfileInput();
  newBirth.value = emptyBirthInput();
  actionError.value = "";
}

function resetVersionForm(): void {
  const latest = detail.value?.birthVersions?.[0];
  newVersionBirth.value = latest ? cloneBirthInput(latest.payload) : emptyBirthInput();
  versionError.value = "";
}

async function loadDetail(id: string): Promise<void> {
  loadingDetail.value = true;
  detailError.value = "";
  try {
    detail.value = await getProfile(id);
    resetVersionForm();
  } catch (error) {
    detail.value = null;
    detailError.value = errorMessage(error);
  } finally {
    loadingDetail.value = false;
  }
}

async function selectProfile(id: string): Promise<void> {
  selectedId.value = id;
  mode.value = "detail";
  confirmDelete.value = false;
  versionSuccess.value = "";
  versionError.value = "";
  await loadDetail(id);
}

async function refreshList(autoSelect: boolean): Promise<void> {
  loadingList.value = true;
  try {
    const next = await listProfiles();
    profiles.value = next;
    listError.value = "";
    if (selectedId.value && !next.some((item) => item.id === selectedId.value)) {
      selectedId.value = null;
      detail.value = null;
    }
    if (!selectedId.value && autoSelect && next.length > 0 && mode.value !== "create") {
      await selectProfile(next[0].id);
    } else if (next.length === 0 && mode.value !== "create") {
      // No local profiles yet: open the create form directly so the page is
      // immediately usable (the list still shows its empty state).
      mode.value = "create";
      detail.value = null;
      selectedId.value = null;
      resetNewProfile();
    }
  } catch (error) {
    listError.value = errorMessage(error);
  } finally {
    loadingList.value = false;
  }
}

function startCreate(): void {
  previousId.value = selectedId.value;
  selectedId.value = null;
  mode.value = "create";
  detail.value = null;
  confirmDelete.value = false;
  versionSuccess.value = "";
  resetNewProfile();
}

function cancelCreate(): void {
  resetNewProfile();
  const target = previousId.value ?? profiles.value[0]?.id ?? null;
  if (target && profiles.value.some((item) => item.id === target)) {
    void selectProfile(target);
    return;
  }
  mode.value = profiles.value.length > 0 ? "detail" : "empty";
  const first = profiles.value[0];
  if (first) void selectProfile(first.id);
}

async function submitCreate(): Promise<void> {
  if (!canCreate.value) {
    actionError.value = "请先填写档案名称，并确认长度未超限。";
    return;
  }
  creating.value = true;
  actionError.value = "";
  try {
    const created = await createProfile(newProfile.value, newBirth.value);
    selectedId.value = created.id;
    mode.value = "detail";
    detail.value = created;
    resetVersionForm();
    resetNewProfile();
    await refreshList(false);
    emit("changed");
    emit("notify", "本地档案已创建，识别信息与出生信息已加密保存");
  } catch (error) {
    actionError.value = errorMessage(error);
  } finally {
    creating.value = false;
  }
}

async function addVersion(): Promise<void> {
  if (!detail.value || addingVersion.value) return;
  addingVersion.value = true;
  versionError.value = "";
  versionSuccess.value = "";
  try {
    const profileId = detail.value.id;
    const version = await addBirthVersion(profileId, newVersionBirth.value);
    await loadDetail(profileId);
    await refreshList(false);
    emit("changed");
    versionSuccess.value = `已追加出生信息 v${version.version}；历史版本保持不变。`;
    emit("notify", `已追加出生信息 v${version.version}，历史版本未被修改`);
  } catch (error) {
    versionError.value = errorMessage(error);
  } finally {
    addingVersion.value = false;
  }
}

function restoreLatestVersion(): void {
  resetVersionForm();
  versionSuccess.value = "";
}

async function removeProfile(): Promise<void> {
  if (!detail.value || deleting.value) return;
  deleting.value = true;
  actionError.value = "";
  try {
    const removed = detail.value.id;
    await deleteProfile(removed);
    detail.value = null;
    selectedId.value = null;
    confirmDelete.value = false;
    mode.value = "detail";
    await refreshList(true);
    emit("changed");
    emit("notify", "本地档案已删除，出生版本与关联历法记录已级联删除");
  } catch (error) {
    actionError.value = errorMessage(error);
    confirmDelete.value = false;
  } finally {
    deleting.value = false;
  }
}

onMounted(() => {
  void refreshList(true);
});
</script>

<template>
  <section class="profiles-grid" aria-label="本地档案">
    <aside class="card list-card">
      <header class="list-head">
        <div class="card-head">
          <span class="icon-tile cinnabar" aria-hidden="true"><UsersRound :size="16" /></span>
          <div>
            <h2>本地档案</h2>
            <p>本机 SQLite · AES-256-GCM 加密 · 仅本机</p>
          </div>
        </div>
        <button type="button" class="btn btn-primary new-btn" @click="startCreate">
          <Plus :size="15" aria-hidden="true" />新建档案
        </button>
      </header>

      <div class="list-body">
        <div v-if="listError" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ listError }}</span>
          <button type="button" class="text-btn" @click="refreshList(true)">重试</button>
        </div>

        <div v-else-if="loadingList && profiles.length === 0" class="r1-empty">
          <strong>正在解密本地档案…</strong>
          <span>读取与解密均在本机完成。</span>
        </div>

        <div v-else-if="profiles.length === 0" class="r1-empty">
          <strong>还没有本地档案</strong>
          <span>点击“新建档案”，填写合成或真实资料。识别信息与出生信息会在 Go 端加密后写入本机 SQLite。</span>
        </div>

        <ul v-else class="profile-list">
          <li v-for="item in profiles" :key="item.id">
            <button
              type="button"
              class="profile-row"
              :class="{ active: selectedId === item.id && mode === 'detail' }"
              @click="selectProfile(item.id)"
            >
              <span class="profile-avatar" aria-hidden="true">{{ item.displayName.slice(0, 1) || "档" }}</span>
              <span class="profile-main">
                <span class="profile-name">{{ item.displayName }}</span>
                <span class="profile-meta">
                  {{ relationshipLabel(item.relationship) }} · {{ genderLabel(item.gender) }} · v{{ item.currentVersion }} · {{ item.birthVersionCount }} 个出生版本
                </span>
                <span class="profile-time">更新于 {{ formatDateTime(item.updatedAt) }}</span>
              </span>
              <LockKeyhole :size="13" class="profile-lock" aria-hidden="true" />
            </button>
          </li>
        </ul>
      </div>

      <footer class="list-foot">
        档案名称、关系、备注、出生时间与地点均以密文入库；本页只通过 Go 绑定读取解密后的内容。
      </footer>
    </aside>

    <div class="detail-column">
      <section v-if="mode === 'create'" class="card r1-form-card">
        <header class="card-head">
          <span class="icon-tile cinnabar" aria-hidden="true"><UserPlus :size="17" /></span>
          <div>
            <h2>新建本地档案</h2>
            <p>出生信息保存为 v1；之后的修改只能追加新版本，不能覆盖历史。</p>
          </div>
        </header>

        <div class="identity-grid">
          <div class="r1-field span-2">
            <label for="profile-name">
              档案名称
              <small>{{ nameCount }} / {{ MAX_PROFILE_NAME_RUNES }} 个字符 · 必填</small>
            </label>
            <input
              id="profile-name"
              v-model="newProfile.displayName"
              class="control"
              type="text"
              maxlength="160"
              placeholder="例如：合成档案甲（请勿使用真实敏感资料做测试）"
              autocomplete="off"
            />
          </div>
          <div class="r1-field">
            <label for="profile-relationship">关系类型</label>
            <select id="profile-relationship" v-model="newProfile.relationship" class="control">
              <option v-for="option in RELATIONSHIP_OPTIONS" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>
          <div class="r1-field">
            <label for="profile-gender">性别</label>
            <select id="profile-gender" v-model="newProfile.gender" class="control">
              <option v-for="option in GENDER_OPTIONS" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>
          <div class="r1-field span-2">
            <label for="profile-notes">
              备注
              <small>{{ notesCount }} / {{ MAX_PROFILE_NOTES_RUNES }} 个字符 · 可选</small>
            </label>
            <textarea
              id="profile-notes"
              v-model="newProfile.notes"
              class="control"
              rows="2"
              placeholder="可选。备注与档案信息一样会加密保存。"
            ></textarea>
          </div>
        </div>

        <hr class="r1-divider" />
        <div class="form-subtitle">出生信息（v1）</div>
        <BirthForm v-model="newBirth" id-prefix="profile-birth" :disabled="creating" />

        <div v-if="actionError" class="r1-error action-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ actionError }}</span>
        </div>

        <div class="r1-actions">
          <button type="button" class="btn btn-primary" :disabled="!canCreate" @click="submitCreate">
            <Save :size="15" aria-hidden="true" />{{ creating ? "加密保存中…" : "保存并加密" }}
          </button>
          <button
            v-if="profiles.length > 0"
            type="button"
            class="btn btn-ghost"
            :disabled="creating"
            @click="cancelCreate"
          >
            <X :size="15" aria-hidden="true" />取消
          </button>
        </div>
      </section>

      <template v-else>
        <section v-if="detailError" class="card error-card" role="alert">
          <div class="r1-error">
            <CircleAlert :size="15" aria-hidden="true" />
            <span>读取本地档案失败（已失败关闭，不显示部分数据）：{{ detailError }}</span>
            <button v-if="selectedId" type="button" class="text-btn" @click="loadDetail(selectedId)">重试</button>
          </div>
        </section>

        <section v-else-if="loadingDetail && !detail" class="card r1-empty detail-loading">
          <strong>正在解密档案与出生版本…</strong>
          <span>设备密钥不匹配或数据被篡改时会直接报错，不返回部分内容。</span>
        </section>

        <template v-else-if="detail">
          <section class="card detail-card">
            <header class="detail-head">
              <div class="detail-title">
                <span class="detail-avatar" aria-hidden="true">{{ detail.displayName.slice(0, 1) || "档" }}</span>
                <div class="detail-title-text">
                  <h2>{{ detail.displayName }}</h2>
                  <p>
                    {{ relationshipLabel(detail.relationship) }} · {{ genderLabel(detail.gender) }} · 档案 ID
                    <code>{{ detail.id }}</code>
                  </p>
                </div>
              </div>
              <div class="detail-actions">
                <span class="r1-badge">当前 v{{ detail.currentVersion }} · 共 {{ detail.birthVersionCount }} 个版本</span>
                <button
                  v-if="!confirmDelete"
                  type="button"
                  class="btn btn-ghost danger-btn"
                  :disabled="deleting"
                  @click="confirmDelete = true"
                >
                  <Trash2 :size="14" aria-hidden="true" />删除档案
                </button>
              </div>
            </header>

            <div class="r1-section-body">
              <div v-if="actionError" class="r1-error" role="alert">
                <CircleAlert :size="15" aria-hidden="true" />
                <span>{{ actionError }}</span>
              </div>

              <div v-if="confirmDelete" class="confirm-box" role="alertdialog" aria-label="确认删除档案">
                <div class="confirm-text">
                  <strong>确认删除“{{ detail.displayName }}”？</strong>
                  <span>将同时删除 {{ detail.birthVersionCount }} 个出生信息版本与所有关联的本地历法记录；此操作不可恢复，不会影响 R0 诊断、离线验证或数据包。</span>
                </div>
                <div class="confirm-actions">
                  <button type="button" class="btn btn-primary danger-solid" :disabled="deleting" @click="removeProfile">
                    <Trash2 :size="14" aria-hidden="true" />{{ deleting ? "删除中…" : "确认删除" }}
                  </button>
                  <button type="button" class="btn btn-ghost" :disabled="deleting" @click="confirmDelete = false">
                    取消
                  </button>
                </div>
              </div>

              <div class="detail-meta">
                <span><Clock3 :size="12" aria-hidden="true" />创建于 {{ formatDateTime(detail.createdAt) }}</span>
                <span>最近更新 {{ formatDateTime(detail.updatedAt) }}</span>
                <span class="r1-tag ok"><LockKeyhole :size="10" aria-hidden="true" />已加密存储</span>
              </div>

              <div v-if="detail.notes" class="notes-box">
                <span class="notes-label">备注</span>
                <p>{{ detail.notes }}</p>
              </div>

              <hr class="r1-divider" />

              <div class="version-head-row">
                <div class="form-subtitle">
                  <CalendarDays :size="14" aria-hidden="true" />出生信息版本历史
                </div>
                <span class="r1-tag muted">只读 · 只增不改 · 新版本在前</span>
              </div>

              <div v-if="(detail.birthVersions ?? []).length === 0" class="r1-empty">
                <span>该档案没有可读取的出生信息版本。</span>
              </div>

              <div v-else class="version-list">
                <article v-for="version in detail.birthVersions ?? []" :key="version.id" class="version-card">
                  <div class="version-head">
                    <span class="version-badge">v{{ version.version }}</span>
                    <span class="version-time">{{ formatDateTime(version.createdAt) }}</span>
                    <span v-if="version.version === detail.currentVersion" class="r1-tag ok">当前版本</span>
                    <span class="r1-tag muted"><LockKeyhole :size="10" aria-hidden="true" />只读历史</span>
                  </div>
                  <div class="version-line">
                    <CalendarDays :size="13" aria-hidden="true" />
                    <span>{{ describeCalendarInput(version.payload.calendar) }}</span>
                  </div>
                  <div class="version-line">
                    <MapPin :size="13" aria-hidden="true" />
                    <span>{{ describePlace(version.payload) }}</span>
                  </div>
                  <div class="version-foot">
                    <span>时间准确度：{{ accuracyLabel(version.payload.calendar.timeAccuracy) }}</span>
                    <span aria-hidden="true">·</span>
                    <span>时区确认：{{ version.payload.timezoneConfirmed ? "已确认" : "未确认（待核对）" }}</span>
                    <span aria-hidden="true">·</span>
                    <span>版本 {{ version.version }} · {{ version.id.slice(0, 8) }}</span>
                  </div>
                </article>
              </div>
            </div>
          </section>

          <section class="card r1-form-card add-version-card">
            <header class="card-head">
              <span class="icon-tile celadon" aria-hidden="true"><Plus :size="17" /></span>
              <div>
                <h2>新增出生信息版本</h2>
                <p>表单已载入最新版本内容；修改后追加为 v{{ detail.currentVersion + 1 }}，旧版本不会被覆盖或删除。</p>
              </div>
            </header>

            <BirthForm v-model="newVersionBirth" id-prefix="new-version" :disabled="addingVersion" />

            <div v-if="versionError" class="r1-error action-error" role="alert">
              <CircleAlert :size="15" aria-hidden="true" />
              <span>{{ versionError }}</span>
            </div>
            <div v-if="versionSuccess" class="r1-success action-error" role="status">
              <CheckCircle2 :size="15" aria-hidden="true" />
              <span>{{ versionSuccess }}</span>
            </div>

            <div class="r1-actions">
              <button type="button" class="btn btn-primary" :disabled="addingVersion" @click="addVersion">
                <Save :size="15" aria-hidden="true" />
                {{ addingVersion ? "保存新版本中…" : `追加为 v${detail.currentVersion + 1}` }}
              </button>
              <button type="button" class="btn btn-ghost" :disabled="addingVersion" @click="restoreLatestVersion">
                恢复为最新版本内容
              </button>
              <span class="r1-hint">未知时间保持为空；DST 缺口/重叠会被 Go 核心拒绝。</span>
            </div>
          </section>
        </template>

        <section v-else class="card r1-empty detail-empty">
          <strong>选择左侧档案查看详情</strong>
          <span>或点击“新建档案”创建一份仅保存在本机的加密档案。</span>
        </section>
      </template>
    </div>
  </section>
</template>

<style scoped>
.profiles-grid {
  display: grid;
  grid-template-columns: minmax(260px, 316px) minmax(0, 1fr);
  gap: 16px;
  align-items: start;
  margin-top: 12px;
}

.list-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.list-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 9px;
  padding: 14px 14px 11px;
  border-bottom: 1px solid var(--line);
}

.list-head .card-head {
  gap: 9px;
}

.list-head h2 {
  font-size: 15px;
}

.new-btn {
  flex: none;
  height: 32px;
  padding: 0 10px;
  font-size: 11.5px;
}

.list-body {
  min-height: 100px;
  max-height: 470px;
  padding: 9px 10px;
  overflow-y: auto;
}

.profile-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.profile-row {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 8px 9px;
  border: 1px solid transparent;
  border-radius: 10px;
  background: transparent;
  text-align: left;
  transition: background 0.15s ease, border-color 0.15s ease;
}

.profile-row:hover {
  background: rgba(76, 127, 113, 0.06);
}

.profile-row.active {
  border-color: rgba(176, 62, 42, 0.24);
  background: linear-gradient(90deg, rgba(246, 231, 224, 0.8), rgba(255, 253, 248, 0.6));
}

.profile-avatar {
  display: grid;
  flex: none;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 10px;
  background: linear-gradient(145deg, #f3e3d2, #e9d3bd);
  color: #7c4b2c;
  font-family: var(--font-serif);
  font-size: 15px;
  font-weight: 700;
}

.profile-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.profile-name {
  overflow: hidden;
  color: var(--ink);
  font-size: 12.5px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.profile-meta,
.profile-time {
  overflow: hidden;
  color: var(--ink-mute);
  font-size: 9.5px;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.profile-lock {
  flex: none;
  color: rgba(76, 127, 113, 0.55);
}

.list-foot {
  padding: 9px 14px 11px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10px;
  line-height: 1.6;
}

.detail-column {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

.identity-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px;
}

.span-2 {
  grid-column: span 2;
}

.form-subtitle {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--ink-2);
  font-family: var(--font-serif);
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.action-error {
  margin-top: 11px;
}

.detail-card {
  min-width: 0;
}

.detail-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 11px;
  padding: 15px 18px 12px;
  border-bottom: 1px solid var(--line);
}

.detail-title {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.detail-avatar {
  display: grid;
  flex: none;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: linear-gradient(145deg, #c24a33 0%, #a43624 60%, #8e2c1c 100%);
  box-shadow: inset 0 0 0 1px rgba(255, 240, 220, 0.28);
  color: #fdf5e8;
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 700;
}

.detail-title-text {
  min-width: 0;
}

.detail-title h2 {
  margin: 0;
  overflow-wrap: anywhere;
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 19px;
  font-weight: 700;
  letter-spacing: 0.02em;
  line-height: 1.3;
}

.detail-title p {
  margin: 3px 0 0;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.detail-title code {
  font-family: var(--font-mono);
  font-size: 9.5px;
  color: var(--ink-soft);
}

.detail-actions {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
}

.danger-btn {
  height: 32px;
  padding: 0 10px;
  border-color: rgba(176, 62, 42, 0.28);
  color: var(--cinnabar-dark);
  font-size: 11.5px;
}

.danger-btn:hover:not(:disabled) {
  border-color: rgba(176, 62, 42, 0.5);
  background: var(--cinnabar-soft);
  color: var(--cinnabar-dark);
}

.danger-solid {
  background: linear-gradient(180deg, #bb4631 0%, #a83724 100%);
}

.confirm-box {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 11px;
  padding: 10px 12px;
  border: 1px solid rgba(176, 62, 42, 0.3);
  border-radius: 11px;
  background: rgba(246, 231, 224, 0.6);
}

.confirm-text {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 200px;
}

.confirm-text strong {
  color: #7c2f20;
  font-size: 12px;
}

.confirm-text span {
  color: #7c4b3e;
  font-size: 10.5px;
  line-height: 1.6;
}

.confirm-actions {
  display: flex;
  flex: none;
  gap: 7px;
}

.confirm-actions .btn {
  height: 32px;
  padding: 0 11px;
  font-size: 11.5px;
}

.detail-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 9px;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.6;
}

.detail-meta > span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.notes-box {
  margin-top: 10px;
  padding: 8px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.42);
}

.notes-label {
  display: block;
  margin-bottom: 2px;
  color: var(--ink-mute);
  font-size: 9.5px;
  letter-spacing: 0.08em;
}

.notes-box p {
  margin: 0;
  color: var(--ink-2);
  font-size: 11.5px;
  line-height: 1.65;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.version-head-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 9px;
}

.version-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.version-card {
  padding: 9px 11px 8px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.62), rgba(249, 245, 237, 0.5));
}

.version-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 5px;
}

.version-badge {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 8px;
  border-radius: 7px;
  background: #1d2b3a;
  color: #f6f0e5;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 700;
}

.version-time {
  margin-right: auto;
  color: var(--ink-mute);
  font-family: var(--font-mono);
  font-size: 9.5px;
}

.version-line {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  color: var(--ink-2);
  font-size: 11.5px;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.version-line svg {
  flex: none;
  margin-top: 2px;
  color: var(--celadon-dark);
}

.version-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 5px;
  padding-top: 5px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 9.5px;
  line-height: 1.5;
}

.detail-loading,
.detail-empty,
.error-card {
  padding: 26px 18px;
}

.error-card .r1-error {
  margin: 0;
}

.text-btn {
  flex: none;
  margin-left: auto;
  padding: 0 2px;
  border: 0;
  background: transparent;
  color: var(--cinnabar-dark);
  font-size: 11.5px;
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 2px;
}

@media (max-width: 1080px) {
  .profiles-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .list-body {
    max-height: 260px;
  }
}

@media (max-width: 620px) {
  .identity-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .span-2 {
    grid-column: span 1;
  }

  .detail-head {
    padding-right: 13px;
    padding-left: 13px;
  }
}
</style>
