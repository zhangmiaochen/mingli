<script setup lang="ts">
import { computed } from 'vue'
import type { Role } from '@mingli/contracts'
import { Check } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    modelValue: string[]
    roles: Role[]
    disabled?: boolean
  }>(),
  { disabled: false },
)

const emit = defineEmits<{
  'update:modelValue': [value: string[]]
}>()

const adminRoles = computed(() =>
  props.roles
    .filter((role) => role.scope === 'admin')
    .sort((a, b) => Number(b.code === 'super_admin') - Number(a.code === 'super_admin')),
)
const userRoles = computed(() => props.roles.filter((role) => role.scope === 'user'))

function isChecked(code: string): boolean {
  return props.modelValue.includes(code)
}

function toggle(code: string): void {
  if (props.disabled) return
  const next = isChecked(code)
    ? props.modelValue.filter((item) => item !== code)
    : [...props.modelValue, code]
  emit('update:modelValue', next)
}
</script>

<template>
  <div class="role-list" role="group" aria-label="角色选择">
    <div v-if="adminRoles.length > 0" class="role-group">
      <p class="role-group__title">
        管理角色
        <span>可登录运营管理后台</span>
      </p>
      <div class="role-group__grid">
        <label
          v-for="role in adminRoles"
          :key="role.code"
          class="role-option"
          :class="{ 'is-checked': isChecked(role.code), 'is-disabled': disabled }"
        >
          <input
            class="role-option__input"
            type="checkbox"
            :value="role.code"
            :checked="isChecked(role.code)"
            :disabled="disabled"
            @change="toggle(role.code)"
          />
          <span class="role-option__box" aria-hidden="true">
            <Check v-if="isChecked(role.code)" :size="12" :stroke-width="3" />
          </span>
          <span class="role-option__copy">
            <span class="role-option__name">
              {{ role.name }}
              <code>{{ role.code }}</code>
            </span>
            <span class="role-option__desc">{{ role.description }}</span>
          </span>
        </label>
      </div>
    </div>

    <div v-if="userRoles.length > 0" class="role-group">
      <p class="role-group__title">
        普通角色
        <span>仅可访问用户端</span>
      </p>
      <div class="role-group__grid">
        <label
          v-for="role in userRoles"
          :key="role.code"
          class="role-option"
          :class="{ 'is-checked': isChecked(role.code), 'is-disabled': disabled }"
        >
          <input
            class="role-option__input"
            type="checkbox"
            :value="role.code"
            :checked="isChecked(role.code)"
            :disabled="disabled"
            @change="toggle(role.code)"
          />
          <span class="role-option__box" aria-hidden="true">
            <Check v-if="isChecked(role.code)" :size="12" :stroke-width="3" />
          </span>
          <span class="role-option__copy">
            <span class="role-option__name">
              {{ role.name }}
              <code>{{ role.code }}</code>
            </span>
            <span class="role-option__desc">{{ role.description }}</span>
          </span>
        </label>
      </div>
    </div>

    <p v-if="roles.length === 0" class="role-list__empty">暂无可分配的角色。</p>
  </div>
</template>

<style scoped>
.role-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.role-group__title {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 7px;
  color: #43586b;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.role-group__title span {
  color: #8798a7;
  font-size: 11px;
  font-weight: 500;
}

.role-group__grid {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.role-option {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 9px 11px;
  background: #ffffff;
  border: 1px solid #dfe6ec;
  border-radius: 5px;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease, box-shadow 0.15s ease;
}

.role-option:hover {
  border-color: #b9cfd8;
  background: #fbfcfd;
}

.role-option.is-checked {
  background: #f3faf9;
  border-color: #9dd6ce;
  box-shadow: inset 0 0 0 1px rgba(85, 184, 170, 0.12);
}

.role-option.is-disabled {
  cursor: default;
  opacity: 0.68;
}

.role-option__input {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: 0;
  opacity: 0;
  pointer-events: none;
}

.role-option__box {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  margin-top: 1px;
  color: #ffffff;
  background: #ffffff;
  border: 1.5px solid #b5c3ce;
  border-radius: 3px;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.role-option.is-checked .role-option__box {
  background: #24857a;
  border-color: #24857a;
}

.role-option__input:focus-visible + .role-option__box {
  outline: 2px solid #2a9d8f;
  outline-offset: 2px;
}

.role-option__copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.role-option__name {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px;
  color: #1c3247;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.5;
}

.role-option__name code {
  color: #8294a4;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 500;
}

.role-option__desc {
  color: #6b7e8f;
  font-size: 11.5px;
  line-height: 1.6;
}

.role-list__empty {
  padding: 12px;
  color: #7a8c9c;
  font-size: 12.5px;
  text-align: center;
  background: #f8fafb;
  border: 1px dashed #d5dee5;
  border-radius: 5px;
}
</style>
