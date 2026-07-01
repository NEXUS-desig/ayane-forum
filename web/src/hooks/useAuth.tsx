import { Navigate, useLocation } from 'react-router-dom'
import type { ReactNode } from 'react'
import { useAuthStore } from '../stores/authStore'

// 登录守卫：未登录跳 /login
export function RequireAuth({ children }: { children: ReactNode }) {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const location = useLocation()
  if (!isAuthed) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }
  return <>{children}</>
}

// 管理员守卫：role < 2 跳首页
export function RequireAdmin({ children }: { children: ReactNode }) {
  const role = useAuthStore((s) => s.user?.role ?? 0)
  if (role < 2) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}

// 已登录禁止访问登录/注册
export function RedirectIfAuthed({ children }: { children: ReactNode }) {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  if (isAuthed) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}
