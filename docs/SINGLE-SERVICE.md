# Running web and API as one service

Why you might want this, and why it is not the default: `docs/DECISIONS.md`, section "Deployment shape".

The repo stays one monorepo either way. This only changes what is deployed: **one container** that runs the Next.js server (public) and the Go API (loopback only).

## How it works

`Dockerfile.single` (in `riichi-pro-trainer/`) builds both parts and starts them with a tiny script:

```
browser --> Next.js server on $PORT (public) --/api/* rewrite--> Go API on 127.0.0.1:8080 (inside the container only)
```

- The Go API is started with `PORT=8080` in a restart loop; Node is started last with the host's `$PORT` (default 3000) and is the container's main process.
- `API_URL` is `http://127.0.0.1:8080`. Next.js reads it **at build time** for the `/api/*` forwarding, and at run time for server-rendered pages; the file sets both.
- Content (`data/`) is copied into the image at `/data` (`DATA_DIR=/data`).
- The API port is not published, so the engine is reachable only through the web app. Direct `/api/...` calls still work, because the web app forwards them.

## Run it locally

From `riichi-pro-trainer/`:

```
docker build -f Dockerfile.single -t riichi-single .
docker run --rm -p 3000:3000 -e PROGRESS_STORE=memory riichi-single
```

Open <http://localhost:3000>. Checked on 2026-12-15: `/api/health` returned `status: ok` with 33 lessons, 271 questions, and 120 glossary terms; `/` and `/learn` returned 200; port 8080 from the host did not answer.

Use `PROGRESS_STORE=off` for browser-only storage, or `DATABASE_URL` and a database store after following `docs/PERSISTENCE.md`.

## Deploy it on Render alone (free)

1. Put the repo on GitHub (RUN-AND-DEPLOY step A) and sign in to Render with it.
2. **New > Web Service**, pick the repository, runtime **Docker**, instance type **Free**.
3. Build context folder `riichi-pro-trainer`; Dockerfile `riichi-pro-trainer/Dockerfile.single` (or `Dockerfile.single` if the context is that folder). Render's setting names may differ from this; match the two values. I could not confirm the dashboard fields.
4. Variables: `PROGRESS_STORE` = `off`. Do **not** set `PORT` (Render supplies it; the start script uses it for Node and fixes the API at 8080).
5. Health check path: `/api/health`.
6. Create it, then open `https://<name>.onrender.com`.
7. Domain: add the domain in Render's Settings > Custom Domains and follow the DNS records it shows (RUN-AND-DEPLOY step E, replacing the Vercel records). Whether custom domains work on a free instance was not confirmed in my search.

Free-instance facts (Render's pages, via search, 2026-12-15): spins down after 15 idle minutes and wakes in about a minute; 0.1 CPU and 512 MB RAM; local files are lost on spin-down; 750 instance hours per workspace per month. I did not run this image on Render, so memory use under that limit is untested.

## Trade-offs to remember

- A crash in the Go process is retried every second but is invisible to the host's health check, which only sees the Node side (`/api/health` is forwarded to Go, so a stuck API shows as an unhealthy check, but a crash loop is not reported).
- Changing anything rebuilds both parts.
- `docker-compose.yml` still describes the two-service layout; keep using it for development.
