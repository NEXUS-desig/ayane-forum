import { useEffect, useState, useCallback } from 'react'
import { useParams, Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import { postApi } from '../api/post'
import { commentApi } from '../api/comment'
import { interactionApi } from '../api/interaction'
import { useAuthStore } from '../stores/authStore'
import type { Post, Comment } from '../types'
import Markdown from '../components/common/Markdown'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import InteractionBar from '../components/post/InteractionBar'
import { formatTime, formatRelative, formatCount } from '../utils/format'

const PAGE_SIZE = 20

export default function PostDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const postId = Number(id)

  const [post, setPost] = useState<Post | null>(null)
  const [comments, setComments] = useState<Comment[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [replyTo, setReplyTo] = useState<Comment | null>(null) // 当前回复的评论
  const [replyContent, setReplyContent] = useState('')
  const [commentContent, setCommentContent] = useState('')
  const [submitting, setSubmitting] = useState(false)

  // 拉帖子
  const loadPost = useCallback(() => {
    postApi.get(postId).then((res) => setPost(res.data)).catch(() => setPost(null))
  }, [postId])

  // 拉评论
  const loadComments = useCallback(() => {
    commentApi.listByPost(postId, page, PAGE_SIZE).then((res) => {
      setComments(res.data.list || [])
      setTotal(res.data.total)
    }).catch(() => setComments([]))
  }, [postId, page])

  useEffect(() => {
    if (isAuthed) loadPost()
  }, [isAuthed, loadPost])

  useEffect(() => {
    if (isAuthed) loadComments()
  }, [isAuthed, loadComments])

  async function handleComment() {
    if (!commentContent.trim()) return
    setSubmitting(true)
    try {
      await commentApi.create({ post_id: postId, content: commentContent })
      setCommentContent('')
      toast.success('评论成功')
      loadComments()
      loadPost() // 刷新回复数
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSubmitting(false)
    }
  }

  async function handleReply(parent: Comment) {
    if (!replyContent.trim()) return
    setSubmitting(true)
    try {
      await commentApi.create({ post_id: postId, parent_id: parent.id, content: replyContent })
      setReplyContent('')
      setReplyTo(null)
      toast.success('回复成功')
      loadComments()
      loadPost()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSubmitting(false)
    }
  }

  async function handleDeleteComment(commentId: number) {
    if (!confirm('确定删除该评论？')) return
    try {
      await commentApi.delete(commentId)
      toast.success('已删除')
      loadComments()
      loadPost()
    } catch {
      /* 拦截器已处理 */
    }
  }

  async function handleDeletePost() {
    if (!confirm('确定删除该帖子？')) return
    try {
      await postApi.delete(postId)
      toast.success('已删除')
      navigate('/')
    } catch {
      /* 拦截器已处理 */
    }
  }

  // 互动条更新：合并到 post state
  function handleInteractionChange(patch: Partial<Post>) {
    setPost((p) => (p ? { ...p, ...patch } : p))
  }

  if (!isAuthed) {
    return (
      <div className="card p-8 text-center text-[var(--color-text-muted)]">
        请先 <Link to="/login" className="text-[var(--color-primary-glow)]">登录</Link> 后查看帖子
      </div>
    )
  }

  if (!post) return <Loading label="加载帖子..." />

  const canEdit = user && (post.user_id === user.id || user.role >= 1)

  return (
    <div className="max-w-4xl mx-auto space-y-4">
      {/* 帖子正文 */}
      <article className="card p-6">
        <div className="flex items-start justify-between gap-4 mb-4">
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2 mb-2">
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
              {post.category && (
                <Link
                  to={`/category/${post.category.id}`}
                  className="text-xs px-1.5 py-0.5 rounded bg-[var(--color-primary)]/20 text-[var(--color-primary-glow)] hover:underline"
                >
                  {post.category.name}
                </Link>
              )}
            </div>
            <h1 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2">
              {post.title}
            </h1>
            <div className="flex items-center gap-3 text-xs text-[var(--color-text-muted)]">
              <span>{post.author?.nickname || post.author?.username || '匿名'}</span>
              <span>{formatTime(post.created_at)}</span>
              <span>👁 {formatCount(post.view_count)}</span>
              <span>💬 {formatCount(post.reply_count)}</span>
            </div>
          </div>
          {canEdit && (
            <div className="flex gap-2 shrink-0">
              <Link to={`/post/edit/${post.id}`} className="btn-ghost text-sm">编辑</Link>
              {user && post.user_id === user.id && (
                <button onClick={handleDeletePost} className="btn-ghost text-sm text-[var(--color-danger)]">
                  删除
                </button>
              )}
            </div>
          )}
        </div>
        <Markdown content={post.content} />
        {/* 互动条 */}
        <div className="mt-6 pt-4 border-t border-[var(--color-border)] flex items-center justify-between flex-wrap gap-3">
          <InteractionBar post={post} onChange={handleInteractionChange} />
          <div className="text-xs text-[var(--color-text-muted)]">
            👁 {formatCount(post.view_count)} · 💬 {formatCount(post.reply_count)}
          </div>
        </div>
      </article>

      {/* 评论区 */}
      <section className="card p-6">
        <h2 className="text-lg font-medium text-[var(--color-text-primary)] mb-4">
          评论 ({total})
        </h2>

        {/* 发评论 */}
        <div className="mb-6">
          <textarea
            value={commentContent}
            onChange={(e) => setCommentContent(e.target.value)}
            placeholder="写下你的评论..."
            className="input-base w-full min-h-[80px] resize-y"
          />
          <div className="flex justify-end mt-2">
            <button
              onClick={handleComment}
              disabled={submitting || !commentContent.trim()}
              className="btn-primary text-sm disabled:opacity-50"
            >
              发表评论
            </button>
          </div>
        </div>

        {/* 评论列表 */}
        {comments === null ? (
          <Loading label="加载评论..." />
        ) : comments.length === 0 ? (
          <Empty title="暂无评论" description="第一个来评论吧" />
        ) : (
          <div className="space-y-4">
            {comments.map((c) => (
              <CommentItem
                key={c.id}
                comment={c}
                currentUserId={user?.id}
                onReply={() => {
                  setReplyTo(c)
                  setReplyContent('')
                }}
                onDelete={() => handleDeleteComment(c.id)}
              />
            ))}
            <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
          </div>
        )}
      </section>

      {/* 回复弹层（底部内联） */}
      {replyTo && (
        <div className="fixed bottom-0 left-0 right-0 bg-[var(--color-bg-surface)] border-t border-[var(--color-border)] p-4 z-50">
          <div className="max-w-4xl mx-auto">
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm text-[var(--color-text-secondary)]">
                回复 @{replyTo.author?.nickname || replyTo.author?.username}：
              </span>
              <button onClick={() => setReplyTo(null)} className="btn-ghost text-sm">取消</button>
            </div>
            <div className="flex gap-2">
              <textarea
                value={replyContent}
                onChange={(e) => setReplyContent(e.target.value)}
                placeholder="写下你的回复..."
                className="input-base flex-1 min-h-[60px] resize-y"
                autoFocus
              />
              <button
                onClick={() => handleReply(replyTo)}
                disabled={submitting || !replyContent.trim()}
                className="btn-primary text-sm disabled:opacity-50 self-end"
              >
                回复
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

// 评论项组件
function CommentItem({
  comment,
  currentUserId,
  onReply,
  onDelete,
}: {
  comment: Comment
  currentUserId?: number
  onReply: () => void
  onDelete: () => void
}) {
  const [replies, setReplies] = useState<Comment[] | null>(null)
  const [showReplies, setShowReplies] = useState(false)
  const [replyTotal, setReplyTotal] = useState(0)
  // 本地维护点赞状态（乐观更新）
  const [liked, setLiked] = useState(!!comment.liked)
  const [likeCount, setLikeCount] = useState(comment.like_count)
  const [likeBusy, setLikeBusy] = useState(false)

  async function loadReplies() {
    try {
      const res = await commentApi.listReplies(comment.id)
      setReplies(res.data.list || [])
      setReplyTotal(res.data.total)
      setShowReplies(true)
    } catch {
      /* 拦截器已处理 */
    }
  }

  async function toggleLike() {
    if (likeBusy) return
    const was = liked
    setLikeBusy(true)
    setLiked(!was)
    setLikeCount((c) => Math.max(0, c + (was ? -1 : 1)))
    try {
      if (was) await interactionApi.unlikeComment(comment.id)
      else await interactionApi.likeComment(comment.id)
    } catch {
      setLiked(was)
      setLikeCount((c) => Math.max(0, c + (was ? 1 : -1)))
      toast.error('操作失败')
    } finally {
      setLikeBusy(false)
    }
  }

  const canDelete = currentUserId && comment.user_id === currentUserId

  return (
    <div className="border-l-2 border-[var(--color-border)] pl-4">
      <div className="flex items-center gap-2 mb-1">
        <span className="text-sm font-medium text-[var(--color-text-primary)]">
          {comment.author?.nickname || comment.author?.username || '匿名'}
        </span>
        <span className="text-xs text-[var(--color-text-muted)]">#{comment.floor}</span>
        <span className="text-xs text-[var(--color-text-muted)]">{formatRelative(comment.created_at)}</span>
      </div>
      <div className="text-sm text-[var(--color-text-secondary)] whitespace-pre-wrap break-words mb-2">
        {comment.content}
      </div>
      <div className="flex items-center gap-3 text-xs text-[var(--color-text-muted)]">
        <button onClick={onReply} className="hover:text-[var(--color-primary-glow)]">回复</button>
        <button
          onClick={toggleLike}
          disabled={likeBusy}
          className={liked ? 'text-[var(--color-danger)]' : 'hover:text-[var(--color-danger)]'}
        >
          {liked ? '❤️' : '🤍'} {likeCount > 0 ? formatCount(likeCount) : ''}
        </button>
        {canDelete && (
          <button onClick={onDelete} className="hover:text-[var(--color-danger)]">删除</button>
        )}
        {!showReplies && comment.reply_count && comment.reply_count > 0 && (
          <button onClick={loadReplies} className="hover:text-[var(--color-primary-glow)]">
            展开 {comment.reply_count} 条回复
          </button>
        )}
      </div>

      {/* 子回复 */}
      {showReplies && replies !== null && (
        <div className="mt-3 space-y-3 ml-2">
          {replies.length === 0 ? (
            <p className="text-xs text-[var(--color-text-muted)]">暂无回复</p>
          ) : (
            replies.map((r) => (
              <div key={r.id} className="border-l border-[var(--color-border)] pl-3">
                <div className="flex items-center gap-2 mb-1">
                  <span className="text-sm font-medium text-[var(--color-text-primary)]">
                    {r.author?.nickname || r.author?.username || '匿名'}
                  </span>
                  <span className="text-xs text-[var(--color-text-muted)]">
                    {formatRelative(r.created_at)}
                  </span>
                </div>
                <div className="text-sm text-[var(--color-text-secondary)] whitespace-pre-wrap break-words">
                  {r.content}
                </div>
              </div>
            ))
          )}
          {replyTotal > replies.length && (
            <p className="text-xs text-[var(--color-text-muted)]">还有 {replyTotal - replies.length} 条回复</p>
          )}
        </div>
      )}
    </div>
  )
}
