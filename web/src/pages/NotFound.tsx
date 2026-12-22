import { Link, useNavigate } from 'react-router-dom'
import Icon from '../components/common/Icon'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

export default function NotFound() {
  useDocumentTitle('页面不存在')
  const navigate = useNavigate()
  return (
    <div className="page-enter grid min-h-[64vh] place-items-center py-6">
      <div className="corner-frame panel relative w-full max-w-[560px] overflow-hidden px-6 py-10 text-center sm:px-10">
        <div className="grid-paper absolute inset-0 opacity-50" aria-hidden />
        <div className="absolute inset-x-0 top-0 h-1 bg-[var(--color-primary)]/70" aria-hidden />
        <div className="relative">
          <div className="eyebrow mb-4">// SIGNAL LOST</div>
          <p className="display-title text-[88px] leading-none tracking-tighter text-[var(--color-primary)] sm:text-[112px]">
            404
          </p>
          <h1 className="mt-4 text-lg font-bold tracking-tight text-[var(--color-text-primary)]">页面走丢了</h1>
          <p className="mx-auto mt-2 max-w-[34ch] text-sm leading-relaxed text-[var(--color-text-secondary)]">
            这个地址不存在，或者内容已经被移走。检查一下链接，也可以从下面重新出发。
          </p>
          <div className="mt-7 flex flex-wrap items-center justify-center gap-2.5">
            <Link to="/" className="btn-primary">
              <Icon name="arrow-left" className="h-4 w-4" />
              返回首页
            </Link>
            <button onClick={() => navigate(-1)} className="btn-outline">
              返回上一页
            </button>
          </div>
          <div className="mt-8 font-mono text-[10px] uppercase tracking-[0.18em] text-[var(--color-text-muted)]">
            ERR_ROUTE_NO_MATCH · AYANE COMMUNITY
          </div>
        </div>
      </div>
    </div>
  )
}
