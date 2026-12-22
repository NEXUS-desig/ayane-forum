import type { User } from '../types'

const PALETTE = ['#db2777', '#e0558f', '#c2410c', '#be185d', '#9333ea', '#e11d48', '#7c3aed']

export function userColor(user?: Partial<User> | null): string {
  if (user?.avatar_color && /^#[0-9a-fA-F]{3,8}$/.test(user.avatar_color)) return user.avatar_color
  const key = user?.id || user?.username || ''
  let h = 0
  const s = String(key)
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return PALETTE[h % PALETTE.length]
}
