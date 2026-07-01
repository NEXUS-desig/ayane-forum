import { useState, FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import { authApi } from '../api/auth'

export default function Register() {
  const navigate = useNavigate()
  const [form, setForm] = useState({
    username: '',
    password: '',
    confirmPassword: '',
    nickname: '',
  })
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
      <div className="w-full max-w-sm card p-8 shadow-[var(--shadow-glow-sm)]">
        <h1 className="font-display text-2xl text-center bg-gradient-to-r from-[var(--color-primary)] to-[var(--color-accent)] bg-clip-text text-transparent mb-2">
          加入我们
        </h1>
        <p className="text-center text-sm text-[var(--color-text-muted)] mb-6">
          注册 GAME FORUM 账号
        </p>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            label="用户名"
            placeholder="3-20 个字符"
            value={form.username}
            onChange={(e) => setForm((f) => ({ ...f, username: e.target.value }))}
            error={errors.username}
          />
          <Input
            label="昵称（可选）"
            placeholder="不填则用用户名"
            value={form.nickname}
            onChange={(e) => setForm((f) => ({ ...f, nickname: e.target.value }))}
          />
          <Input
            label="密码"
            type="password"
            placeholder="至少 6 个字符"
            value={form.password}
            onChange={(e) => setForm((f) => ({ ...f, password: e.target.value }))}
            error={errors.password}
          />
          <Input
            label="确认密码"
            type="password"
            placeholder="再次输入密码"
            value={form.confirmPassword}
            onChange={(e) => setForm((f) => ({ ...f, confirmPassword: e.target.value }))}
            error={errors.confirmPassword}
          />
          <Button type="submit" loading={loading} className="w-full">
            注册
          </Button>
        </form>

        <p className="text-center text-sm text-[var(--color-text-muted)] mt-6">
          已有账号？
          <Link to="/login" className="text-[var(--color-primary-glow)] hover:underline">
            去登录
          </Link>
        </p>
      </div>
    </div>
  )
}
