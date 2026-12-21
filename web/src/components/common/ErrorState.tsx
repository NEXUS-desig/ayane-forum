import type { ReactNode } from 'react'
import Icon from './Icon'

interface Props {
  title?: string
  description?: string
  onRetry?: () => void
  action?: ReactNode
  compact?: boolean
}

/** 统一的请求失败状态：说明发生了什么，并给出明确的下一步。 */
export default function ErrorState({
  title = '信号暂时中断',
  description = '内容没有加载出来，请检查网络后重试。',
  onRetry,
  action,
  compact = false,
}: Props) {
  return (
    <div
      className={`empty-box ${compact ? '!py-8' : ''}`}
      role="alert"
      aria-live="polite"
    >
      <div className="empty-icon !border-[var(--color-danger)]/30 !bg-[var(--color-danger-soft)] !text-[var(--color-danger)]">
        <Icon name="alert" className="h-6 w-6" />
      </div>
      <p className="mb-1 font-semibold text-[var(--color-text-primary)]">{title}</p>
      <p className="mb-4 max-w-sm text-sm text-[var(--color-text-muted)]">{description}</p>
      {action}
      {onRetry && (
        <button onClick={onRetry} className="btn-outline !px-4 !py-2 !text-xs">
          <Icon name="refresh" className="h-3.5 w-3.5" />
          重新加载
        </button>
      )}
    </div>
  )
}
