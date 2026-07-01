import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { notificationApi } from '../api/notification'
import { useNotifyStore } from '../stores/notifyStore'
import type { Notification } from '../types'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import { formatRelative } from '../utils/format'

const PAGE_SIZE = 20

// 通知类型映射
const NOTIF_TYPE_LABEL: Record<number, { label: string; color: string }> = {
  1: { label: '回复', color: 'var(--color-accent)' },
  2: { label: '点赞', color: 'var(--color-danger)' },
  3: { label: '收藏', color: 'var(--color-warning)' },
  4: { label: '新回复', color: 'var(--color-primary-glow)' },
  5: { label: '系统', color: 'var(--color-text-secondary)' },
}

export default function Notifications() {
  const [list, setList] = useState<Notification[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const setUnread = useNotifyStore((s) => s.setUnread)
  const decrement = useNotifyStore((s) => s.decrement)

  const load = useCallback(() => {
    notificationApi
      .listUnread(page, PAGE_SIZE)
      .then((res) => {
        setList(res.data.list || [])
        setTotal(res.data.total)
        // 同步红点数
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
      // 本地移除该条
      setList((l) => (l ? l.filter((x) => x.id !== n.id) : l))
      setTotal((t) => Math.max(0, t - 1))
      decrement('unreadCount', 1)
    } catch {
      toast.error('标记失败')
    }
  }

  async function handleMarkAllRead() {
    try {
      await notificationApi.markAllRead()
      setList([])
      setTotal(0)
      setUnread('unreadCount', 0)
      toast.success('已全部标记为已读')
    } catch {
      toast.error('操作失败')
    }
  }

  // 跳转目标
  function targetLink(n: Notification): string | null {
    if (!n.target_type || !n.target_id) return null
    if (n.target_type === 'post') return `/post/${n.target_id}`
    if (n.target_type === 'comment') return `/post/${n.target_id}` // 评论 ID 暂用 post 跳转
    return null
  }

  return (
    <div className="max-w-3xl mx-auto space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-bold text-[var(--color-text-primary)]">通知</h1>
        {list && list.length > 0 && (
          <button onClick={handleMarkAllRead} className="btn-ghost text-sm">
            全部已读
          </button>
        )}
      </div>

      {list === null ? (
        <Loading />
      ) : list.length === 0 ? (
        <Empty title="暂无未读通知" description="这里很干净" />
      ) : (
        <div className="space-y-2">
          {list.map((n) => {
            const meta = NOTIF_TYPE_LABEL[n.type] || NOTIF_TYPE_LABEL[5]
            const link = targetLink(n)
            return (
              <div
                key={n.id}
                className="card p-4 flex items-start gap-3 hover:border-[var(--color-primary)]/40 transition-colors"
              >
                <span
                  className="shrink-0 text-xs px-1.5 py-0.5 rounded mt-0.5"
                  style={{ backgroundColor: `color-mix(in srgb, ${meta.color} 20%, transparent)`, color: meta.color }}
                >
                  {meta.label}
                </span>
                <div className="flex-1 min-w-0">
                  <p className="text-sm text-[var(--color-text-primary)] break-words">
                    {n.content || (
                      <>
                        {n.actor?.nickname || n.actor?.username || '系统'} 触发了一条{meta.label}通知
                      </>
                    )}
                  </p>
                  <p className="text-xs text-[var(--color-text-muted)] mt-1">
                    {n.actor?.nickname || n.actor?.username ? `@${n.actor.nickname || n.actor.username} · ` : ''}
                    {formatRelative(n.created_at)}
                  </p>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  {link && (
                    <Link to={link} className="btn-ghost text-xs" title="查看">
                      查看
                    </Link>
                  )}
                  <button onClick={() => handleMarkRead(n)} className="btn-ghost text-xs" title="标记已读">
                    ✓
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
