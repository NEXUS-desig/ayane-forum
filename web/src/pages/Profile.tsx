import { useEffect, useState, useRef } from 'react'
import toast from 'react-hot-toast'
import { userApi, type UserAvatar } from '../api/user'
import { interactionApi } from '../api/interaction'
import type { Post } from '../types'
import { useAuthStore } from '../stores/authStore'
import { useCommunityStore } from '../stores/communityStore'
import Input from '../components/common/Input'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { PostListSkeleton } from '../components/common/Skeleton'
import Pagination from '../components/common/Pagination'
import Avatar from '../components/common/Avatar'
import Icon from '../components/common/Icon'
import LevelBadge from '../components/common/LevelBadge'
import ExpProgress from '../components/common/ExpProgress'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatTime } from '../utils/format'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import PostCard from '../components/post/PostCard'
import clsx from 'clsx'

type Tab = 'profile' | 'posts' | 'favorites' | 'subscriptions'

const ROLE_LABEL: Record<number, string> = { 0: '普通用户', 1: '版主', 2: '管理员' }

export default function Profile() {
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)
  const location = useLocation()
  const navigate = useNavigate()
  const checkin = useCommunityStore((s) => s.checkin)
  const loadCheckin = useCommunityStore((s) => s.loadCheckin)
  useDocumentTitle('个人中心')

  useEffect(() => {
    void loadCheckin()
  }, [loadCheckin])
  const initialTab: Tab = location.pathname.endsWith('/favorites')
    ? 'favorites'
    : location.pathname.endsWith('/subscriptions')
      ? 'subscriptions'
      : 'profile'
  const [tab, setTab] = useState<Tab>(initialTab)

  // 资料编辑
  const [nickname, setNickname] = useState('')
  const [signature, setSignature] = useState('')
  const [savingProfile, setSavingProfile] = useState(false)
  const [uploadingAvatar, setUploadingAvatar] = useState(false)
  const avatarInputRef = useRef<HTMLInputElement>(null)

  // 历史头像
  const [avatarHistory, setAvatarHistory] = useState<UserAvatar[] | null>(null)
  const [usingAvatar, setUsingAvatar] = useState<number | null>(null)

  // 修改密码
  const [oldPwd, setOldPwd] = useState('')
  const [newPwd, setNewPwd] = useState('')
  const [changingPwd, setChangingPwd] = useState(false)

  // 我的帖子
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [postsError, setPostsError] = useState(false)
  const [postsReload, setPostsReload] = useState(0)

  // 收藏 / 订阅
  const [favorites, setFavorites] = useState<Post[] | null>(null)
  const [favoritesTotal, setFavoritesTotal] = useState(0)
  const [favoritesPage, setFavoritesPage] = useState(1)
  const [favoritesError, setFavoritesError] = useState(false)
  const [favoritesReload, setFavoritesReload] = useState(0)
  const [subscriptions, setSubscriptions] = useState<Post[] | null>(null)
  const [subscriptionsTotal, setSubscriptionsTotal] = useState(0)
  const [subscriptionsPage, setSubscriptionsPage] = useState(1)
  const [subscriptionsError, setSubscriptionsError] = useState(false)
  const [subscriptionsReload, setSubscriptionsReload] = useState(0)

  // 拉取当前资料回填
  useEffect(() => {
    if (!user) {
      userApi
        .getProfile()
        .then((res) => {
          setUser(res.data)
          setNickname(res.data.nickname || '')
          setSignature(res.data.signature || '')
        })
        .catch(() => {})
    } else {
      setNickname(user.nickname || '')
      setSignature(user.signature || '')
    }
  }, [user, setUser])

  // 拉取历史头像列表
  const loadAvatarHistory = () => {
    userApi
      .listAvatars()
      .then((res) => setAvatarHistory(res.data.list || []))
      .catch(() => setAvatarHistory([]))
  }
  useEffect(() => {
    loadAvatarHistory()
  }, [])

  // 切换 tab 时重置 page
  useEffect(() => {
    setPage(1)
  }, [tab])

  // 拉取帖子
  useEffect(() => {
    if (tab !== 'posts') return
    let cancelled = false
    setPosts(null)
    setPostsError(false)
    userApi
      .myPosts({ page, size: 10 })
      .then((res) => {
        if (cancelled) return
        setPosts(res.data.list || [])
        setTotal(res.data.total)
      })
      .catch(() => {
        if (cancelled) return
        setPosts([])
        setPostsError(true)
      })
    return () => {
      cancelled = true
    }
  }, [tab, page, postsReload])

  // 路径变化时同步页签（/profile/favorites、/profile/subscriptions）
  useEffect(() => {
    if (location.pathname.endsWith('/favorites')) setTab('favorites')
    else if (location.pathname.endsWith('/subscriptions')) setTab('subscriptions')
    else setTab('profile')
  }, [location.pathname])

  // 收藏列表
  useEffect(() => {
    if (tab !== 'favorites') return
    let cancelled = false
    setFavorites(null)
    setFavoritesError(false)
    interactionApi
      .listFavorites(favoritesPage, 20)
      .then((res) => {
        if (cancelled) return
        setFavorites(res.data.list || [])
        setFavoritesTotal(res.data.total)
      })
      .catch(() => {
        if (cancelled) return
        setFavorites([])
        setFavoritesError(true)
      })
    return () => {
      cancelled = true
    }
  }, [tab, favoritesPage, favoritesReload])

  // 订阅列表
  useEffect(() => {
    if (tab !== 'subscriptions') return
    let cancelled = false
    setSubscriptions(null)
    setSubscriptionsError(false)
    interactionApi
      .listSubscribedPosts(subscriptionsPage, 20)
      .then((res) => {
        if (cancelled) return
        setSubscriptions(res.data.list || [])
        setSubscriptionsTotal(res.data.total)
      })
      .catch(() => {
        if (cancelled) return
        setSubscriptions([])
        setSubscriptionsError(true)
      })
    return () => {
      cancelled = true
    }
  }, [tab, subscriptionsPage, subscriptionsReload])

  function switchTab(next: Tab) {
    setTab(next)
    setPage(1)
    setFavoritesPage(1)
    setSubscriptionsPage(1)
    const path = next === 'favorites' ? '/profile/favorites' : next === 'subscriptions' ? '/profile/subscriptions' : '/profile'
    if (location.pathname !== path) navigate(path)
  }

  function handleTabKey(e: React.KeyboardEvent, index: number) {
    const keys = ['ArrowLeft', 'ArrowRight', 'Home', 'End']
    if (!keys.includes(e.key)) return
    e.preventDefault()
    let next = index
    if (e.key === 'ArrowLeft') next = (index - 1 + tabs.length) % tabs.length
    if (e.key === 'ArrowRight') next = (index + 1) % tabs.length
    if (e.key === 'Home') next = 0
    if (e.key === 'End') next = tabs.length - 1
    switchTab(tabs[next].key)
    document.getElementById(`profile-tab-${tabs[next].key}`)?.focus()
  }

  function scrollToList(id: string) {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => {
      document.getElementById(id)?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
    }, 0)
  }

  async function handleSaveProfile() {
    if (!nickname.trim()) {
      toast.error('昵称不能为空')
      return
    }
    setSavingProfile(true)
    try {
      const res = await userApi.updateProfile({
        nickname: nickname.trim(),
        signature: signature.trim(),
        avatar_color: user?.avatar_color || '',
      })
      setUser(res.data)
      toast.success('资料已更新')
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSavingProfile(false)
    }
  }

  // 将图片中心裁剪为正方形并缩放到指定尺寸，返回 Blob
  function cropToSquare(file: File, size = 256): Promise<Blob> {
    return new Promise((resolve, reject) => {
      const img = new Image()
      const url = URL.createObjectURL(file)
      img.onload = () => {
        URL.revokeObjectURL(url)
        const w = img.naturalWidth
        const h = img.naturalHeight
        const side = Math.min(w, h)
        const sx = (w - side) / 2
        const sy = (h - side) / 2
        const canvas = document.createElement('canvas')
        canvas.width = size
        canvas.height = size
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          reject(new Error('canvas not supported'))
          return
        }
        ctx.drawImage(img, sx, sy, side, side, 0, 0, size, size)
        canvas.toBlob((blob) => {
          if (blob) resolve(blob)
          else reject(new Error('toBlob failed'))
        }, 'image/png')
      }
      img.onerror = () => {
        URL.revokeObjectURL(url)
        reject(new Error('图片加载失败'))
      }
      img.src = url
    })
  }

  async function handleUploadAvatar(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    if (file.size > 5 * 1024 * 1024) {
      toast.error('图片大小不能超过 5MB')
      return
    }
    setUploadingAvatar(true)
    let croppedFile: File
    try {
      const blob = await cropToSquare(file, 256)
      croppedFile = new File([blob], 'avatar.png', { type: 'image/png' })
    } catch {
      toast.error('图片处理失败，请换一张图片')
      setUploadingAvatar(false)
      return
    }
    try {
      const res = await userApi.uploadAvatar(croppedFile)
      if (user) {
        setUser({ ...user, avatar: res.data.avatar })
      }
      toast.success('头像已更新')
      loadAvatarHistory()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setUploadingAvatar(false)
    }
  }

  async function handleUseAvatar(item: UserAvatar) {
    setUsingAvatar(item.id)
    try {
      await userApi.useAvatar(item.id)
      if (user) {
        setUser({ ...user, avatar: item.avatar })
      }
      toast.success('已切换为该历史头像')
    } catch {
      /* 拦截器已处理 */
    } finally {
      setUsingAvatar(null)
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
    setChangingPwd(true)
    try {
      await userApi.changePassword({ old_password: oldPwd, new_password: newPwd })
      toast.success('密码已修改')
      setOldPwd('')
      setNewPwd('')
    } catch {
      /* 拦截器已处理 */
    } finally {
      setChangingPwd(false)
    }
  }

  const postCount = user?.post_count || 0
  const displayName = user?.nickname || user?.username || '玩家'
  const level = checkin?.level ?? user?.level ?? 0
  const exp = checkin?.exp ?? user?.exp ?? 0
  const nextLevelExp = checkin?.next_level_exp ?? 100
  const expProgress = checkin?.progress
  const tabs: { key: Tab; label: string; count?: number }[] = [
    { key: 'profile', label: '个人资料' },
    { key: 'posts', label: '我的帖子', count: postCount },
    { key: 'favorites', label: '我的收藏' },
    { key: 'subscriptions', label: '我的订阅' },
  ]

  return (
    <div className="page-enter max-w-[1040px] mx-auto space-y-5">
      {/* 个人头图 */}
      <section className="panel relative overflow-hidden">
        <div className="h-24 sm:h-28 grid-paper border-b border-[var(--color-border)] bg-[var(--color-bg-raised)] relative">
          <div className="absolute right-6 -bottom-6 font-mono text-[80px] leading-none font-bold text-[var(--color-primary)]/[0.08] select-none">
            PROFILE
          </div>
          <div className="absolute left-6 top-4 eyebrow-muted">// PLAYER CARD</div>
        </div>
        <div className="px-5 sm:px-7 pb-6">
          <div className="flex flex-col sm:flex-row sm:items-end gap-4 -mt-10 relative">
            <div className="relative shrink-0">
              <Avatar user={user} size={84} ring className="!rounded-[22px]" />
              <button
                onClick={() => avatarInputRef.current?.click()}
                disabled={uploadingAvatar}
                className="absolute -bottom-1.5 -right-1.5 w-8 h-8 rounded-[10px] bg-[var(--color-primary)] text-[var(--color-on-primary)] border-2 border-[var(--color-bg-surface)] grid place-items-center hover:bg-[var(--color-primary-hover)] transition-colors disabled:opacity-60"
                title="更换头像"
                aria-label="更换头像"
              >
                <Icon name="image" className="w-4 h-4" />
              </button>
              <input
                ref={avatarInputRef}
                type="file"
                accept="image/png,image/jpeg,image/gif,image/webp"
                className="hidden"
                onChange={handleUploadAvatar}
              />
            </div>
            <div className="flex-1 min-w-0 pb-1">
              <div className="flex items-center gap-2.5 flex-wrap">
                <h1 className="display-title text-[24px] sm:text-[28px] truncate">{displayName}</h1>
                <LevelBadge level={level} />
                <span className="tag tag-primary">{ROLE_LABEL[user?.role ?? 0]}</span>
              </div>
              <div className="mt-1 flex items-center gap-3 flex-wrap text-xs text-[var(--color-text-muted)]">
                <span className="mono">@{user?.username || 'user'}</span>
                {user?.created_at && (
                  <span className="flex items-center gap-1">
                    <Icon name="clock" className="w-3 h-3" />
                    {formatTime(user.created_at).slice(0, 10)} 加入
                  </span>
                )}
              </div>
              {level > 0 && (
                <div className="mt-2.5 flex items-center gap-2.5 max-w-[340px]">
                  <div className="min-w-0 flex-1">
                    <ExpProgress
                      compact
                      showLabel={false}
                      level={level}
                      exp={exp}
                      nextLevelExp={nextLevelExp}
                      progress={expProgress}
                    />
                  </div>
                  <span className="shrink-0 font-mono text-[10px] text-[var(--color-text-muted)] tabular-nums">
                    Lv.{level} · {exp} / {nextLevelExp} EXP
                  </span>
                </div>
              )}
              {user?.signature && (
                <p className="mt-2 text-[13px] text-[var(--color-text-secondary)] truncate">{user.signature}</p>
              )}
            </div>
            <div className="flex flex-wrap items-center gap-2.5 shrink-0 pb-1">
              <div className="stat !py-2.5 !px-4 min-w-[92px]">
                <div className="stat__label">发帖</div>
                <div className="stat__value !text-[20px] !mt-1">{postCount}</div>
              </div>
              <Link to={`/user/${user?.id ?? ''}`} className="btn-ghost !py-2 !px-3.5 !text-xs">
                <Icon name="user" className="w-3.5 h-3.5" />
                我的主页
              </Link>
              <button
                onClick={() => avatarInputRef.current?.click()}
                disabled={uploadingAvatar}
                className="btn-outline !py-2 !px-3.5 !text-xs"
              >
                <Icon name="image" className="w-3.5 h-3.5" />
                {uploadingAvatar ? '上传中...' : '更换头像'}
              </button>
            </div>
          </div>
        </div>
      </section>

      {/* 页签 */}
      <div
        role="tablist"
        aria-label="个人中心内容"
        className="flex items-center gap-1.5 border-b border-[var(--color-border)] overflow-x-auto"
      >
        {tabs.map((t, i) => (
          <button
            key={t.key}
            id={`profile-tab-${t.key}`}
            role="tab"
            aria-selected={tab === t.key}
            aria-controls={`profile-panel-${t.key}`}
            tabIndex={tab === t.key ? 0 : -1}
            onClick={() => switchTab(t.key)}
            onKeyDown={(e) => handleTabKey(e, i)}
            className={clsx(
              'relative px-3.5 py-2.5 text-sm font-medium whitespace-nowrap transition-colors sm:px-4',
              tab === t.key
                ? 'text-[var(--color-primary)]'
                : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]',
            )}
          >
            {t.label}
            {typeof t.count === 'number' && t.count > 0 && (
              <span className="ml-1.5 hidden font-mono text-[11px] opacity-70 sm:inline">{t.count}</span>
            )}
            {tab === t.key && (
              <span className="absolute left-3 right-3 -bottom-px h-[2px] rounded-full bg-[var(--color-primary)]" />
            )}
          </button>
        ))}
      </div>

      {/* 个人资料 */}
      {tab === 'profile' && (
        <div
          id="profile-panel-profile"
          role="tabpanel"
          aria-labelledby="profile-tab-profile"
          className="grid lg:grid-cols-[minmax(0,1fr)_340px] gap-5 items-start"
        >
          <div className="panel p-5 sm:p-6 space-y-4">
            <div>
              <div className="eyebrow mb-1">// PROFILE</div>
              <h2 className="section-title">基本资料</h2>
            </div>
            <Input
              label="昵称"
              type="text"
              value={nickname}
              onChange={(e) => setNickname(e.target.value)}
              maxLength={50}
              placeholder="展示给其他玩家的名字"
              autoComplete="nickname"
            />
            <div>
              <div className="flex items-center justify-between mb-1.5">
                <label className="label !mb-0" htmlFor="profile-signature">个性签名</label>
                <span className="font-mono text-[11px] text-[var(--color-text-muted)]">{signature.length} / 200</span>
              </div>
              <textarea
                id="profile-signature"
                value={signature}
                onChange={(e) => setSignature(e.target.value)}
                maxLength={200}
                rows={3}
                className="input-base w-full resize-y"
                placeholder="写一句想说的话…"
              />
            </div>
            <div className="flex justify-end">
              <button onClick={handleSaveProfile} disabled={savingProfile} className="btn-primary" aria-busy={savingProfile || undefined}>
                <Icon name="check" className="w-4 h-4" />
                {savingProfile ? '保存中...' : '保存资料'}
              </button>
            </div>
          </div>

          <div className="space-y-5">
            {/* 历史头像 */}
            <div className="panel p-5">
              <div className="eyebrow mb-1">// AVATARS</div>
              <h2 className="section-title mb-4">历史头像</h2>
              {avatarHistory === null ? (
                <div className="text-xs text-[var(--color-text-muted)]">加载中…</div>
              ) : avatarHistory.length === 0 ? (
                <div className="text-xs text-[var(--color-text-muted)]">上传头像后会记录在这里</div>
              ) : (
                <div className="grid grid-cols-5 gap-2.5">
                  {avatarHistory.map((item) => (
                    <button
                      key={item.id}
                      onClick={() => handleUseAvatar(item)}
                      disabled={usingAvatar === item.id}
                      className={clsx(
                        'relative aspect-square rounded-[11px] overflow-hidden border-2 transition-all',
                        user?.avatar === item.avatar
                          ? 'border-[var(--color-primary)]'
                          : 'border-transparent hover:border-[var(--color-border-strong)]',
                      )}
                      title={user?.avatar === item.avatar ? '当前头像' : '切换为此头像'}
                      aria-label={user?.avatar === item.avatar ? '当前头像' : '切换为此历史头像'}
                      aria-pressed={user?.avatar === item.avatar}
                    >
                      <img src={item.avatar} alt="" className="w-full h-full object-cover" />
                      {usingAvatar === item.id && (
                        <span className="absolute inset-0 bg-black/50 grid place-items-center text-[10px] text-white" aria-hidden>
                          …
                        </span>
                      )}
                    </button>
                  ))}
                </div>
              )}
            </div>

            {/* 修改密码 */}
            <div className="panel p-5 space-y-3.5">
              <div>
                <div className="eyebrow mb-1">// SECURITY</div>
                <h2 className="section-title">修改密码</h2>
              </div>
              <Input
                label="当前密码"
                type="password"
                value={oldPwd}
                onChange={(e) => setOldPwd(e.target.value)}
                autoComplete="current-password"
                placeholder="输入当前密码"
              />
              <Input
                label="新密码"
                type="password"
                value={newPwd}
                onChange={(e) => setNewPwd(e.target.value)}
                autoComplete="new-password"
                placeholder="至少 6 个字符"
              />
              <button onClick={handleChangePwd} disabled={changingPwd} className="btn-outline w-full !py-2.5">
                <Icon name="lock" className="w-4 h-4" />
                {changingPwd ? '提交中...' : '更新密码'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* 我的帖子 */}
      {tab === 'posts' && (
        <div
          id="profile-panel-posts"
          role="tabpanel"
          aria-labelledby="profile-tab-posts"
          className="scroll-mt-20"
        >
          {posts === null ? (
            <PostListSkeleton rows={4} />
          ) : postsError ? (
            <div className="panel">
              <ErrorState title="帖子加载失败" onRetry={() => setPostsReload((n) => n + 1)} />
            </div>
          ) : posts.length === 0 ? (
            <div className="panel">
              <Empty title="还没有发过帖子" description="去发布第一篇帖子吧" />
            </div>
          ) : (
            <div className="panel overflow-hidden">
              {posts.map((p) => (
                <PostCard key={p.id} post={p} showCategory />
              ))}
              <Pagination
                page={page}
                total={total}
                size={10}
                onChange={(next) => {
                  setPage(next)
                  scrollToList('profile-panel-posts')
                }}
              />
            </div>
          )}
        </div>
      )}

      {/* 我的收藏 */}
      {tab === 'favorites' && (
        <div id="profile-panel-favorites" role="tabpanel" aria-labelledby="profile-tab-favorites">
          <div className="panel overflow-hidden">
            {favorites === null ? (
              <PostListSkeleton rows={3} />
            ) : favoritesError ? (
              <ErrorState title="收藏加载失败" onRetry={() => setFavoritesReload((n) => n + 1)} />
            ) : favorites.length === 0 ? (
              <Empty title="暂无收藏" description="在帖子页点击收藏，方便以后回看" />
            ) : (
              <>
                {favorites.map((p) => (
                  <PostCard key={p.id} post={p} showCategory />
                ))}
                <Pagination
                  page={favoritesPage}
                  total={favoritesTotal}
                  size={20}
                  onChange={(next) => {
                    setFavoritesPage(next)
                    scrollToList('profile-panel-favorites')
                  }}
                />
              </>
            )}
          </div>
        </div>
      )}

      {/* 我的订阅 */}
      {tab === 'subscriptions' && (
        <div id="profile-panel-subscriptions" role="tabpanel" aria-labelledby="profile-tab-subscriptions">
          <div className="panel overflow-hidden">
            {subscriptions === null ? (
              <PostListSkeleton rows={3} />
            ) : subscriptionsError ? (
              <ErrorState title="订阅加载失败" onRetry={() => setSubscriptionsReload((n) => n + 1)} />
            ) : subscriptions.length === 0 ? (
              <Empty title="暂无订阅" description="订阅感兴趣的帖子，有新回复时不会错过" />
            ) : (
              <>
                {subscriptions.map((p) => (
                  <PostCard key={p.id} post={p} showCategory />
                ))}
                <Pagination
                  page={subscriptionsPage}
                  total={subscriptionsTotal}
                  size={20}
                  onChange={(next) => {
                    setSubscriptionsPage(next)
                    scrollToList('profile-panel-subscriptions')
                  }}
                />
              </>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
