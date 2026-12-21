import { useEffect, useRef, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { categoryApi } from '../api/category'
import type { Category, Post } from '../types'
import PostCard from '../components/post/PostCard'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { PostListSkeleton } from '../components/common/Skeleton'
import Pagination from '../components/common/Pagination'
import Icon from '../components/common/Icon'
import CircleMark from '../components/community/CircleMark'
import JoinCircleButton from '../components/community/JoinCircleButton'
import { useAuthStore } from '../stores/authStore'
import { useCategoryStore } from '../stores/categoryStore'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatCount } from '../utils/format'
import { circleColor } from '../utils/circle'

const PAGE_SIZE = 20

export default function CategoryPage() {
  const { id } = useParams()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const categories = useCategoryStore((s) => s.categories)
  const patchCategory = useCategoryStore((s) => s.patchCategory)
  const [category, setCategory] = useState<Category | null>(null)
  const [categoryError, setCategoryError] = useState(false)
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [postsError, setPostsError] = useState(false)
  const postsReqRef = useRef(0)
  const categoryReqRef = useRef(0)
  const [reloadKey, setReloadKey] = useState(0)

  const catId = Number(id)
  const idx = categories.findIndex((c) => c.id === catId)
  const storeCategory = categories.find((c) => c.id === catId)
  const display = category || storeCategory
  useDocumentTitle(display?.name || categories.find((c) => c.id === catId)?.name || '圈子')

  // 切换圈子时回到第一页，避免沿用上一个圈子的分页。
  useEffect(() => {
    setPage(1)
  }, [catId])

  useEffect(() => {
    if (!isAuthed || !catId) return
    const req = ++categoryReqRef.current
    setCategory(null)
    setCategoryError(false)
    categoryApi
      .get(catId)
      .then((res) => {
        if (req !== categoryReqRef.current) return
        setCategory(res.data)
        const c = res.data
        if (c) {
          patchCategory(c.id, {
            name: c.name,
            description: c.description,
            color: c.color,
            member_count: c.member_count,
            joined: c.joined,
            post_count: c.post_count,
          })
        }
      })
      .catch(() => {
        if (req !== categoryReqRef.current) return
        setCategory(null)
        setCategoryError(true)
      })
  }, [isAuthed, catId, reloadKey, patchCategory])

  async function loadPosts(targetPage = page) {
    const req = ++postsReqRef.current
    setPosts(null)
    setPostsError(false)
    try {
      const res = await categoryApi.posts(catId, targetPage, PAGE_SIZE)
      if (req !== postsReqRef.current) return
      setPosts(res.data.list || [])
      setTotal(res.data.total)
    } catch {
      if (req !== postsReqRef.current) return
      setPosts([])
      setPostsError(true)
    }
  }

  useEffect(() => {
    if (!isAuthed || !catId) return
    loadPosts(page)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isAuthed, catId, page])

  function changePage(next: number) {
    setPage(next)
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => {
      document.getElementById('category-threads')?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
    }, 0)
  }

  if (!catId) {
    return (
      <div className="panel mx-auto max-w-2xl">
        <ErrorState
          title="圈子不存在"
          description="链接中的圈子编号无效，请从圈子广场重新进入。"
          action={<Link to="/circles" className="btn-outline !text-xs">去圈子广场</Link>}
        />
      </div>
    )
  }

  if (!isAuthed) {
    return (
      <div className="panel p-8 text-center text-[var(--color-text-muted)]">
        请先 <Link to="/login" className="text-[var(--color-primary)]">登录</Link> 后查看圈子
      </div>
    )
  }

  const channelNo = String((idx >= 0 ? idx : catId - 1) + 1).padStart(2, '0')
  const cColor = circleColor(display?.color, catId)

  return (
    <div className="page-enter space-y-6">
      <div className="flex items-center gap-2 text-xs text-[var(--color-text-muted)] flex-wrap">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <Link to="/circles" className="hover:text-[var(--color-primary)] transition-colors">圈子广场</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span className="text-[var(--color-text-secondary)] truncate max-w-[16em]">
          {display?.name || `#${id}`}
        </span>
      </div>

      <section className="panel relative overflow-hidden grid-paper">
        <span
          className="absolute left-0 top-0 bottom-0 w-1"
          style={{ backgroundColor: cColor }}
          aria-hidden
        />
        <div
          className="absolute right-6 -bottom-7 font-display text-[120px] leading-none font-black text-[var(--color-primary)]/[0.07] select-none pointer-events-none hidden sm:block"
          aria-hidden
        >
          {channelNo}
        </div>
        <div className="relative p-6 sm:p-8 flex flex-col sm:flex-row sm:items-end justify-between gap-6">
          <div className="min-w-0">
            <div className="flex items-start gap-3.5 mb-3">
              <CircleMark
                name={display?.name || `圈子`}
                color={display?.color}
                id={catId}
                size={46}
                className="mt-0.5"
              />
              <div className="min-w-0">
                <div className="eyebrow mb-1">// CHANNEL {channelNo} · CIRCLE</div>
                <h1 className="display-title text-[28px] sm:text-[36px] leading-tight">
                  {display?.name || `圈子 #${id}`}
                </h1>
              </div>
            </div>
            <p className="mt-2.5 text-sm text-[var(--color-text-secondary)] max-w-[52ch] leading-relaxed">
              {display?.description || '这个圈子还没有简介'}
            </p>
            <div className="mt-5 flex flex-wrap items-center gap-x-4 gap-y-2 font-mono text-[11px] text-[var(--color-text-muted)]">
              <span className="flex items-center gap-1.5">
                <Icon name="users" className="w-3.5 h-3.5" />
                {formatCount(display?.member_count ?? 0)} 成员
              </span>
              <span className="flex items-center gap-1.5">
                <Icon name="file" className="w-3.5 h-3.5" />
                {formatCount(display?.post_count ?? total)} 篇帖子
              </span>
              <span className="flex items-center gap-1.5">
                <Icon name="message" className="w-3.5 h-3.5" />
                按最后回复排序
              </span>
              {display?.joined && (
                <span className="tag tag-primary !normal-case">
                  <Icon name="check" className="w-2.5 h-2.5" /> 已加入
                </span>
              )}
              {categoryError && (
                <button
                  type="button"
                  onClick={() => setReloadKey((k) => k + 1)}
                  className="inline-flex items-center gap-1 text-[var(--color-primary)] hover:underline"
                >
                  <Icon name="refresh" className="w-3 h-3" /> 圈子信息加载失败，重试
                </button>
              )}
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2 shrink-0 self-start sm:self-auto">
            {display && (
              <JoinCircleButton
                category={display}
                size="md"
                onChanged={(joined, memberCount) =>
                  setCategory((prev) =>
                    prev ? { ...prev, joined, member_count: memberCount } : prev,
                  )
                }
              />
            )}
            <Link to={`/post/new?category=${catId}`} className="btn-primary">
              <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
              在此圈子发帖
            </Link>
          </div>
        </div>
      </section>

      <div id="category-threads" className="scroll-mt-20">
        <div className="section-head">
          <div>
            <div className="eyebrow mb-1.5">// THREADS</div>
            <h2 className="section-title">全部主题</h2>
          </div>
          <span className="eyebrow-muted">{formatCount(total)} TOTAL</span>
        </div>
        {posts === null ? (
          <PostListSkeleton rows={6} />
        ) : postsError ? (
          <div className="panel">
            <ErrorState
              title="帖子加载失败"
              description="圈子里的帖子暂时没有加载出来，请稍后重试。"
              onRetry={() => loadPosts(page)}
            />
          </div>
        ) : posts.length === 0 ? (
          <div className="panel">
            <Empty
              title="这个圈子还没有帖子"
              description="来这里发第一帖，开启讨论吧。"
              action={
                <Link to={`/post/new?category=${catId}`} className="btn-primary !py-2 !px-4 !text-xs">
                  <Icon name="plus" className="w-3.5 h-3.5" />
                  发第一帖
                </Link>
              }
            />
          </div>
        ) : (
          <div className="panel overflow-hidden">
            {posts.map((p, i) => (
              <PostCard key={p.id} post={p} index={(page - 1) * PAGE_SIZE + i} />
            ))}
            <Pagination page={page} total={total} size={PAGE_SIZE} onChange={changePage} />
          </div>
        )}
      </div>
    </div>
  )
}
