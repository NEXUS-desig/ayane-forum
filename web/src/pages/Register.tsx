import { type FormEvent, useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import Captcha from '../components/common/Captcha'
import AuthShell from '../components/layout/AuthShell'
import Icon from '../components/common/Icon'
import { authApi } from '../api/auth'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

export default function Register() {
  useDocumentTitle('注册')
  const navigate = useNavigate()
  const [form, setForm] = useState({
    username: '',
    email: '',
    code: '',
    password: '',
    confirmPassword: '',
    nickname: '',
  })
  const [captchaId, setCaptchaId] = useState('')
  const [captchaCode, setCaptchaCode] = useState('')
  const [captchaKey, setCaptchaKey] = useState(0) // 用于强制刷新 Captcha 组件
  const [loading, setLoading] = useState(false)
  const [sending, setSending] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null)

  // 倒计时
  useEffect(() => {
    if (countdown > 0) {
      timerRef.current = setInterval(() => {
        setCountdown((c) => {
          if (c <= 1) {
            if (timerRef.current) clearInterval(timerRef.current)
            return 0
          }
          return c - 1
        })
      }, 1000)
    }
    return () => {
      if (timerRef.current) clearInterval(timerRef.current)
    }
  }, [countdown])

  function validate() {
    const e: Record<string, string> = {}
    if (!form.username.trim()) e.username = '请输入用户名'
    else if (form.username.length < 3) e.username = '用户名至少 3 个字符'
    if (!form.email.trim()) e.email = '请输入邮箱'
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) e.email = '邮箱格式不正确'
    if (!form.code.trim()) e.code = '请输入验证码'
    else if (form.code.length !== 6) e.code = '验证码为 6 位数字'
    if (!form.password) e.password = '请输入密码'
    else if (form.password.length < 6) e.password = '密码至少 6 个字符'
    if (form.password !== form.confirmPassword) e.confirmPassword = '两次密码不一致'
    setErrors(e)
    return Object.keys(e).length === 0
  }

  type Field = keyof typeof form

  function setField(key: Field, value: string) {
    setForm((f) => ({ ...f, [key]: value }))
    if (errors[key]) {
      setErrors((prev) => {
        const next = { ...prev }
        delete next[key]
        return next
      })
    }
  }

  function focusFirstInvalid() {
    window.setTimeout(() => {
      document.querySelector<HTMLElement>('.auth-form [aria-invalid="true"]')?.focus()
    }, 0)
  }

  async function handleSendCode() {
    // 单独校验邮箱 + 图形验证码
    const err: Record<string, string> = {}
    if (!form.email.trim()) err.email = '请输入邮箱'
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) err.email = '邮箱格式不正确'
    if (!captchaCode.trim()) err.captcha = '请先输入图形验证码'
    if (Object.keys(err).length > 0) {
      setErrors((prev) => ({ ...prev, ...err }))
      focusFirstInvalid()
      return
    }
    setSending(true)
    try {
      await authApi.sendCode({
        email: form.email.trim(),
        captcha_id: captchaId,
        captcha_code: captchaCode.trim(),
      })
      toast.success('验证码已发送，请查收邮箱')
      setCountdown(60)
      // 验证码已被消费，刷新图形验证码
      setCaptchaCode('')
      setCaptchaKey((k) => k + 1)
    } catch {
      // 拦截器已弹错误，刷新图形验证码
      setCaptchaCode('')
      setCaptchaKey((k) => k + 1)
    } finally {
      setSending(false)
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!validate()) {
      focusFirstInvalid()
      return
    }
    setLoading(true)
    try {
      await authApi.registerByEmail({
        username: form.username,
        email: form.email.trim(),
        password: form.password,
        code: form.code.trim(),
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
    <AuthShell>
      <div className="auth-head">
        <div className="eyebrow mb-2.5">// CREATE ACCOUNT</div>
        <h2>加入绫音论坛</h2>
        <p>通过邮箱验证创建账号，之后即可发帖、评论和私信。</p>
      </div>

      <form onSubmit={handleSubmit} className="space-y-3.5">
        <div className="grid grid-cols-2 gap-3">
          <Input
            label="用户名"
            placeholder="3-20 个字符"
            autoComplete="username"
            value={form.username}
            onChange={(e) => setField('username', e.target.value)}
            error={errors.username}
          />
          <Input
            label="昵称（可选）"
            placeholder="不填用用户名"
            value={form.nickname}
            onChange={(e) => setField('nickname', e.target.value)}
          />
        </div>
        <Input
          label="邮箱"
          type="email"
          placeholder="your@example.com"
          autoComplete="email"
          value={form.email}
          onChange={(e) => setField('email', e.target.value)}
          error={errors.email}
        />
        <Captcha
          key={captchaKey}
          captchaCode={captchaCode}
          onCodeChange={(code) => {
            setCaptchaCode(code)
            if (errors.captcha) {
              setErrors((prev) => {
                const next = { ...prev }
                delete next.captcha
                return next
              })
            }
          }}
          onCaptchaChange={({ captchaId }) => setCaptchaId(captchaId)}
          error={errors.captcha}
        />
        <div className="flex gap-2 items-start">
          <div className="flex-1 min-w-0">
            <Input
              label="邮箱验证码"
              placeholder="6 位数字"
              inputMode="numeric"
              maxLength={6}
              value={form.code}
              onChange={(e) => setField('code', e.target.value.replace(/\D/g, ''))}
              error={errors.code}
            />
          </div>
          <Button
            type="button"
            variant="outline"
            onClick={handleSendCode}
            loading={sending}
            disabled={countdown > 0 || sending}
            className="mt-[26px] h-[44px] min-w-[104px] whitespace-nowrap !px-3.5 !text-[12.5px] sm:min-w-[124px]"
          >
            {countdown > 0 ? `${countdown}s 后重试` : '发送验证码'}
          </Button>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Input
            label="密码"
            type="password"
            placeholder="至少 6 个字符"
            autoComplete="new-password"
            value={form.password}
            onChange={(e) => setField('password', e.target.value)}
            error={errors.password}
          />
          <Input
            label="确认密码"
            type="password"
            placeholder="再次输入密码"
            autoComplete="new-password"
            value={form.confirmPassword}
            onChange={(e) => setField('confirmPassword', e.target.value)}
            error={errors.confirmPassword}
          />
        </div>
        <Button type="submit" loading={loading} className="w-full !py-3 mt-1">
          创建账号
          <Icon name="arrow-right" className="w-4 h-4" />
        </Button>
      </form>

      <p className="auth-foot">
        已有账号？
        <Link to="/login">直接登录</Link>
      </p>
    </AuthShell>
  )
}
