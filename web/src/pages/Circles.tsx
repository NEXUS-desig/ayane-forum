import { useEffect } from 'react'
import { Link } from 'react-router-dom'
import clsx from 'clsx'
import { useCategoryStore } from '../stores/categoryStore'
import { useAuthStore } from '../stores/authStore'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { Skeleton } from '../components/common/Skeleton'
import Icon from '../components/common/Icon'
import CircleMark from '../components/community/CircleMark'
import JoinCircleButton from '../components/community/JoinCircleButton'
import { formatCount } from '../utils/format'

/** 圈子广场：所有圈子卡片 + 加入/退出。 */
export default function Circles() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const categories = useCategoryStore((s) => s.categories)
  const loading = useCategoryStore((s) => s.loading)
  const error = useCategoryStore((s) => s.error)
  const loaded = useCategoryStore((s) => s.loaded)
  const load = useCategoryStore((s) => s.load)

  useEffect(() => {
    void load(true)
  }, [load])

  const joinedCount = categories.filter((c) => c.joined).length

  return (
    <div className="page-enter space-y-6">
      <header className="panel relative overflow-hidden grid-paper p-6 sm:p-8">
        <div
          className="absolute right-5 -bottom-7 font-display text-[120px] leading-none font-black text-[var(--color-primary)]/[0.07] select-none pointer-events-none hidden sm:block"
          aria-hidden
        >
          圈
        </div>
        <div className="relative flex flex-col sm:flex-row sm:items-end justify-between gap-5">
          <div className="min-w-0">
            <div className="eyebrow flex items-center gap-1.5 mb-2">
              <Icon name="compass" className="w-3 h-3" />
              // CIRCLES PLAZA
            </div>
            <h1 className="page-title">圈子广场</h1>
            <p className="mt-2 max-w-[52ch] text-sm leading-relaxed text-[var(--color-text-secondary)]">
              每个圈子都是一条专属频道。找到你感兴趣的话题，加入后就能在这里持续交流。
            </p>
          </div>
          <div className="flex items-center gap-2.5 shrink-0 relative">
            <div className="soft-panel px-3.5 py-2">
              <div className="stat__label">全部圈子</div>
              <div className="mt-1 font-mono text-xl font-bold leading-none tabular-nums">
                {formatCount(categories.length)}
              </div>
            </div>
            {isAuthed && (
              <div className="soft-panel px-3.5 py-2">
                <div className="stat__label">已加入</div>
                <div className="mt-1 font-mono text-xl font-bold leading-none text-[var(--color-primary)] tabular-nums">
                  {formatCount(joinedCount)}
                </div>
              </div>
            )}
          </div>
        </div>
      </header>

      {categories.length === 0 && loading && !loaded ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3" role="status" aria-label="正在加载圈子">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="panel p-5 space-y-3">
              <div className="flex items-start gap-3">
                <Skeleton className="h-11 w-11 rounded-[12px] shrink-0" />
                <div className="flex-1 space-y-2 pt-0.5">
                  <Skeleton className={i % 2 ? 'h-4 w-20' : 'h-4 w-28'} />
                  <Skeleton className="h-3 w-3/4" />
                </div>
              </div>
              <div className="pt-3 border-t border-[var(--color-border)] flex items-center justify-between">
                <Skeleton className="h-3 w-24" />
                <Skeleton className="h-7 w-16 rounded-[7px]" />
              </div>
            </div>
          ))}
          <span className="sr-only">加载中…</span>
        </div>
      ) : error && categories.length === 0 ? (
        <div className="panel">
          <ErrorState
            title="圈子列表加载失败"
            description="暂时无法获取圈子列表，请稍后重试。"
            onRetry={() => void load(true)}
          />
        </div>
      ) : categories.length === 0 ? (
        <div className="panel">
          <Empty
            title="还没有圈子"
            description="管理员创建圈子后，会显示在这里。"
            action={
              <Link to="/" className="btn-outline !py-2 !px-4 !text-xs">
                返回首页
              </Link>
            }
          />
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {categories.map((c) => {
            const joined = !!c.joined
            return (
              <article
                key={c.id}
                className={clsx('panel circle-card p-5 flex flex-col', joined && 'is-joined')}
              >
                <div className="flex items-start gap-3.5">
                  <Link to={`/category/${c.id}`} aria-label={`进入圈子 ${c.name}`} className="shrink-0 rounded-[12px]">
                    <CircleMark name={c.name} color={c.color} id={c.id} size={46} />
                  </Link>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2 flex-wrap">
                      <Link
                        to={`/category/${c.id}`}
                        className="text-[16px] font-bold tracking-tight text-[var(--color-text-primary)] transition-colors hover:text-[var(--color-primary)] truncate max-w-full"
                      >
                        {c.name}
                      </Link>
                      {joined && (
                        <span className="tag tag-primary">
                          <Icon name="check" className="w-2.5 h-2.5" /> 已加入
                        </span>
                      )}
                    </div>
                    <p className="mt-1.5 text-[12.5px] leading-relaxed text-[var(--color-text-secondary)] line-clamp-2 min-h-[2.6em]">
                      {c.description || '这个圈子还没有简介。'}
                    </p>
                  </div>
                </div>

                <div className="mt-auto pt-4">
                  <div className="border-t border-[var(--color-border)] pt-3 flex items-center justify-between gap-2">
                    <span className="inline-flex items-center gap-1.5 font-mono text-[11px] text-[var(--color-text-muted)] tabular-nums min-w-0">
                      <Icon name="users" className="w-3.5 h-3.5 shrink-0" />
                      <span className="truncate">{formatCount(c.member_count ?? 0)} 成员</span>
                      <span className="opacity-50" aria-hidden>
                        ·
                      </span>
                      <span className="truncate">{formatCount(c.post_count ?? 0)} 帖</span>
                    </span>
                    <div className="flex items-center gap-1.5 shrink-0">
                      <Link
                        to={`/category/${c.id}`}
                        className="btn-ghost !px-2.5 !py-1.5 !text-[11px] hidden sm:inline-flex"
                      >
                        进入
                        <Icon name="chevron-right" className="w-3 h-3" />
                      </Link>
                      <JoinCircleButton category={c} size="sm" />
                    </div>
                  </div>
                </div>
              </article>
            )
          })}
        </div>
      )}
    </div>
  )
}
