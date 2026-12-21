import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { categoryApi } from '../api/category'
import { updateUserRole } from '../api/user'
import { adminApi, downloadBackup, type BackupFile } from '../api/admin'
import { useCategoryStore } from '../stores/categoryStore'
import type { Category } from '../types'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import Input from '../components/common/Input'
import Modal from '../components/common/Modal'
import Icon from '../components/common/Icon'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatTime } from '../utils/format'
import clsx from 'clsx'

type Tab = 'categories' | 'roles' | 'backups'

export default function Admin() {
  useDocumentTitle('管理后台')
  const [tab, setTab] = useState<Tab>('categories')

  const tabs: { key: Tab; label: string; icon: 'grid' | 'shield' | 'database' }[] = [
    { key: 'categories', label: '版块管理', icon: 'grid' },
    { key: 'roles', label: '角色管理', icon: 'shield' },
    { key: 'backups', label: '数据备份', icon: 'database' },
  ]

  function handleTabKey(e: React.KeyboardEvent, index: number) {
    if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
    e.preventDefault()
    let next = index
    if (e.key === 'ArrowLeft') next = (index - 1 + tabs.length) % tabs.length
    if (e.key === 'ArrowRight') next = (index + 1) % tabs.length
    if (e.key === 'Home') next = 0
    if (e.key === 'End') next = tabs.length - 1
    setTab(tabs[next].key)
    document.getElementById(`admin-tab-${tabs[next].key}`)?.focus()
  }

  return (
    <div className="page-enter max-w-[1060px] mx-auto space-y-6">
      <section className="panel relative overflow-hidden grid-paper p-6 sm:p-8">
        <div className="absolute right-6 -bottom-5 font-mono text-[84px] leading-none font-bold text-[var(--color-primary)]/[0.07] select-none hidden sm:block">
          ADMIN
        </div>
        <div className="relative">
          <div className="eyebrow mb-2">// CONTROL ROOM</div>
          <h1 className="page-title">管理后台</h1>
          <p className="mt-2 text-sm text-[var(--color-text-secondary)]">
            管理版块、用户角色与数据备份。请谨慎操作，所有敏感操作都会写入审计日志。
          </p>
        </div>
      </section>

      <div role="tablist" aria-label="管理后台栏目" className="flex items-center gap-1.5 border-b border-[var(--color-border)] overflow-x-auto">
        {tabs.map((t, i) => (
          <button
            key={t.key}
            id={`admin-tab-${t.key}`}
            role="tab"
            aria-selected={tab === t.key}
            aria-controls={`admin-panel-${t.key}`}
            tabIndex={tab === t.key ? 0 : -1}
            onKeyDown={(e) => handleTabKey(e, i)}
            onClick={() => setTab(t.key)}
            className={clsx(
              'relative flex items-center gap-2 px-4 py-2.5 text-sm font-medium whitespace-nowrap transition-colors',
              tab === t.key
                ? 'text-[var(--color-primary)]'
                : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]',
            )}
          >
            <Icon name={t.icon} className="w-4 h-4" />
            {t.label}
            {tab === t.key && (
              <span className="absolute left-3 right-3 -bottom-px h-[2px] rounded-full bg-[var(--color-primary)]" />
            )}
          </button>
        ))}
      </div>

      <div
        id={`admin-panel-${tab}`}
        role="tabpanel"
        aria-labelledby={`admin-tab-${tab}`}
        tabIndex={0}
        className="outline-none"
      >
        {tab === 'categories' ? <CategoryAdmin /> : tab === 'roles' ? <RoleAdmin /> : <BackupAdmin />}
      </div>
    </div>
  )
}

// 版块管理
function CategoryAdmin() {
  const categories = useCategoryStore((s) => s.categories)
  const loading = useCategoryStore((s) => s.loading)
  const error = useCategoryStore((s) => s.error)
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
      load(true)
    } catch {
      /* 拦截器已处理 */
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3 flex-wrap">
        <div>
          <div className="eyebrow mb-1">// CHANNELS</div>
          <h2 className="section-title">版块列表</h2>
        </div>
        <button onClick={handleNew} className="btn-primary !py-2 !px-3.5 !text-[13px]">
          <Icon name="plus" className="w-4 h-4" strokeWidth={2} />
          新建版块
        </button>
      </div>

      {loading && categories.length === 0 ? (
        <div className="panel overflow-hidden" role="status" aria-label="正在加载版块">
          {[0, 1, 2].map((i) => (
            <div key={i} className="flex items-center gap-4 border-b border-[var(--color-border)] px-5 py-4 last:border-0">
              <span className="skeleton h-3 w-8 rounded" />
              <span className="skeleton h-4 w-36 rounded" />
              <span className="skeleton h-3 flex-1 rounded" />
              <span className="skeleton h-3 w-12 rounded" />
            </div>
          ))}
        </div>
      ) : error && categories.length === 0 ? (
        <div className="panel">
          <ErrorState title="版块加载失败" onRetry={() => load(true)} />
        </div>
      ) : categories.length === 0 ? (
        <div className="panel">
          <Empty title="暂无版块" description="点击右上角新建第一个版块" />
        </div>
      ) : (
        <>
        <p className="text-right text-[11px] text-[var(--color-text-muted)] sm:hidden" aria-hidden>
          左右滑动查看完整表格 →
        </p>
        <div
          className="panel table-scroll overflow-hidden"
          tabIndex={0}
          role="region"
          aria-label="版块列表，可横向滚动"
        >
          <table className="admin-table min-w-[760px]">
            <thead>
              <tr>
                <th>ID</th>
                <th>名称</th>
                <th>描述</th>
                <th>帖子数</th>
                <th>排序</th>
                <th>创建时间</th>
                <th className="!text-right">操作</th>
              </tr>
            </thead>
            <tbody>
              {categories.map((c) => (
                <tr key={c.id}>
                  <td className="mono !text-[var(--color-text-muted)]">#{c.id}</td>
                  <td className="!text-[var(--color-text-primary)] font-semibold">{c.name}</td>
                  <td className="max-w-[240px] truncate">{c.description || '-'}</td>
                  <td className="mono">{c.post_count}</td>
                  <td className="mono">{c.sort_order}</td>
                  <td className="mono !text-xs !text-[var(--color-text-muted)]">{formatTime(c.created_at)}</td>
                  <td className="!text-right whitespace-nowrap">
                    <button
                      onClick={() => handleEdit(c)}
                      className="btn-ghost !py-1.5 !px-2.5 !text-xs"
                      aria-label={`编辑版块 ${c.name}`}
                    >
                      <Icon name="edit" className="w-3.5 h-3.5" />
                      编辑
                    </button>
                    <button
                      onClick={() => handleDelete(c)}
                      className="btn-ghost !py-1.5 !px-2.5 !text-xs !text-[var(--color-danger)] hover:!bg-[var(--color-danger-soft)]"
                      aria-label={`删除版块 ${c.name}`}
                    >
                      <Icon name="trash" className="w-3.5 h-3.5" />
                      删除
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        </>
      )}

      {showForm && (
        <CategoryForm
          category={editing}
          onClose={() => setShowForm(false)}
          onSaved={() => {
            setShowForm(false)
            load(true)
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
  const [nameError, setNameError] = useState('')

  async function handleSave() {
    if (!name.trim()) {
      setNameError('名称不能为空')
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
    <Modal title={category ? '编辑版块' : '新建版块'} onClose={onClose}>
      <div className="mb-4 text-[11px] font-mono uppercase tracking-widest text-[var(--color-text-muted)]">
        {category ? '// EDIT CHANNEL' : '// CREATE CHANNEL'}
      </div>
      <div className="space-y-3.5">
        <Input
          label="名称"
          value={name}
          onChange={(e) => {
            setName(e.target.value)
            if (nameError) setNameError('')
          }}
          maxLength={50}
          autoFocus
          error={nameError}
        />
        <Input
          label="描述"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          maxLength={200}
        />
        <Input
          label="排序（数字越小越靠前）"
          type="number"
          value={sortOrder}
          onChange={(e) => setSortOrder(Number(e.target.value) || 0)}
        />
      </div>
      <div className="flex justify-end gap-2 mt-5">
        <button onClick={onClose} className="btn-ghost text-sm">取消</button>
        <button onClick={handleSave} disabled={saving} aria-busy={saving || undefined} className="btn-primary text-sm">
          {saving ? '保存中...' : '保存'}
        </button>
      </div>
    </Modal>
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
    <div className="grid lg:grid-cols-[minmax(0,1fr)_320px] gap-5 items-start">
      <div className="panel p-5 sm:p-6 space-y-4">
        <div>
          <div className="eyebrow mb-1">// ROLES</div>
          <h2 className="section-title">设置用户角色</h2>
        </div>
        <p className="text-[13px] text-[var(--color-text-secondary)] leading-relaxed">
          输入用户 ID 与目标角色。角色 0=普通用户、1=版主、2=管理员。设为管理员将拥有与当前管理员相同的权限。
        </p>
        <div className="flex flex-wrap gap-3 items-end">
          <div className="flex-1 min-w-[150px]">
            <label className="label" htmlFor="role-user-id">用户 ID</label>
            <input
              id="role-user-id"
              value={userId}
              onChange={(e) => setUserId(e.target.value.replace(/\D/g, ''))}
              className="input-base w-full"
              placeholder="用户 ID（数字）"
              inputMode="numeric"
            />
          </div>
          <div className="flex-1 min-w-[150px]">
            <label className="label" htmlFor="role-target">目标角色</label>
            <select
              id="role-target"
              value={role}
              onChange={(e) => setRole(Number(e.target.value))}
              className="input-base w-full"
            >
              <option value={0}>普通用户</option>
              <option value={1}>版主</option>
              <option value={2}>管理员</option>
            </select>
          </div>
          <button onClick={handleSetRole} disabled={saving} aria-busy={saving || undefined} className="btn-primary">
            {saving ? '提交中...' : '设置角色'}
          </button>
        </div>
      </div>

      <div className="panel p-5 sm:p-6">
        <div className="eyebrow mb-4">// PERMISSIONS</div>
        <div className="space-y-3.5">
          {[
            { level: '0', name: '普通用户', desc: '发帖、评论、点赞、收藏、订阅、私信、群聊', color: 'var(--color-text-secondary)' },
            { level: '1', name: '版主', desc: '普通用户权限 + 修改帖子状态（锁定 / 加精）', color: 'var(--color-primary)' },
            { level: '2', name: '管理员', desc: '版主权限 + 版块管理、角色设置、数据备份', color: 'var(--color-accent)' },
          ].map((r) => (
            <div key={r.level} className="flex gap-3">
              <span
                className="shrink-0 w-7 h-7 rounded-[8px] grid place-items-center font-mono text-xs font-bold"
                style={{ backgroundColor: `color-mix(in srgb, ${r.color} 14%, transparent)`, color: r.color }}
              >
                {r.level}
              </span>
              <div>
                <div className="text-[13px] font-semibold text-[var(--color-text-primary)]">{r.name}</div>
                <p className="mt-0.5 text-xs leading-relaxed text-[var(--color-text-muted)]">{r.desc}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

// 数据备份
function BackupAdmin() {
  const [files, setFiles] = useState<BackupFile[] | null>(null)
  const [creating, setCreating] = useState(false)
  const [downloading, setDownloading] = useState<string | null>(null)
  const [error, setError] = useState(false)

  const load = () => {
    setError(false)
    adminApi
      .listBackups()
      .then((res) => setFiles(res.data.list || []))
      .catch(() => {
        setFiles([])
        setError(true)
      })
  }
  useEffect(() => {
    load()
  }, [])

  async function handleCreate() {
    setCreating(true)
    try {
      await adminApi.createBackup()
      toast.success('备份已创建')
      load()
    } catch {
      /* 拦截器已处理 */
    } finally {
      setCreating(false)
    }
  }

  async function handleDownload(name: string) {
    setDownloading(name)
    try {
      await downloadBackup(name)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : '下载失败')
    } finally {
      setDownloading(null)
    }
  }

  function formatSize(n: number) {
    if (n < 1024) return `${n} B`
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
    if (n < 1024 * 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`
    return `${(n / 1024 / 1024 / 1024).toFixed(2)} GB`
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-3 flex-wrap">
        <div>
          <div className="eyebrow mb-1">// BACKUPS</div>
          <h2 className="section-title">数据库备份</h2>
          <p className="mt-2 text-xs text-[var(--color-text-muted)] max-w-[62ch] leading-relaxed">
            数据库每 6 小时自动备份一次（服务端配置），也可手动立即备份；旧备份按保留份数自动清理。
          </p>
        </div>
        <button onClick={handleCreate} disabled={creating} aria-busy={creating || undefined} className="btn-primary !py-2 !px-3.5 !text-[13px]">
          <Icon name="database" className="w-4 h-4" />
          {creating ? '备份中...' : '立即备份'}
        </button>
      </div>

      {files === null ? (
        <div className="panel overflow-hidden" role="status" aria-label="正在加载备份">
          {[0, 1, 2].map((i) => (
            <div key={i} className="flex items-center gap-4 border-b border-[var(--color-border)] px-5 py-4 last:border-0">
              <span className="skeleton h-4 w-56 rounded" />
              <span className="skeleton h-3 w-20 rounded" />
              <span className="skeleton ml-auto h-3 w-32 rounded" />
            </div>
          ))}
        </div>
      ) : error ? (
        <div className="panel">
          <ErrorState title="备份列表加载失败" onRetry={load} />
        </div>
      ) : files.length === 0 ? (
        <div className="panel">
          <Empty title="暂无备份" description="点击「立即备份」，或等待自动备份" />
        </div>
      ) : (
        <>
        <p className="text-right text-[11px] text-[var(--color-text-muted)] sm:hidden" aria-hidden>
          左右滑动查看完整表格 →
        </p>
        <div
          className="panel table-scroll overflow-hidden"
          tabIndex={0}
          role="region"
          aria-label="备份列表，可横向滚动"
        >
          <table className="admin-table min-w-[560px]">
            <thead>
              <tr>
                <th>文件名</th>
                <th className="!text-right">大小</th>
                <th>时间</th>
                <th className="!text-right">操作</th>
              </tr>
            </thead>
            <tbody>
              {files.map((f) => (
                <tr key={f.name}>
                  <td className="!text-[var(--color-text-primary)] font-mono !text-xs break-all">{f.name}</td>
                  <td className="!text-right mono">{formatSize(f.size)}</td>
                  <td className="mono !text-xs !text-[var(--color-text-muted)]">{formatTime(f.mod_time)}</td>
                  <td className="!text-right whitespace-nowrap">
                    <button
                      onClick={() => handleDownload(f.name)}
                      disabled={downloading === f.name}
                      aria-busy={downloading === f.name || undefined}
                      className="btn-soft !py-1.5 !px-3 !text-xs"
                    >
                      <Icon name="download" className="w-3.5 h-3.5" />
                      {downloading === f.name ? '下载中...' : '下载'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        </>
      )}
    </div>
  )
}
