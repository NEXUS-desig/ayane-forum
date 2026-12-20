import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { notificationApi } from '../api/notification'
import { useNotifyStore } from '../stores/notifyStore'
import type { Notification } from '../types'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import Avatar from '../components/common/Avatar'
import Icon, { type IconName } from '../components/common/Icon'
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
  const [markingAll, setMarkingAll] = useState(false)
  const setUnread = useNotifyStore((s) => s.setUnread)
  const decrement = useNotifyStore((s) => s.decrement)

  const load = useCallback(() => {
    notificationApi
      .listUnread(page, PAGE_SIZE)
      .then((res) => {
        setList(res.data.list || [])
        setTotal(res.data.total)
        setUnread('unreadCount', res.data.total || 0)
      })
      .catch(() => setList([]))
  }, [page, setUnread])

  useEffect(() => {
    load()
  }, [load])

  async function handleMarkRead(n: Notification) {
    try {
      await notificationApi.markRead(n.id)
      setList((l) => (l ? l.filter((x) => x.id !== n.id) : l))
      setTotal((t) => Math.max(0, t - 1))
      decrement('unreadCount', 1)
    } catch {
      toast.error('标记失败')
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
            通知
            {total > 0 && (
              <span className="font-mono text-sm font-semibold px-2 py-0.5 rounded-md bg-[var(--color-primary-soft)] text-[var(--color-primary)]">
                {total}
              </span>
            )}
          </h1>
          <p className="mt-1.5 text-sm text-[var(--color-text-secondary)]">有人回复、点赞或收藏时，会出现在这里。</p>
        </div>
        {list && list.length > 0 && (
          <button onClick={handleMarkAllRead} disabled={markingAll} className="btn-outline !py-2 !px-3.5 !text-xs">
            <Icon name="check" className="w-3.5 h-3.5" />
            {markingAll ? '处理中...' : '全部标为已读'}
          </button>
        )}
      </div>

      {list === null ? (
        <div className="panel">
          <Loading label="加载通知" />
        </div>
      ) : list.length === 0 ? (
        <div className="panel">
          <Empty title="暂无未读通知" description="这里很干净，去逛逛帖子吧" />
        </div>
      ) : (
        <div className="panel overflow-hidden">
          {list.map((n) => {
            const meta = NOTIF_TYPE_META[n.type] || NOTIF_TYPE_META[5]
            const link = targetLink(n)
            const actorName = n.actor?.nickname || n.actor?.username
            return (
              <div
                key={n.id}
                className="flex items-start gap-3.5 px-4 sm:px-5 py-4 border-b border-[var(--color-border)] last:border-b-0 hover:bg-[var(--color-bg-hover)] transition-colors"
              >
                <span
                  className="relative shrink-0 w-10 h-10 rounded-[11px] grid place-items-center"
                  style={{ backgroundColor: `color-mix(in srgb, ${meta.color} 14%, transparent)`, color: meta.color }}
                >
                  <Icon name={meta.icon} className="w-[18px] h-[18px]" />
                </span>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="tag" style={{ color: meta.color }}>{meta.label}</span>
                    <span className="w-1.5 h-1.5 rounded-full bg-[var(--color-primary)]" />
                    <span className="text-[11px] text-[var(--color-text-muted)]">{formatRelative(n.created_at)}</span>
                  </div>
                  <p className="mt-1.5 text-sm text-[var(--color-text-primary)] break-words leading-relaxed">
                    {n.content || (
                      <>
                        {actorName || '系统'} 触发了一条{meta.label}通知
                      </>
                    )}
                  </p>
                  {n.actor && (
                    <div className="mt-2 flex items-center gap-2">
                      <Avatar user={n.actor} size={22} />
                      <span className="text-xs text-[var(--color-text-secondary)]">
                        {actorName}
                      </span>
                    </div>
                  )}
                </div>
                <div className="flex items-center gap-1 shrink-0">
                  {link && (
                    <Link
                      to={link}
                      onClick={() => handleMarkRead(n)}
                      className="btn-soft !py-1.5 !px-3 !text-xs"
                    >
                      查看
                      <Icon name="arrow-up-right" className="w-3 h-3" />
                    </Link>
                  )}
                  <button onClick={() => handleMarkRead(n)} className="btn-ghost !py-1.5 !px-2.5 !text-xs" title="标为已读">
                    已读
                  </button>
                </div>
              </div>
            )
          })}
          <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
        </div>
      )}
    </div>
  )
}
