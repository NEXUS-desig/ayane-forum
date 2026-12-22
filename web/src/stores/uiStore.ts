import { create } from 'zustand'

export type Theme = 'dark' | 'light'

const THEME_KEY = 'forum-theme'

// 从 localStorage 读取初始主题（默认 light：粉白樱花主题）
function getInitialTheme(): Theme {
  if (typeof window === 'undefined') return 'light'
  const saved = localStorage.getItem(THEME_KEY)
  return saved === 'dark' ? 'dark' : 'light'
}

// 将主题同步到 <html> class 和 localStorage
function applyTheme(theme: Theme) {
  if (typeof document === 'undefined') return
  const root = document.documentElement
  if (theme === 'light') {
    root.classList.add('light')
  } else {
    root.classList.remove('light')
  }
  localStorage.setItem(THEME_KEY, theme)
  // 同步移动端浏览器地址栏 / 状态栏颜色
  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', theme === 'light' ? '#faf8f9' : '#201c24')
}

interface UiState {
  sidebarCollapsed: boolean
  toggleSidebar: () => void
  theme: Theme
  toggleTheme: () => void
  setTheme: (t: Theme) => void
}

export const useUiStore = create<UiState>((set) => ({
  sidebarCollapsed: false,
  toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
  theme: getInitialTheme(),
  toggleTheme: () =>
    set((s) => {
      const next: Theme = s.theme === 'dark' ? 'light' : 'dark'
      applyTheme(next)
      return { theme: next }
    }),
  setTheme: (t) => {
    applyTheme(t)
    set({ theme: t })
  },
}))

// 模块加载时立即同步 html class（防 FOUC，配合 main.tsx 提前调用）
applyTheme(getInitialTheme())
