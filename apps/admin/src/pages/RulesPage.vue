<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { AlgorithmVersion } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'
import { FlaskConical, Layers, ListChecks, LoaderCircle, RefreshCw, ShieldCheck } from 'lucide-vue-next'

import { rulesApi } from '../api/rules'
import { toApiError, type ApiError } from '../api/client'
import PageHeader from '../components/PageHeader.vue'
import StatePanel from '../components/StatePanel.vue'
import RulesListPanel from '../components/rules/RulesListPanel.vue'
import ValidationCenterPanel from '../components/rules/ValidationCenterPanel.vue'
import { hasPermission } from '../lib/permissions'
import { authState } from '../stores/auth'

type RulesTab = 'rules' | 'validations'

const TABS: { key: RulesTab; label: string; caption: string; icon: typeof Layers }[] = [
  { key: 'rules', label: '规则版本', caption: '草稿、审批、影响分析与回滚', icon: ListChecks },
  { key: 'validations', label: '算法与验证', caption: '代码算法清单与验证运行', icon: FlaskConical },
]

const canRead = computed(() => hasPermission(authState.user?.permissions, adminPermissions.rulesRead))
const canManage = computed(() => hasPermission(authState.user?.permissions, adminPermissions.rulesManage))

const tab = ref<RulesTab>('rules')
const algorithms = ref<AlgorithmVersion[]>([])
const loading = ref(true)
const loadError = ref<ApiError | null>(null)
let disposed = false

const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看规则与验证的权限' : '规则中心初始化失败',
)
const loadErrorDescription = computed(() => {
  if (loadError.value?.status === 403) {
    return '当前账号缺少 admin.rules.read 权限，无法读取规则版本与验证运行。请联系超级管理员分配相应角色。'
  }
  return `${loadError.value?.message ?? '加载失败，请稍后重试。'} 请检查后端规则中心是否可用后重试。`
})

async function bootstrap(): Promise<void> {
  if (!canRead.value) {
    loading.value = false
    return
  }
  loading.value = true
  loadError.value = null
  try {
    const list = await rulesApi.algorithms()
    if (disposed) return
    algorithms.value = list
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
  } finally {
    if (!disposed) loading.value = false
  }
}

function selectTab(next: RulesTab): void {
  if (next === tab.value) return
  tab.value = next
}

onMounted(() => {
  void bootstrap()
})

disposed = false
</script>

<template>
  <div class="rules-page">
    <PageHeader
      eyebrow="R1 · 规则与算法版本中心"
      title="规则与验证"
      description="管理规则版本的草稿、验证门禁、审批发布、影响分析与回滚；查看代码算法版本与黄金样例验证运行结果，历史结果只读，重算需新建记录。"
    >
      <template #actions>
        <button
          v-if="canRead && !loading"
          type="button"
          class="btn btn--secondary"
          data-testid="rules-bootstrap-refresh"
          @click="bootstrap"
        >
          <RefreshCw :size="16" aria-hidden="true" />
          刷新算法清单
        </button>
      </template>
    </PageHeader>

    <div v-if="canRead" class="hint-bar">
      <ShieldCheck :size="15" aria-hidden="true" />
      <p v-if="canManage">
        规则写操作需要 <code>admin.rules.manage</code> 权限并携带 CSRF 校验。发布门禁：规则提交后必须先运行并通过同模块、同算法版本的验证，
        再由另一位管理员（非创建人/提交人）审核；后端仍会强制校验。
      </p>
      <p v-else>
        当前账号仅可查看规则版本、影响分析与验证结果（<code>admin.rules.read</code>）。新建、编辑、提交、运行验证、审批、回滚与停用入口均已隐藏或禁用。
      </p>
    </div>

    <StatePanel
      v-if="!canRead"
      tone="warning"
      title="没有查看规则与验证的权限"
      description="需要 admin.rules.read 权限才能查看规则版本与验证运行。请联系超级管理员为你的账号授予相应角色。"
    />

    <template v-else>
      <div v-if="loading" class="rules-loading panel" role="status" aria-live="polite">
        <LoaderCircle :size="18" class="spin" aria-hidden="true" />
        正在加载代码算法版本清单…
      </div>

      <StatePanel
        v-else-if="loadError !== null"
        :tone="loadError.status === 403 ? 'warning' : 'danger'"
        :title="loadErrorTitle"
        :description="loadErrorDescription"
      >
        <button v-if="loadError.status !== 403" type="button" class="btn btn--primary" @click="bootstrap">
          <RefreshCw :size="16" aria-hidden="true" />
          重新加载
        </button>
        <span v-if="loadError.requestId !== ''" class="error-ref">请求编号：{{ loadError.requestId }}</span>
      </StatePanel>

      <template v-else>
        <div class="page-tabs" role="tablist" aria-label="规则与验证分区">
          <button
            v-for="item in TABS"
            :key="item.key"
            type="button"
            role="tab"
            class="page-tab"
            :class="{ 'is-active': tab === item.key }"
            :aria-selected="tab === item.key"
            :data-testid="`rules-tab-${item.key}`"
            @click="selectTab(item.key)"
          >
            <component :is="item.icon" :size="16" aria-hidden="true" />
            <span class="page-tab__text">
              <span class="page-tab__label">{{ item.label }}</span>
              <span class="page-tab__caption">{{ item.caption }}</span>
            </span>
          </button>
        </div>

        <RulesListPanel v-if="tab === 'rules'" :algorithms="algorithms" :can-manage="canManage" />
        <ValidationCenterPanel v-else :algorithms="algorithms" :can-manage="canManage" />
      </template>
    </template>
  </div>
</template>

<style scoped>
.rules-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  padding: 40px 20px;
  color: #5d7183;
  font-size: 13px;
}

.error-ref {
  color: #7c8d9c;
  font-family: var(--font-mono);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}

.page-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 4px;
  margin-bottom: 16px;
  background: #eef2f5;
  border: 1px solid #e1e8ee;
  border-radius: 7px;
}

.page-tab {
  display: inline-flex;
  flex: 1 1 220px;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 46px;
  padding: 7px 14px;
  color: #566b7d;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 5px;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease,
    box-shadow 0.15s ease;
}

.page-tab:hover {
  color: #1c3247;
  background: rgba(255, 255, 255, 0.6);
}

.page-tab.is-active {
  color: #16324a;
  background: #ffffff;
  border-color: #d5dfe7;
  box-shadow: 0 1px 2px rgba(15, 33, 52, 0.07);
}

.page-tab.is-active > svg {
  color: #1f7a70;
}

.page-tab__text {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0;
  text-align: left;
  line-height: 1.35;
}

.page-tab__label {
  font-size: 13px;
  font-weight: 700;
}

.page-tab__caption {
  color: #8293a2;
  font-size: 10.5px;
  font-weight: 500;
}

@media (max-width: 640px) {
  .page-tab {
    flex: 1 1 100%;
    justify-content: flex-start;
  }
}
</style>
