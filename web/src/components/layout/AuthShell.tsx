import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { useUiStore } from '../../stores/uiStore'
import Icon from '../common/Icon'

// 登录/注册的公共外壳：左侧插画 + 品牌叙事，右侧表单。
export default function AuthShell({ children }: { children: ReactNode }) {
  const theme = useUiStore((s) => s.theme)
  const toggleTheme = useUiStore((s) => s.toggleTheme)
  return (
    <div className="auth-shell">
      <aside className="auth-visual" aria-hidden>
        <div className="auth-visual__brand">
          <span className="brand-mark">绫</span>
          <strong>绫音社区</strong>
          <span>AYANE COMMUNITY</span>
        </div>
        <div className="auth-verse">
          <div className="auth-verse__label">// AZURE-VIOLET PLAYER TERMINAL</div>
          <h1>把每一次开黑、<br />每一条攻略，<br />都留在这里。</h1>
          <p>一个属于玩家的安静角落：讨论版本、分享攻略、约上队友，也记录那些不值一提但很快乐的小事。</p>
        </div>
        <div className="auth-meta">
          <span>SIGNAL · ONLINE</span>
          <span>VER 2.0 / 2026</span>
        </div>
      </aside>
      <main className="auth-panel relative">
        <Link to="/" className="auth-mobile-brand" aria-label="返回绫音社区首页">
          <span className="brand-mark" aria-hidden>绫</span>
          <span>
            <strong>绫音社区</strong>
            <small>AYANE COMMUNITY</small>
          </span>
        </Link>
        <button
          type="button"
          onClick={toggleTheme}
          className="icon-btn absolute top-5 right-5"
          title={theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'}
          aria-label={theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'}
        >
          <Icon name={theme === 'dark' ? 'sun' : 'moon'} className="w-[18px] h-[18px]" />
        </button>
        <div className="auth-form page-enter">{children}</div>
      </main>
    </div>
  )
}
