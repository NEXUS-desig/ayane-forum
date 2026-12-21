import { create } from 'zustand'

type UnreadKey = 'unreadCount' | 'messageUnread' | 'groupUnread'

interface NotifyState {
  unreadCount: number // 通知未读
  messageUnread: number // 私信未读
  groupUnread: number // 群聊未读
  setUnread: (key: UnreadKey, n: number) => void
  decrement: (key: UnreadKey, n?: number) => void
  reset: () => void
}

export const useNotifyStore = create<NotifyState>((set) => ({
  unreadCount: 0,
  messageUnread: 0,
  groupUnread: 0,
  setUnread: (key, n) => set({ [key]: n } as Pick<NotifyState, typeof key>),
  decrement: (key, n = 1) =>
    set((s) => ({ [key]: Math.max(0, s[key] - n) } as Pick<NotifyState, typeof key>)),
  reset: () => set({ unreadCount: 0, messageUnread: 0, groupUnread: 0 }),
}))
