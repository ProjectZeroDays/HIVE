# AGENTS.md

This file provides guidance to WARP (warp.dev) when working with code in this repository.

## Build and development commands

HIVE is a Go backend with a statically exported Next.js frontend, not an Electron application. Use the Go version in `go.mod` (currently 1.26.10). CI uses Node 22; the API-recon runtime requires Node >=22.12.0. PostgreSQL 16 is required for the backend and database-backed tests.

Commands below run from the repository root unless stated otherwise. On Windows PowerShell, use `npm.cmd` and `npx.cmd` if execution policy blocks the `.ps1` wrappers. Bash scripts require Git Bash, WSL, or a POSIX shell.

### Local development

Install frontend dependencies:

```sh
npm --prefix web ci
```

Run these in separate terminals after configuring PostgreSQL:

```sh
go run ./cmd/hive -addr 127.0.0.1:8787 -proxy 127.0.0.1:8788
npm --prefix web run dev
```

The frontend defaults to `http://localhost:3000`; the API is on 8787 and the recording proxy on 8788. `bash dev.sh` starts both processes, but its printed frontend URL says 5173 even though the package script is plain `next dev`. `AUTOPENTEST_API` overrides the frontend's API rewrite destination.

For the complete container deployment, configure `.env` from `.env.example`, including `POSTGRES_PASSWORD`, then run `docker compose up -d --build`. Compose builds the image from this checkout. Its PostgreSQL service is container-internal; it does not publish port 5432 for a host-side `go run`.

### Build

```sh
go build ./...
npm --prefix web run build:static
bash build.sh
```

`go build ./...` checks Go compilation without embedding the UI. `build:static` produces `web/out/`. `build.sh` runs `npm ci`, exports the frontend, synchronizes it into `server/webui/dist/` with `rsync`, and compiles with `-tags embedui`. A plain Go build serves no frontend; use `next dev` separately.

Release-builder variants:

```sh
bash build.sh --target windows/amd64
bash build.sh --release --no-compress
```

The builder requires `rsync`; packaged releases also require `zip`. Outputs go under `dist/`. `HIVE_SKIP_FRONTEND=1` reuses an existing `server/webui/dist/`; `HIVE_SKIP_NPM_CI=1` skips dependency installation but still rebuilds the frontend. Release archives include the matching `start.sh`/`start.bat` guardian, which relaunches HIVE after its in-app update exits.

### Tests and static checks

The authoritative gates are in `.github/workflows/ci.yml`:

```sh
go vet ./...
go test -p 1 ./...
```

Run one package or one named test:

```sh
go test -count=1 ./llmpool
go test -count=1 ./server -run '^TestUploadSkillZstdAndChineseNames$' -v
```

Use a disposable PostgreSQL instance and explicitly set `HIVE_PG_DSN` to a test database before integration tests. Tests clean up database rows. `db.SuffixTestDatabase` appends per-package suffixes only when that environment variable is set; a config-file/default DSN does not get this isolation. The PostgreSQL role needs permission to create the suffixed databases. Keep CI's `-p 1` package serialization.

CI runs race tests against a separate base database (`hivetest_race`, rather than `hivetest`):

```sh
go test -race -p 1 ./agent ./cmd/hive ./config ./db ./evidence ./guard ./intercept ./llmpool ./llmrec ./mcphttp ./notify ./server ./sidequestion ./traffic
```

Race detection requires CGO and a C compiler even though release binaries are built with `CGO_ENABLED=0`. Some tests also require Python, symlink creation, or POSIX permission/path behavior; Windows failures in those areas are not equivalent to a dependency regression. An absent PostgreSQL instance does not reliably result in skips: configuration currently falls back to a local database.

Run frontend checks **from `web/`**, so TypeScript and Biome use that package's configuration:

```sh
npx tsc --noEmit
npm run check
npm run lint
npm run build:static
```

`check` is Biome's combined formatting/lint check; `lint` is lint-only. `check:fix` and `format` write files. There is no frontend `test` script; CI validates TypeScript and the static build. Biome excludes generated UI/calendar component directories, as configured in `web/biome.json`.

Shell gates, from the repository root:

```sh
shellcheck -S warning install.sh update.sh start.sh scripts/backup.sh reset-password.sh scripts/extract-changelog-section.sh scripts/test-extract-changelog-section.sh
bash scripts/test-extract-changelog-section.sh
```

There are two independent npm lockfiles. Audit both:

```sh
npm --prefix web audit
npm --prefix skills/api-recon/scripts audit
```

The latter package uses `puppeteer-core`, so its runtime needs an installed Chromium-compatible browser; installing that package does not install a browser.

## Runtime configuration

- `config/config.go` resolves `HIVE_CONFIG`, then an existing working-directory `config.json`, then one beside the executable. `go run` anchors runtime artifacts to the working directory rather than Go's temporary executable.
- PostgreSQL resolution is `HIVE_PG_DSN` > the config file's database section > built-in local defaults. Follow `config.PostgresDSN()` rather than the stale “no built-in default” comment in `db/db.go`. The actual CLI flags in `cmd/hive/main.go` are `-addr`, `-data`, and `-proxy`; use `HIVE_CONFIG`, not the README's undocumented `-config` flag.
- Skill-root resolution is `HIVE_SKILL_DIR` > `skill_dir` in the config file > `skills/` beside the executable. `HIVE_JWT_KEY_DIR` controls the directory for JWT/encryption keys independently of browsable runtime data.
- LLM profiles, tool bindings, prompts, and operational settings live in PostgreSQL and are managed through the UI/API. Startup loads persisted LLM configuration before environment configuration. Without a provider, the engine is idle rather than simulated.

## Architecture and cross-cutting behavior

### Backend lifecycle and agents

`cmd/hive/main.go` creates `server.Manager`, resolves runtime paths, constructs `server.Server`, and serves its handler. `server/manager.go` owns the PostgreSQL connection, shared asset store, task stores, interception service, and optional traffic recorder. `server/server.go` wires providers, agent configuration, tools, and background services; `Handler()` registers the Go HTTP API and wraps `/api/` in CORS/JWT authentication.

`server/engine.go` coordinates task-scoped goroutines, debounced planner wakeups, intent claims, cancellation, pause/resume, and settlement. `agent/planner.go` generates intents; concurrent workers in `agent/worker.go` execute individual intents and write facts/findings back. Chat/main agents share the same tool/provider infrastructure. Startup restores persisted nonterminal task runtimes, so starting against an existing database can resume real work.

The agent harness and tool interfaces are imported as `github.com/Autumn-27/norma`, but `go.mod` replaces that module with `github.com/BaaRai/Norma`. Check the replacement when investigating upstream SDK behavior.

### Storage and evidence

PostgreSQL has two related graph models: shared assets describe what exists; each task's exploration graph records goals, intents, facts, findings, and their derivation. Asset anchors connect exploration results to the shared inventory and coverage views. Keep task/exploration ownership distinct from shared asset ownership when changing queries or cleanup.

`db.Open()` applies the idempotent `db/schema.sql`, then numbered embedded migrations, then seeds built-ins. Put new DDL in a new `db/migrations/NNNN_slug.sql`; published migrations are checksum-validated and cannot be edited or inserted behind applied versions. There is no separate migration CLI.

Traffic is not stored solely in PostgreSQL: `traffic/traffic.go` maintains a separate SQLite index and content-addressed body store under the runtime data directory, with a recording MITM proxy and local CA. Findings bind to captured exchanges through the evidence flow. Transcripts and task workspaces also live on disk, so PostgreSQL-only cleanup/backup does not cover all runtime artifacts.

### Providers, tools, and control boundaries

`server/llmpool.go` and task-specific routing connect `agent/provider.go` providers to `llmpool/` retry/failover and `llmrec/` recording. Failover must happen before any streamed output reaches the caller; replaying a partially emitted turn on another provider can duplicate tool execution or corrupt conversation history.

Tool assembly spans `agent/assembly.go` and `server/assembly.go`: code defines implementations, database bindings determine availability and description/schema overrides, and filesystem skills plus MCP connections augment each agent's toolset. MCPs named by a visible skill's `mcps:` are deferred/locked until that skill is invoked. Adding a handler alone does not guarantee it is exposed to an agent.

`guard/`, `intercept/`, and `egress/` enforce scope, command/target approval, and request routing; tool-output framing in `agent/` treats target content as untrusted data. These are runtime enforcement paths, not merely prompt text. Preserve them when changing tool dispatch or provider integration.

### Frontend/backend contract

The Next.js App Router under `web/src/app/` is built for static export; `(main)` contains the client-authenticated application shell. Feature pages combine the typed client in `web/src/lib/api.ts` and domain shapes in `web/src/lib/types.ts` with the Go handlers/stores. The `@/` alias maps to `web/src/`; sidebar destinations are defined in `web/src/navigation/sidebar/sidebar-items.ts`.

Production has no Next.js server: `server/webui_embed.go` serves exported HTML/assets and the Go backend owns API/auth. New UI functionality must remain compatible with `NEXT_EXPORT=1`; server actions or runtime-only Next APIs cannot supply production backend behavior.

Normal development requests use Next's `/api` rewrite, but SSE connects directly to the Go backend on 8787 because the rewrite buffers streams. `api.ts` centralizes this in `sseUrl()`; production uses same-origin streams, with `NEXT_PUBLIC_SSE_BASE` as an override. Preserve that distinction when changing live updates.

`NEXT_PUBLIC_MOCK=1` selects the frontend's mock transport and disables the backend rewrite. Mock-rendered pages are not evidence that a Go endpoint works.
