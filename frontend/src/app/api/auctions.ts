import apiClient from './client'
import type { Auction, Bid } from '@/types'

export const auctionsApi = {
  list: async (): Promise<Auction[]> => {
    const response = await apiClient.get<Auction[]>('/auctions')
    return response.data
  },

  get: async (id: string): Promise<Auction> => {
    const response = await apiClient.get<Auction>(`/auctions/${id}`)
    return response.data
  },

  bid: async (auctionId: string, amount: number): Promise<Bid> => {
    const response = await apiClient.post<Bid>(`/auctions/${auctionId}/bid`, {
      amount,
    })
    return response.data
  },
}

