import type { ReactNode } from 'react'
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
          <strong>绫音交流论坛</strong>
          <span>AYANE FORUM</span>
        </div>
        <div className="auth-verse">
          <div className="auth-verse__label">// KIVOTOS PLAYER TERMINAL</div>
          <h1>把每一次开黑、<br />每一条攻略，<br />都留在这里。</h1>
          <p>一个属于玩家的安静角落：讨论版本、分享攻略、约上队友，也记录那些不值一提但很快乐的小事。</p>
        </div>
        <div className="auth-meta">
          <span>SIGNAL · ONLINE</span>
          <span>VER 1.8 / 2026</span>
        </div>
      </aside>
      <main className="auth-panel relative">
        <button
          type="button"
          onClick={toggleTheme}
          className="icon-btn absolute top-5 right-5"
          title={theme === 'dark' ? '切换到浅色' : '切换到深色'}
          aria-label="切换主题"
        >
          <Icon name={theme === 'dark' ? 'sun' : 'moon'} className="w-[18px] h-[18px]" />
        </button>
        <div className="auth-form page-enter">{children}</div>
      </main>
    </div>
  )
}
