import request from './request'
import type { ApiResponse, Comment, Paginated } from '../types'

export const commentApi = {
  create: (data: { post_id: number; parent_id?: number; content: string }) =>
    request.post<unknown, ApiResponse<Comment>>('/comments', data),
  delete: (id: number) => request.delete<unknown, ApiResponse<null>>(`/comments/${id}`),
  listByPost: (postId: number, page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Comment>>>(`/posts/${postId}/comments`, {
      params: { page, size },
    }),
  listReplies: (commentId: number, page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Comment>>>(`/comments/${commentId}/replies`, {
      params: { page, size },
    }),
}
