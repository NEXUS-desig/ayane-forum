import { Outlet, Link, useLocation } from 'react-router-dom'
import { useAuthStore } from '../../stores/authStore'
import { useNotifyStore } from '../../stores/notifyStore'
import { useGlobalPolling } from '../../hooks/useGlobalPolling'
import Header from './Header'
import Sidebar from './Sidebar'

// 移动端底部导航（小屏显示）
function MobileNav() {
  const location = useLocation()
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const msgUnread = useNotifyStore((s) => s.messageUnread) + useNotifyStore((s) => s.groupUnread)

  const items = [
    { to: '/', label: '首页', icon: '🏠', badge: 0 },
    { to: '/chat', label: '消息', icon: '✉️', badge: msgUnread },
    { to: '/notifications', label: '通知', icon: '🔔', badge: unreadCount },
    { to: '/profile', label: '我的', icon: '👤', badge: 0 },
  ]

  return (
    <nav className="md:hidden fixed bottom-0 left-0 right-0 z-40 h-14 bg-[var(--color-bg-surface)] border-t border-[var(--color-border)] flex">
      {items.map((it) => {
        const active = location.pathname === it.to
        return (
          <Link
            key={it.to}
            to={it.to}
            className={`flex-1 flex flex-col items-center justify-center text-xs relative ${
              active ? 'text-[var(--color-primary-glow)]' : 'text-[var(--color-text-muted)]'
            }`}
          >
            <span className="text-lg leading-none relative">
              {it.icon}
              {it.badge > 0 && (
                <span className="absolute -top-1 -right-2 bg-[var(--color-danger)] text-white text-[10px] rounded-full min-w-[14px] h-[14px] flex items-center justify-center px-0.5">
                  {it.badge > 99 ? '99+' : it.badge}
                </span>
              )}
            </span>
            <span className="mt-0.5">{it.label}</span>
          </Link>
        )
      })}
    </nav>
  )
}

export default function Layout() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  // 登录后启动全局轮询（通知 / 私信 / 群聊 / 心跳）
  useGlobalPolling()

  return (
    <div className="min-h-screen flex flex-col">
      <Header />
      <div className="flex flex-1 max-w-[var(--max-width-content)] mx-auto w-full">
        {isAuthed && <Sidebar />}
        <main className="flex-1 min-w-0 p-4 pb-20 md:pb-4">
          <Outlet />
        </main>
      </div>
      {isAuthed && <MobileNav />}
    </div>
  )
}
