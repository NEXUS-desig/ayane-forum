export default function Loading({ label = '加载中...' }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center py-14 text-[var(--color-text-muted)]">
      <div className="relative w-9 h-9 mb-3">
        <span className="absolute inset-0 rounded-full border-2 border-[var(--color-border)]" />
        <span className="absolute inset-0 rounded-full border-2 border-transparent border-t-[var(--color-primary)] animate-spin" />
      </div>
      <span className="text-xs mono tracking-widest uppercase">{label}</span>
    </div>
  )
}
