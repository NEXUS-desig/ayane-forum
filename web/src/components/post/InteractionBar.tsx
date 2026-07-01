import { useState } from 'react'
import toast from 'react-hot-toast'
import { interactionApi } from '../../api/interaction'
import { formatCount } from '../../utils/format'
import type { Post } from '../../types'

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
    // 乐观更新
    onChange?.({
      liked: !was,
      like_count: Math.max(0, post.like_count + (was ? -1 : 1)),
    })
    try {
      if (was) await interactionApi.unlikePost(post.id)
      else await interactionApi.likePost(post.id)
    } catch {
      // 回滚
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
    <div className="flex items-center gap-2">
      <button
        onClick={toggleLike}
        disabled={busy}
        className={`flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm border transition-all disabled:opacity-50 ${
          post.liked
            ? 'border-[var(--color-danger)]/50 bg-[var(--color-danger)]/10 text-[var(--color-danger)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:border-[var(--color-border)]'
        }`}
      >
        <span>{post.liked ? '❤️' : '🤍'}</span>
        <span>{formatCount(post.like_count)}</span>
      </button>

      <button
        onClick={toggleFav}
        disabled={busy}
        className={`flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm border transition-all disabled:opacity-50 ${
          post.favorited
            ? 'border-[var(--color-warning)]/50 bg-[var(--color-warning)]/10 text-[var(--color-warning)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]'
        }`}
      >
        <span>{post.favorited ? '⭐' : '☆'}</span>
        <span>{formatCount(post.favorite_count)}</span>
      </button>

      <button
        onClick={toggleSub}
        disabled={busy}
        className={`flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm border transition-all disabled:opacity-50 ${
          post.subscribed
            ? 'border-[var(--color-primary)]/50 bg-[var(--color-primary)]/10 text-[var(--color-primary-glow)]'
            : 'border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]'
        }`}
      >
        <span>{post.subscribed ? '🔔' : '🔕'}</span>
        <span>{post.subscribed ? '已订阅' : '订阅'}</span>
      </button>
    </div>
  )
}
