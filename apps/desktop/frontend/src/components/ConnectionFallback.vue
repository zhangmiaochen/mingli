<script setup lang="ts">
import { CircleAlert, LoaderCircle, RotateCw, ServerCrash } from "lucide-vue-next";

defineProps<{
  error: string;
  retrying: boolean;
}>();

const emit = defineEmits<{
  retry: [];
}>();
</script>

<template>
  <div class="fallback-wrap">
    <section class="fallback-card" role="alert" aria-labelledby="fallback-title">
      <div class="fallback-mark" aria-hidden="true">
        <ServerCrash :size="26" :stroke-width="1.6" />
      </div>
      <div class="fallback-eyebrow">LOCAL SERVICE · UNAVAILABLE</div>
      <h1 id="fallback-title">无法连接本地服务</h1>
      <p class="fallback-lead">
        桌面端暂时读不到 Go 服务返回的本地状态，因此没有展示档案、历法、数据包或诊断数据。界面已进入降级状态，本机已写入的数据不会受影响；R1 的加密数据在密钥不可用或解密失败时同样失败关闭。
      </p>

      <div class="error-box">
        <div class="error-box-head">
          <CircleAlert :size="14" aria-hidden="true" />
          <span>PlatformService.Status() 调用失败</span>
        </div>
        <code class="error-detail">{{ error }}</code>
      </div>

      <ul class="fallback-tips">
        <li>请通过 Wails 桌面端启动应用（<code>wails3 run</code> 或 <code>mingli-desktop.exe</code>），不要直接用浏览器打开前端页面。</li>
        <li>确认本地数据库路径可写：默认位于用户配置目录，可用环境变量 <code>MINGLI_DESKTOP_DB</code> 覆盖。</li>
        <li>若刚修复了数据库路径或加密密钥（<code>MINGLI_DESKTOP_ENCRYPTION_KEY</code> / 同目录 <code>desktop.key</code>），直接重试即可，服务会重新打开本地 SQLite。</li>
      </ul>

      <button type="button" class="btn btn-primary retry-btn" :disabled="retrying" @click="emit('retry')">
        <LoaderCircle v-if="retrying" :size="15" class="spin" aria-hidden="true" />
        <RotateCw v-else :size="15" aria-hidden="true" />
        {{ retrying ? "正在重新连接…" : "重新连接本地服务" }}
      </button>

      <p class="fallback-foot">离线优先 · 不开启监听端口 · 不调用 AI · 档案与出生信息加密后仅保存在本机</p>
    </section>
  </div>
</template>

<style scoped>
.fallback-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100%;
  padding: 18px 0 28px;
}

.fallback-card {
  position: relative;
  width: min(100%, 620px);
  padding: 30px 34px 26px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 18px;
  background: linear-gradient(180deg, #fdfaf4 0%, #f9f4ea 100%);
  box-shadow: var(--shadow-card);
  text-align: center;
}

.fallback-card::before {
  content: "";
  position: absolute;
  inset: 0 0 auto;
  height: 3px;
  background: linear-gradient(90deg, transparent, var(--cinnabar) 20%, var(--gold) 55%, var(--celadon) 80%, transparent);
  opacity: 0.75;
}

.fallback-mark {
  display: grid;
  place-items: center;
  width: 58px;
  height: 58px;
  margin: 2px auto 12px;
  border: 1px solid rgba(176, 62, 42, 0.2);
  border-radius: 16px;
  background: radial-gradient(circle at 30% 25%, #fdf1ea, var(--cinnabar-soft));
  color: var(--cinnabar);
}

.fallback-eyebrow {
  color: var(--ink-mute);
  font-family: var(--font-mono);
  font-size: 9.5px;
  letter-spacing: 0.22em;
}

.fallback-card h1 {
  margin: 7px 0 8px;
  color: var(--ink);
  font-family: var(--font-serif);
  font-size: 25px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.fallback-lead {
  max-width: 480px;
  margin: 0 auto;
  color: var(--ink-soft);
  font-size: 12.5px;
  line-height: 1.75;
}

.error-box {
  margin: 16px 0 14px;
  padding: 11px 13px;
  border: 1px solid rgba(176, 62, 42, 0.2);
  border-radius: 11px;
  background: rgba(246, 231, 224, 0.62);
  text-align: left;
}

.error-box-head {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 5px;
  color: #7c2f20;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.error-box-head svg {
  flex: none;
}

.error-detail {
  display: block;
  max-height: 96px;
  overflow: auto;
  color: #6b2a1d;
  font-family: var(--font-mono);
  font-size: 11px;
  line-height: 1.6;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.fallback-tips {
  margin: 0 auto 16px;
  padding: 0;
  max-width: 480px;
  list-style: none;
  text-align: left;
}

.fallback-tips li {
  position: relative;
  padding-left: 15px;
  color: var(--ink-soft);
  font-size: 11.5px;
  line-height: 1.65;
}

.fallback-tips li + li {
  margin-top: 5px;
}

.fallback-tips li::before {
  content: "";
  position: absolute;
  top: 0.62em;
  left: 2px;
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--gold);
}

.fallback-tips code {
  padding: 1px 4px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.6);
  color: var(--ink-2);
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.retry-btn {
  min-width: 184px;
  height: 38px;
}

.fallback-foot {
  margin: 16px 0 0;
  padding-top: 12px;
  border-top: 1px dashed var(--line);
  color: var(--ink-mute);
  font-size: 10.5px;
  letter-spacing: 0.02em;
}

@media (max-width: 640px) {
  .fallback-card {
    padding: 24px 18px 20px;
  }

  .fallback-card h1 {
    font-size: 22px;
  }
}
</style>
