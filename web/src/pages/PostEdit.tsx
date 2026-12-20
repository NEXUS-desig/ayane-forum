import { type FormEvent, useEffect, useState } from 'react'
import { useParams, useNavigate, useSearchParams, Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import MDEditor from '@uiw/react-md-editor'
import Button from '../components/common/Button'
import Icon from '../components/common/Icon'
import { postApi } from '../api/post'
import { useCategoryStore } from '../stores/categoryStore'
import { useAuthStore } from '../stores/authStore'
import { useUiStore } from '../stores/uiStore'
import clsx from 'clsx'

type ViewMode = 'edit' | 'split' | 'preview'

export default function PostEdit() {
  const { id } = useParams()
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const isEdit = !!id
  const postId = Number(id)
  const categories = useCategoryStore((s) => s.categories)
  const loadCategories = useCategoryStore((s) => s.load)
  const user = useAuthStore((s) => s.user)
  const theme = useUiStore((s) => s.theme)

  const [categoryId, setCategoryId] = useState<number | ''>('')
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [loading, setLoading] = useState(false)
  const [fetching, setFetching] = useState(isEdit)
  const [view, setView] = useState<ViewMode>('edit')

  useEffect(() => {
    loadCategories()
  }, [loadCategories])

  // 从版块页进入时预选版块
  useEffect(() => {
    if (isEdit) return
    const q = Number(searchParams.get('category'))
    if (q) setCategoryId(q)
  }, [isEdit, searchParams])

  // 编辑模式：拉原帖
  useEffect(() => {
    if (!isEdit) return
    postApi
      .get(postId)
      .then((res) => {
        const p = res.data
        if (user && p.user_id !== user.id) {
          toast.error('无权编辑他人帖子')
          navigate(`/post/${postId}`)
          return
        }
        setCategoryId(p.category_id)
        setTitle(p.title)
        setContent(p.content)
      })
      .catch(() => {
        toast.error('帖子不存在')
        navigate('/')
      })
      .finally(() => setFetching(false))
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
    return (
      <div className="panel p-8 text-center text-[var(--color-text-muted)] page-enter">加载帖子中…</div>
    )
  }

  const selectedCat = categories.find((c) => c.id === Number(categoryId))

  return (
    <div className="page-enter max-w-[1060px] mx-auto space-y-5">
      <div className="flex items-center gap-1.5 text-xs text-[var(--color-text-muted)]">
        <Link to="/" className="hover:text-[var(--color-primary)] transition-colors">首页</Link>
        <Icon name="chevron-right" className="w-3 h-3" />
        <span>{isEdit ? '编辑帖子' : '发布新帖'}</span>
      </div>

      <div className="flex items-end justify-between gap-4 flex-wrap">
        <div>
          <div className="eyebrow mb-2">// {isEdit ? 'EDIT THREAD' : 'NEW THREAD'}</div>
          <h1 className="page-title">{isEdit ? '编辑帖子' : '发布新帖'}</h1>
        </div>
        <div className="hidden sm:flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
          <Icon name="sparkle" className="w-4 h-4 text-[var(--color-primary)]" />
          支持 Markdown 语法与代码块高亮
        </div>
      </div>

      <form onSubmit={handleSubmit} className="panel overflow-hidden">
        <div className="p-5 sm:p-7 space-y-5">
          {/* 版块 */}
          <div>
            <label className="label">发布版块</label>
            <div className="flex flex-wrap gap-2">
              {categories.map((c, i) => {
                const active = Number(categoryId) === c.id
                return (
                  <button
                    key={c.id}
                    type="button"
                    disabled={isEdit}
                    onClick={() => setCategoryId(c.id)}
                    className={clsx(
                      'inline-flex items-center gap-2 rounded-[10px] border px-3.5 py-2 text-[13px] font-medium transition-all',
                      active
                        ? 'border-[var(--color-primary)] bg-[var(--color-primary-soft)] text-[var(--color-primary)]'
                        : 'border-[var(--color-border)] bg-[var(--color-bg-raised)] text-[var(--color-text-secondary)] hover:border-[var(--color-border-strong)] hover:text-[var(--color-text-primary)]',
                      isEdit && 'opacity-70 cursor-not-allowed',
                    )}
                  >
                    <span className="font-mono text-[10px] opacity-70">{String(i + 1).padStart(2, '0')}</span>
                    {c.name}
                  </button>
                )
              })}
            </div>
            {isEdit && (
              <p className="field-hint">帖子发布后版块不可更改</p>
            )}
          </div>

          {/* 标题 */}
          <div>
            <div className="flex items-center justify-between mb-1.5">
              <label className="label !mb-0">标题</label>
              <span className="font-mono text-[11px] text-[var(--color-text-muted)]">{title.length} / 100</span>
            </div>
            <input
              type="text"
              placeholder="写一个清晰、具体的标题…"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              maxLength={100}
              className="input-base w-full !text-[17px] !font-semibold !py-3"
            />
          </div>

          {/* 正文 */}
          <div>
            <div className="flex items-center justify-between mb-2 gap-3">
              <label className="label !mb-0">正文</label>
              <div className="inline-flex rounded-[9px] border border-[var(--color-border)] bg-[var(--color-bg-raised)] p-0.5">
                {([
                  ['edit', '编辑'],
                  ['split', '分屏'],
                  ['preview', '预览'],
                ] as [ViewMode, string][]).map(([m, label]) => (
                  <button
                    key={m}
                    type="button"
                    onClick={() => setView(m)}
                    className={clsx(
                      'px-2.5 py-1 rounded-[7px] text-[11.5px] font-medium transition-colors',
                      view === m
                        ? 'bg-[var(--color-primary)] text-[var(--color-on-primary)]'
                        : 'text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]',
                    )}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>
            <div className="md-editor-shell" data-color-mode={theme}>
              <MDEditor
                value={content}
                onChange={(val) => setContent(val || '')}
                height={460}
                preview={view === 'split' ? 'live' : view}
                hideToolbar={view === 'preview'}
                visibleDragbar={false}
              />
            </div>
            <p className="field-hint">
              支持 # 标题、**加粗**、- 列表、&gt; 引用、`代码` 与 ```代码块```。
            </p>
          </div>
        </div>

        <div className="px-5 sm:px-7 py-4 border-t border-[var(--color-border)] bg-[var(--color-bg-raised)]/50 flex items-center justify-between gap-3 flex-wrap">
          <div className="text-xs text-[var(--color-text-muted)]">
            {selectedCat ? (
              <span>
                将发布到 <span className="text-[var(--color-primary)] font-medium">{selectedCat.name}</span>
              </span>
            ) : (
              '请先选择一个版块'
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button type="button" variant="ghost" onClick={() => navigate(-1)}>
              取消
            </Button>
            <Button type="submit" loading={loading}>
              <Icon name={isEdit ? 'check' : 'send'} className="w-4 h-4" />
              {isEdit ? '保存修改' : '发布帖子'}
            </Button>
          </div>
        </div>
      </form>
    </div>
  )
}
