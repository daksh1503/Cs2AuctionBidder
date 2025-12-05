# CS2 Auction Platform - Frontend

A modern Next.js frontend for the CS2 Auction Platform.

## Tech Stack

- **Next.js 16** (App Router)
- **TypeScript**
- **Tailwind CSS 4**
- **Axios** for API calls
- **Lucide React** for icons

## Project Structure

```
frontend/
├── src/
│   ├── app/              # Next.js App Router pages
│   │   ├── api/         # API client modules
│   │   ├── login/       # Login page
│   │   ├── register/    # Registration page
│   │   ├── layout.tsx   # Root layout
│   │   └── page.tsx     # Home page
│   ├── components/      # Reusable components
│   │   └── ui/          # UI components (Button, Card, Input)
│   ├── lib/             # Utilities
│   ├── types/           # TypeScript type definitions
│   └── hooks/           # Custom React hooks
├── public/              # Static assets
└── package.json
```

## Getting Started

1. **Install dependencies:**
   ```bash
   npm install
   ```

2. **Set up environment variables:**
   ```bash
   cp .env.local.example .env.local
   # Edit .env.local with your backend API URL
   ```

3. **Run the development server:**
   ```bash
   npm run dev
   ```

4. **Open [http://localhost:3000](http://localhost:3000)** in your browser.

## Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run start` - Start production server
- `npm run lint` - Run ESLint

## API Integration

The frontend is configured to connect to the backend API. Make sure your backend is running on the URL specified in `.env.local` (default: `http://localhost:8080/api`).

## Features

- ✅ User authentication (Login/Register)
- ✅ API client with token management
- ✅ TypeScript type safety
- ✅ Responsive UI components
- ✅ Clean project structure

## Next Steps

- Add more pages (Auctions, Listings, Wallet, Dashboard)
- Implement WebSocket for real-time updates
- Add error boundaries and loading states
- Enhance UI/UX with animations and transitions
