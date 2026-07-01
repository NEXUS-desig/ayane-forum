import { Link, useLocation } from 'react-router-dom'
import { useEffect } from 'react'
import { useUiStore } from '../../stores/uiStore'
import { useAuthStore } from '../../stores/authStore'
import { useCategoryStore } from '../../stores/categoryStore'
import clsx from 'clsx'

export default function Sidebar() {
  const sidebarCollapsed = useUiStore((s) => s.sidebarCollapsed)
  const location = useLocation()
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const categories = useCategoryStore((s) => s.categories)
  const loadCategories = useCategoryStore((s) => s.load)

  useEffect(() => {
    if (isAuthed) loadCategories()
  }, [isAuthed, loadCategories])

  const navItems = [
    { to: '/', label: '首页', icon: '🏠' },
    { to: '/chat', label: '消息', icon: '✉️' },
    { to: '/notifications', label: '通知', icon: '🔔' },
    { to: '/profile', label: '我的', icon: '👤' },
  ]

  return (
    <aside
      className={clsx(
        'shrink-0 border-r border-[var(--color-border)] bg-[var(--color-bg-surface)] transition-all hidden md:block',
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
          <div className="space-y-1">
            {categories.length === 0 ? (
              <p className="text-xs text-[var(--color-text-muted)]">暂无版块</p>
            ) : (
              categories.map((cat) => {
                const active = location.pathname === `/category/${cat.id}`
                return (
                  <Link
                    key={cat.id}
                    to={`/category/${cat.id}`}
                    className={clsx(
                      'block px-2 py-1 rounded text-sm truncate',
                      active
                        ? 'text-[var(--color-primary-glow)] bg-[var(--color-primary)]/10'
                        : 'text-[var(--color-text-secondary)] hover:bg-[var(--color-bg-hover)]',
                    )}
                    title={cat.name}
                  >
                    {cat.name}
                  </Link>
                )
              })
            )}
          </div>
        </div>
      )}
    </aside>
  )
}
