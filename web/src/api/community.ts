import request from './request'
import type {
  ApiResponse,
  CheckinResult,
  CheckinStatus,
  FeedItem,
  FeedScope,
  LeaderboardData,
  LeaderboardPeriod,
  PageResult,
} from '../types'

/** 社区动态流 */
export const feedApi = {
  list: (scope: FeedScope = 'latest', page = 1, pageSize = 10) =>
    request.get<unknown, ApiResponse<PageResult<FeedItem>>>('/feed', {
      params: { scope, page, page_size: pageSize },
    }),
}

/** 每日签到 / 等级经验 */
export const checkinApi = {
  status: () => request.get<unknown, ApiResponse<CheckinStatus>>('/checkin/status'),
  checkin: () => request.post<unknown, ApiResponse<CheckinResult>>('/checkin'),
}

/** 排行榜 */
export const leaderboardApi = {
  list: (period: LeaderboardPeriod = 'week', limit = 20) =>
    request.get<unknown, ApiResponse<LeaderboardData>>('/leaderboard', {
      params: { period, limit },
    }),
}
