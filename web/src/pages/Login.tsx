import { type FormEvent, useState } from 'react'
import { Link, useNavigate, useLocation } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import Captcha from '../components/common/Captcha'
import AuthShell from '../components/layout/AuthShell'
import Icon from '../components/common/Icon'
import { authApi } from '../api/auth'
import { useAuthStore } from '../stores/authStore'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

export default function Login() {
  useDocumentTitle('登录')
  const navigate = useNavigate()
  const location = useLocation()
  const login = useAuthStore((s) => s.login)
  const [form, setForm] = useState({ username: '', password: '' })
  const [captchaId, setCaptchaId] = useState('')
  const [captchaCode, setCaptchaCode] = useState('')
  const [captchaKey, setCaptchaKey] = useState(0) // 用于强制刷新 Captcha 组件
  const [loading, setLoading] = useState(false)
  const [errors, setErrors] = useState<{ username?: string; password?: string; captcha?: string }>({})

  function validate() {
    const e: typeof errors = {}
    if (!form.username.trim()) e.username = '请输入用户名'
    if (!form.password) e.password = '请输入密码'
    if (!captchaCode.trim()) e.captcha = '请输入图形验证码'
    setErrors(e)
    return Object.keys(e).length === 0
  }

  function setField(key: 'username' | 'password', value: string) {
    setForm((f) => ({ ...f, [key]: value }))
    if (errors[key]) setErrors((e) => ({ ...e, [key]: undefined }))
  }

  function focusFirstInvalid() {
    window.setTimeout(() => {
      document.querySelector<HTMLElement>('.auth-form [aria-invalid="true"]')?.focus()
    }, 0)
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!validate()) {
      focusFirstInvalid()
      return
    }
    setLoading(true)
    try {
      const res = await authApi.login({
        username: form.username,
        password: form.password,
        captcha_id: captchaId,
        captcha_code: captchaCode.trim(),
      })
      login(res.data.token, res.data.user)
      toast.success('登录成功')
      const from = (location.state as { from?: { pathname?: string } } | null)?.from?.pathname
      navigate(from && from !== '/login' ? from : '/', { replace: true })
    } catch {
      // 拦截器已弹错误，验证码已被一次性消费，刷新图形验证码
      setCaptchaCode('')
      setCaptchaKey((k) => k + 1)
    } finally {
      setLoading(false)
    }
  }

  return (
    <AuthShell>
      <div className="auth-head">
        <div className="eyebrow mb-2.5">// SIGN IN</div>
        <h2>欢迎回来</h2>
        <p>登录后继续参与讨论，查看通知与私信。</p>
      </div>

      <form onSubmit={handleSubmit} className="space-y-4">
        <Input
          label="用户名"
          placeholder="请输入用户名"
          autoComplete="username"
          value={form.username}
          onChange={(e) => setField('username', e.target.value)}
          error={errors.username}
        />
        <Input
          label="密码"
          type="password"
          placeholder="请输入密码"
          autoComplete="current-password"
          value={form.password}
          onChange={(e) => setField('password', e.target.value)}
          error={errors.password}
        />
        <Captcha
          key={captchaKey}
          captchaCode={captchaCode}
          onCodeChange={(code) => {
            setCaptchaCode(code)
            if (errors.captcha) setErrors((e) => ({ ...e, captcha: undefined }))
          }}
          onCaptchaChange={({ captchaId }) => setCaptchaId(captchaId)}
          error={errors.captcha}
        />
        <Button type="submit" loading={loading} className="w-full !py-3 mt-1">
          登录
          <Icon name="arrow-right" className="w-4 h-4" />
        </Button>
      </form>

      <p className="auth-foot">
        还没有账号？
        <Link to="/register">创建一个</Link>
      </p>
    </AuthShell>
  )
}
