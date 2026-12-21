import { useEffect, useState } from 'react'
import clsx from 'clsx'
import type { User } from '../../types'
import { userColor } from '../../utils/avatar'

export default function Avatar({
  user,
  size = 36,
  className,
  ring = false,
}: {
  user?: Partial<User> | null
  size?: number
  className?: string
  ring?: boolean
}) {
  const name = user?.nickname || user?.username || '?'
  const ch = name.trim().slice(0, 1).toUpperCase() || '?'
  const src = user?.avatar
  const [failed, setFailed] = useState(false)

  // 切换头像时重置失败状态，否则同一组件换图后仍会显示占位。
  useEffect(() => {
    setFailed(false)
  }, [src])

  return (
    <span
      className={clsx('avatar', ring && 'avatar-ring', className)}
      style={{
        width: size,
        height: size,
        fontSize: Math.round(size * 0.42),
        borderRadius: Math.round(size * 0.3),
        ['--avatar-color' as string]: userColor(user),
      }}
      aria-hidden
    >
      {src && !failed ? (
        <img
          src={src}
          alt=""
          loading="lazy"
          draggable={false}
          onError={() => setFailed(true)}
        />
      ) : (
        ch
      )}
    </span>
  )
}
