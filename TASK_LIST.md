# HIVE — Master Task List

This file is the active backlog for the HIVE repository. Keep it aligned with the current repo state and do not mark a task complete unless it has been directly verified.

## How to run the automation workflow

```powershell
# Local smoke cycle
python3 automate.py --once

# Continuous verification loop
python3 automate.py --release

# Specific branch
python3 automate.py --branch fix/critical-web-dependencies --release
```

Logs are written to `automation.log`.

## Current status summary

- Foundation and invite/auth scaffolding are present.
- Setup automation exists but still needs OS-specific validation.
- Release/package tasks remain in the backlog until fully verified.
- Roadmap status should be treated as current working truth rather than a claim of completion.

## Phase 1 — Foundation and infrastructure
- [x] Repository structure and project docs are in place.
- [x] Invite-only auth flow exists in `server/invites.go`.
- [x] Invite token migration exists in `db/migrations/0005_invites.sql`.
- [ ] Automation workflow is hardened for repo-root execution and CI-style verification.
- [ ] Health and smoke checks are confirmed against a live local server.

## Phase 2 — Cross-platform Python setup
- [x] `setup.py` is present.
- [ ] OS detection and install paths need verification on Windows/macOS/Linux/Android.
- [ ] Dependency installation and configuration generation should be validated end-to-end.
- [ ] Deployment flow should be tested in both local and VPS modes.

## Phase 3 — .deb packaging
- [ ] Packaging flow and install instructions should be defined.
- [ ] Installation and bootstrap behavior should be tested on a fresh Linux system.

## Phase 4 — Remote access
- [ ] Tunnel integration should be implemented and verified.

## Phase 5 — User management and security
- [x] Invite-only access model exists.
- [ ] Team red teaming, broader access controls, and security UX remain to be implemented.
- [ ] Privacy/security hardening is a backlog item.

## Phase 6 — Messaging integrations
- [ ] Telegram and Discord bot integration remains planned.
- [ ] Unsupported channels should be documented as platform limitations rather than implemented.

## Phase 7 — PWA support
- [ ] PWA install flow remains planned.

## Phase 8 — OSINT tool integrations
- [ ] Additional OSINT wrappers and task flows remain planned.

## Phase 9 — Testing, debug, and refactor
- [ ] Smoke and regression validation should be run and logged before release.
- [ ] Refactors should be limited to the verified issue set.

## Phase 10 — Release
- [ ] Release artifacts should be created only after validation passes.

## Validation gates

The authoritative project checks are:

```bash
go vet ./...
go test -p 1 ./...
npm --prefix web run check
npm --prefix web run build:static
```

The automation script is a convenience wrapper around these checks, not the source of truth for whether a release is ready.
