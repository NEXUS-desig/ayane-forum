import { Link } from 'react-router-dom'

export default function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <Link to="/" className="brand" aria-label="绫音社区首页">
      <span className="brand-mark" aria-hidden>
        绫
      </span>
      {!compact && (
        <span className="min-w-0">
          <span className="brand-name block truncate">绫音社区</span>
          <span className="brand-sub block">AYANE COMMUNITY</span>
        </span>
      )}
    </Link>
  )
}
