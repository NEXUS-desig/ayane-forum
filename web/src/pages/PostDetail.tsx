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
import Avatar from '../components/common/Avatar'
import Icon from '../components/common/Icon'
import { formatTime, formatRelative, formatCount } from '../utils/format'
import clsx from 'clsx'

const PAGE_SIZE = 20
const ROLE_LABEL: Record<number, string> = { 0: '成员', 1: '版主', 2: '管理员' }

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
  const [replyTo, setReplyTo] = useState<Comment | null>(null)
  const [replyContent, setReplyContent] = useState('')
  const [commentContent, setCommentContent] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [replySubmitting, setReplySubmitting] = useState(false)

  const loadPost = useCallback(() => {
    postApi.get(postId).then((res) => setPost(res.data)).catch(() => setPost(null))
  }, [postId])

  const loadComments = useCallback(() => {
    commentApi
      .listByPost(postId, page, PAGE_SIZE)
      .then((res) => {
        setComments(res.data.list || [])
        setTotal(res.data.total)
      })
      .catch(() => setComments([]))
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
      loadPost()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSubmitting(false)
    }
  }

  async function handleReply(comment: Comment) {
    if (!replyContent.trim() || replySubmitting) return
    setReplySubmitting(true)
    try {
      await commentApi.create({ post_id: postId, parent_id: comment.id, content: replyContent })
      setReplyContent('')
      setReplyTo(null)
      toast.success('回复成功')
      loadComments()
      loadPost()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setReplySubmitting(false)
    }
  }

  async function handleDeleteComment(commentId: number) {
    if (!confirm('确定删除这条评论？')) return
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
    if (!confirm('确定删除这篇帖子？此操作不可恢复。')) return
    try {
      await postApi.delete(postId)
      toast.success('帖子已删除')
      navigate('/')
    } catch {
      /* 拦截器已处理 */
    }
  }

  function handleInteractionChange(patch: Partial<Post>) {
    setPost((p) => (p ? { ...p, ...patch } : p))
  }

  if (!isAuthed) {
    return (
      <div className="panel p-8 text-center text-[var(--color-text-muted)]">
        请先 <Link to="/login" className="text-[var(--color-primary)]">登录</Link> 后查看帖子
      </div>
    )
  }

  if (!post) return <Loading label="加载帖子" />

  const isAuthor = !!user && post.user_id === user.id
  const canEdit = isAuthor
  const canDelete = isAuthor || (!!user && user.role >= 2)
  const locked = post.status === 1

  return (
    <div className="page-enter max-w-[1180px] mx-auto space-y-5">
      <nav className="flex items-center gap-1.5 text-xs text-[var(--color-text-muted)] flex-wrap">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        {post.category ? (
          <>
            <Link to={`/category/${post.category.id}`} className="hover:text-[var(--color-primary)] transition-colors">
              {post.category.name}
            </Link>
            <Icon name="chevron-right" className="w-3 h-3" />
          </>
        ) : null}
        <span className="text-[var(--color-text-secondary)] truncate max-w-[40ch]">{post.title}</span>
      </nav>

      <div className="grid lg:grid-cols-[minmax(0,1fr)_292px] gap-5 items-start">
        <div className="min-w-0 space-y-5">
          {/* 帖子正文 */}
          <article className="panel overflow-hidden">
            <div className="h-1 bg-[var(--color-primary)]/70" />
            <div className="p-5 sm:p-8">
              <div className="flex items-center gap-2 mb-3 flex-wrap">
                {post.category && (
                  <Link to={`/category/${post.category.id}`} className="tag tag-primary hover:!bg-[var(--color-primary)]/20">
                    {post.category.name}
                  </Link>
                )}
                {post.status === 2 && <span className="tag tag-accent">★ 精华</span>}
                {post.status === 1 && (
                  <span className="tag tag-danger">
                    <Icon name="lock" className="w-3 h-3" /> 已锁定
                  </span>
                )}
              </div>

              <h1 className="display-title text-[24px] sm:text-[32px] text-[var(--color-text-primary)] mb-5">
                {post.title}
              </h1>

              <div className="flex items-center justify-between gap-4 flex-wrap pb-5 border-b border-[var(--color-border)]">
                <div className="flex items-center gap-3 min-w-0">
                  <Avatar user={post.author} size={40} />
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-semibold truncate">
                        {post.author?.nickname || post.author?.username || '匿名'}
                      </span>
                      {post.author && (
                        <span className="tag">{ROLE_LABEL[post.author.role ?? 0]}</span>
                      )}
                    </div>
                    <div className="mt-1 flex items-center gap-3 text-xs text-[var(--color-text-muted)] flex-wrap">
                      <span className="flex items-center gap-1">
                        <Icon name="clock" className="w-3 h-3" />
                        {formatTime(post.created_at)}
                      </span>
                      <span className="flex items-center gap-1">
                        <Icon name="eye" className="w-3 h-3" />
                        {formatCount(post.view_count)} 浏览
                      </span>
                    </div>
                  </div>
                </div>

                {(canEdit || canDelete) && (
                  <div className="flex items-center gap-1">
                    {canEdit && (
                      <Link
                        to={`/post/${post.id}/edit`}
                        className="btn-outline !py-1.5 !px-3 !text-xs"
                      >
                        <Icon name="edit" className="w-3.5 h-3.5" />
                        编辑
                      </Link>
                    )}
                    {canDelete && (
                      <button
                        onClick={handleDeletePost}
                        className="btn-danger !py-1.5 !px-3 !text-xs"
                      >
                        <Icon name="trash" className="w-3.5 h-3.5" />
                        删除
                      </button>
                    )}
                  </div>
                )}
              </div>

              <div className="pt-6">
                <Markdown content={post.content} />
              </div>

              <div className="mt-8 pt-5 border-t border-[var(--color-border)] flex items-center justify-between gap-4 flex-wrap">
                <InteractionBar post={post} onChange={handleInteractionChange} />
                <span className="text-xs text-[var(--color-text-muted)] mono">
                  #{String(post.id).padStart(4, '0')}
                </span>
              </div>
            </div>
          </article>

          {/* 评论区 */}
          <section className="panel overflow-hidden" id="comments">
            <div className="px-5 sm:px-8 py-5 border-b border-[var(--color-border)] flex items-center justify-between">
              <div>
                <div className="eyebrow mb-1">// REPLIES</div>
                <h2 className="text-[17px] font-bold tracking-tight">
                  评论 <span className="font-mono text-[var(--color-text-muted)] font-medium">{total}</span>
                </h2>
              </div>
              <span className="eyebrow-muted hidden sm:block">按楼层排序</span>
            </div>

            {/* 评论输入 */}
            <div className="p-5 sm:px-8 sm:py-6 border-b border-[var(--color-border)] bg-[var(--color-bg-raised)]/40">
              {locked ? (
                <div className="flex items-center gap-2.5 text-sm text-[var(--color-text-secondary)] py-2">
                  <Icon name="lock" className="w-4 h-4 text-[var(--color-danger)]" />
                  帖子已锁定，无法继续评论。
                </div>
              ) : (
                <div className="flex gap-3">
                  <Avatar user={user} size={38} className="hidden sm:inline-flex" />
                  <div className="flex-1 min-w-0">
                    <textarea
                      value={commentContent}
                      onChange={(e) => setCommentContent(e.target.value)}
                      placeholder="写下你的看法…"
                      rows={3}
                      maxLength={2000}
                      className="input-base w-full resize-y min-h-[84px]"
                    />
                    <div className="mt-2.5 flex items-center justify-between gap-3">
                      <span className="text-[11px] text-[var(--color-text-muted)] mono">
                        {commentContent.length} / 2000
                      </span>
                      <button
                        onClick={handleComment}
                        disabled={submitting || !commentContent.trim()}
                        className="btn-primary !py-2 !px-4 !text-[13px]"
                      >
                        <Icon name="send" className="w-3.5 h-3.5" />
                        {submitting ? '发送中...' : '发表评论'}
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>

            {comments === null ? (
              <Loading label="加载评论" />
            ) : comments.length === 0 ? (
              <Empty title="还没有评论" description="来说两句吧" />
            ) : (
              <div>
                {comments.map((c) => (
                  <CommentItem
                    key={c.id}
                    comment={c}
                    postAuthorId={post.user_id}
                    currentUser={user}
                    locked={locked}
                    replyOpen={replyTo?.id === c.id}
                    replyContent={replyContent}
                    replySubmitting={replySubmitting}
                    onReplyToggle={() => {
                      if (replyTo?.id === c.id) {
                        setReplyTo(null)
                        setReplyContent('')
                      } else {
                        setReplyTo(c)
                        setReplyContent('')
                      }
                    }}
                    onReplyChange={setReplyContent}
                    onSubmitReply={() => handleReply(c)}
                    onDelete={() => handleDeleteComment(c.id)}
                  />
                ))}
                <div className="border-t border-[var(--color-border)]">
                  <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
                </div>
              </div>
            )}
          </section>
        </div>

        {/* 侧栏 */}
        <aside className="space-y-4 lg:sticky lg:top-20">
          {post.author && (
            <div className="panel p-5">
              <div className="eyebrow-muted mb-4">// AUTHOR</div>
              <div className="flex items-center gap-3">
                <Avatar user={post.author} size={48} ring />
                <div className="min-w-0">
                  <div className="font-semibold truncate">{post.author.nickname || post.author.username}</div>
                  <div className="mt-1 flex items-center gap-1.5">
                    <span className="eyebrow-muted">@{post.author.username}</span>
                    <span className="tag tag-primary">{ROLE_LABEL[post.author.role ?? 0]}</span>
                  </div>
                </div>
              </div>
              {post.author.signature && (
                <p className="mt-3.5 text-[13px] leading-relaxed text-[var(--color-text-secondary)] border-l-2 border-[var(--color-border-strong)] pl-3">
                  {post.author.signature}
                </p>
              )}
              <div className="mt-4 pt-4 border-t border-[var(--color-border)] grid grid-cols-2 gap-3">
                <div>
                  <div className="stat__label">发帖</div>
                  <div className="mt-1 font-mono text-lg font-bold">{formatCount(post.author.post_count ?? 0)}</div>
                </div>
                <div>
                  <div className="stat__label">加入</div>
                  <div className="mt-1 font-mono text-[12px] font-semibold text-[var(--color-text-secondary)]">
                    {post.author.created_at ? formatTime(post.author.created_at).slice(0, 10) : '—'}
                  </div>
                </div>
              </div>
            </div>
          )}

          <div className="panel p-5">
            <div className="eyebrow-muted mb-4">// THREAD INFO</div>
            <dl className="space-y-3 text-[13px]">
              <div className="flex items-center justify-between">
                <dt className="text-[var(--color-text-muted)]">回复</dt>
                <dd className="font-mono font-semibold">{formatCount(post.reply_count)}</dd>
              </div>
              <div className="flex items-center justify-between">
                <dt className="text-[var(--color-text-muted)]">浏览</dt>
                <dd className="font-mono font-semibold">{formatCount(post.view_count)}</dd>
              </div>
              <div className="flex items-center justify-between">
                <dt className="text-[var(--color-text-muted)]">点赞</dt>
                <dd className="font-mono font-semibold">{formatCount(post.like_count)}</dd>
              </div>
              <div className="flex items-center justify-between">
                <dt className="text-[var(--color-text-muted)]">收藏</dt>
                <dd className="font-mono font-semibold">{formatCount(post.favorite_count)}</dd>
              </div>
              <div className="flex items-center justify-between">
                <dt className="text-[var(--color-text-muted)]">最后回复</dt>
                <dd className="text-[var(--color-text-secondary)]">
                  {formatRelative(post.last_reply_at || post.created_at)}
                </dd>
              </div>
            </dl>
            <button
              onClick={() => {
                navigator.clipboard?.writeText(window.location.href)
                toast.success('链接已复制')
              }}
              className="btn-outline w-full mt-5 !py-2 !text-xs"
            >
              <Icon name="link" className="w-3.5 h-3.5" />
              复制帖子链接
            </button>
          </div>
        </aside>
      </div>
    </div>
  )
}

function CommentItem({
  comment,
  postAuthorId,
  currentUser,
  locked,
  replyOpen,
  replyContent,
  replySubmitting,
  onReplyToggle,
  onReplyChange,
  onSubmitReply,
  onDelete,
}: {
  comment: Comment
  postAuthorId: number
  currentUser: { id: number; role: number } | null
  locked: boolean
  replyOpen: boolean
  replyContent: string
  replySubmitting: boolean
  onReplyToggle: () => void
  onReplyChange: (v: string) => void
  onSubmitReply: () => void
  onDelete: () => void
}) {
  const [liked, setLiked] = useState(!!comment.liked)
  const [likeCount, setLikeCount] = useState(comment.like_count)
  const [showReplies, setShowReplies] = useState(false)
  const [replies, setReplies] = useState<Comment[] | null>(null)
  const [replyTotal, setReplyTotal] = useState(comment.reply_count ?? 0)
  const [replyPage, setReplyPage] = useState(1)
  const [loadingReplies, setLoadingReplies] = useState(false)

  useEffect(() => {
    setReplyTotal(comment.reply_count ?? 0)
  }, [comment.reply_count])

  async function loadReplies(p = 1) {
    setLoadingReplies(true)
    try {
      const res = await commentApi.listReplies(comment.id, p, 20)
      const list = res.data.list || []
      setReplies((prev) => (p === 1 ? list : [...(prev || []), ...list]))
      setReplyTotal(res.data.total)
      setReplyPage(p)
    } catch {
      setReplies([])
    } finally {
      setLoadingReplies(false)
    }
  }

  // 若回复区已展开，父级回复数变化时自动刷新
  useEffect(() => {
    if (showReplies) {
      commentApi
        .listReplies(comment.id, 1, 20)
        .then((res) => {
          setReplies(res.data.list || [])
          setReplyTotal(res.data.total)
        })
        .catch(() => {})
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [comment.reply_count])

  async function toggleLike() {
    const was = liked
    setLiked(!was)
    setLikeCount((n) => Math.max(0, n + (was ? -1 : 1)))
    try {
      if (was) await interactionApi.unlikeComment(comment.id)
      else await interactionApi.likeComment(comment.id)
    } catch {
      setLiked(was)
      setLikeCount(comment.like_count)
      toast.error('操作失败')
    }
  }

  const canDelete =
    !!currentUser && (comment.user_id === currentUser.id || currentUser.role >= 1)
  const author = comment.author
  const isPostAuthor = comment.user_id === postAuthorId

  return (
    <div className="px-5 sm:px-8 py-5 border-b border-[var(--color-border)] last:border-b-0">
      <div className="flex gap-3">
        <Avatar user={author} size={38} />
        <div className="flex-1 min-w-0">
          <div className="flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2 flex-wrap">
              <span className="text-[13.5px] font-semibold">
                {author?.nickname || author?.username || `用户 #${comment.user_id}`}
              </span>
              {author && author.role >= 1 && (
                <span className="tag tag-primary">{ROLE_LABEL[author.role]}</span>
              )}
              {isPostAuthor && <span className="tag tag-accent">楼主</span>}
              <span className="text-[11px] text-[var(--color-text-muted)]">
                {formatRelative(comment.created_at)}
              </span>
            </div>
            <span className="font-mono text-[11px] text-[var(--color-text-muted)]">
              #{comment.floor}F
            </span>
          </div>

          <div className="mt-2 text-[14.5px] leading-[1.75] text-[var(--color-text-primary)] whitespace-pre-wrap break-words">
            {comment.content}
          </div>

          <div className="mt-3 flex items-center gap-1 flex-wrap">
            <button
              onClick={toggleLike}
              className={clsx(
                'inline-flex items-center gap-1.5 px-2 py-1 rounded-md text-xs font-medium transition-colors',
                liked
                  ? 'text-[var(--color-danger)]'
                  : 'text-[var(--color-text-muted)] hover:text-[var(--color-danger)] hover:bg-[var(--color-danger-soft)]',
              )}
            >
              <Icon name="heart" className="w-3.5 h-3.5" />
              {likeCount > 0 ? formatCount(likeCount) : '赞'}
            </button>
            {!locked && (
              <button
                onClick={onReplyToggle}
                className="inline-flex items-center gap-1.5 px-2 py-1 rounded-md text-xs font-medium text-[var(--color-text-muted)] hover:text-[var(--color-primary)] hover:bg-[var(--color-primary-soft)] transition-colors"
              >
                <Icon name="reply" className="w-3.5 h-3.5" />
                回复
              </button>
            )}
            {canDelete && (
              <button
                onClick={onDelete}
                className="inline-flex items-center gap-1.5 px-2 py-1 rounded-md text-xs font-medium text-[var(--color-text-muted)] hover:text-[var(--color-danger)] hover:bg-[var(--color-danger-soft)] transition-colors"
              >
                <Icon name="trash" className="w-3.5 h-3.5" />
                删除
              </button>
            )}
            {replyTotal > 0 && (
              <button
                onClick={() => {
                  if (showReplies) {
                    setShowReplies(false)
                  } else {
                    setShowReplies(true)
                    loadReplies(1)
                  }
                }}
                className="inline-flex items-center gap-1 px-2 py-1 rounded-md text-xs font-medium text-[var(--color-primary)] hover:bg-[var(--color-primary-soft)] transition-colors ml-1"
              >
                {showReplies ? '收起回复' : `展开 ${replyTotal} 条回复`}
                <Icon
                  name="chevron-down"
                  className={clsx('w-3 h-3 transition-transform', showReplies && 'rotate-180')}
                />
              </button>
            )}
          </div>

          {replyOpen && (
            <div className="mt-3 soft-panel p-3">
              <div className="flex gap-2.5">
                <Avatar user={currentUser} size={30} className="mt-0.5" />
                <div className="flex-1 min-w-0">
                  <textarea
                    value={replyContent}
                    onChange={(e) => onReplyChange(e.target.value)}
                    placeholder={`回复 @${author?.nickname || author?.username || '用户'}…`}
                    rows={2}
                    maxLength={2000}
                    autoFocus
                    className="input-base w-full resize-y !py-2 !text-[13px]"
                  />
                  <div className="mt-2 flex justify-end gap-2">
                    <button onClick={onReplyToggle} className="btn-ghost !py-1.5 !px-3 !text-xs">
                      取消
                    </button>
                    <button
                      onClick={onSubmitReply}
                      disabled={replySubmitting || !replyContent.trim()}
                      className="btn-primary !py-1.5 !px-3.5 !text-xs"
                    >
                      {replySubmitting ? '发送中...' : '回复'}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          )}

          {showReplies && (
            <div className="mt-4 pl-3 sm:pl-4 border-l-2 border-[var(--color-border)] space-y-3.5">
              {loadingReplies && replies === null ? (
                <div className="text-xs text-[var(--color-text-muted)]">加载回复中…</div>
              ) : replies && replies.length > 0 ? (
                replies.map((r) => (
                  <div key={r.id} className="flex gap-2.5">
                    <Avatar user={r.author} size={28} className="mt-0.5" />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2 flex-wrap">
                        <span className="text-[12.5px] font-semibold">
                          {r.author?.nickname || r.author?.username || `用户 #${r.user_id}`}
                        </span>
                        {r.author && r.author.role >= 1 && (
                          <span className="tag tag-primary">{ROLE_LABEL[r.author.role]}</span>
                        )}
                        <span className="text-[11px] text-[var(--color-text-muted)]">
                          {formatRelative(r.created_at)}
                        </span>
                      </div>
                      <div className="mt-1 text-[13.5px] leading-relaxed text-[var(--color-text-secondary)] whitespace-pre-wrap break-words">
                        {r.content}
                      </div>
                    </div>
                    {currentUser && (r.user_id === currentUser.id || currentUser.role >= 1) && (
                      <button
                        onClick={() => {
                          if (!confirm('确定删除这条回复？')) return
                          commentApi
                            .delete(r.id)
                            .then(() => {
                              toast.success('已删除')
                              loadReplies(1)
                            })
                            .catch(() => {})
                        }}
                        className="text-[var(--color-text-muted)] hover:text-[var(--color-danger)] transition-colors shrink-0 self-start mt-0.5"
                        title="删除回复"
                      >
                        <Icon name="trash" className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>
                ))
              ) : (
                <div className="text-xs text-[var(--color-text-muted)]">暂无回复</div>
              )}
              {replies && replies.length < replyTotal && (
                <button
                  onClick={() => loadReplies(replyPage + 1)}
                  disabled={loadingReplies}
                  className="text-xs text-[var(--color-primary)] hover:underline"
                >
                  {loadingReplies ? '加载中…' : `还有 ${replyTotal - replies.length} 条回复`}
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
