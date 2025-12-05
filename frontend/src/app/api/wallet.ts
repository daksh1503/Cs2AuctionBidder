import apiClient from './client'
import type { Transaction } from '@/types'

export const walletApi = {
  getBalance: async (): Promise<number> => {
    const response = await apiClient.get<{ balance: number }>('/wallet/balance')
    return response.data.balance
  },

  getTransactions: async (): Promise<Transaction[]> => {
    const response = await apiClient.get<Transaction[]>('/wallet/transactions')
    return response.data
  },

  purchase: async (amount: number): Promise<Transaction> => {
    const response = await apiClient.post<Transaction>('/wallet/purchase', {
      amount,
    })
    return response.data
  },
}

