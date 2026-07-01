import { useEffect, useState, FormEvent } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import MDEditor from '@uiw/react-md-editor'
import Input from '../components/common/Input'
import Button from '../components/common/Button'
import { postApi } from '../api/post'
import { useCategoryStore } from '../stores/categoryStore'
import { useAuthStore } from '../stores/authStore'

export default function PostEdit() {
  const { id } = useParams()
  const navigate = useNavigate()
  const isEdit = !!id
  const postId = Number(id)
  const categories = useCategoryStore((s) => s.categories)
  const loadCategories = useCategoryStore((s) => s.load)
  const user = useAuthStore((s) => s.user)

  const [categoryId, setCategoryId] = useState<number | ''>('')
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [loading, setLoading] = useState(false)
  const [fetching, setFetching] = useState(isEdit)

  useEffect(() => {
    loadCategories()
  }, [loadCategories])

  // 编辑模式：拉原帖
  useEffect(() => {
    if (!isEdit) return
    postApi.get(postId).then((res) => {
      const p = res.data
      if (user && p.user_id !== user.id && user.role < 2) {
        toast.error('无权编辑他人帖子')
        navigate(`/post/${postId}`)
        return
      }
      setCategoryId(p.category_id)
      setTitle(p.title)
      setContent(p.content)
    }).catch(() => {
      toast.error('帖子不存在')
      navigate('/')
    }).finally(() => setFetching(false))
  }, [isEdit, postId, user, navigate])

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!categoryId) {
      toast.error('请选择版块')
      return
    }
    if (!title.trim()) {
      toast.error('请输入标题')
      return
    }
    if (!content.trim()) {
      toast.error('请输入正文')
      return
    }
    setLoading(true)
    try {
      if (isEdit) {
        await postApi.update(postId, { title, content })
        toast.success('修改成功')
      } else {
        const res = await postApi.create({ category_id: Number(categoryId), title, content })
        toast.success('发帖成功')
        navigate(`/post/${res.data.id}`)
        return
      }
      navigate(`/post/${postId}`)
    } catch {
      // 拦截器已处理
    } finally {
      setLoading(false)
    }
  }

  if (fetching) {
    return <div className="card p-8 text-center text-[var(--color-text-muted)]">加载中...</div>
  }

  return (
    <div className="max-w-3xl mx-auto space-y-4">
      <h1 className="font-display text-2xl text-[var(--color-primary-glow)]">
        {isEdit ? '编辑帖子' : '发帖'}
      </h1>
      <form onSubmit={handleSubmit} className="card p-6 space-y-4">
        <div>
          <label className="block mb-1.5 text-sm text-[var(--color-text-secondary)]">版块</label>
          <select
            value={categoryId}
            onChange={(e) => setCategoryId(Number(e.target.value))}
            className="input-base w-full"
            disabled={isEdit}
          >
            <option value="">请选择版块</option>
            {categories.map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
        </div>
        <Input
          label="标题"
          placeholder="帖子标题（最多 100 字）"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          maxLength={100}
        />
        <div>
          <label className="block mb-1.5 text-sm text-[var(--color-text-secondary)]">正文</label>
          <div data-color-mode="dark">
            <MDEditor
              value={content}
              onChange={(val) => setContent(val || '')}
              height={400}
              preview="edit"
            />
          </div>
        </div>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={() => navigate(-1)}>取消</Button>
          <Button type="submit" loading={loading}>{isEdit ? '保存' : '发布'}</Button>
        </div>
      </form>
    </div>
  )
}
