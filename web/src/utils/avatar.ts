import type { User } from '../types'

const PALETTE = ['#2f8cff', '#e8843c', '#1fa77a', '#d9a21b', '#3f8fd6', '#c9577a', '#5f7fcf']

export function userColor(user?: Partial<User> | null): string {
  if (user?.avatar_color && /^#[0-9a-fA-F]{3,8}$/.test(user.avatar_color)) return user.avatar_color
  const key = user?.id || user?.username || ''
  let h = 0
  const s = String(key)
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[h % PALETTE.length]
}
