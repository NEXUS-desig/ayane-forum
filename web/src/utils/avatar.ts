import type { User } from '../types'

const PALETTE = ['#18181b', '#3f3f46', '#52525b', '#71717a', '#27272a', '#a1a1aa', '#404040']

export function userColor(user?: Partial<User> | null): string {
  if (user?.avatar_color && /^#[0-9a-fA-F]{3,8}$/.test(user.avatar_color)) return user.avatar_color
  const key = user?.id || user?.username || ''
  let h = 0
  const s = String(key)
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[h % PALETTE.length]
}
