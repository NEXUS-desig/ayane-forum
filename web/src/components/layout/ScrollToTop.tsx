import { useEffect } from 'react'
import { useLocation } from 'react-router-dom'

/**
 * 路由切换时回到顶部；带 hash 时定位到对应锚点。
 * BrowserRouter 默认不处理滚动，列表翻到很深处再打开帖子会保留旧位置。
 */
export default function ScrollToTop() {
  const { pathname, hash } = useLocation()

  useEffect(() => {
    if (hash) {
      const id = decodeURIComponent(hash.slice(1))
      // 等目标页面完成首帧渲染再定位。
      const timer = window.setTimeout(() => {
        document.getElementById(id)?.scrollIntoView({ block: 'start' })
      }, 50)
      return () => window.clearTimeout(timer)
    }
    window.scrollTo(0, 0)
  }, [pathname, hash])

  return null
}
