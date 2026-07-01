import request from './request'
import type { ApiResponse, User } from '../types'

export const userApi = {
  getProfile: () => request.get<unknown, ApiResponse<User>>('/profile'),
  updateProfile: (data: { nickname?: string; avatar?: string }) =>
    request.put<unknown, ApiResponse<User>>('/profile', data),
  changePassword: (data: { old_password: string; new_password: string }) =>
    request.put<unknown, ApiResponse<null>>('/password', data),
  // 查询用户在线状态
  online: (userId: number) =>
    request.get<unknown, ApiResponse<{ online: boolean }>>(`/users/${userId}/online`),
}

// 管理员更新用户角色
export function updateUserRole(userId: number, role: number) {
  return request.put<unknown, ApiResponse<null>>('/role', { user_id: userId, role })
}
