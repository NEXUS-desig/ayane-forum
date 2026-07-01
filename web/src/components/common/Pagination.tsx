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
    <div className="flex items-center justify-center gap-1 py-4">
      <button
        disabled={page <= 1}
        onClick={() => onChange(page - 1)}
        className="btn-ghost px-3 py-1 text-sm disabled:opacity-30"
      >
        上一页
      </button>
      {start > 1 && <span className="px-2 text-[var(--color-text-muted)]">...</span>}
      {pages.map((p) => (
        <button
          key={p}
          onClick={() => onChange(p)}
          className={`px-3 py-1 rounded text-sm ${
            p === page
              ? 'bg-[var(--color-primary)] text-white'
              : 'btn-ghost'
          }`}
        >
          {p}
        </button>
      ))}
      {end < totalPages && <span className="px-2 text-[var(--color-text-muted)]">...</span>}
      <button
        disabled={page >= totalPages}
        onClick={() => onChange(page + 1)}
        className="btn-ghost px-3 py-1 text-sm disabled:opacity-30"
      >
        下一页
      </button>
    </div>
  )
}
