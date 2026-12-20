import request from './request'
import type { ApiResponse, Conversation, Message, ChatGroup, GroupMessage, User } from '../types'

// 分页响应类型 { list: T[], total: number }
type Paginated<T> = { list: T[]; total: number }

// 私信
export const conversationApi = {
  // 获取或创建与某用户的会话
  getOrCreate: (userId: number) =>
    request.post<unknown, ApiResponse<Conversation>>('/conversations', { peer_id: userId }),
  // 会话列表
  list: () => request.get<unknown, ApiResponse<Paginated<Conversation>>>('/conversations'),
  // 未读数 map[conversationID] → count（后端返回 JSON object，key 为字符串）
  unread: () =>
    request.get<unknown, ApiResponse<Record<string, number>>>('/conversations/unread'),
  // 给某用户发消息（无需会话 id）
  sendMessageToUser: (userId: number, content: string) =>
    request.post<unknown, ApiResponse<Message>>('/conversations/messages', {
      receiver_id: userId,
      content,
    }),
  // 会话内发消息
  sendMessage: (convId: number, content: string) =>
    request.post<unknown, ApiResponse<Message>>(`/conversations/${convId}/messages`, { content }),
  // 会话消息列表
  listMessages: (convId: number, before?: number) =>
    request.get<unknown, ApiResponse<Paginated<Message>>>(`/conversations/${convId}/messages`, {
      params: before ? { before } : undefined,
    }),
  // 标记会话已读
  markRead: (convId: number) =>
    request.put<unknown, ApiResponse<null>>(`/conversations/${convId}/read`),
  // 撤回消息（2 分钟内，仅发送者本人）
  recallMessage: (msgId: number) =>
    request.delete<unknown, ApiResponse<null>>(`/conversations/messages/${msgId}`),
  // 心跳
  heartbeat: () => request.post<unknown, ApiResponse<null>>('/presence/heartbeat'),
  // 查某用户在线
  isOnline: (userId: number) =>
    request.get<unknown, ApiResponse<{ online: boolean }>>(`/presence/online/${userId}`),
}

// 群聊
export const groupApi = {
  // 我的群列表
  listMyGroups: () =>
    request.get<unknown, ApiResponse<Paginated<ChatGroup>>>('/chat/my-groups'),
  // 群未读数 map[groupID] → count
  groupUnread: () =>
    request.get<unknown, ApiResponse<Record<string, number>>>('/chat/group-unread'),
  // 创建群
  create: (data: { name: string; avatar_color: string; description?: string }) =>
    request.post<unknown, ApiResponse<ChatGroup>>('/chat/groups', data),
  // 更新群信息
  update: (id: number, data: { name?: string; announcement?: string }) =>
    request.put<unknown, ApiResponse<null>>(`/chat/groups/${id}`, data),
  // 解散群
  disband: (id: number) => request.delete<unknown, ApiResponse<null>>(`/chat/groups/${id}`),
  // 加成员
  addMember: (groupId: number, userId: number) =>
    request.post<unknown, ApiResponse<null>>(`/chat/groups/${groupId}/members`, { user_id: userId }),
  // 踢成员
  kickMember: (groupId: number, userId: number) =>
    request.delete<unknown, ApiResponse<null>>(`/chat/groups/${groupId}/members/${userId}`),
  // 成员列表
  listMembers: (groupId: number) =>
    request.get<unknown, ApiResponse<Paginated<User>>>(`/chat/groups/${groupId}/members`),
  // 群内发消息
  sendMessage: (groupId: number, content: string) =>
    request.post<unknown, ApiResponse<GroupMessage>>(`/chat/groups/${groupId}/messages`, { content }),
  // 群消息列表
  listMessages: (groupId: number, before?: number) =>
    request.get<unknown, ApiResponse<Paginated<GroupMessage>>>(`/chat/groups/${groupId}/messages`, {
      params: before ? { before } : undefined,
    }),
  // 撤回群消息（普通成员 2 分钟内自己的；群主/管理员任何消息）
  recallMessage: (groupId: number, msgId: number) =>
    request.delete<unknown, ApiResponse<null>>(`/chat/groups/${groupId}/messages/${msgId}`),
}
