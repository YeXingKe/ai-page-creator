# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Layout

This is a **flat-layout monorepo** for an AI-powered page generator. Two heterogeneous apps live side by side, orchestrated from the root by a Makefile:

- `web/` — React 19 + TypeScript + Vite frontend (package manager: **pnpm**). Has its own detailed [web/CLAUDE.md](web/CLAUDE.md) — read it before working inside `web/`.
- `server/` — Go 1.25 + Gin + GORM + MySQL + Redis backend API. A Go re-implementation of the Java `ai-page-gen-backend`, built to match the contract `web/` already expects.

## Common Commands (run from repo root)

The root [Makefile](Makefile) is the unified entry point across both stacks. `make help` lists all targets.

- `make install` — install deps for both (`pnpm install` in web, `go mod download` in server)
- `make dev-web` — start Vite dev server
- `make dev-server` — start Go API (`go run .`)
- `make build` — build both (`build-web` + `build-server`)
- `make build-server` — outputs binary to `server/bin/server`
- `make test` / `make test-server` — `go test ./...`; web has no test suite yet (`npm test --if-present`)
- `make lint` — `eslint --fix` in web, `go vet ./...` in server
- `make clean` — remove `web/dist`, `server/bin`, `server/app.db`

**Note:** `make` is not installed by default on Windows here (`choco install make` or `scoop install make`). Without it, run the underlying commands directly inside each subdir.

### server/ (Go) — direct commands

- `cd server && go run .` — starts the API (reads `config.yaml`, listens on `server.port`, default `:8123`). Requires MySQL and Redis running.
- `cd server && go build ./...` — compile check
- `cd server && go test ./... -run TestName` — run a single test
- `cd server && go mod tidy` — after changing imports

### web/ — see [web/CLAUDE.md](web/CLAUDE.md)

Uses pnpm (not npm). Key scripts: `pnpm dev`, `pnpm build` (type-check + build in parallel via `npm-run-all`'s `run-p`), `pnpm lint`, `pnpm openapi2ts`.

## Architecture

### server/ — Go backend

Gin HTTP server, a Go rewrite of a Java/Spring backend (`ai-page-gen-backend`), implementing the exact contract the `web/` frontend expects. All routes are mounted under `/api` (Java context-path parity) on port `8123`.

Request flow: `main.go` wires config → MySQL (GORM) → Redis → services → handlers → router. A request passes global middleware (CORS, session) then per-route middleware (`RequireLogin` / `RequireRole` / `RateLimit`) before hitting a handler, which delegates to a service, which owns all DB and business logic.

- [server/main.go](server/main.go) — composition root: builds every dependency and injects it. This is the map of how things connect.
- [server/internal/config/](server/internal/config/) — loads `config.yaml` via `yaml.v3` (server/database/redis/ai/deploy sections). Path overridable via `CONFIG_PATH`.
- [server/internal/models/](server/internal/models/) — GORM entities (`User`/`App`/`ChatHistory`). **DB columns are camelCase** (`userAccount`, `codeGenType`) via explicit `gorm:"column:..."` tags — the DB is not snake_case. Soft-delete uses an `isDelete` flag column (`gorm.io/plugin/soft_delete`), not `deleted_at`. IDs are auto-increment bigint (kept in JS safe-integer range for the frontend).
- [server/internal/response/](server/internal/response/) — the `BaseResponse{code,data,message}` envelope, `ErrorCode` values (40100 not-logged-in, 40101 no-auth, 42900 rate-limited…), `BusinessError` (services return it, handlers translate via `HandleError`), and `JSONTime` which serializes `time.Time` as `"2006-01-02 15:04:05"` for dayjs.
- [server/internal/dto/](server/internal/dto/) — request bodies + VOs + the MyBatis-Flex-shaped `Page[T]{records,pageNumber,pageSize,totalPage,totalRow,optimizeCountQuery}`. All JSON tags are camelCase.
- [server/internal/middleware/](server/internal/middleware/) — CORS (echoes Origin, credentials on — cannot use `*`), `Session` (parses cookie → loads user into context), `RequireLogin`/`RequireRole`, and Redis fixed-window `RateLimit`.
- [server/internal/session/](server/internal/session/) — Redis-backed session store (cookie `SESSION` → user JSON), 30-day TTL, matching the Java Spring-Session model.
- [server/internal/service/](server/internal/service/) — business logic. Notable: MD5(password+salt `"mason"`) matches Java so existing accounts migrate; app list assembles VOs with a batched user lookup to avoid N+1; `ChatToGenCode` saves the user message, streams AI output over a channel, then persists the full reply + writes generated files on completion.
- [server/internal/ai/](server/internal/ai/) — **stubbed** codegen. `Service` streams sample code; `StubRouter` picks html/multi_file/vue_project by keyword; `SaveCode` parses ```` ```lang ```` blocks and writes files. Real DeepSeek (OpenAI-compatible) calls are TODO — the config key is a placeholder.
- [server/internal/handler/](server/internal/handler/) — Gin handlers. The SSE endpoint (`/app/chat/gen/code`) writes `data: {"d":"<chunk>"}` frames + a terminal `event: done`, consumed by the frontend's `EventSource`.

Config: copy `server/config.example.yaml` → `server/config.yaml` (real file is gitignored). `AutoMigrate` creates tables but **not** the database — create it manually: `CREATE DATABASE ai_page_gen;`. Requires a running MySQL and Redis.

**Not yet implemented (TODOs in code):** real LLM calls, Vue-project tool-calling agent loop + npm build, Selenium screenshots, featured-app caching.

### web/ — React frontend

Full details in [web/CLAUDE.md](web/CLAUDE.md). In short: React 19, Ant Design (zh_CN), Zustand, React Router 7, Axios. Backend types/clients are **generated** from an OpenAPI schema into `src/api/` via `pnpm openapi2ts` — prefer the generated `*Controller.ts` functions and `API.*` types over hand-written Axios calls.

## Frontend/backend contract

The Go backend is written to match the frontend contract exactly — this alignment is the core invariant of the repo, so preserve it on both sides:

- Frontend talks to `/api` (Vite proxies to `http://localhost:8123`, [web/vite.config.ts](web/vite.config.ts)); backend serves everything under `/api` on `:8123`.
- Envelope: `BaseResponse<T>` = `{ code, data, message }`, `code: 0` = success. The frontend interceptor redirects to login on `code === 40100`.
- JSON fields are camelCase; timestamps are `"YYYY-MM-DD HH:mm:ss"` strings; pagination is the `Page` shape above.
- Auth is cookie-based (`withCredentials: true`) with server-side Redis sessions.

When changing an endpoint, request shape, or field name, update **both** sides (Go handler/dto and the frontend generated client / calling code) so they stay in sync.
