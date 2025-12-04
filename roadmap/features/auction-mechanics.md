# Auction Mechanics (Detailed)

- Auction types: timed (start/end), reserve price, buy-it-now (optional)
- Bidding rules:
  - Minimum increment percentage or fixed step
  - Token-based bidding: each bid requires locking X tokens; if outbid, tokens are refunded
  - Prevent last-second sniping: soft-close extension (e.g., +2 minutes if bid placed in last 30s)
- Winner settlement:
  - On auction close, backend selects highest valid bid, deducts tokens/payment, marks item as sold, triggers notifications
  - Refund unsuccessful locked tokens

