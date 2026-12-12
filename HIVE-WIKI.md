# HIVE Server Wiki

Self-hosted LLM-driven penetration testing platform: installation, access, LLM
configuration, target setup, operations, troubleshooting.

---

## 0. Architecture at a glance

```
your PC  --(1)-->  access path  -->  hive (127.0.0.1:8787)
                                       |-- Postgres 15  (docker, hive-pg, 127.0.0.1:5432)
                                       |-- Ollama       (127.0.0.1:11434, OpenAI-compatible /v1)
                                       `--- recording proxy (127.0.0.1:8788)
```

- **hive**: release binary managed by systemd unit ` hive.service`.
  Everything binds to loopback only. It is an offensive tool; keep it that way.
- **Postgres**: docker container `hive-pg`, restart policy `unless-stopped`,
  database `hive`.
- **Ollama**: local LLM server. OpenAI-compatible REST API. No API key
  required (loopback only; hive just needs a placeholder string).
- **Access path**: three options, in order of preference:
  1. **SSH local port forward** (best, durable) — blocked until the provider
     opens TCP 22 in the security group.
  2. **cloudflared quick tunnel** (temporary, works today) — public URL,
     password is the only lock.
  3. **Alibaba Workbench / Cloud Assistant** (emergency console only — no
     port forwarding, can't reach loopback services).

| Port  | Service               | Bind                                                |
|-------|-----------------------|-----------------------------------------------------|
| 8787  | hive web UI + API     | 127.0.0.1                                           |
| 8788  | -hive recording proxy | 127.0.0.1                                           |
| 11434 | Ollama REST API       | 127.0.0.1                                           |
| 5432  | Postgres              | 127.0.0.1 (docker)                                  |
| 22    | sshd                  | 0.0.0.0   (security group currently blocks inbound) |

---

## 1. Access

### 1.1 SSH port forward (the durable fix — pending provider action)

The security group drops inbound TCP 22. The instance cannot open it from the
inside. Send this to whoever controls the firewall:

> Open inbound **TCP port 22** on instance `i-t4nbvdjok8pnmik6k0wh` 
> (`public IP`, region Singapore / ap-southeast-1), source restricted to
> **`<your-current-IP>/32`**. No other ports. No wider source range.

Then from Windows PowerShell:

```powershell
ssh -L 8787:127.0.0.1:8787 root@vps_ip
```

Browse to `http://localhost:8787`. Your IP is dynamic (ISP) — if the rule
suddenly stops working, re-check your IP (`curl ifconfig.me`) and ask for the
rule to be re-scoped. Refuse any offer of `0.0.0.0/0`.

### 1.2 cloudflared quick tunnel (temporary)

Used until 1.1 lands. Install: copy the `cloudflared` binary to
`/usr/local/bin` (already done). **Run it as a systemd unit** — plain nohup
background jobs get reaped on this host (observed: SIGTERM within ~1h):

```bash
systemd-run --unit=hive-tunnel --description="hive cloudflared quick tunnel" \
  /usr/local/bin/cloudflared tunnel --no-autoupdate --url http://127.0.0.1:8787
journalctl -u hive-tunnel --no-pager | grep -o 'https://[^ ]*trycloudflare.com' | head -1
```

- The URL is **public and random per start**. It dies with the unit. A new
  start gives a new URL.
- The hive admin password is the only protection on it. Do not share the URL.
- Stop it: `systemctl stop hive-tunnel`. Watch: `journalctl -u hive-tunnel -f`.
- Alternative for a **stable** URL later: named tunnel (needs a Cloudflare
  account + DNS zone). Optional; SSH makes it unnecessary.

### 1.3 Verifying access

```bash
curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8787/    # expect 200
systemctl status hive --no-pager | head -5
```

---

## 2. hive installation (detailed, reproducible)

Fresh box, one command: `bash init_install.sh` from the repo root (committed
in-repo). It performs sections 2.2-2.5 below end-to-end, then the tunnel,
then Ollama + model + default provider, then asks for the target. What
follows is what it does, for when you need to do it by hand.

### 2.1 Why the release binary

Building from source needs Go >= 1.26 (go.mod). Ubuntu 24.04 ships Go 1.22.
Installing a newer Go toolchain is possible, but the repo ships prebuilt
release binaries — simpler and identical:

```bash
git clone https://github.com/ProjectZeroDays/EDG-HIVE /root/hive
# take the binary matching the server arch:
cp /root/hive/dist/hive-linux-amd64/hive /root/hive/hive
chmod +x /root/hive/hive
/root/hive/hive version        # sanity check
```

### 2.2 Configuration

`/root/hive/config.json` (created at first boot, then edited):

```json
{
  "server":   { "host": "127.0.0.1", "port": 8787 },
  "proxy":    { "host": "127.0.0.1", "port": 8788 },
  "database": { "type": "postgres", "dsn": "postgres://hive:1Kn0wTh1sP@$$w0rd$uck$!@127.0.0.1:5432/hive?sslmode=disable" },
  "skills":   { "dir": "/root/hive/skills" },
  "llm":      { "dir": "/root/hive/llm_profiles" }
}
```

Notes:
- `skills.dir` was added manually after first boot (default pointed at a
  nonexistent path).
- `jwt.key` and `secret.key` are generated in `/root/hive/` on first boot.
  **Back these up** (see Part 5).
- The service is configured with `hive_CONFIG=/root/hive/config.json`.

### 2.3 Postgres container

```bash
docker run -d --name hive-pg --restart unless-stopped \
  -e POSTGRES_USER=hive -e POSTGRES_PASSWORD='1Kn0wTh1sP@$$w0rd$uck$!' \
  -e POSTGRES_DB=hive -p 127.0.0.1:5432:5432 postgres:15-alpine
docker exec hive-pg psql -U hive -d hive -c 'select 1'   # wait for ready
```

Schema migration runs automatically at hive first boot.

### 2.4 systemd unit

`/etc/systemd/system/hive.service` (full text):

```ini
[Unit]
Description=hive server
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=simple
Environment=hive_CONFIG=/root/hive/config.json
WorkingDirectory=/root/hive
ExecStart=/root/hive/hive
Restart=on-failure
RestartSec=3
ProtectHome=read-only
ReadWritePaths=/root/hive

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload
systemctl enable --now hive
journalctl -u hive -f          # watch startup
```

### 2.5 First-run setup token

Until an admin password exists, every service start prints a **one-time setup
token** into the log and invalidates the previous one:

```bash
journalctl -u hive | grep -i 'setup token'
```

Open `/setup` via your access path, paste the token, create the admin account.
After that, the token disappears.

---

## 3. LLM providers

hive needs at least one working LLM profile or every worker ends in
`model_error`. Three routes, best last:

### 3.1 Third-party relays (OpenAI-compatible) — caution

Profile example (Agnes AI — **account got flagged on first use**):

```
Format:   openai
Base URL: https://apihub.agnes-ai.com/v1
Model:    agnes-2.5-flash
```

Relays resell pooled keys and run abuse systems that frequently flag
penetration-testing content. Everything you send is read by the middleman.
Expect intermittent 403s; keep a fallback profile. (Their 403 looked like:
`"We've detected unusual activity on your account..."` with a custom error
type — that is the relay talking, not OpenAI.)

### 3.2 OpenRouter (reasonable middle ground)

```
Format:   openai
Base URL: https://openrouter.ai/api/v1
Model:    anthropic/claude-sonnet-4.5      (strong agentic tool use)
      or:  deepseek/deepseek-chat          (cheap)
API key:  sk-or-...  (openrouter.ai/keys)
```

Create in **Settings -> LLM**. Set as default or put first in a task's LLM
config chain (failover follows list order).

### 3.3 Local Ollama (private, no account to flag) — recommended here

Install:

```bash
curl -fsSL https://ollama.com/install.sh | sh      # creates ollama.service
```

If the download stalls or is throttled, fetch manually with a resumable loop
(the install URL serves `ollama-linux-amd64.tar.zst`):

```bash
URL="https://ollama.com/download/ollama-linux-amd64.tar.zst"
until curl -C - --fail --location --speed-time 120 --speed-limit 1000 "$URL" -o /root/ollama-linux-amd64.tar.zst; do sleep 20; done
tar --zstd -xf /root/ollama-linux-amd64.tar.zst -C /
systemctl enable --now ollama
```

The service binds `127.0.0.1:11434` by default. On this 7 GB box, cap the
context to keep the KV cache small:

```bash
mkdir -p /etc/systemd/system/ollama.service.d
cat > /etc/systemd/system/ollama.service.d/override.conf <<'EOF'
[Service]
Environment="OLLAMA_CONTEXT_LENGTH=8192"
Environment="OLLAMA_MAX_LOADED_MODELS=1"
EOF
systemctl daemon-reload && systemctl restart ollama
```

Download the model (HuggingFace GGUF, pulled straight by Ollama):

```bash
ollama pull hf.co/taddymason/UMBASA-gemma-4-E2B-it-ultra-uncensored-heretic-GGUF:Q4_K_M
ollama ls                                          # confirm the exact model name
curl http://127.0.0.1:11434/v1/models              # OpenAI endpoint
```

hive profile — **Settings -> LLM -> Add profile**:

```
Name:      Ollama-Gemma4-E2B
Format:    openai
Base URL:  http://127.0.0.1:11434/v1
Model:     hf.co/taddymason/UMBASA-gemma-4-E2B-it-ultra-uncensored-heretic-GGUF:Q4_K_M
API key:   ollama          <-- any non-empty string; Ollama ignores auth
Streaming: on
```

- **No API key needed.** Loopback only is the lock. hive requires a non-empty
  key field — put anything.
- Other quantizations exist in that repo (Q5_K_M, Q6_K, Q8_0, BF16). Q4_K_M at
  ~3.4 GB fits this box with room for Postgres + hive. Do not run Q8 on 7 GB.
- Expect ~5-15 tok/s on 2 vCPU. Usable for planner/worker loops; slow for long
  generations. A local model is the privacy-maximal option; a hosted strong
  model is the quality-maximal option. hive supports both at once — chain
  them per task.

Helper script (checks install, pulls model if asked, prints these settings,
optionally creates the profile via the API):

```bash
python3 hive-local-llm.py            # verify + print settings
python3 hive-local-llm.py --pull       # download model if missing
python3 hive-local-llm.py --apply      # create profile in hive (prompts password)
```

### 3.4 Switching providers after a task failed

A task whose workers all died on a provider failure shows intents as
**blocked / model_error**. Fix or add the profile first, then **redispatch**
the intent from the task view. Do not re-create the task — the blackboard,
scope and findings carry over.

---

## 4. Targets and tasks

### 4.1 Concepts

- **Task**: a goal + description + linked scope. Planner decomposes; workers
  execute intents; findings get bound to assets and traffic.
- **Scope rows**: the perimeter. Kinds: `root_domain`, `subdomain`, `ip`,
  `cidr`, `icp`, `keyword`, `company`. Assets outside scope are not explored.
  Rows are additive — declare exactly what is authorized, nothing more.
- **Company**: a reusable bundle of scope rows. Link companies to tasks when
  the same perimeter recurs.
- **Intercept rules**: per-task or global allow/block on assets. Block matches
  first; with allow rules set, non-matching assets are forbidden.
- **Approval gates**: sensitive tool calls pause for human approval
  (Settings -> Intercept).

### 4.2 Creating a task (UI)

**Tasks -> New task:**

- **Description** — the target and context, in prose. Workers read this.
  Be specific: "Target: 203.0.113.10, owned lab box, authorized test."
- **Goal** — what success means: "Enumerate exposed services, identify
  exploitable vulnerabilities, report with request/response evidence."
- **LLM config chain** — pick profiles, ordered for failover.
- Optional: linked tasks (inherits blackboards/scope, read-only), company
  scope, task intercept rules, test accounts (domain/user/pass; empty pass =
  agent generates).

After creation: **task -> Overview -> add scope row**, kind `ip` (or `cidr`),
value = the address. This is what actually fences the agents.

### 4.3 Creating a task (script)

` hive-new-target.py` — login, create task, add scope row in one shot:

```bash
python3  hive-new-target.py 203.0.113.10
python3  hive-new-target.py 203.0.113.0/24                # CIDR auto-detected
python3  hive-new-target.py 203.0.113.10 --base http://localhost:8787   # via SSH tunnel from your PC
```

It prompts for the admin password; nothing is stored. Prints the task ID and
deep link.

### 4.4 Running it

- Watch the **task detail** view: intents appear, workers claim them, facts and
  findings accumulate. Approve/deny from **Intercept -> Approvals** when gated.
- **Traffic** view shows recorded HTTP via the proxy; findings bind to it.
- Budgets: token/turn limits and per-target rate limits live in system
  settings; defaults are sane for a first run.

---

## 5. Operations

### 5.1 Logs and inspection

```bash
journalctl -u  hive -f                 # server log
journalctl -u ollama -f                # local LLM log
docker logs --tail 100 -f hive-pg     # database
# what the LLM actually returned for a failed call:
docker exec  hive-pg psql -U  hive -d  hive \
  -c "select created_at, model, status, error from llm_records order by id desc limit 20;"
docker exec  hive-pg psql -U  hive -d  hive \
  -c "select name, is_default from llm_profiles;"
```

### 5.2 Backup

```bash
# what to keep: config, keys, database
tar czf /root/ hive-backup-$(date +%F).tgz -C /root/ hive config.json jwt.key secret.key
docker exec  hive-pg pg_dump -U  hive  hive | gzip > /root/ hive-db-$(date +%F).sql.gz
```

Off-box copy: `scp` to your PC once SSH works, or `ossutil` to OSS. Losing
`jwt.key` invalidates all sessions; losing the DB loses all tasks/findings.

### 5.3 Updates

```bash
cd /root/hive && git pull
# replace the binary from dist/ for your arch, then:
systemctl restart hive
journalctl -u hive -n 30 --no-pager    # migrations run at boot; read them
```

Postgres and Ollama update independently:

```bash
docker pull postgres:15-alpine && docker stop hive-pg && docker rm hive-pg && <re-run the run command from 2.3>
curl -fsSL https://ollama.com/install.sh | sh && systemctl restart ollama
```

### 5.4 Resource picture (this box)

7 GB RAM is the constraint: Postgres ~200 MB, hive ~300 MB, Ollama with a
3.4 GB Q4 model ~3.6-4 GB, system ~1 GB. It fits — barely. Do not load a
second model or raise context beyond 8k. If OOM kills appear in
`journalctl -k`, drop to a smaller quant or close the tunnel when idle.

---

## 6. Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `Invalid setup token` | Service restarted; token rotates until admin exists | `journalctl -u hive \| grep -i 'setup token'` — always take the newest |
| Worker ends `model_error`, run dies before any tool call | LLM call failed: auth, 403, network | Check `llm_records` (5.1) for the raw provider error; fix profile; redispatch |
| 403 `...unusual activity...` + custom error type | Third-party relay flagged the account | Switch provider/relay or appeal; relays commonly flag pentest content |
| UI won't load (`connection refused`) | hive down, or you're hitting loopback without a tunnel | `systemctl status hive`; for remote, confirm tunnel (`tail /tmp/cloudflared.log`) |
| Tunnel URL changed | Quick tunnels are per-process | Read the new URL from `journalctl -u hive-tunnel`; restart prints a fresh one |
| Background job silently dies | Host reaps detached nohup processes | Use `systemd-run --unit=<name> ...` for anything long-running |
| SSH `port 22: Connection timed out` | Security group drops inbound 22 | Provider must add the rule (1.1). Not fixable from inside |
| Task produces no intents | No working default LLM profile | Settings -> LLM; verify with `POST /api/llm/test` from the UI |
| Slow local model | 2 vCPU, small RAM | Expected 5-15 tok/s; use Q4 quant, 8k context, one model loaded |
| `out of memory` in kernel log | Model + context too big | Lower quant/context; `OLLAMA_MAX_LOADED_MODELS=1` |
| `panic: $HOME is not defined` (ollama) | systemd services don't set HOME; ollama panics | Unit needs `User=root` + `Environment="HOME=/root"` (already in current units); same for any `systemd-run` ollama CLI call |
| `password not initialized` on API login | No admin yet | Finish `/setup` first (needs the token from the log) |
| DB connection errors at boot | `hive-pg` not up yet | `docker start hive-pg`; systemd unit has After=docker.service but no hard dependency — on reboot it retries |
| hive up but agents produce nothing after task start | Scope empty or intercept rules deny everything | Check scope rows on task Overview; check Intercept rules match (block wins, allow-lists are exclusive) |

---

## 7. Security notes (read twice)

1. **hive is an offensive tool.** It stays on loopback. Access paths are the
   attack surface: SSH rule scoped to your IP; tunnel treated as public.
2. **Scope discipline is on you.** Agents explore only inside declared scope —
   declare exactly what you're authorized to test. Approvals and intercept
   rules exist; leave them on.
3. **Relays read your prompts.** Targets, findings, credentials in traffic —
   all visible to a third-party LLM relay. Local Ollama avoids this entirely.
4. **The tunnel URL is a public door.** Password-only. Kill it when not in use:
   `pkill cloudflared`.
5. Backup artifacts (5.2) contain the database — findings, credentials,
   traffic. Encrypt them at rest.

---

## Appendix: file and identifier reference

| What | Where |
|---|---|
| hive binary | `/root/hive/hive` |
| hive config | `/root/hive/config.json` |
| Keys | `/root/hive/jwt.key`, `/root/hive/secret.key` |
| systemd unit | `/etc/systemd/system/hive.service` |
| DB container | `hive-pg` (`postgres:15-alpine`), db `hive`, user `hive` |
| Ollama models | `/root/.ollama/models` |
| cloudflared | `/usr/local/bin/cloudflared`, log `/tmp/cloudflared.log` |
| Helper scripts | `hive-new-target.py`, `hive-local-llm.py` (workspace) |
| Server | `i-t4nbvdjok8pnmik6k0wh`, EIP `43.106.75.221`, SG blocks inbound 22 |

API endpoints used by scripts (all require JWT except auth):

```
POST /api/auth/login          {"username":"hive","password":...} -> {"token"}
POST /api/tasks               {"description","goal",...} -> 201 {"id","exploration_id"}
POST /api/tasks/{id}/scope    {"kind":"ip|cidr|...","value":"...","reason":"..."}
GET/POST /api/llm/profiles    profile CRUD
POST /api/llm/test            profile connectivity test (UI)
```