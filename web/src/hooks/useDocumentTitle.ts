import { useEffect } from 'react'

const BASE_TITLE = '绫音交流论坛'

/** 保持浏览器标签标题与当前页面一致。 */
export function useDocumentTitle(title?: string | null) {
  useEffect(() => {
    document.title = title ? `${title} · ${BASE_TITLE}` : BASE_TITLE
    return () => {
      document.title = BASE_TITLE
    }
  }, [title])
}
