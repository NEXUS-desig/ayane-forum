import { format, isSameYear } from 'date-fns'
import { zhCN } from 'date-fns/locale'

function toDate(iso: string): Date | null {
  if (!iso) return null
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? null : d
}

// 完整时间：2026-07-01 14:30
export function formatTime(iso: string): string {
  const d = toDate(iso)
  return d ? format(d, 'yyyy-MM-dd HH:mm') : '—'
}

// 论坛相对时间：刚刚 / 12 分钟前 / 3 小时前 / 昨天 14:30 / 7 天内 / 日期
export function formatRelative(iso: string): string {
  const d = toDate(iso)
  if (!d) return '—'
  const diff = Date.now() - d.getTime()
  if (diff < 45_000) return '刚刚'
  if (diff < 3_600_000) return `${Math.max(1, Math.floor(diff / 60_000))} 分钟前`
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)} 小时前`
  if (diff < 172_800_000) return `昨天 ${format(d, 'HH:mm')}`
  if (diff < 604_800_000) return `${Math.floor(diff / 86_400_000)} 天前`
  return isSameYear(d, new Date()) ? format(d, 'MM 月 dd 日', { locale: zhCN }) : format(d, 'yyyy-MM-dd')
}

// 聊天日期分隔：今天 / 昨天 / 12 月 20 日 / 2025 年 12 月 20 日
export function formatDayLabel(iso: string): string {
  const d = toDate(iso)
  if (!d) return '—'
  const today = new Date()
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime()
  const dayStart = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
  const diffDays = Math.round((start - dayStart) / 86_400_000)
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '昨天'
  return isSameYear(d, today) ? format(d, 'M 月 d 日', { locale: zhCN }) : format(d, 'yyyy 年 M 月 d 日', { locale: zhCN })
}

// 数字缩写：1.2k / 3.4w；去掉没有意义的 .0
export function formatCount(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return '0'
  if (n < 1000) return String(n)
  if (n < 10000) {
    const v = (n / 1000).toFixed(1).replace(/\.0$/, '')
    return v + 'k'
  }
  const v = (n / 10000).toFixed(1).replace(/\.0$/, '')
  return v + 'w'
}

// 从 Markdown 正文提取一段纯文本摘要（用于动态流卡片）
export function excerptText(content: string, max = 140): string {
  if (!content) return ''
  const plain = content
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`([^`]*)`/g, '$1')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/^\s*>\s?/gm, '')
    .replace(/^\s*[-*+]\s+/gm, '')
    .replace(/^\s*\d+\.\s+/gm, '')
    .replace(/[*_~]{1,3}/g, '')
    .replace(/\s+/g, ' ')
    .trim()
  if (plain.length <= max) return plain
  return plain.slice(0, max).trimEnd() + '…'
}
