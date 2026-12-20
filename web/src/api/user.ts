import request from './request'
import type { ApiResponse, Post, User } from '../types'

// 历史头像记录
export interface UserAvatar {
  id: number
  user_id: number
  avatar: string
  created_at: string
}

export const userApi = {
  getProfile: () => request.get<unknown, ApiResponse<User>>('/profile'),
  updateProfile: (data: { nickname?: string; avatar?: string; signature?: string; avatar_color?: string }) =>
    request.put<unknown, ApiResponse<User>>('/profile', data),
  uploadAvatar: (file: File) => {
    const form = new FormData()
    form.append('file', file)
    return request.put<unknown, ApiResponse<{ avatar: string }>>('/profile/avatar', form)
  },
  listAvatars: () =>
    request.get<unknown, ApiResponse<{ list: UserAvatar[]; total: number }>>('/profile/avatars'),
  useAvatar: (id: number) =>
    request.put<unknown, ApiResponse<null>>(`/profile/avatars/${id}`),
  changePassword: (data: { old_password: string; new_password: string }) =>
    request.put<unknown, ApiResponse<null>>('/password', data),
  // 查询用户在线状态
  online: (userId: number) =>
    request.get<unknown, ApiResponse<{ online: boolean }>>(`/users/${userId}/online`),
  // 当前用户的帖子列表
  myPosts: (params: { page: number; size: number }) =>
    request.get<unknown, ApiResponse<{ list: Post[]; total: number }>>('/posts', { params }),
}

// 管理员更新用户角色
export function updateUserRole(userId: number, role: number) {
  return request.put<unknown, ApiResponse<null>>('/role', { user_id: userId, role })
}
