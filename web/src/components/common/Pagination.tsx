import clsx from 'clsx'
import Icon from './Icon'

interface Props {
  page: number
  total: number
  size: number
  onChange: (page: number) => void
}

export default function Pagination({ page, total, size, onChange }: Props) {
  const totalPages = Math.ceil(total / size) || 1
  if (totalPages <= 1) return null

  const pages: number[] = []
  const start = Math.max(1, page - 2)
  const end = Math.min(totalPages, start + 4)
  for (let i = start; i <= end; i++) pages.push(i)

  return (
    <div className="flex items-center justify-center gap-1.5 py-5">
      <button
        disabled={page <= 1}
        onClick={() => onChange(page - 1)}
        className="btn-ghost px-2.5 py-1.5 text-xs disabled:opacity-30"
        aria-label="上一页"
      >
        <Icon name="arrow-left" className="w-4 h-4" />
      </button>
      {start > 1 && (
        <>
          <button onClick={() => onChange(1)} className="pager-btn">
            1
          </button>
          {start > 2 && <span className="px-1.5 text-[var(--color-text-muted)] mono text-xs">…</span>}
        </>
      )}
      {pages.map((n) => (
        <button
          key={n}
          onClick={() => onChange(n)}
          className={clsx('pager-btn', n === page && 'is-active')}
          aria-current={n === page ? 'page' : undefined}
        >
          {n}
        </button>
      ))}
      {end < totalPages && (
        <>
          {end < totalPages - 1 && <span className="px-1.5 text-[var(--color-text-muted)] mono text-xs">…</span>}
          <button onClick={() => onChange(totalPages)} className="pager-btn">
            {totalPages}
          </button>
        </>
      )}
      <button
        disabled={page >= totalPages}
        onClick={() => onChange(page + 1)}
        className="btn-ghost px-2.5 py-1.5 text-xs disabled:opacity-30"
        aria-label="下一页"
      >
        <Icon name="arrow-right" className="w-4 h-4" />
      </button>
    </div>
  )
}
