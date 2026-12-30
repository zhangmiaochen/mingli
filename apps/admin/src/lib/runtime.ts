import type { Tone } from './ui'

export interface RuntimeMeta {
  label: string
  tone: Tone
}

/** Friendly labels for the runtime block; unknown values are shown verbatim. */
export function runtimeEnvironmentMeta(value: string): RuntimeMeta {
  switch (value.trim().toLowerCase()) {
    case 'production':
    case 'prod':
      return { label: '生产环境', tone: 'warning' }
    case 'staging':
      return { label: '预发布环境', tone: 'warning' }
    case 'development':
    case 'dev':
      return { label: '开发环境', tone: 'info' }
    case 'test':
      return { label: '测试环境', tone: 'neutral' }
    default:
      return { label: value.trim() === '' ? '未声明' : value, tone: 'neutral' }
  }
}

export function runtimeDatabaseLabel(value: string): string {
  switch (value.trim().toLowerCase()) {
    case 'sqlite':
    case 'sqlite3':
      return 'SQLite'
    case 'postgres':
    case 'postgresql':
      return 'PostgreSQL'
    case 'mysql':
      return 'MySQL'
    default:
      return value.trim() === '' ? '—' : value
  }
}
