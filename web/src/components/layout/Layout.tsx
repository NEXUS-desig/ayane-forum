import { Outlet, Link, useLocation } from 'react-router-dom'
import { useAuthStore } from '../../stores/authStore'
import { useNotifyStore } from '../../stores/notifyStore'
import { useGlobalPolling } from '../../hooks/useGlobalPolling'
import Header from './Header'
import Sidebar from './Sidebar'
import Icon from '../common/Icon'
import clsx from 'clsx'

// 移动端底部导航（小屏显示）
function MobileNav() {
  const location = useLocation()
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const msgUnread = useNotifyStore((s) => s.messageUnread) + useNotifyStore((s) => s.groupUnread)

  const item = (to: string, label: string, icon: 'home' | 'chat' | 'bell' | 'user', badge = 0) => {
    const active = to === '/' ? location.pathname === '/' : location.pathname.startsWith(to)
    return (
      <Link
        key={to}
        to={to}
        aria-current={active ? 'page' : undefined}
        className={clsx(
          'mobile-nav-item relative flex flex-col items-center justify-center gap-1 py-2 text-[10px] font-medium transition-colors',
          active ? 'is-active text-[var(--color-primary)]' : 'text-[var(--color-text-muted)]',
        )}
      >
        <span className="relative">
          <Icon name={icon} className="w-[21px] h-[21px]" strokeWidth={active ? 2 : 1.7} />
          {badge > 0 && (
            <span className="absolute -top-1.5 -right-2.5 badge-count !min-w-[15px] !h-[15px] !leading-[15px] !text-[9px]">
              {badge > 99 ? '99+' : badge}
            </span>
          )}
        </span>
        {label}
      </Link>
    )
  }

  return (
    <nav
      aria-label="移动端主导航"
      className="mobile-nav lg:hidden fixed bottom-0 left-0 right-0 z-40 h-[58px] pb-[env(safe-area-inset-bottom)] bg-[var(--color-bg-surface)]/97 backdrop-blur border-t border-[var(--color-border)] grid grid-cols-5 items-center"
    >
      {item('/', '首页', 'home')}
      {item('/chat', '消息', 'chat', msgUnread)}
      <Link
        to="/post/new"
        className="mx-auto flex items-center justify-center w-11 h-11 -mt-5 rounded-[14px] bg-[var(--color-primary)] text-[var(--color-on-primary)] shadow-[0_8px_20px_-6px_var(--color-primary)] active:scale-95 transition-transform"
        aria-label="发布新帖"
        title="发布新帖"
      >
        <Icon name="plus" className="w-5 h-5" strokeWidth={2.2} />
      </Link>
      {item('/notifications', '通知', 'bell', unreadCount)}
      {item('/profile', '我的', 'user')}
    </nav>
  )
}

export default function Layout() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  useGlobalPolling()

  return (
    <div className="min-h-dvh flex flex-col bg-[var(--color-bg-base)]">
      <a href="#main-content" className="skip-link">
        跳到主要内容
      </a>
      <Header />
      <div className="flex flex-1 max-w-[var(--max-width-content)] mx-auto w-full">
        {isAuthed && <Sidebar />}
        <main
          id="main-content"
          tabIndex={-1}
          className="flex-1 min-w-0 px-4 sm:px-6 py-5 pb-24 outline-none lg:pb-8"
        >
          <Outlet />
        </main>
      </div>
      {isAuthed && <MobileNav />}
    </div>
  )
}
