import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/authStore'
import { useCategoryStore } from '../stores/categoryStore'
import { postApi } from '../api/post'
import type { Post } from '../types'
import PostCard from '../components/post/PostCard'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import { formatCount } from '../utils/format'

const PAGE_SIZE = 20

export default function Home() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const user = useAuthStore((s) => s.user)
  const categories = useCategoryStore((s) => s.categories)
  const loadCategories = useCategoryStore((s) => s.load)
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  useEffect(() => {
    if (isAuthed) loadCategories()
  }, [isAuthed, loadCategories])

  // 拉我的帖子流（登录后）
  useEffect(() => {
    if (!isAuthed) {
      setPosts(null)
      return
    }
    setPosts(null)
    postApi.listByUser(page, PAGE_SIZE).then((res) => {
      setPosts(res.data.list || [])
      setTotal(res.data.total)
    }).catch(() => setPosts([]))
  }, [isAuthed, page])

  // 未登录：欢迎页
  if (!isAuthed) {
    return (
      <div className="space-y-6">
        <div className="card p-10 text-center bg-gradient-to-br from-[var(--color-primary)]/10 to-transparent">
          <h1 className="font-display text-4xl bg-gradient-to-r from-[var(--color-primary)] to-[var(--color-accent)] bg-clip-text text-transparent mb-3">
            GAME FORUM
          </h1>
          <p className="text-[var(--color-text-secondary)] mb-6">
            游戏玩家交流社区 · 分享你的游戏故事
          </p>
          <div className="flex justify-center gap-3">
            <Link to="/register" className="btn-primary">立即注册</Link>
            <Link to="/login" className="btn-ghost">已有账号？登录</Link>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* 版块入口 */}
      <section>
        <h2 className="font-display text-lg text-[var(--color-primary-glow)] mb-3">版块</h2>
        {categories.length === 0 ? (
          <div className="card p-6 text-center text-[var(--color-text-muted)] text-sm">
            暂无版块，请联系管理员创建
          </div>
        ) : (
          <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3">
            {categories.map((cat) => (
              <Link
                key={cat.id}
                to={`/category/${cat.id}`}
                className="card card-hover p-4"
              >
                <h3 className="font-medium text-[var(--color-text-primary)] mb-1">{cat.name}</h3>
                <p className="text-xs text-[var(--color-text-muted)] line-clamp-2 mb-2">
                  {cat.description || '暂无描述'}
                </p>
                <p className="text-xs text-[var(--color-accent)]">
                  {formatCount(cat.post_count)} 帖
                </p>
              </Link>
            ))}
          </div>
        )}
      </section>

      {/* 我的帖子 */}
      <section>
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-display text-lg text-[var(--color-primary-glow)]">我的帖子</h2>
          <Link to="/post/new" className="btn-primary text-sm">发帖</Link>
        </div>
        {posts === null ? (
          <Loading />
        ) : posts.length === 0 ? (
          <Empty
            title="还没有发过帖子"
            description="分享你的游戏心得吧"
            action={<Link to="/post/new" className="btn-primary text-sm">发第一帖</Link>}
          />
        ) : (
          <div className="space-y-2">
            {posts.map((p) => (
              <PostCard key={p.id} post={p} showCategory />
            ))}
            <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
          </div>
        )}
      </section>
    </div>
  )
}
