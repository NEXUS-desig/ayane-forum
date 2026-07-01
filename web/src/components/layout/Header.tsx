import { Link, useNavigate } from 'react-router-dom'
import { useState, useRef, useEffect } from 'react'
import { useAuthStore } from '../../stores/authStore'
import { useNotifyStore } from '../../stores/notifyStore'
import { authApi } from '../../api/auth'

export default function Header() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const clear = useAuthStore((s) => s.clear)
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const messageUnread = useNotifyStore((s) => s.messageUnread)
  const groupUnread = useNotifyStore((s) => s.groupUnread)
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  const totalMsgUnread = messageUnread + groupUnread

  // 点击外部关闭下拉
  useEffect(() => {
    function onClick(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', onClick)
    return () => document.removeEventListener('mousedown', onClick)
  }, [])

  async function handleLogout() {
    try {
      await authApi.logout()
    } catch {
      /* 拦截器已处理 */
    }
    clear()
    navigate('/login')
  }

  return (
    <header className="sticky top-0 z-40 h-16 flex flex-col bg-[var(--color-bg-surface)] border-b border-[var(--color-border)]">
      <div className="h-px bg-gradient-to-r from-transparent via-[var(--color-primary)] to-transparent" />
      <div className="flex-1 flex items-center justify-between px-4 max-w-[var(--max-width-content)] mx-auto w-full">
        {/* Logo */}
        <Link
          to="/"
          className="font-display text-xl bg-gradient-to-r from-[var(--color-primary)] to-[var(--color-accent)] bg-clip-text text-transparent"
        >
          GAME FORUM
        </Link>

        {/* 右侧操作 */}
        <div className="flex items-center gap-2">
          {isAuthed ? (
            <>
              {/* 通知 */}
              <Link to="/notifications" className="relative btn-ghost p-2" title="通知">
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M15 17h5l-1.4-1.4A2 2 0 0118 14.2V11a6 6 0 10-12 0v3.2c0 .5-.2 1-.6 1.4L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9"
                  />
                </svg>
                {unreadCount > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 bg-[var(--color-danger)] text-white text-xs rounded-full min-w-[18px] h-[18px] flex items-center justify-center px-1">
                    {unreadCount > 99 ? '99+' : unreadCount}
                  </span>
                )}
              </Link>
              {/* 消息 */}
              <Link to="/chat" className="relative btn-ghost p-2" title="消息">
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.4-4 8-9 8a9.9 9.9 0 01-4-.8L3 21l1.8-4.2A9.9 9.9 0 013 12c0-4.4 4-8 9-8s9 3.6 9 8z"
                  />
                </svg>
                {totalMsgUnread > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 bg-[var(--color-danger)] text-white text-xs rounded-full min-w-[18px] h-[18px] flex items-center justify-center px-1">
                    {totalMsgUnread > 99 ? '99+' : totalMsgUnread}
                  </span>
                )}
              </Link>
              {/* 用户下拉 */}
              <div className="relative" ref={menuRef}>
                <button
                  onClick={() => setMenuOpen((v) => !v)}
                  className="flex items-center gap-2 btn-ghost p-1"
                >
                  <div className="w-8 h-8 rounded-full bg-[var(--color-primary)]/20 border border-[var(--color-primary)]/40 flex items-center justify-center text-sm font-medium text-[var(--color-primary-glow)]">
                    {user?.nickname?.[0] || user?.username?.[0] || 'U'}
                  </div>
                  <span className="text-sm hidden sm:block">
                    {user?.nickname || user?.username}
                  </span>
                </button>
                {menuOpen && (
                  <div className="absolute right-0 mt-2 w-44 card py-1 shadow-[var(--shadow-glow-sm)]">
                    <Link
                      to="/profile"
                      onClick={() => setMenuOpen(false)}
                      className="block px-4 py-2 text-sm hover:bg-[var(--color-bg-hover)]"
                    >
                      个人中心
                    </Link>
                    {user?.role === 2 && (
                      <Link
                        to="/admin"
                        onClick={() => setMenuOpen(false)}
                        className="block px-4 py-2 text-sm hover:bg-[var(--color-bg-hover)]"
                      >
                        管理面板
                      </Link>
                    )}
                    <button
                      onClick={handleLogout}
                      className="block w-full text-left px-4 py-2 text-sm text-[var(--color-danger)] hover:bg-[var(--color-bg-hover)]"
                    >
                      登出
                    </button>
                  </div>
                )}
              </div>
            </>
          ) : (
            <>
              <Link to="/login" className="btn-ghost text-sm">
                登录
              </Link>
              <Link to="/register" className="btn-primary text-sm">
                注册
              </Link>
            </>
          )}
        </div>
      </div>
    </header>
  )
}
