# LivePoll — Real-time Polling Tool

A live polling application where users create polls, share links, and watch results update in real-time as votes come in — no page refresh needed.

## Tech Stack

| Layer      | Technology      |
|------------|-----------------|
| Frontend   | React (Vite)    |
| Backend    | Go (Gin)        |
| Database   | MongoDB         |
| Realtime   | Redis (Pub/Sub) |

## Architecture

```
┌─────────────┐     SSE      ┌─────────────┐
│   Browser   │ ◄──────────► │  Go Server  │
└─────────────┘              └──────┬──────┘
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
              ┌──────────┐   ┌──────────┐   ┌──────────┐
              │  MongoDB │   │  Redis   │   │  Redis   │
              │ (Polls)  │   │ (Counts) │   │ (PubSub) │
              └──────────┘   └──────────┘   └──────────┘
```

- **MongoDB** stores poll definitions (question, options, owner token)
- **Redis** stores live vote counts per option (atomic increments via `INCR`)
- **Redis Pub/Sub** broadcasts vote events to all connected SSE streams
- **SSE (Server-Sent Events)** delivers real-time updates to browsers

## Features

- ✅ Create polls with custom questions and 2–10 options
- ✅ Shareable poll links
- ✅ Real-time vote updates (no refresh needed)
- ✅ Live status indicator ("● Live" badge)
- ✅ Owner token to close polls
- ✅ Backend input validation
- ✅ Dark, polished UI
- ✅ Mobile-responsive design

## Quick Start

### Prerequisites

- Go 1.23+
- Node.js 18+
- Docker (for MongoDB & Redis)

### 1. Start Infrastructure

```bash
docker compose up -d
```

This starts MongoDB on `27017` and Redis on `6379`.

### 2. Run Backend

```bash
cd backend
go mod tidy
go run .
```

Server starts on `http://localhost:8080` (or set `PORT` env var).

### 3. Run Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend starts on `http://localhost:5173`.

### 4. Open in Browser

Navigate to `http://localhost:5173`, create a poll, and share the link!

## API Endpoints

| Method | Path                  | Description                    |
|--------|-----------------------|--------------------------------|
| POST   | `/api/polls`          | Create a new poll              |
| GET    | `/api/polls/:id`      | Get poll details               |
| POST   | `/api/polls/:id/vote` | Cast a vote                    |
| GET    | `/api/polls/:id/stream` | SSE stream for live updates  |
| POST   | `/api/polls/:id/close` | Close poll (requires token)  |
| GET    | `/health`             | Health check                   |

## Project Structure

```
/frontend
  src/
    api.js           # API + SSE helper
    App.jsx          # Router + layout
    App.css          # Styles
    pages/
      Home.jsx       # Create poll form
      PollView.jsx   # Vote + live results
/backend
  main.go            # Server entry point
  config/config.go   # Environment config
  db/mongo.go        # MongoDB connection
  models/poll.go     # Data structures
  handlers/poll.go   # HTTP handlers + SSE
  rediswrap/client.go # Redis client wrapper
docker-compose.yml   # MongoDB + Redis
README.md
```

## Key Decisions

1. **SSE over WebSocket** — simpler for one-way updates, works with standard HTTP, easier CORS handling.

2. **Redis for vote counts** — atomic `INCR` ensures no lost votes under concurrent load. Counts are read from Redis on `GET /polls/:id` to sync UI state.

3. **Owner token stored in localStorage** — the poll creator gets a secret token to close the poll. No authentication system needed for this simple use case.

4. **Vote deduplication via localStorage** — each browser marks which option it voted for to show the user's choice on reload. True deduplication would require IP tracking or user accounts.

5. **Poll stored in MongoDB, counts in Redis** — polls are permanent documents; counts are fast ephemeral counters. This separation lets Redis drive the live experience while MongoDB persists poll structure.

## Deployment

### Backend

Build and deploy the Go binary:

```bash
cd backend
go build -o server .
# Set env vars: MONGO_URI, REDIS_ADDR, PORT
./server
```

### Frontend

Build static assets:

```bash
cd frontend
npm run build
# Serve dist/ from any static host or CDN
```

Set `VITE_API_URL` to your backend URL before building.

## Testing Real-Time

1. Create a poll
2. Open the poll link in two browser tabs/windows
3. Vote in one tab — watch the other update instantly

Or via curl:

```bash
# Stream live updates
curl -N http://localhost:8080/api/polls/<poll_id>/stream

# In another terminal, cast a vote
curl -X POST http://localhost:8080/api/polls/<poll_id>/vote \
  -H "Content-Type: application/json" \
  -d '{"option_id":"<option_id>"}'
```

## Video Walkthrough

*(Record a 3–5 minute video showing: creating a poll, voting, live updates across two tabs, and discussing the toughest challenge you faced.)*

## License

MIT