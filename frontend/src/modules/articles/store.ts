import { create } from 'zustand'

import { registerStoreReset } from '../../store/resetRegistry'

import {
  articlesApi,
  type Article,
  type ArticleCategory,
  type ArticleInput,
  type ListArticlesParams,
} from './api'

interface ArticlesState {
  items: Article[]
  total: number
  page: number
  pageSize: 10 | 20 | 50
  search: string
  categoria: ArticleCategory | ''
  actiuFilter: 'active' | 'inactive' | 'all'
  loading: boolean
  error: string | null
  setSearch: (search: string) => void
  setCategoria: (categoria: ArticleCategory | '') => void
  setActiuFilter: (filter: 'active' | 'inactive' | 'all') => void
  setPage: (page: number) => void
  setPageSize: (pageSize: 10 | 20 | 50) => void
  fetchArticles: () => Promise<void>
  createArticle: (payload: ArticleInput) => Promise<Article>
  updateArticle: (id: string, payload: ArticleInput) => Promise<Article>
  updateStatus: (id: string, actiu: boolean, confirm?: boolean) => Promise<Article>
}

export const useArticlesStore = create<ArticlesState>((set, get) => ({
  items: [],
  total: 0,
  page: 1,
  pageSize: 20,
  search: '',
  categoria: '',
  actiuFilter: 'active',
  loading: false,
  error: null,

  setSearch: (search) => set({ search, page: 1 }),
  setCategoria: (categoria) => set({ categoria, page: 1 }),
  setActiuFilter: (actiuFilter) => set({ actiuFilter, page: 1 }),
  setPage: (page) => set({ page }),
  setPageSize: (pageSize) => set({ pageSize, page: 1 }),

  fetchArticles: async () => {
    const { search, categoria, actiuFilter, page, pageSize } = get()
    set({ loading: true, error: null })
    try {
      const params: ListArticlesParams = { search, categoria, page, page_size: pageSize }
      if (actiuFilter === 'active') params.actiu = true
      if (actiuFilter === 'inactive') params.actiu = false
      const res = await articlesApi.list(params)
      set({ items: res.items, total: res.total, page: res.page, pageSize: res.page_size })
    } catch {
      set({ error: 'loadError' })
    } finally {
      set({ loading: false })
    }
  },

  createArticle: async (payload) => {
    const created = await articlesApi.create(payload)
    await get().fetchArticles()
    return created
  },

  updateArticle: async (id, payload) => {
    const updated = await articlesApi.update(id, payload)
    await get().fetchArticles()
    return updated
  },

  updateStatus: async (id, actiu, confirm) => {
    const updated = await articlesApi.updateStatus(id, actiu, confirm)
    await get().fetchArticles()
    return updated
  },
}))

registerStoreReset(() => useArticlesStore.setState(useArticlesStore.getInitialState(), true))
