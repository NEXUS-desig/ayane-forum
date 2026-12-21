// 后端统一响应格式
export interface ApiResponse<T = unknown> {
  code: number // 0 表示成功
  msg: string
  data: T
}

// 用户
export interface User {
  id: number
  username: string
  nickname: string
  email?: string
  signature?: string
  avatar: string
  avatar_color?: string
  post_count?: number
  level?: number
  exp?: number
  followers_count?: number
  following_count?: number
  role: number // 0 普通 / 1 版主 / 2 管理员
  created_at: string
  updated_at?: string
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
}

// 版块 / 圈子
export interface Category {
  id: number
  name: string
  description: string
  sort_order: number
  post_count: number
  created_at: string
  updated_at: string
  // 圈子扩展字段
  color?: string
  member_count?: number
  joined?: boolean
}

// 圈子简要信息（动态流 / 卡片）
export interface CircleBrief {
  id: number
  name: string
  color?: string
}

// 帖子
export interface Post {
  id: number
  category_id: number
  user_id: number
  title: string
  content: string
  reply_count: number
  view_count: number
  like_count: number
  favorite_count: number
  last_reply_at: string
  last_reply_user_id: number | null
  status: number // 0 正常 / 1 锁定 / 2 精华
  created_at: string
  updated_at: string
  // 关联字段（service 层补充）
  author?: User
  category?: Category
  last_reply_user?: User
  liked?: boolean // 当前用户是否已赞
  favorited?: boolean
  subscribed?: boolean
  circle?: CircleBrief // 动态流附带圈子标签
}

// 动态流作者简要信息
export interface FeedAuthor {
  id: number
  username: string
  nickname: string
  avatar: string
  avatar_color?: string
  level?: number
}

// 动态流帖子项
export interface FeedItem extends Omit<Post, 'author'> {
  author?: FeedAuthor
  circle?: CircleBrief
}

// 通用分页结果（items 形式）
export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export type FeedScope = 'latest' | 'hot' | 'following'

// 公开用户主页
export interface PublicUser {
  id: number
  username: string
  nickname: string
  avatar: string
  avatar_color?: string
  signature?: string
  role: number
  level: number
  exp: number
  next_level_exp?: number
  progress?: number
  post_count?: number
  followers_count: number
  following_count: number
  created_at: string
}

export interface UserProfileData {
  user: PublicUser
  is_following: boolean
  is_self: boolean
  stats: {
    posts: number
    comments: number
    likes_received: number
  }
  recent_posts: Post[]
}

export interface FollowResult {
  following: boolean
  followers_count: number
}

// 签到 / 等级
export interface CheckinStatus {
  checked_in_today: boolean
  streak: number
  total_days: number
  today_exp: number
  level: number
  exp: number
  next_level_exp: number
  progress: number
}

export interface CheckinResult {
  checked_in_today: boolean
  already: boolean
  streak: number
  gained_exp: number
  level: number
  exp: number
  next_level_exp: number
  progress: number
}

// 排行榜
export type LeaderboardPeriod = 'week' | 'month' | 'all'

export interface LeaderboardItem {
  rank: number
  user: FeedAuthor
  exp: number
  posts: number
  comments: number
  checkin_days: number
}

export interface LeaderboardData {
  period: LeaderboardPeriod
  items: LeaderboardItem[]
}

// 评论
export interface Comment {
  id: number
  post_id: number
  user_id: number
  parent_id: number | null
  content: string
  like_count: number
  floor: number
  created_at: string
  updated_at: string
  // 关联字段
  author?: User
  liked?: boolean
  reply_count?: number // 子回复数（用于懒加载提示）
}

// 通知
export interface Notification {
  id: number
  user_id: number
  actor_id: number
  type: number // 1 评论回复 2 点赞 3 收藏 4 关注帖子新回复 5 系统
  content: string
  target_type: string
  target_id: number
  is_read: boolean
  created_at: string
  actor?: User
}

// 私信会话
export interface Conversation {
  id: number
  user1_id: number
  user2_id: number
  last_message: string
  last_message_at: string
  unread_count: number
  // 关联字段
  other_user?: User
  last_message_user?: User
}

// 私信消息
export interface Message {
  id: number
  conversation_id: number
  sender_id: number
  content: string
  read_at?: string | null
  recalled_at?: string | null
  is_read?: boolean
  created_at: string
}

// 群聊
export interface ChatGroup {
  id: number
  name: string
  avatar_color: string
  owner_id: number
  member_count: number
  announcement?: string | null
  last_message_at: string
  created_at: string
  // 当前用户相关
  unread_count?: number
  last_message?: GroupMessage
}

// 群消息
export interface GroupMessage {
  id: number
  group_id: number
  sender_id: number
  content: string
  recalled_at?: string | null
  created_at: string
  sender?: User
}
