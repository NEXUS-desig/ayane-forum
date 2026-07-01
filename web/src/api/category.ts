import request from './request'
import type { ApiResponse, Category, Post, Paginated } from '../types'

export const categoryApi = {
  list: () => request.get<unknown, ApiResponse<Category[]>>('/categories'),
  get: (id: number) => request.get<unknown, ApiResponse<Category>>(`/categories/${id}`),
  create: (data: { name: string; description?: string; sort_order?: number }) =>
    request.put<unknown, ApiResponse<Category>>('/categories', data),
  update: (id: number, data: Partial<{ name: string; description: string; sort_order: number }>) =>
    request.put<unknown, ApiResponse<Category>>(`/categories/${id}`, data),
  delete: (id: number) => request.delete<unknown, ApiResponse<null>>(`/categories/${id}`),
  // 版块下帖子列表
  posts: (id: number, page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Post>>>(`/categories/${id}/posts`, {
      params: { page, size },
    }),
}
