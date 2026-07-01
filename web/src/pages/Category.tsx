import { useParams } from 'react-router-dom'

export default function Category() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-[var(--color-primary-glow)]">版块 #{id}</h1>
      <div className="card p-8 text-center text-[var(--color-text-muted)]">
        <p>P2 阶段填充：版块下帖子列表</p>
      </div>
    </div>
  )
}
