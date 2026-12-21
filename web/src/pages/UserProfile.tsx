import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import clsx from 'clsx'
import toast from 'react-hot-toast'
import { userApi } from '../api/user'
import type { FeedAuthor, PageResult, Post, UserProfileData } from '../types'
import { useAuthStore } from '../stores/authStore'
import PostCard from '../components/post/PostCard'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { PostListSkeleton, Skeleton } from '../components/common/Skeleton'
import Icon from '../components/common/Icon'
import Avatar from '../components/common/Avatar'
import LevelBadge from '../components/common/LevelBadge'
import ExpProgress from '../components/common/ExpProgress'
import Pagination from '../components/common/Pagination'
import Modal from '../components/common/Modal'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatCount, formatTime } from '../utils/format'
import { userColor } from '../utils/avatar'

const ROLE_LABEL: Record<number, string> = { 0: '成员', 1: '版主', 2: '管理员' }
const POST_PAGE_SIZE = 10
const FOLLOW_PAGE_SIZE = 20

type FollowKind = 'followers' | 'following'

/** 粉丝 / 关注列表弹窗（分页）。 */
function FollowListModal({
  userId,
  kind,
  onClose,
}: {
  userId: number
  kind: FollowKind
  onClose: () => void
}) {
  const [data, setData] = useState<PageResult<FeedAuthor> | null>(null)
  const [error, setError] = useState(false)
  const [page, setPage] = useState(1)
  const reqRef = useRef(0)

  function load(targetPage: number) {
    const req = ++reqRef.current
    setData(null)
    setError(false)
    const fn = kind === 'followers' ? userApi.followers : userApi.following
    fn(userId, targetPage, FOLLOW_PAGE_SIZE)
      .then((res) => {
        if (req !== reqRef.current) return
        setData(res.data)
        setPage(targetPage)
      })
      .catch(() => {
        if (req !== reqRef.current) return
        setError(true)
      })
  }

  useEffect(() => {
    load(1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [kind, userId])

  const items = data?.items || []

  return (
    <Modal title={kind === 'followers' ? '粉丝' : '关注'} onClose={onClose} width="sm">
      {data === null && !error ? (
        <div role="status" aria-label="正在加载用户列表" className="space-y-3 py-1">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="flex items-center gap-3">
              <Skeleton className="h-9 w-9 rounded-[10px] shrink-0" />
              <div className="flex-1 space-y-1.5">
                <Skeleton className={i % 2 ? 'h-3.5 w-24' : 'h-3.5 w-32'} />
                <Skeleton className="h-3 w-16" />
              </div>
            </div>
          ))}
          <span className="sr-only">加载中…</span>
        </div>
      ) : error ? (
        <ErrorState compact title="列表加载失败" description="暂时无法获取用户列表。" onRetry={() => load(page)} />
      ) : items.length === 0 ? (
        <p className="py-8 text-center text-sm text-[var(--color-text-muted)]">
          {kind === 'followers' ? '还没有粉丝' : '还没有关注任何人'}
        </p>
      ) : (
        <>
          <ul className="max-h-[360px] overflow-y-auto -mx-1 divide-y divide-[var(--color-border)]">
            {items.map((u) => (
              <li key={u.id}>
                <Link
                  to={`/user/${u.id}`}
                  onClick={onClose}
                  className="flex items-center gap-3 rounded-[9px] px-1 py-2.5 transition-colors hover:bg-[var(--color-bg-hover)]"
                >
                  <Avatar user={u} size={36} />
                  <span className="min-w-0 flex-1">
                    <span className="flex items-center gap-1.5">
                      <span className="truncate text-[13.5px] font-semibold text-[var(--color-text-primary)]">
                        {u.nickname || u.username}
                      </span>
                      <LevelBadge level={u.level} />
                    </span>
                    <span className="block truncate font-mono text-[11px] text-[var(--color-text-muted)]">
                      @{u.username}
                    </span>
                  </span>
                  <Icon name="chevron-right" className="w-3.5 h-3.5 text-[var(--color-text-muted)] shrink-0" />
                </Link>
              </li>
            ))}
          </ul>
          {data && data.total > FOLLOW_PAGE_SIZE && (
            <div className="-mx-5 mt-2 border-t border-[var(--color-border)]">
              <Pagination
                page={data.page}
                total={data.total}
                size={data.page_size || FOLLOW_PAGE_SIZE}
                onChange={(p) => load(p)}
              />
            </div>
          )}
        </>
      )}
    </Modal>
  )
}

/** 公开用户主页：资料、关注、统计与最近帖子。 */
export default function UserProfile() {
  const { id } = useParams()
  const location = useLocation()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const userId = Number(id)
  const validId = Number.isInteger(userId) && userId > 0

  const [data, setData] = useState<UserProfileData | null>(null)
  const [error, setError] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)
  const [followPending, setFollowPending] = useState(false)
  const [followModal, setFollowModal] = useState<FollowKind | null>(null)

  // 帖子列表（在 recent_posts 基础上支持加载更多）
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [postsTotal, setPostsTotal] = useState(0)
  const [postsPage, setPostsPage] = useState(1)
  const [postsLoading, setPostsLoading] = useState(false)
  const [postsError, setPostsError] = useState(false)
  const postsReqRef = useRef(0)

  useDocumentTitle(
    data ? `${data.user.nickname || data.user.username} 的主页` : '玩家主页',
  )

  useEffect(() => {
    if (!validId) {
      setError(true)
      setData(null)
      return
    }
    let cancelled = false
    setData(null)
    setError(false)
    setPosts(null)
    setPostsError(false)
    setPostsPage(1)
    setPostsLoading(false)
    postsReqRef.current++
    userApi
      .getPublic(userId)
      .then((res) => {
        if (cancelled) return
        const d = res.data
        setData(d)
        setPosts(d.recent_posts || [])
        setPostsTotal(d.stats?.posts ?? res.data.recent_posts?.length ?? 0)
      })
      .catch(() => {
        if (cancelled) return
        setError(true)
      })
    return () => {
      cancelled = true
    }
  }, [userId, validId, reloadKey])

  async function toggleFollow() {
    if (!data || followPending) return
    setFollowPending(true)
    try {
      const res = data.is_following
        ? await userApi.unfollow(data.user.id)
        : await userApi.follow(data.user.id)
      setData((prev) =>
        prev
          ? {
              ...prev,
              is_following: res.data.following,
              user: { ...prev.user, followers_count: res.data.followers_count },
            }
          : prev,
      )
      toast.success(res.data.following ? '已关注，新动态会出现在关注流' : '已取消关注')
    } catch {
      /* 拦截器已提示 */
    } finally {
      setFollowPending(false)
    }
  }

  async function loadMorePosts() {
    if (!data || postsLoading || !posts) return
    const next = postsPage + 1
    const req = ++postsReqRef.current
    setPostsLoading(true)
    setPostsError(false)
    try {
      const res = await userApi.publicPosts(data.user.id, next, POST_PAGE_SIZE)
      if (req !== postsReqRef.current) return
      const more = res.data.items || []
      setPosts((prev) => {
        const existing = prev || []
        const seen = new Set(existing.map((p) => p.id))
        return [...existing, ...more.filter((p) => !seen.has(p.id))]
      })
      setPostsTotal(res.data.total ?? postsTotal)
      setPostsPage(next)
    } catch {
      if (req === postsReqRef.current) setPostsError(true)
    } finally {
      if (req === postsReqRef.current) setPostsLoading(false)
    }
  }

  if (!validId || (error && !data)) {
    return (
      <div className="panel mx-auto max-w-2xl">
        <ErrorState
          title={validId ? '玩家主页加载失败' : '玩家不存在'}
          description={
            validId
              ? '可能是网络波动，或这位玩家暂时无法访问。'
              : '链接中的用户编号无效，请检查后重试。'
          }
          onRetry={validId ? () => setReloadKey((k) => k + 1) : undefined}
          action={
            <Link to="/" className="btn-outline !py-2 !px-4 !text-xs">
              返回首页
            </Link>
          }
        />
      </div>
    )
  }

  if (!data) {
    return (
      <div className="page-enter space-y-5" role="status" aria-label="正在加载玩家主页">
        <div className="panel overflow-hidden">
          <Skeleton className="h-24 w-full !rounded-none" />
          <div className="p-5 sm:p-7 pt-0">
            <div className="flex items-end gap-4 -mt-10">
              <Skeleton className="h-[88px] w-[88px] !rounded-[22px] shrink-0" />
              <div className="flex-1 space-y-2 pb-1">
                <Skeleton className="h-5 w-36" />
                <Skeleton className="h-3 w-24" />
              </div>
            </div>
            <div className="mt-5 space-y-2">
              <Skeleton className="h-3 w-2/3" />
              <Skeleton className="h-3 w-1/3" />
            </div>
          </div>
        </div>
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_280px]">
          <PostListSkeleton rows={4} />
          <div className="panel p-5 space-y-3">
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-16 w-full rounded-[10px]" />
            <Skeleton className="h-9 w-full rounded-[9px]" />
          </div>
        </div>
        <span className="sr-only">加载中…</span>
      </div>
    )
  }

  const u = data.user
  const displayName = u.nickname || u.username
  const roleLabel = ROLE_LABEL[u.role ?? 0] || '成员'
  const avatarAccent = userColor(u)
  const hasExpProgress =
    typeof u.next_level_exp === 'number' || typeof u.progress === 'number'
  const nextLevelExp = u.next_level_exp
  const expProgress = u.progress
  const canLoadMore = !!posts && posts.length < postsTotal

  return (
    <div className="page-enter space-y-5">
      <div className="flex items-center gap-2 text-xs text-[var(--color-text-muted)] flex-wrap">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span className="text-[var(--color-text-secondary)]">玩家主页</span>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span className="text-[var(--color-text-secondary)] truncate max-w-[14em]">{displayName}</span>
      </div>

      {/* 资料卡 */}
      <header className="panel overflow-hidden">
        <div className="relative h-24 sm:h-28 grid-paper border-b border-[var(--color-border)] bg-[var(--color-bg-raised)] overflow-hidden">
          <span
            className="absolute inset-0 opacity-[0.18] pointer-events-none"
            style={{ background: `radial-gradient(120% 140% at 0% 0%, ${avatarAccent} 0%, transparent 62%)` }}
            aria-hidden
          />
          <div className="corner-frame absolute inset-0" aria-hidden />
          <div className="absolute right-5 top-4 font-mono text-[10px] tracking-[0.22em] text-[var(--color-text-muted)]">
            // PLAYER PROFILE · ID {String(u.id).padStart(4, '0')}
          </div>
        </div>

        <div className="relative px-5 sm:px-7 pb-6">
          <div className="flex flex-col sm:flex-row sm:items-end gap-4 -mt-10 sm:-mt-11">
            <div className="relative shrink-0 self-start sm:self-auto">
              <Avatar user={u} size={88} ring className="!rounded-[22px] border-4 !border-[var(--color-bg-surface)]" />
              {u.level > 0 && (
                <span className="absolute -bottom-2 left-1/2 -translate-x-1/2 rounded-full border border-[var(--color-border)] bg-[var(--color-bg-surface)] px-1.5 py-0.5">
                  <LevelBadge level={u.level} />
                </span>
              )}
            </div>

            <div className="min-w-0 flex-1 sm:pb-1">
              <div className="flex items-center gap-2 flex-wrap">
                <h1 className="display-title text-[24px] sm:text-[28px] leading-tight truncate max-w-full">
                  {displayName}
                </h1>
                <span className="tag">{roleLabel}</span>
                {data.is_self && <span className="tag tag-primary">这是你</span>}
              </div>
              <div className="mt-1 flex items-center gap-2 flex-wrap font-mono text-[11.5px] text-[var(--color-text-muted)]">
                <span>@{u.username}</span>
                <span className="opacity-50" aria-hidden>·</span>
                <span>加入于 {formatTime(u.created_at).slice(0, 10)}</span>
              </div>
            </div>

            <div className="flex items-center gap-2 shrink-0">
              {data.is_self ? (
                <Link to="/profile" className="btn-outline !py-2 !px-4 !text-[13px]">
                  <Icon name="edit" className="w-3.5 h-3.5" />
                  编辑资料
                </Link>
              ) : !isAuthed ? (
                <Link
                  to="/login"
                  state={{ from: location }}
                  className="btn-primary !py-2 !px-5 !text-[13px]"
                >
                  <Icon name="plus" className="w-3.5 h-3.5" strokeWidth={2} />
                  关注
                </Link>
              ) : (
                <button
                  type="button"
                  onClick={toggleFollow}
                  disabled={followPending}
                  aria-pressed={data.is_following}
                  aria-busy={followPending || undefined}
                  className={clsx(
                    '!py-2 !px-5 !text-[13px] min-w-[96px]',
                    data.is_following ? 'btn-ghost' : 'btn-primary',
                  )}
                >
                  {followPending ? (
                    <span
                      className="h-3.5 w-3.5 rounded-full border-2 border-current border-t-transparent animate-spin"
                      aria-hidden
                    />
                  ) : (
                    <Icon name={data.is_following ? 'check' : 'plus'} className="w-3.5 h-3.5" strokeWidth={2} />
                  )}
                  {data.is_following ? '已关注' : '关注'}
                </button>
              )}
            </div>
          </div>

          <p
            className={clsx(
              'mt-4 text-[13.5px] leading-relaxed break-words',
              u.signature ? 'text-[var(--color-text-secondary)]' : 'text-[var(--color-text-muted)]',
            )}
          >
            {u.signature || '这位玩家还没有写下签名。'}
          </p>

          <div className="mt-4 flex items-center gap-5 flex-wrap text-[13px]">
            <button
              type="button"
              onClick={() => setFollowModal('following')}
              className="group inline-flex items-baseline gap-1.5 rounded-sm hover:text-[var(--color-primary)] transition-colors"
              aria-label={`查看关注列表，共 ${u.following_count ?? 0} 人`}
            >
              <strong className="font-mono text-[16px] font-bold tabular-nums text-[var(--color-text-primary)] group-hover:text-[var(--color-primary)]">
                {formatCount(u.following_count ?? 0)}
              </strong>
              <span className="text-[var(--color-text-muted)] group-hover:text-[var(--color-primary)]">关注</span>
            </button>
            <button
              type="button"
              onClick={() => setFollowModal('followers')}
              className="group inline-flex items-baseline gap-1.5 rounded-sm hover:text-[var(--color-primary)] transition-colors"
              aria-label={`查看粉丝列表，共 ${u.followers_count ?? 0} 人`}
            >
              <strong className="font-mono text-[16px] font-bold tabular-nums text-[var(--color-text-primary)] group-hover:text-[var(--color-primary)]">
                {formatCount(u.followers_count ?? 0)}
              </strong>
              <span className="text-[var(--color-text-muted)] group-hover:text-[var(--color-primary)]">粉丝</span>
            </button>
            <span className="inline-flex items-baseline gap-1.5">
              <strong className="font-mono text-[16px] font-bold tabular-nums text-[var(--color-text-primary)]">
                {formatCount(u.exp ?? 0)}
              </strong>
              <span className="text-[var(--color-text-muted)]">经验</span>
            </span>
          </div>
        </div>
      </header>

      <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_280px] items-start">
        {/* 最近帖子 */}
        <section className="order-2 lg:order-1 min-w-0" aria-label="最近帖子">
          <div className="section-head !mb-3">
            <div>
              <div className="eyebrow mb-1">// RECENT POSTS</div>
              <h2 className="section-title">最近帖子</h2>
            </div>
            <span className="eyebrow-muted">{formatCount(postsTotal)} TOTAL</span>
          </div>

          {posts === null ? (
            <PostListSkeleton rows={4} />
          ) : posts.length === 0 ? (
            <div className="panel">
              <Empty
                title="还没有发布过帖子"
                description={data.is_self ? '去发第一篇帖子，记录你的想法吧。' : '这位玩家暂时还没有发帖。'}
                action={
                  data.is_self ? (
                    <Link to="/post/new" className="btn-primary !py-2 !px-4 !text-xs">
                      <Icon name="plus" className="w-3.5 h-3.5" />
                      发布新帖
                    </Link>
                  ) : undefined
                }
              />
            </div>
          ) : (
            <div className="panel overflow-hidden">
              {posts.map((p, i) => (
                <PostCard key={p.id} post={p} index={i} showCategory />
              ))}
              <div className="border-t border-[var(--color-border)] px-4 py-3.5 flex flex-col items-center gap-2">
                {postsError && (
                  <p className="text-xs text-[var(--color-danger)]" role="alert">
                    加载更多帖子失败，请重试。
                  </p>
                )}
                {canLoadMore ? (
                  <button
                    type="button"
                    onClick={loadMorePosts}
                    disabled={postsLoading}
                    aria-busy={postsLoading || undefined}
                    className="btn-outline !px-5 !py-2 !text-xs min-w-[150px]"
                  >
                    {postsLoading ? (
                      <span
                        className="h-3.5 w-3.5 rounded-full border-2 border-current border-t-transparent animate-spin"
                        aria-hidden
                      />
                    ) : (
                      <Icon name="chevron-down" className="w-3.5 h-3.5" />
                    )}
                    {postsLoading ? '加载中…' : postsError ? '重新加载' : '加载更多'}
                  </button>
                ) : (
                  <span className="font-mono text-[10px] tracking-[0.18em] uppercase text-[var(--color-text-muted)]">
                    — 已显示全部 {posts.length} 篇帖子 —
                  </span>
                )}
              </div>
            </div>
          )}
        </section>

        {/* 侧栏：统计 + 等级 */}
        <aside className="order-1 lg:order-2 min-w-0 lg:sticky lg:top-20 space-y-4" aria-label="玩家数据">
          <section className="panel p-5">
            <div className="eyebrow-muted mb-3.5">// STATS</div>
            <div className="grid grid-cols-3 gap-2">
              {[
                { label: '发帖', value: data.stats?.posts ?? 0, icon: 'file' as const },
                { label: '评论', value: data.stats?.comments ?? 0, icon: 'message' as const },
                { label: '获赞', value: data.stats?.likes_received ?? 0, icon: 'heart' as const },
              ].map((s) => (
                <div key={s.label} className="soft-panel px-2.5 py-3 text-center">
                  <Icon name={s.icon} className="w-3.5 h-3.5 mx-auto text-[var(--color-text-muted)]" />
                  <div className="mt-1.5 font-mono text-[19px] font-bold leading-none tabular-nums text-[var(--color-text-primary)]">
                    {formatCount(s.value)}
                  </div>
                  <div className="mt-1 text-[10.5px] text-[var(--color-text-muted)]">{s.label}</div>
                </div>
              ))}
            </div>

            <div className="mt-4 pt-4 border-t border-[var(--color-border)]">
              <div className="eyebrow-muted mb-2.5">// LEVEL</div>
              {hasExpProgress ? (
                <ExpProgress
                  level={u.level}
                  exp={u.exp}
                  nextLevelExp={nextLevelExp ?? 0}
                  progress={expProgress}
                />
              ) : (
                <div className="flex items-center justify-between gap-2">
                  <LevelBadge level={u.level} />
                  <span className="font-mono text-[11px] text-[var(--color-text-muted)] tabular-nums">
                    累计 {formatCount(u.exp ?? 0)} EXP
                  </span>
                </div>
              )}
            </div>
          </section>

          <section className="panel p-5">
            <div className="eyebrow-muted mb-3.5">// INFO</div>
            <dl className="space-y-2.5 text-[12.5px]">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--color-text-muted)]">身份</dt>
                <dd className="text-[var(--color-text-secondary)] font-medium">{roleLabel}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--color-text-muted)]">加入时间</dt>
                <dd className="text-[var(--color-text-secondary)] font-mono text-[11.5px]">
                  {formatTime(u.created_at).slice(0, 10)}
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--color-text-muted)]">玩家编号</dt>
                <dd className="text-[var(--color-text-secondary)] font-mono text-[11.5px]">
                  #{String(u.id).padStart(4, '0')}
                </dd>
              </div>
            </dl>
          </section>
        </aside>
      </div>

      {followModal && (
        <FollowListModal userId={u.id} kind={followModal} onClose={() => setFollowModal(null)} />
      )}
    </div>
  )
}
