import { Link } from 'react-router-dom'
import clsx from 'clsx'
import type { FeedItem } from '../../types'
import { excerptText, formatCount, formatRelative } from '../../utils/format'
import { circleColor } from '../../utils/circle'
import Avatar from '../common/Avatar'
import Icon from '../common/Icon'
import LevelBadge from '../common/LevelBadge'

/** 社区动态流帖子卡片：作者 / 等级 / 圈子标签 / 摘要 / 互动数据。 */
export default function FeedCard({ post }: { post: FeedItem }) {
  const author = post.author
  const authorName = author?.nickname || author?.username || '匿名玩家'
  const circle =
    post.circle || (post.category ? { id: post.category.id, name: post.category.name, color: post.category.color } : undefined)
  const cColor = circle ? circleColor(circle.color, circle.id) : undefined
  const excerpt = excerptText(post.content, 140)

  return (
    <article className="feed-card">
      <div className="flex items-start gap-3">
        {author ? (
          <Link
            to={`/user/${author.id}`}
            className="shrink-0 rounded-[11px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
            aria-label={`查看 ${authorName} 的主页`}
          >
            <Avatar user={author} size={40} />
          </Link>
        ) : (
          <Avatar user={null} size={40} />
        )}

        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-1.5 flex-wrap text-[12px] leading-none">
            {author ? (
              <Link
                to={`/user/${author.id}`}
                className="font-semibold text-[var(--color-text-primary)] hover:text-[var(--color-primary)] transition-colors truncate max-w-[11em]"
              >
                {authorName}
              </Link>
            ) : (
              <span className="font-semibold text-[var(--color-text-primary)]">{authorName}</span>
            )}
            <LevelBadge level={author?.level} />
            {circle && (
              <Link
                to={`/category/${circle.id}`}
                className="circle-tag"
                style={{
                  color: cColor,
                  borderColor: `color-mix(in srgb, ${cColor} 42%, transparent)`,
                  backgroundColor: `color-mix(in srgb, ${cColor} 11%, transparent)`,
                }}
              >
                <span className="circle-dot" style={{ backgroundColor: cColor }} aria-hidden />
                <span className="truncate max-w-[9em]">{circle.name}</span>
              </Link>
            )}
            <span className="ml-auto flex items-center gap-1 text-[11px] text-[var(--color-text-muted)] shrink-0">
              <Icon name="clock" className="w-3 h-3" />
              {formatRelative(post.created_at)}
            </span>
          </div>

          <Link to={`/post/${post.id}`} className="block group mt-2.5 rounded-sm">
            <h3 className="feed-card__title">{post.title}</h3>
            {excerpt && <p className="feed-card__excerpt">{excerpt}</p>}
          </Link>

          <div className="mt-3 flex items-center gap-4 text-[11.5px] text-[var(--color-text-muted)] flex-wrap">
            <span
              className={clsx(
                'inline-flex items-center gap-1.5',
                post.liked && 'text-[var(--color-danger)]',
              )}
              title="点赞"
            >
              <Icon name="heart" className="w-3.5 h-3.5" />
              {formatCount(post.like_count)}
            </span>
            <span className="inline-flex items-center gap-1.5" title="评论">
              <Icon name="message" className="w-3.5 h-3.5" />
              {formatCount(post.reply_count)}
            </span>
            <span className="inline-flex items-center gap-1.5" title="浏览">
              <Icon name="eye" className="w-3.5 h-3.5" />
              {formatCount(post.view_count)}
            </span>
            {post.status === 2 && <span className="tag tag-accent">精华</span>}
            {post.status === 1 && (
              <span className="tag tag-danger">
                <Icon name="lock" className="w-2.5 h-2.5" /> 已锁定
              </span>
            )}
          </div>
        </div>
      </div>
    </article>
  )
}
