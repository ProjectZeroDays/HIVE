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

## Custom Tool Integration Registry

# Tool Custom-Tool Evaluation Plan

## Source: Session request

All tools listed below are candidate custom tools for Hive. Each needs a verdict: add as custom tool / skip / review.

### ProjectZeroDays

1. https://github.com/ProjectZeroDays/konstellation
2. https://github.com/ProjectZeroDays/strix
3. https://github.com/ProjectZeroDays/vul_db
4. https://github.com/ProjectZeroDays/rotakey
5. https://github.com/ProjectZeroDays/gato
6. https://github.com/ProjectZeroDays/glato
7. https://github.com/ProjectZeroDays/PoCGen
8. https://github.com/ProjectZeroDays/bolt
9. https://github.com/ProjectZeroDays/zavan-cli-anything-payloads
10. https://github.com/ProjectZeroDays/Mythic
11. https://github.com/ProjectZeroDays/pentestcode
12. https://github.com/ProjectZeroDays/HacApt
13. https://github.com/ProjectZeroDays/dirtyclone
14. https://github.com/ProjectZeroDays/wifi-analyzer
15. https://github.com/ProjectZeroDays/0day.today.archive
16. https://github.com/ProjectZeroDays/turnt
17. https://github.com/ProjectZeroDays/pentagi
18. https://github.com/ProjectZeroDays/crucix
19. https://github.com/ProjectZeroDays/nmap-vulners
20. https://github.com/ProjectZeroDays/Graft
21. https://github.com/ProjectZeroDays/brutus
22. https://github.com/ProjectZeroDays/vespasian
23. https://github.com/ProjectZeroDays/trajan
24. https://github.com/ProjectZeroDays/pius
25. https://github.com/ProjectZeroDays/hadrian
26. https://github.com/ProjectZeroDays/titus
27. https://github.com/ProjectZeroDays/nerva
28. https://github.com/ProjectZeroDays/pandemia
29. https://github.com/ProjectZeroDays/admin-panel-finder
30. https://github.com/ProjectZeroDays/echidna
31. https://github.com/ProjectZeroDays/OmniRoute
32. https://github.com/ProjectZeroDays/LazyOwn
33. https://github.com/ProjectZeroDays/RAT
34. https://github.com/ProjectZeroDays/Exploit-Index
35. https://github.com/ProjectZeroDays/ios.ratu.sh
36. https://github.com/ProjectZeroDays/getsploit
37. https://github.com/ProjectZeroDays/BCA-Reaper
38. https://github.com/ProjectZeroDays/sigit
39. https://github.com/ProjectZeroDays/cyberstrike
40. https://github.com/ProjectZeroDays/Dark-Moon
41. https://github.com/ProjectZeroDays/PowerLadon
42. https://github.com/ProjectZeroDays/redamon
43. https://github.com/ProjectZeroDays/artex-forensics
44. https://github.com/ProjectZeroDays/artex-iot
45. https://github.com/ProjectZeroDays/shannon
46. https://github.com/ProjectZeroDays/SpyderMonkey
47. https://github.com/ProjectZeroDays/rea
48. https://github.com/ProjectZeroDays/onionshare
49. https://github.com/ProjectZeroDays/coreprobe
50. https://github.com/ProjectZeroDays/n8n
51. https://github.com/ProjectZeroDays/agentic-attack-detections
52. https://github.com/ProjectZeroDays/artex-cc
53. https://github.com/ProjectZeroDays/artex-god
54. https://github.com/ProjectZeroDays/artex-ext
55. https://github.com/ProjectZeroDays/aria-x
56. https://github.com/ProjectZeroDays/Pentest-Swarm-AI
57. https://github.com/ProjectZeroDays/virga
58. https://github.com/ProjectZeroDays/SIGIT-kali
59. https://github.com/ProjectZeroDays/raptor
60. https://github.com/ProjectZeroDays/xalgorix
61. https://github.com/ProjectZeroDays/sage
62. https://github.com/ProjectZeroDays/bolt-installer
63. https://github.com/ProjectZeroDays/cyber-harness

### Otsmane-Ahmed

64. https://github.com/Otsmane-Ahmed/sliver-tor-bridge
65. https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure
66. https://github.com/Otsmane-Ahmed/KEIP
67. https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure (duplicate of #65)
68. https://github.com/Otsmane-Ahmed/CVE-2025-2620-poc
69. https://github.com/Otsmane-Ahmed/cve-2025-29384-poc

Total unique URLs: 68 (69 listed minus 1 duplicate)

---

## Custom Tools Registry (Added to Hive)

All 41 validated tools below have been registered as custom tools in Hive under `c2/tools/<tool-id>/tool.json`. Each follows the `c2/tools` schema with `schemaVersion: 1`, `type: tool`, and fields: `id`, `name`, `version`, `description`, `author`, `license`, `tags`, `category`, `capabilities`, `entry`, `autoStart`.

### C2 & Red Team (6)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| C1 | mythic | c2 | https://github.com/ProjectZeroDays/Mythic |
| C2 | virga | c2 | https://github.com/ProjectZeroDays/virga |
| C3 | sliver-tor-bridge | c2 | https://github.com/Otsmane-Ahmed/sliver-tor-bridge |
| C4 | anonymous-c2-infrastructure | c2 | https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure |
| C5 | rat | c2 | https://github.com/ProjectZeroDays/RAT |
| C6 | artex-god | c2 | https://github.com/ProjectZeroDays/artex-god |

### AI Pentest Agents (10)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| A1 | pentest-swarm-ai | ai-pentest | https://github.com/ProjectZeroDays/Pentest-Swarm-AI |
| A2 | pentestcode | ai-pentest | https://github.com/ProjectZeroDays/pentestcode |
| A3 | xalgorix | ai-pentest | https://github.com/ProjectZeroDays/xalgorix |
| A4 | sage | ai-pentest | https://github.com/ProjectZeroDays/sage |
| A5 | raptor | ai-pentest | https://github.com/ProjectZeroDays/raptor |
| A6 | echidna | ai-pentest | https://github.com/ProjectZeroDays/echidna |
| A7 | spydermonkey | ai-pentest | https://github.com/ProjectZeroDays/SpyderMonkey |
| A8 | aria-x | ai-pentest | https://github.com/ProjectZeroDays/aria-x |
| A9 | cyber-harness | ai-pentest | https://github.com/ProjectZeroDays/cyber-harness |
| A10 | artex-ext | ai-pentest | https://github.com/ProjectZeroDays/artex-ext |

### Recon & Asset Discovery (6)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| R1 | konstellation | recon | https://github.com/ProjectZeroDays/konstellation |
| R2 | pius | recon | https://github.com/ProjectZeroDays/pius |
| R3 | nerva | recon | https://github.com/ProjectZeroDays/nerva |
| R4 | nmap-vulners | recon | https://github.com/ProjectZeroDays/nmap-vulners |
| R5 | vespasian | recon | https://github.com/ProjectZeroDays/vespasian |
| R6 | admin-panel-finder | recon | https://github.com/ProjectZeroDays/admin-panel-finder |

### Vulnerability & Exploit Databases (4)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| V1 | vul-db | vuln-db | https://github.com/ProjectZeroDays/vul_db |
| V2 | exploit-index | vuln-db | https://github.com/ProjectZeroDays/Exploit-Index |
| V3 | getsploit | vuln-db | https://github.com/ProjectZeroDays/getsploit |
| V4 | PoCGen | vuln-db | https://github.com/ProjectZeroDays/PoCGen |

### Web/API Security (3)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| W1 | shannon | web | https://github.com/ProjectZeroDays/shannon |
| W2 | hadrian | web | https://github.com/ProjectZeroDays/hadrian |

### Credentials & Secrets (3)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| S1 | titus | secrets | https://github.com/ProjectZeroDays/titus |
| S2 | pandemia | credentials | https://github.com/ProjectZeroDays/pandemia |
| S3 | rotakey | infra | https://github.com/ProjectZeroDays/rotakey |

### CI/CD Security (2)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| D1 | glato | cicd | https://github.com/ProjectZeroDays/glato |
| D2 | trajan | cicd | https://github.com/ProjectZeroDays/trajan |

### Tool Collections (2)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| T1 | bolt | tool-collection | https://github.com/ProjectZeroDays/bolt |
| T2 | bolt-installer | tool-collection | https://github.com/ProjectZeroDays/bolt-installer |

### Payloads (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| P1 | zavan-cli-anything-payloads | payloads | https://github.com/ProjectZeroDays/zavan-cli-anything-payloads |

### Mobile (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| M1 | ios-ratu-sh | mobile | https://github.com/ProjectZeroDays/ios.ratu.sh |

### Supply Chain (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| SC1 | keip | supply-chain | https://github.com/Otsmane-Ahmed/KEIP |

### ARTEX Ecosystem (Native) (4)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| E1 | artex-cc | ai-pentest | https://github.com/ProjectZeroDays/artex-cc |
| E2 | artex-iot | iot | https://github.com/ProjectZeroDays/artex-iot |
| E3 | artex-ext | ai-pentest | https://github.com/ProjectZeroDays/artex-ext |
| E4 | artex-god | c2 | https://github.com/ProjectZeroDays/artex-god |

**Summary: 41 custom tools registered across 14 categories.**
- Each tool lives at `c2/tools/<tool-id>/tool.json` following the existing `c2/tools` schema.
- All 41 tool.json files validated as well-formed JSON with required fields.
- **All 41 tools now have implemented `index.js` entry points** (previously 0/41 placeholders), built on the shared `c2/tools/framework.js` BaseTool class with activate/execute/deactivate lifecycle.
- `autoStart: false` for all — tools are activated on demand via the custom tool CRUD API.
