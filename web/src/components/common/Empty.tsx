import type { ReactNode } from 'react'

interface Props {
  title?: string
  description?: string
  action?: ReactNode
}

export default function Empty({
  title = '暂无数据',
  description,
  action,
}: Props) {
  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      <div className="text-5xl mb-3 opacity-50">📭</div>
      <p className="text-[var(--color-text-secondary)] mb-1">{title}</p>
      {description && (
        <p className="text-sm text-[var(--color-text-muted)] mb-4">{description}</p>
      )}
      {action}
    </div>
  )
}
