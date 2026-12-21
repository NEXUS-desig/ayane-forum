const CIRCLE_PALETTE = ['#4c9bff', '#1fa77a', '#e8843c', '#d9a21b', '#c9577a', '#5f8fd6', '#2fa3b5']

/** 圈子主题色：优先使用接口返回的十六进制色，否则按 id/name 稳定生成。 */
export function circleColor(color?: string | null, seed?: number | string): string {
  if (color && /^#[0-9a-fA-F]{3,8}$/.test(color)) return color
  const s = String(seed ?? color ?? '')
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) >>> 0
  return CIRCLE_PALETTE[h % CIRCLE_PALETTE.length]
}

export function circleInitial(name?: string): string {
  const n = (name || '圈').trim()
  return n.slice(0, 1).toUpperCase() || '圈'
}
