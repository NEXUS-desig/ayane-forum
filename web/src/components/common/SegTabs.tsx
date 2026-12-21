import { useRef } from 'react'
import clsx from 'clsx'

export interface SegTabItem<T extends string> {
  value: T
  label: string
  count?: number
}

interface Props<T extends string> {
  items: SegTabItem<T>[]
  value: T
  onChange: (value: T) => void
  ariaLabel: string
  className?: string
  size?: 'sm' | 'md'
}

/** 等宽标签页切换，支持左右方向键 / Home / End 键盘操作。 */
export default function SegTabs<T extends string>({
  items,
  value,
  onChange,
  ariaLabel,
  className,
  size = 'md',
}: Props<T>) {
  const btnsRef = useRef<(HTMLButtonElement | null)[]>([])

  function handleKeyDown(e: React.KeyboardEvent<HTMLButtonElement>, index: number) {
    let next = -1
    if (e.key === 'ArrowRight') next = (index + 1) % items.length
    else if (e.key === 'ArrowLeft') next = (index - 1 + items.length) % items.length
    else if (e.key === 'Home') next = 0
    else if (e.key === 'End') next = items.length - 1
    if (next < 0) return
    e.preventDefault()
    onChange(items[next].value)
    btnsRef.current[next]?.focus()
  }

  return (
    <div
      role="tablist"
      aria-label={ariaLabel}
      className={clsx('seg-tabs', size === 'sm' && 'is-sm', className)}
    >
      {items.map((item, i) => {
        const active = item.value === value
        return (
          <button
            key={item.value}
            ref={(el) => {
              btnsRef.current[i] = el
            }}
            type="button"
            role="tab"
            aria-selected={active}
            tabIndex={active ? 0 : -1}
            onClick={() => onChange(item.value)}
            onKeyDown={(e) => handleKeyDown(e, i)}
            className={clsx('seg-tab', active && 'is-active')}
          >
            {item.label}
            {typeof item.count === 'number' && (
              <span className="seg-tab__count" aria-hidden>
                {item.count}
              </span>
            )}
          </button>
        )
      })}
    </div>
  )
}
