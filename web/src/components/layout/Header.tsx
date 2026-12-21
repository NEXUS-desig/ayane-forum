import { Link, useNavigate } from 'react-router-dom'
import { useState, useRef, useEffect } from 'react'
import { useAuthStore } from '../../stores/authStore'
import { useNotifyStore } from '../../stores/notifyStore'
import { useUiStore } from '../../stores/uiStore'
import { authApi } from '../../api/auth'
import Icon from '../common/Icon'
import Avatar from '../common/Avatar'
import Brand from '../common/Brand'

const ROLE_LABEL: Record<number, string> = { 0: '成员', 1: '版主', 2: '管理员' }

export default function Header() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const clear = useAuthStore((s) => s.clear)
  const unreadCount = useNotifyStore((s) => s.unreadCount)
  const messageUnread = useNotifyStore((s) => s.messageUnread)
  const groupUnread = useNotifyStore((s) => s.groupUnread)
  const theme = useUiStore((s) => s.theme)
  const toggleTheme = useUiStore((s) => s.toggleTheme)
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const totalMsgUnread = messageUnread + groupUnread

  useEffect(() => {
    function onClick(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape' && menuOpen) {
        setMenuOpen(false)
        menuButtonRef.current?.focus()
      }
    }
    document.addEventListener('mousedown', onClick)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onClick)
      document.removeEventListener('keydown', onKey)
    }
  }, [menuOpen])

  async function handleLogout() {
    try {
      await authApi.logout()
    } catch {
      /* 拦截器已处理 */
    }
    clear()
    setMenuOpen(false)
    navigate('/login')
  }

  return (
    <header className="sticky top-0 z-40 h-16 bg-[var(--color-bg-surface)]/95 border-b border-[var(--color-border)] backdrop-blur-sm">
      <div className="h-full flex items-center justify-between gap-3 px-4 sm:px-6 max-w-[var(--max-width-content)] mx-auto w-full">
        <div className="flex items-center gap-3 min-w-0">
          <Brand />
        </div>

        <div className="flex items-center gap-1 sm:gap-1.5">
          <button
            onClick={toggleTheme}
            className="icon-btn"
            title={theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'}
            aria-label={theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'}
          >
            <Icon name={theme === 'dark' ? 'sun' : 'moon'} className="w-[18px] h-[18px]" />
          </button>

          {isAuthed ? (
            <>
              <Link to="/post/new" className="btn-primary hidden sm:inline-flex !py-2 !px-3.5 !text-[13px] ml-1">
                <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
                发帖
              </Link>
              <Link
                to="/notifications"
                className="relative icon-btn ml-0.5"
                title={unreadCount > 0 ? `通知，${unreadCount} 条未读` : '通知'}
                aria-label={unreadCount > 0 ? `通知，${unreadCount} 条未读` : '通知'}
              >
                <Icon name="bell" className="w-[19px] h-[19px]" />
                {unreadCount > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 badge-count" aria-hidden>
                    {unreadCount > 99 ? '99+' : unreadCount}
                  </span>
                )}
              </Link>
              <Link
                to="/chat"
                className="relative icon-btn hidden sm:inline-flex"
                title={totalMsgUnread > 0 ? `消息，${totalMsgUnread} 条未读` : '消息'}
                aria-label={totalMsgUnread > 0 ? `消息，${totalMsgUnread} 条未读` : '消息'}
              >
                <Icon name="chat" className="w-[19px] h-[19px]" />
                {totalMsgUnread > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 badge-count" aria-hidden>
                    {totalMsgUnread > 99 ? '99+' : totalMsgUnread}
                  </span>
                )}
              </Link>

              <div className="relative ml-1" ref={menuRef}>
                <button
                  ref={menuButtonRef}
                  onClick={() => setMenuOpen((v) => !v)}
                  className="flex items-center gap-2 rounded-[11px] p-1 pr-1.5 hover:bg-[var(--color-bg-hover)] transition-colors"
                  aria-haspopup="menu"
                  aria-expanded={menuOpen}
                  aria-label="打开用户菜单"
                  title={user?.nickname || user?.username || '用户菜单'}
                >
                  <Avatar user={user} size={32} />
                  <span className="hidden md:block text-[13px] font-semibold max-w-[96px] truncate">
                    {user?.nickname || user?.username || '我'}
                  </span>
                  <Icon name="chevron-down" className="hidden md:block w-3.5 h-3.5 text-[var(--color-text-muted)]" />
                </button>

                {menuOpen && (
                  <div
                    className="absolute right-0 mt-2 w-60 rounded-[14px] border border-[var(--color-border-strong)] bg-[var(--color-bg-surface)] shadow-[0_24px_60px_-16px_rgba(0,0,0,.55)] overflow-hidden page-enter"
                    role="menu"
                    aria-label="用户菜单"
                  >
                    <div className="px-4 py-3.5 border-b border-[var(--color-border)] flex items-center gap-3">
                      <Avatar user={user} size={40} />
                      <div className="min-w-0">
                        <div className="text-sm font-semibold truncate">{user?.nickname || user?.username}</div>
                        <div className="mt-0.5 flex items-center gap-1.5">
                          <span className="eyebrow-muted">@{user?.username || 'user'}</span>
                          <span className="tag tag-primary">{ROLE_LABEL[user?.role ?? 0]}</span>
                        </div>
                      </div>
                    </div>
                    <div className="p-1.5">
                      <Link
                        to="/profile"
                        onClick={() => setMenuOpen(false)}
                        className="nav-item !py-2"
                        role="menuitem"
                      >
                        <Icon name="user" className="w-4 h-4" />
                        个人中心
                      </Link>
                      <Link
                        to="/chat"
                        onClick={() => setMenuOpen(false)}
                        className="nav-item !py-2 sm:hidden"
                        role="menuitem"
                      >
                        <Icon name="chat" className="w-4 h-4" />
                        消息
                      </Link>
                      {user && user.role >= 2 && (
                        <Link
                          to="/admin"
                          onClick={() => setMenuOpen(false)}
                          className="nav-item !py-2"
                          role="menuitem"
                        >
                          <Icon name="shield" className="w-4 h-4" />
                          管理后台
                        </Link>
                      )}
                      <button
                        onClick={handleLogout}
                        className="nav-item !py-2 w-full text-left text-[var(--color-danger)] hover:!text-[var(--color-danger)]"
                        role="menuitem"
                      >
                        <Icon name="logout" className="w-4 h-4" />
                        退出登录
                      </button>
                    </div>
                  </div>
                )}
              </div>
            </>
          ) : (
            <>
              <Link to="/login" className="btn-ghost text-sm ml-1">
                登录
              </Link>
              <Link to="/register" className="btn-primary !py-2 !px-3.5 !text-[13px]">
                注册
              </Link>
            </>
          )}
        </div>
      </div>
    </header>
  )
}
