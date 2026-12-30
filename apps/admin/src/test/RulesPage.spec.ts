import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import type {
  AlgorithmVersion,
  Role,
  RuleImpact,
  RuleVersion,
  SessionUser,
  ValidationCategory,
  ValidationRun,
} from '@mingli/contracts'
import { adminPermissions } from '@mingli/contracts'

vi.mock('../api/rules', () => ({
  RULE_PAGE_SIZE: 20,
  VALIDATION_RUN_PAGE_SIZE: 20,
  rulesApi: {
    algorithms: vi.fn(),
    rules: vi.fn(),
    createRule: vi.fn(),
    rule: vi.fn(),
    versions: vi.fn(),
    updateRule: vi.fn(),
    submitRule: vi.fn(),
    reviewRule: vi.fn(),
    rollbackRule: vi.fn(),
    retireRule: vi.fn(),
    impact: vi.fn(),
    validations: vi.fn(),
    validationRuns: vi.fn(),
    runValidation: vi.fn(),
  },
}))

import { ApiError } from '../api/client'
import { rulesApi } from '../api/rules'
import { compareRuleSemver, diffRuleVersions, previousRuleVersion } from '../lib/ruleDiff'
import RulesPage from '../pages/RulesPage.vue'
import { authState } from '../stores/auth'
import { toasts } from '../stores/toast'

// Unmount even when an assertion fails; leftover wrappers would react to the next test's
// shared authState and remount panels (issuing stray API calls).
enableAutoUnmount(afterEach)

const adminRole: Role = {
  code: 'super_admin',
  name: '超级管理员',
  scope: 'admin',
  description: '管理全部后台功能',
}

const algorithms: AlgorithmVersion[] = [
  {
    code: 'calendar',
    module: 'calendar',
    version: '0.1.0',
    name: '历法基础',
    description: '合成测试历法算法',
    sourceRef: 'pkg/core/calendar',
    dependency: 'github.com/6tail/lunar-go@v1.4.9',
    ruleKey: 'calendar.baseline',
    status: 'published',
    parametersConsumed: false,
  },
  {
    code: 'sample',
    module: 'sample',
    version: '0.1.0',
    name: '工程验证样例',
    description: '合成测试工程算法',
    sourceRef: 'pkg/core/samplecalc',
    dependency: 'Formula',
    ruleKey: 'sample.formula',
    status: 'published',
    parametersConsumed: false,
  },
]

const ruleDraft: RuleVersion = {
  id: 'rule-draft-1',
  ruleKey: 'sample.formula',
  name: '工程验证样例公式',
  module: 'sample',
  version: '1.0.1',
  algorithmVersion: '0.1.0',
  scope: 'sample',
  description: '合成测试规则',
  params: { multiplier: 2 },
  dataRefs: ['sample'],
  affectedFields: ['sample.result'],
  status: 'draft',
  changeNote: '合成测试草稿',
  basedOnId: null,
  createdBy: 'admin-1',
  createdByEmail: 'root@example.test',
  createdAt: '2026-12-30T04:00:00Z',
  updatedAt: '2026-12-30T04:00:00Z',
}

const ruleInReview: RuleVersion = {
  ...ruleDraft,
  id: 'rule-in-review',
  version: '1.0.2',
  status: 'in_review',
  submittedBy: 'admin-1',
  submittedByEmail: 'root@example.test',
  submittedAt: '2026-12-30T05:00:00Z',
}

const rulePublished: RuleVersion = {
  ...ruleDraft,
  id: 'rule-published',
  version: '1.0.3',
  status: 'published',
  publishedBy: 'admin-2',
  publishedByEmail: 'reviewer@example.test',
  publishedAt: '2026-12-30T05:10:00Z',
  submittedAt: '2026-12-30T05:00:00Z',
}

const passedRun: ValidationRun = {
  id: 'run-1',
  category: 'sample',
  algorithmVersion: '0.1.0',
  status: 'passed',
  total: 3,
  passed: 3,
  failed: 0,
  durationMs: 12,
  results: [
    { caseId: 'value-0', name: 'value=0 → 7', passed: true, expected: { result: 7 }, actual: { result: 7 }, differences: [] },
    { caseId: 'value-42', name: 'value=42 → 133', passed: true, expected: { result: 133 }, actual: { result: 133 }, differences: [] },
    { caseId: 'value--3', name: 'value=-3 → -2', passed: true, expected: { result: -2 }, actual: { result: -2 }, differences: [] },
  ],
  runBy: 'admin-1',
  runByEmail: 'root@example.test',
  createdAt: '2026-12-30T05:05:00Z',
}

const failedRun: ValidationRun = {
  ...passedRun,
  id: 'run-failed',
  status: 'failed',
  total: 2,
  passed: 1,
  failed: 1,
  results: [
    { caseId: 'value-0', name: 'value=0 → 7', passed: true, expected: { result: 7 }, actual: { result: 7 }, differences: [] },
    {
      caseId: 'value-42',
      name: 'value=42 → 133',
      passed: false,
      expected: { result: 133 },
      actual: { result: 5 },
      differences: ['result: expected 133, got 5'],
    },
  ],
  createdAt: '2026-12-30T05:03:00Z',
}

const calendarRun: ValidationRun = {
  id: 'run-calendar',
  category: 'calendar',
  algorithmVersion: '0.1.0',
  status: 'passed',
  total: 2,
  passed: 2,
  failed: 0,
  durationMs: 8,
  results: [
    {
      caseId: 'exact-date',
      name: '2024-02-10 08:30 Asia/Shanghai → 农历 2024/1/1',
      passed: true,
      expected: { lunar: '2024/1/1', yearGanZhi: '甲辰' },
      actual: { lunar: '2024/1/1', yearGanZhi: '甲辰' },
      differences: [],
    },
    {
      caseId: 'lichun',
      name: '2024 立春 UTC',
      passed: true,
      expected: { utc: '2024-02-04T08:27:07Z' },
      actual: { utc: '2024-02-04T08:27:07Z' },
      differences: [],
    },
  ],
  runBy: 'admin-1',
  runByEmail: 'root@example.test',
  createdAt: '2026-12-30T05:20:00Z',
}

const validationCategories: ValidationCategory[] = [
  { category: 'calendar', name: '历法计算', status: 'available', available: true, description: '历法黄金样例', algorithmVersion: '0.1.0', latestRun: passedRun },
  { category: 'sample', name: '工程验证样例', status: 'available', available: true, description: '工程验证黄金样例', algorithmVersion: '0.1.0', latestRun: failedRun },
  { category: 'bazi', name: '八字排盘', status: 'planned', available: false, description: '后续引擎阶段实现', latestRun: null },
  { category: 'ziwei', name: '紫微斗数', status: 'planned', available: false, description: '后续引擎阶段实现', latestRun: null },
]

const impact: RuleImpact = {
  ruleId: 'rule-in-review',
  ruleKey: 'sample.formula',
  version: '1.0.2',
  module: 'sample',
  status: 'in_review',
  affectedFields: ['sample.result'],
  dataRefs: ['sample'],
  autoRecompute: false,
  note: '历史结果只读，重算须新建记录；当前不会自动重算。',
  currentPublished: {
    id: 'rule-published',
    ruleKey: 'sample.formula',
    version: '1.0.1',
    status: 'published',
    publishedAt: '2026-12-30T05:10:00Z',
  },
  history: {
    versionTracked: true,
    recordCount: 5,
    versionReferences: 2,
    ruleKeyReferences: 4,
    note: '统计来自 sample_calculations（synthetic 测试数据）。',
  },
  affectedProfileFields: [],
}

function signIn(permissions: string[]): void {
  const user: SessionUser = {
    id: 'admin-1',
    email: 'root@example.test',
    displayName: '系统管理员',
    status: 'active',
    createdAt: '2026-12-30T05:00:00Z',
    roles: [adminRole],
    permissions,
  }
  authState.status = 'authenticated'
  authState.user = user
  authState.notice = null
  authState.restoreError = ''
}

function mountPage(): VueWrapper {
  return mount(RulesPage, { global: { stubs: { teleport: true } } })
}

async function settle(): Promise<void> {
  await flushPromises()
  await flushPromises()
}

function resetMocks(): void {
  for (const fn of Object.values(rulesApi)) {
    if (typeof fn === 'function' && 'mockReset' in fn) vi.mocked(fn).mockReset()
  }
  toasts.splice(0)
}

beforeEach(() => {
  signIn([adminPermissions.rulesRead, adminPermissions.rulesManage])
  resetMocks()
  vi.mocked(rulesApi.algorithms).mockResolvedValue(algorithms)
  vi.mocked(rulesApi.rules).mockResolvedValue({ items: [ruleDraft], total: 1 })
  vi.mocked(rulesApi.versions).mockResolvedValue([ruleDraft])
  vi.mocked(rulesApi.validations).mockResolvedValue(validationCategories)
  vi.mocked(rulesApi.validationRuns).mockResolvedValue({ items: [], total: 0 })
})

afterEach(() => {
  authState.status = 'checking'
  authState.user = null
  toasts.splice(0)
  document.body.innerHTML = ''
})

describe('RulesPage · list, detail & impact', () => {
  it('lists rule versions and shows impact analysis read-only for reviewers', async () => {
    signIn([adminPermissions.rulesRead])
    vi.mocked(rulesApi.rules).mockResolvedValue({ items: [ruleInReview], total: 1 })
    vi.mocked(rulesApi.rule).mockResolvedValue(ruleInReview)
    vi.mocked(rulesApi.validationRuns).mockResolvedValue({ items: [passedRun], total: 1 })
    vi.mocked(rulesApi.impact).mockResolvedValue(impact)

    const wrapper = mountPage()
    await settle()

    expect(rulesApi.algorithms).toHaveBeenCalledTimes(1)
    expect(rulesApi.rules).toHaveBeenCalledTimes(1)
    const table = wrapper.get('[data-testid="rules-table"]').text()
    expect(table).toContain('sample.formula')
    expect(table).toContain('工程验证样例公式')
    expect(table).toContain('待审核')
    expect(table).toContain('v1.0.2')
    expect(wrapper.get('[data-testid="rules-runtime-note"]').text()).toContain('R1 运行边界')
    expect(wrapper.get('[data-testid="rules-runtime-note"]').text()).toContain('不会改变当前计算结果')

    // Read-only accounts get no write entry points.
    expect(wrapper.text()).toContain('仅可查看规则版本')
    expect(wrapper.find('[data-testid="rule-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-edit-rule-in-review"]').exists()).toBe(false)

    await wrapper.get('[data-testid="rule-detail-rule-in-review"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="rule-detail"]').text()).toContain('sample.formula')
    expect(wrapper.get('[data-testid="rule-params-not-consumed"]').text()).toContain('尚未读取上述参数')
    expect(wrapper.find('[data-testid="rule-edit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-submit"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-run-validation"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-approve"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-reject"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="retire-open"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rollback-open"]').exists()).toBe(false)

    // Impact analysis is available to read-only roles.
    await wrapper.get('[data-testid="rule-impact-toggle"]').trigger('click')
    await settle()
    expect(rulesApi.impact).toHaveBeenCalledWith('rule-in-review')
    const impactPanel = wrapper.get('[data-testid="impact-panel"]').text()
    expect(impactPanel).toContain('历史结果只读，不自动重算')
    expect(impactPanel).toContain('false（不自动重算）')
    expect(impactPanel).toContain('v1.0.1')
    expect(impactPanel).toContain('本版本引用')
    expect(impactPanel).toContain('2 条')
    expect(impactPanel).toContain('同 ruleKey 全部版本引用')
    expect(impactPanel).toContain('4 条')
    expect(impactPanel).toContain('记录总数')
    expect(impactPanel).toContain('5 条')
    expect(impactPanel).toContain('sample_calculations')
    expect(impactPanel).toContain('按规则版本追踪')

    // Validation results are readable from the validation tab.
    await wrapper.get('.slideover__close').trigger('click')
    await settle()
    await wrapper.get('[data-testid="rules-tab-validations"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="algorithms-list"]').text()).toContain('github.com/6tail/lunar-go@v1.4.9')
    expect(wrapper.get('[data-testid="algorithms-list"]').text()).toContain('Formula')
    expect(wrapper.get('[data-testid="validation-runtime-note"]').text()).toContain('尚未参与计算')
    expect(wrapper.get('[data-testid="validation-categories"]').text()).toContain('规划中')
    expect(wrapper.find('[data-testid="run-submit"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('运行验证需要 admin.rules.manage')
    expect(wrapper.get('[data-testid="runs-table"]').text()).toContain('sample')
    await wrapper.get('[data-testid="run-detail-run-1"]').trigger('click')
    await settle()
    const result = wrapper.get('[data-testid="run-result"]').text()
    expect(result).toContain('value=42 → 133')
    expect(result).toContain('{"result":133}')
    expect(result).toContain('通过')

    wrapper.unmount()
  })

  it('hides the R1 boundary notices when engines report consumed params', async () => {
    vi.mocked(rulesApi.algorithms).mockResolvedValue(
      algorithms.map((algorithm) => ({ ...algorithm, parametersConsumed: true })),
    )
    vi.mocked(rulesApi.rules).mockResolvedValue({ items: [ruleInReview], total: 1 })
    vi.mocked(rulesApi.rule).mockResolvedValue(ruleInReview)
    vi.mocked(rulesApi.validationRuns).mockResolvedValue({ items: [passedRun], total: 1 })

    const wrapper = mountPage()
    await settle()
    expect(wrapper.find('[data-testid="rules-runtime-note"]').exists()).toBe(false)

    await wrapper.get('[data-testid="rule-detail-rule-in-review"]').trigger('click')
    await settle()
    expect(wrapper.find('[data-testid="rule-params-not-consumed"]').exists()).toBe(false)

    await wrapper.get('.slideover__close').trigger('click')
    await settle()
    await wrapper.get('[data-testid="rules-tab-validations"]').trigger('click')
    await settle()
    expect(wrapper.find('[data-testid="validation-runtime-note"]').exists()).toBe(false)

    wrapper.unmount()
  })

  it('shows the no-permission state without calling any rules API', async () => {
    signIn([])
    const wrapper = mountPage()
    await settle()

    expect(wrapper.text()).toContain('没有查看规则与验证的权限')
    expect(rulesApi.algorithms).not.toHaveBeenCalled()
    expect(rulesApi.rules).not.toHaveBeenCalled()

    wrapper.unmount()
  })
})

describe('RulesPage · version comparison', () => {
  it('orders semantic versions and selects the previous version of the same rule key', () => {
    expect(compareRuleSemver('1.0.0', '1.0.1')).toBeLessThan(0)
    expect(compareRuleSemver('1.0.9', '1.1.0')).toBeLessThan(0)
    expect(compareRuleSemver('2.0.0', '1.9.9')).toBeGreaterThan(0)
    expect(compareRuleSemver('1.0.4', '1.0.4')).toBe(0)
    expect(previousRuleVersion(ruleDraft, [ruleDraft, ruleInReview])).toBeNull()
    expect(previousRuleVersion(ruleInReview, [ruleInReview, ruleDraft])?.id).toBe('rule-draft-1')
    const otherKey: RuleVersion = { ...ruleDraft, id: 'rule-other-key', ruleKey: 'other.formula', version: '1.0.2' }
    expect(previousRuleVersion(rulePublished, [ruleDraft, otherKey, ruleInReview, rulePublished])?.id).toBe('rule-in-review')
  })

  it('diffs parameters structurally and reports only governance metadata changes', () => {
    const previous: RuleVersion = {
      ...ruleDraft,
      id: 'rule-previous',
      version: '1.0.0',
      name: '旧版规则',
      params: { multiplier: 1, legacy: { b: 2, a: 1 } },
      affectedFields: ['result'],
      status: 'retired',
      changeNote: '旧版本备注',
    }
    const current: RuleVersion = {
      ...ruleDraft,
      params: { multiplier: 2, legacy: { a: 1, b: 2 } },
      changeNote: '新版本备注',
    }
    const diff = diffRuleVersions(current, previous)
    expect(diff.paramChanges).toContainEqual({ field: 'multiplier', kind: 'changed', before: 1, after: 2 })
    // Nested object key order is not a semantic parameter change.
    expect(diff.paramChanges.some((change) => change.field === 'legacy')).toBe(false)
    expect(diff.metaChanges).toContainEqual({
      field: 'name',
      kind: 'changed',
      before: '旧版规则',
      after: '工程验证样例公式',
    })
    expect(diff.metaChanges).toContainEqual({
      field: 'affectedFields',
      kind: 'changed',
      before: ['result'],
      after: ['sample.result'],
    })
    expect(
      diff.metaChanges.some((change) => ['version', 'status', 'changeNote'].includes(change.field)),
    ).toBe(false)
    const same = diffRuleVersions(ruleDraft, {
      ...ruleDraft,
      id: 'rule-same',
      version: '1.0.0',
      status: 'retired',
      changeNote: '仅备注不同',
    })
    expect(same.paramChanges).toEqual([])
    expect(same.metaChanges).toEqual([])
  })

  it('shows parameter and governance changes against the previous semantic version', async () => {
    const previous: RuleVersion = {
      ...ruleDraft,
      id: 'rule-previous',
      version: '1.0.0',
      name: '旧版规则',
      params: { multiplier: 1, legacy: true },
      affectedFields: ['result'],
      status: 'retired',
    }
    vi.mocked(rulesApi.rules).mockResolvedValue({ items: [ruleInReview], total: 1 })
    vi.mocked(rulesApi.rule).mockResolvedValue(ruleInReview)
    vi.mocked(rulesApi.versions).mockResolvedValue([previous, ruleInReview])

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="rule-detail-rule-in-review"]').trigger('click')
    await settle()

    expect(rulesApi.versions).toHaveBeenCalledWith('rule-in-review')
    expect(wrapper.get('[data-testid="rule-version-diff-previous"]').text()).toContain('上一版本 v1.0.0')
    const paramDiff = wrapper.get('[data-testid="rule-param-diff"]').text()
    expect(paramDiff).toContain('multiplier')
    expect(paramDiff).toContain('修改')
    expect(paramDiff).toContain('legacy')
    expect(paramDiff).toContain('移除')
    const metaDiff = wrapper.get('[data-testid="rule-meta-diff"]').text()
    expect(metaDiff).toContain('名称')
    expect(metaDiff).toContain('旧版规则')
    expect(metaDiff).toContain('影响字段')
  })

  it('keeps the rule usable when version history fails and retries the comparison', async () => {
    vi.mocked(rulesApi.rules).mockResolvedValue({ items: [ruleInReview], total: 1 })
    vi.mocked(rulesApi.rule).mockResolvedValue(ruleInReview)
    vi.mocked(rulesApi.versions)
      .mockRejectedValueOnce(
        new ApiError({ status: 500, code: 'internal_error', message: '历史版本加载失败（测试）', requestId: 'req-diff' }),
      )
      .mockResolvedValueOnce([ruleDraft, ruleInReview])

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="rule-detail-rule-in-review"]').trigger('click')
    await settle()

    expect(wrapper.get('[data-testid="rule-version-diff-error"]').text()).toContain('历史版本加载失败（测试）')
    expect(wrapper.get('[data-testid="rule-params-view"]').text()).toContain('multiplier')
    expect(wrapper.find('[data-testid="rule-version-diff-previous"]').exists()).toBe(false)

    await wrapper.get('[data-testid="rule-version-diff-retry"]').trigger('click')
    await settle()
    expect(rulesApi.versions).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="rule-version-diff-previous"]').text()).toContain('上一版本 v1.0.1')
    expect(wrapper.find('[data-testid="rule-version-diff-error"]').exists()).toBe(false)
  })
})

describe('RulesPage · draft creation & approval gate', () => {
  it('validates params as a JSON object and creates a draft', async () => {
    const created: RuleVersion = {
      ...ruleDraft,
      id: 'rule-new',
      ruleKey: 'sample.formula',
      name: '新公式规则',
      version: '2.0.0',
      params: { multiplier: 3 },
      dataRefs: ['sample', 'hanzi'],
      affectedFields: ['sample.result'],
      changeNote: '合成测试新增草稿',
    }
    vi.mocked(rulesApi.createRule).mockResolvedValue(created)
    vi.mocked(rulesApi.rules)
      .mockResolvedValueOnce({ items: [ruleDraft], total: 1 })
      .mockResolvedValue({ items: [ruleDraft, created], total: 2 })

    const wrapper = mountPage()
    await settle()

    await wrapper.get('[data-testid="rule-create"]').trigger('click')
    await settle()
    expect(wrapper.text()).toContain('新建规则草稿')

    await wrapper.get('[data-testid="rule-ruleKey"]').setValue('sample.formula')
    await wrapper.get('[data-testid="rule-name"]').setValue('新公式规则')
    await wrapper.get('[data-testid="rule-module"]').setValue('sample')
    await wrapper.get('[data-testid="rule-version"]').setValue('2.0.0')
    await wrapper.get('[data-testid="rule-scope"]').setValue('sample')
    await wrapper.get('[data-testid="rule-params"]').setValue('[]')

    await wrapper.get('[data-testid="rule-save"]').trigger('click')
    await settle()

    expect(rulesApi.createRule).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="rule-params-error"]').text()).toContain('JSON 对象')

    await wrapper
      .get('[data-testid="rule-params"]')
      .setValue('{"multiplier": 3, "note": "synthetic"}')
    await wrapper.get('[data-testid="rule-dataRefs"]').setValue('sample, hanzi')
    await wrapper.get('[data-testid="rule-affectedFields"]').setValue('sample.result')
    await wrapper.get('[data-testid="rule-changeNote"]').setValue('合成测试新增草稿')
    await wrapper.get('[data-testid="rule-description"]').setValue('合成测试规则说明')
    await wrapper.get('[data-testid="rule-save"]').trigger('click')
    await settle()

    expect(rulesApi.createRule).toHaveBeenCalledTimes(1)
    expect(vi.mocked(rulesApi.createRule).mock.calls[0]?.[0]).toEqual({
      ruleKey: 'sample.formula',
      name: '新公式规则',
      module: 'sample',
      version: '2.0.0',
      algorithmVersion: '0.1.0',
      scope: 'sample',
      description: '合成测试规则说明',
      params: { multiplier: 3, note: 'synthetic' },
      dataRefs: ['sample', 'hanzi'],
      affectedFields: ['sample.result'],
      changeNote: '合成测试新增草稿',
    })
    expect(rulesApi.rules).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="rules-table"]').text()).toContain('新公式规则')
    expect(toasts.some((toast) => toast.title === '规则草稿已创建')).toBe(true)

    wrapper.unmount()
  })

  it('runs validation (fail then pass), then approves only with a passing run and a note', async () => {
    vi.mocked(rulesApi.rules)
      .mockResolvedValueOnce({ items: [ruleInReview], total: 1 })
      .mockResolvedValue({ items: [rulePublished], total: 1 })
    vi.mocked(rulesApi.rule)
      .mockResolvedValueOnce(ruleInReview)
      .mockResolvedValue(rulePublished)
    vi.mocked(rulesApi.validationRuns)
      .mockResolvedValueOnce({ items: [], total: 0 })
      .mockResolvedValueOnce({ items: [failedRun], total: 1 })
      .mockResolvedValue({ items: [passedRun, failedRun], total: 2 })
    vi.mocked(rulesApi.runValidation)
      .mockResolvedValueOnce(failedRun)
      .mockResolvedValueOnce(passedRun)
    const validationRequired = new ApiError({
      status: 409,
      code: 'validation_required',
      message: '规则发布前必须完成算法验证',
      requestId: 'req-gate-409',
      details: {
        category: 'sample',
        algorithmVersion: '0.1.0',
        reason: 'stale',
        requiredStatus: 'passed',
        submittedAt: '2026-12-30T05:00:00Z',
        latestRunStatus: 'passed',
        message: '最新一次通过的验证早于本次提交时间',
      },
    })
    vi.mocked(rulesApi.reviewRule).mockRejectedValueOnce(validationRequired).mockResolvedValue(rulePublished)

    const wrapper = mountPage()
    await settle()

    await wrapper.get('[data-testid="rule-detail-rule-in-review"]').trigger('click')
    await settle()

    // Gate starts closed: no run yet.
    expect(wrapper.get('[data-testid="validation-gate"]').text()).toContain('尚未运行')
    expect(wrapper.get('[data-testid="rule-approve"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="approve-disabled-hint"]').text()).toContain('必须先运行并通过验证')
    expect(wrapper.get('[data-testid="self-review-hint"]').text()).toContain('审核人不能与创建人/提交人相同')

    // First run fails: approval stays blocked and failing cases show expected/actual differences.
    await wrapper.get('[data-testid="rule-run-validation"]').trigger('click')
    await settle()
    expect(vi.mocked(rulesApi.runValidation).mock.calls[0]?.[0]).toEqual({
      category: 'sample',
      algorithmVersion: '0.1.0',
    })
    expect(wrapper.get('[data-testid="validation-gate"]').text()).toContain('未通过')
    expect(wrapper.get('[data-testid="rule-approve"]').attributes('disabled')).toBeDefined()
    const failedCases = wrapper.get('[data-testid="validation-cases"]').text()
    expect(failedCases).toContain('失败')
    expect(failedCases).toContain('{"result":133}')
    expect(failedCases).toContain('{"result":5}')
    expect(failedCases).toContain('expected 133, got 5')

    // Second run passes: gate opens.
    await wrapper.get('[data-testid="rule-run-validation"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="validation-gate"]').text()).toContain('验证门禁已满足')
    expect(wrapper.get('[data-testid="rule-approve"]').attributes('disabled')).toBeUndefined()
    const passedCases = wrapper.get('[data-testid="validation-cases"]').text()
    expect(passedCases).toContain('value=42 → 133')
    expect(passedCases).toContain('{"result":133}')

    // Approval note is mandatory.
    await wrapper.get('[data-testid="rule-approve"]').trigger('click')
    await settle()
    expect(rulesApi.reviewRule).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="rule-review-note-error"]').text()).toContain('审核备注')

    await wrapper.get('[data-testid="rule-review-note"]').setValue('黄金样例通过，准予发布')
    await wrapper.get('[data-testid="rule-approve"]').trigger('click')
    await settle()
    expect(vi.mocked(rulesApi.reviewRule).mock.calls[0]).toEqual([
      'rule-in-review',
      { decision: 'approve', note: '黄金样例通过，准予发布' },
    ])
    // The backend still enforces the gate; its 409 validation_required details are surfaced.
    const errorBox = wrapper.get('[data-testid="rule-action-error"]').text()
    expect(errorBox).toContain('最新一次通过的验证早于本次提交时间')
    expect(errorBox).toContain('validation_required')
    expect(errorBox).toContain('req-gate-409')

    // A retry succeeds and the rule becomes published.
    await wrapper.get('[data-testid="rule-approve"]').trigger('click')
    await settle()
    expect(rulesApi.reviewRule).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="rule-detail"]').text()).toContain('已发布')
    expect(wrapper.find('[data-testid="retire-open"]').exists()).toBe(true)
    expect(toasts.some((toast) => toast.title === '审核已通过并发布')).toBe(true)

    wrapper.unmount()
  })
})

describe('RulesPage · retire, rollback & validation centre', () => {
  it('requires a note and confirmation to retire a published version', async () => {
    const retired: RuleVersion = {
      ...rulePublished,
      status: 'retired',
      retiredBy: 'admin-1',
      retiredByEmail: 'root@example.test',
      retiredAt: '2026-12-30T06:00:00Z',
      retireNote: '发现参数问题，停用处理',
    }
    vi.mocked(rulesApi.rules).mockResolvedValue({ items: [rulePublished], total: 1 })
    vi.mocked(rulesApi.rule).mockResolvedValueOnce(rulePublished).mockResolvedValue(retired)
    vi.mocked(rulesApi.retireRule).mockResolvedValue(retired)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="rule-detail-rule-published"]').trigger('click')
    await settle()

    await wrapper.get('[data-testid="retire-open"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="retire-confirm"]').trigger('click')
    await settle()
    expect(rulesApi.retireRule).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="retire-note-error"]').text()).toContain('停用备注')

    await wrapper.get('[data-testid="retire-note"]').setValue('发现参数问题，停用处理')
    await wrapper.get('[data-testid="retire-confirm"]').trigger('click')
    await settle()

    expect(rulesApi.retireRule).toHaveBeenCalledWith('rule-published', '发现参数问题，停用处理')
    expect(wrapper.get('[data-testid="rule-detail"]').text()).toContain('已停用')
    expect(wrapper.find('[data-testid="rollback-open"]').exists()).toBe(true)
    expect(toasts.some((toast) => toast.title === '规则已停用')).toBe(true)

    wrapper.unmount()
  })

  it('rolls back from a published version by drafting a new version that appears in the list', async () => {
    const rollbackDraft: RuleVersion = {
      ...rulePublished,
      id: 'rule-rollback-draft',
      version: '1.0.4',
      status: 'draft',
      basedOnId: 'rule-published',
      changeNote: '回滚自 sample.formula v1.0.3：回滚到上一版参数',
      submittedBy: undefined,
      submittedAt: undefined,
      publishedBy: undefined,
      publishedByEmail: undefined,
      publishedAt: undefined,
    }
    vi.mocked(rulesApi.rules)
      .mockResolvedValueOnce({ items: [rulePublished], total: 1 })
      .mockResolvedValue({ items: [rollbackDraft, rulePublished], total: 2 })
    vi.mocked(rulesApi.rule).mockResolvedValue(rulePublished)
    vi.mocked(rulesApi.rollbackRule).mockResolvedValue(rollbackDraft)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="rule-detail-rule-published"]').trigger('click')
    await settle()

    await wrapper.get('[data-testid="rollback-open"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="rollback-confirm"]').trigger('click')
    await settle()
    expect(rulesApi.rollbackRule).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="rollback-note-error"]').text()).toContain('回滚备注')

    await wrapper.get('[data-testid="rollback-note"]').setValue('回滚到上一版参数')
    await wrapper.get('[data-testid="rollback-confirm"]').trigger('click')
    await settle()

    expect(rulesApi.rollbackRule).toHaveBeenCalledWith('rule-published', '回滚到上一版参数')
    expect(rulesApi.rules).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-testid="rule-detail"]').exists()).toBe(false)
    const table = wrapper.get('[data-testid="rules-table"]').text()
    expect(table).toContain('v1.0.4')
    expect(table).toContain('草稿')
    expect(table).toContain('基于历史版本回滚起草')
    expect(toasts.some((toast) => toast.title === '已基于此版本创建回滚草稿')).toBe(true)

    wrapper.unmount()
  })

  it('lists validation categories and runs a validation from the validation centre', async () => {
    vi.mocked(rulesApi.validationRuns)
      .mockResolvedValueOnce({ items: [passedRun, failedRun], total: 2 })
      .mockResolvedValue({ items: [calendarRun, passedRun, failedRun], total: 3 })
    vi.mocked(rulesApi.runValidation).mockResolvedValue(calendarRun)

    const wrapper = mountPage()
    await settle()
    await wrapper.get('[data-testid="rules-tab-validations"]').trigger('click')
    await settle()

    const categories = wrapper.get('[data-testid="validation-categories"]').text()
    expect(categories).toContain('可运行')
    expect(categories).toContain('规划中')
    expect(categories).toContain('后续引擎阶段实现')
    expect(wrapper.get('[data-testid="algorithms-list"]').text()).toContain('历法基础')
    expect(wrapper.text()).toContain('只读 · 代码所有')

    // Selecting a failed run shows the per-case expected/actual difference.
    await wrapper.get('[data-testid="run-detail-run-failed"]').trigger('click')
    await settle()
    let result = wrapper.get('[data-testid="run-result"]').text()
    expect(result).toContain('未通过')
    expect(result).toContain('{"result":5}')
    expect(result).toContain('expected 133, got 5')

    // Running validation from the centre uses the selected category and algorithm version.
    expect((wrapper.get('[data-testid="run-category"]').element as HTMLSelectElement).value).toBe('calendar')
    await wrapper.get('form.run-form').trigger('submit')
    await settle()

    expect(rulesApi.runValidation).toHaveBeenCalledWith({ category: 'calendar', algorithmVersion: '0.1.0' })
    result = wrapper.get('[data-testid="run-result"]').text()
    expect(result).toContain('2024-02-10 08:30 Asia/Shanghai → 农历 2024/1/1')
    expect(result).toContain('甲辰')
    expect(result).toContain('2024-02-04T08:27:07Z')
    expect(toasts.some((toast) => toast.title === '验证通过')).toBe(true)
    expect(wrapper.get('[data-testid="runs-table"]').text()).toContain('calendar')

    wrapper.unmount()
  })
})
