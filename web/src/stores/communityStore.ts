import { create } from 'zustand'
import type { CheckinResult, CheckinStatus } from '../types'
import { checkinApi } from '../api/community'

interface CommunityState {
  /** 签到 / 等级状态；null 表示尚未加载 */
  checkin: CheckinStatus | null
  checkinLoading: boolean
  checkinError: boolean
  /** 正在提交签到 */
  checking: boolean
  loadCheckin: (force?: boolean) => Promise<void>
  checkIn: () => Promise<CheckinResult | null>
  reset: () => void
}

/**
 * 社区状态：签到与等级经验。Header、首页签到卡片与个人中心共用，
 * 避免同一份 /checkin/status 被重复请求。
 */
export const useCommunityStore = create<CommunityState>((set, get) => ({
  checkin: null,
  checkinLoading: false,
  checkinError: false,
  checking: false,
  loadCheckin: async (force = false) => {
    const state = get()
    if (!force && (state.checkin || state.checkinLoading)) return
    set({ checkinLoading: true, checkinError: false })
    try {
      const res = await checkinApi.status()
      set({ checkin: res.data, checkinError: false })
    } catch {
      set({ checkinError: true })
    } finally {
      set({ checkinLoading: false })
    }
  },
  checkIn: async () => {
    if (get().checking) return null
    set({ checking: true })
    try {
      const res = await checkinApi.checkin()
      const result = res.data
      const prev = get().checkin
      set({
        checking: false,
        checkinError: false,
        checkin: {
          checked_in_today: true,
          streak: result.streak,
          total_days: prev
            ? prev.total_days + (result.already || prev.checked_in_today ? 0 : 1)
            : result.streak,
          today_exp: prev?.today_exp ?? result.gained_exp,
          level: result.level,
          exp: result.exp,
          next_level_exp: result.next_level_exp,
          progress: result.progress,
        },
      })
      return result
    } catch {
      set({ checking: false })
      return null
    }
  },
  reset: () =>
    set({
      checkin: null,
      checkinLoading: false,
      checkinError: false,
      checking: false,
    }),
}))
