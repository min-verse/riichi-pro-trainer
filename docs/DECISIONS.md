# Decisions

Status: accepted. Decided in step R0. No version numbers or hosting terms were checked for this document. Deploy-time terms get verified in R16.

## What the app needs from its stack
- A **rules engine** (hand decomposition, waits, yaku, fu, payments, requirements solver) that is the source of truth for every answer. It is CPU-bound, pure logic, and heavily tested.
- **Batch generation** of random hands and game states with verified answer keys.
- A **thin API**: serve content JSON, store progress (behind an interface), later add login.
- An interactive, accessible, mobile-friendly **UI** with SVG tiles, lessons, drills, and progress tracking.
- Runs in **Docker Compose** locally, deploys on **free tiers**.
- The owner wants to **learn Go**.

## Backend: Go vs Rails vs Node

### Go
Pros
- Static types and fast, compiled code suit a pure-logic engine with table-driven tests and invariant tests over thousands of generated cases (`go test` is built in).
- Goroutines fit the real parallel work here: batch generation of hands and game states, and parallel test harnesses.
- Compiles to a single small binary, so Docker images are tiny and start fast. That helps on free tiers with cold starts and small memory limits.
- Standard library covers HTTP, JSON, and testing, so little framework is needed for a thin API.
- Matches the stated goal of learning Go and standing up a Go backend.

Cons
- The owner is new to it, so early progress is slower.
- Fewer batteries than Rails (no built-in auth, ORM, or admin). Login and persistence are hand-built, though both are stubbed behind interfaces anyway.
- Error handling is verbose, and there is no sum type for things like win type or yaku results (use typed constants and small structs).
- Shares no types with the TypeScript frontend, so API types are duplicated or generated from the JSON schemas.

### Rails
Pros
- Fastest path to auth, database, migrations, and an admin screen.
- Very productive for CRUD apps, with strong conventions.

Cons
- Most of this app is not CRUD. The engine is the product, and Ruby is slower and untyped for it (though adequate for this scale).
- Heavier runtime and larger Docker image. Memory use is a concern on free tiers.
- Doesn't meet the goal of learning Go, and splits the language count (Ruby plus TypeScript) without a payoff.
- Rails' main strengths (ORM, views, auth) are things this app deliberately defers or stubs.

### Node (TypeScript)
Pros
- One language across engine, API, and UI. Types and the engine could even run in the browser.
- Large ecosystem, easy hosting, and fast iteration.

Cons
- Weak fit for CPU-heavy batch generation (single-threaded unless using worker threads), which is the one place concurrency matters.
- Doesn't meet the goal of learning Go.
- Dependency sprawl for what is a thin API, and a runtime plus `node_modules` in the image.
- Putting the engine in the browser would make answer keys client-side and harder to trust and test the same way.

### Decision: **Go**
The engine is the core of the product and Go suits it: typed, fast, easily tested, with real concurrency for batch generation. It also meets the learning goal. We accept slower early progress and hand-rolled auth and persistence. Both are optional, stubbed behind interfaces, and small.

Concurrency policy: goroutines only for batch generation and parallel test harnesses. Everything else stays sequential.

## Frontend: Next.js vs plain React

### Next.js
Pros
- Routing, layouts, code splitting, and a build pipeline come out of the box (lessons, train pages, glossary, per-user home pages are naturally routes).
- Static generation for content pages (lessons, glossary) gives fast loads and good mobile behavior, and works well with accessible, semantic HTML.
- Clear path to server-rendered pages later (login, per-user home pages).
- Large community and first-class free-tier hosting options.
- Fits the already chosen stack (TypeScript and React).

Cons
- More concepts to learn (server vs client components, rendering modes).
- More framework surface and churn than plain React. Some features can be unused weight for a mostly client-side trainer.
- Running it in Docker means a Node server (or a static export) in addition to the Go API, so two services in Compose.
- Most interactive parts (drills, tile components, progress in browser storage) must be client components regardless.

### Plain React (e.g. with Vite)
Pros
- Simplest mental model: a client-side app that talks to the Go API.
- Static output is trivial to host anywhere, and there is no Node server at runtime.
- Less framework magic.

Cons
- Routing, code splitting, head, and metadata management, and SSR/static generation must be chosen and assembled by hand.
- If login and per-user pages are added later, server rendering or a BFF means adopting a framework then, causing rework.
- Slower first load for content pages without static generation unless added manually.

### Decision: **Next.js**
Routing and static generation for the content-heavy pages, plus a straightforward path to login and per-user pages, outweigh the extra concepts. Interactive trainer pages will be client components. If the Node runtime proves unnecessary for deploy, a static export is the fallback and doesn't change the code structure.

## Consequences
- Repo layout: `riichi-pro-trainer/api/` (Go) and `riichi-pro-trainer/web/` (Next.js, TypeScript), orchestrated by Docker Compose.
- Content JSON in `data/`, validated by `shared/schemas/`. Types for the frontend may be generated from the schemas, with the exact approach decided in R10.
- Persistence sits behind an interface (browser storage by default, ephemeral JSON file in the Go container, stubs for a database and login).
- Revisit if: the Node runtime makes free-tier deploys hard (use static export), or Go slows progress enough to matter (the engine boundary is a clean HTTP/JSON interface, so it could be reconsidered).

## Deployment shape: one repo, one service or two? (R16, 2026-12-15)

The code is already a **monorepo** (one git repository: `api/`, `web/`, `data/`, `docs/`, `scripts/`). The open question is whether it should also be **one deployed service** (a single container running both the Go API and the Next.js server), or **two services** (web and API separately) built from that one repo.

### Option 1: two services, one repo (what `docker-compose.yml` and docs/RUN-AND-DEPLOY.md section 4 do)

Pros
- Each part uses the platform built for it: Next.js on a Next-native host, the Go binary in a plain Docker image. Each image is small and has one job (the API image is distroless, with no shell).
- Each can be scaled, restarted, rolled back and redeployed on its own. A web-only change does not rebuild the engine.
- Mirrors the local `docker compose up`, so what runs on a laptop is what is deployed.
- The API can later serve another client (a mobile app, a script) without the web app.

Cons
- Two things to configure, two dashboards, an `API_URL` that must be set before the web build.
- On free tiers, two cold starts can chain: the web app sleeps and so does the API (Render free: spin down after 15 idle minutes, about a minute to wake).
- Render's free allowance is 750 instance hours per workspace per month. Two services that are both awake all month would use about 1,488 hours; one would use about 744. Idle spin-down hides this for a low-traffic site, but it is a real ceiling.
- Vercel Hobby is for non-commercial use only, which restricts what the site may become.

### Option 2: one service (`Dockerfile.single`; how-to in `docs/SINGLE-SERVICE.md`)

Pros
- One thing to deploy, one URL, one set of variables, one cold start, one free instance. All of it can sit on Render alone, so the Vercel terms do not apply.
- No `API_URL` to coordinate between hosts; the API is only reachable through the web app (loopback), which also shrinks the attack surface.
- Simplest possible "run it anywhere" story: one `docker run`.

Cons
- Two processes in one container (a start script, no real supervisor). If the Go process crashes it is restarted by a loop, but the container's health only reflects the Node process.
- One resource budget: the Render free instance is 0.1 CPU and 512 MB RAM (per their compute-plans page, checked by search). Node plus Go should fit but I have not run it there.
- Cannot scale or redeploy the parts separately; every change rebuilds both. The image is larger (Node runtime plus Go binary).
- Breaks the one-process-per-container habit, and the two-service compose file would no longer match production.
- The Go API is not exposed, so nothing but the web app can call it, unless a route is added.

### Decision

- **Repository: keep the monorepo.** Content, engine, schemas, and web app change together (a rules change touches `RULES.md`, the engine, `data/`, and the lessons in one commit). Splitting repos would only add coordination.
- **Default deployment: two services from the one repo** (docs/RUN-AND-DEPLOY.md section 4), because it matches local Docker Compose and keeps the parts independent.
- **Supported alternative: one service**, built and tested locally (`Dockerfile.single`: health, home page, and `/learn` answered through one port; the API port not reachable from outside), not tested on a host. **Prefer it** if any of these become true: you want to stay on one free host, the Vercel non-commercial rule gets in the way, or two cold starts annoy learners. This is a configuration choice, not a rewrite: the code does not change.
- Revisit when: the API gets a second client, traffic needs separate scaling, or a paid plan removes the free-tier reasons above.

Sources: Render free-tier and compute-plan pages and the Vercel Hobby and fair-use pages, read by web search on 2026-12-15 (links in docs/RUN-AND-DEPLOY.md section 4). The hours arithmetic (744 and 1,488) is a 31-day month at 24 hours.
