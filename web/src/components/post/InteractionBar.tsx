import { useState } from 'react'
import toast from 'react-hot-toast'
import { interactionApi } from '../../api/interaction'
import { formatCount } from '../../utils/format'
import Icon from '../common/Icon'
import type { Post } from '../../types'
import clsx from 'clsx'

interface Props {
  post: Post
  // 互动后同步父组件状态
  onChange?: (patch: Partial<Post>) => void
}

/**
 * 帖子互动条：点赞 / 收藏 / 订阅
 * 采用乐观更新，失败回滚
 */
export default function InteractionBar({ post, onChange }: Props) {
  const [busy, setBusy] = useState(false)

  async function toggleLike() {
    if (busy) return
    const was = !!post.liked
    setBusy(true)
    onChange?.({
      liked: !was,
      like_count: Math.max(0, post.like_count + (was ? -1 : 1)),
    })
    try {
      if (was) await interactionApi.unlikePost(post.id)
      else await interactionApi.likePost(post.id)
    } catch {
      onChange?.({
        liked: was,
        like_count: post.like_count,
      })
      toast.error('操作失败，请稍后重试')
    } finally {
      setBusy(false)
    }
  }

  async function toggleFav() {
    if (busy) return
    const was = !!post.favorited
    setBusy(true)
    onChange?.({
      favorited: !was,
      favorite_count: Math.max(0, post.favorite_count + (was ? -1 : 1)),
    })
    try {
      if (was) await interactionApi.unfavoritePost(post.id)
      else await interactionApi.favoritePost(post.id)
      toast.success(was ? '已取消收藏' : '已收藏')
    } catch {
      onChange?.({
        favorited: was,
        favorite_count: post.favorite_count,
      })
      toast.error('操作失败，请稍后重试')
    } finally {
      setBusy(false)
    }
  }

  async function toggleSub() {
    if (busy) return
    const was = !!post.subscribed
    setBusy(true)
    onChange?.({ subscribed: !was })
    try {
      if (was) await interactionApi.unsubscribePost(post.id)
      else await interactionApi.subscribePost(post.id)
      toast.success(was ? '已取消订阅' : '已订阅')
    } catch {
      onChange?.({ subscribed: was })
      toast.error('操作失败，请稍后重试')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="post-interactions flex items-center gap-2 flex-wrap">
      <button
        onClick={toggleLike}
        disabled={busy}
        aria-busy={busy || undefined}
        aria-label={`${post.liked ? '取消点赞' : '点赞'}，当前 ${post.like_count} 个赞`}
        className={clsx(
          'flex min-h-10 items-center gap-1.5 px-3.5 py-2 rounded-[10px] text-[13px] font-semibold border transition-all disabled:opacity-50',
          post.liked
            ? 'border-[var(--color-danger)]/45 bg-[var(--color-danger-soft)] text-[var(--color-danger)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:border-[var(--color-border-strong)] hover:bg-[var(--color-bg-hover)]',
        )}
        aria-pressed={!!post.liked}
      >
        <Icon
          name="heart"
          className="w-4 h-4"
          strokeWidth={1.8}
        />
        <span>{formatCount(post.like_count)}</span>
      </button>

      <button
        onClick={toggleFav}
        disabled={busy}
        aria-label={`${post.favorited ? '取消收藏' : '收藏'}，当前 ${post.favorite_count} 人收藏`}
        className={clsx(
          'flex min-h-10 items-center gap-1.5 px-3.5 py-2 rounded-[10px] text-[13px] font-semibold border transition-all disabled:opacity-50',
          post.favorited
            ? 'border-[var(--color-accent)]/45 bg-[var(--color-accent-soft)] text-[var(--color-accent)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:border-[var(--color-border-strong)] hover:bg-[var(--color-bg-hover)]',
        )}
        aria-pressed={!!post.favorited}
      >
        <Icon name="star" className="w-4 h-4" strokeWidth={1.8} />
        <span>{formatCount(post.favorite_count)}</span>
      </button>

      <button
        onClick={toggleSub}
        disabled={busy}
        aria-label={post.subscribed ? '取消订阅本帖子' : '订阅本帖子，有新回复时通知我'}
        className={clsx(
          'flex min-h-10 items-center gap-1.5 px-3.5 py-2 rounded-[10px] text-[13px] font-semibold border transition-all disabled:opacity-50',
          post.subscribed
            ? 'border-[var(--color-primary)]/45 bg-[var(--color-primary-soft)] text-[var(--color-primary)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:border-[var(--color-border-strong)] hover:bg-[var(--color-bg-hover)]',
        )}
        aria-pressed={!!post.subscribed}
      >
        <Icon name="bell" className="w-4 h-4" />
        <span>{post.subscribed ? '已订阅' : '订阅'}</span>
      </button>
    </div>
  )
}
