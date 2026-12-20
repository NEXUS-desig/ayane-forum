import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { categoryApi } from '../api/category'
import type { Category, Post } from '../types'
import PostCard from '../components/post/PostCard'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import Icon from '../components/common/Icon'
import { useAuthStore } from '../stores/authStore'
import { useCategoryStore } from '../stores/categoryStore'
import { formatCount } from '../utils/format'

const PAGE_SIZE = 20

export default function CategoryPage() {
  const { id } = useParams()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const categories = useCategoryStore((s) => s.categories)
  const [category, setCategory] = useState<Category | null>(null)
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  const catId = Number(id)
  const idx = categories.findIndex((c) => c.id === catId)

  useEffect(() => {
    if (!isAuthed || !catId) return
    setCategory(null)
    categoryApi.get(catId).then((res) => setCategory(res.data)).catch(() => setCategory(null))
  }, [isAuthed, catId])

  useEffect(() => {
    if (!isAuthed || !catId) return
    setPosts(null)
    categoryApi
      .posts(catId, page, PAGE_SIZE)
      .then((res) => {
        setPosts(res.data.list || [])
        setTotal(res.data.total)
      })
      .catch(() => setPosts([]))
  }, [isAuthed, catId, page])

  if (!isAuthed) {
    return (
      <div className="panel p-8 text-center text-[var(--color-text-muted)]">
        请先 <Link to="/login" className="text-[var(--color-primary)]">登录</Link> 后查看版块
      </div>
    )
  }

  return (
    <div className="page-enter space-y-6">
      <div className="flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span>版块</span>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span className="text-[var(--color-text-secondary)]">{category?.name || `#${id}`}</span>
      </div>

      <section className="panel relative overflow-hidden grid-paper">
        <div className="absolute right-6 -bottom-7 font-display text-[120px] leading-none font-black text-[var(--color-primary)]/[0.07] select-none pointer-events-none hidden sm:block">
          {String((idx >= 0 ? idx : catId - 1) + 1).padStart(2, '0')}
        </div>
        <div className="relative p-6 sm:p-8 flex flex-col sm:flex-row sm:items-end justify-between gap-6">
          <div className="min-w-0">
            <div className="eyebrow mb-2.5">
              // CHANNEL {String((idx >= 0 ? idx : catId - 1) + 1).padStart(2, '0')}
            </div>
            <h1 className="display-title text-[30px] sm:text-[38px]">
              {category?.name || `版块 #${id}`}
            </h1>
            <p className="mt-2.5 text-sm text-[var(--color-text-secondary)] max-w-[52ch] leading-relaxed">
              {category?.description || '这个版块还没有简介'}
            </p>
            <div className="mt-5 flex flex-wrap items-center gap-4 font-mono text-[11px] text-[var(--color-text-muted)]">
              <span className="flex items-center gap-1.5">
                <Icon name="file" className="w-3.5 h-3.5" />
                {formatCount(category?.post_count ?? total)} 篇帖子
              </span>
              <span className="flex items-center gap-1.5">
                <Icon name="message" className="w-3.5 h-3.5" />
                按最后回复排序
              </span>
            </div>
          </div>
          <Link to={`/post/new?category=${catId}`} className="btn-primary shrink-0 self-start sm:self-auto">
            <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
            在此版块发帖
          </Link>
        </div>
      </section>

      <div>
        <div className="section-head">
          <div>
            <div className="eyebrow mb-1.5">// THREADS</div>
            <h2 className="section-title">全部主题</h2>
          </div>
          <span className="eyebrow-muted">{formatCount(total)} TOTAL</span>
        </div>
        <div className="panel overflow-hidden">
          {posts === null ? (
            <Loading label="加载帖子" />
          ) : posts.length === 0 ? (
            <Empty
              title="该版块暂无帖子"
              description="成为第一个发帖的人"
              action={
                <Link to={`/post/new?category=${catId}`} className="btn-primary">
                  发帖
                </Link>
              }
            />
          ) : (
            <>
              {posts.map((p, i) => (
                <PostCard key={p.id} post={p} index={(page - 1) * PAGE_SIZE + i} />
              ))}
              <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
            </>
          )}
        </div>
      </div>
    </div>
  )
}
