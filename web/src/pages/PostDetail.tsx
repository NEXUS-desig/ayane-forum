import { useEffect, useState, useCallback, useRef } from 'react'
import { useParams, Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import { postApi } from '../api/post'
import { commentApi } from '../api/comment'
import { interactionApi } from '../api/interaction'
import { useAuthStore } from '../stores/authStore'
import type { Post, Comment } from '../types'
import Markdown from '../components/common/Markdown'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { PostDetailSkeleton, CommentListSkeleton } from '../components/common/Skeleton'
import Pagination from '../components/common/Pagination'
import InteractionBar from '../components/post/InteractionBar'
import Avatar from '../components/common/Avatar'
import Icon from '../components/common/Icon'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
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
  const [postError, setPostError] = useState(false)
  const [comments, setComments] = useState<Comment[] | null>(null)
  const [commentsError, setCommentsError] = useState(false)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [replyTo, setReplyTo] = useState<Comment | null>(null)
  const [replyContent, setReplyContent] = useState('')
  const [commentContent, setCommentContent] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [replySubmitting, setReplySubmitting] = useState(false)
  const [replyReveal, setReplyReveal] = useState({ id: 0, key: 0 })
  const postReqRef = useRef(0)
  const commentsReqRef = useRef(0)
  useDocumentTitle(post?.title || (postError ? '帖子不存在' : '帖子'))

  const loadPost = useCallback(async () => {
    const req = ++postReqRef.current
    setPostError(false)
    setPost(null)
    try {
      const res = await postApi.get(postId)
      if (req !== postReqRef.current) return
      setPost(res.data)
    } catch {
      if (req !== postReqRef.current) return
      setPostError(true)
    }
  }, [postId])

  const loadComments = useCallback(
    async (showSkeleton = true) => {
      const req = ++commentsReqRef.current
      if (showSkeleton) setComments(null)
      setCommentsError(false)
      try {
        const res = await commentApi.listByPost(postId, page, PAGE_SIZE)
        if (req !== commentsReqRef.current) return
        setComments(res.data.list || [])
        setTotal(res.data.total)
      } catch {
        if (req !== commentsReqRef.current) return
        setComments([])
        setCommentsError(true)
      }
    },
    [postId, page],
  )

  useEffect(() => {
    setPage(1)
    setReplyTo(null)
  }, [postId])

  useEffect(() => {
    if (isAuthed) loadPost()
  }, [isAuthed, loadPost])

  useEffect(() => {
    if (isAuthed) loadComments()
  }, [isAuthed, loadComments])

  async function handleComment() {
    if (!commentContent.trim() || submitting) return
    setSubmitting(true)
    try {
      await commentApi.create({ post_id: postId, content: commentContent })
      setCommentContent('')
      toast.success('评论已发布')
      setPost((p) => (p ? { ...p, reply_count: (p.reply_count || 0) + 1 } : p))
      const lastPage = Math.max(1, Math.ceil((total + 1) / PAGE_SIZE))
      if (lastPage !== page) setPage(lastPage)
      else await loadComments(false)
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
      toast.success('回复已发布')
      setPost((p) => (p ? { ...p, reply_count: (p.reply_count || 0) + 1 } : p))
      setReplyReveal({ id: comment.id, key: Date.now() })
      await loadComments(false)
    } catch {
      /* 拦截器已处理 */
    } finally {
      setReplySubmitting(false)
    }
  }

  async function handleDeleteComment(commentId: number) {
    if (!confirm('确定删除这条评论？此操作不可恢复。')) return
    try {
      await commentApi.delete(commentId)
      toast.success('评论已删除')
      setPost((p) => (p ? { ...p, reply_count: Math.max(0, (p.reply_count || 0) - 1) } : p))
      if (comments && comments.length === 1 && page > 1) setPage(page - 1)
      else await loadComments(false)
    } catch {
      /* 拦截器已处理 */
    }
  }

  function changePage(next: number) {
    setPage(next)
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => {
      document.getElementById('comments')?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
    }, 0)
  }

  async function handleCopyLink() {
    try {
      await navigator.clipboard.writeText(window.location.href)
      toast.success('帖子链接已复制')
    } catch {
      toast.error('复制失败，请从地址栏手动复制')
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
        请先{' '}
        <Link to="/login" state={{ from: { pathname: `/post/${postId}` } }} className="text-[var(--color-primary)] hover:underline">
          登录
        </Link>{' '}
        后查看帖子
      </div>
    )
  }

  if (postError) {
    return (
      <div className="panel mx-auto max-w-2xl">
        <ErrorState
          title="帖子暂时无法打开"
          description="它可能已被删除，或链接地址有误。"
          onRetry={loadPost}
          action={
            <Link to="/" className="btn-ghost mb-2 !text-xs">
              返回首页
            </Link>
          }
        />
      </div>
    )
  }

  if (!post) return <PostDetailSkeleton />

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
                  {post.author ? (
                    <Link
                      to={`/user/${post.author.id}`}
                      className="shrink-0 rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
                      aria-label={`查看 ${post.author.nickname || post.author.username} 的主页`}
                    >
                      <Avatar user={post.author} size={40} />
                    </Link>
                  ) : (
                    <Avatar user={post.author} size={40} />
                  )}
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      {post.author ? (
                        <Link
                          to={`/user/${post.author.id}`}
                          className="text-sm font-semibold truncate transition-colors hover:text-[var(--color-primary)]"
                        >
                          {post.author.nickname || post.author.username || '匿名'}
                        </Link>
                      ) : (
                        <span className="text-sm font-semibold truncate">匿名</span>
                      )}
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
          <section className="panel overflow-hidden scroll-mt-20" id="comments">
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
                      placeholder="写下你的看法…（Ctrl/⌘ + Enter 发送）"
                      rows={3}
                      maxLength={2000}
                      aria-label="写评论"
                      onKeyDown={(e) => {
                        if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                          e.preventDefault()
                          handleComment()
                        }
                      }}
                      className="input-base w-full resize-y min-h-[84px]"
                    />
                    <div className="mt-2.5 flex items-center justify-between gap-3">
                      <span className="text-[11px] text-[var(--color-text-muted)] mono">
                        {commentContent.length} / 2000
                      </span>
                      <button
                        onClick={handleComment}
                        disabled={submitting || !commentContent.trim()}
                        aria-busy={submitting || undefined}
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
              <CommentListSkeleton rows={4} />
            ) : commentsError ? (
              <ErrorState
                compact
                title="评论加载失败"
                description="帖子本身仍然可以阅读，请稍后重试评论。"
                onRetry={() => loadComments()}
              />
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
                    revealKey={replyReveal.id === c.id ? replyReveal.key : 0}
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
                <Pagination page={page} total={total} size={PAGE_SIZE} onChange={changePage} />
              </div>
            )}
          </section>
        </div>

        {/* 侧栏 */}
        <aside className="space-y-4 lg:sticky lg:top-20">
          {post.author && (
            <div className="panel p-5">
              <div className="eyebrow-muted mb-4">// AUTHOR</div>
              <Link
                to={`/user/${post.author.id}`}
                className="group flex items-center gap-3 rounded-[11px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
              >
                <Avatar user={post.author} size={48} ring />
                <div className="min-w-0">
                  <div className="font-semibold truncate transition-colors group-hover:text-[var(--color-primary)]">
                    {post.author.nickname || post.author.username}
                  </div>
                  <div className="mt-1 flex items-center gap-1.5">
                    <span className="eyebrow-muted">@{post.author.username}</span>
                    <span className="tag tag-primary">{ROLE_LABEL[post.author.role ?? 0]}</span>
                  </div>
                </div>
              </Link>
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
              onClick={handleCopyLink}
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
  revealKey,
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
  revealKey: number
  onReplyToggle: () => void
  onReplyChange: (v: string) => void
  onSubmitReply: () => void
  onDelete: () => void
}) {
  const [liked, setLiked] = useState(!!comment.liked)
  const [likeCount, setLikeCount] = useState(comment.like_count)
  const [liking, setLiking] = useState(false)
  const [showReplies, setShowReplies] = useState(false)
  const [replies, setReplies] = useState<Comment[] | null>(null)
  const [replyTotal, setReplyTotal] = useState(comment.reply_count ?? 0)
  const [replyPage, setReplyPage] = useState(1)
  const [loadingReplies, setLoadingReplies] = useState(false)

  useEffect(() => {
    setReplyTotal(comment.reply_count ?? 0)
  }, [comment.reply_count])

  // 父级刷新评论后同步点赞状态，避免与服务端数据脱节。
  useEffect(() => {
    setLiked(!!comment.liked)
    setLikeCount(comment.like_count)
  }, [comment.liked, comment.like_count])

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

  // 自己刚发出回复时，直接展开该楼并刷新，确保能立刻看到回复结果。
  useEffect(() => {
    if (!revealKey) return
    setShowReplies(true)
    setReplies(null)
    loadReplies(1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [revealKey])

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
    if (liking) return
    const was = liked
    setLiking(true)
    setLiked(!was)
    setLikeCount((n) => Math.max(0, n + (was ? -1 : 1)))
    try {
      if (was) await interactionApi.unlikeComment(comment.id)
      else await interactionApi.likeComment(comment.id)
    } catch {
      setLiked(was)
      setLikeCount(comment.like_count)
      toast.error('操作失败')
    } finally {
      setLiking(false)
    }
  }

  const canDelete =
    !!currentUser && (comment.user_id === currentUser.id || currentUser.role >= 1)
  const author = comment.author
  const isPostAuthor = comment.user_id === postAuthorId

  return (
    <div className="px-5 sm:px-8 py-5 border-b border-[var(--color-border)] last:border-b-0">
      <div className="flex gap-3">
        {author?.id ? (
          <Link
            to={`/user/${author.id}`}
            className="shrink-0 self-start rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
            aria-label={`查看 ${author.nickname || author.username} 的主页`}
          >
            <Avatar user={author} size={38} />
          </Link>
        ) : (
          <Avatar user={author} size={38} />
        )}
        <div className="flex-1 min-w-0">
          <div className="flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2 flex-wrap">
              {author?.id ? (
                <Link
                  to={`/user/${author.id}`}
                  className="text-[13.5px] font-semibold transition-colors hover:text-[var(--color-primary)]"
                >
                  {author.nickname || author.username}
                </Link>
              ) : (
                <span className="text-[13.5px] font-semibold">
                  {author?.nickname || author?.username || `用户 #${comment.user_id}`}
                </span>
              )}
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
              aria-pressed={liked}
              aria-label={liked ? `取消点赞，当前 ${likeCount} 个赞` : `点赞，当前 ${likeCount} 个赞`}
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
                aria-label="删除这条评论"
                className="inline-flex items-center gap-1.5 px-2 py-1 rounded-md text-xs font-medium text-[var(--color-text-muted)] hover:text-[var(--color-danger)] hover:bg-[var(--color-danger-soft)] transition-colors"
              >
                <Icon name="trash" className="w-3.5 h-3.5" />
                删除
              </button>
            )}
            {replyTotal > 0 && (
              <button
                disabled={loadingReplies && showReplies}
                aria-expanded={showReplies}
                onClick={() => {
                  if (showReplies) {
                    setShowReplies(false)
                  } else {
                    setShowReplies(true)
                    setReplies(null)
                    loadReplies(1)
                  }
                }}
                className="inline-flex items-center gap-1 px-2 py-1 rounded-md text-xs font-medium text-[var(--color-primary)] hover:bg-[var(--color-primary-soft)] transition-colors ml-1 disabled:opacity-60"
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
                    aria-label={`回复 ${author?.nickname || author?.username || '用户'}`}
                    onKeyDown={(e) => {
                      if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                        e.preventDefault()
                        onSubmitReply()
                      }
                    }}
                    className="input-base w-full resize-y !py-2 !text-[13px]"
                  />
                  <div className="mt-2 flex justify-end gap-2">
                    <button onClick={onReplyToggle} className="btn-ghost !py-1.5 !px-3 !text-xs">
                      取消
                    </button>
                    <button
                      onClick={onSubmitReply}
                      disabled={replySubmitting || !replyContent.trim()}
                      aria-busy={replySubmitting || undefined}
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
                    {r.author?.id ? (
                      <Link
                        to={`/user/${r.author.id}`}
                        className="shrink-0 self-start rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
                        aria-label={`查看 ${r.author.nickname || r.author.username} 的主页`}
                      >
                        <Avatar user={r.author} size={28} />
                      </Link>
                    ) : (
                      <Avatar user={r.author} size={28} className="mt-0.5" />
                    )}
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2 flex-wrap">
                        {r.author?.id ? (
                          <Link
                            to={`/user/${r.author.id}`}
                            className="text-[12.5px] font-semibold transition-colors hover:text-[var(--color-primary)]"
                          >
                            {r.author.nickname || r.author.username}
                          </Link>
                        ) : (
                          <span className="text-[12.5px] font-semibold">
                            {r.author?.nickname || r.author?.username || `用户 #${r.user_id}`}
                          </span>
                        )}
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
                        aria-label="删除回复"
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
                  aria-busy={loadingReplies || undefined}
                  className="text-xs text-[var(--color-primary)] hover:underline disabled:opacity-60"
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
