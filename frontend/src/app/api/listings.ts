import apiClient from './client'
import type { Listing } from '@/types'

export const listingsApi = {
  list: async (): Promise<Listing[]> => {
    const response = await apiClient.get<Listing[]>('/listings')
    return response.data
  },

  get: async (id: string): Promise<Listing> => {
    const response = await apiClient.get<Listing>(`/listings/${id}`)
    return response.data
  },

  create: async (data: Partial<Listing>): Promise<Listing> => {
    const response = await apiClient.post<Listing>('/listings', data)
    return response.data
  },
}

