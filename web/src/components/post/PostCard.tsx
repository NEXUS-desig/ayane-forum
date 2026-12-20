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
  return (
    <Link to={`/post/${post.id}`} className="post-row group">
      {typeof index === 'number' && (
        <span className="post-index">{String(index + 1).padStart(2, '0')}</span>
      )}
      <Avatar user={author} size={36} className="mt-0.5" />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2 min-w-0">
          {post.status === 2 && <span className="tag tag-accent shrink-0">精华</span>}
          {post.status === 1 && <span className="tag shrink-0">已锁定</span>}
          <h3 className="post-row__title">{post.title}</h3>
        </div>
        <div className="post-row__meta">
          <span className="text-[var(--color-text-secondary)] font-medium">
            {author?.nickname || author?.username || `用户 #${post.user_id}`}
          </span>
          <span className="opacity-50">·</span>
          <span>{formatRelative(post.last_reply_at || post.created_at)}</span>
          {showCategory && post.category && (
            <>
              <span className="opacity-50">·</span>
              <span className="tag tag-primary">{post.category.name}</span>
            </>
          )}
        </div>
      </div>
      <div className="post-row__stats">
        <span className="post-stat" title="回复">
          <Icon name="message" className="w-3.5 h-3.5" />
          <strong>{formatCount(post.reply_count)}</strong>
        </span>
        <span className="post-stat" title="浏览">
          <Icon name="eye" className="w-3.5 h-3.5" />
          {formatCount(post.view_count)}
        </span>
      </div>
    </Link>
  )
}
