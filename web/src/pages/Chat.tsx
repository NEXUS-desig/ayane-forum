import { useEffect, useState, useCallback, useRef } from 'react'
import toast from 'react-hot-toast'
import { conversationApi, groupApi } from '../api/chat'
import { useAuthStore } from '../stores/authStore'
import { useNotifyStore } from '../stores/notifyStore'
import { usePolling } from '../hooks/usePolling'
import type { Conversation, Message, ChatGroup, GroupMessage, User } from '../types'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import { formatRelative } from '../utils/format'
import clsx from 'clsx'

type SideTab = 'dm' | 'group'

export default function Chat() {
  const user = useAuthStore((s) => s.user)
  const [sideTab, setSideTab] = useState<SideTab>('dm')

  // 私信
  const [convs, setConvs] = useState<Conversation[] | null>(null)
  const [activeConv, setActiveConv] = useState<Conversation | null>(null)
  const [dmMessages, setDmMessages] = useState<Message[]>([])
  const [dmOtherOnline, setDmOtherOnline] = useState(false)

  // 群聊
  const [groups, setGroups] = useState<ChatGroup[] | null>(null)
  const [activeGroup, setActiveGroup] = useState<ChatGroup | null>(null)
  const [groupMessages, setGroupMessages] = useState<GroupMessage[]>([])

  // 输入
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)

  // 弹层
  const [newDmUserId, setNewDmUserId] = useState('')
  const [showNewDm, setShowNewDm] = useState(false)
  const [showNewGroup, setShowNewGroup] = useState(false)
  const [newGroupName, setNewGroupName] = useState('')
  const [newGroupDesc, setNewGroupDesc] = useState('')
  const [showGroupAdmin, setShowGroupAdmin] = useState(false)

  // 消息列表滚动容器
  const msgBoxRef = useRef<HTMLDivElement>(null)

  // 拉会话列表
  const loadConvs = useCallback(() => {
    conversationApi.list().then((res) => {
      const list = res.data?.list || []
      setConvs(list)
      // 同步当前激活会话信息
      setActiveConv((cur) => (cur ? list.find((c) => c.id === cur.id) || null : cur))
    }).catch(() => setConvs([]))
  }, [])

  // 拉群列表
  const loadGroups = useCallback(() => {
    groupApi.listMyGroups().then((res) => {
      const list = res.data?.list || []
      setGroups(list)
      setActiveGroup((cur) => (cur ? list.find((g) => g.id === cur.id) || null : cur))
    }).catch(() => setGroups([]))
  }, [])

  useEffect(() => {
    loadConvs()
    loadGroups()
  }, [loadConvs, loadGroups])

  // 列表轮询（10s 刷新会话/群列表，仅当前 tab 侧重）
  usePolling(async () => {
    if (sideTab === 'dm') await loadConvs()
    else await loadGroups()
  }, 10000)

  // 拉私信消息
  const loadDmMessages = useCallback(async () => {
    if (!activeConv) return
    try {
      const res = await conversationApi.listMessages(activeConv.id)
      setDmMessages(res.data?.list || [])
      // 标记已读
      if (activeConv.unread_count > 0) {
        conversationApi.markRead(activeConv.id).catch(() => {})
        useNotifyStore.getState().decrement('messageUnread', activeConv.unread_count)
      }
      // 在线状态
      if (activeConv.other_user) {
        conversationApi.isOnline(activeConv.other_user.id).then((r) => setDmOtherOnline(!!r.data.online)).catch(() => {})
      }
    } catch {
      /* 静默 */
    }
  }, [activeConv])

  // 拉群消息
  const loadGroupMessages = useCallback(async () => {
    if (!activeGroup) return
    try {
      const res = await groupApi.listMessages(activeGroup.id)
      setGroupMessages(res.data?.list || [])
    } catch {
      /* 静默 */
    }
  }, [activeGroup])

  useEffect(() => {
    if (sideTab === 'dm' && activeConv) loadDmMessages()
    else if (sideTab === 'group' && activeGroup) loadGroupMessages()
  }, [sideTab, activeConv, activeGroup, loadDmMessages, loadGroupMessages])

  // 当前会话消息轮询（5s）
  const pollActiveMessages = useCallback(async () => {
    if (sideTab === 'dm' && activeConv) await loadDmMessages()
    else if (sideTab === 'group' && activeGroup) await loadGroupMessages()
  }, [sideTab, activeConv, activeGroup, loadDmMessages, loadGroupMessages])

  usePolling(pollActiveMessages, 5000)

  // 新消息滚动到底部
  useEffect(() => {
    if (msgBoxRef.current) {
      msgBoxRef.current.scrollTop = msgBoxRef.current.scrollHeight
    }
  }, [dmMessages, groupMessages])

  // 切换 tab 清空选中
  function switchTab(t: SideTab) {
    if (t === sideTab) return
    setSideTab(t)
    setInput('')
  }

  // 选中会话
  function selectConv(c: Conversation) {
    setActiveConv(c)
    setActiveGroup(null)
    setDmMessages([])
  }
  function selectGroup(g: ChatGroup) {
    setActiveGroup(g)
    setActiveConv(null)
    setGroupMessages([])
  }

  // 发送
  async function handleSend() {
    const content = input.trim()
    if (!content || sending) return
    setSending(true)
    try {
      if (sideTab === 'dm' && activeConv) {
        const res = await conversationApi.sendMessage(activeConv.id, content)
        setDmMessages((m) => [...m, res.data])
        setInput('')
        loadConvs() // 刷新最后消息
      } else if (sideTab === 'group' && activeGroup) {
        const res = await groupApi.sendMessage(activeGroup.id, content)
        setGroupMessages((m) => [...m, res.data])
        setInput('')
        loadGroups()
      }
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSending(false)
    }
  }

  // 发起新私信
  async function handleStartDm() {
    const uid = Number(newDmUserId)
    if (!uid) {
      toast.error('请输入用户 ID')
      return
    }
    try {
      const res = await conversationApi.getOrCreate(uid)
      setShowNewDm(false)
      setNewDmUserId('')
      // 刷新列表并选中
      await loadConvs()
      selectConv(res.data)
      setSideTab('dm')
    } catch {
      /* 拦截器已处理 */
    }
  }

  // 创建群
  async function handleCreateGroup() {
    if (!newGroupName.trim()) {
      toast.error('群名不能为空')
      return
    }
    try {
      const res = await groupApi.create({ name: newGroupName.trim(), avatar_color: '#7c3aed', description: newGroupDesc.trim() })
      setShowNewGroup(false)
      setNewGroupName('')
      setNewGroupDesc('')
      await loadGroups()
      selectGroup(res.data)
      setSideTab('group')
      toast.success('群已创建')
    } catch {
      /* 拦截器已处理 */
    }
  }

  return (
    <div className="h-[calc(100vh-5rem)] flex flex-col">
      <h1 className="text-xl font-bold text-[var(--color-text-primary)] mb-3 shrink-0">消息</h1>
      <div className="flex-1 min-h-0 card overflow-hidden flex">
        {/* 左侧：会话/群列表 */}
        <aside className="w-64 shrink-0 border-r border-[var(--color-border)] flex flex-col">
          {/* tab */}
          <div className="flex border-b border-[var(--color-border)]">
            <button
              onClick={() => switchTab('dm')}
              className={clsx(
                'flex-1 py-2 text-sm relative',
                sideTab === 'dm'
                  ? 'text-[var(--color-primary-glow)]'
                  : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]',
              )}
            >
              私信
              {sideTab === 'dm' && (
                <span className="absolute bottom-0 left-0 right-0 h-[2px] bg-[var(--color-primary)]" />
              )}
            </button>
            <button
              onClick={() => switchTab('group')}
              className={clsx(
                'flex-1 py-2 text-sm relative',
                sideTab === 'group'
                  ? 'text-[var(--color-primary-glow)]'
                  : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]',
              )}
            >
              群聊
              {sideTab === 'group' && (
                <span className="absolute bottom-0 left-0 right-0 h-[2px] bg-[var(--color-primary)]" />
              )}
            </button>
          </div>

          {/* 操作按钮 */}
          <div className="p-2 border-b border-[var(--color-border)]">
            {sideTab === 'dm' ? (
              <button onClick={() => setShowNewDm(true)} className="btn-ghost w-full text-sm">
                + 发起私信
              </button>
            ) : (
              <button onClick={() => setShowNewGroup(true)} className="btn-ghost w-full text-sm">
                + 创建群
              </button>
            )}
          </div>

          {/* 列表 */}
          <div className="flex-1 overflow-y-auto">
            {sideTab === 'dm' ? (
              convs === null ? (
                <Loading />
              ) : convs.length === 0 ? (
                <p className="text-xs text-[var(--color-text-muted)] text-center py-6">暂无私信</p>
              ) : (
                convs.map((c) => (
                  <button
                    key={c.id}
                    onClick={() => selectConv(c)}
                    className={clsx(
                      'w-full text-left px-3 py-2 border-b border-[var(--color-border)] hover:bg-[var(--color-bg-hover)] transition-colors',
                      activeConv?.id === c.id && 'bg-[var(--color-primary)]/10',
                    )}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-sm text-[var(--color-text-primary)] truncate">
                        {c.other_user?.nickname || c.other_user?.username || '未知用户'}
                      </span>
                      {c.unread_count > 0 && (
                        <span className="text-xs bg-[var(--color-danger)] text-white rounded-full px-1.5 py-0.5 shrink-0">
                          {c.unread_count > 99 ? '99+' : c.unread_count}
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-[var(--color-text-muted)] truncate mt-0.5">
                      {c.last_message || '暂无消息'}
                    </p>
                  </button>
                ))
              )
            ) : groups === null ? (
              <Loading />
            ) : groups.length === 0 ? (
              <p className="text-xs text-[var(--color-text-muted)] text-center py-6">暂无群聊</p>
            ) : (
              groups.map((g) => (
                <button
                  key={g.id}
                  onClick={() => selectGroup(g)}
                  className={clsx(
                    'w-full text-left px-3 py-2 border-b border-[var(--color-border)] hover:bg-[var(--color-bg-hover)] transition-colors',
                    activeGroup?.id === g.id && 'bg-[var(--color-primary)]/10',
                  )}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm text-[var(--color-text-primary)] truncate">
                      # {g.name}
                    </span>
                    {(g.unread_count || 0) > 0 && (
                      <span className="text-xs bg-[var(--color-danger)] text-white rounded-full px-1.5 py-0.5 shrink-0">
                        {g.unread_count! > 99 ? '99+' : g.unread_count}
                      </span>
                    )}
                  </div>
                  <p className="text-xs text-[var(--color-text-muted)] truncate mt-0.5">
                    {g.last_message?.content || '暂无消息'}
                  </p>
                </button>
              ))
            )}
          </div>
        </aside>

        {/* 右侧：消息区 */}
        <section className="flex-1 min-w-0 flex flex-col">
          {!activeConv && !activeGroup ? (
            <div className="flex-1 flex items-center justify-center">
              <Empty title="选择一个会话开始聊天" description="左侧选择私信或群聊" />
            </div>
          ) : (
            <>
              {/* 顶栏 */}
              <div className="h-12 shrink-0 border-b border-[var(--color-border)] flex items-center justify-between px-4">
                <div className="flex items-center gap-2 min-w-0">
                  {activeConv ? (
                    <>
                      <span className="text-sm font-medium text-[var(--color-text-primary)] truncate">
                        {activeConv.other_user?.nickname || activeConv.other_user?.username || '未知用户'}
                      </span>
                      <span
                        className={clsx(
                          'w-2 h-2 rounded-full shrink-0',
                          dmOtherOnline ? 'bg-[var(--color-accent-online)]' : 'bg-[var(--color-text-muted)]',
                        )}
                        title={dmOtherOnline ? '在线' : '离线'}
                      />
                    </>
                  ) : activeGroup ? (
                    <>
                      <span className="text-sm font-medium text-[var(--color-text-primary)] truncate">
                        # {activeGroup.name}
                      </span>
                      <span className="text-xs text-[var(--color-text-muted)]">
                        {activeGroup.member_count} 人
                      </span>
                    </>
                  ) : null}
                </div>
                {activeGroup && (
                  <button onClick={() => setShowGroupAdmin(true)} className="btn-ghost text-xs">
                    群管理
                  </button>
                )}
              </div>

              {/* 消息列表 */}
              <div ref={msgBoxRef} className="flex-1 overflow-y-auto p-4 space-y-3">
                {(sideTab === 'dm' ? dmMessages : groupMessages).length === 0 ? (
                  <p className="text-center text-sm text-[var(--color-text-muted)] py-8">暂无消息，发个招呼吧</p>
                ) : sideTab === 'dm' ? (
                  dmMessages.map((m) => (
                    <MessageBubble
                      key={m.id}
                      content={m.content}
                      time={m.created_at}
                      mine={!!user && m.sender_id === user.id}
                    />
                  ))
                ) : (
                  groupMessages.map((m) => (
                    <MessageBubble
                      key={m.id}
                      content={m.content}
                      time={m.created_at}
                      mine={!!user && m.sender_id === user.id}
                      senderName={m.sender?.nickname || m.sender?.username || `用户${m.sender_id}`}
                    />
                  ))
                )}
              </div>

              {/* 输入框 */}
              <div className="shrink-0 border-t border-[var(--color-border)] p-3 flex gap-2">
                <input
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      handleSend()
                    }
                  }}
                  placeholder="输入消息，回车发送..."
                  className="input-base flex-1"
                />
                <button
                  onClick={handleSend}
                  disabled={sending || !input.trim()}
                  className="btn-primary text-sm disabled:opacity-50"
                >
                  发送
                </button>
              </div>
            </>
          )}
        </section>
      </div>

      {/* 发起私信弹层 */}
      {showNewDm && (
        <Modal title="发起私信" onClose={() => setShowNewDm(false)}>
          <p className="text-xs text-[var(--color-text-muted)] mb-2">输入对方用户 ID（数字）</p>
          <input
            value={newDmUserId}
            onChange={(e) => setNewDmUserId(e.target.value)}
            className="input-base w-full"
            placeholder="用户 ID"
            autoFocus
          />
          <div className="flex justify-end gap-2 mt-4">
            <button onClick={() => setShowNewDm(false)} className="btn-ghost text-sm">取消</button>
            <button onClick={handleStartDm} className="btn-primary text-sm">确定</button>
          </div>
        </Modal>
      )}

      {/* 创建群弹层 */}
      {showNewGroup && (
        <Modal title="创建群" onClose={() => setShowNewGroup(false)}>
          <div className="space-y-3">
            <div>
              <label className="text-xs text-[var(--color-text-muted)] block mb-1">群名称</label>
              <input
                value={newGroupName}
                onChange={(e) => setNewGroupName(e.target.value)}
                className="input-base w-full"
                placeholder="群名称"
                maxLength={50}
                autoFocus
              />
            </div>
            <div>
              <label className="text-xs text-[var(--color-text-muted)] block mb-1">群描述（可选）</label>
              <input
                value={newGroupDesc}
                onChange={(e) => setNewGroupDesc(e.target.value)}
                className="input-base w-full"
                placeholder="群描述"
                maxLength={200}
              />
            </div>
          </div>
          <div className="flex justify-end gap-2 mt-4">
            <button onClick={() => setShowNewGroup(false)} className="btn-ghost text-sm">取消</button>
            <button onClick={handleCreateGroup} className="btn-primary text-sm">创建</button>
          </div>
        </Modal>
      )}

      {/* 群管理弹层 */}
      {showGroupAdmin && activeGroup && (
        <GroupAdminModal
          group={activeGroup}
          currentUserId={user?.id}
          onClose={() => setShowGroupAdmin(false)}
          onChanged={() => {
            loadGroups()
            loadGroupMessages()
          }}
        />
      )}
    </div>
  )
}

// 消息气泡
function MessageBubble({
  content,
  time,
  mine,
  senderName,
}: {
  content: string
  time: string
  mine: boolean
  senderName?: string
}) {
  return (
    <div className={clsx('flex flex-col', mine ? 'items-end' : 'items-start')}>
      {senderName && !mine && (
        <span className="text-xs text-[var(--color-text-muted)] mb-0.5 px-1">{senderName}</span>
      )}
      <div
        className={clsx(
          'max-w-[75%] px-3 py-2 rounded-lg text-sm break-words',
          mine
            ? 'bg-[var(--color-primary)] text-white rounded-br-sm'
            : 'bg-[var(--color-bg-raised)] text-[var(--color-text-primary)] rounded-bl-sm',
        )}
      >
        {content}
      </div>
      <span className="text-xs text-[var(--color-text-muted)] mt-0.5 px-1">
        {formatRelative(time)}
      </span>
    </div>
  )
}

// 通用弹层
function Modal({
  title,
  children,
  onClose,
}: {
  title: string
  children: React.ReactNode
  onClose: () => void
}) {
  return (
    <div
      className="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4"
      onClick={onClose}
    >
      <div
        className="card w-full max-w-md p-5"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between mb-4">
          <h3 className="text-base font-medium text-[var(--color-text-primary)]">{title}</h3>
          <button onClick={onClose} className="btn-ghost text-sm">✕</button>
        </div>
        {children}
      </div>
    </div>
  )
}

// 群管理弹层
function GroupAdminModal({
  group,
  currentUserId,
  onClose,
  onChanged,
}: {
  group: ChatGroup
  currentUserId?: number
  onClose: () => void
  onChanged: () => void
}) {
  const [members, setMembers] = useState<User[] | null>(null)
  const [addUserId, setAddUserId] = useState('')

  const loadMembers = useCallback(() => {
    groupApi.listMembers(group.id).then((res) => setMembers(res.data?.list || [])).catch(() => setMembers([]))
  }, [group.id])

  useEffect(() => {
    loadMembers()
  }, [loadMembers])

  const isOwner = !!currentUserId && group.owner_id === currentUserId

  async function handleAdd() {
    const uid = Number(addUserId)
    if (!uid) {
      toast.error('请输入用户 ID')
      return
    }
    try {
      await groupApi.addMember(group.id, uid)
      toast.success('已添加')
      setAddUserId('')
      loadMembers()
      onChanged()
    } catch {
      /* 拦截器已处理 */
    }
  }

  async function handleKick(uid: number) {
    if (!confirm('确定移除该成员？')) return
    try {
      await groupApi.kickMember(group.id, uid)
      toast.success('已移除')
      loadMembers()
      onChanged()
    } catch {
      /* 拦截器已处理 */
    }
  }

  async function handleDisband() {
    if (!confirm('确定解散该群？此操作不可恢复')) return
    try {
      await groupApi.disband(group.id)
      toast.success('群已解散')
      onClose()
      onChanged()
    } catch {
      /* 拦截器已处理 */
    }
  }

  return (
    <Modal title={`群管理 - ${group.name}`} onClose={onClose}>
      <div className="space-y-4">
        {/* 群信息 */}
        <div className="text-sm text-[var(--color-text-muted)]">
          <p>成员数：{group.member_count}</p>
          {group.announcement && <p>公告：{group.announcement}</p>}
        </div>

        {/* 加成员 */}
        {isOwner && (
          <div>
            <label className="text-xs text-[var(--color-text-muted)] block mb-1">添加成员（输入用户 ID）</label>
            <div className="flex gap-2">
              <input
                value={addUserId}
                onChange={(e) => setAddUserId(e.target.value)}
                className="input-base flex-1"
                placeholder="用户 ID"
              />
              <button onClick={handleAdd} className="btn-primary text-sm">添加</button>
            </div>
          </div>
        )}

        {/* 成员列表 */}
        <div>
          <p className="text-xs text-[var(--color-text-muted)] mb-2">成员列表</p>
          {members === null ? (
            <Loading />
          ) : members.length === 0 ? (
            <p className="text-xs text-[var(--color-text-muted)]">暂无成员</p>
          ) : (
            <div className="max-h-60 overflow-y-auto space-y-1">
              {members.map((m) => (
                <div
                  key={m.id}
                  className="flex items-center justify-between px-2 py-1.5 rounded hover:bg-[var(--color-bg-hover)]"
                >
                  <div className="flex items-center gap-2 min-w-0">
                    <div className="w-6 h-6 rounded-full bg-[var(--color-primary)]/20 border border-[var(--color-primary)]/40 flex items-center justify-center text-xs text-[var(--color-primary-glow)] shrink-0">
                      {m.nickname?.[0] || m.username?.[0] || 'U'}
                    </div>
                    <span className="text-sm text-[var(--color-text-primary)] truncate">
                      {m.nickname || m.username}
                    </span>
                    {m.id === group.owner_id && (
                      <span className="text-xs text-[var(--color-warning)]">群主</span>
                    )}
                  </div>
                  {isOwner && m.id !== group.owner_id && (
                    <button
                      onClick={() => handleKick(m.id)}
                      className="text-xs text-[var(--color-danger)] hover:underline"
                    >
                      移除
                    </button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* 解散 */}
        {isOwner && (
          <div className="pt-3 border-t border-[var(--color-border)]">
            <button
              onClick={handleDisband}
              className="text-sm text-[var(--color-danger)] hover:underline"
            >
              解散该群
            </button>
          </div>
        )}
      </div>
    </Modal>
  )
}
