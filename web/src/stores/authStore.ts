import { create } from 'zustand'
import type { User } from '../types'
import { tokenUtil } from '../utils/token'
import { useNotifyStore } from './notifyStore'
import { useCommunityStore } from './communityStore'

interface AuthState {
  token: string | null
  user: User | null
  isAuthed: boolean
  login: (token: string, user: User) => void
  setUser: (user: User) => void
  clear: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  token: tokenUtil.get(),
  user: null,
  isAuthed: !!tokenUtil.get(),
  login: (token, user) => {
    tokenUtil.set(token)
    useCommunityStore.getState().reset()
    set({ token, user, isAuthed: true })
  },
  setUser: (user) => set({ user }),
  clear: () => {
    tokenUtil.clear()
    useNotifyStore.getState().reset()
    useCommunityStore.getState().reset()
    set({ token: null, user: null, isAuthed: false })
  },
}))
