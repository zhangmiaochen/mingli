import type { AuthSession, Role, SampleCalculation, SessionUser } from '@mingli/contracts'

export const TEST_CSRF_TOKEN = 'csrf-token-for-tests'

export function makeRole(overrides: Partial<Role> = {}): Role {
  return {
    code: 'user',
    name: '普通用户',
    scope: 'user',
    description: '管理个人档案并使用用户端功能',
    ...overrides,
  }
}

export function makeUser(overrides: Partial<SessionUser> = {}): SessionUser {
  return {
    id: 'usr_test_01j9x7k3m5n8p2q4r6s8t0',
    email: 'root@example.test',
    displayName: '测试管理员',
    status: 'active',
    createdAt: '2026-12-01T02:30:00Z',
    roles: [makeRole({ code: 'super_admin', name: '超级管理员', scope: 'admin', description: '管理全部后台功能' })],
    permissions: ['admin.dashboard.read'],
    ...overrides,
  }
}

export function makeSession(overrides: Partial<AuthSession> = {}): AuthSession {
  return {
    user: overrides.user ?? makeUser(),
    csrfToken: overrides.csrfToken ?? TEST_CSRF_TOKEN,
  }
}

export function makeSample(overrides: Partial<SampleCalculation> = {}): SampleCalculation {
  return {
    id: 'sample_01j9x7k3m5n8p2q4r6s8t0',
    userId: 'usr_test_01j9x7k3m5n8p2q4r6s8t0',
    input: { value: 42, note: 'R0 工程验证样例' },
    output: {
      result: 133,
      formula: 'result = value * 3 + 7',
      algorithmVersion: '0.1.0',
      ruleVersion: '1.0.0',
      inputDigest: '0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef',
    },
    algorithmVersion: '0.1.0',
    ruleVersion: '1.0.0',
    createdAt: '2026-12-30T06:30:00Z',
    ...overrides,
  }
}
