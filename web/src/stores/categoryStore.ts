import { create } from 'zustand'
import type { Category } from '../types'
import { categoryApi } from '../api/category'

interface CategoryState {
  categories: Category[]
  loaded: boolean
  loading: boolean
  error: boolean
  load: (force?: boolean) => Promise<void>
  patchCategory: (id: number, patch: Partial<Category>) => void
}

export const useCategoryStore = create<CategoryState>((set, get) => ({
  categories: [],
  loaded: false,
  loading: false,
  error: false,
  load: async (force = false) => {
    if (get().loaded && !force) return
    set({ loading: true, error: false })
    try {
      const res = await categoryApi.list()
      set({ categories: res.data || [], loaded: true })
    } catch {
      set({ error: true })
    } finally {
      set({ loading: false })
    }
  },
  patchCategory: (id, patch) =>
    set((state) => ({
      categories: state.categories.map((c) => (c.id === id ? { ...c, ...patch } : c)),
    })),
}))
