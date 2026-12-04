# Troubleshooting

## The UI is unavailable

1. Check the backend:
   ```bash
   systemctl status hive
   journalctl -u hive -f
   ```
2. Confirm the API and UI are listening on `127.0.0.1:8787`.
3. Rebuild with the embedded frontend:
   ```bash
   bash build.sh
   ```

## PostgreSQL is unreachable

- Set `HIVE_PG_DSN` to a complete PostgreSQL connection string.
- Otherwise, copy `config.example.json` to `config.json` and configure `database.host`, `database.port`, `database.user`, `database.password`, and `database.dbname`.
- The built-in development default is `postgres://hive:hive@127.0.0.1:5432/hive?sslmode=disable`.
- Rotate the default password when HIVE prompts for it.

## Setup token is missing

Restart the process once and read the startup output. The setup token is printed once and is not the login password. If logs are rotated, restart once to print a fresh token.

## An LLM profile is unavailable

- Verify the provider API key or local Ollama URL.
- Test the profile under **System → LLM**.
- For Ollama, run `ollama list` and use the exact model name.
- If a breaker remains tripped, correct the provider configuration and reset/retry the profile in the UI.

## The frontend cannot reach the backend

- Development API: `127.0.0.1:8787`
- Development UI: `127.0.0.1:3000`
- Set `NEXT_PUBLIC_SSE_BASE` if the UI and SSE endpoint are served from different origins.
- Set `AUTOPENTEST_API` if the Next.js development rewrite should use a backend other than `127.0.0.1:8787`.

## A task is stuck

- Verify PostgreSQL, provider health, and worker/planer logs.
- Open the task activity and session views for the failed intent.
- Inspect the intercept queue for pending approval.
- Pause the task before changing scope or credentials.

## Release build is missing the UI

Use `bash build.sh` or `go build -tags embedui ./...`. A plain Go build does not embed `server/webui/dist`.
