# HIVE Project Plan

Status: active development on the `fix/critical-web-dependencies` branch.

This repository is a Go backend with a statically exported Next.js frontend. The canonical validation gates are:

- `go vet ./...`
- `go test -p 1 ./...`
- `npm --prefix web run check`
- `npm --prefix web run build:static`
- `python3 automate.py --once`

## Current operating baseline

- Backend: Go 1.26.10 (`go.mod`)
- Frontend: Next.js app-router UI built for `NEXT_EXPORT=1`
- Database: PostgreSQL 16
- Runtime: `go run ./cmd/hive -addr 127.0.0.1:8787 -proxy 127.0.0.1:8788`
- Local UI: `npm --prefix web run dev`

## Delivery roadmap

### Phase 1 — Foundation and infrastructure
- [x] Repository scaffolding and project docs are in place.
- [x] Invite-only auth flow and migration scaffolding are present in `server/invites.go` and `db/migrations/0005_invites.sql`.
- [ ] Automation and smoke verification are hardened for repo-root execution and real CI-style checks.
- [ ] Runtime health validation is confirmed against the local backend.

### Phase 2 — Cross-platform setup automation
- [x] `setup.py` exists and covers basic OS detection and local setup flow.
- [ ] OS-specific verification should be exercised on each target platform.
- [ ] Dependency installation and DB bootstrapping should be validated end-to-end in CI or dev environments.

### Phase 3 — Packaging
- [ ] Debian packaging flow needs defining and validation.
- [ ] Packaging output should be built in a reproducible, testable way.

### Phase 4 — Remote access
- [ ] Tunnel helper and remote-access flow should be documented and tested.

### Phase 5 — Security and user management
- [x] Invite-based authorization is implemented.
- [ ] Red-team campaign, team wiring, policy controls, and push-security UX remain backlog items.

### Phase 6 — Messaging channel integrations
- [ ] Telegram and Discord integrations should be implemented and documented.
- [ ] iMessage and Signal limitations should remain explicit and non-deceptive.

### Phase 7 — PWA and install flow
- [ ] PWA manifest/service worker/offline behavior should be completed.
- [ ] Top-install bar and per-platform install flows should be validated.

### Phase 8 — OSINT and attack-graph tools
- [ ] OSINT tool integrations and task wrappers remain planned work.

### Phase 9 — Validation and refactor
- [ ] Full smoke tests, refactors, and regression checks must be run before release.
- [ ] Backend + frontend verification should be logged and kept in sync with the actual repo state.

### Phase 10 — Release
- [ ] Executables and release metadata should be published only after the above gates pass.

## Working rules

- Do not claim a phase is complete unless it is verified in the current repo state.
- Update `TASK_LIST.md` and this file together when the backlog changes.
- Keep automated commands repo-root aware so the workflow still works when invoked from outside the checkout.

## Reference files

- `TASK_LIST.md` — active checklist for the roadmap
- `automate.py` — smoke/verification automation entry point
- `setup.py` — setup and bootstrap automation
- `server/invites.go` — invite-only auth implementation
- `db/migrations/0005_invites.sql` — invite token schema
