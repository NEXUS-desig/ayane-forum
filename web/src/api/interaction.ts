import request from './request'
import type { ApiResponse, Post, Comment, Paginated } from '../types'

export const interactionApi = {
  // 帖子点赞 / 取消点赞
  likePost: (id: number) => request.post<unknown, ApiResponse<null>>(`/posts/${id}/likes`),
  unlikePost: (id: number) => request.delete<unknown, ApiResponse<null>>(`/posts/${id}/likes`),
  // 评论点赞 / 取消点赞
  likeComment: (id: number) => request.post<unknown, ApiResponse<null>>(`/comments/${id}/likes`),
  unlikeComment: (id: number) => request.delete<unknown, ApiResponse<null>>(`/comments/${id}/likes`),
  // 帖子收藏 / 取消收藏
  favoritePost: (id: number) => request.post<unknown, ApiResponse<null>>(`/posts/${id}/favorites`),
  unfavoritePost: (id: number) => request.delete<unknown, ApiResponse<null>>(`/posts/${id}/favorites`),
  // 我的收藏
  listFavorites: (page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Post>>>('/me/favorites', { params: { page, size } }),
  // 版块订阅 / 取消
  subscribeCategory: (id: number) =>
    request.post<unknown, ApiResponse<null>>(`/categories/${id}/subscriptions`),
  unsubscribeCategory: (id: number) =>
    request.delete<unknown, ApiResponse<null>>(`/categories/${id}/subscriptions`),
  // 帖子订阅 / 取消
  subscribePost: (id: number) =>
    request.post<unknown, ApiResponse<null>>(`/posts/${id}/subscriptions`),
  unsubscribePost: (id: number) =>
    request.delete<unknown, ApiResponse<null>>(`/posts/${id}/subscriptions`),
  // 我的订阅帖子流
  listSubscribedPosts: (page = 1, size = 20) =>
    request.get<unknown, ApiResponse<Paginated<Post>>>('/me/subscriptions/posts', { params: { page, size } }),
}

// 仅用于评论点赞计数显示，复用 Comment 类型
export type { Comment }
