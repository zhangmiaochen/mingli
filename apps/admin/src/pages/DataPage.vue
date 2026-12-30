<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { DataSource, DatasetSchema } from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'
import { Database, Files, FolderTree, LoaderCircle, RefreshCw, ShieldCheck } from 'lucide-vue-next'

import { dataApi } from '../api/data'
import { toApiError, type ApiError } from '../api/client'
import DataImportsPanel from '../components/data/DataImportsPanel.vue'
import DataRecordsPanel from '../components/data/DataRecordsPanel.vue'
import DataSourcesPanel from '../components/data/DataSourcesPanel.vue'
import PageHeader from '../components/PageHeader.vue'
import StatePanel from '../components/StatePanel.vue'
import { hasPermission } from '../lib/permissions'
import { authState } from '../stores/auth'

type DataTab = 'records' | 'sources' | 'imports'

const TABS: { key: DataTab; label: string; caption: string; icon: typeof Database }[] = [
  { key: 'records', label: '资料记录', caption: '记录、审核与版本', icon: FolderTree },
  { key: 'sources', label: '数据来源', caption: '来源与授权登记', icon: Database },
  { key: 'imports', label: '导入批次', caption: '预览、导入与回滚', icon: Files },
]

const canRead = computed(() => hasPermission(authState.user?.permissions, adminPermissions.dataRead))
const canManage = computed(() => hasPermission(authState.user?.permissions, adminPermissions.dataManage))

const tab = ref<DataTab>('records')
const datasets = ref<DatasetSchema[]>([])
const sources = ref<DataSource[]>([])
const loading = ref(true)
const loadError = ref<ApiError | null>(null)
let disposed = false

const loadErrorTitle = computed(() =>
  loadError.value?.status === 403 ? '没有查看基础资料的权限' : '基础资料初始化失败',
)
const loadErrorDescription = computed(() => {
  if (loadError.value?.status === 403) {
    return '当前账号缺少 admin.data.read 权限，无法读取资料记录、来源与导入批次。请联系超级管理员分配相应角色。'
  }
  return `${loadError.value?.message ?? '加载失败，请稍后重试。'} 请检查后端资料中心是否可用后重试。`
})

async function bootstrap(): Promise<void> {
  if (!canRead.value) {
    loading.value = false
    return
  }
  loading.value = true
  loadError.value = null
  try {
    const [datasetList, sourceList] = await Promise.all([dataApi.datasets(), dataApi.sources()])
    if (disposed) return
    datasets.value = datasetList
    sources.value = sourceList
  } catch (caught) {
    if (disposed) return
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
  } finally {
    if (!disposed) loading.value = false
  }
}

async function reloadSources(): Promise<void> {
  try {
    const list = await dataApi.sources()
    if (!disposed) sources.value = list
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
  }
}

async function reloadDatasets(): Promise<void> {
  try {
    const list = await dataApi.datasets()
    if (!disposed) datasets.value = list
  } catch (caught) {
    const apiError = toApiError(caught)
    if (apiError.status !== 401) loadError.value = apiError
  }
}

// Record and import changes move both dataset and per-source reference counts;
// reload both so the sources tab never shows a pre-import count.
async function reloadReferenceData(): Promise<void> {
  await Promise.all([reloadSources(), reloadDatasets()])
}

function selectTab(next: DataTab): void {
  if (next === tab.value) return
  tab.value = next
}

onMounted(() => {
  void bootstrap()
})

// The page unmounts when the operator leaves the module; ignore late responses.
onBeforeUnmount(() => {
  disposed = true
})
</script>

<template>
  <div class="data-page">
    <PageHeader
      eyebrow="R1 · 基础资料中心"
      title="基础资料"
      description="管理预置数据集的资料记录、不可变版本与审核状态，登记数据来源与授权，并通过预览—校验—确认—回滚的流程导入外部资料。"
    >
      <template #actions>
        <button
          v-if="canRead && !loading"
          type="button"
          class="btn btn--secondary"
          data-testid="data-bootstrap-refresh"
          @click="bootstrap"
        >
          <RefreshCw :size="16" aria-hidden="true" />
          刷新数据字典
        </button>
      </template>
    </PageHeader>

    <div v-if="canRead" class="hint-bar">
      <ShieldCheck :size="15" aria-hidden="true" />
      <p v-if="canManage">
        资料写操作需要 <code>admin.data.manage</code> 权限并携带 CSRF 校验。每次编辑、审核、停用与启用都会生成新的不可变版本；
        记录审核通过前，其数据来源必须完成授权登记（<code>authorized</code>）。
      </p>
      <p v-else>
        当前账号仅可查看基础资料（<code>admin.data.read</code>）。新增、编辑、审核、导入、回滚与导出入口均已隐藏。
      </p>
    </div>

    <StatePanel
      v-if="!canRead"
      tone="warning"
      title="没有查看基础资料的权限"
      description="需要 admin.data.read 权限才能查看资料记录、数据来源与导入批次。请联系超级管理员为你的账号授予相应角色。"
    />

    <template v-else>
      <div v-if="loading" class="data-loading panel" role="status" aria-live="polite">
        <LoaderCircle :size="18" class="spin" aria-hidden="true" />
        正在加载数据集与数据来源…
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
        <div class="page-tabs" role="tablist" aria-label="基础资料分区">
          <button
            v-for="item in TABS"
            :key="item.key"
            type="button"
            role="tab"
            class="page-tab"
            :class="{ 'is-active': tab === item.key }"
            :aria-selected="tab === item.key"
            :data-testid="`data-tab-${item.key}`"
            @click="selectTab(item.key)"
          >
            <component :is="item.icon" :size="16" aria-hidden="true" />
            <span class="page-tab__text">
              <span class="page-tab__label">{{ item.label }}</span>
              <span class="page-tab__caption">{{ item.caption }}</span>
            </span>
          </button>
        </div>

        <DataRecordsPanel
          v-if="tab === 'records'"
          :datasets="datasets"
          :sources="sources"
          :can-manage="canManage"
          @open-imports="selectTab('imports')"
          @changed="reloadReferenceData"
        />
        <DataSourcesPanel
          v-else-if="tab === 'sources'"
          :sources="sources"
          :can-manage="canManage"
          @changed="reloadSources"
        />
        <DataImportsPanel
          v-else
          :datasets="datasets"
          :sources="sources"
          :can-manage="canManage"
          @imported="reloadReferenceData"
        />
      </template>
    </template>
  </div>
</template>

<style scoped>
.data-loading {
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
  flex: 1 1 180px;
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
