# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Layout

This is a **flat-layout monorepo** for an AI-powered page generator. Two heterogeneous apps live side by side, orchestrated from the root by a Makefile:

- `web/` — React 19 + TypeScript + Vite frontend (package manager: **pnpm**). Has its own detailed [web/CLAUDE.md](web/CLAUDE.md) — read it before working inside `web/`.
- `server/` — Go 1.25 + GORM + MySQL backend API.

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

- `cd server && go run .` — starts the API (reads `config.yaml`, listens on `server.port`, default `:8080`)
- `cd server && go build ./...` — compile check
- `cd server && go test ./... -run TestName` — run a single test
- `cd server && go mod tidy` — after changing imports

### web/ — see [web/CLAUDE.md](web/CLAUDE.md)

Uses pnpm (not npm). Key scripts: `pnpm dev`, `pnpm build` (type-check + build in parallel via `npm-run-all`'s `run-p`), `pnpm lint`, `pnpm openapi2ts`.

## Architecture

### server/ — Go backend

Standard-library HTTP server (`net/http` with Go 1.22+ method-based routing like `"GET /api/pages"`), no web framework.

- [server/main.go](server/main.go) — entry point: loads config → connects DB → registers routes on a `http.ServeMux`. Route handlers are closures that take `*gorm.DB`.
- [server/internal/config/config.go](server/internal/config/config.go) — loads `config.yaml` via `yaml.v3`; `DatabaseConfig.DSN()` builds the MySQL DSN string. Config path overridable via `CONFIG_PATH` env var.
- [server/internal/database/database.go](server/internal/database/database.go) — `Connect(dsn)` opens MySQL via GORM and runs `AutoMigrate` for all models.
- [server/internal/models/](server/internal/models/) — GORM models (embed `gorm.Model`). Register new models in `database.Connect`'s `AutoMigrate` call.

Config: copy `server/config.example.yaml` → `server/config.yaml` (the real file is gitignored, contains DB password). `AutoMigrate` creates tables but **not** the database — create it manually: `CREATE DATABASE ai_page_creator;`

### web/ — React frontend

Migrated from an external project. Full details in [web/CLAUDE.md](web/CLAUDE.md). In short: React 19, Ant Design (zh_CN), Zustand, React Router 7, Axios. Backend types/clients are **generated** from an OpenAPI schema into `src/api/` via `pnpm openapi2ts` — never hand-write raw Axios calls, use the generated `*Controller.ts` functions and `API.*` types.

## Critical: frontend/backend are NOT yet aligned

The `web/` app was migrated from a project whose backend is a **Java/Spring-style** API, and it still targets that contract:

- Vite proxies `/api` → `http://localhost:8123` ([web/vite.config.ts](web/vite.config.ts)), and `openapi2ts` reads the schema from `http://localhost:8123/api/v3/api-docs`.
- The frontend expects endpoints like `/app/add`, `/app/deploy`, `/app/chat/gen/code`, `/user/login`, following the `BaseResponse<T>` envelope (`{ code, data, message }`, `code: 0` = success).

The current Go `server/` listens on `:8080` and implements only `/health` and `/api/pages` — it does **not** implement the contract the frontend expects. When wiring the two together you must either (a) build out the Go server to match the frontend's OpenAPI contract and align ports, or (b) point the frontend at whatever backend actually serves that API. Do not assume `go run .` alone makes the frontend functional.
