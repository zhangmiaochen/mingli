import type { Component } from 'vue'
import {
  Binary,
  CalendarDays,
  CalendarRange,
  Compass,
  HeartHandshake,
  History,
  Layers,
  Orbit,
  PenLine,
  Share2,
  TrendingUp,
  UsersRound,
  Waypoints,
} from 'lucide-vue-next'

/**
 * Product truth for the current stage. The roadmap follows
 * 综合命理与占星平台_开发计划_V1.0.md (R0–R5); modules that are not implemented
 * are shown as disabled entries with their planned stage. Nothing here may imply
 * a shipped R2 business result.
 */
export const platformStage = {
  code: 'R1',
  title: '基础数据与计算底座',
  short: '数据底座',
  full: 'R1 基础数据与计算底座',
  currentLabel: '当前运行阶段：R1 基础数据与计算底座',
  brand: 'R1 · 数据底座',
  pill: 'R1 · 数据底座',
} as const

export interface PlannedModule {
  id: string
  name: string
  description: string
  /** Shown on the disabled badge, e.g. "R2" or "R2 / R4". */
  stage: string
  stageTitle: string
  icon: Component
}

export const plannedModules: readonly PlannedModule[] = [
  {
    id: 'bazi',
    name: '八字排盘',
    description: '四柱、十神、五行与格局等基础排盘',
    stage: 'R2',
    stageTitle: '计划于 R2「首批核心业务」开放',
    icon: CalendarDays,
  },
  {
    id: 'ziwei',
    name: '紫微斗数',
    description: '命身宫、十二宫、星曜与四化',
    stage: 'R4',
    stageTitle: '计划于 R4「深度命理与占星」开放',
    icon: Orbit,
  },
  {
    id: 'astrology',
    name: '占星本命',
    description: '本命星盘、星座、宫位与相位',
    stage: 'R2',
    stageTitle: '计划于 R2「首批核心业务」开放',
    icon: Compass,
  },
  {
    id: 'name',
    name: '姓名测评',
    description: '起名与姓名测评的多流派能力',
    stage: 'R2',
    stageTitle: '计划于 R2「首批核心业务」开放',
    icon: PenLine,
  },
  {
    id: 'synastry',
    name: '合盘',
    description: '基础合盘与高级合盘',
    stage: 'R2 / R4',
    stageTitle: '基础合盘计划于 R2 开放，高级合盘计划于 R4 开放',
    icon: HeartHandshake,
  },
  {
    id: 'fortune',
    name: '运势',
    description: '大运流年、行运推运与个人运势',
    stage: 'R4',
    stageTitle: '计划于 R4「深度命理与占星」开放',
    icon: TrendingUp,
  },
]

export interface RoadmapPhase {
  code: string
  title: string
  description: string
  current: boolean
  status: '已完成' | '进行中' | '后续阶段'
}

export const roadmapPhases: readonly RoadmapPhase[] = [
  {
    code: 'R0',
    title: '工程底座',
    description: '账号会话、权限与安全基线、技术验证样例与工程交付底座。',
    current: false,
    status: '已完成',
  },
  {
    code: 'R1',
    title: '基础数据与计算底座',
    description: '人物档案、出生信息版本、历法预览与家庭分享。',
    current: true,
    status: '进行中',
  },
  {
    code: 'R2',
    title: '首批核心业务',
    description: '八字基础、占星本命、姓名测评、基础合盘与每日黄历。',
    current: false,
    status: '后续阶段',
  },
  {
    code: 'R3',
    title: 'AI 辅助与后台完善',
    description: '可选的 AI 解读、报告中心与任务追溯，不进入核心计算依赖。',
    current: false,
    status: '后续阶段',
  },
  {
    code: 'R4',
    title: '深度命理与占星',
    description: '紫微斗数、大运流年、行运推运、高级合盘与个人运势。',
    current: false,
    status: '后续阶段',
  },
  {
    code: 'R5',
    title: '商业化与多端完善',
    description: '会员支付、多端同步、统一收藏比较与 PWA 完善。',
    current: false,
    status: '后续阶段',
  },
]

export interface ScopeItem {
  title: string
  description: string
  icon: Component
}

export const scopeItems: readonly ScopeItem[] = [
  {
    title: '人物档案',
    description: '记录姓名、关系、性别与备注；档案与出生信息在服务端加密存储，仅所有者与被授权成员可访问。',
    icon: UsersRound,
  },
  {
    title: '出生信息版本',
    description: '每次修订都新增不可变版本；当前版本与历史版本同时保留，可在档案详情中展开回看。',
    icon: History,
  },
  {
    title: '历法预览',
    description: '公历 / 农历互换、年 / 月 / 日干支、时区与夏令时、节气与来源版本；不确定时间不伪造精确。',
    icon: CalendarRange,
  },
  {
    title: '家庭分享',
    description: '所有者可邀请已注册用户查看或编辑，并可随时撤销；共享给我的档案也会出现在列表中。',
    icon: Share2,
  },
]

export interface IndependencePoint {
  text: string
  icon: Component
}

export const independencePoints: readonly IndependencePoint[] = [
  { text: '确定性输入输出，便于复算与回归', icon: Binary },
  { text: '算法、规则、历法库与时区数据版本随结果返回', icon: Layers },
  { text: '与账号体系、界面、后台任务和 AI 调用解耦', icon: Waypoints },
]
