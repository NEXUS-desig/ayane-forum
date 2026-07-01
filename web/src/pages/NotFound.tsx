import { Link } from 'react-router-dom'

export default function NotFound() {
  return (
    <div className="min-h-[60vh] flex flex-col items-center justify-center text-center">
      <p className="font-display text-6xl text-[var(--color-primary)] mb-4">404</p>
      <p className="text-[var(--color-text-muted)] mb-6">页面不存在</p>
      <Link to="/" className="btn-primary">
        返回首页
      </Link>
    </div>
  )
}
