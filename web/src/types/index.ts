// 后端统一响应格式
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// 用户
export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: number // 0 普通 / 1 版主 / 2 管理员
  created_at: string
}

// 登录响应
export interface LoginResult {
  token: string
  user: User
}

// 分页响应
export interface Paginated<T> {
  list: T[]
  total: number
  page: number
  size: number
}
