import clsx from 'clsx'

/** 等级徽章：等宽编号风格的 Lv.N 小标签。 */
export default function LevelBadge({
  level,
  className,
  title,
}: {
  level?: number | null
  className?: string
  title?: string
}) {
  if (!level || level < 1) return null
  const lv = Math.min(99, Math.round(level))
  return (
    <span
      className={clsx('level-badge', lv >= 5 && 'is-high', className)}
      title={title ?? `等级 Lv.${lv}`}
    >
      LV.{lv}
    </span>
  )
}
