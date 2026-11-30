# Deploying the backend to Render

MongoDB (Atlas) and Redis (Upstash) are already provisioned; this is just wiring
the Go API up as a Render Web Service using the `Dockerfile` in this folder.

## Create the Web Service

1. Render dashboard → **New +** → **Web Service** → connect this repo.
2. **Root Directory**: `backend`
3. **Runtime**: **Docker** (Render detects the `Dockerfile` automatically)
4. **Build Command**: leave blank (the Dockerfile handles the build)
5. **Start Command**: leave blank (the Dockerfile's `ENTRYPOINT` handles this)
6. **Instance Type**: Free (or whatever tier you want)

## Environment variables

Set these in the service's **Environment** tab:

| Key | Value |
|---|---|
| `MONGO_URI` | your Atlas connection string |
| `MONGO_DB_NAME` | your Atlas database name |
| `REDIS_URL` | your Upstash Redis connection string (`rediss://...`) |
| `JWT_SECRET` | a freshly generated secret — see below, do **not** reuse the local dev value |
| `FRONTEND_ORIGIN` | the deployed frontend URL (e.g. the Vercel URL) |
| `APP_ENV` | `production` |

Do **not** set `PORT` — Render injects it automatically, and the app already reads
`$PORT` via `internal/config`.

### Generating a production `JWT_SECRET`

Run one of these locally and paste the output into Render (don't commit it anywhere):

```
openssl rand -base64 48
```

or, if you don't have `openssl`:

```
node -e "console.log(require('crypto').randomBytes(48).toString('base64'))"
```

## After deploying

Render builds the Docker image and starts the container; health comes from the
service responding on `$PORT`. Once it's live, set the frontend's `VITE_API_URL`
(in Vercel) to this service's Render URL, and update `FRONTEND_ORIGIN` above if
the Vercel URL wasn't known yet when you first deployed.
