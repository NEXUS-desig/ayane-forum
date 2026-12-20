import { useState, useEffect, useCallback } from 'react'
import { authApi, type CaptchaData } from '../../api/auth'
import Icon from './Icon'

interface CaptchaProps {
  // 当验证码 ID 变化时通知父组件（父组件用于提交表单）
  onCaptchaChange: (data: { captchaId: string; captchaCode: string }) => void
  // 父组件传回的当前用户输入，用于受控
  captchaCode: string
  onCodeChange: (code: string) => void
  error?: string
}

// 图形验证码组件：显示图片 + 输入框 + 点击刷新。
// 验证码 ID 由组件内部管理，通过 onCaptchaChange 回调上抛给父组件。
export default function Captcha({
  onCaptchaChange,
  captchaCode,
  onCodeChange,
  error,
}: CaptchaProps) {
  const [captcha, setCaptcha] = useState<CaptchaData | null>(null)
  const [loading, setLoading] = useState(false)

  const refresh = useCallback(async () => {
    setLoading(true)
    try {
      const res = await authApi.getCaptcha()
      setCaptcha(res.data)
      onCaptchaChange({ captchaId: res.data.captcha_id, captchaCode: '' })
    } catch {
      // 拦截器已弹错误
    } finally {
      setLoading(false)
    }
  }, [onCaptchaChange])

  // 首次挂载自动加载验证码
  useEffect(() => {
    refresh()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <div className="w-full">
      <label className="label">图形验证码</label>
      <div className="flex gap-2 items-stretch">
        <input
          type="text"
          placeholder="5 位字符"
          value={captchaCode}
          onChange={(e) => onCodeChange(e.target.value.toUpperCase())}
          maxLength={5}
          autoComplete="off"
          spellCheck={false}
          className="input-base flex-1 min-w-0 uppercase mono tracking-[0.2em]"
        />
        <button
          type="button"
          onClick={refresh}
          disabled={loading}
          title="点击刷新验证码"
          className="shrink-0 h-[44px] w-[128px] rounded-[10px] overflow-hidden border border-[var(--color-border)] hover:border-[var(--color-primary)] transition-colors disabled:opacity-50 bg-[var(--color-bg-raised)] relative group"
        >
          {loading ? (
            <span className="text-xs text-[var(--color-text-muted)]">加载中...</span>
          ) : captcha ? (
            <>
              <img src={captcha.image} alt="验证码" className="w-full h-full object-cover" />
              <span className="absolute inset-0 bg-[var(--color-bg-base)]/70 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                <Icon name="refresh" className="w-4 h-4 text-[var(--color-primary)]" />
              </span>
            </>
          ) : (
            <span className="text-xs text-[var(--color-text-muted)]">点击获取</span>
          )}
        </button>
      </div>
      {error && <p className="field-error">{error}</p>}
    </div>
  )
}
