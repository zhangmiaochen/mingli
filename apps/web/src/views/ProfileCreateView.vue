<script setup lang="ts">
import { reactive, ref } from 'vue'
import type { BirthInfoPayload } from '@mingli/contracts'
import { ArrowLeft, ShieldCheck, TriangleAlert, UserRoundPlus } from 'lucide-vue-next'

import { createProfile } from '@/api/profiles'
import BirthForm from '@/components/BirthForm.vue'
import { getErrorMessage, getRequestId } from '@/lib/errors'
import {
  createProfileMetaDraft,
  emptyProfileMetaErrors,
  genderOptions,
  profileFieldForServerMessage,
  relationshipOptions,
  toCreateProfileInput,
  validateProfileMeta,
} from '@/lib/profileValidation'
import { navigate } from '@/router'
import { authState } from '@/stores/auth'

const meta = reactive(createProfileMetaDraft())
const metaErrors = ref(emptyProfileMetaErrors())
const busy = ref(false)
const serverError = ref('')
const serverRequestId = ref('')

function validateMetaLocally(): boolean {
  metaErrors.value = validateProfileMeta(meta).errors
  return validateProfileMeta(meta).ok
}

async function handleSubmit(birth: BirthInfoPayload): Promise<void> {
  const validation = validateProfileMeta(meta)
  metaErrors.value = validation.errors
  if (!validation.ok || validation.values === null) {
    serverError.value = '档案识别信息尚未填写完整，请检查标出的字段。'
    serverRequestId.value = ''
    return
  }
  busy.value = true
  serverError.value = ''
  serverRequestId.value = ''
  try {
    const created = await createProfile(toCreateProfileInput(validation.values, birth), authState.csrfToken)
    navigate('profile-detail', { id: created.id })
  } catch (error) {
    const message = getErrorMessage(error, '档案创建失败，请稍后重试。')
    serverError.value = message
    serverRequestId.value = getRequestId(error)
    const field = profileFieldForServerMessage(message)
    if (field !== null) {
      metaErrors.value = { ...metaErrors.value, [field]: message }
    }
  } finally {
    busy.value = false
  }
}

function goBack(): void {
  navigate('profiles')
}
</script>

<template>
  <div class="view profile-create">
    <header class="profile-create__head">
      <button type="button" class="back-link" @click="goBack">
        <ArrowLeft :size="15" :stroke-width="1.9" aria-hidden="true" />返回档案列表
      </button>
      <div class="profile-create__title-row">
        <div>
          <p class="eyebrow">人物档案 · 新建</p>
          <h1 class="profile-create__title">记录一位人物的出生资料</h1>
          <p class="profile-create__lede">
            先填写识别信息与出生信息；保存后可继续补充版本、管理分享或删除档案。出生时间不确定时请如实选择准确度。
          </p>
        </div>
        <div class="profile-create__privacy">
          <ShieldCheck :size="17" :stroke-width="1.8" aria-hidden="true" />
          <div>
            <strong>加密保存在服务端</strong>
            <span>姓名、备注、出生日期时间、地点和坐标不以明文入库。</span>
          </div>
        </div>
      </div>
    </header>

    <div v-if="Object.values(metaErrors).some((message) => message !== '')" class="alert alert--error" role="alert">
      <TriangleAlert :size="18" :stroke-width="1.9" aria-hidden="true" />
      <div class="alert__body">请修正档案识别信息中标出的问题后再保存。</div>
    </div>

    <BirthForm
      show-profile-meta
      submit-label="保存档案"
      :busy="busy"
      :server-error="serverError"
      :server-request-id="serverRequestId"
      @submit="handleSubmit"
    >
      <template #meta>
        <div class="form-grid">
          <div class="field form-grid__full">
            <label class="field__label" for="profile-display-name">
              名称或昵称 <span class="field__required" aria-hidden="true">*</span>
            </label>
            <input
              id="profile-display-name"
              v-model="meta.displayName"
              class="input"
              type="text"
              maxlength="80"
              placeholder="例如：林知远 / 宝宝"
              autocomplete="off"
              :aria-invalid="metaErrors.displayName !== ''"
              @blur="validateMetaLocally"
            />
            <p v-if="metaErrors.displayName" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.displayName }}</p>
          </div>
          <div class="field">
            <label class="field__label" for="profile-relationship">
              与本人的关系 <span class="field__required" aria-hidden="true">*</span>
            </label>
            <select id="profile-relationship" v-model="meta.relationship" class="input" :aria-invalid="metaErrors.relationship !== ''">
              <option v-for="option in relationshipOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <p v-if="metaErrors.relationship" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.relationship }}</p>
          </div>
          <div class="field">
            <label class="field__label" for="profile-gender">性别 <span class="field__optional">可选</span></label>
            <select id="profile-gender" v-model="meta.gender" class="input" :aria-invalid="metaErrors.gender !== ''">
              <option v-for="option in genderOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <p v-if="metaErrors.gender" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.gender }}</p>
          </div>
          <div class="field form-grid__full">
            <label class="field__label" for="profile-notes">备注 <span class="field__optional">可选</span></label>
            <textarea
              id="profile-notes"
              v-model="meta.notes"
              class="textarea"
              maxlength="1000"
              rows="3"
              placeholder="例如：称呼、资料确认情况或需要特别留意的说明"
              :aria-invalid="metaErrors.notes !== ''"
            />
            <p v-if="metaErrors.notes" class="field__error"><TriangleAlert :size="13" aria-hidden="true" />{{ metaErrors.notes }}</p>
          </div>
        </div>
      </template>
      <template #actions-prefix>
        <button type="button" class="btn btn--ghost" :disabled="busy" @click="goBack">
          <UserRoundPlus :size="15" :stroke-width="1.8" aria-hidden="true" />取消
        </button>
      </template>
    </BirthForm>
  </div>
</template>

<style scoped>
.profile-create {
  max-width: 1040px;
  margin: 0 auto;
}

.profile-create__head {
  margin-bottom: 18px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 15px;
  padding: 2px 0;
  color: var(--text-muted);
  font-size: 12.5px;
  font-weight: 600;
}

.back-link:hover {
  color: var(--cinnabar-700);
}

.profile-create__title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
}

.profile-create__title {
  margin-top: 5px;
  font-family: var(--font-serif);
  font-size: clamp(26px, 3vw, 36px);
  font-weight: 600;
  line-height: 1.35;
  color: var(--ink-900);
}

.profile-create__lede {
  max-width: 620px;
  margin-top: 8px;
  font-size: 13.5px;
  line-height: 1.8;
  color: var(--text-muted);
}

.profile-create__privacy {
  display: flex;
  flex: none;
  align-items: flex-start;
  gap: 8px;
  max-width: 286px;
  padding: 11px 13px;
  border: 1px solid rgba(47, 110, 98, 0.2);
  border-radius: 11px;
  background: rgba(47, 110, 98, 0.05);
  color: #2f675c;
}

.profile-create__privacy > svg {
  flex: none;
  margin-top: 1px;
}

.profile-create__privacy strong {
  display: block;
  font-size: 12px;
  line-height: 1.6;
}

.profile-create__privacy span {
  display: block;
  margin-top: 2px;
  font-size: 11.5px;
  line-height: 1.6;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-grid__full {
  grid-column: 1 / -1;
}

@media (max-width: 760px) {
  .profile-create__title-row {
    flex-direction: column;
    gap: 14px;
  }
  .profile-create__privacy {
    max-width: none;
  }
  .form-grid {
    grid-template-columns: 1fr;
  }
  .form-grid__full {
    grid-column: auto;
  }
}
</style>
