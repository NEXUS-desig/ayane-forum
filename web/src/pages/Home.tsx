import { useCallback, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/authStore'
import { useCategoryStore } from '../stores/categoryStore'
import { useNotifyStore } from '../stores/notifyStore'
import { postApi } from '../api/post'
import type { Post } from '../types'
import PostCard from '../components/post/PostCard'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { PostListSkeleton } from '../components/common/Skeleton'
import Pagination from '../components/common/Pagination'
import Icon from '../components/common/Icon'
import { formatCount } from '../utils/format'

const PAGE_SIZE = 10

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
              <span className="tag tag-primary">AYANE FORUM · 2.0</span>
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
              绫音交流论坛是一个面向玩家的社区：讨论版本、分享攻略、约上队友，也记录那些不值一提但很快乐的小事。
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

          <div className="relative min-h-[260px] lg:min-h-[480px] overflow-hidden border-t lg:border-t-0 lg:border-l border-[var(--color-border)] bg-[#071120]">
            <img
              src="/bg2.jpg"
              alt=""
              className="absolute inset-0 w-full h-full object-cover object-[center_30%] opacity-90"
            />
            <div className="absolute inset-0 bg-[linear-gradient(180deg,rgba(5,14,29,.25)_0%,rgba(5,14,29,.05)_45%,rgba(5,14,29,.92)_100%)]" />
            <div className="absolute inset-0 grid-paper opacity-70" />
            <div className="corner-frame absolute inset-0" />
            <div className="absolute left-5 right-5 bottom-5 flex items-end justify-between gap-3">
              <div>
                <div className="font-mono text-[10px] tracking-[0.22em] text-[#9ccaff]">// SIGNAL LOCKED</div>
                <div className="mt-1.5 font-display text-lg font-extrabold text-white tracking-tight">
                  绫音交流论坛
                </div>
              </div>
              <div className="hidden sm:flex flex-col items-end gap-1 font-mono text-[10px] tracking-widest text-white/60">
                <span>OPEN CHANNEL</span>
                <span className="text-[var(--color-accent)]">1171 · ONLINE</span>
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

function Dashboard() {
  const user = useAuthStore((s) => s.user)
  const categories = useCategoryStore((s) => s.categories)
  const categoriesLoading = useCategoryStore((s) => s.loading)
  const categoriesError = useCategoryStore((s) => s.error)
  const loadCategories = useCategoryStore((s) => s.load)
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const msgUnread = useNotifyStore((s) => s.messageUnread) + useNotifyStore((s) => s.groupUnread)

  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [latestError, setLatestError] = useState(false)
  const [myTotal, setMyTotal] = useState<number | null>(null)
  const latestReqRef = useRef(0)

  useEffect(() => {
    loadCategories()
  }, [loadCategories])

  const loadLatest = useCallback(
    async (target = page) => {
      const req = ++latestReqRef.current
      setPosts(null)
      setLatestError(false)
      try {
        const res = await postApi.listLatest(target, PAGE_SIZE)
        if (req !== latestReqRef.current) return
        setPosts(res.data.list || [])
        setTotal(res.data.total)
      } catch {
        if (req !== latestReqRef.current) return
        setLatestError(true)
        setPosts([])
      }
    },
    [page],
  )

  useEffect(() => {
    loadLatest(page)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page])

  useEffect(() => {
    postApi
      .listByUser(1, 1)
      .then((res) => setMyTotal(res.data.total))
      .catch(() => setMyTotal(null))
  }, [])

  function changePage(next: number) {
    setPage(next)
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => {
      document.getElementById('latest-threads')?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
    }, 0)
  }

  const now = new Date()
  const hour = now.getHours()
  const greeting = hour < 6 ? '夜深了' : hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
  const dateLabel = `${now.getFullYear()}.${String(now.getMonth() + 1).padStart(2, '0')}.${String(now.getDate()).padStart(2, '0')}`
  const weekday = ['SUN', 'MON', 'TUE', 'WED', 'THU', 'FRI', 'SAT'][now.getDay()]
  const totalUnread = unreadCount + msgUnread
  const displayName = user?.nickname || user?.username || '玩家'

  return (
    <div className="page-enter space-y-8">
      {/* Greeting banner */}
      <section className="panel relative overflow-hidden grid-paper">
        <div className="absolute right-0 top-0 bottom-0 w-[46%] hidden md:block pointer-events-none overflow-hidden">
          <div className="absolute -right-16 -top-24 w-72 h-72 rounded-full border border-[var(--color-primary)]/25" />
          <div className="absolute -right-6 -top-10 w-48 h-48 rounded-full border border-[var(--color-primary)]/40" />
          <div className="absolute right-10 top-8 w-16 h-16 rounded-full border-2 border-[var(--color-accent)]/60" />
        </div>
        <div className="relative p-6 sm:p-8 flex flex-col lg:flex-row lg:items-end justify-between gap-7">
          <div className="min-w-0">
            <div className="flex items-center gap-2.5 mb-3">
              <span className="eyebrow">{dateLabel}</span>
              <span className="w-1 h-1 rounded-full bg-[var(--color-text-muted)]" />
              <span className="eyebrow-muted">{weekday}</span>
              <span className="w-1 h-1 rounded-full bg-[var(--color-text-muted)]" />
              <span className="eyebrow-muted">AYANE FORUM</span>
            </div>
            <h1 className="display-title text-[30px] sm:text-[38px]">
              {greeting}，<span className="text-[var(--color-primary)]">{displayName}</span>
            </h1>
            <p className="mt-3 text-sm text-[var(--color-text-secondary)] max-w-[46ch] leading-relaxed">
              看看社区里最近在聊什么，或者把你想说的话写成一篇新帖子。
            </p>
            <div className="mt-6 flex flex-wrap gap-2.5">
              <Link to="/post/new" className="btn-primary">
                <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
                发布新帖
              </Link>
              <Link to="/chat" className="btn-outline">
                <Icon name="chat" className="w-4 h-4" />
                查看消息
              </Link>
            </div>
          </div>

          <div className="grid grid-cols-3 gap-2.5 shrink-0 w-full lg:w-auto">
            <div className="stat !bg-[var(--color-bg-surface)]/80">
              <div className="stat__label">我的帖子</div>
              <div className="stat__value">{myTotal === null ? '—' : formatCount(myTotal)}</div>
            </div>
            <div className="stat !bg-[var(--color-bg-surface)]/80">
              <div className="stat__label">版块</div>
              <div className="stat__value">{formatCount(categories.length)}</div>
            </div>
            <div className="stat !bg-[var(--color-bg-surface)]/80">
              <div className="stat__label">未读</div>
              <div className={`stat__value ${totalUnread > 0 ? '!text-[var(--color-primary)]' : ''}`}>
                {formatCount(totalUnread)}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Categories */}
      <section>
        <div className="section-head">
          <div>
            <div className="eyebrow mb-1.5">// CHANNELS</div>
            <h2 className="section-title">选择版块</h2>
          </div>
          <span className="eyebrow-muted hidden sm:block">{String(categories.length).padStart(2, '0')} CHANNELS</span>
        </div>
        {categoriesLoading && categories.length === 0 ? (
          <div className="grid grid-cols-2 gap-3 sm:gap-3.5 lg:grid-cols-3" role="status" aria-label="正在加载版块">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="category-card">
                <div className="skeleton h-3 w-8 rounded" />
                <div className="space-y-2">
                  <div className="skeleton h-4 w-24 rounded" />
                  <div className="skeleton h-3 w-full rounded" />
                </div>
              </div>
            ))}
          </div>
        ) : categoriesError && categories.length === 0 ? (
          <div className="panel">
            <ErrorState compact title="版块加载失败" description="暂时无法获取版块列表。" onRetry={() => loadCategories(true)} />
          </div>
        ) : categories.length === 0 ? (
          <div className="panel">
            <Empty title="还没有版块" description="管理员创建版块后会显示在这里" />
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-3 sm:gap-3.5 lg:grid-cols-3">
            {categories.map((cat, i) => (
              <Link key={cat.id} to={`/category/${cat.id}`} className="category-card group">
                <div className="flex items-start justify-between gap-3">
                  <span className="font-mono text-[11px] text-[var(--color-primary)] tracking-widest">
                    {String(i + 1).padStart(2, '0')}
                  </span>
                  <Icon name="arrow-up-right" className="category-card__arrow w-[18px] h-[18px]" />
                </div>
                <div>
                  <h3 className="text-[16px] font-bold tracking-tight mb-1.5">{cat.name}</h3>
                  <p className="text-xs leading-relaxed text-[var(--color-text-secondary)] line-clamp-2 min-h-[2.6em]">
                    {cat.description || '暂无简介'}
                  </p>
                  <div className="mt-3 pt-3 border-t border-[var(--color-border)] flex items-center justify-between font-mono text-[10.5px] text-[var(--color-text-muted)]">
                    <span>帖子 {cat.post_count}</span>
                    <span className="hidden text-[var(--color-text-secondary)] transition-colors group-hover:text-[var(--color-primary)] sm:inline">
                      进入版块
                    </span>
                  </div>
                </div>
              </Link>
            ))}
          </div>
        )}
      </section>

      {/* Latest + side */}
      <section id="latest-threads" className="grid scroll-mt-20 xl:grid-cols-[minmax(0,1fr)_300px] gap-6 items-start">
        <div>
          <div className="section-head">
            <div>
              <div className="eyebrow mb-1.5">// LATEST THREADS</div>
              <h2 className="section-title">最新讨论</h2>
            </div>
            <Link to="/post/new" className="btn-ghost text-xs">
              <Icon name="plus" className="w-3.5 h-3.5" />
              发帖
            </Link>
          </div>
          {posts === null ? (
            <PostListSkeleton rows={5} />
          ) : latestError ? (
            <div className="panel">
              <ErrorState
                title="讨论列表加载失败"
                description="可能是网络波动，帖子的内容还在原处。"
                onRetry={() => loadLatest()}
              />
            </div>
          ) : posts.length === 0 ? (
            <div className="panel">
              <Empty
                title="还没有帖子"
                description="成为第一个发帖的人吧"
                action={
                  <Link to="/post/new" className="btn-primary">
                    发布第一篇帖子
                  </Link>
                }
              />
            </div>
          ) : (
            <div className="panel overflow-hidden">
              {posts.map((p, i) => (
                <PostCard key={p.id} post={p} showCategory index={(page - 1) * PAGE_SIZE + i} />
              ))}
              <Pagination page={page} total={total} size={PAGE_SIZE} onChange={changePage} />
            </div>
          )}
        </div>

        <aside className="space-y-4 xl:sticky xl:top-20">
          <div className="panel p-5">
            <div className="eyebrow-muted mb-4">// QUICK ACCESS</div>
            <div className="space-y-1">
              <Link to="/profile" className="nav-item !py-2.5">
                <Icon name="user" className="w-4 h-4" />
                <span className="flex-1">个人中心</span>
                <Icon name="chevron-right" className="w-3.5 h-3.5 opacity-50" />
              </Link>
              <Link to="/profile/favorites" className="nav-item !py-2.5">
                <Icon name="star" className="w-4 h-4" />
                <span className="flex-1">我的收藏</span>
                <Icon name="chevron-right" className="w-3.5 h-3.5 opacity-50" />
              </Link>
              <Link to="/notifications" className="nav-item !py-2.5">
                <Icon name="bell" className="w-4 h-4" />
                <span className="flex-1">通知中心</span>
                {unreadCount > 0 && <span className="badge-count">{unreadCount > 99 ? '99+' : unreadCount}</span>}
              </Link>
              <Link to="/chat" className="nav-item !py-2.5">
                <Icon name="chat" className="w-4 h-4" />
                <span className="flex-1">私信与群聊</span>
                {msgUnread > 0 && <span className="badge-count">{msgUnread > 99 ? '99+' : msgUnread}</span>}
              </Link>
              {user && user.role >= 2 && (
                <Link to="/admin" className="nav-item !py-2.5">
                  <Icon name="shield" className="w-4 h-4" />
                  <span className="flex-1">管理后台</span>
                  <Icon name="chevron-right" className="w-3.5 h-3.5 opacity-50" />
                </Link>
              )}
            </div>
          </div>

          <div className="panel p-5 relative overflow-hidden hatch">
            <div className="eyebrow mb-2">// NOTICE</div>
            <p className="text-[13px] leading-relaxed text-[var(--color-text-secondary)]">
              友善讨论，不发广告，不剧透不引战。好的帖子值得被认真回复。
            </p>
            <div className="mt-4 font-mono text-[10px] tracking-widest text-[var(--color-text-muted)]">
              AYANE FORUM · COMMUNITY RULES
            </div>
          </div>
        </aside>
      </section>
    </div>
  )
}

export default function Home() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  return isAuthed ? <Dashboard /> : <GuestLanding />
}
