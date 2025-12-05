export interface User {
  id: string
  username: string
  email: string
  balance: number
  createdAt: string
}

export interface Listing {
  id: string
  skinName: string
  skinImage: string
  rarity: string
  condition: string
  startingPrice: number
  currentPrice: number
  endTime: string
  status: 'active' | 'ended' | 'settled'
}

export interface Auction {
  id: string
  listingId: string
  listing: Listing
  currentBid: number
  highestBidderId?: string
  endTime: string
  status: 'active' | 'ended' | 'settled'
  bids: Bid[]
}

export interface Bid {
  id: string
  auctionId: string
  userId: string
  amount: number
  timestamp: string
}

export interface Transaction {
  id: string
  userId: string
  type: 'purchase' | 'refund' | 'win'
  amount: number
  status: 'pending' | 'completed' | 'failed'
  createdAt: string
}

