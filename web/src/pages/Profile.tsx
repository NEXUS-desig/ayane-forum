import { useEffect, useState } from 'react'
import { useLocation, Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { userApi } from '../api/user'
import { interactionApi } from '../api/interaction'
import { useAuthStore } from '../stores/authStore'
import type { Post } from '../types'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import Pagination from '../components/common/Pagination'
import PostCard from '../components/post/PostCard'
import { formatTime } from '../utils/format'

type Tab = 'profile' | 'favorites' | 'subscriptions'

const PAGE_SIZE = 20

export default function Profile() {
  const location = useLocation()
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)

  // 根据 URL 决定初始 tab
  const initialTab: Tab = location.pathname.includes('favorites')
    ? 'favorites'
    : location.pathname.includes('subscriptions')
    ? 'subscriptions'
    : 'profile'
  const [tab, setTab] = useState<Tab>(initialTab)

  // 资料编辑
  const [nickname, setNickname] = useState('')
  const [avatar, setAvatar] = useState('')
  const [savingProfile, setSavingProfile] = useState(false)

  // 修改密码
  const [oldPwd, setOldPwd] = useState('')
  const [newPwd, setNewPwd] = useState('')
  const [confirmPwd, setConfirmPwd] = useState('')
  const [savingPwd, setSavingPwd] = useState(false)

  // 收藏 / 订阅列表
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)

  // 拉取当前资料回填
  useEffect(() => {
    if (!user) {
      userApi.getProfile().then((res) => {
        setUser(res.data)
        setNickname(res.data.nickname || '')
        setAvatar(res.data.avatar || '')
      }).catch(() => {})
    } else {
      setNickname(user.nickname || '')
      setAvatar(user.avatar || '')
    }
  }, [user, setUser])

  // 切换 tab 时重置 page
  useEffect(() => {
    setPage(1)
    setPosts(null)
  }, [tab])

  // 拉收藏 / 订阅列表
  useEffect(() => {
    if (tab === 'profile') return
    setPosts(null)
    const api =
      tab === 'favorites'
        ? interactionApi.listFavorites(page, PAGE_SIZE)
        : interactionApi.listSubscribedPosts(page, PAGE_SIZE)
    api
      .then((res) => {
        setPosts(res.data.list || [])
        setTotal(res.data.total)
      })
      .catch(() => setPosts([]))
  }, [tab, page])

  async function handleSaveProfile() {
    if (!nickname.trim()) {
      toast.error('昵称不能为空')
      return
    }
    setSavingProfile(true)
    try {
      const res = await userApi.updateProfile({ nickname: nickname.trim(), avatar: avatar.trim() })
      setUser(res.data)
      toast.success('资料已更新')
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSavingProfile(false)
    }
  }

  async function handleChangePwd() {
    if (!oldPwd || !newPwd) {
      toast.error('请填写完整')
      return
    }
    if (newPwd.length < 6) {
      toast.error('新密码至少 6 位')
      return
    }
    if (newPwd !== confirmPwd) {
      toast.error('两次新密码不一致')
      return
    }
    setSavingPwd(true)
    try {
      await userApi.changePassword({ old_password: oldPwd, new_password: newPwd })
      toast.success('密码已修改')
      setOldPwd('')
      setNewPwd('')
      setConfirmPwd('')
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSavingPwd(false)
    }
  }

  const tabs: { key: Tab; label: string }[] = [
    { key: 'profile', label: '个人资料' },
    { key: 'favorites', label: '我的收藏' },
    { key: 'subscriptions', label: '我的订阅' },
  ]

  return (
    <div className="max-w-3xl mx-auto space-y-4">
      <h1 className="text-xl font-bold text-[var(--color-text-primary)]">个人中心</h1>

      {/* Tab 切换 */}
      <div className="flex gap-1 border-b border-[var(--color-border)]">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={`px-4 py-2 text-sm border-b-2 transition-colors ${
              tab === t.key
                ? 'border-[var(--color-primary)] text-[var(--color-primary-glow)]'
                : 'border-transparent text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {/* 资料编辑 + 改密 */}
      {tab === 'profile' && (
        <div className="space-y-4">
          {/* 基本信息 */}
          <section className="card p-6 space-y-4">
            <h2 className="text-base font-medium text-[var(--color-text-primary)]">基本信息</h2>
            <div className="flex items-center gap-4">
              <div className="w-16 h-16 rounded-full bg-[var(--color-primary)]/20 border border-[var(--color-primary)]/40 flex items-center justify-center text-2xl font-medium text-[var(--color-primary-glow)]">
                {nickname?.[0] || user?.username?.[0] || 'U'}
              </div>
              <div className="text-sm text-[var(--color-text-muted)]">
                <p>账号：{user?.username}</p>
                <p>角色：{roleLabel(user?.role)}</p>
                <p>注册：{user?.created_at ? formatTime(user.created_at) : '-'}</p>
              </div>
            </div>
            <div className="space-y-3">
              <div>
                <label className="text-xs text-[var(--color-text-muted)] block mb-1">昵称</label>
                <input
                  value={nickname}
                  onChange={(e) => setNickname(e.target.value)}
                  className="input-base w-full"
                  placeholder="昵称"
                  maxLength={32}
                />
              </div>
              <div>
                <label className="text-xs text-[var(--color-text-muted)] block mb-1">头像 URL（可选）</label>
                <input
                  value={avatar}
                  onChange={(e) => setAvatar(e.target.value)}
                  className="input-base w-full"
                  placeholder="https://..."
                />
              </div>
              <div className="flex justify-end">
                <button
                  onClick={handleSaveProfile}
                  disabled={savingProfile}
                  className="btn-primary text-sm disabled:opacity-50"
                >
                  {savingProfile ? '保存中...' : '保存'}
                </button>
              </div>
            </div>
          </section>

          {/* 修改密码 */}
          <section className="card p-6 space-y-4">
            <h2 className="text-base font-medium text-[var(--color-text-primary)]">修改密码</h2>
            <div className="space-y-3">
              <div>
                <label className="text-xs text-[var(--color-text-muted)] block mb-1">原密码</label>
                <input
                  type="password"
                  value={oldPwd}
                  onChange={(e) => setOldPwd(e.target.value)}
                  className="input-base w-full"
                  placeholder="原密码"
                />
              </div>
              <div>
                <label className="text-xs text-[var(--color-text-muted)] block mb-1">新密码</label>
                <input
                  type="password"
                  value={newPwd}
                  onChange={(e) => setNewPwd(e.target.value)}
                  className="input-base w-full"
                  placeholder="至少 6 位"
                />
              </div>
              <div>
                <label className="text-xs text-[var(--color-text-muted)] block mb-1">确认新密码</label>
                <input
                  type="password"
                  value={confirmPwd}
                  onChange={(e) => setConfirmPwd(e.target.value)}
                  className="input-base w-full"
                  placeholder="再次输入新密码"
                />
              </div>
              <div className="flex justify-end">
                <button
                  onClick={handleChangePwd}
                  disabled={savingPwd}
                  className="btn-primary text-sm disabled:opacity-50"
                >
                  {savingPwd ? '修改中...' : '修改密码'}
                </button>
              </div>
            </div>
          </section>
        </div>
      )}

      {/* 收藏 / 订阅列表 */}
      {(tab === 'favorites' || tab === 'subscriptions') && (
        <div className="space-y-3">
          {posts === null ? (
            <Loading />
          ) : posts.length === 0 ? (
            <Empty
              title={tab === 'favorites' ? '暂无收藏' : '暂无订阅'}
              description={tab === 'favorites' ? '收藏的帖子会显示在这里' : '订阅的帖子有新回复会通知你'}
              action={<Link to="/" className="btn-primary text-sm">去逛逛</Link>}
            />
          ) : (
            <>
              {posts.map((p) => (
                <PostCard key={p.id} post={p} showCategory />
              ))}
              <Pagination page={page} total={total} size={PAGE_SIZE} onChange={setPage} />
            </>
          )}
        </div>
      )}
    </div>
  )
}

function roleLabel(role?: number): string {
  if (role === 2) return '管理员'
  if (role === 1) return '版主'
  return '普通用户'
}
