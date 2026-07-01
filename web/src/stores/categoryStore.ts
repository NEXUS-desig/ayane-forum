import { create } from 'zustand'
import type { Category } from '../types'
import { categoryApi } from '../api/category'

interface CategoryState {
  categories: Category[]
  loaded: boolean
  load: () => Promise<void>
}

export const useCategoryStore = create<CategoryState>((set, get) => ({
  categories: [],
  loaded: false,
  load: async () => {
    if (get().loaded) return
    try {
      const res = await categoryApi.list()
      set({ categories: res.data || [], loaded: true })
    } catch {
      // 拦截器已处理
    }
  },
}))
