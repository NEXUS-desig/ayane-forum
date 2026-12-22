import { Fragment, useEffect, useState, useCallback, useRef } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { conversationApi, groupApi } from '../api/chat'
import { useAuthStore } from '../stores/authStore'
import { useNotifyStore } from '../stores/notifyStore'
import { usePolling } from '../hooks/usePolling'
import type { Conversation, Message, ChatGroup, GroupMessage, User } from '../types'
import Loading from '../components/common/Loading'
import Empty from '../components/common/Empty'
import ErrorState from '../components/common/ErrorState'
import { MessageListSkeleton } from '../components/common/Skeleton'
import Modal from '../components/common/Modal'
import Input from '../components/common/Input'
import Avatar from '../components/common/Avatar'
import Icon from '../components/common/Icon'
import { useDocumentTitle } from '../hooks/useDocumentTitle'
import { formatRelative, formatDayLabel } from '../utils/format'
import clsx from 'clsx'

type SideTab = 'dm' | 'group'

// 消息发送后 2 分钟内可撤回（与后端 recallTimeLimit 一致）
function canRecall(created_at: string): boolean {
  return Date.now() - new Date(created_at).getTime() < 2 * 60 * 1000
}

export default function Chat() {
  useDocumentTitle('消息')
  const user = useAuthStore((s) => s.user)
  const [sideTab, setSideTab] = useState<SideTab>('dm')

  // 私信
  const [convs, setConvs] = useState<Conversation[] | null>(null)
  const [convsError, setConvsError] = useState(false)
  const [activeConv, setActiveConv] = useState<Conversation | null>(null)
  const [dmMessages, setDmMessages] = useState<Message[]>([])
  const [dmOtherOnline, setDmOtherOnline] = useState(false)

  // 群聊
  const [groups, setGroups] = useState<ChatGroup[] | null>(null)
  const [groupsError, setGroupsError] = useState(false)
  const [activeGroup, setActiveGroup] = useState<ChatGroup | null>(null)
  const [groupMessages, setGroupMessages] = useState<GroupMessage[]>([])

  // 消息线程加载 / 错误
  const [threadLoading, setThreadLoading] = useState(false)
  const [threadError, setThreadError] = useState(false)
  const stickToBottomRef = useRef(true)
  const inputRef = useRef<HTMLTextAreaElement>(null)
  const dmReqRef = useRef(0)
  const groupReqRef = useRef(0)
  const activeConvIdRef = useRef<number | null>(null)
  const activeGroupIdRef = useRef<number | null>(null)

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
    conversationApi
      .list()
      .then((res) => {
        const list = res.data?.list || []
        setConvs(list)
        setConvsError(false)
        // 只在未读 / 对方资料实际变化时替换当前会话对象，避免轮询打断消息滚动与请求。
        setActiveConv((cur) => {
          if (!cur) return cur
          const found = list.find((c) => c.id === cur.id)
          if (!found) return cur
          if (
            found.unread_count === cur.unread_count &&
            found.other_user?.nickname === cur.other_user?.nickname &&
            found.other_user?.avatar === cur.other_user?.avatar
          ) {
            return cur
          }
          return found
        })
      })
      .catch(() => {
        // 刷新失败时保留上一次列表，避免轮询短暂失败把会话整块清空。
        setConvs((prev) => prev ?? [])
        setConvsError(true)
      })
  }, [])

  // 拉群列表
  const loadGroups = useCallback(() => {
    groupApi
      .listMyGroups()
      .then((res) => {
        const list = res.data?.list || []
        setGroups(list)
        setGroupsError(false)
        setActiveGroup((cur) => {
          if (!cur) return cur
          const found = list.find((g) => g.id === cur.id)
          if (!found) return cur
          if (
            found.name === cur.name &&
            found.announcement === cur.announcement &&
            found.member_count === cur.member_count &&
            found.owner_id === cur.owner_id
          ) {
            return cur
          }
          return found
        })
      })
      .catch(() => {
        setGroups((prev) => prev ?? [])
        setGroupsError(true)
      })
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
    const conv = activeConv
    const req = ++dmReqRef.current
    try {
      const res = await conversationApi.listMessages(conv.id)
      if (req !== dmReqRef.current || activeConvIdRef.current !== conv.id) return
      setDmMessages(res.data?.list || [])
      setThreadError(false)
      // 标记已读：仅当本地仍记录未读时触发，并立即清零避免轮询重复扣减
      if ((conv.unread_count || 0) > 0) {
        const count = conv.unread_count || 0
        conversationApi.markRead(conv.id).catch(() => {})
        useNotifyStore.getState().decrement('messageUnread', count)
        setActiveConv((cur) => (cur && cur.id === conv.id ? { ...cur, unread_count: 0 } : cur))
        setConvs((list) => (list ? list.map((c) => (c.id === conv.id ? { ...c, unread_count: 0 } : c)) : list))
      }
      // 在线状态
      if (conv.other_user) {
        conversationApi
          .isOnline(conv.other_user.id)
          .then((r) => {
            if (activeConvIdRef.current === conv.id) setDmOtherOnline(!!r.data.online)
          })
          .catch(() => {})
      }
    } catch {
      if (req === dmReqRef.current) setThreadError(true)
    } finally {
      if (req === dmReqRef.current) setThreadLoading(false)
    }
  }, [activeConv])

  // 拉群消息
  const loadGroupMessages = useCallback(async () => {
    if (!activeGroup) return
    const group = activeGroup
    const req = ++groupReqRef.current
    try {
      const res = await groupApi.listMessages(group.id)
      if (req !== groupReqRef.current || activeGroupIdRef.current !== group.id) return
      setGroupMessages(res.data?.list || [])
      setThreadError(false)
    } catch {
      if (req === groupReqRef.current) setThreadError(true)
    } finally {
      if (req === groupReqRef.current) setThreadLoading(false)
    }
  }, [activeGroup])

  useEffect(() => {
    if (sideTab === 'dm' && activeConv) loadDmMessages()
    else if (sideTab === 'group' && activeGroup) loadGroupMessages()
  }, [sideTab, activeConv, activeGroup, loadDmMessages, loadGroupMessages])

  // 当前会话消息轮询（10s，平衡实时性与性能）
  const pollActiveMessages = useCallback(async () => {
    if (sideTab === 'dm' && activeConv) await loadDmMessages()
    else if (sideTab === 'group' && activeGroup) await loadGroupMessages()
  }, [sideTab, activeConv, activeGroup, loadDmMessages, loadGroupMessages])
  usePolling(pollActiveMessages, 10000, !!(activeConv || activeGroup))

  // 新消息滚动：只在用户本来就在底部附近时跟随，不打断向上翻阅历史。
  useEffect(() => {
    const box = msgBoxRef.current
    if (!box || !stickToBottomRef.current) return
    box.scrollTop = box.scrollHeight
  }, [dmMessages, groupMessages, activeConv?.id, activeGroup?.id, threadLoading])

  function handleThreadScroll() {
    const box = msgBoxRef.current
    if (!box) return
    stickToBottomRef.current = box.scrollHeight - box.scrollTop - box.clientHeight < 96
  }

  // 切换 tab 清空选中
  function switchTab(t: SideTab) {
    if (t === sideTab) return
    activeConvIdRef.current = null
    activeGroupIdRef.current = null
    dmReqRef.current++
    groupReqRef.current++
    setSideTab(t)
    setInput('')
    setActiveConv(null)
    setActiveGroup(null)
    setThreadError(false)
    setThreadLoading(false)
  }

  // 选中会话
  function selectConv(c: Conversation) {
    activeConvIdRef.current = c.id
    activeGroupIdRef.current = null
    dmReqRef.current++
    groupReqRef.current++
    stickToBottomRef.current = true
    setThreadLoading(true)
    setThreadError(false)
    setActiveConv(c)
    setActiveGroup(null)
    setDmMessages([])
    setInput('')
    if (inputRef.current) inputRef.current.style.height = 'auto'
  }
  function selectGroup(g: ChatGroup) {
    activeGroupIdRef.current = g.id
    activeConvIdRef.current = null
    dmReqRef.current++
    groupReqRef.current++
    stickToBottomRef.current = true
    setThreadLoading(true)
    setThreadError(false)
    setActiveGroup(g)
    setActiveConv(null)
    setGroupMessages([])
    setInput('')
    if (inputRef.current) inputRef.current.style.height = 'auto'
  }
  function closeActive() {
    activeConvIdRef.current = null
    activeGroupIdRef.current = null
    dmReqRef.current++
    groupReqRef.current++
    setActiveConv(null)
    setActiveGroup(null)
    setThreadError(false)
    setThreadLoading(false)
  }

  // 发送
  async function handleSend() {
    const content = input.trim()
    if (!content || sending) return
    setSending(true)
    try {
      if (sideTab === 'dm' && activeConv) {
        const convId = activeConv.id
        const res = await conversationApi.sendMessage(convId, content)
        if (activeConvIdRef.current !== convId) return
        stickToBottomRef.current = true
        setDmMessages((m) => [...m, res.data])
        setInput('')
        if (inputRef.current) inputRef.current.style.height = 'auto'
        loadConvs()
      } else if (sideTab === 'group' && activeGroup) {
        const groupId = activeGroup.id
        const res = await groupApi.sendMessage(groupId, content)
        if (activeGroupIdRef.current !== groupId) return
        stickToBottomRef.current = true
        setGroupMessages((m) => [...m, { ...res.data, sender: res.data.sender || user || undefined }])
        setInput('')
        if (inputRef.current) inputRef.current.style.height = 'auto'
        loadGroups()
      }
    } catch {
      /* 拦截器已处理 */
    } finally {
      setSending(false)
    }
  }

  // 撤回消息
  async function handleRecall(msgId: number) {
    if (!confirm('撤回这条消息？对方将看到「消息已撤回」。')) return
    try {
      if (sideTab === 'dm' && activeConv) {
        await conversationApi.recallMessage(msgId)
        setDmMessages((list) =>
          list.map((m) => (m.id === msgId ? { ...m, recalled_at: new Date().toISOString(), content: '' } : m)),
        )
      } else if (sideTab === 'group' && activeGroup) {
        await groupApi.recallMessage(activeGroup.id, msgId)
        setGroupMessages((list) =>
          list.map((m) => (m.id === msgId ? { ...m, recalled_at: new Date().toISOString(), content: '' } : m)),
        )
      }
      toast.success('已撤回')
    } catch {
      /* 拦截器已处理 */
    }
  }

  // 发起私信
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
      const res = await groupApi.create({
        name: newGroupName.trim(),
        avatar_color: '#7c5cfc',
        description: newGroupDesc.trim(),
      })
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

  const hasActive = !!(activeConv || activeGroup)
  const dmUnreadTotal = (convs || []).reduce((s, c) => s + (c.unread_count || 0), 0)
  const groupUnreadTotal = (groups || []).reduce((s, g) => s + (g.unread_count || 0), 0)

  // 统一私信 / 群聊消息形状，并明确每条消息的发送者。
  // 之前的私信气泡把当前用户塞给了所有消息，导致对方头像显示成自己。
  type RenderMessage = {
    id: number
    sender_id: number
    content: string
    created_at: string
    recalled_at?: string | null
    mine: boolean
    sender?: User | null
    senderName?: string
  }
  const threadMessages: RenderMessage[] =
    sideTab === 'dm'
      ? dmMessages.map((m) => {
          const mine = !!user && m.sender_id === user.id
          return {
            id: m.id,
            sender_id: m.sender_id,
            content: m.content,
            created_at: m.created_at,
            recalled_at: m.recalled_at,
            mine,
            sender: mine ? user : activeConv?.other_user,
          }
        })
      : groupMessages.map((m) => {
          const mine = !!user && m.sender_id === user.id
          return {
            id: m.id,
            sender_id: m.sender_id,
            content: m.content,
            created_at: m.created_at,
            recalled_at: m.recalled_at,
            mine,
            sender: mine ? user : m.sender,
            senderName: mine ? undefined : m.sender?.nickname || m.sender?.username || `用户${m.sender_id}`,
          }
        })

  function sameDay(a: string, b: string) {
    const da = new Date(a)
    const db = new Date(b)
    return (
      da.getFullYear() === db.getFullYear() &&
      da.getMonth() === db.getMonth() &&
      da.getDate() === db.getDate()
    )
  }

  function retryThread() {
    setThreadLoading(true)
    setThreadError(false)
    if (sideTab === 'dm') loadDmMessages()
    else loadGroupMessages()
  }

  return (
    <div className="page-enter">
      <div className="flex items-end justify-between gap-4 mb-4">
        <div>
          <div className="eyebrow mb-1.5">// MESSAGES</div>
          <h1 className="page-title">消息</h1>
        </div>
        <div className="hidden sm:flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
          <span className="dot text-[var(--color-accent-online)]" />
          在线状态自动更新
        </div>
      </div>

      <div className={clsx('panel chat-shell', hasActive && 'has-active')}>
        {/* 左侧：会话/群列表 */}
        <aside className="chat-side">
          <div className="flex border-b border-[var(--color-border)] px-2 pt-2 gap-1">
            {([
              ['dm', '私信', dmUnreadTotal],
              ['group', '群聊', groupUnreadTotal],
            ] as [SideTab, string, number][]).map(([key, label, unread]) => (
              <button
                key={key}
                onClick={() => switchTab(key)}
                aria-pressed={sideTab === key}
                className={clsx(
                  'relative flex-1 flex items-center justify-center gap-1.5 py-2.5 text-[13px] font-semibold rounded-t-[8px] transition-colors',
                  sideTab === key
                    ? 'text-[var(--color-primary)]'
                    : 'text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)]',
                )}
              >
                {label}
                {unread > 0 && (
                  <span className="badge-count" aria-label={`${unread} 条未读`}>
                    {unread > 99 ? '99+' : unread}
                  </span>
                )}
                {sideTab === key && (
                  <span className="absolute bottom-0 left-3 right-3 h-[2px] rounded-full bg-[var(--color-primary)]" />
                )}
              </button>
            ))}
          </div>

          <div className="p-2.5 border-b border-[var(--color-border)]">
            {sideTab === 'dm' ? (
              <button onClick={() => setShowNewDm(true)} className="btn-outline w-full !py-2 !text-xs">
                <Icon name="plus" className="w-3.5 h-3.5" />
                发起私信
              </button>
            ) : (
              <button onClick={() => setShowNewGroup(true)} className="btn-outline w-full !py-2 !text-xs">
                <Icon name="plus" className="w-3.5 h-3.5" />
                创建群聊
              </button>
            )}
          </div>

          <div className="chat-list">
            {sideTab === 'dm' ? (
              convs === null ? (
                <Loading label="加载会话" />
              ) : convsError && convs.length === 0 ? (
                <ErrorState compact title="会话加载失败" onRetry={loadConvs} />
              ) : convs.length === 0 ? (
                <Empty title="暂无会话" description="点击上方按钮发起私信" />
              ) : (
                convs.map((c) => {
                  const other = c.other_user
                  const active = activeConv?.id === c.id
                  return (
                    <button
                      key={c.id}
                      onClick={() => selectConv(c)}
                      aria-current={active ? 'true' : undefined}
                      className={clsx('chat-conv', active && 'is-active')}
                    >
                      <Avatar user={other} size={40} />
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-[13.5px] font-semibold text-[var(--color-text-primary)] truncate">
                            {other?.nickname || other?.username || '未知用户'}
                          </span>
                          <span className="text-[10px] text-[var(--color-text-muted)] shrink-0">
                            {c.last_message_at ? formatRelative(c.last_message_at) : ''}
                          </span>
                        </div>
                        <div className="mt-0.5 flex items-center justify-between gap-2">
                          <span className="text-xs text-[var(--color-text-muted)] truncate">
                            {c.last_message || '暂无消息'}
                          </span>
                          {(c.unread_count || 0) > 0 && (
                            <span className="badge-count shrink-0" aria-label={`${c.unread_count} 条未读`}>
                              {c.unread_count! > 99 ? '99+' : c.unread_count}
                            </span>
                          )}
                        </div>
                      </div>
                    </button>
                  )
                })
              )
            ) : groups === null ? (
              <Loading label="加载群聊" />
            ) : groupsError && groups.length === 0 ? (
              <ErrorState compact title="群聊加载失败" onRetry={loadGroups} />
            ) : groups.length === 0 ? (
              <Empty title="还没有群聊" description="点击上方按钮创建群聊" />
            ) : (
              groups.map((g) => {
                const active = activeGroup?.id === g.id
                return (
                  <button
                    key={g.id}
                    onClick={() => selectGroup(g)}
                    aria-current={active ? 'true' : undefined}
                    className={clsx('chat-conv', active && 'is-active')}
                  >
                    <span
                      className="w-10 h-10 rounded-[12px] grid place-items-center text-white font-bold text-base shrink-0 border border-white/10"
                      style={{ backgroundColor: g.avatar_color || 'var(--color-primary)' }}
                    >
                      #
                    </span>
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <span className="text-[13.5px] font-semibold text-[var(--color-text-primary)] truncate">
                          {g.name}
                        </span>
                        <span className="text-[10px] text-[var(--color-text-muted)] shrink-0">
                          {g.last_message_at ? formatRelative(g.last_message_at) : ''}
                        </span>
                      </div>
                      <div className="mt-0.5 flex items-center justify-between gap-2">
                        <span className="text-xs text-[var(--color-text-muted)] truncate">
                          {g.last_message?.content || '暂无消息'}
                        </span>
                        {(g.unread_count || 0) > 0 && (
                          <span className="badge-count shrink-0">
                            {g.unread_count! > 99 ? '99+' : g.unread_count}
                          </span>
                        )}
                      </div>
                    </div>
                  </button>
                )
              })
            )}
          </div>
        </aside>

        {/* 右侧：消息区 */}
        <section className="chat-main flex-1 min-w-0 flex flex-col min-h-0">
          {!hasActive ? (
            <div className="flex-1 flex items-center justify-center">
              <Empty title="选择一个会话开始聊天" description="左侧选择私信或群聊，或发起新的对话" />
            </div>
          ) : (
            <>
              {/* 顶栏 */}
              <div className="h-14 shrink-0 border-b border-[var(--color-border)] flex items-center justify-between px-3 sm:px-4 gap-2">
                <div className="flex items-center gap-2.5 min-w-0">
                  <button onClick={closeActive} className="icon-btn shrink-0 md:hidden" aria-label="返回会话列表">
                    <Icon name="arrow-left" className="w-4 h-4" />
                  </button>
                  {activeConv ? (
                    <>
                      {activeConv.other_user?.id ? (
                        <Link
                          to={`/user/${activeConv.other_user.id}`}
                          className="shrink-0 rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
                          aria-label={`查看 ${activeConv.other_user.nickname || activeConv.other_user.username} 的主页`}
                        >
                          <Avatar user={activeConv.other_user} size={32} />
                        </Link>
                      ) : (
                        <Avatar user={activeConv.other_user} size={32} />
                      )}
                      <div className="min-w-0">
                        {activeConv.other_user?.id ? (
                          <Link
                            to={`/user/${activeConv.other_user.id}`}
                            className="block text-[13.5px] font-semibold text-[var(--color-text-primary)] truncate leading-tight transition-colors hover:text-[var(--color-primary)]"
                          >
                            {activeConv.other_user.nickname || activeConv.other_user.username || '未知用户'}
                          </Link>
                        ) : (
                          <div className="text-[13.5px] font-semibold text-[var(--color-text-primary)] truncate leading-tight">
                            {activeConv.other_user?.nickname || activeConv.other_user?.username || '未知用户'}
                          </div>
                        )}
                        <div className="flex items-center gap-1.5 text-[11px] text-[var(--color-text-muted)]">
                          <span
                            className={clsx(
                              'dot',
                              dmOtherOnline ? 'text-[var(--color-accent-online)]' : 'text-[var(--color-text-muted)]',
                            )}
                          />
                          {dmOtherOnline ? '在线' : '离线'}
                        </div>
                      </div>
                    </>
                  ) : activeGroup ? (
                    <>
                      <span
                        className="w-8 h-8 rounded-[9px] grid place-items-center text-white font-bold text-sm shrink-0"
                        style={{ backgroundColor: activeGroup.avatar_color || 'var(--color-primary)' }}
                      >
                        #
                      </span>
                      <div className="min-w-0">
                        <div className="text-[13.5px] font-semibold text-[var(--color-text-primary)] truncate leading-tight">
                          {activeGroup.name}
                        </div>
                        <div className="text-[11px] text-[var(--color-text-muted)]">
                          {activeGroup.member_count} 位成员
                        </div>
                      </div>
                    </>
                  ) : null}
                </div>
                {activeGroup && (
                  <button onClick={() => setShowGroupAdmin(true)} className="btn-outline !py-1.5 !px-3 !text-xs" aria-label="打开群管理">
                    <Icon name="users" className="w-3.5 h-3.5" />
                    <span className="hidden sm:inline">群管理</span>
                  </button>
                )}
              </div>

              {activeGroup?.announcement && (
                <div className="shrink-0 px-4 py-2 border-b border-[var(--color-border)] bg-[var(--color-accent-soft)] text-xs text-[var(--color-text-secondary)] flex items-center gap-2">
                  <Icon name="sparkle" className="w-3.5 h-3.5 text-[var(--color-accent)] shrink-0" />
                  <span className="truncate">{activeGroup.announcement}</span>
                </div>
              )}

              {/* 消息列表 */}
              <div
                ref={msgBoxRef}
                onScroll={handleThreadScroll}
                role="log"
                aria-live="polite"
                aria-relevant="additions"
                aria-label="消息记录"
                className="flex-1 overflow-y-auto p-4 sm:p-5 bg-[var(--color-bg-base)]/40"
              >
                {threadError && threadMessages.length > 0 && (
                  <div className="mb-3 flex items-center justify-between gap-3 rounded-lg border border-[var(--color-danger)]/30 bg-[var(--color-danger-soft)] px-3 py-2 text-xs text-[var(--color-danger)]" role="alert">
                    消息同步失败，当前显示的是上次内容。
                    <button onClick={retryThread} className="shrink-0 font-semibold underline underline-offset-2">重试</button>
                  </div>
                )}
                {threadLoading && threadMessages.length === 0 ? (
                  <MessageListSkeleton />
                ) : threadError && threadMessages.length === 0 ? (
                  <ErrorState
                    compact
                    title="消息加载失败"
                    description="会话暂时无法同步。"
                    onRetry={retryThread}
                  />
                ) : threadMessages.length === 0 ? (
                  <div className="flex h-full items-center justify-center">
                    <p className="text-center text-sm text-[var(--color-text-muted)]">暂无消息，发个招呼吧</p>
                  </div>
                ) : (
                  threadMessages.map((m, i) => {
                    const prev = threadMessages[i - 1]
                    const showDay = !prev || !sameDay(prev.created_at, m.created_at)
                    const grouped =
                      !!prev &&
                      !showDay &&
                      prev.sender_id === m.sender_id &&
                      new Date(m.created_at).getTime() - new Date(prev.created_at).getTime() < 5 * 60 * 1000
                    return (
                      <Fragment key={m.id}>
                        {showDay && (
                          <div className="my-4 flex items-center gap-3" aria-label={formatDayLabel(m.created_at)}>
                            <span className="h-px flex-1 bg-[var(--color-border)]" />
                            <span className="font-mono text-[10px] uppercase tracking-[0.14em] text-[var(--color-text-muted)]">
                              {formatDayLabel(m.created_at)}
                            </span>
                            <span className="h-px flex-1 bg-[var(--color-border)]" />
                          </div>
                        )}
                        <MessageBubble
                          content={m.content}
                          time={m.created_at}
                          mine={m.mine}
                          sender={m.sender}
                          senderName={m.senderName}
                          grouped={grouped}
                          recalled={!!m.recalled_at}
                          canRecall={m.mine && !m.recalled_at && canRecall(m.created_at)}
                          onRecall={() => handleRecall(m.id)}
                        />
                      </Fragment>
                    )
                  })
                )}
              </div>

              {/* 输入框 */}
              <div className="shrink-0 border-t border-[var(--color-border)] p-3 flex gap-2 items-end">
                <textarea
                  ref={inputRef}
                  value={input}
                  onChange={(e) => {
                    setInput(e.target.value)
                    const el = e.currentTarget
                    el.style.height = 'auto'
                    el.style.height = Math.min(el.scrollHeight, 120) + 'px'
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                      e.preventDefault()
                      handleSend()
                    }
                  }}
                  rows={1}
                  placeholder="输入消息…"
                  maxLength={2000}
                  aria-label="消息内容"
                  className="input-base flex-1 resize-none !min-h-[44px] !max-h-[120px] !py-2.5 leading-relaxed"
                />
                <button
                  onClick={handleSend}
                  disabled={sending || !input.trim()}
                  aria-busy={sending || undefined}
                  className="btn-primary !h-11 !px-4 shrink-0"
                  aria-label="发送消息"
                >
                  {sending ? (
                    <span className="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent" />
                  ) : (
                    <Icon name="send" className="w-4 h-4" />
                  )}
                  <span className="hidden sm:inline">{sending ? '发送中' : '发送'}</span>
                </button>
                <span className="sr-only">按 Enter 发送，Shift 加 Enter 换行</span>
              </div>
            </>
          )}
        </section>
      </div>

      {/* 发起私信弹层 */}
      {showNewDm && (
        <Modal title="发起私信" onClose={() => setShowNewDm(false)} width="sm">
          <Input
            label="用户 ID"
            hint="输入对方的数字 ID，自动创建会话"
            value={newDmUserId}
            onChange={(e) => setNewDmUserId(e.target.value.replace(/\D/g, ''))}
            placeholder="例如 1024"
            inputMode="numeric"
            autoFocus
          />
          <div className="mt-5 flex justify-end gap-2">
            <button onClick={() => setShowNewDm(false)} className="btn-ghost text-sm">取消</button>
            <button onClick={handleStartDm} className="btn-primary text-sm">开始聊天</button>
          </div>
        </Modal>
      )}

      {/* 创建群弹层 */}
      {showNewGroup && (
        <Modal title="创建群聊" onClose={() => setShowNewGroup(false)}>
          <div className="space-y-3.5">
            <Input
              label="群名称"
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              placeholder="给群起个名字"
              maxLength={50}
              autoFocus
            />
            <Input
              label="群描述（可选）"
              value={newGroupDesc}
              onChange={(e) => setNewGroupDesc(e.target.value)}
              placeholder="这个群聊些什么？"
              maxLength={200}
            />
          </div>
          <div className="flex justify-end gap-2 mt-5">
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
  sender,
  senderName,
  grouped,
  recalled,
  canRecall,
  onRecall,
}: {
  content: string
  time: string
  mine: boolean
  sender?: User | null
  senderName?: string
  grouped?: boolean
  recalled: boolean
  canRecall: boolean
  onRecall: () => void
}) {
  return (
    <div
      className={clsx(
        'group flex gap-2.5',
        mine ? 'flex-row-reverse' : 'flex-row',
        grouped ? 'mt-1.5' : 'mt-4',
      )}
    >
      {grouped ? (
        <span className="w-8 shrink-0" aria-hidden />
      ) : sender?.id && !mine ? (
        <Link
          to={`/user/${sender.id}`}
          className="shrink-0 self-start rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--color-primary)]"
          aria-label={`查看 ${sender.nickname || sender.username} 的主页`}
        >
          <Avatar user={sender} size={32} className="mt-0.5" />
        </Link>
      ) : (
        <Avatar user={sender} size={32} className="mt-0.5" />
      )}
      <div className={clsx('flex flex-col max-w-[78%] sm:max-w-[70%]', mine ? 'items-end' : 'items-start')}>
        {senderName && !mine && !grouped && (
          sender?.id ? (
            <Link
              to={`/user/${sender.id}`}
              className="text-[11px] text-[var(--color-text-muted)] mb-1 px-1 transition-colors hover:text-[var(--color-primary)]"
            >
              {senderName}
            </Link>
          ) : (
            <span className="text-[11px] text-[var(--color-text-muted)] mb-1 px-1">{senderName}</span>
          )
        )}
        <div className="flex items-center gap-1.5 max-w-full">
          {canRecall && (
            <button
              onClick={onRecall}
              className="opacity-0 group-hover:opacity-100 focus:opacity-100 transition-opacity text-[11px] text-[var(--color-text-muted)] hover:text-[var(--color-danger)] px-1 shrink-0"
              title="撤回"
              aria-label="撤回这条消息"
            >
              撤回
            </button>
          )}
          <div
            className={clsx(
              'chat-bubble',
              recalled
                ? 'bg-transparent border border-dashed border-[var(--color-border-strong)] text-[var(--color-text-muted)] italic !py-1.5'
                : mine
                  ? 'chat-bubble--mine'
                  : 'chat-bubble--other',
            )}
          >
            {recalled ? '消息已撤回' : content}
          </div>
        </div>
        {!grouped && (
          <time dateTime={time} className="mt-1 px-1 text-[10.5px] text-[var(--color-text-muted)]">
            {formatRelative(time)}
          </time>
        )}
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
    groupApi
      .listMembers(group.id)
      .then((res) => setMembers(res.data?.list || []))
      .catch(() => setMembers([]))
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
    <Modal title={`群管理 · ${group.name}`} onClose={onClose} width="lg">
      <div className="space-y-4">
        <div className="soft-panel p-3.5 text-[13px] text-[var(--color-text-secondary)] space-y-1">
          <p>
            成员数：<span className="font-mono text-[var(--color-text-primary)]">{group.member_count}</span>
          </p>
          {group.announcement && <p>公告：{group.announcement}</p>}
        </div>

        {isOwner && (
          <div>
            <label className="label" htmlFor="group-add-member">添加成员（输入用户 ID）</label>
            <div className="flex gap-2">
              <input
                id="group-add-member"
                value={addUserId}
                onChange={(e) => setAddUserId(e.target.value.replace(/\D/g, ''))}
                className="input-base flex-1"
                placeholder="用户 ID"
                inputMode="numeric"
              />
              <button onClick={handleAdd} className="btn-primary !py-2 !px-3.5 !text-sm">
                添加
              </button>
            </div>
          </div>
        )}

        <div>
          <p className="eyebrow-muted mb-2">// 成员列表</p>
          {members === null ? (
            <Loading label="加载成员" />
          ) : members.length === 0 ? (
            <p className="text-xs text-[var(--color-text-muted)]">暂无成员</p>
          ) : (
            <div className="max-h-60 overflow-y-auto space-y-1 -mx-1 px-1">
              {members.map((m) => (
                <div
                  key={m.id}
                  className="flex items-center justify-between gap-2 px-2 py-2 rounded-[9px] hover:bg-[var(--color-bg-hover)]"
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <Avatar user={m} size={28} />
                    <span className="text-sm text-[var(--color-text-primary)] truncate">
                      {m.nickname || m.username}
                    </span>
                    {m.id === group.owner_id && <span className="tag tag-accent">群主</span>}
                    {m.id === currentUserId && <span className="tag tag-primary">我</span>}
                  </div>
                  {isOwner && m.id !== group.owner_id && (
                    <button
                      onClick={() => handleKick(m.id)}
                      className="btn-danger !py-1 !px-2 !text-[11px]"
                      aria-label={`将 ${m.nickname || m.username} 移出群聊`}
                    >
                      移除
                    </button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {isOwner && (
          <div className="pt-3 border-t border-[var(--color-border)]">
            <button
              onClick={handleDisband}
              className="btn-danger !py-1.5 !px-3 !text-xs"
            >
              <Icon name="trash" className="w-3.5 h-3.5" />
              解散该群
            </button>
          </div>
        )}
      </div>
    </Modal>
  )
}
