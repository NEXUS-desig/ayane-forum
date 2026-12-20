import { Link } from 'react-router-dom'
import Icon from '../components/common/Icon'

export default function NotFound() {
  return (
    <div className="page-enter min-h-[60vh] flex flex-col items-center justify-center text-center">
      <div className="eyebrow mb-4">// SIGNAL LOST</div>
      <p className="display-title text-[84px] sm:text-[110px] leading-none text-[var(--color-primary)] tracking-tighter">
        404
      </p>
      <p className="mt-4 text-[var(--color-text-secondary)]">页面不存在，或者已经被移走了。</p>
      <Link to="/" className="btn-primary mt-7">
        <Icon name="arrow-left" className="w-4 h-4" />
        返回首页
      </Link>
    </div>
  )
}
