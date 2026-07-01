import { Link, useLocation } from 'react-router-dom'
import { useUiStore } from '../../stores/uiStore'
import clsx from 'clsx'

export default function Sidebar() {
  const sidebarCollapsed = useUiStore((s) => s.sidebarCollapsed)
  const location = useLocation()

  const navItems = [
    { to: '/', label: '首页', icon: '🏠' },
    { to: '/chat', label: '消息', icon: '✉️' },
    { to: '/notifications', label: '通知', icon: '🔔' },
    { to: '/profile', label: '我的', icon: '👤' },
  ]

  return (
    <aside
      className={clsx(
        'shrink-0 border-r border-[var(--color-border)] bg-[var(--color-bg-surface)] transition-all',
        sidebarCollapsed ? 'w-16' : 'w-60',
      )}
    >
      <nav className="p-2 space-y-1">
        {navItems.map((item) => {
          const active = location.pathname === item.to
          return (
            <Link
              key={item.to}
              to={item.to}
              className={clsx(
                'flex items-center gap-3 px-3 py-2 rounded-md text-sm transition-colors relative',
                active
                  ? 'bg-[var(--color-primary)]/10 text-[var(--color-primary-glow)]'
                  : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:bg-[var(--color-bg-hover)]',
              )}
            >
              {active && (
                <span className="absolute left-0 top-0 bottom-0 w-[3px] bg-[var(--color-primary)] shadow-[var(--shadow-glow-sm)] rounded-r" />
              )}
              <span className="text-lg">{item.icon}</span>
              {!sidebarCollapsed && <span>{item.label}</span>}
            </Link>
          )
        })}
      </nav>
      {!sidebarCollapsed && (
        <div className="px-4 py-3 mt-2 border-t border-[var(--color-border)]">
          <p className="text-xs text-[var(--color-text-muted)] uppercase tracking-wider mb-2">
            版块
          </p>
          <p className="text-xs text-[var(--color-text-muted)]">P2 阶段填充</p>
        </div>
      )}
    </aside>
  )
}
