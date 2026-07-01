import request from './request'
import type { ApiResponse, LoginResult, User } from '../types'

export const authApi = {
  register: (data: { username: string; password: string; nickname?: string }) =>
    request.post<unknown, ApiResponse<User>>('/register', data),

  login: (data: { username: string; password: string }) =>
    request.post<unknown, ApiResponse<LoginResult>>('/login', data),

  logout: () => request.post<unknown, ApiResponse<null>>('/auth/logout'),
}
