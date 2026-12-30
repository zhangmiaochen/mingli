import type { Component } from 'vue'
import {
  Binary,
  CalendarDays,
  Compass,
  FlaskConical,
  HeartHandshake,
  KeyRound,
  Layers,
  LockKeyhole,
  Orbit,
  PenLine,
  ShieldCheck,
  TrendingUp,
  Waypoints,
} from 'lucide-vue-next'

/**
 * Product truth for R0. The roadmap follows 综合命理与占星平台_开发计划_V1.0.md
 * (R0–R5); modules that are not implemented are shown as disabled entries with
 * their planned stage. Nothing here is allowed to imply a shipped business
 * result — R0 only has the labelled technical sample.
 */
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
  status: '当前阶段' | '后续阶段'
}

export const roadmapPhases: readonly RoadmapPhase[] = [
  {
    code: 'R0',
    title: '工程底座',
    description: '账号与会话、安全基线、技术验证样例与工程验证入口。',
    current: true,
    status: '当前阶段',
  },
  {
    code: 'R1',
    title: '基础数据与计算底座',
    description: '人物档案、时间地点、规则与算法版本、数据授权与验证框架。',
    current: false,
    status: '后续阶段',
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
    title: '账号与会话',
    description: '管理员统一创建账号；登录态保存在 HttpOnly Cookie 中，页面挂载时通过 /auth/me 恢复。',
    icon: KeyRound,
  },
  {
    title: '请求安全',
    description: '写操作携带 CSRF 令牌；令牌来自登录或会话恢复响应，只保存在内存里。',
    icon: ShieldCheck,
  },
  {
    title: '技术验证样例',
    description: '以 result = value * 3 + 7 的版本化样例，贯通输入、计算、记录与查询。',
    icon: FlaskConical,
  },
  {
    title: '业务边界',
    description: '八字、紫微、占星等业务模块尚未开放；导航中置灰，并标注 R2 / R4 阶段。',
    icon: LockKeyhole,
  },
]

export interface IndependencePoint {
  text: string
  icon: Component
}

export const independencePoints: readonly IndependencePoint[] = [
  { text: '确定性输入输出，便于复算与回归', icon: Binary },
  { text: '算法版本、规则版本随结果一并保存', icon: Layers },
  { text: '与账号体系、界面、后台任务和 AI 调用解耦', icon: Waypoints },
]
