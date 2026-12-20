import request from './request'
import type { ApiResponse, Post, Paginated } from '../types'

export const postApi = {
  get: (id: number) => request.get<unknown, ApiResponse<Post>>(`/posts/${id}`),
  // 当前用户发布的帖子
  listByUser: (page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Post>>>('/posts', { params: { page, size } }),
  // 全站最新帖子（首页信息流）
  listLatest: (page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Post>>>('/posts', { params: { page, size, scope: 'latest' } }),
  create: (data: { category_id: number; title: string; content: string }) =>
    request.post<unknown, ApiResponse<Post>>('/posts', data),
  update: (id: number, data: { title: string; content: string }) =>
    request.put<unknown, ApiResponse<null>>(`/posts/${id}`, data),
  delete: (id: number) => request.delete<unknown, ApiResponse<null>>(`/posts/${id}`),
  updateStatus: (id: number, status: number) =>
    request.put<unknown, ApiResponse<null>>(`/posts/${id}/status`, { status }),
}
