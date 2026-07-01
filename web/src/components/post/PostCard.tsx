import { Link } from 'react-router-dom'
import type { Post } from '../../types'
import { formatRelative, formatCount } from '../../utils/format'

interface Props {
  post: Post
  showCategory?: boolean
}

export default function PostCard({ post, showCategory = false }: Props) {
  return (
    <Link
      to={`/post/${post.id}`}
      className="card card-hover block p-4"
    >
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2 mb-1">
            {post.status === 2 && (
              <span className="text-xs px-1.5 py-0.5 rounded bg-[var(--color-warning)]/20 text-[var(--color-warning)]">
                精华
              </span>
            )}
            {post.status === 1 && (
              <span className="text-xs px-1.5 py-0.5 rounded bg-[var(--color-danger)]/20 text-[var(--color-danger)]">
                锁定
              </span>
            )}
            {showCategory && post.category && (
              <span className="text-xs px-1.5 py-0.5 rounded bg-[var(--color-primary)]/20 text-[var(--color-primary-glow)]">
                {post.category.name}
              </span>
            )}
            <h3 className="text-[var(--color-text-primary)] font-medium truncate">{post.title}</h3>
          </div>
          <p className="text-sm text-[var(--color-text-muted)] line-clamp-2">
            {post.content}
          </p>
        </div>
      </div>
      <div className="flex items-center gap-4 mt-3 text-xs text-[var(--color-text-muted)]">
        <span>{post.author?.nickname || post.author?.username || '匿名'}</span>
        <span>{formatRelative(post.created_at)}</span>
        <span className="flex items-center gap-1">
          👁 {formatCount(post.view_count)}
        </span>
        <span className="flex items-center gap-1">
          💬 {formatCount(post.reply_count)}
        </span>
        <span className="flex items-center gap-1">
          ❤ {formatCount(post.like_count)}
        </span>
      </div>
    </Link>
  )
}
