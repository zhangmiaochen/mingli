import { describe, expect, it } from 'vitest'

import {
  auditActionLabel,
  auditDetailsCount,
  auditResourceLabel,
  auditResultMeta,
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
    ['system.task_enqueued', '提交后台任务'],
    ['sample_calculation.created', '创建工程记录'],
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
  })

  it('falls back to raw types and a neutral label for empty values', () => {
    expect(auditResourceLabel('custom_resource')).toBe('custom_resource')
    expect(auditResourceLabel('')).toBe('未分类')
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
