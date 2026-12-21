import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import clsx from 'clsx'
import type { LeaderboardData, LeaderboardPeriod } from '../../types'
import { leaderboardApi } from '../../api/community'
import { formatCount } from '../../utils/format'
import Avatar from '../common/Avatar'
import Icon from '../common/Icon'
import LevelBadge from '../common/LevelBadge'
import SegTabs, { type SegTabItem } from '../common/SegTabs'
import ErrorState from '../common/ErrorState'
import { Skeleton } from '../common/Skeleton'

const PERIOD_TABS: SegTabItem<LeaderboardPeriod>[] = [
  { value: 'week', label: '周榜' },
  { value: 'month', label: '月榜' },
  { value: 'all', label: '总榜' },
]

function rankClass(rank: number): string {
  if (rank === 1) return 'is-1'
  if (rank === 2) return 'is-2'
  if (rank === 3) return 'is-3'
  return ''
}

interface Props {
  /** 拉取条数：首页卡片 5，排行榜页 20 */
  limit?: number
  /** 紧凑卡片模式（首页右栏） */
  compact?: boolean
  /** 卡片模式显示「查看全部」入口 */
  showAllLink?: boolean
  /** 是否渲染面板自带的标题行（排行榜页使用独立页头） */
  withHeader?: boolean
  className?: string
}

/** 排行榜：周 / 月 / 总切换，前三名高亮。 */
export default function LeaderboardPanel({
  limit = 5,
  compact = false,
  showAllLink = false,
  withHeader = true,
  className,
}: Props) {
  const [period, setPeriod] = useState<LeaderboardPeriod>('week')
  const [data, setData] = useState<LeaderboardData | null>(null)
  const [error, setError] = useState(false)
  const reqRef = useRef(0)

  function load(target: LeaderboardPeriod) {
    const req = ++reqRef.current
    setData(null)
    setError(false)
    leaderboardApi
      .list(target, limit)
      .then((res) => {
        if (req !== reqRef.current) return
        setData(res.data)
      })
      .catch(() => {
        if (req !== reqRef.current) return
        setError(true)
      })
  }

  useEffect(() => {
    load(period)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [period, limit])

  const items = data?.items || []

  return (
    <section
      className={clsx(compact ? 'panel p-4 sm:p-5' : '', className)}
      aria-label="社区排行榜"
    >
      {withHeader && (
        <div className="flex items-start justify-between gap-3 mb-3">
          <div>
            <div className="eyebrow flex items-center gap-1.5 mb-1">
              <Icon name="trophy" className="w-3 h-3" />
              // RANKING
            </div>
            <h2 className={compact ? 'text-[15px] font-bold tracking-tight' : 'section-title'}>
              社区排行榜
            </h2>
          </div>
          {showAllLink && (
            <Link
              to="/leaderboard"
              className="shrink-0 inline-flex items-center gap-0.5 text-xs text-[var(--color-primary)] hover:underline underline-offset-2 pt-0.5"
            >
              查看全部
              <Icon name="chevron-right" className="w-3 h-3" />
            </Link>
          )}
        </div>
      )}

      <SegTabs
        items={PERIOD_TABS}
        value={period}
        onChange={setPeriod}
        ariaLabel="排行榜周期"
        size={compact ? 'sm' : 'md'}
        className="mb-3"
      />

      {!compact && (
        <p className="mb-3 text-[11.5px] text-[var(--color-text-muted)]">
          {period === 'week'
            ? '统计最近 7 天内获得经验的活跃玩家。'
            : period === 'month'
              ? '统计最近 30 天内获得经验的活跃玩家。'
              : '统计全站累计经验最高的玩家。'}
        </p>
      )}

      {data === null && !error ? (
        <div role="status" aria-label="正在加载排行榜" className={clsx(compact ? 'space-y-2' : 'panel p-4 space-y-2.5')}>
          {Array.from({ length: compact ? 5 : 8 }).map((_, i) => (
            <div key={i} className="flex items-center gap-2.5 py-1">
              <Skeleton className="h-4 w-5 shrink-0" />
              <Skeleton className="h-7 w-7 rounded-[8px] shrink-0" />
              <Skeleton className={clsx('h-3.5 rounded', i % 2 ? 'w-24' : 'w-32')} />
              <Skeleton className="ml-auto h-3.5 w-12 shrink-0" />
            </div>
          ))}
          <span className="sr-only">加载中…</span>
        </div>
      ) : error && !data ? (
        <ErrorState
          compact
          title="排行榜加载失败"
          description="榜单数据暂时无法获取，请稍后重试。"
          onRetry={() => load(period)}
        />
      ) : items.length === 0 ? (
        <div className="py-8 text-center text-[13px] text-[var(--color-text-muted)]">
          <Icon name="trophy" className="w-6 h-6 mx-auto mb-2 opacity-50" />
          本周期还没有上榜的玩家
        </div>
      ) : compact ? (
        <ol className="space-y-0.5 -mx-1.5">
          {items.map((it) => {
            const name = it.user.nickname || it.user.username
            return (
              <li key={`${it.rank}-${it.user.id}`}>
                <Link
                  to={`/user/${it.user.id}`}
                  className={clsx(
                    'flex items-center gap-2.5 rounded-[9px] px-1.5 py-2 transition-colors hover:bg-[var(--color-bg-hover)]',
                    it.rank <= 3 && 'bg-[var(--color-bg-raised)]/60',
                  )}
                >
                  <span className={clsx('lb-rank', rankClass(it.rank))}>
                    {String(it.rank).padStart(2, '0')}
                  </span>
                  <Avatar user={it.user} size={28} />
                  <span className="min-w-0 flex-1 flex items-center gap-1.5">
                    <span className="truncate text-[13px] font-semibold text-[var(--color-text-primary)]">
                      {name}
                    </span>
                    <LevelBadge level={it.user.level} />
                  </span>
                  <span className="shrink-0 font-mono text-[11.5px] font-bold text-[var(--color-primary)] tabular-nums">
                    {formatCount(it.exp)}
                    <span className="ml-0.5 text-[9.5px] font-normal text-[var(--color-text-muted)]">EXP</span>
                  </span>
                </Link>
              </li>
            )
          })}
        </ol>
      ) : (
        <div className="panel overflow-hidden">
          <div className="hidden sm:grid grid-cols-[48px_minmax(0,1fr)_88px_64px_64px_80px] items-center gap-2 border-b border-[var(--color-border)] bg-[var(--color-bg-raised)] px-4 py-2.5 font-mono text-[10px] uppercase tracking-[0.1em] text-[var(--color-text-muted)]">
            <span>名次</span>
            <span>玩家</span>
            <span className="text-right">经验</span>
            <span className="text-right">发帖</span>
            <span className="text-right">评论</span>
            <span className="text-right">签到</span>
          </div>
          <ol>
            {items.map((it) => {
              const name = it.user.nickname || it.user.username
              return (
                <li
                  key={`${it.rank}-${it.user.id}`}
                  className={clsx(
                    'grid grid-cols-[40px_minmax(0,1fr)_auto] sm:grid-cols-[48px_minmax(0,1fr)_88px_64px_64px_80px] items-center gap-2 px-4 py-3 border-b border-[var(--color-border)] last:border-b-0 transition-colors hover:bg-[var(--color-bg-hover)]',
                    it.rank <= 3 && 'lb-top-row',
                  )}
                >
                  <span className={clsx('lb-rank', rankClass(it.rank), !compact && 'is-lg')}>
                    {String(it.rank).padStart(2, '0')}
                  </span>
                  <Link to={`/user/${it.user.id}`} className="group flex items-center gap-2.5 min-w-0">
                    <Avatar user={it.user} size={34} />
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5 min-w-0">
                        <span className="truncate text-[13.5px] font-semibold text-[var(--color-text-primary)] group-hover:text-[var(--color-primary)] transition-colors">
                          {name}
                        </span>
                        <LevelBadge level={it.user.level} />
                      </div>
                      <div className="hidden sm:block font-mono text-[10px] text-[var(--color-text-muted)] truncate">
                        @{it.user.username}
                      </div>
                      <div className="sm:hidden mt-0.5 font-mono text-[10px] text-[var(--color-text-muted)]">
                        发帖 {it.posts} · 评论 {it.comments} · 签到 {it.checkin_days} 天
                      </div>
                    </div>
                  </Link>
                  <span className="text-right font-mono text-[13px] font-bold text-[var(--color-primary)] tabular-nums">
                    {formatCount(it.exp)}
                    <span className="hidden sm:inline ml-1 text-[10px] font-normal text-[var(--color-text-muted)]">
                      EXP
                    </span>
                  </span>
                  <span className="hidden sm:block text-right font-mono text-[12.5px] tabular-nums text-[var(--color-text-secondary)]">
                    {it.posts}
                  </span>
                  <span className="hidden sm:block text-right font-mono text-[12.5px] tabular-nums text-[var(--color-text-secondary)]">
                    {it.comments}
                  </span>
                  <span className="hidden sm:block text-right font-mono text-[12.5px] tabular-nums text-[var(--color-text-secondary)]">
                    {it.checkin_days}
                    <span className="ml-0.5 text-[10px] text-[var(--color-text-muted)]">天</span>
                  </span>
                </li>
              )
            })}
          </ol>
        </div>
      )}
    </section>
  )
}
