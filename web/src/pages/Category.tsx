import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { categoryApi } from '../api/category'
import type { Category, Post } from '../types'
import PostCard from '../components/post/PostCard'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import { useAuthStore } from '../stores/authStore'

const PAGE_SIZE = 20

export default function CategoryPage() {
  const { id } = useParams()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const [category, setCategory] = useState<Category | null>(null)
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  const catId = Number(id)

  useEffect(() => {
    if (!isAuthed || !catId) return
    setCategory(null)
    categoryApi.get(catId).then((res) => setCategory(res.data)).catch(() => setCategory(null))
  }, [isAuthed, catId])

  useEffect(() => {
    if (!isAuthed || !catId) return
    setPosts(null)
    categoryApi.posts(catId, page, PAGE_SIZE).then((res) => {
      setPosts(res.data.list || [])
      setTotal(res.data.total)
    }).catch(() => setPosts([]))
  }, [isAuthed, catId, page])

  if (!isAuthed) {
    return (
      <div className="card p-8 text-center text-[var(--color-text-muted)]">
        请先 <Link to="/login" className="text-[var(--color-primary-glow)]">登录</Link> 后查看版块
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="font-display text-2xl text-[var(--color-primary-glow)]">
            {category?.name || `版块 #${id}`}
          </h1>
          {category?.description && (
            <p className="text-sm text-[var(--color-text-muted)] mt-1">{category.description}</p>
          )}
        </div>
        <Link to="/post/new" className="btn-primary text-sm">发帖</Link>
      </div>

      {posts === null ? (
        <Loading />
      ) : posts.length === 0 ? (
        <Empty
          title="该版块暂无帖子"
          description="成为第一个发帖的人"
          action={<Link to="/post/new" className="btn-primary text-sm">发帖</Link>}
        />
      ) : (
        <div className="space-y-2">
          {posts.map((p) => (
            <PostCard key={p.id} post={p} />
          ))}
          <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
        </div>
      )}
    </div>
  )
}
