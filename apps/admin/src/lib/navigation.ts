import type { Component } from 'vue'
import { LayoutDashboard, ListChecks, ScrollText, Users } from 'lucide-vue-next'

import type { AdminPage } from './permissions'

export interface NavItem {
  key: AdminPage
  label: string
  caption: string
  icon: Component
}

export const NAV_ITEMS: readonly NavItem[] = [
  { key: 'overview', label: '仪表盘', caption: '平台运行概况', icon: LayoutDashboard },
  { key: 'users', label: '用户与角色', caption: '账号与访问范围', icon: Users },
  { key: 'tasks', label: '任务队列', caption: '异步任务与验证', icon: ListChecks },
  { key: 'audit', label: '审计日志', caption: '关键操作留痕', icon: ScrollText },
]
