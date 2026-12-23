import { apiClient } from '../../api/client'
import type { components } from './types'

export type Article = components['schemas']['Article']
export type ArticleCategory = components['schemas']['ArticleCategory']
export type ArticlePeriodicity = components['schemas']['ArticlePeriodicity']
export type ArticleInput = components['schemas']['ArticleInput']
export type ArticleListResponse = components['schemas']['ArticleListResponse']

export interface ListArticlesParams {
  search?: string
  categoria?: ArticleCategory | ''
  actiu?: boolean
  page?: number
  page_size?: 10 | 20 | 50
}

export const articlesApi = {
  async list(params: ListArticlesParams = {}): Promise<ArticleListResponse> {
    const query: Record<string, string | number | boolean> = {}
    if (params.search?.trim()) query.search = params.search.trim()
    if (params.categoria) query.categoria = params.categoria
    if (params.actiu !== undefined) query.actiu = params.actiu
    if (params.page) query.page = params.page
    if (params.page_size) query.page_size = params.page_size
    const { data } = await apiClient.get<ArticleListResponse>('/articles', { params: query })
    return data
  },

  async getById(id: string): Promise<Article> {
    const { data } = await apiClient.get<Article>(`/articles/${id}`)
    return data
  },

  async create(payload: ArticleInput): Promise<Article> {
    const { data } = await apiClient.post<Article>('/articles', payload)
    return data
  },

  async update(id: string, payload: ArticleInput): Promise<Article> {
    const { data } = await apiClient.put<Article>(`/articles/${id}`, payload)
    return data
  },

  async updateStatus(id: string, actiu: boolean, confirm?: boolean): Promise<Article> {
    const { data } = await apiClient.patch<Article>(`/articles/${id}/status`, { actiu, confirm })
    return data
  },
}
