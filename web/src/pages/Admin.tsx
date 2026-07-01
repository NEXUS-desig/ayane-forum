import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { categoryApi } from '../api/category'
import { updateUserRole } from '../api/user'
import { useCategoryStore } from '../stores/categoryStore'
import type { Category } from '../types'
import Empty from '../components/common/Empty'
import { formatTime } from '../utils/format'

type Tab = 'categories' | 'roles'

export default function Admin() {
  const [tab, setTab] = useState<Tab>('categories')

  const tabs: { key: Tab; label: string }[] = [
    { key: 'categories', label: '版块管理' },
    { key: 'roles', label: '角色管理' },
  ]

  return (
    <div className="max-w-4xl mx-auto space-y-4">
      <h1 className="text-xl font-bold text-[var(--color-text-primary)]">管理面板</h1>

      <div className="flex gap-1 border-b border-[var(--color-border)]">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={`px-4 py-2 text-sm border-b-2 transition-colors ${
              tab === t.key
                ? 'border-[var(--color-primary)] text-[var(--color-primary-glow)]'
                : 'border-transparent text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === 'categories' ? <CategoryAdmin /> : <RoleAdmin />}
    </div>
  )
}

// 版块管理
function CategoryAdmin() {
  const categories = useCategoryStore((s) => s.categories)
  const load = useCategoryStore((s) => s.load)
  const [editing, setEditing] = useState<Category | null>(null)
  const [showForm, setShowForm] = useState(false)

  useEffect(() => {
    load()
  }, [load])

  function handleNew() {
    setEditing(null)
    setShowForm(true)
  }
  function handleEdit(c: Category) {
    setEditing(c)
    setShowForm(true)
  }
  async function handleDelete(c: Category) {
    if (!confirm(`确定删除版块「${c.name}」？`)) return
    try {
      await categoryApi.delete(c.id)
      toast.success('已删除')
      load()
    } catch {
      /* 拦截器已处理 */
    }
  }

  return (
    <div className="space-y-3">
      <div className="flex justify-end">
        <button onClick={handleNew} className="btn-primary text-sm">+ 新建版块</button>
      </div>

      {categories.length === 0 ? (
        <Empty title="暂无版块" description="点击右上角新建" />
      ) : (
        <div className="card overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-[var(--color-bg-raised)] text-[var(--color-text-muted)]">
              <tr>
                <th className="text-left px-4 py-2 font-normal">ID</th>
                <th className="text-left px-4 py-2 font-normal">名称</th>
                <th className="text-left px-4 py-2 font-normal">描述</th>
                <th className="text-left px-4 py-2 font-normal">帖子数</th>
                <th className="text-left px-4 py-2 font-normal">排序</th>
                <th className="text-left px-4 py-2 font-normal">创建时间</th>
                <th className="text-right px-4 py-2 font-normal">操作</th>
              </tr>
            </thead>
            <tbody>
              {categories.map((c) => (
                <tr key={c.id} className="border-t border-[var(--color-border)] hover:bg-[var(--color-bg-hover)]">
                  <td className="px-4 py-2 text-[var(--color-text-muted)]">{c.id}</td>
                  <td className="px-4 py-2 text-[var(--color-text-primary)]">{c.name}</td>
                  <td className="px-4 py-2 text-[var(--color-text-secondary)] max-w-xs truncate">
                    {c.description || '-'}
                  </td>
                  <td className="px-4 py-2 text-[var(--color-text-secondary)]">{c.post_count}</td>
                  <td className="px-4 py-2 text-[var(--color-text-secondary)]">{c.sort_order}</td>
                  <td className="px-4 py-2 text-[var(--color-text-muted)]">{formatTime(c.created_at)}</td>
                  <td className="px-4 py-2 text-right whitespace-nowrap">
                    <button onClick={() => handleEdit(c)} className="btn-ghost text-xs">编辑</button>
                    <button
                      onClick={() => handleDelete(c)}
                      className="btn-ghost text-xs text-[var(--color-danger)]"
                    >
                      删除
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {showForm && (
        <CategoryForm
          category={editing}
          onClose={() => setShowForm(false)}
          onSaved={() => {
            setShowForm(false)
            load()
          }}
        />
      )}
    </div>
  )
}

// 版块表单弹层
function CategoryForm({
  category,
  onClose,
  onSaved,
}: {
  category: Category | null
  onClose: () => void
  onSaved: () => void
}) {
  const [name, setName] = useState(category?.name || '')
  const [description, setDescription] = useState(category?.description || '')
  const [sortOrder, setSortOrder] = useState(category?.sort_order ?? 0)
  const [saving, setSaving] = useState(false)

  async function handleSave() {
    if (!name.trim()) {
      toast.error('名称不能为空')
      return
    }
    setSaving(true)
    try {
      const data = { name: name.trim(), description: description.trim(), sort_order: sortOrder }
      if (category) {
        await categoryApi.update(category.id, data)
        toast.success('已更新')
      } else {
        await categoryApi.create(data)
        toast.success('已创建')
      }
      onSaved()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4" onClick={onClose}>
      <div className="card w-full max-w-md p-5" onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-base font-medium text-[var(--color-text-primary)]">
            {category ? '编辑版块' : '新建版块'}
          </h3>
          <button onClick={onClose} className="btn-ghost text-sm">✕</button>
        </div>
        <div className="space-y-3">
          <div>
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">名称</label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="input-base w-full"
              maxLength={50}
              autoFocus
            />
          </div>
          <div>
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">描述</label>
            <input
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="input-base w-full"
              maxLength={200}
            />
          </div>
          <div>
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">排序（数字越小越靠前）</label>
            <input
              type="number"
              value={sortOrder}
              onChange={(e) => setSortOrder(Number(e.target.value))}
              className="input-base w-full"
            />
          </div>
        </div>
        <div className="flex justify-end gap-2 mt-4">
          <button onClick={onClose} className="btn-ghost text-sm">取消</button>
          <button onClick={handleSave} disabled={saving} className="btn-primary text-sm disabled:opacity-50">
            {saving ? '保存中...' : '保存'}
          </button>
        </div>
      </div>
    </div>
  )
}

// 角色管理
function RoleAdmin() {
  const [userId, setUserId] = useState('')
  const [role, setRole] = useState(0)
  const [saving, setSaving] = useState(false)

  async function handleSetRole() {
    const uid = Number(userId)
    if (!uid) {
      toast.error('请输入用户 ID')
      return
    }
    setSaving(true)
    try {
      await updateUserRole(uid, role)
      toast.success('角色已更新')
      setUserId('')
      setRole(0)
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-4">
      <div className="card p-6 space-y-4">
        <h2 className="text-base font-medium text-[var(--color-text-primary)]">设置用户角色</h2>
        <p className="text-xs text-[var(--color-text-muted)]">
          输入用户 ID 与目标角色。角色 0=普通用户、1=版主、2=管理员。设为管理员将拥有与当前管理员相同的权限。
        </p>
        <div className="flex flex-wrap gap-3 items-end">
          <div className="flex-1 min-w-[160px]">
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">用户 ID</label>
            <input
              value={userId}
              onChange={(e) => setUserId(e.target.value)}
              className="input-base w-full"
              placeholder="用户 ID（数字）"
            />
          </div>
          <div className="flex-1 min-w-[160px]">
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">目标角色</label>
            <select
              value={role}
              onChange={(e) => setRole(Number(e.target.value))}
              className="input-base w-full"
            >
              <option value={0}>普通用户</option>
              <option value={1}>版主</option>
              <option value={2}>管理员</option>
            </select>
          </div>
          <button
            onClick={handleSetRole}
            disabled={saving}
            className="btn-primary text-sm disabled:opacity-50"
          >
            {saving ? '提交中...' : '设置'}
          </button>
        </div>
      </div>

      <div className="card p-6">
        <h3 className="text-sm font-medium text-[var(--color-text-primary)] mb-3">角色说明</h3>
        <ul className="text-xs text-[var(--color-text-secondary)] space-y-2">
          <li><span className="text-[var(--color-text-muted)]">普通用户 (0)：</span>可发帖、评论、点赞、收藏、订阅、私信、群聊</li>
          <li><span className="text-[var(--color-accent)]">版主 (1)：</span>普通用户权限 + 修改帖子状态（锁定/加精）</li>
          <li><span className="text-[var(--color-warning)]">管理员 (2)：</span>版主权限 + 创建/编辑/删除版块 + 设置用户角色</li>
        </ul>
      </div>
    </div>
  )
}
