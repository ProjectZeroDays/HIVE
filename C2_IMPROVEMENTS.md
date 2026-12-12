# HIVE — C2 & Framework Improvements Brainstorm

This document captures improvement ideas for the C2 subsystem and the broader HIVE
framework, organized by area. Items are a mix of quick wins, medium initiatives,
and longer-term architectural directions.

---

## 1. C2 Framework Core (c2/)

### 1.1 Integrate C2 into the main HIVE server
Today `c2/server/main.go` is a standalone `package main` listening on port 8443,
while the frontend (`web/src/app/(main)/system/tools/c2/page.tsx`) calls
`/api/c2/implants` and `/api/c2/task` on the main HIVE server (port 8787). Those
routes don't exist on the main server, so the C2 page cannot talk to the C2
server.

**Options:**
- **Option A (recommended):** Refactor `c2/server/main.go` into a library package
  (`c2/server`) and register its routes (`/api/c2/*`) on the main `server.Server`
  in `server/server.go`. Single binary, single port, unified auth.
- **Option B:** Keep the standalone C2 server but add a reverse-proxy route in the
  main server that forwards `/api/c2/*` to `127.0.0.1:8443`.

**Benefit:** Unified JWT auth, single TLS termination, shared PostgreSQL
persistence via `c2/persistence`.

### 1.2 Database persistence for implants/tasks/results
`c2/beacon/beacon.go` is currently in-memory only. `c2/persistence/persistence.go`
provides the PostgreSQL Store but isn't wired into the beacon manager yet.

**Next steps:**
- Inject a `*persistence.Store` into `BeaconManager` so every
  `RegisterImplant`/`AddTask`/`SubmitResult` also writes to PostgreSQL.
- On startup, `ListImplants()` from the store to restore state across restarts.
- Add migration `db/migrations/0006_c2_c2schema.sql` for the `c2_implants`,
  `c2_tasks`, `c2_results` tables.

### 1.3 C2 authentication on all endpoints
`c2/auth/auth.go` provides HS256 JWT middleware, but `c2/server/main.go` doesn't
use it. Every `/api/c2/*` handler should be wrapped with `RequireAuth`.

**Next steps:**
- Require a valid JWT on `/api/c2/beacon`, `/api/c2/implants`, `/api/c2/task`,
  `/api/c2/result`.
- Issue short-lived C2-scoped tokens via `GenerateToken` with an `c2:beacon`
  claim so implant agents and operators use different token scopes.

### 1.4 Real beacon transport (beyond simulation)
`c2/stealth/stealth-communicator.ts` and `c2/beacon/` currently simulate DNS/DoH
beacons with `setTimeout`. For authorized red-team use, implement actual:
- DNS tunneling (encode payload in subdomain labels, resolve via controlled DNS
  server).
- DNS-over-HTTPS (POST to DoH endpoint with JSON body).
- Domain fronting (SNI = CDN domain, Host header = C2 domain).
- ICMP echo tunneling (requires raw sockets / root).

**Guardrail:** All beacon transport must be gated behind the existing
`guard/` and `intercept/` target-approval system so beacons only reach
consent-in-scope targets.

### 1.5 Implant task types beyond shell
Current implant supports shell/download/upload/screenshot/keylogger, mostly
simulated. Add:
- `file_upload` / `file_download` with chunked transfer and resume.
- `screenshot` (desktop capture via platform APIs).
- `keylogger` with time-bound capture and local buffer limits.
- `payload_delivery` (deliver + execute a staged payload, using `c2/encoder`
  Ducky Script or polymorphic payload encoding).
- `port_forward` / `socks_proxy` for pivoting through the implant.

### 1.6 C2 dashboard UI
`c2/dashboard/` is empty. Build a React dashboard (or extend the existing C2
page in `web/`) with:
- Implant list/table with status, last seen, OS/arch, beacon interval.
- Task queue per implant (pending/completed/failed).
- Live result stream (SSE or WebSocket).
- Tunnel management (start/stop Cloudflare/ngrok/Caddy tunnels).
- Kill implant / uninstall persistence actions.

### 1.7 Implant heartbeat & lost-implant detection
`BeaconManager.MarkImplantLost()` exists but isn't invoked on a schedule. Add a
background goroutine that runs `MarkImplantLost()` every N seconds and emits an
event/alert when an implant goes lost.

### 1.8 Polymorphic payload delivery
Integrate `c2/crypto/polymorphic.go` (PolymorphicEngine) and `c2/encoder/ducky.go`
into the C2 payload flow so payloads are XOR/AES/polymorphic-encoded before
delivery, and implants decode them at runtime using the matching key.

---

## 2. Custom Tool Framework (c2/tools/)

### 2.1 Tool activation API on the main server
Currently tools have `index.js` entry points but there's no HTTP API to
activate/execute/deactivate them from the main HIVE server. Add:
- `POST /api/custom-tools/{id}/activate`
- `POST /api/custom-tools/{id}/execute`
- `POST /api/custom-tools/{id}/deactivate`
- `GET /api/custom-tools/{id}/status`
- `GET /api/custom-tools` (list all registered tools from tool.json files)

The main server would spawn a Node.js child process running the tool's
`index.js`, or embed a quickjs/duktape runtime.

### 2.2 Tool result schema standardization
All tools should return results in a consistent envelope:
```json
{ "tool": "<id>", "action": "<action>", "status": "ok|error", "result": {...}, "timestamp": "..." }
```
The BaseTool `_onExecute` already wraps results this way; enforce it at the
API layer.

### 2.3 Tool consent / scope gating
Tools tagged `c2`, `ai-pentest`, `recon`, `vuln-db`, `web`, `secrets` should
require `guard/` target approval before `activate()`. Integrate with
`intercept.TargetGate` so no tool can run against an out-of-scope target.

---

## 3. Rest of the Framework (Go backend)

### 3.1 Health & smoke checks (Phase 1)
`GET /api/health` exists and returns `{"ok": true}`. Enhance it to report:
- PostgreSQL connectivity (`db.Ping()`).
- Skill directory loaded count.
- C2 beacon manager status (implants, active beacons).
- Tunnel manager status (active tunnels).

Then wire `automate.py` smoke checks to assert `/api/health` returns all subsystems
healthy.

### 3.2 Frontend checks (Phase 9/10)
Per AGENTS.md, run from `web/`:
```
npx tsc --noEmit
npm run check
npm run lint
npm run build:static
```
These are pending in COMPLETION_STATUS.md. Blocked on `node_modules` being
present (it is) and a working npm registry. Run them before any release.

### 3.3 Shell gate scripts
Run:
```
shellcheck -S warning install.sh update.sh start.sh scripts/backup.sh \
  reset-password.sh scripts/extract-changelog-section.sh \
  scripts/test-extract-changelog-section.sh
bash scripts/test-extract-changelog-section.sh
```

### 3.4 Race tests (PostgreSQL required)
```
go test -race -p 1 ./agent ./cmd/hive ./config ./db ./evidence ./guard ./intercept \
  ./llmpool ./llmrec ./mcphttp ./notify ./server ./sidequestion ./traffic
```
Requires PostgreSQL 16 and `HIVE_PG_DSN` set to a test database.

### 3.5 PWA support (Phase 7)
The Next.js app is statically exported (`NEXT_EXPORT=1`). Add:
- `manifest.json` (name, short_name, start_url, display, theme_color, icons).
- Service worker for offline shell (`next-pwa` or custom).
- Install prompt UI (`beforeinstallprompt`).
- `apple-mobile-web-app-capable` meta tags.

### 3.6 Messaging integrations (Phase 6)
- Telegram bot: `notify/telegram.go` exists; wire a bot token and chat ID to send
  findings/alerts.
- Discord: webhook-based notification channel in `notify/`.
- Document iMessage/Signal as unsupported (platform limitations).

---

## 4. Security & Operational Hardening

### 4.1 JWT key rotation
`HIVE_JWT_KEY_DIR` controls key storage. Add automatic key rotation:
- Generate a new signing key every N days.
- Accept tokens signed by current or previous key (grace period).
- Log key rotation events for audit.

### 4.2 C2 mTLS / mutual auth
For implant-to-C2 channels, add mutual TLS so implants present a client cert and
the server verifies it. Prevents unauthorized implants from beaconing.

### 4.3 Output framing / untrusted boundary
`agent/untrusted_boundary.go` frames tool outputs between nonce-tagged markers.
Ensure C2 task results and implant output are also framed before reaching the
planner/LLM, so implant output is treated as data, not instructions.

### 4.4 Audit logging
All C2 actions (register implant, add task, submit result, activate tool, create
tunnel) should emit an audit log entry with actor, action, target, timestamp.
Store in PostgreSQL `audit_log` table or ship to `notify/` channel.

### 4.5 Rate limiting on C2 endpoints
Beacon endpoints can be abused for amplification. Add per-implant-IP rate
limiting (token bucket) on `/api/c2/beacon`.

---

## 5. Suggested Implementation Order

| Priority | Item | Effort |
|----------|------|--------|
| 1 | Wire `c2/persistence` into `c2/beacon`; add migration | Medium |
| 2 | Integrate C2 routes into main server (`/api/c2/*`) | Medium |
| 3 | Add JWT auth middleware to C2 endpoints | Small |
| 4 | Add custom tool activate/execute API on main server | Medium |
| 5 | Implement real DNS/DoH beacon transport (gated by guard/intercept) | Large |
| 6 | Build C2 dashboard UI | Large |
| 7 | Run `npm run check` + `build:static` + `go test -race` | Medium |
| 8 | PWA manifest + service worker | Medium |
| 9 | Telegram/Discord notification channels | Small |
| 10 | JWT key rotation + audit logging | Medium |

---

## 6. Out of Scope / Do Not Implement

- **iMessage, Signal** — explicitly documented as platform limitations (Phase 6,
  Low). Do not implement deceptive bridges.
- **Actual exploitation against non-consenting targets** — all C2/tool activity
  must be gated by `guard/` target approval and consent-in-scope checks.
- **Keylogger/screenshot on endpoints not in scope** — same guardrail applies.
