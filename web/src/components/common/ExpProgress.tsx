import clsx from 'clsx'
import LevelBadge from './LevelBadge'

/** 把接口返回的 progress（百分比或 0~1 比例）统一成 0~100。 */
function toPercent(progress: number | undefined, exp: number, nextLevelExp: number): number {
  let pct: number
  if (typeof progress === 'number' && Number.isFinite(progress) && progress > 0) {
    if (progress <= 1 && nextLevelExp > 0 && exp <= nextLevelExp) pct = progress * 100
    else pct = progress
  } else {
    pct = nextLevelExp > 0 ? (exp / nextLevelExp) * 100 : 0
  }
  if (!Number.isFinite(pct)) return 0
  return Math.max(0, Math.min(100, pct))
}

interface Props {
  level?: number
  exp?: number
  nextLevelExp?: number
  progress?: number
  /** 紧凑模式：仅徽章 + 进度条，用于 Header / 卡片 */
  compact?: boolean
  showLabel?: boolean
  className?: string
}

/** 等级徽章 + 经验进度条。 */
export default function ExpProgress({
  level = 1,
  exp = 0,
  nextLevelExp = 100,
  progress,
  compact = false,
  showLabel = true,
  className,
}: Props) {
  const pct = toPercent(progress, exp, nextLevelExp)
  const rounded = Math.round(pct)
  const remain = Math.max(0, nextLevelExp - exp)
  return (
    <div className={clsx('exp-progress', compact && 'is-compact', className)}>
      {showLabel && (
        <div className="flex items-center justify-between gap-2 mb-1.5">
          <LevelBadge level={level} />
          <span className="font-mono text-[10px] tracking-wide text-[var(--color-text-muted)] tabular-nums">
            {exp} / {nextLevelExp} EXP
          </span>
        </div>
      )}
      <div
        className="exp-bar"
        role="progressbar"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={rounded}
        aria-valuetext={`等级 ${level}，经验 ${exp} / ${nextLevelExp}，${rounded}%`}
        aria-label="等级经验进度"
      >
        <span className="exp-bar__fill" style={{ width: `${pct}%` }} />
      </div>
      {!compact && (
        <div className="mt-1.5 flex items-center justify-between gap-2 text-[11px] text-[var(--color-text-muted)]">
          <span>距离 Lv.{level + 1} 还差 {remain} EXP</span>
          <span className="font-mono tabular-nums">{rounded}%</span>
        </div>
      )}
    </div>
  )
}
