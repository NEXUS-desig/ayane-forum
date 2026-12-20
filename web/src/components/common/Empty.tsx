import type { ReactNode } from 'react'
import Icon from './Icon'

interface Props {
  title?: string
  description?: string
  action?: ReactNode
}

export default function Empty({
  title = '暂无内容',
  description,
  action,
}: Props) {
  return (
    <div className="empty-box">
      <div className="empty-icon">
        <Icon name="file" className="w-6 h-6" />
      </div>
      <p className="text-[var(--color-text-primary)] font-semibold mb-1">{title}</p>
      {description && <p className="text-sm text-[var(--color-text-muted)] mb-4 max-w-sm">{description}</p>}
      {action}
    </div>
  )
}
