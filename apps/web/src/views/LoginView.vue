<script setup lang="ts">
import { computed, nextTick, reactive, ref } from 'vue'
import {
  ArrowRight,
  CircleAlert,
  Eye,
  EyeOff,
  FlaskConical,
  Info,
  LoaderCircle,
  Lock,
  Mail,
  ShieldCheck,
  TriangleAlert,
  UsersRound,
} from 'lucide-vue-next'

import BrandMark from '@/components/BrandMark.vue'
import CelestialChart from '@/components/CelestialChart.vue'
import { getErrorMessage, getRequestId } from '@/lib/errors'
import { validateLoginForm, type LoginFormErrors } from '@/lib/validation'
import { postLoginTarget, route } from '@/router'
import { authState, login } from '@/stores/auth'

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const submitting = ref(false)
const errors = reactive<LoginFormErrors>({ email: '', password: '' })
const formError = ref<{ message: string; requestId: string } | null>(null)
const emailInput = ref<HTMLInputElement | null>(null)
const passwordInput = ref<HTMLInputElement | null>(null)

const redirectTarget = computed(() => (route.value.redirect ? postLoginTarget(route.value.redirect) : null))
const redirectLabel = computed(() => {
  switch (redirectTarget.value?.name) {
    case 'verify':
      return '工程验证'
    case 'profiles':
    case 'profile-detail':
    case 'profile-edit':
      return '人物档案'
    case 'profile-new':
      return '新建人物档案'
    case 'overview':
      return '总览'
    default:
      return ''
  }
})
const redirectIcon = computed(() => (redirectTarget.value?.name === 'verify' ? FlaskConical : UsersRound))
const sessionNotice = computed(() => authState.notice)
const sessionNoticeIsWarning = computed(() => authState.notice.includes('失效'))

function clearFieldError(field: keyof LoginFormErrors): void {
  errors[field] = ''
}

function onFieldInput(field: keyof LoginFormErrors): void {
  clearFieldError(field)
  if (formError.value !== null) {
    formError.value = null
  }
}

async function handleSubmit(): Promise<void> {
  if (submitting.value) {
    return
  }
  formError.value = null

  const validation = validateLoginForm(email.value, password.value)
  errors.email = validation.errors.email
  errors.password = validation.errors.password

  if (!validation.ok || validation.values === null) {
    await nextTick()
    if (errors.email !== '') {
      emailInput.value?.focus()
    } else {
      passwordInput.value?.focus()
    }
    return
  }

  submitting.value = true
  try {
    await login(validation.values.email, validation.values.password)
    // App.vue watches authState.status and moves on to the requested page.
  } catch (error) {
    formError.value = {
      message: getErrorMessage(error, '登录失败，请稍后重试。'),
      requestId: getRequestId(error),
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="login">
    <section class="login-art">
      <div class="art-chart" aria-hidden="true">
        <CelestialChart />
      </div>
      <span class="art-side-note" aria-hidden="true">工程底座 · 知所先后</span>

      <div class="art-top">
        <BrandMark :size="46" />
        <div class="art-brand">
          <span class="art-brand__name">综合命理与占星平台</span>
          <span class="art-brand__en">MINGLI &amp; ASTROLOGY PLATFORM</span>
        </div>
      </div>

      <div class="art-body">
        <p class="art-eyebrow"><span class="art-eyebrow__line" aria-hidden="true"></span>R0 · 工程底座</p>
        <blockquote class="art-quote">
          <p class="art-quote__text">仰以观于天文，<br />俯以察于地理。</p>
          <footer class="art-quote__footer">
            <cite>《周易 · 系辞上》</cite>
            <span class="art-seal" aria-hidden="true">命</span>
          </footer>
        </blockquote>
        <p class="art-caption">
          以工程之严谨，承接命理与占星之文脉。当前阶段先立底座：账号、会话、安全基线与技术验证样例。
        </p>
      </div>

      <div class="art-foot">
        <p class="art-stage"><span class="art-stage__dot" aria-hidden="true"></span>当前运行阶段：R0 工程底座</p>
        <p class="art-note">命理与占星业务模块尚未开放，当前不提供任何业务解读或结果。</p>
      </div>
    </section>

    <section class="login-panel">
      <div class="login-card">
        <div class="mobile-brand">
          <BrandMark :size="40" />
          <div class="mobile-brand__text">
            <span class="mobile-brand__name">综合命理与占星平台</span>
            <span class="mobile-brand__stage">R0 · 工程底座</span>
          </div>
        </div>

        <p class="eyebrow">用户端 · 登录</p>
        <h1 class="login-title">登录工作台</h1>
        <p class="login-lede">使用管理员为你创建的账号，进入 R0 工程底座。</p>
        <p v-if="redirectLabel" class="login-redirect">
          <component :is="redirectIcon" :size="14" :stroke-width="1.9" aria-hidden="true" />
          登录后将返回「{{ redirectLabel }}」。
        </p>

        <div
          v-if="sessionNotice"
          class="alert login-notice"
          :class="sessionNoticeIsWarning ? 'alert--warning' : 'alert--info'"
          role="status"
        >
          <TriangleAlert v-if="sessionNoticeIsWarning" :size="16" :stroke-width="1.9" aria-hidden="true" />
          <Info v-else :size="16" :stroke-width="1.9" aria-hidden="true" />
          <p>{{ sessionNotice }}</p>
        </div>

        <form class="login-form" novalidate :aria-busy="submitting ? 'true' : undefined" @submit.prevent="handleSubmit">
          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="login-email">邮箱</label>
              <span class="field__latin" aria-hidden="true">EMAIL</span>
            </div>
            <div class="input-shell input-shell--icon">
              <Mail class="input-shell__icon" :size="17" :stroke-width="1.7" aria-hidden="true" />
              <input
                id="login-email"
                ref="emailInput"
                v-model="email"
                class="input"
                type="email"
                name="email"
                inputmode="email"
                autocomplete="username"
                autocapitalize="none"
                spellcheck="false"
                placeholder="name@example.com"
                :disabled="submitting"
                :aria-invalid="errors.email !== '' ? 'true' : undefined"
                :aria-describedby="errors.email !== '' ? 'login-email-error' : undefined"
                @input="onFieldInput('email')"
              />
            </div>
            <p v-if="errors.email !== ''" id="login-email-error" class="field__error" role="alert">
              <CircleAlert :size="13" :stroke-width="2" aria-hidden="true" />{{ errors.email }}
            </p>
          </div>

          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="login-password">密码</label>
              <span class="field__latin" aria-hidden="true">PASSWORD</span>
            </div>
            <div class="input-shell input-shell--icon input-shell--action">
              <Lock class="input-shell__icon" :size="17" :stroke-width="1.7" aria-hidden="true" />
              <input
                id="login-password"
                ref="passwordInput"
                v-model="password"
                class="input"
                :type="showPassword ? 'text' : 'password'"
                name="password"
                autocomplete="current-password"
                placeholder="输入密码"
                :disabled="submitting"
                :aria-invalid="errors.password !== '' ? 'true' : undefined"
                :aria-describedby="errors.password !== '' ? 'login-password-error' : undefined"
                @input="onFieldInput('password')"
              />
              <button
                type="button"
                class="input-action login-reveal"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                :aria-pressed="showPassword"
                aria-controls="login-password"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" :size="17" :stroke-width="1.8" aria-hidden="true" />
                <Eye v-else :size="17" :stroke-width="1.8" aria-hidden="true" />
              </button>
            </div>
            <p v-if="errors.password !== ''" id="login-password-error" class="field__error" role="alert">
              <CircleAlert :size="13" :stroke-width="2" aria-hidden="true" />{{ errors.password }}
            </p>
          </div>

          <div v-if="formError !== null" class="alert alert--error form-alert" role="alert">
            <CircleAlert :size="17" :stroke-width="1.9" aria-hidden="true" />
            <div class="alert__body">
              <p>{{ formError.message }}</p>
              <p v-if="formError.requestId !== ''" class="alert__meta">
                请求编号 <code>{{ formError.requestId }}</code>
              </p>
            </div>
          </div>

          <button type="submit" class="btn btn--primary btn--lg btn--block login-submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" :size="18" class="spin" aria-hidden="true" />
            <span>{{ submitting ? '正在登录…' : '登录' }}</span>
            <ArrowRight v-if="!submitting" :size="17" :stroke-width="1.9" aria-hidden="true" />
          </button>
        </form>

        <div class="login-foot">
          <p class="login-foot__security">
            <ShieldCheck :size="15" :stroke-width="1.8" aria-hidden="true" />
            <span>登录态保存在 HttpOnly Cookie 中，本页不会把任何令牌写入浏览器存储。</span>
          </p>
          <p class="login-foot__help">账号由管理员统一创建，暂不支持自助注册。</p>
        </div>

        <p class="login-version">综合命理与占星平台 · R0 工程底座 · 用户端</p>
      </div>
    </section>
  </div>
</template>

<style scoped>
.login {
  display: grid;
  grid-template-columns: minmax(0, 1.06fr) minmax(0, 0.94fr);
  min-height: 100vh;
}

/* ------------------------------------------------------------ Art panel */

.login-art {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 28px;
  min-height: 100vh;
  padding: clamp(30px, 4.2vw, 58px);
  overflow: hidden;
  color: var(--on-dark);
  background-color: var(--ink-850);
  background-image:
    repeating-linear-gradient(90deg, rgba(243, 235, 218, 0.028) 0 1px, transparent 1px 108px),
    radial-gradient(900px 560px at 84% 16%, rgba(197, 160, 104, 0.24), transparent 62%),
    radial-gradient(760px 560px at 4% 102%, rgba(184, 69, 47, 0.22), transparent 66%),
    linear-gradient(158deg, #1c3147 0%, #15293d 46%, #101f2e 100%);
}

.login-art::before {
  content: "";
  position: absolute;
  top: -220px;
  left: -240px;
  width: 620px;
  height: 620px;
  border: 1px solid rgba(223, 195, 147, 0.12);
  border-radius: 50%;
  box-shadow:
    0 0 0 70px rgba(223, 195, 147, 0.028),
    0 0 0 146px rgba(223, 195, 147, 0.014);
  pointer-events: none;
}

.login-art::after {
  content: "";
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, rgba(13, 26, 40, 0.62) 0%, rgba(13, 26, 40, 0.24) 46%, transparent 78%);
  pointer-events: none;
}

.art-chart {
  position: absolute;
  top: 50%;
  right: -13%;
  width: min(84%, 660px);
  aspect-ratio: 1;
  transform: translateY(-52%);
  opacity: 0.9;
  pointer-events: none;
}

.art-side-note {
  position: absolute;
  top: 50%;
  right: 24px;
  transform: translateY(-50%);
  writing-mode: vertical-rl;
  font-family: var(--font-serif);
  font-size: 10.5px;
  letter-spacing: 0.34em;
  color: rgba(245, 239, 226, 0.36);
  z-index: 2;
}

.art-top,
.art-body,
.art-foot {
  position: relative;
  z-index: 2;
}

.art-top {
  display: flex;
  align-items: center;
  gap: 12px;
}

.art-brand {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.art-brand__name {
  font-family: var(--font-serif);
  font-size: 17px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.05em;
  color: #fbf6ea;
}

.art-brand__en {
  font-family: var(--font-mono);
  font-size: 8.5px;
  line-height: 1.5;
  letter-spacing: 0.22em;
  color: var(--brass-300);
  opacity: 0.9;
}

.art-body {
  max-width: 460px;
  padding: 12px 0;
}

.art-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 500;
  letter-spacing: 0.24em;
  color: var(--brass-300);
}

.art-eyebrow__line {
  width: 26px;
  height: 1px;
  background: currentColor;
  opacity: 0.72;
}

.art-quote {
  margin: 22px 0 0;
}

.art-quote__text {
  font-family: var(--font-kai);
  font-size: clamp(30px, 3.2vw, 44px);
  font-weight: 500;
  line-height: 1.62;
  letter-spacing: 0.1em;
  color: #fcf8ee;
  text-shadow: 0 14px 40px rgba(8, 18, 30, 0.4);
}

.art-quote__footer {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 18px;
}

.art-quote cite {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-family: var(--font-serif);
  font-style: normal;
  font-size: 12px;
  letter-spacing: 0.2em;
  color: var(--brass-300);
}

.art-quote cite::before {
  content: "";
  width: 24px;
  height: 1px;
  background: currentColor;
  opacity: 0.65;
}

.art-seal {
  display: inline-grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 7px;
  border: 1px solid rgba(253, 243, 228, 0.38);
  background:
    linear-gradient(145deg, rgba(255, 255, 255, 0.12), transparent 55%),
    var(--cinnabar-600);
  color: #fdf3e3;
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 600;
  line-height: 1;
  transform: rotate(-2.5deg);
  box-shadow:
    0 10px 18px -10px rgba(0, 0, 0, 0.55),
    inset 0 0 0 2px rgba(253, 243, 228, 0.1);
}

.art-caption {
  margin-top: 24px;
  max-width: 370px;
  font-size: 12.5px;
  line-height: 1.9;
  letter-spacing: 0.02em;
  color: var(--on-dark-muted);
}

.art-foot {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding-top: 18px;
  border-top: 1px solid rgba(243, 235, 218, 0.12);
}

.art-stage {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 12.5px;
  font-weight: 500;
  letter-spacing: 0.04em;
  color: #f6f0e4;
}

.art-stage__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--cinnabar-400);
  box-shadow: 0 0 0 3px rgba(207, 100, 75, 0.18);
}

.art-note {
  max-width: 420px;
  font-size: 11px;
  line-height: 1.7;
  color: var(--on-dark-soft);
}

/* ---------------------------------------------------------- Form panel */

.login-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-height: 100vh;
  padding: clamp(30px, 5vw, 68px);
  background:
    radial-gradient(680px 420px at 100% 0%, rgba(197, 160, 104, 0.18), transparent 66%),
    radial-gradient(560px 420px at 0% 100%, rgba(23, 41, 60, 0.06), transparent 64%),
    linear-gradient(180deg, #faf6ee 0%, #f3ecdf 100%);
}

.login-panel::before {
  content: "";
  position: absolute;
  inset: 0 auto 0 0;
  width: 1px;
  background: linear-gradient(180deg, transparent, rgba(21, 39, 58, 0.16) 14%, rgba(21, 39, 58, 0.16) 86%, transparent);
}

.login-panel::after {
  content: "";
  position: absolute;
  top: 28px;
  right: 28px;
  width: 64px;
  height: 64px;
  border-top: 1px solid rgba(21, 39, 58, 0.16);
  border-right: 1px solid rgba(21, 39, 58, 0.16);
  pointer-events: none;
}

.login-card {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 414px;
  margin: 0 auto;
  animation: view-in 0.45s var(--ease-out) both;
}

.mobile-brand {
  display: none;
  align-items: center;
  gap: 12px;
  margin-bottom: 28px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--line);
}

.mobile-brand__text {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.mobile-brand__name {
  font-family: var(--font-serif);
  font-size: 17px;
  font-weight: 600;
  line-height: 1.5;
  letter-spacing: 0.03em;
  color: var(--ink-900);
}

.mobile-brand__stage {
  font-family: var(--font-mono);
  font-size: 9.5px;
  line-height: 1.6;
  letter-spacing: 0.16em;
  color: var(--cinnabar-600);
}

.login-title {
  margin-top: 12px;
  font-family: var(--font-serif);
  font-size: clamp(29px, 2.8vw, 36px);
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: 0.04em;
  color: var(--ink-900);
}

.login-lede {
  margin-top: 10px;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--text-muted);
}

.login-redirect {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  padding: 5px 10px;
  border-radius: 8px;
  background: rgba(197, 160, 104, 0.16);
  color: #6f4d1c;
  font-size: 11.5px;
  line-height: 1.5;
}

.login-notice {
  margin-top: 18px;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 17px;
  margin-top: 26px;
}

.field__label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.field__latin {
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.18em;
  color: var(--text-soft);
}

.login-form .input {
  min-height: 46px;
}

.login-submit {
  min-height: 46px;
  margin-top: 3px;
  letter-spacing: 0.06em;
}

.form-alert {
  margin-top: -2px;
}

.login-foot {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 26px;
  padding-top: 17px;
  border-top: 1px solid var(--line);
}

.login-foot__security {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--text-muted);
}

.login-foot__security svg {
  flex: none;
  margin-top: 2px;
  color: var(--moss-600);
}

.login-foot__help {
  padding-left: 22px;
  font-size: 11.5px;
  line-height: 1.65;
  color: var(--text-soft);
}

.login-version {
  margin-top: 24px;
  font-family: var(--font-mono);
  font-size: 9px;
  letter-spacing: 0.14em;
  text-align: center;
  color: var(--text-soft);
}

/* ----------------------------------------------------------- Responsive */

@media (max-width: 1100px) {
  .art-side-note {
    display: none;
  }
}

@media (max-width: 960px) {
  .login {
    display: block;
  }

  .login-art {
    display: none;
  }

  .login-panel {
    min-height: 100vh;
    padding: 26px 22px 32px;
    justify-content: flex-start;
  }

  .login-panel::before {
    display: none;
  }

  .login-panel::after {
    display: none;
  }

  .login-card {
    max-width: 440px;
    margin-top: 4vh;
  }

  .mobile-brand {
    display: flex;
  }
}

@media (max-width: 420px) {
  .login-panel {
    padding: 20px 18px 28px;
  }

  .login-card {
    margin-top: 2vh;
  }

  .mobile-brand {
    margin-bottom: 22px;
    padding-bottom: 15px;
  }

  .login-title {
    font-size: 28px;
  }

  .login-form {
    margin-top: 22px;
    gap: 15px;
  }
}

@media (max-height: 700px) and (min-width: 961px) {
  .login-art {
    padding-top: 28px;
    padding-bottom: 28px;
  }

  .login-panel {
    padding-top: 24px;
    padding-bottom: 24px;
  }

  .login-foot {
    margin-top: 18px;
    padding-top: 13px;
  }

  .login-version {
    margin-top: 16px;
  }
}
</style>
