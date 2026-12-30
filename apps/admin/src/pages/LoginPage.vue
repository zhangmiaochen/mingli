<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import {
  ArrowRight,
  CircleAlert,
  Eye,
  EyeOff,
  Info,
  KeyRound,
  LoaderCircle,
  LockKeyhole,
  Mail,
  ScrollText,
  ShieldAlert,
  ShieldCheck,
  TriangleAlert,
} from 'lucide-vue-next'

import { toApiError } from '../api/client'
import { normalizeEmail, validateEmail } from '../lib/userForm'
import { authState, clearAuthNotice, login } from '../stores/auth'
import { pushToast } from '../stores/toast'

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const submitting = ref(false)
const errorMessage = ref('')
const errorRequestId = ref('')
const emailError = ref('')
const passwordError = ref('')
const emailInput = ref<HTMLInputElement | null>(null)
const passwordInput = ref<HTMLInputElement | null>(null)

const notice = computed(() => authState.notice)
const noticeIcon = computed(() => (notice.value?.tone === 'warning' ? TriangleAlert : Info))

function clearServerError(): void {
  errorMessage.value = ''
  errorRequestId.value = ''
}

function focusFirstInvalid(): void {
  if (emailError.value !== '') {
    emailInput.value?.focus()
    return
  }
  if (passwordError.value !== '') passwordInput.value?.focus()
}

async function handleSubmit(): Promise<void> {
  if (submitting.value) return
  clearServerError()
  emailError.value = ''
  passwordError.value = ''
  clearAuthNotice()

  const normalizedEmail = normalizeEmail(email.value)
  if (normalizedEmail === '') {
    emailError.value = '请输入管理员邮箱。'
  } else {
    const emailProblem = validateEmail(normalizedEmail)
    if (emailProblem !== undefined) emailError.value = emailProblem
  }
  if (password.value === '') passwordError.value = '请输入登录密码。'

  if (emailError.value !== '' || passwordError.value !== '') {
    await nextTick()
    focusFirstInvalid()
    return
  }

  submitting.value = true
  try {
    await login(normalizedEmail, password.value)
    pushToast({
      tone: 'success',
      title: '登录成功',
      message: `欢迎回来，${authState.user?.displayName ?? '管理员'}。`,
    })
  } catch (error) {
    const apiError = toApiError(error)
    errorMessage.value = apiError.message
    errorRequestId.value = apiError.requestId
    if (apiError.code === 'invalid_credentials') {
      await nextTick()
      passwordInput.value?.focus()
      passwordInput.value?.select()
    }
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  void nextTick(() => emailInput.value?.focus())
})
</script>

<template>
  <div class="login">
    <section class="login-visual" aria-label="综合命理与占星平台运营管理后台">
      <div class="login-visual__brand">
        <span class="login-mark" aria-hidden="true">命</span>
        <div class="login-visual__brand-copy">
          <p class="login-visual__brand-name">综合命理与占星平台</p>
          <p class="login-visual__brand-sub">OPERATIONS ADMINISTRATION</p>
        </div>
      </div>

      <div class="login-visual__copy">
        <p class="login-visual__kicker">管理员入口 · ADMIN ACCESS</p>
        <p class="login-visual__headline">运营管理后台</p>
        <p class="login-visual__lede">
          用户、角色、任务与审计的统一运营入口。<br />
          以受控权限处理平台日常管理事务，关键操作全程留痕。
        </p>
        <ul class="login-visual__points">
          <li>
            <ShieldCheck :size="18" aria-hidden="true" />
            <div>
              <strong>独立管理员会话</strong>
              <span>与用户端登录状态隔离，专属 Cookie 仅限后台访问。</span>
            </div>
          </li>
          <li>
            <KeyRound :size="18" aria-hidden="true" />
            <div>
              <strong>角色权限与服务端校验</strong>
              <span>前端按权限收敛入口，敏感操作由服务端强制复核。</span>
            </div>
          </li>
          <li>
            <ScrollText :size="18" aria-hidden="true" />
            <div>
              <strong>完整操作留痕</strong>
              <span>登录、授权与任务提交均记录请求编号，便于追溯。</span>
            </div>
          </li>
        </ul>
      </div>

      <div class="login-visual__footer">
        <span class="login-visual__status">
          <span class="login-visual__status-dot" aria-hidden="true"></span>
          内部运营系统 · 仅限授权管理员
        </span>
        <span>R0 FOUNDATION</span>
      </div>

      <svg class="login-chart" viewBox="0 0 560 560" fill="none" aria-hidden="true">
        <g stroke="#8dd9cf" stroke-width="1" opacity="0.55">
          <circle cx="330" cy="310" r="214" />
          <circle cx="330" cy="310" r="168" stroke-dasharray="2 8" />
          <circle cx="330" cy="310" r="96" />
          <ellipse cx="330" cy="310" rx="250" ry="105" transform="rotate(-28 330 310)" />
          <ellipse cx="330" cy="310" rx="250" ry="105" transform="rotate(32 330 310)" />
          <path d="M330 60V560M80 310H580" opacity="0.35" />
        </g>
        <g stroke="#8dd9cf" stroke-width="0.9" opacity="0.45">
          <path d="M214 142L472 202L510 402L146 398Z" />
          <path d="M330 96L214 142M306 96L472 202" />
        </g>
        <g fill="#9de3da">
          <circle cx="330" cy="310" r="4" />
          <circle cx="214" cy="142" r="2.4" opacity="0.85" />
          <circle cx="472" cy="202" r="2.8" opacity="0.9" />
          <circle cx="510" cy="402" r="2.1" opacity="0.75" />
          <circle cx="146" cy="398" r="2.5" opacity="0.8" />
          <circle cx="306" cy="96" r="1.9" opacity="0.8" />
        </g>
      </svg>
    </section>

    <main class="login-main">
      <div class="login-form">
        <span class="login-form__badge">
          <ShieldCheck :size="14" aria-hidden="true" />
          管理员入口 · 仅限管理角色
        </span>
        <h1 class="login-form__title">登录管理后台</h1>
        <p class="login-form__lede">
          请使用具备管理角色的账号登录。普通用户账号无法访问此入口，也不能使用用户端会话登录。
        </p>

        <div
          v-if="notice"
          class="alert login-form__notice"
          :class="notice.tone === 'warning' ? 'alert--warning' : 'alert--info'"
          role="status"
        >
          <component :is="noticeIcon" :size="17" aria-hidden="true" />
          <div class="alert__body">{{ notice.message }}</div>
        </div>

        <div v-if="errorMessage !== ''" class="alert alert--danger login-form__notice" role="alert">
          <ShieldAlert :size="17" aria-hidden="true" />
          <div class="alert__body">
            <p class="alert__title">无法登录</p>
            <p>{{ errorMessage }}</p>
            <p v-if="errorRequestId !== ''" class="alert__meta">请求编号：{{ errorRequestId }}</p>
          </div>
        </div>

        <form class="login-form__form" novalidate @submit.prevent="handleSubmit">
          <div class="field">
            <label class="field__label" for="admin-email">管理员邮箱</label>
            <div class="field__control">
              <Mail :size="16" class="field__icon" aria-hidden="true" />
              <input
                id="admin-email"
                ref="emailInput"
                v-model="email"
                class="input input--with-icon"
                :class="{ 'input--invalid': emailError !== '' }"
                type="email"
                name="email"
                inputmode="email"
                autocomplete="username"
                autocapitalize="none"
                spellcheck="false"
                placeholder="admin@example.com"
                :aria-invalid="emailError !== ''"
                :aria-describedby="emailError !== '' ? 'admin-email-error' : undefined"
                data-testid="login-email"
                @input="emailError = ''; clearServerError()"
              />
            </div>
            <p v-if="emailError !== ''" id="admin-email-error" class="field__error" role="alert">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ emailError }}
            </p>
          </div>

          <div class="field">
            <div class="field__label-row">
              <label class="field__label" for="admin-password">登录密码</label>
              <span class="field__hint">仅限管理员账号</span>
            </div>
            <div class="field__control">
              <LockKeyhole :size="16" class="field__icon" aria-hidden="true" />
              <input
                id="admin-password"
                ref="passwordInput"
                v-model="password"
                class="input input--with-icon input--with-action"
                :class="{ 'input--invalid': passwordError !== '' }"
                :type="showPassword ? 'text' : 'password'"
                name="password"
                autocomplete="current-password"
                placeholder="输入登录密码"
                :aria-invalid="passwordError !== ''"
                :aria-describedby="passwordError !== '' ? 'admin-password-error' : undefined"
                data-testid="login-password"
                @input="passwordError = ''; clearServerError()"
              />
              <button
                type="button"
                class="field__action"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                :aria-pressed="showPassword"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" :size="16" aria-hidden="true" />
                <Eye v-else :size="16" aria-hidden="true" />
              </button>
            </div>
            <p v-if="passwordError !== ''" id="admin-password-error" class="field__error" role="alert">
              <CircleAlert :size="13" aria-hidden="true" />
              {{ passwordError }}
            </p>
          </div>

          <button
            type="submit"
            class="btn btn--primary btn--lg login-form__submit"
            :disabled="submitting"
            data-testid="login-submit"
          >
            <LoaderCircle v-if="submitting" :size="17" class="spin" aria-hidden="true" />
            {{ submitting ? '正在验证管理员身份…' : '登录管理后台' }}
            <ArrowRight v-if="!submitting" :size="17" aria-hidden="true" />
          </button>
        </form>

        <div class="login-form__security">
          <ShieldCheck :size="15" aria-hidden="true" />
          <p>会话凭证仅保存在 HttpOnly Cookie 中，页面脚本无法读取；登录与操作全程记录审计日志。</p>
        </div>
        <p class="login-form__foot">内部运营系统 · 仅限授权管理员使用 · 操作全程留痕</p>
      </div>
    </main>
  </div>
</template>

<style scoped>
.login {
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(0, 0.92fr);
  min-height: 100vh;
  background: #f3f6f8;
}

.login-visual {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 40px;
  min-height: 100vh;
  padding: 40px 48px 32px 56px;
  overflow: hidden;
  color: #e8f1f6;
  background:
    radial-gradient(1000px 560px at 82% 18%, rgba(85, 184, 170, 0.16), transparent 62%),
    radial-gradient(760px 520px at 0% 100%, rgba(38, 82, 120, 0.42), transparent 60%),
    linear-gradient(155deg, #122a40 0%, #0d2033 46%, #091725 100%);
}

.login-visual::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.028) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.028) 1px, transparent 1px);
  background-size: 44px 44px;
  -webkit-mask-image: linear-gradient(140deg, rgba(0, 0, 0, 0.75), transparent 68%);
  mask-image: linear-gradient(140deg, rgba(0, 0, 0, 0.75), transparent 68%);
}

.login-visual__brand,
.login-visual__copy,
.login-visual__footer {
  position: relative;
  z-index: 1;
}

.login-visual__brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.login-mark {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 42px;
  height: 42px;
  color: #ffffff;
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 700;
  background: linear-gradient(150deg, #2f9c8e, #1a6b62);
  border: 1px solid rgba(190, 235, 228, 0.4);
  border-radius: 6px;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.2);
}

.login-visual__brand-name {
  color: #f2f7fa;
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.login-visual__brand-sub {
  margin-top: 3px;
  color: #8ea6b9;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.16em;
}

.login-visual__copy {
  max-width: 520px;
  padding: 8px 0 20px;
}

.login-visual__kicker {
  color: #8dd9cf;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.22em;
}

.login-visual__headline {
  margin-top: 14px;
  color: #f5fafc;
  font-family: var(--font-serif);
  font-size: clamp(40px, 4.2vw, 58px);
  font-weight: 700;
  line-height: 1.16;
  letter-spacing: 0.04em;
  text-shadow: 0 2px 24px rgba(4, 14, 24, 0.4);
}

.login-visual__lede {
  margin-top: 18px;
  color: #b6c8d6;
  font-size: 14px;
  line-height: 1.9;
}

.login-visual__points {
  display: flex;
  flex-direction: column;
  gap: 15px;
  padding: 0;
  margin: 30px 0 0;
  list-style: none;
}

.login-visual__points li {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  color: #86d3c8;
}

.login-visual__points li > :deep(svg) {
  flex: 0 0 auto;
  margin-top: 2px;
}

.login-visual__points strong {
  display: block;
  color: #edf5f9;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.5;
}

.login-visual__points span {
  display: block;
  margin-top: 2px;
  color: #9fb6c7;
  font-size: 12px;
  line-height: 1.65;
}

.login-visual__footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: #7d97ab;
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.08em;
}

.login-visual__status {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.login-visual__status-dot {
  width: 6px;
  height: 6px;
  background: #55b8aa;
  border-radius: 50%;
  box-shadow: 0 0 0 3px rgba(85, 184, 170, 0.16);
}

.login-chart {
  position: absolute;
  right: -150px;
  bottom: -150px;
  z-index: 0;
  width: 640px;
  height: 640px;
  opacity: 0.62;
  pointer-events: none;
}

.login-main {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 40px;
  background:
    radial-gradient(720px 420px at 100% 0%, rgba(85, 184, 170, 0.07), transparent 70%),
    #f3f6f8;
}

.login-form {
  width: 100%;
  max-width: 400px;
}

.login-form__badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  color: #1f6f66;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
  background: #e9f6f3;
  border: 1px solid #c9e9e3;
  border-radius: 4px;
}

.login-form__title {
  margin-top: 16px;
  color: #0f2134;
  font-size: 28px;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: -0.01em;
}

.login-form__lede {
  margin-top: 9px;
  color: #5f7385;
  font-size: 13px;
  line-height: 1.8;
}

.login-form__notice {
  margin-top: 16px;
}

.login-form__form {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 22px;
}

.login-form__submit {
  width: 100%;
  margin-top: 6px;
}

.login-form__security {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  margin-top: 22px;
  color: #667a8c;
  font-size: 11.5px;
  line-height: 1.65;
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid #e1e8ee;
  border-radius: 5px;
}

.login-form__security :deep(svg) {
  flex: 0 0 auto;
  margin-top: 2px;
  color: #2a8a7f;
}

.login-form__foot {
  margin-top: 16px;
  color: #8a9aa8;
  font-size: 11px;
  letter-spacing: 0.04em;
  text-align: center;
}

@media (max-width: 980px) {
  .login {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
  }

  .login-visual {
    min-height: 0;
    padding: 20px 24px;
    gap: 0;
  }

  .login-visual__copy,
  .login-visual__footer,
  .login-chart {
    display: none;
  }

  .login-main {
    align-items: flex-start;
    padding: 32px 24px 48px;
  }

  .login-form {
    max-width: 440px;
    margin: 0 auto;
  }
}

@media (max-width: 480px) {
  .login-visual {
    padding: 16px;
  }

  .login-mark {
    width: 36px;
    height: 36px;
    font-size: 18px;
  }

  .login-main {
    padding: 24px 16px 36px;
  }

  .login-form__title {
    font-size: 24px;
  }
}
</style>
