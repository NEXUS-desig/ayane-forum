import request from './request'
import type { ApiResponse, Notification } from '../types'

export const notificationApi = {
  // 未读通知列表
  listUnread: (page = 1, size = 20) =>
    request.get<unknown, ApiResponse<{ list: Notification[]; total: number }>>('/notifications/unread', {
      params: { page, size },
    }),
  // 未读数
  unreadCount: () =>
    request.get<unknown, ApiResponse<{ count: number }>>('/notifications/unread/count'),
  // 标记单条已读
  markRead: (id: number) =>
    request.put<unknown, ApiResponse<null>>(`/notifications/${id}/read`),
  // 全部已读
  markAllRead: () => request.put<unknown, ApiResponse<null>>('/notifications/read-all'),
}
