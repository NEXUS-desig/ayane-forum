import { format, formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'

// 完整时间：2026-07-01 14:30
export function formatTime(iso: string): string {
  return format(new Date(iso), 'yyyy-MM-dd HH:mm')
}

// 相对时间：3 小时前
export function formatRelative(iso: string): string {
  return formatDistanceToNow(new Date(iso), { addSuffix: true, locale: zhCN })
}

// 数字缩写：1.2k / 3.4w
export function formatCount(n: number): string {
  if (n < 1000) return String(n)
  if (n < 10000) return (n / 1000).toFixed(1) + 'k'
  return (n / 10000).toFixed(1) + 'w'
}
