import { useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import clsx from 'clsx'
import toast from 'react-hot-toast'
import type { Category } from '../../types'
import { categoryApi } from '../../api/category'
import { useAuthStore } from '../../stores/authStore'
import { useCategoryStore } from '../../stores/categoryStore'
import Icon from '../common/Icon'

interface Props {
  category: Pick<Category, 'id' | 'name' | 'joined' | 'member_count'>
  size?: 'sm' | 'md'
  className?: string
  /** 本地列表（例如圈子广场）需要同步时回调 */
  onChanged?: (joined: boolean, memberCount: number) => void
}

/** 加入 / 退出圈子按钮：登录后直接调用成员接口并同步全局圈子状态。 */
export default function JoinCircleButton({ category, size = 'sm', className, onChanged }: Props) {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const location = useLocation()
  const patchCategory = useCategoryStore((s) => s.patchCategory)
  const [pending, setPending] = useState(false)
  const joined = !!category.joined
  const sizeCls = size === 'sm' ? '!px-2.5 !py-1.5 !text-[11px]' : '!px-3.5 !py-2 !text-xs'

  if (!isAuthed) {
    return (
      <Link
        to="/login"
        state={{ from: location }}
        className={clsx('btn-outline shrink-0', sizeCls, className)}
        aria-label={`登录后加入圈子 ${category.name}`}
      >
        加入
      </Link>
    )
  }

  async function toggle() {
    if (pending) return
    setPending(true)
    try {
      const res = joined
        ? await categoryApi.leave(category.id)
        : await categoryApi.join(category.id)
      const { joined: nextJoined, member_count } = res.data
      patchCategory(category.id, { joined: nextJoined, member_count })
      onChanged?.(nextJoined, member_count)
      toast.success(nextJoined ? `已加入「${category.name}」` : `已退出「${category.name}」`)
    } catch {
      /* 拦截器已提示 */
    } finally {
      setPending(false)
    }
  }

  return (
    <button
      type="button"
      onClick={toggle}
      disabled={pending}
      aria-pressed={joined}
      aria-busy={pending || undefined}
      aria-label={joined ? `退出圈子 ${category.name}` : `加入圈子 ${category.name}`}
      title={joined ? '点击退出圈子' : '点击加入圈子'}
      className={clsx(
        'shrink-0 transition-colors',
        joined ? 'btn-ghost' : 'btn-primary',
        sizeCls,
        className,
      )}
    >
      {pending ? (
        <span
          className="h-3.5 w-3.5 rounded-full border-2 border-current border-t-transparent animate-spin"
          aria-hidden
        />
      ) : (
        <Icon name={joined ? 'check' : 'plus'} className="w-3.5 h-3.5" />
      )}
      {joined ? '已加入' : '加入'}
    </button>
  )
}
