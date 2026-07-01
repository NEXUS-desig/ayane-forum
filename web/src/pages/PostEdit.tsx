import { useParams } from 'react-router-dom'

export default function PostEdit() {
  const { id } = useParams()
  return (
    <div className="space-y-4">
      <h1 className="font-display text-2xl text-[var(--color-primary-glow)]">
        {id ? '编辑帖子' : '发帖'}
      </h1>
      <div className="card p-8 text-center text-[var(--color-text-muted)]">
        <p>P2 阶段填充：发帖/编辑表单</p>
      </div>
    </div>
  )
}
