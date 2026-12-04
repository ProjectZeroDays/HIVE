# Contributing to HIVE

## Before changing code

- Read `AGENTS.md`.
- Keep changes focused and open an issue for large design changes.
- Never commit credentials, real target scope, traffic captures, or evidence from unauthorized testing.

## Backend

```bash
gofmt -w <changed-go-files>
go vet ./...
go test -p 1 ./...
go build ./...
```

Database-backed tests require PostgreSQL and `HIVE_PG_DSN`. Add migrations under `db/migrations/NNNN_slug.sql`; published migrations must not be edited.

## Frontend

Run commands from `web/`:

```bash
npx tsc --noEmit
npm run check
npm run lint
npm run build:static
```

The frontend is exported statically. Do not introduce Next.js server actions or runtime-only APIs that a Go-embedded deployment cannot serve.

## Documentation

Update `README.md` and the relevant document in `docs/` when behavior or configuration changes.
