import { circleColor, circleInitial } from '../../utils/circle'

/** 圈子色块：用圈子的主题色 + 首字作为标识。 */
export default function CircleMark({
  name,
  color,
  id,
  size = 40,
  className,
}: {
  name?: string
  color?: string
  id?: number
  size?: number
  className?: string
}) {
  const c = circleColor(color, id ?? name)
  return (
    <span
      className={`circle-mark ${className || ''}`}
      style={{
        width: size,
        height: size,
        fontSize: Math.max(13, Math.round(size * 0.4)),
        color: c,
        backgroundColor: `color-mix(in srgb, ${c} 14%, var(--color-bg-raised))`,
        borderColor: `color-mix(in srgb, ${c} 45%, var(--color-border))`,
      }}
      aria-hidden
    >
      {circleInitial(name)}
    </span>
  )
}
