import { useEffect } from 'react'
import clsx from 'clsx'
import toast from 'react-hot-toast'
import { useCommunityStore } from '../../stores/communityStore'
import Icon from '../common/Icon'
import ExpProgress from '../common/ExpProgress'
import ErrorState from '../common/ErrorState'
import { Skeleton } from '../common/Skeleton'

/** 每日签到 + 等级经验进度卡片（首页右栏）。 */
export default function CheckinCard({ className }: { className?: string }) {
  const checkin = useCommunityStore((s) => s.checkin)
  const loading = useCommunityStore((s) => s.checkinLoading)
  const error = useCommunityStore((s) => s.checkinError)
  const checking = useCommunityStore((s) => s.checking)
  const loadCheckin = useCommunityStore((s) => s.loadCheckin)
  const checkIn = useCommunityStore((s) => s.checkIn)

  useEffect(() => {
    void loadCheckin()
  }, [loadCheckin])

  async function handleCheckin() {
    const res = await checkIn()
    if (!res) return
    if (res.already) toast.success('今天已经签到过啦')
    else toast.success(`签到成功，获得 ${res.gained_exp} EXP`)
  }

  return (
    <section className={clsx('panel p-4 sm:p-5 relative overflow-hidden', className)} aria-label="每日签到">
      <div className="absolute right-0 top-0 w-28 h-28 pointer-events-none opacity-[0.55]" aria-hidden>
        <div className="absolute right-3 top-3 w-16 h-16 rounded-full border border-[var(--color-accent)]/40" />
        <div className="absolute right-8 top-8 w-6 h-6 rounded-full border-2 border-[var(--color-accent)]/50" />
      </div>

      <div className="relative flex items-start justify-between gap-3 mb-3.5">
        <div>
          <div className="eyebrow flex items-center gap-1.5 mb-1">
            <Icon name="calendar" className="w-3 h-3" />
            // DAILY CHECK-IN
          </div>
          <h2 className="text-[15px] font-bold tracking-tight flex items-center gap-2">
            每日签到
            {checkin?.checked_in_today && <span className="tag tag-accent">已签到</span>}
          </h2>
        </div>
        <span className="grid h-9 w-9 place-items-center rounded-[11px] bg-[var(--color-accent-soft)] text-[var(--color-accent)] shrink-0">
          <Icon name="flame" className="w-[18px] h-[18px]" />
        </span>
      </div>

      {checkin === null && loading ? (
        <div role="status" aria-label="正在加载签到状态" className="space-y-2.5">
          <Skeleton className="h-11 w-full rounded-[10px]" />
          <Skeleton className="h-3.5 w-2/3" />
          <Skeleton className="h-9 w-full rounded-[9px]" />
          <span className="sr-only">加载中…</span>
        </div>
      ) : checkin === null && error ? (
        <ErrorState
          compact
          title="签到状态未同步"
          description="暂时读不到签到与等级信息。"
          onRetry={() => void loadCheckin(true)}
        />
      ) : checkin ? (
        <>
          <div className="grid grid-cols-2 gap-2.5 mb-3.5">
            <div className="soft-panel px-3 py-2.5">
              <div className="stat__label flex items-center gap-1">
                <Icon name="flame" className="w-3 h-3 text-[var(--color-accent)]" />
                连续签到
              </div>
              <div className="mt-1 font-mono text-[22px] font-bold leading-none tabular-nums">
                {checkin.streak}
                <span className="ml-1 text-[11px] font-medium text-[var(--color-text-muted)]">天</span>
              </div>
            </div>
            <div className="soft-panel px-3 py-2.5">
              <div className="stat__label">累计签到</div>
              <div className="mt-1 font-mono text-[22px] font-bold leading-none tabular-nums">
                {checkin.total_days}
                <span className="ml-1 text-[11px] font-medium text-[var(--color-text-muted)]">天</span>
              </div>
            </div>
          </div>

          <div
            className={clsx(
              'mb-3 flex items-center justify-between gap-2 rounded-[9px] border px-3 py-2 text-[12px]',
              checkin.checked_in_today
                ? 'border-[var(--color-accent)]/35 bg-[var(--color-accent-soft)] text-[var(--color-text-secondary)]'
                : 'border-[var(--color-border)] bg-[var(--color-bg-raised)] text-[var(--color-text-secondary)]',
            )}
            aria-live="polite"
          >
            <span>{checkin.checked_in_today ? '今日经验已到账' : '今日签到可得经验'}</span>
            <span className="font-mono font-bold text-[var(--color-accent)] tabular-nums">
              +{checkin.today_exp} EXP
            </span>
          </div>

          <button
            type="button"
            onClick={handleCheckin}
            disabled={checkin.checked_in_today || checking}
            aria-busy={checking || undefined}
            className={clsx(
              'w-full !py-2.5',
              checkin.checked_in_today ? 'btn-soft !cursor-default opacity-90' : 'btn-primary',
            )}
          >
            {checking ? (
              <span
                className="h-3.5 w-3.5 rounded-full border-2 border-current border-t-transparent animate-spin"
                aria-hidden
              />
            ) : (
              <Icon name={checkin.checked_in_today ? 'check' : 'calendar'} className="w-4 h-4" />
            )}
            {checking ? '签到中…' : checkin.checked_in_today ? '今日已签到' : '立即签到'}
          </button>

          <div className="mt-4 pt-3.5 border-t border-[var(--color-border)]">
            <div className="eyebrow-muted mb-2">// LEVEL PROGRESS</div>
            <ExpProgress
              level={checkin.level}
              exp={checkin.exp}
              nextLevelExp={checkin.next_level_exp}
              progress={checkin.progress}
            />
          </div>
        </>
      ) : null}
    </section>
  )
}
