import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { notificationApi } from '../api/notification'
import { useNotifyStore } from '../stores/notifyStore'
import type { Notification } from '../types'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { NotificationSkeleton } from '../components/common/Skeleton'
import Pagination from '../components/common/Pagination'
import Avatar from '../components/common/Avatar'
import Icon, { type IconName } from '../components/common/Icon'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatRelative } from '../utils/format'

const PAGE_SIZE = 20

// 通知类型映射
const NOTIF_TYPE_META: Record<number, { label: string; icon: IconName; color: string }> = {
  1: { label: '回复', icon: 'message', color: 'var(--color-primary)' },
  2: { label: '点赞', icon: 'heart', color: 'var(--color-danger)' },
  3: { label: '收藏', icon: 'star', color: 'var(--color-accent)' },
  4: { label: '新回复', icon: 'bell', color: 'var(--color-accent-online)' },
  5: { label: '系统', icon: 'sparkle', color: 'var(--color-text-secondary)' },
}

export default function Notifications() {
  const [list, setList] = useState<Notification[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [error, setError] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)
  const [markingAll, setMarkingAll] = useState(false)
  const [markingIds, setMarkingIds] = useState<Set<number>>(new Set())
  const setUnread = useNotifyStore((s) => s.setUnread)
  const decrement = useNotifyStore((s) => s.decrement)
  useDocumentTitle(total > 0 ? `未读通知（${total}）` : '通知')

  const load = useCallback(() => {
    let cancelled = false
    setList(null)
    setError(false)
    notificationApi
      .listUnread(page, PAGE_SIZE)
      .then((res) => {
        if (cancelled) return
        setList(res.data.list || [])
        setTotal(res.data.total)
        setUnread('unreadCount', res.data.total || 0)
      })
      .catch(() => {
        if (cancelled) return
        setList([])
        setError(true)
      })
    return () => {
      cancelled = true
    }
  }, [page, setUnread])

  useEffect(() => load(), [load, reloadKey])

  async function handleMarkRead(n: Notification) {
    setMarkingIds((ids) => new Set(ids).add(n.id))
    try {
      await notificationApi.markRead(n.id)
      setList((l) => (l ? l.filter((x) => x.id !== n.id) : l))
      setTotal((t) => Math.max(0, t - 1))
      decrement('unreadCount', 1)
      if (list && list.length === 1 && page > 1) setPage(page - 1)
    } catch {
      toast.error('标记失败')
    } finally {
      setMarkingIds((ids) => {
        const next = new Set(ids)
        next.delete(n.id)
        return next
      })
    }
  }

  async function handleMarkAllRead() {
    setMarkingAll(true)
    try {
      await notificationApi.markAllRead()
      setList([])
      setTotal(0)
      setUnread('unreadCount', 0)
      toast.success('已全部标记为已读')
    } catch {
      toast.error('操作失败')
    } finally {
      setMarkingAll(false)
    }
  }

  function changePage(next: number) {
    setPage(next)
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => {
      document.getElementById('notification-list')?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
    }, 0)
  }

  // 跳转目标
  function targetLink(n: Notification): string | null {
    if (!n.target_type || !n.target_id) return null
    if (n.target_type === 'post') return `/post/${n.target_id}`
    if (n.target_type === 'comment') return `/post/${n.target_id}`
    return null
  }

  return (
    <div className="page-enter max-w-[920px] mx-auto space-y-5">
      <div className="flex items-end justify-between gap-4 flex-wrap">
        <div>
          <div className="eyebrow mb-2">// INBOX</div>
          <h1 className="page-title flex items-center gap-3">
            未读通知
            {total > 0 && (
              <span className="rounded-md bg-[var(--color-primary-soft)] px-2 py-0.5 font-mono text-sm font-semibold text-[var(--color-primary)]">
                {total}
              </span>
            )}
          </h1>
          <p className="mt-1.5 text-sm text-[var(--color-text-secondary)]">
            只显示尚未读的通知。打开或标为已读后，它会从这里移除。
          </p>
        </div>
        {list && list.length > 0 && (
          <button
            onClick={handleMarkAllRead}
            disabled={markingAll}
            aria-busy={markingAll || undefined}
            className="btn-outline !py-2 !px-3.5 !text-xs"
          >
            <Icon name="check" className="w-3.5 h-3.5" />
            {markingAll ? '处理中...' : '全部标为已读'}
          </button>
        )}
      </div>

      {list === null ? (
        <NotificationSkeleton rows={5} />
      ) : error ? (
        <div className="panel">
          <ErrorState
            title="通知加载失败"
            description="收件箱暂时无法同步，请稍后再试。"
            onRetry={() => setReloadKey((n) => n + 1)}
          />
        </div>
      ) : list.length === 0 ? (
        <div className="panel">
          <Empty
            title="没有未读通知"
            description="这里很干净，去逛逛帖子吧"
            action={<Link to="/" className="btn-outline !text-xs">回到首页</Link>}
          />
        </div>
      ) : (
        <div className="panel overflow-hidden scroll-mt-20" id="notification-list">
          {list.map((n) => {
            const meta = NOTIF_TYPE_META[n.type] || NOTIF_TYPE_META[5]
            const link = targetLink(n)
            const actorName = n.actor?.nickname || n.actor?.username
            const marking = markingIds.has(n.id)
            const body = (
              <>
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span className="tag" style={{ color: meta.color }}>{meta.label}</span>
                  <span className="h-1 w-1 rounded-full bg-[var(--color-primary)]" aria-hidden />
                  <span className="text-[11px] text-[var(--color-text-muted)]">{formatRelative(n.created_at)}</span>
                  <span className="sr-only">未读通知</span>
                </div>
                <p className="mt-1.5 break-words text-sm leading-relaxed text-[var(--color-text-primary)] group-hover:text-[var(--color-primary)] transition-colors">
                  {n.content || `${actorName || '系统'} 触发了一条${meta.label}通知`}
                </p>
              </>
            )
            return (
              <div
                key={n.id}
                className="group flex items-start gap-3 border-b border-[var(--color-border)] px-4 py-4 transition-colors last:border-b-0 hover:bg-[var(--color-bg-hover)] sm:gap-3.5 sm:px-5"
              >
                <span className="relative shrink-0">
                  {n.actor ? (
                    n.actor.id ? (
                      <Link
                        to={`/user/${n.actor.id}`}
                        onClick={() => handleMarkRead(n)}
                        className="block rounded-[11px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
                        aria-label={`查看 ${n.actor.nickname || n.actor.username} 的主页`}
                      >
                        <Avatar user={n.actor} size={40} />
                      </Link>
                    ) : (
                      <Avatar user={n.actor} size={40} />
                    )
                  ) : (
                    <span
                      className="grid h-10 w-10 place-items-center rounded-[11px]"
                      style={{ backgroundColor: `color-mix(in srgb, ${meta.color} 14%, transparent)`, color: meta.color }}
                    >
                      <Icon name={meta.icon} className="h-[18px] w-[18px]" />
                    </span>
                  )}
                  <span
                    className="absolute -bottom-1 -right-1 grid h-[19px] w-[19px] place-items-center rounded-full border-2 border-[var(--color-bg-surface)]"
                    style={{ backgroundColor: `color-mix(in srgb, ${meta.color} 20%, var(--color-bg-surface))`, color: meta.color }}
                    aria-hidden
                  >
                    <Icon name={meta.icon} className="h-[9px] w-[9px]" strokeWidth={2} />
                  </span>
                </span>

                <div className="min-w-0 flex-1">
                  {link ? (
                    <Link to={link} onClick={() => handleMarkRead(n)} className="block rounded-sm">
                      {body}
                    </Link>
                  ) : (
                    <div>{body}</div>
                  )}
                </div>

                <div className="flex shrink-0 items-center gap-0.5">
                  <button
                    onClick={() => handleMarkRead(n)}
                    disabled={marking}
                    className="icon-btn"
                    title="标为已读"
                    aria-label={`将来自 ${actorName || '系统'} 的通知标为已读`}
                  >
                    {marking ? (
                      <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent" />
                    ) : (
                      <Icon name="check" className="h-4 w-4" />
                    )}
                  </button>
                  {link && (
                    <Link
                      to={link}
                      onClick={() => handleMarkRead(n)}
                      className="icon-btn hidden sm:inline-flex"
                      aria-label="打开通知"
                      tabIndex={-1}
                    >
                      <Icon name="chevron-right" className="h-4 w-4" />
                    </Link>
                  )}
                </div>
              </div>
            )
          })}
          <Pagination page={page} total={total} size={PAGE_SIZE} onChange={changePage} />
        </div>
      )}
    </div>
  )
}
