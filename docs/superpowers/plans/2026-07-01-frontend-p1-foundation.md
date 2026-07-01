# 前端 P1 基础架子实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭建前端项目骨架，完成登录注册闭环，所有页面占位可切换路由

**Architecture:** 在项目根 `web/` 下创建 Vite+React18+TS 项目，配置 Tailwind 深色游戏风主题，实现 axios 拦截器+token 管理+Zustand 状态+React Router 路由守卫，完成 Login/Register 页面对接后端 `/api/register` `/api/login` `/api/auth/logout`

**Tech Stack:** React 18 + TypeScript + Vite 5 + React Router 6 + Zustand + Tailwind CSS + axios + react-hot-toast

**关联 Spec:** `docs/superpowers/specs/2026-07-01-frontend-website-design.md`

**依赖:** 后端服务需在 `:8080` 运行（用于登录注册联调）

**后续计划:** P1 完成后生成 P2 论坛核心计划

---

## 文件结构（P1 产出）

```
web/
├── index.html
├── package.json
├── vite.config.ts
├── tailwind.config.ts
├── postcss.config.js
├── tsconfig.json
├── tsconfig.node.json
├── .gitignore
├── src/
│   ├── main.tsx              # 入口，挂载 React + Router + Toaster
│   ├── App.tsx               # 路由表 + 守卫
│   ├── index.css             # Tailwind 指令 + 全局样式
│   ├── types/
│   │   └── index.ts          # User/Response 等类型
│   ├── utils/
│   │   ├── token.ts          # localStorage token 存取
│   │   └── format.ts         # 时间/数字格式化
│   ├── api/
│   │   ├── request.ts        # axios 实例 + 拦截器
│   │   └── auth.ts           # register/login/logout
│   ├── stores/
│   │   ├── authStore.ts      # 登录态
│   │   ├── notifyStore.ts    # 未读数（占位，P3 填充）
│   │   └── uiStore.ts        # 侧边栏折叠
│   ├── hooks/
│   │   └── useAuth.ts        # 守卫 hook
│   ├── components/
│   │   ├── common/
│   │   │   ├── Button.tsx
│   │   │   ├── Input.tsx
│   │   │   └── Loading.tsx
│   │   └── layout/
│   │       ├── Layout.tsx    # Header+Sidebar+Outlet 容器
│   │       ├── Header.tsx    # 顶栏：Logo+通知/消息图标+头像下拉
│   │       └── Sidebar.tsx   # 侧边栏：版块导航+我的订阅（占位）
│   └── pages/
│       ├── Login.tsx
│       ├── Register.tsx
│       ├── Home.tsx          # 占位
│       ├── Category.tsx      # 占位
│       ├── PostDetail.tsx    # 占位
│       ├── PostEdit.tsx      # 占位
│       ├── Profile.tsx       # 占位
│       ├── Notifications.tsx # 占位
│       ├── Chat.tsx          # 占位
│       ├── Admin.tsx         # 占位
│       └── NotFound.tsx
```

---

## Task 1: 初始化 Vite 项目 + 依赖

**Files:**
- Create: `web/package.json`
- Create: `web/vite.config.ts`
- Create: `web/tsconfig.json`
- Create: `web/tsconfig.node.json`
- Create: `web/index.html`
- Create: `web/.gitignore`

- [ ] **Step 1: 用 Vite 脚手架创建项目**

```powershell
cd e:\项目\玩家交流论坛MC
npm create vite@latest web -- --template react-ts
```

- [ ] **Step 2: 安装依赖**

```powershell
cd web
npm install
npm install react-router-dom zustand axios react-hot-toast clsx date-fns
npm install -D tailwindcss @tailwindcss/typography postcss autoprefixer
```

- [ ] **Step 3: 配置 vite.config.ts（代理 /api 到后端）**

替换 `web/vite.config.ts`：
```ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
      '/health': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
})
```

- [ ] **Step 4: 配置 .gitignore**

替换 `web/.gitignore`：
```
node_modules
dist
dist-ssr
*.local
.vite
```

- [ ] **Step 5: 验证脚手架可启动**

Run: `cd web; npm run dev`
Expected: 控制台输出 `Local: http://localhost:5173/`，浏览器打开看到 Vite 默认页面
验证后 Ctrl+C 停止

- [ ] **Step 6: 提交**

```powershell
cd e:\项目\玩家交流论坛MC
git add web/
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 初始化 Vite+React+TS 项目及依赖"
```

---

## Task 2: Tailwind 深色游戏风主题

**Files:**
- Create: `web/tailwind.config.ts`
- Create: `web/postcss.config.js`
- Create: `web/src/index.css`

- [ ] **Step 1: 初始化 Tailwind 配置**

```powershell
cd web
npx tailwindcss init -p --ts
```

- [ ] **Step 2: 写入主题色板**

替换 `web/tailwind.config.ts`：
```ts
import type { Config } from 'tailwindcss'

export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        bg: {
          base:    '#0a0e1a',
          surface: '#131826',
          raised:  '#1c2333',
          hover:   '#252d40',
        },
        primary: {
          DEFAULT: '#7c3aed',
          hover:   '#6d28d9',
          glow:    '#a78bfa',
        },
        accent: {
          DEFAULT: '#06b6d4',
          online:  '#22c55e',
        },
        danger:  '#ef4444',
        warning: '#f59e0b',
        text: {
          primary:   '#f1f5f9',
          secondary: '#94a3b8',
          muted:     '#64748b',
        },
        border: '#2a3344',
      },
      fontFamily: {
        display: ['Orbitron', 'sans-serif'],
        sans: ['Inter', 'Microsoft YaHei', 'sans-serif'],
      },
      boxShadow: {
        glow: '0 0 20px rgba(124,58,237,0.4)',
        'glow-sm': '0 0 8px rgba(124,58,237,0.3)',
        'online': '0 0 8px #22c55e',
      },
      maxWidth: {
        content: '80rem',
      },
    },
  },
  plugins: [require('@tailwindcss/typography')],
} satisfies Config
```

- [ ] **Step 3: 写入全局样式**

替换 `web/src/index.css`：
```css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  html, body, #root {
    @apply h-full;
  }
  body {
    @apply bg-bg-base text-text-primary font-sans antialiased;
  }
  /* 滚动条 */
  ::-webkit-scrollbar { width: 8px; height: 8px; }
  ::-webkit-scrollbar-track { @apply bg-bg-base; }
  ::-webkit-scrollbar-thumb { @apply bg-border rounded; }
  ::-webkit-scrollbar-thumb:hover { @apply bg-primary-hover; }
}

@layer components {
  .card {
    @apply bg-bg-surface border border-border rounded-lg;
  }
  .card-hover {
    @apply transition-all duration-200 hover:border-primary/50 hover:-translate-y-0.5 hover:shadow-glow-sm;
  }
  .input-base {
    @apply bg-bg-raised border border-border rounded-md px-3 py-2 text-text-primary
           placeholder:text-text-muted focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary;
  }
  .btn-primary {
    @apply bg-primary hover:bg-primary-hover text-white font-medium rounded-md
           px-4 py-2 transition-colors disabled:opacity-50 disabled:cursor-not-allowed;
  }
  .btn-ghost {
    @apply text-text-secondary hover:text-text-primary hover:bg-bg-hover rounded-md px-3 py-2 transition-colors;
  }
}
```

- [ ] **Step 4: 验证样式生效**

修改 `web/src/App.tsx` 临时内容：
```tsx
export default function App() {
  return <div className="min-h-screen flex items-center justify-center">
    <h1 className="text-3xl font-display text-primary">论坛测试</h1>
  </div>
}
```

Run: `cd web; npm run dev`
Expected: 浏览器打开 `http://localhost:5173`，深色背景上显示紫色 "论坛测试" 文字
验证后恢复 App.tsx 为空组件（Task 6 会重写）

- [ ] **Step 5: 提交**

```powershell
git add web/tailwind.config.ts web/postcss.config.js web/src/index.css
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 Tailwind 深色游戏风主题"
```

---

## Task 3: 类型定义 + 工具函数

**Files:**
- Create: `web/src/types/index.ts`
- Create: `web/src/utils/token.ts`
- Create: `web/src/utils/format.ts`

- [ ] **Step 1: 写入类型定义**

创建 `web/src/types/index.ts`：
```ts
// 后端统一响应格式
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 用户
export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: number       // 0 普通 / 1 版主 / 2 管理员
  created_at: string
}

// 登录响应
export interface LoginResult {
  token: string
  user: User
}

// 分页响应
export interface Paginated<T> {
  list: T[]
  total: number
  page: number
  size: number
}
```

- [ ] **Step 2: 写入 token 工具**

创建 `web/src/utils/token.ts`：
```ts
const TOKEN_KEY = 'forum_token'

export const tokenUtil = {
  get(): string | null {
    return localStorage.getItem(TOKEN_KEY)
  },
  set(token: string): void {
    localStorage.setItem(TOKEN_KEY, token)
  },
  clear(): void {
    localStorage.removeItem(TOKEN_KEY)
  },
}
```

- [ ] **Step 3: 写入格式化工具**

创建 `web/src/utils/format.ts`：
```ts
import { format, formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'

// 完整时间：2026-07-01 14:30
export function formatTime(iso: string): string {
  return format(new Date(iso), 'yyyy-MM-dd HH:mm')
}

// 相对时间：3 小时前
export function formatRelative(iso: string): string {
  return formatDistanceToNow(new Date(iso), { addSuffix: true, locale: zhCN })
}

// 数字缩写：1.2k / 3.4w
export function formatCount(n: number): string {
  if (n < 1000) return String(n)
  if (n < 10000) return (n / 1000).toFixed(1) + 'k'
  return (n / 10000).toFixed(1) + 'w'
}
```

- [ ] **Step 4: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 5: 提交**

```powershell
git add web/src/types web/src/utils
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 类型定义与工具函数"
```

---

## Task 4: axios 实例 + 拦截器

**Files:**
- Create: `web/src/api/request.ts`

- [ ] **Step 1: 写入 axios 实例**

创建 `web/src/api/request.ts`：
```ts
import axios, { AxiosError } from 'axios'
import toast from 'react-hot-toast'
import { tokenUtil } from '../utils/token'

const request = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

// 请求拦截：注入 token
request.interceptors.request.use(cfg => {
  const token = tokenUtil.get()
  if (token) {
    cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})

// 响应拦截：解包 data + 统一错误
request.interceptors.response.use(
  res => res.data,
  (err: AxiosError<{ message?: string; code?: number }>) => {
    const status = err.response?.status
    const msg = err.response?.data?.message || '请求失败，请稍后重试'

    if (status === 401) {
      // token 过期/无效，清状态跳登录
      tokenUtil.clear()
      toast.error('登录已过期，请重新登录')
      // 用 location 跳转避免循环依赖 authStore
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    } else {
      toast.error(msg)
    }
    return Promise.reject(err)
  }
)

export default request
```

- [ ] **Step 2: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 3: 提交**

```powershell
git add web/src/api/request.ts
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 axios 实例与拦截器"
```

---

## Task 5: 状态管理 Stores

**Files:**
- Create: `web/src/stores/authStore.ts`
- Create: `web/src/stores/notifyStore.ts`
- Create: `web/src/stores/uiStore.ts`

- [ ] **Step 1: 写入 authStore**

创建 `web/src/stores/authStore.ts`：
```ts
import { create } from 'zustand'
import type { User } from '../types'
import { tokenUtil } from '../utils/token'

interface AuthState {
  token: string | null
  user: User | null
  isAuthed: boolean
  login: (token: string, user: User) => void
  setUser: (user: User) => void
  clear: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  token: tokenUtil.get(),
  user: null,
  isAuthed: !!tokenUtil.get(),
  login: (token, user) => {
    tokenUtil.set(token)
    set({ token, user, isAuthed: true })
  },
  setUser: (user) => set({ user }),
  clear: () => {
    tokenUtil.clear()
    set({ token: null, user: null, isAuthed: false })
  },
}))
```

- [ ] **Step 2: 写入 notifyStore（P3 填充逻辑）**

创建 `web/src/stores/notifyStore.ts`：
```ts
import { create } from 'zustand'

interface NotifyState {
  unreadCount: number      // 通知未读
  messageUnread: number    // 私信未读
  groupUnread: number      // 群聊未读
  setUnread: (key: 'unreadCount' | 'messageUnread' | 'groupUnread', n: number) => void
  decrement: (key: 'unreadCount' | 'messageUnread' | 'groupUnread', n?: number) => void
}

export const useNotifyStore = create<NotifyState>((set) => ({
  unreadCount: 0,
  messageUnread: 0,
  groupUnread: 0,
  setUnread: (key, n) => set({ [key]: n } as Pick<NotifyState, typeof key>),
  decrement: (key, n = 1) =>
    set((s) => ({ [key]: Math.max(0, s[key] - n) } as Pick<NotifyState, typeof key>)),
}))
```

- [ ] **Step 3: 写入 uiStore**

创建 `web/src/stores/uiStore.ts`：
```ts
import { create } from 'zustand'

interface UiState {
  sidebarCollapsed: boolean
  toggleSidebar: () => void
}

export const useUiStore = create<UiState>((set) => ({
  sidebarCollapsed: false,
  toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
}))
```

- [ ] **Step 4: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 5: 提交**

```powershell
git add web/src/stores
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 Zustand 状态管理（auth/notify/ui）"
```

---

## Task 6: API 模块 - auth

**Files:**
- Create: `web/src/api/auth.ts`

- [ ] **Step 1: 写入 auth API**

创建 `web/src/api/auth.ts`：
```ts
import request from './request'
import type { ApiResponse, LoginResult, User } from '../types'

export const authApi = {
  register: (data: { username: string; password: string; nickname?: string }) =>
    request.post<unknown, ApiResponse<User>>('/register', data),

  login: (data: { username: string; password: string }) =>
    request.post<unknown, ApiResponse<LoginResult>>('/login', data),

  logout: () =>
    request.post<unknown, ApiResponse<null>>('/auth/logout'),
}
```

- [ ] **Step 2: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 3: 提交**

```powershell
git add web/src/api/auth.ts
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 auth API 模块"
```

---

## Task 7: 通用组件

**Files:**
- Create: `web/src/components/common/Button.tsx`
- Create: `web/src/components/common/Input.tsx`
- Create: `web/src/components/common/Loading.tsx`

- [ ] **Step 1: 写入 Button**

创建 `web/src/components/common/Button.tsx`：
```tsx
import { ButtonHTMLAttributes } from 'react'
import clsx from 'clsx'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'ghost' | 'danger'
  loading?: boolean
}

export default function Button({
  variant = 'primary',
  loading = false,
  disabled,
  className,
  children,
  ...rest
}: ButtonProps) {
  const base = 'inline-flex items-center justify-center rounded-md px-4 py-2 font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed'
  const variants = {
    primary: 'bg-primary hover:bg-primary-hover text-white',
    ghost: 'text-text-secondary hover:text-text-primary hover:bg-bg-hover',
    danger: 'bg-danger hover:bg-red-600 text-white',
  }
  return (
    <button
      className={clsx(base, variants[variant], className)}
      disabled={disabled || loading}
      {...rest}
    >
      {loading && (
        <svg className="animate-spin -ml-1 mr-2 h-4 w-4" viewBox="0 0 24 24" fill="none">
          <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
          <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
        </svg>
      )}
      {children}
    </button>
  )
}
```

- [ ] **Step 2: 写入 Input**

创建 `web/src/components/common/Input.tsx`：
```tsx
import { InputHTMLAttributes, forwardRef } from 'react'
import clsx from 'clsx'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, className, ...rest }, ref) => {
    return (
      <div className="w-full">
        {label && <label className="block mb-1.5 text-sm text-text-secondary">{label}</label>}
        <input
          ref={ref}
          className={clsx('input-base w-full', error && 'border-danger', className)}
          {...rest}
        />
        {error && <p className="mt-1 text-xs text-danger">{error}</p>}
      </div>
    )
  }
)
Input.displayName = 'Input'
export default Input
```

- [ ] **Step 3: 写入 Loading**

创建 `web/src/components/common/Loading.tsx`：
```tsx
export default function Loading({ label = '加载中...' }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center py-12 text-text-muted">
      <svg className="animate-spin h-8 w-8 mb-3 text-primary" viewBox="0 0 24 24" fill="none">
        <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
        <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
      </svg>
      <span className="text-sm">{label}</span>
    </div>
  )
}
```

- [ ] **Step 4: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 5: 提交**

```powershell
git add web/src/components/common
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 通用组件 Button/Input/Loading"
```

---

## Task 8: Layout 布局组件

**Files:**
- Create: `web/src/components/layout/Header.tsx`
- Create: `web/src/components/layout/Sidebar.tsx`
- Create: `web/src/components/layout/Layout.tsx`

- [ ] **Step 1: 写入 Header**

创建 `web/src/components/layout/Header.tsx`：
```tsx
import { Link, useNavigate } from 'react-router-dom'
import { useState, useRef, useEffect } from 'react'
import { useAuthStore } from '../../stores/authStore'
import { useNotifyStore } from '../../stores/notifyStore'
import { authApi } from '../../api/auth'

export default function Header() {
  const navigate = useNavigate()
  const { user, isAuthed, clear } = useAuthStore()
  const { unreadCount, messageUnread, groupUnread } = useNotifyStore()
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
    } catch { /* 拦截器已处理 */ }
    clear()
    navigate('/login')
  }

  return (
    <header className="sticky top-0 z-40 h-16 flex flex-col bg-bg-surface border-b border-border">
      <div className="h-px bg-gradient-to-r from-transparent via-primary to-transparent" />
      <div className="flex-1 flex items-center justify-between px-4 max-w-content mx-auto">
        {/* Logo */}
        <Link to="/" className="font-display text-xl bg-gradient-to-r from-primary to-accent bg-clip-text text-transparent">
          GAME FORUM
        </Link>

        {/* 右侧操作 */}
        <div className="flex items-center gap-2">
          {isAuthed ? (
            <>
              {/* 通知 */}
              <Link to="/notifications" className="relative btn-ghost p-2" title="通知">
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 17h5l-1.4-1.4A2 2 0 0118 14.2V11a6 6 0 10-12 0v3.2c0 .5-.2 1-.6 1.4L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                </svg>
                {unreadCount > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 bg-danger text-white text-xs rounded-full min-w-[18px] h-[18px] flex items-center justify-center px-1">
                    {unreadCount > 99 ? '99+' : unreadCount}
                  </span>
                )}
              </Link>
              {/* 消息 */}
              <Link to="/chat" className="relative btn-ghost p-2" title="消息">
                <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.4-4 8-9 8a9.9 9.9 0 01-4-.8L3 21l1.8-4.2A9.9 9.9 0 013 12c0-4.4 4-8 9-8s9 3.6 9 8z" />
                </svg>
                {totalMsgUnread > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 bg-danger text-white text-xs rounded-full min-w-[18px] h-[18px] flex items-center justify-center px-1">
                    {totalMsgUnread > 99 ? '99+' : totalMsgUnread}
                  </span>
                )}
              </Link>
              {/* 用户下拉 */}
              <div className="relative" ref={menuRef}>
                <button onClick={() => setMenuOpen(v => !v)} className="flex items-center gap-2 btn-ghost p-1">
                  <div className="w-8 h-8 rounded-full bg-primary/20 border border-primary/40 flex items-center justify-center text-sm font-medium text-primary-glow">
                    {user?.nickname?.[0] || user?.username?.[0] || 'U'}
                  </div>
                  <span className="text-sm hidden sm:block">{user?.nickname || user?.username}</span>
                </button>
                {menuOpen && (
                  <div className="absolute right-0 mt-2 w-44 card py-1 shadow-glow-sm">
                    <Link to="/profile" onClick={() => setMenuOpen(false)} className="block px-4 py-2 text-sm hover:bg-bg-hover">个人中心</Link>
                    {user?.role === 2 && (
                      <Link to="/admin" onClick={() => setMenuOpen(false)} className="block px-4 py-2 text-sm hover:bg-bg-hover">管理面板</Link>
                    )}
                    <button onClick={handleLogout} className="block w-full text-left px-4 py-2 text-sm text-danger hover:bg-bg-hover">登出</button>
                  </div>
                )}
              </div>
            </>
          ) : (
            <>
              <Link to="/login" className="btn-ghost text-sm">登录</Link>
              <Link to="/register" className="btn-primary text-sm">注册</Link>
            </>
          )}
        </div>
      </div>
    </header>
  )
}
```

- [ ] **Step 2: 写入 Sidebar**

创建 `web/src/components/layout/Sidebar.tsx`：
```tsx
import { Link, useLocation } from 'react-router-dom'
import { useUiStore } from '../../stores/uiStore'
import clsx from 'clsx'

export default function Sidebar() {
  const { sidebarCollapsed } = useUiStore()
  const location = useLocation()

  const navItems = [
    { to: '/', label: '首页', icon: '🏠' },
    { to: '/chat', label: '消息', icon: '✉️' },
    { to: '/notifications', label: '通知', icon: '🔔' },
    { to: '/profile', label: '我的', icon: '👤' },
  ]

  return (
    <aside className={clsx(
      'shrink-0 border-r border-border bg-bg-surface transition-all',
      sidebarCollapsed ? 'w-16' : 'w-60'
    )}>
      <nav className="p-2 space-y-1">
        {navItems.map(item => {
          const active = location.pathname === item.to
          return (
            <Link
              key={item.to}
              to={item.to}
              className={clsx(
                'flex items-center gap-3 px-3 py-2 rounded-md text-sm transition-colors relative',
                active
                  ? 'bg-primary/10 text-primary-glow'
                  : 'text-text-secondary hover:text-text-primary hover:bg-bg-hover'
              )}
            >
              {active && <span className="absolute left-0 top-0 bottom-0 w-[3px] bg-primary shadow-glow-sm rounded-r" />}
              <span className="text-lg">{item.icon}</span>
              {!sidebarCollapsed && <span>{item.label}</span>}
            </Link>
          )
        })}
      </nav>
      {!sidebarCollapsed && (
        <div className="px-4 py-3 mt-2 border-t border-border">
          <p className="text-xs text-text-muted uppercase tracking-wider mb-2">版块</p>
          <p className="text-xs text-text-muted">P2 阶段填充</p>
        </div>
      )}
    </aside>
  )
}
```

- [ ] **Step 3: 写入 Layout**

创建 `web/src/components/layout/Layout.tsx`：
```tsx
import { Outlet } from 'react-router-dom'
import { useAuthStore } from '../../stores/authStore'
import Header from './Header'
import Sidebar from './Sidebar'

export default function Layout() {
  const isAuthed = useAuthStore(s => s.isAuthed)

  return (
    <div className="min-h-screen flex flex-col">
      <Header />
      <div className="flex flex-1 max-w-content mx-auto w-full">
        {isAuthed && <Sidebar />}
        <main className="flex-1 min-w-0 p-4">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
```

- [ ] **Step 4: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 5: 提交**

```powershell
git add web/src/components/layout
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 Layout 布局（Header/Sidebar）"
```

---

## Task 9: 登录注册页面

**Files:**
- Create: `web/src/pages/Login.tsx`
- Create: `web/src/pages/Register.tsx`

- [ ] **Step 1: 写入 Login 页面**

创建 `web/src/pages/Login.tsx`：
```tsx
import { useState, FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import { authApi } from '../api/auth'
import { useAuthStore } from '../stores/authStore'

export default function Login() {
  const navigate = useNavigate()
  const login = useAuthStore(s => s.login)
  const [form, setForm] = useState({ username: '', password: '' })
  const [loading, setLoading] = useState(false)
  const [errors, setErrors] = useState<{ username?: string; password?: string }>({})

  function validate() {
    const e: typeof errors = {}
    if (!form.username.trim()) e.username = '请输入用户名'
    if (!form.password) e.password = '请输入密码'
    setErrors(e)
    return Object.keys(e).length === 0
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!validate()) return
    setLoading(true)
    try {
      const res = await authApi.login(form)
      login(res.data.token, res.data.user)
      toast.success('登录成功')
      navigate('/')
    } catch {
      // 拦截器已弹错误
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center px-4">
      <div className="w-full max-w-sm card p-8 shadow-glow-sm">
        <h1 className="font-display text-2xl text-center bg-gradient-to-r from-primary to-accent bg-clip-text text-transparent mb-2">
          欢迎回来
        </h1>
        <p className="text-center text-sm text-text-muted mb-6">登录 GAME FORUM</p>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            label="用户名"
            placeholder="请输入用户名"
            value={form.username}
            onChange={e => setForm(f => ({ ...f, username: e.target.value }))}
            error={errors.username}
          />
          <Input
            label="密码"
            type="password"
            placeholder="请输入密码"
            value={form.password}
            onChange={e => setForm(f => ({ ...f, password: e.target.value }))}
            error={errors.password}
          />
          <Button type="submit" loading={loading} className="w-full">
            登录
          </Button>
        </form>

        <p className="text-center text-sm text-text-muted mt-6">
          还没有账号？<Link to="/register" className="text-primary-glow hover:underline">立即注册</Link>
        </p>
      </div>
    </div>
  )
}
```

- [ ] **Step 2: 写入 Register 页面**

创建 `web/src/pages/Register.tsx`：
```tsx
import { useState, FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import { authApi } from '../api/auth'

export default function Register() {
  const navigate = useNavigate()
  const [form, setForm] = useState({ username: '', password: '', confirmPassword: '', nickname: '' })
  const [loading, setLoading] = useState(false)
  const [errors, setErrors] = useState<Record<string, string>>({})

  function validate() {
    const e: Record<string, string> = {}
    if (!form.username.trim()) e.username = '请输入用户名'
    else if (form.username.length < 3) e.username = '用户名至少 3 个字符'
    if (!form.password) e.password = '请输入密码'
    else if (form.password.length < 6) e.password = '密码至少 6 个字符'
    if (form.password !== form.confirmPassword) e.confirmPassword = '两次密码不一致'
    setErrors(e)
    return Object.keys(e).length === 0
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!validate()) return
    setLoading(true)
    try {
      await authApi.register({
        username: form.username,
        password: form.password,
        nickname: form.nickname || undefined,
      })
      toast.success('注册成功，请登录')
      navigate('/login')
    } catch {
      // 拦截器已弹错误
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center px-4">
      <div className="w-full max-w-sm card p-8 shadow-glow-sm">
        <h1 className="font-display text-2xl text-center bg-gradient-to-r from-primary to-accent bg-clip-text text-transparent mb-2">
          加入我们
        </h1>
        <p className="text-center text-sm text-text-muted mb-6">注册 GAME FORUM 账号</p>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            label="用户名"
            placeholder="3-20 个字符"
            value={form.username}
            onChange={e => setForm(f => ({ ...f, username: e.target.value }))}
            error={errors.username}
          />
          <Input
            label="昵称（可选）"
            placeholder="不填则用用户名"
            value={form.nickname}
            onChange={e => setForm(f => ({ ...f, nickname: e.target.value }))}
          />
          <Input
            label="密码"
            type="password"
            placeholder="至少 6 个字符"
            value={form.password}
            onChange={e => setForm(f => ({ ...f, password: e.target.value }))}
            error={errors.password}
          />
          <Input
            label="确认密码"
            type="password"
            placeholder="再次输入密码"
            value={form.confirmPassword}
            onChange={e => setForm(f => ({ ...f, confirmPassword: e.target.value }))}
            error={errors.confirmPassword}
          />
          <Button type="submit" loading={loading} className="w-full">
            注册
          </Button>
        </form>

        <p className="text-center text-sm text-text-muted mt-6">
          已有账号？<Link to="/login" className="text-primary-glow hover:underline">去登录</Link>
        </p>
      </div>
    </div>
  )
}
```

- [ ] **Step 3: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 4: 提交**

```powershell
git add web/src/pages/Login.tsx web/src/pages/Register.tsx
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 登录注册页面"
```

---

## Task 10: 占位页面

**Files:**
- Create: `web/src/pages/Home.tsx`
- Create: `web/src/pages/Category.tsx`
- Create: `web/src/pages/PostDetail.tsx`
- Create: `web/src/pages/PostEdit.tsx`
- Create: `web/src/pages/Profile.tsx`
- Create: `web/src/pages/Notifications.tsx`
- Create: `web/src/pages/Chat.tsx`
- Create: `web/src/pages/Admin.tsx`
- Create: `web/src/pages/NotFound.tsx`

- [ ] **Step 1: 写入所有占位页面**

每个页面结构相同，仅文案不同。逐一创建：

`web/src/pages/Home.tsx`：
```tsx
export default function Home() {
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">首页</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P2 阶段填充：版块入口卡片 + 最新/热门帖列表</p>
      </div>
    </div>
  )
}
```

`web/src/pages/Category.tsx`：
```tsx
import { useParams } from 'react-router-dom'
export default function Category() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">版块 #{id}</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P2 阶段填充：版块下帖子列表</p>
      </div>
    </div>
  )
}
```

`web/src/pages/PostDetail.tsx`：
```tsx
import { useParams } from 'react-router-dom'
export default function PostDetail() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">帖子 #{id}</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P2 阶段填充：帖子正文 + 评论楼中楼</p>
      </div>
    </div>
  )
}
```

`web/src/pages/PostEdit.tsx`：
```tsx
import { useParams } from 'react-router-dom'
export default function PostEdit() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">{id ? '编辑帖子' : '发帖'}</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P2 阶段填充：发帖/编辑表单</p>
      </div>
    </div>
  )
}
```

`web/src/pages/Profile.tsx`：
```tsx
export default function Profile() {
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">个人中心</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P5 阶段填充：个人资料 + 修改密码 + 收藏/订阅 tab</p>
      </div>
    </div>
  )
}
```

`web/src/pages/Notifications.tsx`：
```tsx
export default function Notifications() {
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">通知</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P3 阶段填充：通知列表 + 标记已读</p>
      </div>
    </div>
  )
}
```

`web/src/pages/Chat.tsx`：
```tsx
export default function Chat() {
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">消息</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P4 阶段填充：私信 + 群聊</p>
      </div>
    </div>
  )
}
```

`web/src/pages/Admin.tsx`：
```tsx
export default function Admin() {
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-primary-glow">管理面板</h1>
      <div className="card p-8 text-center text-text-muted">
        <p>P5 阶段填充：版块管理 + 角色管理</p>
      </div>
    </div>
  )
}
```

`web/src/pages/NotFound.tsx`：
```tsx
import { Link } from 'react-router-dom'
export default function NotFound() {
  return (
    <div className="min-h-[60vh] flex flex-col items-center justify-center text-center">
      <p className="font-display text-6xl text-primary mb-4">404</p>
      <p className="text-text-muted mb-6">页面不存在</p>
      <Link to="/" className="btn-primary">返回首页</Link>
    </div>
  )
}
```

- [ ] **Step 2: 验证编译**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

- [ ] **Step 3: 提交**

```powershell
git add web/src/pages/Home.tsx web/src/pages/Category.tsx web/src/pages/PostDetail.tsx web/src/pages/PostEdit.tsx web/src/pages/Profile.tsx web/src/pages/Notifications.tsx web/src/pages/Chat.tsx web/src/pages/Admin.tsx web/src/pages/NotFound.tsx
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 占位页面（P2-P5 填充）"
```

---

## Task 11: 路由表 + 守卫 + 入口

**Files:**
- Create: `web/src/hooks/useAuth.ts`
- Create: `web/src/App.tsx`
- Modify: `web/src/main.tsx`

- [ ] **Step 1: 写入守卫 hook**

创建 `web/src/hooks/useAuth.ts`：
```tsx
import { Navigate, useLocation } from 'react-router-dom'
import type { ReactNode } from 'react'
import { useAuthStore } from '../stores/authStore'

// 登录守卫：未登录跳 /login
export function RequireAuth({ children }: { children: ReactNode }) {
  const isAuthed = useAuthStore(s => s.isAuthed)
  const location = useLocation()
  if (!isAuthed) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }
  return <>{children}</>
}

// 管理员守卫：role < 2 跳首页
export function RequireAdmin({ children }: { children: ReactNode }) {
  const role = useAuthStore(s => s.user?.role ?? 0)
  if (role < 2) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}

// 已登录禁止访问登录/注册
export function RedirectIfAuthed({ children }: { children: ReactNode }) {
  const isAuthed = useAuthStore(s => s.isAuthed)
  if (isAuthed) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}
```

- [ ] **Step 2: 写入 App 路由表**

替换 `web/src/App.tsx`：
```tsx
import { lazy, Suspense } from 'react'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Layout from './components/layout/Layout'
import Loading from './components/common/Loading'
import { RequireAuth, RequireAdmin, RedirectIfAuthed } from './hooks/useAuth'

const Home = lazy(() => import('./pages/Home'))
const Login = lazy(() => import('./pages/Login'))
const Register = lazy(() => import('./pages/Register'))
const Category = lazy(() => import('./pages/Category'))
const PostDetail = lazy(() => import('./pages/PostDetail'))
const PostEdit = lazy(() => import('./pages/PostEdit'))
const Profile = lazy(() => import('./pages/Profile'))
const Notifications = lazy(() => import('./pages/Notifications'))
const Chat = lazy(() => import('./pages/Chat'))
const Admin = lazy(() => import('./pages/Admin'))
const NotFound = lazy(() => import('./pages/NotFound'))

export default function App() {
  return (
    <BrowserRouter>
      <Suspense fallback={<Loading />}>
        <Routes>
          {/* 公开页面 */}
          <Route path="/login" element={<RedirectIfAuthed><Login /></RedirectIfAuthed>} />
          <Route path="/register" element={<RedirectIfAuthed><Register /></RedirectIfAuthed>} />

          {/* 布局包裹的页面 */}
          <Route element={<Layout />}>
            {/* 公开浏览 */}
            <Route path="/" element={<Home />} />
            <Route path="/category/:id" element={<Category />} />
            <Route path="/post/:id" element={<PostDetail />} />

            {/* 需登录 */}
            <Route path="/post/new" element={<RequireAuth><PostEdit /></RequireAuth>} />
            <Route path="/post/edit/:id" element={<RequireAuth><PostEdit /></RequireAuth>} />
            <Route path="/profile" element={<RequireAuth><Profile /></RequireAuth>} />
            <Route path="/profile/favorites" element={<RequireAuth><Profile /></RequireAuth>} />
            <Route path="/profile/subscriptions" element={<RequireAuth><Profile /></RequireAuth>} />
            <Route path="/notifications" element={<RequireAuth><Notifications /></RequireAuth>} />
            <Route path="/chat" element={<RequireAuth><Chat /></RequireAuth>} />

            {/* 管理员 */}
            <Route path="/admin" element={<RequireAuth><RequireAdmin><Admin /></RequireAdmin></RequireAuth>} />

            {/* 404 */}
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </Suspense>
    </BrowserRouter>
  )
}
```

- [ ] **Step 3: 写入 main.tsx**

替换 `web/src/main.tsx`：
```tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { Toaster } from 'react-hot-toast'
import App from './App'
import './index.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
    <Toaster
      position="top-center"
      toastOptions={{
        style: {
          background: '#1c2333',
          color: '#f1f5f9',
          border: '1px solid #2a3344',
        },
      }}
    />
  </StrictMode>
)
```

- [ ] **Step 4: 清理脚手架默认文件**

删除 Vite 默认的 `web/src/App.css`（如果存在）和 `web/src/assets/` 目录（如果存在）：
```powershell
cd web
Remove-Item -Path src\App.css -ErrorAction SilentlyContinue
Remove-Item -Path src\assets -Recurse -ErrorAction SilentlyContinue
```

- [ ] **Step 5: 验证编译 + 构建**

Run: `cd web; npx tsc --noEmit`
Expected: 无错误

Run: `cd web; npm run build`
Expected: 构建成功，产物在 `web/dist/`

- [ ] **Step 6: 提交**

```powershell
git add web/src/hooks web/src/App.tsx web/src/main.tsx
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "feat(web): P1 路由表 + 守卫 + 入口（含 Toaster）"
```

---

## Task 12: P1 端到端联调验证

**前提:** 后端服务在 `:8080` 运行（Docker 或本机直跑）

- [ ] **Step 1: 启动前端 dev server**

Run: `cd web; npm run dev`
Expected: 控制台输出 `http://localhost:5173/`

- [ ] **Step 2: 验证路由切换**

浏览器打开 `http://localhost:5173`：
- 首页显示"首页"+"P2 阶段填充"
- 访问 `/login` 看到登录表单
- 访问 `/register` 看到注册表单
- 访问 `/chat`（未登录）自动跳回 `/login`
- 访问不存在路径看到 404

- [ ] **Step 3: 验证登录闭环（需后端运行）**

在登录页输入后端默认管理员账号（用户名 `admin`，密码 `admin123`）：
- 点击登录 → 成功后跳首页
- Header 右上角显示头像 + 昵称
- 访问 `/admin` 能进入管理面板占位页
- 点击头像下拉 → 登出 → 跳回 `/login`

- [ ] **Step 4: 验证注册闭环**

在注册页注册新账号 → 成功后跳登录页 → 用新账号登录成功

- [ ] **Step 5: 验证深色主题**

确认：深色背景、紫色 Logo、紫色按钮、Header 底部紫色发光线、滚动条深色样式

- [ ] **Step 6: 停止 dev server 并提交最终状态**

```powershell
git add -A
git -c user.name="trae" -c user.email="dev@trae.com" commit -m "chore(web): P1 端到端联调验证通过" --allow-empty
```

---

## P1 完成标志

- [x] Vite+React+TS 项目可启动
- [x] Tailwind 深色游戏风主题生效
- [x] 登录/注册闭环对接后端
- [x] 路由守卫工作（未登录跳 /login，非管理员不能进 /admin）
- [x] 所有 11 个页面占位可路由切换
- [x] Header 显示登录态/未读数占位
- [x] `npm run build` 构建成功
- [x] 端到端联调通过（登录/注册/登出）

## P1 完成后

生成 P2 论坛核心实施计划（版块/帖子/评论/markdown）。
