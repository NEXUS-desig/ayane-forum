import { useState, FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import { authApi } from '../api/auth'
import { useAuthStore } from '../stores/authStore'

export default function Login() {
  const navigate = useNavigate()
  const login = useAuthStore((s) => s.login)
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
      <div className="w-full max-w-sm card p-8 shadow-[var(--shadow-glow-sm)]">
        <h1 className="font-display text-2xl text-center bg-gradient-to-r from-[var(--color-primary)] to-[var(--color-accent)] bg-clip-text text-transparent mb-2">
          欢迎回来
        </h1>
        <p className="text-center text-sm text-[var(--color-text-muted)] mb-6">
          登录 GAME FORUM
        </p>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            label="用户名"
            placeholder="请输入用户名"
            value={form.username}
            onChange={(e) => setForm((f) => ({ ...f, username: e.target.value }))}
            error={errors.username}
          />
          <Input
            label="密码"
            type="password"
            placeholder="请输入密码"
            value={form.password}
            onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))}
            error={errors.password}
          />
          <Button type="submit" loading={loading} className="w-full">
            登录
          </Button>
        </form>

        <p className="text-center text-sm text-[var(--color-text-muted)] mt-6">
          还没有账号？
          <Link to="/register" className="text-[var(--color-primary-glow)] hover:underline">
            立即注册
          </Link>
        </p>
      </div>
    </div>
  )
}
