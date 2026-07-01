import { useEffect, useRef } from 'react'
import { useAuthStore } from '../stores/authStore'
import { useNotifyStore } from '../stores/notifyStore'
import { notificationApi } from '../api/notification'
import { conversationApi } from '../api/chat'
import { groupApi } from '../api/chat'
import { usePolling } from './usePolling'

/**
 * 全局轮询：登录后启动
 * - 通知未读数：30s
 * - 私信未读：15s
 * - 群聊未读：15s
 * - 在线心跳：30s
 * 页面不可见时自动暂停
 */
export function useGlobalPolling() {
  const isAuthed = useAuthStore((s) => s.isAuthed)
  const setUnread = useNotifyStore((s) => s.setUnread)

  // 用 ref 持有最新 setUnread，避免轮询函数依赖变化导致重启
  const setUnreadRef = useRef(setUnread)
  useEffect(() => {
    setUnreadRef.current = setUnread
  })

  // 通知未读
  const pollNotify = async () => {
    try {
      const res = await notificationApi.unreadCount()
      setUnreadRef.current('unreadCount', res.data.count || 0)
    } catch {
      /* 静默 */
    }
  }
  // 私信未读（后端返回 map[convID]→count，求和得总数）
  const pollConv = async () => {
    try {
      const res = await conversationApi.unread()
      const map = res.data || {}
      const total = Object.values(map).reduce((sum, n) => sum + n, 0)
      setUnreadRef.current('messageUnread', total)
    } catch {
      /* 静默 */
    }
  }
  // 群聊未读（后端返回 map[groupID]→count，求和得总数）
  const pollGroup = async () => {
    try {
      const res = await groupApi.groupUnread()
      const map = res.data || {}
      const total = Object.values(map).reduce((sum, n) => sum + n, 0)
      setUnreadRef.current('groupUnread', total)
    } catch {
      /* 静默 */
    }
  }
  // 心跳
  const pollHeartbeat = async () => {
    try {
      await conversationApi.heartbeat()
    } catch {
      /* 静默 */
    }
  }

  usePolling(pollNotify, 30000, isAuthed)
  usePolling(pollConv, 15000, isAuthed)
  usePolling(pollGroup, 15000, isAuthed)
  usePolling(pollHeartbeat, 30000, isAuthed)
}
