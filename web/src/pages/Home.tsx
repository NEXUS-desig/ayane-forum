import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/authStore'
import { useCategoryStore } from '../stores/categoryStore'
import { useNotifyStore } from '../stores/notifyStore'
import { feedApi } from '../api/community'
import type { FeedItem, FeedScope } from '../types'
import FeedCard from '../components/post/FeedCard'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { Skeleton } from '../components/common/Skeleton'
import Icon from '../components/common/Icon'
import SegTabs, { type SegTabItem } from '../components/common/SegTabs'
import CircleMark from '../components/community/CircleMark'
import JoinCircleButton from '../components/community/JoinCircleButton'
import CheckinCard from '../components/community/CheckinCard'
import LeaderboardPanel from '../components/community/LeaderboardPanel'
import { formatCount } from '../utils/format'

const PAGE_SIZE = 10

const SCOPE_TABS: SegTabItem<FeedScope>[] = [
  { value: 'latest', label: '最新' },
  { value: 'hot', label: '热门' },
  { value: 'following', label: '关注' },
]

function GuestLanding() {
  const features = [
    {
      no: '01',
      title: '版块讨论',
      desc: '综合、攻略、工坊、闲聊，每个话题都有自己的位置。发帖、回复、点赞、收藏，一切都干脆利落。',
      icon: 'message' as const,
    },
    {
      no: '02',
      title: '私信与群聊',
      desc: '约队友不用再翻聊天记录。单聊、群聊、未读提醒与在线状态，随时找到正在线的伙伴。',
      icon: 'users' as const,
    },
    {
      no: '03',
      title: '记录与分享',
      desc: '支持 Markdown 排版与代码高亮，把攻略、数据表和灵感写得清清楚楚，也方便后来的人查阅。',
      icon: 'sparkle' as const,
    },
  ]

  return (
    <div className="page-enter space-y-10 lg:space-y-14">
      {/* Hero */}
      <section className="relative overflow-hidden rounded-[22px] border border-[var(--color-border)] bg-[var(--color-bg-surface)]">
        <div className="grid lg:grid-cols-[1.05fr_0.95fr]">
          <div className="relative p-7 sm:p-11 lg:p-14 flex flex-col justify-center grid-paper">
            <div className="flex items-center gap-2.5 mb-6">
              <span className="tag tag-primary">AYANE COMMUNITY · 2.0</span>
              <span className="eyebrow-muted">玩家交流区 · EST. 2026</span>
            </div>
            <h1 className="display-title text-[34px] sm:text-[46px] lg:text-[52px] text-[var(--color-text-primary)]">
              在这里，
              <br />
              和同好聊点
              <br className="sm:hidden" />
              <span className="text-[var(--color-primary)] sm:whitespace-nowrap">真正想聊的。</span>
            </h1>
            <p className="mt-5 text-[15px] leading-[1.8] text-[var(--color-text-secondary)] max-w-[42ch]">
              绫音社区是一个面向玩家的交流社区：讨论版本、分享攻略、约上队友，也记录那些不值一提但很快乐的小事。
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Link to="/register" className="btn-primary !px-5 !py-3">
                加入论坛
                <Icon name="arrow-right" className="w-4 h-4" />
              </Link>
              <Link to="/login" className="btn-outline !px-5 !py-3">
                已有账号，登录
              </Link>
            </div>
            <div className="mt-9 flex flex-wrap gap-x-6 gap-y-2 text-xs text-[var(--color-text-muted)]">
              <span className="flex items-center gap-1.5">
                <Icon name="check" className="w-3.5 h-3.5 text-[var(--color-primary)]" /> 邮箱验证码注册
              </span>
              <span className="flex items-center gap-1.5">
                <Icon name="check" className="w-3.5 h-3.5 text-[var(--color-primary)]" /> 实时通知与私信
              </span>
              <span className="flex items-center gap-1.5">
                <Icon name="check" className="w-3.5 h-3.5 text-[var(--color-primary)]" /> 浅色 / 深色主题
              </span>
            </div>
          </div>

          <div className="relative min-h-[260px] lg:min-h-[480px] overflow-hidden border-t lg:border-t-0 lg:border-l border-[var(--color-border)] bg-[#0b0d26]">
            <img
              src="/bg2.jpg"
              alt=""
              className="absolute inset-0 w-full h-full object-cover object-[center_30%] opacity-95"
            />
            {/* 蓝紫渐变罩层 */}
            <div className="absolute inset-0 bg-[linear-gradient(145deg,rgba(30,42,120,.72)_0%,rgba(76,70,200,.34)_46%,rgba(124,58,237,.62)_100%)]" />
            <div className="absolute inset-0 bg-[linear-gradient(180deg,rgba(11,13,38,.16)_0%,rgba(11,13,38,.06)_42%,rgba(11,13,38,.82)_100%)]" />
            <div className="absolute inset-0 grid-paper opacity-70" />
            <div className="corner-frame absolute inset-0" />
            <div className="absolute left-5 right-5 bottom-5 flex items-end justify-between gap-3">
              <div>
                <div className="font-mono text-[10px] tracking-[0.22em] text-white/85">// SIGNAL LOCKED</div>
                <div className="mt-1.5 font-display text-lg font-extrabold text-white tracking-tight">
                  绫音社区
                </div>
              </div>
              <div className="hidden sm:flex flex-col items-end gap-1 font-mono text-[10px] tracking-widest text-white/70">
                <span>OPEN CHANNEL</span>
                <span className="text-white/85">1171 · ONLINE</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Features */}
      <section>
        <div className="section-head">
          <div>
            <div className="eyebrow mb-2">// WHAT'S INSIDE</div>
            <h2 className="page-title">社区里有什么</h2>
          </div>
          <span className="eyebrow-muted hidden sm:block">03 MODULES</span>
        </div>
        <div className="grid md:grid-cols-3 gap-4">
          {features.map((f) => (
            <div key={f.no} className="card card-hover p-6 relative overflow-hidden">
              <div className="flex items-center justify-between mb-5">
                <span className="w-10 h-10 rounded-[12px] bg-[var(--color-primary-soft)] text-[var(--color-primary)] grid place-items-center">
                  <Icon name={f.icon} className="w-5 h-5" />
                </span>
                <span className="font-mono text-xs text-[var(--color-text-muted)]">{f.no}</span>
              </div>
              <h3 className="text-[17px] font-bold tracking-tight mb-2">{f.title}</h3>
              <p className="text-sm leading-[1.75] text-[var(--color-text-secondary)]">{f.desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* CTA */}
      <section className="panel relative overflow-hidden p-8 sm:p-10 grid-paper flex flex-col sm:flex-row sm:items-center justify-between gap-6">
        <div>
          <div className="eyebrow mb-2">// READY TO TALK</div>
          <h2 className="page-title">找到你的同好，从现在开始。</h2>
          <p className="mt-2 text-sm text-[var(--color-text-secondary)]">
            注册只需要一分钟，登录后即可浏览全部版块与讨论。
          </p>
        </div>
        <Link to="/register" className="btn-primary !px-5 !py-3 shrink-0">
          创建账号
          <Icon name="arrow-up-right" className="w-4 h-4" />
        </Link>
      </section>
    </div>
  )
}

/** 登录后首页：社区动态流 + 圈子导航 + 签到 / 排行榜。 */
function Dashboard() {
  const user = useAuthStore((s) => s.user)
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const msgUnread = useNotifyStore((s) => s.messageUnread) + useNotifyStore((s) => s.groupUnread)
  const categories = useCategoryStore((s) => s.categories)
  const categoriesLoading = useCategoryStore((s) => s.loading)
  const categoriesError = useCategoryStore((s) => s.error)
  const loadCategories = useCategoryStore((s) => s.load)

  const [scope, setScope] = useState<FeedScope>('latest')
  const [items, setItems] = useState<FeedItem[] | null>(null)
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [totalPages, setTotalPages] = useState(1)
  const [feedError, setFeedError] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [moreError, setMoreError] = useState(false)
  const feedReqRef = useRef(0)
  const moreReqRef = useRef(0)

  useEffect(() => {
    void loadCategories(true)
  }, [loadCategories])

  function loadFeed(targetScope: FeedScope, targetPage = 1) {
    const req = ++feedReqRef.current
    moreReqRef.current++
    setScope(targetScope)
    setPage(targetPage)
    setItems(null)
    setFeedError(false)
    setMoreError(false)
    setLoadingMore(false)
    feedApi
      .list(targetScope, targetPage, PAGE_SIZE)
      .then((res) => {
        if (req !== feedReqRef.current) return
        setItems(res.data.items || [])
        setTotal(res.data.total || 0)
        setTotalPages(res.data.total_pages || 1)
      })
      .catch(() => {
        if (req !== feedReqRef.current) return
        setFeedError(true)
        setItems([])
      })
  }

  useEffect(() => {
    loadFeed('latest', 1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  function changeScope(next: FeedScope) {
    if (next === scope && items !== null) return
    loadFeed(next, 1)
  }

  async function loadMore() {
    if (!items || loadingMore || moreError || page >= totalPages) return
    const next = page + 1
    const req = ++moreReqRef.current
    const scopeReq = feedReqRef.current
    setLoadingMore(true)
    setMoreError(false)
    try {
      const res = await feedApi.list(scope, next, PAGE_SIZE)
      if (scopeReq !== feedReqRef.current || req !== moreReqRef.current) return
      setItems((prev) => {
        const existing = prev || []
        const seen = new Set(existing.map((p) => p.id))
        return [...existing, ...(res.data.items || []).filter((p) => !seen.has(p.id))]
      })
      setPage(next)
      setTotal(res.data.total || total)
      setTotalPages(res.data.total_pages || totalPages)
    } catch {
      if (scopeReq === feedReqRef.current) setMoreError(true)
    } finally {
      if (scopeReq === feedReqRef.current) setLoadingMore(false)
    }
  }

  const now = new Date()
  const hour = now.getHours()
  const greeting = hour < 6 ? '夜深了' : hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
  const dateLabel = `${now.getFullYear()}.${String(now.getMonth() + 1).padStart(2, '0')}.${String(now.getDate()).padStart(2, '0')}`
  const weekday = ['SUN', 'MON', 'TUE', 'WED', 'THU', 'FRI', 'SAT'][now.getDay()]
  const totalUnread = unreadCount + msgUnread
  const displayName = user?.nickname || user?.username || '玩家'

  function renderScopeEmpty() {
    if (scope === 'following') {
      return (
        <Empty
          title="关注流暂时空空的"
          description="去圈子广场逛逛，或关注几位活跃的玩家，他们的新帖会出现在这里。"
          action={
            <div className="flex flex-wrap justify-center gap-2">
              <Link to="/circles" className="btn-primary !py-2 !px-4 !text-xs">
                <Icon name="compass" className="w-3.5 h-3.5" />
                去圈子广场
              </Link>
              <Link to="/leaderboard" className="btn-outline !py-2 !px-4 !text-xs">
                <Icon name="trophy" className="w-3.5 h-3.5" />
                看看排行榜
              </Link>
            </div>
          }
        />
      )
    }
    if (scope === 'hot') {
      return (
        <Empty
          title="热门榜暂时没有帖子"
          description="等讨论热起来，或者现在就发一篇，成为今天的热门。"
          action={
            <Link to="/post/new" className="btn-primary !py-2 !px-4 !text-xs">
              <Icon name="plus" className="w-3.5 h-3.5" />
              发布新帖
            </Link>
          }
        />
      )
    }
    return (
      <Empty
        title="还没有动态"
        description="社区里静悄悄的，成为第一个发帖的人吧。"
        action={
          <Link to="/post/new" className="btn-primary !py-2 !px-4 !text-xs">
            <Icon name="plus" className="w-3.5 h-3.5" />
            发布新帖
          </Link>
        }
      />
    )
  }

  return (
    <div className="page-enter space-y-5">
      {/* 顶部问候条 */}
      <section className="panel relative overflow-hidden grid-paper px-5 sm:px-7 py-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="relative min-w-0">
          <div className="eyebrow flex items-center gap-2 mb-1.5">
            <span className="dot text-[var(--color-accent-online)]" aria-hidden />
            // COMMUNITY FEED · {dateLabel} {weekday}
          </div>
          <h1 className="display-title text-[24px] sm:text-[30px] leading-tight">
            {greeting}，<span className="text-[var(--color-primary)]">{displayName}</span>
          </h1>
          <p className="mt-1.5 text-[13px] text-[var(--color-text-secondary)] max-w-[52ch] leading-relaxed">
            看看社区里最近在聊什么，或者把你的想法写成一篇新帖子。
            {totalUnread > 0 && (
              <span className="ml-2 text-[var(--color-text-muted)]">· {totalUnread} 条未读消息</span>
            )}
          </p>
        </div>
        <div className="flex items-center gap-2 shrink-0 relative">
          <Link to="/post/new" className="btn-primary !py-2.5">
            <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
            发布新帖
          </Link>
        </div>
      </section>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[minmax(0,1fr)_288px] xl:grid-cols-[228px_minmax(0,1fr)_292px] items-start">
        {/* 中栏：动态流 */}
        <section className="order-1 min-w-0 xl:order-2" aria-label="社区动态流">
          <div className="panel overflow-hidden">
            <div className="flex items-center justify-between gap-3 px-4 sm:px-5 pt-4 pb-3 border-b border-[var(--color-border)] flex-wrap">
              <div>
                <div className="eyebrow mb-1">// FEED</div>
                <h2 className="text-[17px] sm:text-[19px] font-bold tracking-tight">社区动态</h2>
              </div>
              <SegTabs
                items={SCOPE_TABS}
                value={scope}
                onChange={changeScope}
                ariaLabel="动态流范围"
              />
            </div>

            {items === null ? (
              <div
                role="status"
                aria-label="正在加载动态流"
                className="divide-y divide-[var(--color-border)]"
              >
                {Array.from({ length: 4 }).map((_, i) => (
                  <div key={i} className="flex items-start gap-3 px-[18px] py-[16px]">
                    <Skeleton className="h-10 w-10 rounded-[11px] shrink-0" />
                    <div className="min-w-0 flex-1 space-y-2">
                      <div className="flex items-center gap-2">
                        <Skeleton className="h-3 w-20" />
                        <Skeleton className="h-4 w-10 rounded" />
                        <Skeleton className="ml-auto h-3 w-14" />
                      </div>
                      <Skeleton className={i % 2 === 0 ? 'h-4 w-4/5' : 'h-4 w-3/5'} />
                      <Skeleton className="h-3 w-full" />
                      <Skeleton className="h-3 w-2/3" />
                      <div className="flex gap-3 pt-1">
                        <Skeleton className="h-3 w-10" />
                        <Skeleton className="h-3 w-10" />
                        <Skeleton className="h-3 w-10" />
                      </div>
                    </div>
                  </div>
                ))}
                <span className="sr-only">加载中…</span>
              </div>
            ) : feedError ? (
              <ErrorState
                title="动态流加载失败"
                description="可能是网络波动，请稍后重试。"
                onRetry={() => loadFeed(scope, 1)}
              />
            ) : items.length === 0 ? (
              renderScopeEmpty()
            ) : (
              <>
                <div className="divide-y divide-[var(--color-border)]">
                  {items.map((item) => (
                    <FeedCard key={`${scope}-${item.id}`} post={item} />
                  ))}
                </div>
                <div className="px-4 py-4 border-t border-[var(--color-border)] flex flex-col items-center gap-2">
                  {moreError && (
                    <p className="text-xs text-[var(--color-danger)]" role="alert">
                      加载更多失败，请重试。
                    </p>
                  )}
                  {page < totalPages ? (
                    <button
                      type="button"
                      onClick={loadMore}
                      disabled={loadingMore}
                      aria-busy={loadingMore || undefined}
                      className="btn-outline !px-5 !py-2 !text-xs w-full sm:w-auto min-w-[160px]"
                    >
                      {loadingMore ? (
                        <span
                          className="h-3.5 w-3.5 rounded-full border-2 border-current border-t-transparent animate-spin"
                          aria-hidden
                        />
                      ) : (
                        <Icon name="chevron-down" className="w-3.5 h-3.5" />
                      )}
                      {loadingMore ? '加载中…' : moreError ? '重新加载' : '加载更多'}
                    </button>
                  ) : (
                    <span className="font-mono text-[10px] tracking-[0.18em] uppercase text-[var(--color-text-muted)]">
                      — END OF FEED · 共 {formatCount(total)} 条 —
                    </span>
                  )}
                  <span className="text-[11px] text-[var(--color-text-muted)]">
                    已显示 {items.length} / {total} 条动态
                  </span>
                </div>
              </>
            )}
          </div>
        </section>

        {/* 右栏：签到 + 排行榜 */}
        <aside className="order-2 min-w-0 space-y-5 xl:order-3" aria-label="签到与排行榜">
          <CheckinCard />
          <LeaderboardPanel limit={5} compact showAllLink />
        </aside>

        {/* 左栏：圈子导航 */}
        <aside className="order-3 min-w-0 lg:col-span-2 xl:col-span-1 xl:order-1 xl:sticky xl:top-20" aria-label="圈子导航">
          <section className="panel overflow-hidden">
            <div className="px-4 pt-4 pb-3 border-b border-[var(--color-border)] flex items-center justify-between gap-2">
              <div>
                <div className="eyebrow mb-1">// CIRCLES</div>
                <h2 className="text-[15px] font-bold tracking-tight">我的圈子</h2>
              </div>
              <Link
                to="/circles"
                className="shrink-0 inline-flex items-center gap-0.5 text-xs text-[var(--color-primary)] hover:underline underline-offset-2"
              >
                广场
                <Icon name="chevron-right" className="w-3 h-3" />
              </Link>
            </div>

            {categoriesLoading && categories.length === 0 ? (
              <div role="status" aria-label="正在加载圈子" className="p-3 space-y-2">
                {Array.from({ length: 4 }).map((_, i) => (
                  <div key={i} className="flex items-center gap-2.5 px-1 py-1.5">
                    <Skeleton className="h-6 w-6 rounded-[8px] shrink-0" />
                    <Skeleton className={i % 2 ? 'h-3.5 w-20' : 'h-3.5 w-28'} />
                  </div>
                ))}
                <span className="sr-only">加载中…</span>
              </div>
            ) : categoriesError && categories.length === 0 ? (
              <ErrorState
                compact
                title="圈子加载失败"
                description="暂时无法获取圈子列表。"
                onRetry={() => void loadCategories(true)}
              />
            ) : categories.length === 0 ? (
              <p className="px-4 py-6 text-center text-xs text-[var(--color-text-muted)]">还没有圈子</p>
            ) : (
              <ul className="p-2 space-y-0.5 lg:grid lg:grid-cols-2 lg:gap-x-3 xl:block xl:space-y-0.5">
                {categories.map((c) => (
                  <li key={c.id} className="flex items-center gap-1 min-w-0">
                    <Link
                      to={`/category/${c.id}`}
                      className="min-w-0 flex-1 flex items-center gap-2.5 rounded-[9px] px-2 py-2 transition-colors hover:bg-[var(--color-bg-hover)]"
                    >
                      <CircleMark name={c.name} color={c.color} id={c.id} size={26} />
                      <span className="min-w-0 flex-1">
                        <span className="block truncate text-[13px] font-medium text-[var(--color-text-primary)]">
                          {c.name}
                        </span>
                        <span className="block font-mono text-[10px] text-[var(--color-text-muted)] tabular-nums">
                          {c.member_count ?? 0} 成员
                        </span>
                      </span>
                    </Link>
                    <JoinCircleButton
                      category={c}
                      size="sm"
                      className="!px-2 !py-1 !text-[10.5px] !rounded-[7px]"
                    />
                  </li>
                ))}
              </ul>
            )}

            <div className="border-t border-[var(--color-border)] px-4 py-2.5">
              <Link
                to="/circles"
                className="flex items-center justify-center gap-1.5 rounded-[9px] py-1.5 text-xs font-medium text-[var(--color-text-secondary)] transition-colors hover:bg-[var(--color-bg-hover)] hover:text-[var(--color-primary)]"
              >
                <Icon name="compass" className="w-3.5 h-3.5" />
                圈子广场
                <Icon name="arrow-up-right" className="w-3 h-3" />
              </Link>
            </div>
          </section>
        </aside>
      </div>
    </div>
  )
}

export default function Home() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  return isAuthed ? <Dashboard /> : <GuestLanding />
}
