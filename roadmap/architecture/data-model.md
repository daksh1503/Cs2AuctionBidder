# Data Model (Simplified)

- Users(id, email, password_hash, role, subscription_status, wallet_balance_tokens, created_at)
- Listings(id, seller_id, skin_metadata_json, images, created_at)
- Auctions(id, listing_id, start_time, end_time, reserve_price, status)
- Bids(id, auction_id, bidder_id, amount_tokens, created_at, is_valid)
- Transactions(id, user_id, type, amount, status, provider_txn_id, created_at)

