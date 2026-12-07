<div align="center">

  <p align="center">
  <img src="/web/public/logo.png" alt="Hive Logo" width="200" height=200">
</p>

──────────▼──────────


<p align="center">
  <img src="/web/public/hive-README.png" alt="Hive Logo" width="600">
</p>

---

**Hive turns high-level security objectives into verifiable offensive testing with full receipts. Instead of running static checklists, Hive decomposes goals into intents, coordinates multi-worker tool execution, and records reasoning and target state across linked exploration and asset graphs. Built as a single Go binary with an embedded Next.js UI and PostgreSQL 16 backing, it pairs autonomous execution with scope enforcement, human intercept approvals, traffic-bound evidence, and multi-provider LLM failover.**

----

[![Release](https://img.shields.io/github/v/release/ProjectZeroDays/EDG-Hive?label=release&color=6b34db)](https://github.com/ProjectZeroDays/EDG-Hive/releases)
[![License](https://img.shields.io/github/license/ProjectZeroDays/EDG-Hive?color=6b34db)](LICENSE)
[![CI](https://github.com/ProjectZeroDays/EDG-Hive/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ProjectZeroDays/EDG-Hive/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/ProjectZeroDays/EDG-Hive?color=6b34db)](go.mod)
[![Platform](https://img.shields.io/badge/platform-linux%20%7C%20windows%20%7C%20macos-6b34db)](https://github.com/ProjectZeroDays/EDG-Hive/releases)
[![Security](https://img.shields.io/badge/security-AGPL--3.0%20%2B%20scope%20gates-6b34db)](SECURITY.md)
[![Maintained](https://img.shields.io/badge/maintained-yes-6b34db)](https://github.com/ProjectZeroDays/EDG-Hive/commits/main)

<a href="#quick-start">Quick Start</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#installation">Installation</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#api-documentation">API</a> ·
  <a href="#security-considerations">Security</a> ·
  <a href="#troubleshooting">Troubleshooting</a> ·
  <a href="https://github.com/ProjectZeroDays/EDG-HIVE/wiki/HIVE">Wiki</a> 
</div>

---

## Table of Contents
-
- [Executive Summary](#executive-summary)
- [Features](#features)
- [Architecture](#architecture)
- [Repository Structure](#repository-structure)
- [Quick Start](#quick-start)
- [Installation](#installation)
- [Dependencies](#dependencies)
- [Configuration](#configuration)
- [Usage](#usage)
- [CLI Reference](#cli-reference)
- [API Documentation](#api-documentation)
- [Reporting](#reporting)
- [Logging](#logging)
- [Security Considerations](#security-considerations)
- [Troubleshooting](#troubleshooting)
- [FAQ](#faq)
- [Glossary](#glossary)
- [Project Statistics](#project-statistics)
- [Performance Notes](#performance-notes)
- [Roadmap](#roadmap--future-updates)
- [Contributing](#contributing-guidelines)
- [Code of Conduct](#code-of-conduct)
- [Support](#support)
- [Author](#author)
- [License](#license)
- [Acknowledgments](#acknowledgments)
- [Disclaimer](#disclaimer)

---

## Executive Summary

Hive is a self-hosted, LLM-driven penetration testing platform. It is not a chat wrapper around a scanner: a **planner** decomposes an engagement goal into intents, **workers** execute those intents with real tools, and results are written back into **two linked graphs** — one describing what is known about the target, one describing what has been tried and what it proved. Every finding can carry the captured HTTP request/response that justifies it, and every autonomous action passes through scope rules, approval gates, and budgets.

- **Language:** Go (backend, single static binary) · TypeScript / Next.js (embedded frontend)
- **Database:** PostgreSQL 16
- **Models:** bring your own — Anthropic, any OpenAI-compatible endpoint, or a local Ollama
- **Deployment:** one binary + one database container; Docker Compose optional
- **License:** AGPL-3.0

---

## Features

- **Closed-loop autonomy.** Goal decomposition → intent dispatch → worker execution → write-back. The loop advances until the goal is proven or budgets are exhausted.
- **Dual-graph knowledge model.** A shared asset graph (what exists) and a per-task exploration graph (what was tried, what it produced, why), linked by anchors that power asset coverage.
- **Evidence-bound findings.** A recording MITM proxy and a browser extension capture real traffic; findings, evidence quotes, and retests stay tied to the exact request/response.
- **Autonomy with brakes.** Human-in-the-loop approvals, argv-prefix interception rules, scope/deny gates, token and turn budgets, a target noise governor, and prompt-injection framing on untrusted tool output.
- **Skills system.** Bundle instructions, references, and helper scripts per capability; the planner loads them when their description matches the task.
- **Model-agnostic LLM pool.** Priority-ordered failover chain across providers, per-profile breakers, rate limits, and usage accounting.
- **Full audit trail.** Every LLM call, tool invocation, and planning round is recorded and reviewable in the UI.

<details>
<summary>Feature deep-dive (click to expand)</summary>

| Area | Capabilities |
|---|---|
| Planning | Multi-round planning with quiet-mode edge suppression, heartbeat supervision, goal-metric judgment |
| Workers | Multi-worker execution, intent claims with TTL heartbeats, steer/kill mid-flight, retry and rerun |
| Evidence | Traffic recording proxy, per-finding evidence binding, retest workflow, evidence quotes |
| Control | Intercept approvals (single/batch), target gate, noise governor, run budgets |
| Extensibility | Custom tools, MCP servers, task templates, notification channels, skills upload |
| Operations | Systemd deployment, structured logs, LLM health tracking, coverage ledger |

</details>

---

## Architecture

```text
               ┌────────────────────────────────────────┐
               │               Operator                 │
               │  Web UI (Next.js, embedded in binary)  │
               └───────────────────┬────────────────────┘
                                   │ HTTPS / JWT
             ┌─────────────────────▼─────────────────────┐
             │              Hive (Go binary)             │
             │                                           │
             │  ┌─────────┐   ┌────────┐  ┌───────────┐  │
             │  │ Planner │─▶│ Engine │─▶│  Workers  │  │
             |  └────┬────┘   └───┬────┘  └─────┬─────┘  │
             │       │            │             │        │
             │  Exploration    LLM pool     Tools/MCP    │
             │     graph      (failover)     agents      │
             └────────┬─────────────────────────┬────────┘
                      │                         │
          ┌───────────▼──────────┐  ┌───────────▼──────────┐
          │     PostgreSQL 16    │  │ Targets (authorized) │
          │  assets · findings · │  │ MITM proxy :8788     │
          │  traffic · activity  │  │ browser extension    │
          └──────────────────────┘  └──────────────────────┘
```

- **Planner.** One per active task. Receives triggers (worker done, finding, heartbeat), judges goal metrics, and spawns/steers/kills intents.
- **Workers.** Claim intents, run real tools (and MCP-served tools), and write facts/findings back to the graphs.
- **Dual graphs.** `goal / intent / fact / finding / hint` nodes with `spawns / derived_from / yields / proves` lineage, anchored to the shared `root_domain → subdomain → ip → service → app → endpoint` asset graph.
- **Interception.** Risky tool invocations pause at the intercept gate pending operator approval (single or batch).
- **Traffic evidence.** A recording proxy captures full request/response pairs; findings bind to traffic by ID.

---

## Repository Structure

```text
hive/
├── cmd/hive/            # application entrypoint
├── server/               # HTTP API, engine, planner, workers, intercept, LLM pool
├── agent/                # agent runtime, prompts, tool dispatch
├── skills/               # bundled skill packs (SKILL.md format)
├── web/                  # Next.js frontend (exported & embedded at build time)
├── db/                   # migrations, store layer
├── intercept/            # interception & approval engine
├── traffic/              # recording MITM proxy
├── llmpool/              # provider failover, breakers, usage accounting
├── extension/            # browser extension for traffic capture
├── docs/                 # design and technology notes
├── scripts/              # operational helpers
├── install.sh            # guided installer (all-Docker or local build)
├── init_install.sh       # one-shot Ubuntu/Debian bootstrap
├── init_install.ps1      # one-shot Windows bootstrap
├── build.sh              # cross-platform release builder (embeds frontend)
├── docker-compose.yml    # reference deployment (PostgreSQL + app)
└── config.example.json   # database + skill_dir configuration template
```

---

## Quick Start

### Option A: Interactive setup (recommended)

```bash
git clone https://github.com/ProjectZeroDays/HIVE.git
cd HIVE
python3 setup.py
```

The wizard asks whether to use **local PostgreSQL** or **Supabase**, collects any needed credentials, writes `.env`, and starts the HIVE server.

Open **http://localhost:8787**. On first visit, `/setup` asks for the one-time setup token printed at startup:

```bash
grep "Setup token" /tmp/hive.log  # or wherever the server logs to
```

### Option B: Docker Compose

```bash
git clone https://github.com/ProjectZeroDays/EDG-Hive.git && cd HIVE
cp .env.example .env            # set POSTGRES_PASSWORD (and optionally an LLM key)
docker compose up -d --build    # builds from this checkout, starts PostgreSQL
```

> There is no prebuilt image to pull; the image is always built from your checkout.

---

## Installation

<details open>
<summary><strong>Interactive setup wizard (setup.py)</strong></summary>

```bash
cd HIVE
python3 setup.py
```

Prompts you to choose:
- **Local PostgreSQL** — host, port, user, password, database name (auto-creates the database on first start).
- **Supabase** — project URL, database password, optional anon/service-role keys, and optional Supabase Auth (GoTrue) web login so users authenticate via Supabase and HIVE data is retained in Supabase.

Writes `.env` and launches `dist/hive-linux-amd64/hive` against the chosen database.

</details>

<details>
<summary><strong>Docker Compose (recommended)</strong></summary>

```bash
git clone https://github.com/ProjectZeroDays/EDG-Hive.git && cd HIVE
cp .env.example .env
docker compose up -d --build
```

</details>

<details>
<summary><strong>Install script (all-Docker or local build)</strong></summary>

```bash
./install.sh
```

Detects Docker, offers an all-Docker deployment or a local build-and-run path, and installs a systemd unit on Linux.

</details>

<details>
<summary><strong>One-shot bootstrap (Ubuntu/Debian, as root)</strong></summary>

```bash
curl -fsSL https://raw.githubusercontent.com/ProjectZeroDays/EDG-Hive/main/init_install.sh | bash
```

Performs: dependency install → clone/build + systemd unit → PostgreSQL container → optional Cloudflare quick tunnel → admin setup → optional local Ollama → engagement target creation. PowerShell equivalent: `init_install.ps1`.

</details>

<details>
<summary><strong>From source</strong></summary>

```bash
cd web && npm ci && npm run build:static
rsync -a --delete web/out/ server/webui/dist/
GOTOOLCHAIN=auto ./build.sh --target linux/amd64   # produces dist/hive-linux-amd64/hive
```

The release binary embeds the exported frontend (`-tags embedui`); the result is a single self-contained executable.

> **Note:** `npm run build:static` requires a working Turbopack/Next.js build. In environments where the frontend cannot be compiled, provide a minimal `server/webui/dist/index.html` so the `-tags embedui` build still compiles (the API remains fully functional; a placeholder UI is served).

</details>

<details>
<summary><strong>Install .deb package (Linux)</strong></summary>

```bash
# Download and install .deb package
wget https://github.com/ProjectZeroDays/HIVE/releases/download/v1.0.0/openfable_1.0.0_amd64.deb
sudo dpkg -i openfable_1.0.0_amd64.deb
sudo apt-get install -f  # Fix any dependency issues

# Run setup
hive setup
```

</details>

<details>
<summary><strong>One-line install (curl)</strong></summary>

```bash
curl -fsSL https://raw.githubusercontent.com/ProjectZeroDays/HIVE/main/install.sh | sudo bash
```
</details>

---

## Dependencies

| Component | Requirement | Notes |
|---|---|---|
| Go | 1.26+ | backend build (install from go.dev if your distro's Go is older) |
| Node.js + npm | 24 LTS recommended | frontend build (`npm run build:static`) |
| PostgreSQL | 16+ (15 works locally) | required at runtime; auto-creates the `hive` database |
| Docker / Compose | any recent release | optional, only for the compose deployment |
| LLM provider | Anthropic, OpenAI-compatible, or Ollama | user-supplied; set in `.env` or via System → LLM in the UI |
| OS | Linux, Windows, macOS | amd64/arm64 |

## Configuration

HIVE reads `.env` (created by `setup.py` or copied from `.env.example`) and `config.json` (override with `HIVE_CONFIG`). Environment variables take precedence.

| Variable | Purpose |
|---|---|
| `HIVE_PG_DSN` | Full PostgreSQL connection string (required). Example: `postgresql://hive:hive@127.0.0.1:5432/hive?sslmode=disable` |
| `HIVE_BIND_ADDR` | Address the UI binds on (`127.0.0.1` keeps it host-local; `0.0.0.0` exposes on LAN) |
| `HIVE_SECRET_KEY` | 32-byte base64/hex key for at-rest secret encryption (auto-generated if unset) |
| `SUPABASE_URL` / `SUPABASE_ANON_KEY` / `SUPABASE_SERVICE_ROLE_KEY` | Supabase project credentials (used only when targeting Supabase) |
| `HIVE_AUTH_PROVIDER` | `supabase` enables Supabase Auth web login + data retention in Supabase; `local` uses HIVE accounts |
| `ANTHROPIC_API_KEY` / `OPENAI_API_KEY` | LLM provider keys (engine is idle until one is configured) |
| `HIVE_LLM_PROVIDER` / `HIVE_LLM_MODEL` / `HIVE_LLM_BASE_URL` | LLM profile defaults |
| `HIVE_KEEP_ALIVE` | `1` to install a cron job that runs `hive keepalive` every 5 minutes (keeps instance awake). Also togglable in System → Settings. |
| `HIVE_CLOUDFLARE_TUNNEL` | `1` to start `cloudflared tunnel --url http://127.0.0.1:8787` alongside HIVE and print a trycloudflare.com URL for browser access. |

LLM profiles (provider, model, base URL, keys, rate limits, failover priority) can also be created under **System → LLM** in the UI and are stored in PostgreSQL. A one-time setup token gates the first-run admin account; it is printed once at startup.

## Keep-alive cron

HIVE includes a **keep-alive toggle** under **System → Settings**. When enabled:
- A cron job is installed at `/etc/cron.d/hive-keepalive` running `hive keepalive` every 5 minutes.
- The keepalive check verifies the HIVE server process is running and restarts it if needed.
- Can also be enabled via `HIVE_KEEP_ALIVE=1` in `.env`.

## Cloudflare Tunnel

HIVE can be exposed to the public internet via Cloudflare Tunnel:
- Enable `HIVE_CLOUDFLARE_TUNNEL=1` in `.env`, or answer "yes" during `python3 setup.py`.
- The tunnel runs `cloudflared tunnel --url http://127.0.0.1:8787` and prints a `trycloudflare.com` URL.
- Open that URL in your browser to access HIVE remotely.

> Account-less trycloudflare tunnels have no uptime guarantee. For production, create a named tunnel with a Cloudflare account and a stable DNS record.

**Database defaults.** With no `HIVE_PG_DSN` and no `database` section in the config file, the app connects to the built-in default `postgres://hive:hive@127.0.0.1:5432/hive?sslmode=disable`. Set `HIVE_PG_DSN` or a `database` section to opt out of the defaults.

---

## Usage

1. **Log in** at `http://localhost:8787` with the admin account created during setup.
2. **Add an LLM provider** under System → LLM (test the profile before saving).
3. **Create a task**: name it, set the goal, define scope (domains/IPs/CIDRs/URLs).
4. **Approve or auto-rule** intercepts as workers propose risky actions.
5. **Review**: exploration graph, findings with evidence, coverage graph, retests.
6. **Report**: export findings for the deliverable.

---

### HIVE Swarm Coordination (Queen-Led Byzantine Consensus)

HIVE includes a queen-led hierarchical swarm with Byzantine fault-tolerant consensus, configured in `.hive/`:

| File | Purpose |
|---|---|
| `.hive/config.json` | HIVE topology (hierarchical-mesh), consensus (byzantine), auto-ship enabled |
| `.hive/config/tor-dnsrypt.json` | Tor + DNSrypt + DoH + DNSSEC anonymity config |
| `.hive/queen/queen.json` | Queen configuration with agent assignments |
| `.hive/consensus/consensus.json` | Byzantine consensus settings |
| `.hive/memory/memory.json` | SQLite collective memory |
| `.hive/agents/registry.json` | 30-agent registry |
| `.hive/skills/registry.json` | 40-skill registry |
| Root launcher: `./hive-swarm` | `init`, `spawn`, `spawn-cyber`, `status` |

**Agents** (30, auto-ship enabled):
- `main-agent` — Human-interface orchestrator (queen-interface)
- `planner` — Event-driven LLM planner, sole intent generator
- `worker` — LLM work agent, claims one intent at a time
- `retester` — Vulnerability retest agent
- `provider` — LLM provider configuration
- `scan-ingest` — Scanner output ingestion (nmap, nuclei, httpx, ffuf)
- `tool-catalog` — Built-in tools catalog
- `goals-decomposer` — Goal decomposition prompt template
- `capture-run` — Agent turn capture and activity recording
- `wrapup` — Settlement prompts for terminated agents
- `rea-reverse` — REA binary reverse-engineering agent
- `rea-static` — REA static analysis agent
- `rea-deobfuscate` — REA deobfuscation agent
- `ruflo` — Ruflo agent harness (MCP bridge, swarm plugin, AgentDB memory, plugin marketplace)
- `network-evasion` — Network identity change, stealth, anonymity (MAC spoofing, hostname rotation, proxy chaining)
- `network-evasion-c2` — C2 network evasion (identity change, stealth, anonymity)
- `network-manager` — Unified tunneling (Tailscale, Opentunnel, Cloudflare Tunnel, ngrok) with incompatibility prevention
- `hf-model-search` — HuggingFace abliterated LLM search (GGUF/MLX, hardware/OS compatibility)
- `ml-engine` — Continual AI training and improvement
- `ollama-provider` — Local LLM execution via Ollama/llama.cpp
- `sandbox-agent` — Isolated file testing and malware analysis
- `emailosint-agent` — Email OSINT via emailosint.org (domain email discovery, breach data)
- `maltego-agent` — Link analysis & entity relationship mapping (Maltego transforms)
- `sherlock-agent` — Username social media OSINT (profile discovery across platforms)
- `shodan-agent` — Internet device discovery via Shodan API
- `c2-implant` — Covert C2 communications & implant management
- `payload-delivery` — Polymorphic payload delivery & distribution
- `exploit-builder` — Custom exploit creation
- `exploit-db-sourcing` — Multi-source CVE & exploit research agent
- `ducky-encoder` — Hak5/O.MG Ducky Script encoder

**Network Anonymity** (Tor + DNSrypt + DoH + DNSSEC):
- Tor SOCKS proxy (port 9050) with safe logging and client-only mode
- DNSrypt DNS encryption (port 5300) with no-logs policy and DNSSEC validation
- DNS-over-HTTPS reverse proxy (port 5053) with upstream HTTPS
- Zero-logging policy enforced
- DNS leak protection, WebRTC disable, IPv6 disable, force proxy DNS

**Offensive Cyber Skills** (6, consensus-required):
- `cyber-recon` — Offensive reconnaissance
- `cyber-exploit` — Exploit generation & delivery
- `cyber-persistence` — Post-exploitation persistence
- `cyber-c2` — Command & Control
- `cyber-pivot` — Lateral movement
- `cyber-exfil` — Data exfiltration

**Web Application Scanning Skills** (2, consensus-required):
- `wapiti` — Black-box web application vulnerability scanner
- `nikto` — Web server vulnerability scanner

**Stealth & OSINT Skills** (5, consensus-required):
- `dnsrecon` — DNS reconnaissance
- `theharvester` — OSINT gathering
- `stealth-scan` — Evasive network scanning
- `traffic-obfuscator` — Network traffic obfuscation
- `shodan` — Internet device discovery

**OSINT Skills** (5, consensus-required for exploitation, not for searching):
- `emailosint` — Email OSINT via emailosint.org (domain email discovery, breach data, public records)
- `maltego` — Link analysis & entity relationship mapping (domains, IPs, people, organizations)
- `sherlock` — Username social media OSINT (profile discovery across hundreds of platforms)
- `shodan-io` — Internet device discovery via Shodan API
- `exploit-db-sourcing` — Multi-source CVE & exploit research (CVE MITRE, NVD, Exploit-DB, OSV, GitHub Advisories, SecurityFocus, Packet Storm, CVE Details)

**Exploit Database Sources** (8, read-only, no consensus required for searching):
- `cve-mitre` — Official CVE dictionary (cve.mitre.org)
- `nvd-nist` — U.S. National Vulnerability Database (nvd.nist.gov)
- `exploit-db` — Offensive Security Exploit Database (exploit-db.com)
- `osv-dev` — Open Source Vulnerability database (osv.dev)
- `github-advisories` — GitHub Security Advisories
- `securityfocus` — SecurityFocus vulnerability database
- `packetstorm` — Packet Storm Security database
- `cvedetails` — CVE Details aggregator

**Network & Anonymity Skills** (4, consensus-required):
- `tor-dnsrypt` — Tor + DNSrypt + DoH + DNSSEC anonymity
- `onionshare` — Anonymous file sharing via Tor onion services
- `network-manager` — Unified tunneling (Tailscale, Opentunnel, Cloudflare Tunnel, ngrok)
- `network-evasion` — Identity change, stealth, anonymity

**AI & Analysis Skills** (4, consensus-required):
- `ml-engine` — Continual AI training and improvement
- `sandbox` — Isolated file testing and malware analysis
- `hf-model-search` — HuggingFace abliterated LLM search (GGUF/MLX)
- `ollama-integration` — Local LLM execution via Ollama/llama.cpp

**Existing Skills** (10):
- `api-recon`, `api-security`, `bbot-recon`, `codeaudit`, `edr-bypass-re`, `patch-diff`, `php2shell`, `playwright-cli`, `rea`, `scopesentry`

All cyber, anonymity, and OSINT skills require Byzantine fault-tolerant consensus (2/3 worker majority) before execution. They coordinate through the HIVE swarm with the queen assigning tasks based on consensus votes.

**Network Manager** prevents incompatible tunnel provider selection:
- Tailscale ↔ Cloudflare Tunnel: INCOMPATIBLE (port 443 conflicts)
- Opentunnel.xyz ↔ ngrok: INCOMPATIBLE (HTTP tunnel conflicts)
- AI decision engine recommends optimal settings based on host OS, hardware, and anonymity requirements

**Root launcher:**

```bash
./hive-swarm init                                    # Initialize HIVE swarm
./hive-swarm spawn "Assess target.example.com"       # Spawn a swarm with objective
./hive-swarm spawn-cyber "target.example.com"        # Spawn offensive cyber swarm
./hive-swarm status                                  # Check HIVE status
```

---

## Operation Modes

HIVE supports four operation modes that control stealth, speed, and aggressiveness. Mode changes require Byzantine consensus (2/3 worker majority).

| Mode | Name | Description | Best For |
|------|------|-------------|----------|
| `slow` | Quiet/Stealth | Max stealth, 3600s beacon, 3 proxy chains, TOR + DNSrypt | Long-term operations, high-security targets |
| `medium` | Quick/Careful | Balanced speed/stealth, 600s beacon, 2 proxy chains | Standard engagements, general assessments |
| `fast` | Visible/Efficient | Rapid execution, visible presence, 120s beacon | Time-sensitive engagements, low-security targets |
| `aggressive` | Visible/Obvious | Maximum speed, full visibility, 30s beacon, stealth disabled | Red team exercises, CTF competitions |

**Default mode:** `medium`

**Mode switching:** Requires Byzantine consensus. Aggressive mode requires explicit confirmation.

**Configure in:** `.hive/config.json` → `operationModes` section, or via `./hive-swarm setup`

---

## Windows Plugin Directory

HIVE includes a Windows plugin directory at:

```
C:\Users\Project Zero\plugins\
```

| Subdirectory | Purpose |
|-------------|---------|
| `agents/` | Agent manifest files (JSON) |
| `skills/` | Skill definitions (SKILL.md) |
| `config/` | Plugin configuration (plugin-manifest.json, operation-modes.json) |
| `modes/` | Operation mode configs (slow.json, medium.json, fast.json, aggressive.json) |
| `scripts/` | PowerShell setup and helper scripts |
| `logs/` | Plugin log files |

**Setup script:** `C:\Users\Project Zero\plugins\scripts\hive-setup.ps1`

Run the setup script from PowerShell:
```powershell
# Run first-time setup
& "C:\Users\Project Zero\plugins\scripts\hive-setup.ps1"

# Or with specific options
& "C:\Users\Project Zero\plugins\scripts\hive-setup.ps1" -SkipBuild -SkipTailscale -SkipProviderKeys
```

---

## CLI Reference

Hive ships as a single binary; day-to-day operation is via the UI and API.

```bash
hive                      # start server (config from HIVE_CONFIG or ./config.json)
hive -config /path/config.json   # explicit config path
```

| Surface | Command / path |
|---|---|
| Service (systemd) | `systemctl status hive` |
| Reset admin password | `./reset-password.sh` |
| Update | `./update.sh` |
| Build release | `./build.sh [--release]` |
| First-time setup | `./hive setup` (interactive TUI) |
| Configure HIVE | `./hive config` |
| Manage AI providers | `./hive providers` |
| Network tunnels | `./hive network` (Tailscale, Cloudflare, ngrok, Opentunnel) |
| Database config | `./hive database` (Supabase or local SQLite) |
| Cron jobs | `./hive cron` (keepalive, schedules) |
| Keepalive check | `./hive keepalive` |
| HIVE status | `./hive status` |
| Windows setup | `C:\Users\Project Zero\plugins\scripts\hive-setup.ps1` |

---

## Operation Mode CLI

```bash
# Switch operation mode (requires consensus)
./hive network --mode slow          # Stealth mode
./hive network --mode medium        # Balanced mode (default)
./hive network --mode fast          # Rapid execution mode
./hive network --mode aggressive    # Maximum speed mode
```

---

## API Documentation

REST API served under `/api` (JWT bearer auth; `/api/auth/*` and `/api/health` are public).

<details>
<summary><strong>Representative endpoints</strong></summary>

| Group | Endpoints |
|---|---|
| Auth | `POST /api/auth/login` · `POST /api/auth/init` · `GET /api/auth/status` |
| System | `GET /api/health` · `GET/PATCH /api/settings` |
| Tasks | `GET/POST /api/tasks` · `GET /api/tasks/{id}` · `POST /api/tasks/{id}/chat` · `POST /api/tasks/{id}/intents/{iid}` · `GET /api/tasks/{id}/lessons` |
| Agents | `GET/POST /api/agents` · `GET/PUT /api/agents/planner/prompt` |
| LLM | `GET /api/llm/profiles` · `POST /api/llm/profiles` · `POST /api/llm/test` · `GET /api/llm/models` |
| Companies & scope | `GET/POST /api/companies` · `GET /api/companies/{id}/scope` |
| Exploration | `GET /api/exploration/findings/{id}/traffic` · `POST /api/exploration/findings/{id}/deepen` |
| Intercept | `GET /api/intercept/pending` · `POST /api/intercept/pending/batch-decide` · `GET /api/intercept/history` |
| Traffic | `GET /api/traffic` · `POST /api/traffic/ingest` |
| Tools & MCP | `GET /api/tools` · `POST /api/tools/custom` · `GET/POST /api/mcp` |
| Skills | `POST /api/skills/upload` |
| Notifications | `GET/POST /api/notify/channels` |
| Task templates | `GET/POST /api/task-templates` |

**Example — authenticate:**

```bash
curl -s -X POST http://localhost:8787/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"***"}'
```

```json
{ "token": "eyJhbGciOi...", "user": { "username": "admin", "role": "admin" } }
```

**Example — create a task:**

```bash
curl -s -X POST http://localhost:8787/api/tasks \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"External pentest — ACME","goal":"Map and test the external attack surface","scope":["acme.example","192.0.2.0/24"]}'
```

</details>

---

## Reporting

Findings accumulate per task with severity, evidence bindings, and retest state. The UI provides:

- Findings list with filters and detail pages (evidence quotes, linked traffic)
- Coverage graph per asset (tested vs. untouched)
- Exploration graph for reasoning lineage
- Activity/audit log for every planning round and tool call

Export via the API (`/api/tasks/{id}/outcome`, findings endpoints) for inclusion in client deliverables.

---

## Logging

- Backend: structured logs to stdout/journald (`journalctl -u hive -f`).
- LLM records: every call logged with tokens, latency, and profile (UI: System → LLM records).
- Traffic: full request/response pairs recorded by the proxy, reviewable per finding.

---

## Security Considerations

Hive is an offensive tool. Treat deployment accordingly.

- **Authorization only.** Use exclusively against systems you own or are explicitly authorized to test. See [Disclaimer](#disclaimer).
- **Bind locally.** Default deployment listens on loopback; put it behind authenticated reverse proxy/tunnel for remote access.
- **Setup token** is single-use and printed once; protect startup logs.
- **Secrets** live in PostgreSQL and config files — restrict file permissions, rotate LLM keys, never commit `.env`.
- **Intercept gates** and scope/deny rules are your safety rails; review defaults before unattended runs.
- **Untrusted output framing:** tool output is delimited and framed to reduce prompt-injection risk from target content.
- Vulnerability reporting: see [SECURITY.md](SECURITY.md).

---

## Troubleshooting

<details>
<summary><strong>Startup</strong></summary>

| Symptom | Cause | Fix |
|---|---|---|
| `Frontend is not embedded in this binary` | binary built without `-tags embedui` | rebuild via `./build.sh` |
| `connection refused` on 8787 | service not running / wrong bind | `systemctl status hive`; check `OLLAMA_HOST`-style env and config |
| Setup token not shown | logs rotated | restart once to print a fresh token |

</details>

<details>
<summary><strong>Database</strong></summary>

| Symptom | Fix |
|---|---|
| `database ... does not exist` | create role/db or point `HIVE_PG_DSN` at a valid DSN |
| migrations fail after downgrade | restore from backup; downgrade is not supported |

</details>

<details>
<summary><strong>LLM pool</strong></summary>

| Symptom | Fix |
|---|---|
| All profiles unavailable | check `llm_profiles` rows, API keys, base URLs; test via System → LLM |
| Ollama 404 model not found | use the exact model name from `ollama list` |
| `exceeds the available context size` | raise `OLLAMA_CONTEXT_LENGTH` or use a larger-context model |
| Breaker keeps tripping | delete tripped rows in `llm_profile_health` after fixing the root cause |

</details>

<details>
<summary><strong>Workers / planning</strong></summary>

| Symptom | Fix |
|---|---|
| Task stuck in `created` | normal while rounds run; check activity feed and planner logs |
| Round takes very long | local small models on CPU are slow; prefer GPU or cloud provider |
| Intercept queue grows | review pending approvals; add auto-rules where appropriate |

</details>

---

## FAQ

<details>
<summary><strong>Is Hive a scanner?</strong></summary>
No. Scanners execute fixed checks; Hive plans against a goal, chooses tools, and keeps an auditable reasoning trail bound to evidence.

</details>

<details>
<summary><strong>Which LLMs are supported?</strong></summary>
Anthropic, any OpenAI-compatible endpoint (including OpenRouter), and local Ollama. Profiles form a priority failover chain.

</details>

<details>
<summary><strong>Does it run on Windows?</strong></summary>
Yes — release archives include Windows binaries, and `init_install.ps1` bootstraps a native install. Linux is the primary target.

</details>

<details>
<summary><strong>Where does my data live?</strong></summary>
Entirely in your PostgreSQL instance and on-disk config. No telemetry, no cloud dependency.

</details>

---

## Glossary

| Term | Meaning |
|---|---|
| **Goal** | The engagement objective a task must prove |
| **Intent** | A planned unit of work toward a goal |
| **Fact** | An observation written back by a worker |
| **Finding** | A security-relevant conclusion, evidence-bound |
| **Exploration graph** | Per-task lineage of goals, intents, facts, findings |
| **Asset graph** | Shared model of target entities and relationships |
| **Anchor** | Link between exploration nodes and assets |
| **Intercept** | Operator approval gate for risky actions |
| **Coverage** | Which assets were exercised by which intents |
| **Skill** | Bundled capability (instructions + helpers) loaded by the planner |
| **LLM pool** | Failover chain of provider profiles |
| **Quiet mode** | Suppression of redundant planning edges while work is in flight |

---

## Project Statistics

| Metric | Value |
|---|---|
| Backend | Go (single embedded-binary deployment) |
| Frontend | Next.js / TypeScript |
| Database tables | 60+ (assets, findings, traffic, activity, …) |
| API surface | 20+ resource groups under `/api` |
| Bundled skills | api-recon, api-security, bbot-recon, codeaudit, edr-bypass-re, patch-diff, php2shell, playwright-cli, rea, scopesentry, + community packs |
| Platforms | linux/amd64 · linux/arm64 · windows/amd64 · darwin |

---

## Performance Notes

- **Planner rounds** cost one LLM call each; local 7B-class models on CPU can take tens of minutes for large prompts — use GPU or a cloud profile for latency-sensitive work.
- **Workers** parallelize across intents; per-task budgets and the noise governor prevent target overload.
- **Traffic recording** is bounded by disk; prune old captures on long engagements.
- **PostgreSQL** is the bottleneck at scale; give it fast disks and keep `llm_records`/`traffic` retention policies.

---

## Roadmap / Future Updates

- Additional provider formats and streaming improvements
- Richer report generation and client-ready exports
- Expanded skill marketplace and versioning
- Enhanced multi-target campaign orchestration
- Performance work on large exploration graphs

Track progress via [GitHub issues](https://github.com/ProjectZeroDays/EDG-Hive/issues) and [releases](https://github.com/ProjectZeroDays/EDG-Hive/releases).

---

## Contributing Guidelines

1. Fork and branch from `main`.
2. Keep changes focused; open an issue first for large design shifts.
3. Backend: `gofmt`, keep the embed build working (`./build.sh`).
4. Frontend: `npm run check` (Biome) before committing.
5. Update docs and this README with behavior changes.
6. Never commit secrets, real targets, or captured traffic.

---

## Code of Conduct

Be professional, specific, and respectful. Security work attracts strong opinions; critique ideas and evidence, not people. Harassment and disclosure of others' confidential data are grounds for removal.

---

## Support

- Issues: [github.com/ProjectZeroDays/EDG-Hive/issues](https://github.com/ProjectZeroDays/EDG-Hive/issues)
- Security issues: see [SECURITY.md](SECURITY.md) (do not open public issues)
- Documentation: [docs/](docs)

---

## Author

**ProjectZeroDays**

---

## License

Distributed under the [GNU AGPL v3.0](LICENSE). Commercial licensing inquiries: contact the author.

---

## Acknowledgments

- The llama.cpp and Ollama communities for local inference
- The MITM proxy and browser-extension ecosystems
- Contributors and early testers

---

## Disclaimer

Hive is provided for **authorized security testing only**. Running it against systems without explicit written authorization is illegal in most jurisdictions and may result in criminal penalties. The authors accept no liability for misuse. You are solely responsible for complying with all applicable laws and engagement rules of scope. If you are unsure whether a target is in scope, do not test it.

---

<div align="center">
  
<p align="center">
  <img src="/web/public/hive-README.png" alt="Hive Logo" width="600">
</p>

---

</div>


[hive](https://github.com/ProjectZeroDays/EDG-HIVE/blob/master/web/public/hive-README.png)
