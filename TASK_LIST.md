# HIVE — Master Task List

Single source of truth for the HIVE automation + feature roadmap.
Worktree: `C:\Users\Anonymous\Desktop\HIVE` (Go backend + Next.js frontend)
Branch: `fix/critical-web-dependencies` → push to `origin/fix/critical-web-dependencies`
Remote: `https://github.com/ProjectZeroDays/HIVE.git`

---

## How to run the automation workflow

```powershell
# One full cycle (pull → smoke checks → tests → refactor → build → push)
python3 automate.py --once

# Continuous until all pass, then release
python3 automate.py --release

# Specific branch
python3 automate.py --branch fix/critical-web-dependencies --release
```

Logs go to `automation.log`. Smoke checks verify: Go vet, Go build, health endpoint, DB migration, invite endpoints.

---

## Current completion snapshot

Percentages are evidence estimates based on implemented routes, migrations, pages, stores, tests, and build state. They are not release claims.

| Phase / request group | Completion | Current evidence |
|---|---:|---|
| Foundation and infrastructure | 80% | Go backend, static frontend, PostgreSQL, CI, and LLM pool are present; smoke automation still needs verification |
| Python setup | 35% | `setup.py` exists; OS/deployment matrix is not fully verified |
| Debian package | 0% | No package layout or `.deb` build is present |
| Remote access | 15% | Install/tunnel pieces exist; public URL and tunnel workflows are not complete |
| User and security management | 50% | Invites, passkeys, auth, logs, and terms UI exist; child lifecycle controls are partial |
| Messaging integrations | 15% | In-app chat exists; Telegram/Discord bindings and offline delivery are incomplete |
| PWA | 60% | Manifest, service worker, install toast, browser notification controls, and theme PWA setup exist; platform download flows are partial |
| OSINT/attack tools | 10% | Skills and custom tools exist; no dedicated arsenal/catalog/import pipeline |
| Testing/refactor | 70% | Authoritative Go/TypeScript gates exist; the full Go suite and static frontend build pass with PostgreSQL test infrastructure |
| Release | 20% | README and branch push progress exist; cross-target release artifacts are not published |

**Master task-list checkbox completion:** 6 of 49 explicitly checked items = 12%.

---

## Phase 1: Foundation & Infrastructure (mostly complete)

- [x] 1.1 Install and authenticate GitHub CLI (`gh`) — `gh 2.106.0` installed
- [x] 1.2 Organize task list into structured automation — this file
- [ ] 1.3 Set up automated workflow with smoke checks and verification — `automate.py` (enhance verification step)
- [ ] 1.4 Verify current HIVE build is running and stable — `go build ./...` passes; confirm `/api/health`

**Definition of done:** `go build ./...` and `go vet ./...` pass; `gh auth status` shows authenticated; `automate.py --once` completes all cycles green.

---

## Phase 2: Cross-Platform Python Setup Script

- [x] 2.1 Single Python setup script — `setup.py` exists
- [ ] 2.2 Auto-detect OS (Windows, macOS, Linux, Android/Termux) — implemented in `setup.py`; test on each
- [ ] 2.3 Install missing dependencies (Go, Node, Python, PostgreSQL, Git) — implemented; verify installs
- [ ] 2.4 Configure app properly (database, JWT keys, LLM profiles) — `.env` + `config.json` generation
- [ ] 2.5 Deploy on VPS in one-shot or local machine — `--vps` flag; local default
- [ ] 2.6 Optional PWA installation in browser — PWA manifest + service worker (Phase 7)

**Definition of done:** `python3 setup.py` runs end-to-end on Windows/macOS/Linux and produces a running `hive` binary on `http://127.0.0.1:8787`.

---

## Phase 3: .deb Package (One-Click Install, Linux)

- [ ] 3.1 Create `packaging/debian/` with `DEBIAN/control`, `postinst`, `hive.service`
- [ ] 3.2 `.deb` installs dependencies (go, node, postgresql), the app, and configures it
- [ ] 3.3 `postinst` opens setup flow, prints setup token from logs, prompts DB password
- [ ] 3.4 `.deb` completes login flow and enables the service
- [ ] 3.5 Build & test `.deb` with `dpkg-deb --build` and `lintian`

**Definition of done:** `hive_amd64.deb` installs with `dpkg -i`, configures Postgres, starts the service, and prints the setup URL + token.

> Note: a `.deb` is headless; a GUI "setup window" is not native to `.deb`. The setup flow runs via the web UI at the printed URL.

---

## Phase 4: Remote Access (Cloudflare / OpenTunnel.xyz)

- [ ] 4.1 Integrate Cloudflare Tunnel (`cloudflared`) for remote access
- [ ] 4.2 Integrate OpenTunnel.xyz as alternative tunnel
- [ ] 4.3 Provide public URL for the app after tunnel setup (printed to logs / UI)

**Definition of done:** Running `setup.py --vps` (or a tunnel helper) prints a public `https://...` URL reachable from outside the LAN.

---

## Phase 5: User Management & Security

- [x] 5.1 Approved user accounts only (admin sends invites) — `server/invites.go`
- [x] 5.2 Invite tokens expire in 24 hours, one-time use — `0005_invites.sql` + `acceptInvite`
- [x] 5.3 No signup screen — all access via admin invite (`POST /api/invites/accept`)
- [ ] 5.4 Team red teaming campaign tools — campaigns/teams endpoints exist; wire invite → campaign/team
- [ ] 5.5 User-friendly controls with AI-recommended defaults — settings page exists; add AI-recommended defaults banner
- [ ] 5.6 Privacy options and security hardening — add 2FA, session expiry, audit log, password policy
- [ ] 5.7 Firewall and network monitoring for abnormal activity — in-app traffic monitoring (intercept proxy) + anomaly alerts
- [ ] 5.8 Push notifications via browser/web app — Push API + VAPID

**Definition of done:** Invite-only auth works; admin can create/revoke invites; security settings panel present; anomalies trigger browser push notifications.

---

## Phase 6: Messaging Channel Integrations

- [ ] 6.1 iMessage integration — NOT FEASIBLE as a web PWA (Apple proprietary, no public API); document limitation
- [ ] 6.2 Telegram bot integration — bot receives updates, accepts commands → server
- [ ] 6.3 Signal integration — NOT FEASIBLE (no public bot API; requires Signal CLI + phone number); document limitation
- [ ] 6.4 Discord bot integration — bot receives updates, accepts commands → server
- [ ] 6.5 Receive updates and send commands to server via all channels — webhook endpoints `/api/integrations/{telegram,discord}`

**Definition of done:** Telegram and Discord bots can send status updates to users and receive `/status`, `/tasks` commands. iMessage/Signal documented as not supported in PWA.

---

## Phase 7: PWA for All Devices

- [ ] 7.1 Convert app to full PWA — `web/public/manifest.json`, service worker, offline support
- [ ] 7.2 Toast top bar docked at top with download button — `src/components/TopInstallBar.tsx`
- [ ] 7.3 Download links for Android, iOS, Windows, macOS, Linux — PWA install + direct `.exe`/`.deb`/`.dmg` links
- [ ] 7.4 PWA install prompts per platform (`beforeinstallprompt`)

**Definition of do:** `manifest.json` served, `service-worker.js` registered, top install bar shows "Install HIVE" with per-platform links, PWA installable on Android/Windows/macOS/Linux.

---

## Phase 8: OSINT & Attack Vector Tools

- [ ] 8.1 Integrate sn1per (`gh/projectzerodays/sn1per`) — wrapper tool task
- [ ] 8.2 Integrate strikerapp (`gh/projectzerodays/strikerapp`) — wrapper tool task
- [ ] 8.3 Integrate emailosint.org — wrapper tool task
- [ ] 8.4 Integrate maltego — wrapper tool task (or export to Maltego format)
- [ ] 8.5 Integrate sherlock — wrapper tool task
- [ ] 8.6 Add additional OSINT and attack vector tools (theHarvester, Shodan, Censys, etc.)

**Definition of done:** New system tools appear under `/system/tools` and can be launched as tasks against a target; results logged as findings.

---

## Phase 9: Testing, Debug, Refactor

- [ ] 9.1 Run insanity smoke checks — `automate.py` smoke + edge-case verification
- [ ] 9.2 Verify task completion — every phase above marked done
- [ ] 9.3 Test and debug all integrations — invite, tunnel, PWA, bots, OSINT tools
- [ ] 9.4 Refactor code for maintainability — `gofmt`, `go vet`, Biome lint
- [ ] 9.5 Run `git pull` then `git push`

---

## Phase 10: Release

- [ ] 10.1 Generate new executables (all platforms) — `dist/{windows,linux,darwin}/amd64`
- [ ] 10.2 Create new GitHub release — `gh release create`
- [ ] 10.3 Publish release notes — changelog + install instructions

---

## Execution Notes

- Backend: Go 1.26.10 (`go.mod`), PostgreSQL 16, static frontend export (`web/out/` → `server/webui/dist/`)
- Frontend: Next.js App Router, `NEXT_EXPORT=1`, no server actions in production
- CI gates: `go vet ./...`, `go test -p 1 ./...`, `npx tsc --noEmit`, `npm --prefix web run check`
- Items marked "NOT FEASIBLE" are platform-native capabilities a browser PWA cannot provide; they are documented rather than faked.
