import { useEffect, useRef, useCallback } from 'react'

/**
 * 通用轮询 hook
 * - 页面不可见时自动暂停
 * - 组件卸载自动清理
 * @param fn 轮询函数
 * @param interval 间隔（毫秒）
 * @param enabled 是否启用
 */
export function usePolling(fn: () => Promise<void>, interval: number, enabled = true) {
  const fnRef = useRef(fn)
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null)

  const update = useCallback(() => {
    // 清理旧定时器
    if (timerRef.current) {
      clearInterval(timerRef.current)
      timerRef.current = null
    }
    if (!enabled) return
    // 立即执行一次
    fnRef.current()
    timerRef.current = setInterval(() => {
      if (document.visibilityState === 'visible') {
        fnRef.current()
      }
    }, interval)
  }, [interval, enabled])

  useEffect(() => {
    fnRef.current = fn
  })

  useEffect(() => {
    update()
    const onVisible = () => {
      if (document.visibilityState === 'visible') update()
    }
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      if (timerRef.current) clearInterval(timerRef.current)
    }
  }, [update])
}
