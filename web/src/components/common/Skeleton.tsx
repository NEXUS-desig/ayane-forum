import clsx from 'clsx'

/** 基础骨架块：仅作视觉占位，对读屏隐藏。 */
export function Skeleton({ className }: { className?: string }) {
  return <span aria-hidden className={clsx('skeleton', className)} />
}

/** 帖子列表骨架，外形与 .post-row 对齐，避免加载完成时跳动。 */
export function PostListSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="panel overflow-hidden" role="status" aria-label="正在加载帖子列表">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex items-start gap-3.5 border-b border-[var(--color-border)] px-[18px] py-[15px] last:border-0">
          <Skeleton className="h-9 w-9 shrink-0 rounded-[10px]" />
          <div className="min-w-0 flex-1 space-y-2.5">
            <Skeleton className={clsx('h-4', i % 3 === 0 ? 'w-[72%]' : i % 3 === 1 ? 'w-[58%]' : 'w-[64%]')} />
            <div className="flex items-center gap-2.5">
              <Skeleton className="h-3 w-20" />
              <Skeleton className="h-3 w-12" />
              <Skeleton className="hidden h-3 w-16 sm:block" />
            </div>
          </div>
          <div className="hidden shrink-0 gap-3 pt-0.5 sm:flex">
            <Skeleton className="h-3 w-10" />
            <Skeleton className="h-3 w-10" />
          </div>
        </div>
      ))}
      <span className="sr-only">加载中…</span>
    </div>
  )
}

/** 帖子详情骨架。 */
export function PostDetailSkeleton() {
  return (
    <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_292px]" role="status" aria-label="正在加载帖子">
      <div className="min-w-0 space-y-5">
        <div className="panel overflow-hidden">
          <div className="h-1 bg-[var(--color-primary)]/50" />
          <div className="space-y-5 p-5 sm:p-8">
            <Skeleton className="h-5 w-20 rounded-md" />
            <div className="space-y-2.5">
              <Skeleton className="h-8 w-[88%]" />
              <Skeleton className="h-8 w-[56%]" />
            </div>
            <div className="flex items-center gap-3 border-b border-[var(--color-border)] pb-5">
              <Skeleton className="h-10 w-10 rounded-xl" />
              <div className="space-y-2">
                <Skeleton className="h-3.5 w-28" />
                <Skeleton className="h-3 w-40" />
              </div>
            </div>
            <div className="space-y-3 pt-1">
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-[92%]" />
              <Skeleton className="h-4 w-[76%]" />
              <Skeleton className="mt-5 h-5 w-40" />
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-[84%]" />
              <Skeleton className="h-4 w-[63%]" />
            </div>
          </div>
        </div>
        <div className="panel p-5 sm:p-8">
          <Skeleton className="h-5 w-24" />
          <Skeleton className="mt-4 h-20 w-full rounded-xl" />
        </div>
      </div>
      <div className="hidden space-y-5 lg:block">
        <div className="panel space-y-3 p-5">
          <Skeleton className="h-3 w-24" />
          <Skeleton className="h-9 w-32" />
          <Skeleton className="h-3 w-40" />
        </div>
      </div>
    </div>
  )
}

/** 评论 / 回复骨架。 */
export function CommentListSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="divide-y divide-[var(--color-border)]" role="status" aria-label="正在加载评论">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex gap-3 px-5 py-5 sm:px-8">
          <Skeleton className="h-8 w-8 shrink-0 rounded-[10px]" />
          <div className="min-w-0 flex-1 space-y-2.5">
            <Skeleton className="h-3 w-32" />
            <Skeleton className="h-3.5 w-[88%]" />
            <Skeleton className="h-3.5 w-[62%]" />
          </div>
        </div>
      ))}
      <span className="sr-only">加载中…</span>
    </div>
  )
}

/** 通知列表骨架。 */
export function NotificationSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="panel overflow-hidden" role="status" aria-label="正在加载通知">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex gap-3 border-b border-[var(--color-border)] px-5 py-4 last:border-0">
          <Skeleton className="h-9 w-9 shrink-0 rounded-[10px]" />
          <div className="min-w-0 flex-1 space-y-2">
            <Skeleton className="h-3 w-20" />
            <Skeleton className={clsx('h-3.5', i % 2 ? 'w-[78%]' : 'w-[64%]')} />
            <Skeleton className="h-3 w-24" />
          </div>
        </div>
      ))}
      <span className="sr-only">加载中…</span>
    </div>
  )
}

/** 消息线程骨架。 */
export function MessageListSkeleton() {
  return (
    <div className="space-y-5 p-4" role="status" aria-label="正在加载消息">
      {[0, 1, 2, 3].map((i) => (
        <div key={i} className={clsx('flex gap-2.5', i % 2 === 0 ? 'justify-start' : 'justify-end')}>
          {i % 2 === 0 && <Skeleton className="h-8 w-8 shrink-0 rounded-[10px]" />}
          <div className={clsx('space-y-1.5', i % 2 === 0 ? 'items-start' : 'items-end')}>
            <Skeleton className={clsx('h-10 rounded-xl', i % 3 === 0 ? 'w-56' : 'w-40')} />
            <Skeleton className="h-2.5 w-14" />
          </div>
        </div>
      ))}
      <span className="sr-only">加载中…</span>
    </div>
  )
}
