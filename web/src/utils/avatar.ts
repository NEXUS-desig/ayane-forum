import type { User } from '../types'

const PALETTE = ['#5b8cff', '#7c5cfc', '#a855f7', '#4f46e5', '#8b5cf6', '#6366f1', '#c084fc']

export function userColor(user?: Partial<User> | null): string {
  if (user?.avatar_color && /^#[0-9a-fA-F]{3,8}$/.test(user.avatar_color)) return user.avatar_color
  const key = user?.id || user?.username || ''
  let h = 0
  const s = String(key)
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[h % PALETTE.length]
}
