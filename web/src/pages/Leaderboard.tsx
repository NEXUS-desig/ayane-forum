import { Link } from 'react-router-dom'
import Icon from '../components/common/Icon'
import LeaderboardPanel from '../components/community/LeaderboardPanel'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

/** 排行榜页：周 / 月 / 总榜切换，展示经验、发帖、评论与签到天数。 */
export default function Leaderboard() {
  useDocumentTitle('排行榜')

  return (
    <div className="page-enter space-y-5">
      <div className="flex items-center gap-2 text-xs text-[var(--color-text-muted)] flex-wrap">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span className="text-[var(--color-text-secondary)]">排行榜</span>
      </div>

      <header className="panel relative overflow-hidden grid-paper p-6 sm:p-8">
        <div
          className="absolute right-4 -bottom-8 text-[128px] leading-none select-none pointer-events-none opacity-[0.07] text-[var(--color-accent)] hidden sm:block"
          aria-hidden
        >
          <Icon name="trophy" className="w-32 h-32" strokeWidth={1.2} />
        </div>
        <div className="relative flex flex-col sm:flex-row sm:items-end justify-between gap-5">
          <div className="min-w-0">
            <div className="eyebrow flex items-center gap-1.5 mb-2">
              <Icon name="trophy" className="w-3 h-3" />
              // LEADERBOARD
            </div>
            <h1 className="page-title">社区排行榜</h1>
            <p className="mt-2 max-w-[54ch] text-sm leading-relaxed text-[var(--color-text-secondary)]">
              签到、发帖、评论都会积累经验。看看这一周、这一个月，以及一直活跃到现在的玩家们。
            </p>
          </div>
          <div className="flex items-center gap-2 shrink-0 relative">
            <Link to="/circles" className="btn-outline !py-2 !px-4 !text-xs">
              <Icon name="compass" className="w-3.5 h-3.5" />
              圈子广场
            </Link>
            <Link to="/post/new" className="btn-primary !py-2 !px-4 !text-xs">
              <Icon name="plus" className="w-3.5 h-3.5" strokeWidth={2} />
              发布新帖
            </Link>
          </div>
        </div>
        <div className="relative mt-5 flex flex-wrap gap-2">
          <span className="tag tag-primary">周榜 · 近 7 天</span>
          <span className="tag tag-primary">月榜 · 近 30 天</span>
          <span className="tag tag-accent">总榜 · 累计经验</span>
        </div>
      </header>

      <LeaderboardPanel
        limit={20}
        compact={false}
        withHeader={false}
        className="panel p-4 sm:p-6"
      />
    </div>
  )
}
