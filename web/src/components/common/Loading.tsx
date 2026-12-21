export default function Loading({ label = '加载中...' }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center py-14 text-[var(--color-text-muted)]" role="status" aria-live="polite">
      <div className="relative w-9 h-9 mb-3">
        <span className="absolute inset-0 rounded-full border-2 border-[var(--color-border)]" />
        <span className="absolute inset-0 rounded-full border-2 border-transparent border-t-[var(--color-primary)] animate-spin" />
      </div>
      <span className="text-xs mono tracking-widest uppercase">{label}</span>
    </div>
  )
}

/** 首屏 / 路由懒加载时使用，避免只显示页面顶部的一个小转圈。 */
export function PageLoading({ label = '连接学园终端' }: { label?: string }) {
  return (
    <div className="grid min-h-dvh place-items-center bg-[var(--color-bg-base)]" role="status" aria-live="polite">
      <div className="flex flex-col items-center gap-5">
        <span className="brand-mark !h-12 !w-12 !text-xl">绫</span>
        <div className="h-px w-36 overflow-hidden bg-[var(--color-border)]">
          <span className="block h-full w-1/2 animate-[boot-scan_1.1s_ease-in-out_infinite] bg-[var(--color-primary)]" />
        </div>
        <span className="font-mono text-[10px] uppercase tracking-[0.22em] text-[var(--color-text-muted)]">{label}</span>
      </div>
    </div>
  )
}
