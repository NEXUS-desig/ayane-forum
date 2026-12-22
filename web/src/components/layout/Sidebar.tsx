import { Link, useLocation } from 'react-router-dom'
import { useEffect } from 'react'
import { useAuthStore } from '../../stores/authStore'
import { useCategoryStore } from '../../stores/categoryStore'
import { useNotifyStore } from '../../stores/notifyStore'
import Icon, { type IconName } from '../common/Icon'
import clsx from 'clsx'

export default function Sidebar() {
  const location = useLocation()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const user = useAuthStore((s) => s.user)
  const categories = useCategoryStore((s) => s.categories)
  const loadCategories = useCategoryStore((s) => s.load)
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const msgUnread = useNotifyStore((s) => s.messageUnread) + useNotifyStore((s) => s.groupUnread)

  useEffect(() => {
    if (isAuthed) loadCategories()
  }, [isAuthed, loadCategories])

  const navItems: { to: string; label: string; icon: IconName; badge?: number }[] = [
    { to: '/', label: '首页', icon: 'home' },
    { to: '/circles', label: '圈子广场', icon: 'compass' },
    { to: '/leaderboard', label: '排行榜', icon: 'trophy' },
    { to: '/chat', label: '消息', icon: 'chat', badge: msgUnread },
    { to: '/notifications', label: '通知', icon: 'bell', badge: unreadCount },
    { to: '/profile', label: '个人中心', icon: 'user' },
  ]
  if (user && user.role >= 2) {
    navItems.push({ to: '/admin', label: '管理后台', icon: 'shield' })
  }

  const isActive = (to: string) => (to === '/' ? location.pathname === '/' : location.pathname.startsWith(to))

  return (
    <aside className="hidden lg:block shrink-0 w-[244px] border-r border-[var(--color-border)] bg-[var(--color-bg-surface)]">
      <div className="sticky top-16 h-[calc(100dvh-4rem)] overflow-y-auto flex flex-col p-3.5">
        <div className="eyebrow-muted px-2.5 pt-2 pb-2">// 导航</div>
        <nav className="space-y-0.5" aria-label="主导航">
          {navItems.map((item) => (
            <Link
              key={item.to}
              to={item.to}
              aria-current={isActive(item.to) ? 'page' : undefined}
              className={clsx('nav-item', isActive(item.to) && 'is-active')}
            >
              <Icon name={item.icon} className="w-[17px] h-[17px]" />
              <span className="flex-1">{item.label}</span>
              {!!item.badge && item.badge > 0 && (
                <span className="badge-count" aria-label={`${item.badge} 条未读`}>
                  {item.badge > 99 ? '99+' : item.badge}
                </span>
              )}
            </Link>
          ))}
        </nav>

        <div className="mt-6 eyebrow-muted px-2.5 pb-2" aria-hidden>// 圈子</div>
        <nav className="space-y-0.5" aria-label="圈子导航">
          {categories.map((cat, i) => (
            <Link
              key={cat.id}
              to={`/category/${cat.id}`}
              aria-current={location.pathname === `/category/${cat.id}` ? 'page' : undefined}
              className={clsx('cat-item', location.pathname === `/category/${cat.id}` && 'is-active')}
              title={cat.description || cat.name}
            >
              <span className="cat-index">{String(i + 1).padStart(2, '0')}</span>
              <span className="truncate flex-1">{cat.name}</span>
              <span className="mono text-[10px] text-[var(--color-text-muted)]">
                {cat.member_count ?? cat.post_count}
              </span>
            </Link>
          ))}
        </nav>

        <div className="mt-auto pt-5">
          <Link to="/post/new" className="btn-primary w-full !py-2.5">
            <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
            发布新帖
          </Link>
          <div className="mt-3 px-1 flex items-center justify-between eyebrow-muted">
            <span>AYANE COMMUNITY</span>
            <span className="flex items-center gap-1.5 text-[var(--color-accent-online)]" aria-hidden>
              <span className="dot" />
              ONLINE
            </span>
          </div>
        </div>
      </div>
    </aside>
  )
}
