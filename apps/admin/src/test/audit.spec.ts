import { describe, expect, it } from 'vitest'

import {
  auditActionLabel,
  auditDateRangeToIso,
  auditDetailsCount,
  auditFilterError,
  auditResourceLabel,
  auditResultMeta,
  buildAuditExportUrl,
  hasAuditActionLabel,
  stringifyAuditDetails,
} from '../lib/audit'

describe('audit action mapping', () => {
  it.each([
    ['identity.login_succeeded', '登录成功'],
    ['identity.login_failed', '登录失败'],
    ['identity.user_created', '创建用户'],
    ['identity.user_roles_updated', '更新用户角色'],
    ['identity.logout', '退出登录'],
    ['identity.bootstrap_admin_created', '初始化超级管理员'],
    ['profile.created', '创建人物档案'],
    ['profile.birth_info_created', '新增出生信息版本'],
    ['profile.shared', '分享人物档案'],
    ['source.created', '创建数据来源'],
    ['data.record.created', '创建资料记录'],
    ['data.record.reviewed', '审核资料记录'],
    ['data.import.rolled_back', '回滚导入批次'],
    ['rule.created', '创建规则草稿'],
    ['rule.published', '发布规则版本'],
    ['rule.rollback_drafted', '起草回滚版本'],
    ['validation.run', '运行规则验证'],
    ['user.data_exported', '导出本人数据'],
    ['system.task_enqueued', '提交后台任务'],
    ['sample_calculation.created', '创建工程记录'],
    ['audit.exported', '导出审计日志'],
  ])('maps %s to %s', (action, label) => {
    expect(auditActionLabel(action)).toBe(label)
    expect(hasAuditActionLabel(action)).toBe(true)
  })

  it('keeps unknown action codes verbatim for forward compatibility', () => {
    expect(auditActionLabel('identity.user_disabled')).toBe('identity.user_disabled')
    expect(hasAuditActionLabel('identity.user_disabled')).toBe(false)
    expect(hasAuditActionLabel('toString')).toBe(false)
  })
})

describe('audit result mapping', () => {
  it('maps success and failure results to labelled badge tones', () => {
    expect(auditResultMeta('success')).toEqual({ label: '成功', tone: 'success' })
    expect(auditResultMeta('failure')).toEqual({ label: '失败', tone: 'danger' })
    expect(auditResultMeta('denied')).toEqual({ label: '已拒绝', tone: 'warning' })
    expect(auditResultMeta('error')).toEqual({ label: '异常', tone: 'danger' })
  })

  it('shows unknown and empty results without losing information', () => {
    expect(auditResultMeta('partial')).toEqual({ label: 'partial', tone: 'neutral' })
    expect(auditResultMeta('')).toEqual({ label: '未知', tone: 'neutral' })
  })
})

describe('audit resource mapping', () => {
  it('maps resource types to Chinese labels', () => {
    expect(auditResourceLabel('session')).toBe('会话')
    expect(auditResourceLabel('user')).toBe('用户')
    expect(auditResourceLabel('background_task')).toBe('后台任务')
    expect(auditResourceLabel('sample_calculation')).toBe('工程记录')
    expect(auditResourceLabel('profile')).toBe('人物档案')
    expect(auditResourceLabel('reference_record')).toBe('资料记录')
    expect(auditResourceLabel('reference_import')).toBe('导入批次')
    expect(auditResourceLabel('data_source')).toBe('数据来源')
    expect(auditResourceLabel('rule_version')).toBe('规则版本')
    expect(auditResourceLabel('validation_run')).toBe('验证运行')
    expect(auditResourceLabel('audit_log')).toBe('审计日志')
  })

  it('falls back to raw types and a neutral label for empty values', () => {
    expect(auditResourceLabel('custom_resource')).toBe('custom_resource')
    expect(auditResourceLabel('')).toBe('未分类')
  })
})

describe('audit export URL', () => {
  it('serializes only applied non-empty filters with their API names', () => {
    expect(buildAuditExportUrl({})).toBe('/api/v1/admin/audit-logs/export')
    expect(
      buildAuditExportUrl({
        action: 'rule.',
        resourceType: 'rule_version',
        result: 'success',
        actor: 'reviewer2@example.test',
        requestId: 'req-alpha-1',
        from: '2026-12-29T16:00:00.000Z',
        to: '2026-12-30T16:00:00.000Z',
      }),
    ).toBe(
      '/api/v1/admin/audit-logs/export?action=rule.&resourceType=rule_version&result=success&actor=reviewer2%40example.test&requestId=req-alpha-1&from=2026-12-29T16%3A00%3A00.000Z&to=2026-12-30T16%3A00%3A00.000Z',
    )
    expect(buildAuditExportUrl({ action: 'rule.', actor: '', resourceType: undefined })).toBe(
      '/api/v1/admin/audit-logs/export?action=rule.',
    )
  })
})

describe('audit filter validation', () => {
  it('accepts empty, lowercase and dotted action filters and normal email fragments', () => {
    expect(auditFilterError({ action: '', actor: '' })).toBe('')
    expect(auditFilterError({ action: 'rule.', actor: 'root@example.test' })).toBe('')
    expect(auditFilterError({ action: 'DATA.IMPORT', actor: '审计+tag@example.test' })).toBe('')
  })

  it('accepts request IDs in any case with surrounding whitespace and rejects malformed ones', () => {
    expect(auditFilterError({ action: '', actor: '', requestId: '' })).toBe('')
    expect(auditFilterError({ action: '', actor: '', requestId: '  REQ-ALPHA-1  ' })).toBe('')
    expect(auditFilterError({ action: '', actor: '', requestId: '941011e0ca0c0ddec48f60b4' })).toBe('')
    expect(auditFilterError({ action: '', actor: '', requestId: 'req alpha' })).toContain('请求编号筛选仅支持')
    expect(auditFilterError({ action: '', actor: '', requestId: '%' })).toContain('请求编号筛选仅支持')
    expect(auditFilterError({ action: '', actor: '', requestId: 'a'.repeat(65) })).toContain('请求编号筛选仅支持')
  })

  it('rejects action wildcards/whitespace and oversized or control-character actor input', () => {
    expect(auditFilterError({ action: '%', actor: '' })).toContain('动作代码仅支持')
    expect(auditFilterError({ action: 'profile created', actor: '' })).toContain('动作代码仅支持')
    expect(auditFilterError({ action: 'a'.repeat(65), actor: '' })).toContain('动作代码仅支持')
    expect(auditFilterError({ action: '', actor: 'a'.repeat(255) })).toContain('最多 254')
    expect(auditFilterError({ action: '', actor: 'root\u0000@example.test' })).toContain('控制字符')
  })

  it('accepts a same-day range and rejects inverted or impossible dates', () => {
    expect(auditFilterError({ action: '', actor: '', from: '2026-12-30', to: '2026-12-30' })).toBe('')
    expect(auditFilterError({ action: '', actor: '', from: '2026-12-31', to: '2026-12-30' })).toContain('不能晚于')
    expect(auditFilterError({ action: '', actor: '', from: '2026-02-30', to: '' })).toContain('起始日期格式不正确')
    expect(auditFilterError({ action: '', actor: '', from: '', to: '2026-13-01' })).toContain('结束日期格式不正确')
  })
})

describe('audit date range conversion', () => {
  it('maps inclusive local dates to [start of first day, start of day after last)', () => {
    const range = auditDateRangeToIso('2026-12-30', '2026-12-31')
    expect(range.from).toBe(new Date(2026, 11, 30, 0, 0, 0, 0).toISOString())
    expect(range.to).toBe(new Date(2027, 0, 1, 0, 0, 0, 0).toISOString())
  })

  it('supports open-ended ranges and ignores malformed dates', () => {
    expect(auditDateRangeToIso('', '')).toEqual({})
    expect(auditDateRangeToIso('2026-12-31', '')).toEqual({
      from: new Date(2026, 11, 31, 0, 0, 0, 0).toISOString(),
    })
    expect(auditDateRangeToIso('', '2026-12-31')).toEqual({
      to: new Date(2027, 0, 1, 0, 0, 0, 0).toISOString(),
    })
    expect(auditDateRangeToIso('not-a-date', '2026-12-31')).toEqual({
      to: new Date(2027, 0, 1, 0, 0, 0, 0).toISOString(),
    })
  })
})

describe('audit details', () => {
  it('pretty-prints details for the collapsible row', () => {
    const json = stringifyAuditDetails({ before: ['user'], after: ['reviewer'] })
    expect(json).toBe('{\n  "before": [\n    "user"\n  ],\n  "after": [\n    "reviewer"\n  ]\n}')
    expect(JSON.parse(json)).toEqual({ before: ['user'], after: ['reviewer'] })
  })

  it('handles empty and missing details', () => {
    expect(stringifyAuditDetails({})).toBe('{}')
    expect(stringifyAuditDetails(null)).toBe('{}')
    expect(stringifyAuditDetails(undefined)).toBe('{}')
    expect(auditDetailsCount({})).toBe(0)
    expect(auditDetailsCount(null)).toBe(0)
    expect(auditDetailsCount({ kind: 'admin' })).toBe(1)
  })
})
