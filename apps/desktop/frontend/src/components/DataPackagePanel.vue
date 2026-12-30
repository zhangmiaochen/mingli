<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import {
  CheckCircle2,
  ChevronDown,
  CircleAlert,
  CloudOff,
  Database,
  Download,
  FileJson2,
  History,
  LoaderCircle,
  PackageCheck,
  RefreshCw,
  RotateCcw,
  Search,
  ShieldAlert,
  ShieldCheck,
} from "lucide-vue-next";
import {
  downloadDataPackage,
  errorMessage,
  fetchDataPackageStatus,
  listDataPackageHistory,
  listDataPackageRecords,
  PACKAGE_RECORD_LIMIT,
  type DataPackageHistoryItem,
  type DataPackageRecordPage,
  type DataPackageStatus,
} from "../lib/platform";
import { integrityLabel } from "../lib/domain";
import { formatDateTime } from "../lib/format";

const emit = defineEmits<{
  changed: [];
  notify: [message: string];
}>();

const status = ref<DataPackageStatus | null>(null);
const history = ref<DataPackageHistoryItem[]>([]);
const loading = ref(true);
const loadError = ref("");

const url = ref("");
const sha = ref("");
const downloading = ref(false);
const downloadError = ref("");
const downloadSuccess = ref("");

const selectedDataset = ref("");
const keyQuery = ref("");
const page = ref<DataPackageRecordPage | null>(null);
const recordsLoading = ref(false);
const recordsError = ref("");
const expandedKey = ref("");

const packageOk = computed(() => status.value?.installed === true && status.value?.integrity === "verified");
const packageInvalid = computed(() => status.value?.installed === true && status.value?.integrity === "invalid");
const datasets = computed(() => status.value?.datasets ?? []);
const records = computed(() => page.value?.items ?? []);
const canDownload = computed(() => !downloading.value && url.value.trim().length > 0 && sha.value.trim().length > 0);

function pretty(payload: string): string {
  try {
    return JSON.stringify(JSON.parse(payload), null, 2);
  } catch {
    return payload;
  }
}

function shortSha(value: string): string {
  if (!value) return "—";
  return value.length > 20 ? `${value.slice(0, 10)}…${value.slice(-8)}` : value;
}

function recordId(datasetKey: string, key: string): string {
  return `${datasetKey}\u0000${key}`;
}

async function loadHistory(): Promise<void> {
  history.value = await listDataPackageHistory(20);
}

async function loadRecords(): Promise<void> {
  recordsLoading.value = true;
  recordsError.value = "";
  try {
    page.value = await listDataPackageRecords({
      datasetKey: selectedDataset.value,
      keyQuery: keyQuery.value,
      limit: PACKAGE_RECORD_LIMIT,
    });
  } catch (error) {
    page.value = null;
    recordsError.value = errorMessage(error);
  } finally {
    recordsLoading.value = false;
  }
}

async function refreshAll(): Promise<void> {
  loading.value = true;
  loadError.value = "";
  try {
    const [nextStatus, nextHistory] = await Promise.all([fetchDataPackageStatus(), listDataPackageHistory(20)]);
    status.value = nextStatus;
    history.value = nextHistory;
    if (nextStatus.installed && nextStatus.integrity === "verified") {
      await loadRecords();
    } else {
      page.value = null;
    }
  } catch (error) {
    loadError.value = errorMessage(error);
  } finally {
    loading.value = false;
  }
}

async function submitDownload(): Promise<void> {
  if (downloading.value) return;
  if (!canDownload.value) {
    downloadError.value = "请填写数据包 URL 与 64 位 SHA-256 校验值；本页不提供默认值。";
    return;
  }
  downloading.value = true;
  downloadError.value = "";
  downloadSuccess.value = "";
  try {
    const next = await downloadDataPackage(url.value.trim(), sha.value.trim());
    status.value = next;
    downloadSuccess.value = `已下载并校验数据包 v${next.packageVersion}：${next.recordCount} 条记录 / ${next.datasetCount} 个数据集，SHA-256 已通过并写入本机 SQLite。`;
    url.value = "";
    sha.value = "";
    selectedDataset.value = "";
    keyQuery.value = "";
    expandedKey.value = "";
    await loadHistory();
    await loadRecords();
    emit("changed");
    emit("notify", "本地数据包校验通过并已写入 SQLite");
  } catch (error) {
    downloadError.value = errorMessage(error);
    // Re-read the active package so the page always reflects the unchanged state.
    try {
      status.value = await fetchDataPackageStatus();
    } catch {
      // Keep the previous status; the download error is the primary message.
    }
  } finally {
    downloading.value = false;
  }
}

function applyFilter(): void {
  expandedKey.value = "";
  void loadRecords();
}

function resetFilter(): void {
  selectedDataset.value = "";
  keyQuery.value = "";
  expandedKey.value = "";
  void loadRecords();
}

function toggleRecord(id: string): void {
  expandedKey.value = expandedKey.value === id ? "" : id;
}

onMounted(() => {
  void refreshAll();
});
</script>

<template>
  <div class="package-view">
    <section class="top-grid">
      <section class="card status-card">
        <header class="r1-section-head">
          <div class="card-head">
            <span class="icon-tile celadon" aria-hidden="true"><PackageCheck :size="16" /></span>
            <div>
              <h2>本地数据包状态</h2>
              <p>local_data_packages · Go 实时复核 SHA-256 · 不联网读取</p>
            </div>
          </div>
          <button
            type="button"
            class="r1-icon-btn"
            :disabled="loading"
            title="刷新数据包状态"
            aria-label="刷新数据包状态"
            @click="refreshAll"
          >
            <RefreshCw :size="15" :class="{ spin: loading }" aria-hidden="true" />
          </button>
        </header>

        <div class="r1-section-body">
          <div class="source-row" aria-label="数据来源">
            <span class="source-chip local">
              <ShieldCheck :size="12" aria-hidden="true" />本地来源：本机 SQLite · 用户 URL 下载
            </span>
            <span class="source-chip remote">
              <CloudOff :size="12" aria-hidden="true" />云端来源：R1 未实现（账号 / 上传 / 同步禁用）
            </span>
          </div>

          <div v-if="loading && !status" class="r1-empty">
            <strong>正在读取本地数据包状态…</strong>
          </div>

          <div v-else-if="loadError" class="r1-error" role="alert">
            <CircleAlert :size="15" aria-hidden="true" />
            <span>读取本地数据包状态失败：{{ loadError }}</span>
            <button type="button" class="text-btn" @click="refreshAll">重试</button>
          </div>

          <template v-else-if="status">
            <div v-if="!status.installed" class="r1-empty pkg-empty">
              <strong>尚未安装本地数据包</strong>
              <span>R1 不内置、不预置任何数据包；请在右侧填写真实 URL 与 SHA-256 后下载。本地档案与离线历法不依赖数据包，已安装的数据包可完全离线查询。</span>
            </div>

            <template v-else>
              <div class="pkg-head">
                <div class="pkg-head-main">
                  <div class="pkg-version">v{{ status.packageVersion }}</div>
                  <div class="pkg-sub">
                    {{ status.schemaVersion }} · 下载于 {{ formatDateTime(status.downloadedAt) }} · 包创建于 {{ formatDateTime(status.packageCreatedAt) }}
                  </div>
                </div>
                <span class="r1-tag" :class="packageOk ? 'ok' : packageInvalid ? 'danger' : 'muted'">
                  <ShieldCheck v-if="packageOk" :size="11" aria-hidden="true" />
                  <ShieldAlert v-else :size="11" aria-hidden="true" />
                  {{ integrityLabel(status.integrity) }}
                </span>
              </div>

              <div v-if="packageInvalid" class="r1-error pkg-alert" role="alert">
                <CircleAlert :size="15" aria-hidden="true" />
                <span>完整性校验失败：{{ status.integrityMessage }}。已拒绝读取记录；可下载正确数据包覆盖当前包。</span>
              </div>

              <div class="pkg-meta-grid">
                <div><span>记录数</span><strong>{{ status.recordCount }}</strong></div>
                <div><span>数据集</span><strong>{{ status.datasetCount }}</strong></div>
                <div><span>goldenExamples</span><strong>{{ status.goldenExampleCount }}</strong></div>
                <div><span>来源状态</span><strong class="mono">{{ status.sourceStatus }}</strong></div>
                <div><span>来源（包内声明）</span><strong>{{ status.source || "未提供" }}</strong></div>
                <div><span>许可（包内声明）</span><strong>{{ status.license || "未提供" }}</strong></div>
              </div>

              <div class="url-line">
                <span>下载 URL</span>
                <code>{{ status.sourceUrl }}</code>
              </div>

              <div class="sha-box">
                <div><span>期望 SHA-256</span><code>{{ status.expectedSha256 }}</code></div>
                <div><span>存库原始 SHA-256</span><code>{{ status.storedSha256 }}</code></div>
                <div><span>当前重算 SHA-256</span><code>{{ status.recomputedSha256 }}</code></div>
              </div>
              <p class="pkg-foot">
                来源标识：本地下载（用户提供的 URL）· 非云同步 · 非账号数据。服务重启时会重新校验原始字节的 SHA-256；校验失败时只读展示状态并拒绝提供记录。
              </p>
            </template>
          </template>
        </div>
      </section>

      <form class="card r1-form-card download-card" novalidate @submit.prevent="submitDownload">
        <header class="card-head">
          <span class="icon-tile cinnabar" aria-hidden="true"><Download :size="17" /></span>
          <div>
            <h2>下载并校验本地数据包</h2>
            <p>Go 端下载 · SHA-256 一致且 JSON 合法才入库 · 失败不改动现有数据包</p>
          </div>
        </header>

        <div class="r1-field">
          <label for="package-url">数据包 URL <small>必填 · 仅 http/https · 无默认值</small></label>
          <input
            id="package-url"
            v-model="url"
            class="control r1-mono"
            type="text"
            inputmode="url"
            autocomplete="off"
            spellcheck="false"
            placeholder="https://example.com/package.json（请填写真实地址）"
            :disabled="downloading"
          />
        </div>

        <div class="r1-field download-sha">
          <label for="package-sha">期望 SHA-256 <small>必填 · 64 位十六进制 · 无默认值</small></label>
          <input
            id="package-sha"
            v-model="sha"
            class="control r1-mono"
            type="text"
            maxlength="64"
            autocomplete="off"
            spellcheck="false"
            placeholder="64 位十六进制 SHA-256"
            :disabled="downloading"
          />
        </div>

        <ul class="rules-list">
          <li>仅允许 http/https，URL 不能内嵌用户名或密码；Go 端下载，20 秒超时，最大 8 MiB。</li>
          <li>下载内容必须与期望 SHA-256 完全一致，且 schemaVersion 为 <code>mingli.data-package/v1</code>、JSON 字段合法，之后才在单个事务内入库。</li>
          <li>网络错误、超时、超限、哈希不一致、JSON 非法或不支持的 schema 都不会替换当前数据包。</li>
          <li>本页不使用假默认值；R1 不提供云同步、账号或远程资料库。</li>
        </ul>

        <details class="format-details">
          <summary>数据包 JSON 格式要求</summary>
          <p>
            顶层：<code>schemaVersion</code>（固定 <code>mingli.data-package/v1</code>）、<code>packageVersion</code>（1–64 字符）、
            <code>createdAt</code>（RFC3339）、<code>datasets</code>（至少一个，元素为 <code>{ key, records: [{ key, payload }] }</code>），
            可选 <code>source</code>、<code>license</code>、<code>goldenExamples</code>（JSON 数组）。数据集/记录 key 不可重复，payload 必须是合法 JSON，记录总数上限 5000。
          </p>
        </details>

        <div v-if="downloadError" class="r1-error action-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>{{ downloadError }}</span>
        </div>
        <div v-if="downloadSuccess" class="r1-success action-error" role="status">
          <CheckCircle2 :size="15" aria-hidden="true" />
          <span>{{ downloadSuccess }}</span>
        </div>

        <div class="r1-actions">
          <button type="submit" class="btn btn-primary" :disabled="!canDownload">
            <LoaderCircle v-if="downloading" :size="15" class="spin" aria-hidden="true" />
            <Download v-else :size="15" aria-hidden="true" />
            {{ downloading ? "下载并校验中…" : "下载并校验" }}
          </button>
          <span class="r1-hint">下载由 Go 执行；Vue 不发 fetch，也不直接访问网络。</span>
        </div>
      </form>
    </section>

    <section class="card records-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile ink" aria-hidden="true"><Database :size="16" /></span>
          <div>
            <h2>离线记录查询</h2>
            <p>local_data_package_records · 当前已安装数据包 · 不联网 · 最多 {{ PACKAGE_RECORD_LIMIT }} 条</p>
          </div>
        </div>
        <span class="r1-tag" :class="packageOk ? 'ok' : packageInvalid ? 'danger' : 'muted'">
          {{ packageOk ? "当前包校验通过" : packageInvalid ? "当前包校验失败" : "尚未安装" }}
        </span>
      </header>

      <div class="r1-section-body">
        <div v-if="!status || !status.installed" class="r1-empty">
          <strong>尚未安装数据包</strong>
          <span>成功下载并通过 SHA-256 校验后，可在此离线浏览数据集与记录。</span>
        </div>
        <div v-else-if="packageInvalid" class="r1-error" role="alert">
          <CircleAlert :size="15" aria-hidden="true" />
          <span>当前数据包完整性校验失败，已拒绝读取记录。{{ status.integrityMessage }}</span>
        </div>
        <template v-else>
          <form class="filter-row" @submit.prevent="applyFilter">
            <div class="r1-field">
              <label for="package-dataset">数据集</label>
              <select id="package-dataset" v-model="selectedDataset" class="control">
                <option value="">全部数据集</option>
                <option v-for="dataset in datasets" :key="dataset.key" :value="dataset.key">
                  {{ dataset.key }}（{{ dataset.recordCount }} 条）
                </option>
              </select>
            </div>
            <div class="r1-field">
              <label for="package-key-query">记录 key 包含 <small>子串匹配</small></label>
              <input
                id="package-key-query"
                v-model="keyQuery"
                class="control"
                type="text"
                maxlength="120"
                placeholder="例如 note-00"
                autocomplete="off"
              />
            </div>
            <div class="filter-actions">
              <button type="submit" class="btn btn-ghost" :disabled="recordsLoading">
                <Search :size="14" aria-hidden="true" />查询
              </button>
              <button type="button" class="btn btn-ghost" :disabled="recordsLoading" @click="resetFilter">
                <RotateCcw :size="14" aria-hidden="true" />重置
              </button>
            </div>
          </form>

          <div v-if="recordsError" class="r1-error" role="alert">
            <CircleAlert :size="15" aria-hidden="true" />
            <span>查询本地数据包记录失败：{{ recordsError }}</span>
            <button type="button" class="text-btn" @click="loadRecords">重试</button>
          </div>

          <div v-else-if="recordsLoading && !page" class="r1-empty">
            <strong>正在读取本地数据包记录…</strong>
          </div>

          <template v-else>
            <div class="records-summary">
              <span v-if="page">
                共 {{ page.total }} 条匹配，当前显示 {{ records.length }} 条（上限 {{ page.limit }}）· 数据包 v{{ page.packageVersion }}
              </span>
              <span v-else>等待查询</span>
            </div>

            <div v-if="records.length === 0" class="r1-empty">
              <strong>没有匹配的记录</strong>
              <span>调整数据集或 key 子串后重试。</span>
            </div>

            <div v-else class="record-list">
              <div v-for="item in records" :key="recordId(item.datasetKey, item.key)" class="pkg-record">
                <button
                  type="button"
                  class="pkg-record-head"
                  :aria-expanded="expandedKey === recordId(item.datasetKey, item.key)"
                  @click="toggleRecord(recordId(item.datasetKey, item.key))"
                >
                  <span class="r1-tag muted">{{ item.datasetKey }}</span>
                  <span class="pkg-record-key">{{ item.key }}</span>
                  <span class="pkg-record-hint">{{ expandedKey === recordId(item.datasetKey, item.key) ? "收起 payload" : "展开 payload" }}</span>
                  <ChevronDown
                    :size="14"
                    class="pkg-chevron"
                    :class="{ open: expandedKey === recordId(item.datasetKey, item.key) }"
                    aria-hidden="true"
                  />
                </button>
                <pre v-if="expandedKey === recordId(item.datasetKey, item.key)" class="pkg-payload">{{ pretty(item.payload) }}</pre>
              </div>
            </div>
          </template>
        </template>
      </div>
    </section>

    <section class="card history-card">
      <header class="r1-section-head">
        <div class="card-head">
          <span class="icon-tile ink" aria-hidden="true"><History :size="16" /></span>
          <div>
            <h2>数据包安装历史</h2>
            <p>local_data_packages · 仅本地下载记录 · 原始字节保留用于校验</p>
          </div>
        </div>
      </header>
      <div class="r1-section-body">
        <div v-if="history.length === 0" class="r1-empty">
          <span>尚无本地数据包安装记录。</span>
        </div>
        <div v-else class="history-list">
          <article v-for="item in history" :key="item.id" class="history-row" :class="{ active: item.isActive }">
            <div class="history-main">
              <div class="history-title">
                <FileJson2 :size="13" aria-hidden="true" />
                <strong>v{{ item.packageVersion }}</strong>
                <span class="r1-tag" :class="item.isActive ? 'ok' : 'muted'">{{ item.isActive ? "当前生效" : "历史安装" }}</span>
                <span class="r1-tag" :class="item.integrity === 'verified' ? 'ok' : 'danger'">{{ integrityLabel(item.integrity) }}</span>
                <span class="r1-tag muted">本地下载</span>
              </div>
              <div class="history-sub">
                下载于 {{ formatDateTime(item.downloadedAt) }} · {{ item.recordCount }} 条记录 / {{ item.datasetCount }} 个数据集 ·
                SHA-256 <code :title="item.storedSha256">{{ shortSha(item.storedSha256) }}</code>
              </div>
              <div class="history-url" :title="item.sourceUrl">{{ item.sourceUrl }}</div>
              <div v-if="item.integrity !== 'verified'" class="history-invalid">{{ item.integrityMessage }}</div>
            </div>
          </article>
        </div>
        <p class="history-foot">
          历史记录仅作审计：R1 不提供切换/回滚按钮；成功下载并校验新数据包后，它成为当前生效包，旧包原始字节与哈希仍保留在本地 SQLite 中用于复核。删除/清理历史不在 R1 范围。
        </p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.package-view {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
}

.top-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(320px, 0.85fr);
  gap: 16px;
  align-items: start;
}

.status-card,
.download-card,
.records-card,
.history-card {
  min-width: 0;
}

.source-row {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-bottom: 10px;
}

.source-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border: 1px solid var(--line);
  border-radius: 8px;
  font-size: 10.5px;
  line-height: 1.5;
}

.source-chip.local {
  border-color: rgba(76, 127, 113, 0.24);
  background: rgba(228, 238, 232, 0.62);
  color: var(--celadon-dark);
  font-weight: 600;
}

.source-chip.remote {
  border-style: dashed;
  background: rgba(244, 239, 227, 0.6);
  color: var(--ink-mute);
}

.pkg-empty {
  padding: 18px 10px;
}

.pkg-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 9px;
  margin-bottom: 9px;
}

.pkg-version {
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 0.01em;
  line-height: 1.2;
  overflow-wrap: anywhere;
}

.pkg-sub {
  margin-top: 2px;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.55;
}

.pkg-alert {
  margin-bottom: 9px;
}

.pkg-meta-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 7px;
  margin-bottom: 9px;
}

.pkg-meta-grid > div {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  padding: 6px 9px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.42);
}

.pkg-meta-grid span {
  color: var(--ink-mute);
  font-size: 9.5px;
  letter-spacing: 0.04em;
}

.pkg-meta-grid strong {
  overflow: hidden;
  color: var(--ink-2);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pkg-meta-grid strong.mono {
  font-family: var(--font-mono);
  font-size: 10px;
}

.url-line {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-bottom: 8px;
  padding: 6px 9px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(244, 239, 227, 0.6);
}

.url-line span,
.sha-box span {
  color: var(--ink-mute);
  font-size: 9.5px;
  letter-spacing: 0.04em;
}

.url-line code {
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.sha-box {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 7px 9px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: rgba(255, 255, 255, 0.36);
}

.sha-box > div {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.sha-box code {
  color: var(--ink-soft);
  font-family: var(--font-mono);
  font-size: 9.5px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.pkg-foot {
  margin: 8px 0 0;
  color: var(--ink-mute);
  font-size: 10px;
  line-height: 1.6;
}

.download-card .card-head {
  margin-bottom: 11px;
}

.download-sha {
  margin-top: 9px;
}

.rules-list {
  margin: 11px 0 0;
  padding: 0;
  list-style: none;
}

.rules-list li {
  position: relative;
  padding-left: 13px;
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.65;
}

.rules-list li + li {
  margin-top: 3px;
}

.rules-list li::before {
  content: "";
  position: absolute;
  top: 0.68em;
  left: 2px;
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--gold);
}

.rules-list code,
.format-details code {
  padding: 0 3px;
  border-radius: 4px;
  background: rgba(244, 239, 227, 0.8);
  font-family: var(--font-mono);
  font-size: 9.5px;
}

.format-details {
  margin-top: 9px;
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.6;
}

.format-details summary {
  color: var(--celadon-dark);
  font-size: 10.5px;
  font-weight: 600;
  cursor: pointer;
}

.format-details p {
  margin: 5px 0 0;
  padding: 7px 9px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.4);
}

.action-error {
  margin-top: 10px;
}

.records-card .r1-section-head {
  padding-bottom: 9px;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 9px;
  margin-bottom: 9px;
}

.filter-row .r1-field {
  flex: 1 1 190px;
}

.filter-actions {
  display: flex;
  flex: none;
  gap: 7px;
}

.filter-actions .btn {
  height: 36px;
  padding: 0 12px;
  font-size: 12px;
}

.records-summary {
  margin-bottom: 8px;
  color: var(--ink-mute);
  font-size: 10.5px;
  line-height: 1.5;
}

.record-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.pkg-record {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.42);
}

.pkg-record-head {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 10px;
  border: 0;
  background: transparent;
  text-align: left;
}

.pkg-record-head:hover {
  background: rgba(76, 127, 113, 0.05);
}

.pkg-record-key {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--ink);
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pkg-record-hint {
  flex: none;
  color: var(--ink-mute);
  font-size: 9.5px;
}

.pkg-chevron {
  flex: none;
  color: var(--ink-mute);
  transition: transform 0.15s ease;
}

.pkg-chevron.open {
  transform: rotate(180deg);
}

.pkg-payload {
  margin: 0;
  padding: 9px 11px;
  border-top: 1px solid var(--line);
  background: rgba(28, 42, 57, 0.035);
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 10.5px;
  line-height: 1.6;
  overflow-x: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.history-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.history-row {
  padding: 8px 11px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.38);
}

.history-row.active {
  border-color: rgba(76, 127, 113, 0.34);
  background: rgba(228, 238, 232, 0.35);
}

.history-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.history-title svg {
  flex: none;
  color: var(--celadon-dark);
}

.history-title strong {
  color: var(--ink);
  font-family: var(--font-mono);
  font-size: 11.5px;
  overflow-wrap: anywhere;
}

.history-sub {
  margin-top: 3px;
  color: var(--ink-soft);
  font-size: 10.5px;
  line-height: 1.6;
}

.history-sub code,
.history-url {
  font-family: var(--font-mono);
  font-size: 9.5px;
}

.history-url {
  margin-top: 2px;
  overflow: hidden;
  color: var(--ink-mute);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-invalid {
  margin-top: 4px;
  color: var(--cinnabar-dark);
  font-size: 10px;
}

.history-foot {
  margin: 9px 0 0;
  padding-top: 8px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10px;
  line-height: 1.6;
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

@media (max-width: 1180px) {
  .top-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 760px) {
  .pkg-meta-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
