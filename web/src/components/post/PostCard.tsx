import { Link } from 'react-router-dom'
import type { Post } from '../../types'
import { formatRelative, formatCount } from '../../utils/format'
import Avatar from '../common/Avatar'
import Icon from '../common/Icon'

interface Props {
  post: Post
  showCategory?: boolean
  index?: number
}

export default function PostCard({ post, showCategory = false, index }: Props) {
  const author = post.author
  const authorName = author?.nickname || author?.username || `用户 #${post.user_id}`
  return (
    <article className="post-row group relative">
      {typeof index === 'number' && (
        <span className="post-index">{String(index + 1).padStart(2, '0')}</span>
      )}
      {author ? (
        <Link
          to={`/user/${author.id}`}
          className="relative z-10 mt-0.5 shrink-0 rounded-[11px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
          aria-label={`查看 ${authorName} 的主页`}
        >
          <Avatar user={author} size={36} />
        </Link>
      ) : (
        <Avatar user={author} size={36} className="mt-0.5" />
      )}
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2 min-w-0">
          {post.status === 2 && <span className="tag tag-accent shrink-0">精华</span>}
          {post.status === 1 && <span className="tag shrink-0">已锁定</span>}
          <h3 className="post-row__title">
            <Link
              to={`/post/${post.id}`}
              className="rounded-sm after:absolute after:inset-0 after:content-[''] focus-visible:outline-none focus-visible:underline"
            >
              {post.title}
            </Link>
          </h3>
        </div>
        <div className="post-row__meta">
          {author ? (
            <Link
              to={`/user/${author.id}`}
              className="relative z-10 font-medium text-[var(--color-text-secondary)] transition-colors hover:text-[var(--color-primary)]"
            >
              {authorName}
            </Link>
          ) : (
            <span className="font-medium text-[var(--color-text-secondary)]">{authorName}</span>
          )}
          <span className="opacity-50">·</span>
          <span>{formatRelative(post.last_reply_at || post.created_at)}</span>
          {showCategory && post.category && (
            <>
              <span className="opacity-50">·</span>
              <Link
                to={`/category/${post.category.id}`}
                className="relative z-10 tag tag-primary transition-colors hover:brightness-110"
              >
                {post.category.name}
              </Link>
            </>
          )}
        </div>
      </div>
      <div className="post-row__stats pointer-events-none">
        <span className="post-stat" title="回复">
          <Icon name="message" className="w-3.5 h-3.5" />
          <strong>{formatCount(post.reply_count)}</strong>
        </span>
        <span className="post-stat" title="浏览">
          <Icon name="eye" className="w-3.5 h-3.5" />
          {formatCount(post.view_count)}
        </span>
      </div>
    </article>
  )
}
