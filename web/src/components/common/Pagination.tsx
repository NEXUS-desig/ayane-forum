import clsx from 'clsx'
import Icon from './Icon'

interface Props {
  page: number
  total: number
  size: number
  onChange: (page: number) => void
}

/** 生成 1 … 4 5 6 … 12 形式的页码，避免长列表页码无限增长。 */
function pageItems(page: number, totalPages: number): (number | 'gap')[] {
  if (totalPages <= 7) return Array.from({ length: totalPages }, (_, i) => i + 1)
  const items: (number | 'gap')[] = [1]
  const start = Math.max(2, Math.min(page - 1, totalPages - 4))
  const end = Math.min(totalPages - 1, Math.max(page + 1, 5))
  if (start > 2) items.push('gap')
  for (let i = start; i <= end; i++) items.push(i)
  if (end < totalPages - 1) items.push('gap')
  items.push(totalPages)
  return items
}

export default function Pagination({ page, total, size, onChange }: Props) {
  const totalPages = Math.ceil(total / size) || 1
  if (totalPages <= 1) return null
  const current = Math.min(Math.max(1, page), totalPages)

  function go(next: number) {
    if (next === current || next < 1 || next > totalPages) return
    onChange(next)
  }

  return (
    <nav
      className="pagination flex flex-wrap items-center justify-between gap-3 border-t border-[var(--color-border)] px-4 py-3.5"
      aria-label="分页"
    >
      <span className="hidden text-[11px] text-[var(--color-text-muted)] sm:block">
        第 <strong className="font-mono font-semibold text-[var(--color-text-secondary)]">{current}</strong> / {totalPages} 页
        <span className="mx-1.5 opacity-40">·</span>共 {total} 条
      </span>
      <div className="flex w-full items-center justify-center gap-1 sm:w-auto">
        <button
          type="button"
          onClick={() => go(current - 1)}
          disabled={current <= 1}
          className="btn-ghost !h-9 !w-9 !justify-center !p-0 disabled:opacity-30"
          aria-label="上一页"
        >
          <Icon name="arrow-left" className="h-4 w-4" />
        </button>
        {pageItems(current, totalPages).map((item, i) =>
          item === 'gap' ? (
            <span key={`gap-${i}`} className="select-none px-1 font-mono text-xs text-[var(--color-text-muted)]" aria-hidden>
              …
            </span>
          ) : (
            <button
              key={item}
              type="button"
              onClick={() => go(item)}
              aria-label={`第 ${item} 页`}
              aria-current={item === current ? 'page' : undefined}
              className={clsx(
                'h-9 min-w-9 rounded-[8px] px-2 font-mono text-xs font-semibold transition-colors',
                item === current
                  ? 'bg-[var(--color-primary)] text-[var(--color-on-primary)]'
                  : 'text-[var(--color-text-secondary)] hover:bg-[var(--color-bg-hover)] hover:text-[var(--color-text-primary)]',
              )}
            >
              {String(item).padStart(2, '0')}
            </button>
          ),
        )}
        <button
          type="button"
          onClick={() => go(current + 1)}
          disabled={current >= totalPages}
          className="btn-ghost !h-9 !w-9 !justify-center !p-0 disabled:opacity-30"
          aria-label="下一页"
        >
          <Icon name="arrow-right" className="h-4 w-4" />
        </button>
      </div>
    </nav>
  )
}
