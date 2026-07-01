import { useParams } from 'react-router-dom'

export default function PostDetail() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-[var(--color-primary-glow)]">帖子 #{id}</h1>
      <div className="card p-8 text-center text-[var(--color-text-muted)]">
        <p>P2 阶段填充：帖子正文 + 评论楼中楼</p>
      </div>
    </div>
  )
}
