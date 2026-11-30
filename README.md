# GPoll — Live Polling

Create a poll, share one link, watch the results update for everyone watching as votes come in — no refresh.

Built for the GUVI/HCL developer internship task. Stack: **React** (frontend), **Go/Gin** (backend), **MongoDB** (durable storage), **Redis** (live counters, vote dedup, and pub/sub transport for real-time updates).

## How it works

- **Create a poll** — requires an account (email/password, JWT-based). Prevents the share link from being wide open to anyone to create/manage polls.
- **View a poll / watch live results** — public, no login needed, so a shared link works for anyone watching.
- **Vote** — requires an account too. The voter's identity is their account's user ID, which is what enforces **one vote per account per poll**.
- **Delete a poll** — the creator can permanently remove one of their own polls (and its votes) from the Dashboard.
- **Live results** — a WebSocket connection per poll, fed by a Redis Pub/Sub channel. No client-side polling; the server pushes updates the instant a vote lands.

### Vote flow (why Redis and Mongo both matter here)

1. Client submits a vote (authenticated).
2. **Redis `SADD poll:{id}:voters {user_id}`** — atomic check-and-add. If the account already voted, the vote is rejected immediately. This is the fast dedup path.
3. **Mongo insert into `votes`**, with a **unique compound index on `{poll_id, voter_id}`** — the durable backstop. Even if Redis were flushed or lost a race, the database-level constraint still makes a double vote physically impossible.
4. **Redis `HINCRBY poll:{id}:counts`** updates the live counter; Mongo's denormalized `poll.counts` is updated best-effort as a durable mirror.
5. **Redis `PUBLISH poll:{id}`** broadcasts the fresh counts; every WebSocket client subscribed to that poll gets pushed the update.

If Redis is ever cold (e.g. after a restart), `GET /results` rebuilds counts from Mongo's `votes` collection and repopulates the Redis hash — Mongo is always the source of truth; Redis is the fast path.

## Key decisions & trade-offs

- **Voting requires an account.** An earlier version used an anonymous signed cookie as the voter identity (the brief's flow — "share link → audience votes" — doesn't require login to vote). That approach also has a real cross-site cookie limitation: a `SameSite=Lax`/`None` cookie set by a backend on a different domain than the frontend (Vercel ↔ Render) isn't reliably sent back on every browser/privacy-mode combination, which can silently defeat the one-vote guarantee. Requiring an account ties the vote to a stable, server-verified identity (the JWT's user ID) instead of a cookie the browser might drop — a stronger guarantee at the cost of a login step before voting.
- **Redis as the live read path, Mongo as the durable store.** Keeps both pieces of the required stack doing real work instead of one being decorative.
- **JWT over server-side sessions** for poll-creator auth — stateless, no session store needed, short-lived token (24h).
- **Stored-XSS guard**: poll questions/options are HTML-escaped before they're ever written to the database, since they're rendered to every visitor.
- Rate limiting, generic auth error messages (no user enumeration), and CORS locked to the deployed frontend origin only.

## Project structure

```
/frontend   React (Vite) app — auth, dashboard, create-poll, poll/vote + live results page
/backend    Go (Gin) service — auth, polls, votes, Redis dedup/counters, WebSocket hub
```

## Running it locally

**Prerequisites:** Go 1.22+, Node 18+, Docker (for local Mongo/Redis) — or point at your own Mongo/Redis instances.

```bash
# 1. Start Mongo + Redis locally
docker compose up -d

# 2. Backend
cd backend
cp .env.example .env        # defaults already point at the local docker services
go run ./cmd/server

# 3. Frontend (new terminal)
cd frontend
cp .env.example .env
npm install
npm run dev
```

Open the frontend's dev URL (shown by Vite, typically `http://localhost:5173`). Sign up, create a poll, then open the poll link in a second browser/incognito window to watch votes update live in both without refreshing.

> Note: if your project folder's path contains an `&` character, Windows' `npm run <script>` can fail to resolve its bin shim. If that happens, run Vite directly: `node node_modules/vite/bin/vite.js dev`.

## Deployment

- **MongoDB**: Atlas (free M0 cluster).
- **Redis**: Upstash (free tier, real Redis protocol — required for `SADD`/`HINCRBY`/Pub-Sub).
- **Backend**: Render (Go web service, deployed via the `Dockerfile` in `backend/`). Exact dashboard steps and env vars: see [`backend/RENDER.md`](backend/RENDER.md).
- **Frontend**: Vercel.

Frontend env var (set in Vercel): `VITE_API_URL` (the deployed backend URL).

**Live link:** _TBD — added once deployed._
**Demo video:** _TBD._
