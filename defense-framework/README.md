# Defense Framework

Modular defensive security framework with an **AI-driven orchestrator** that decides when and how to use each tool based on operational context, threat level, and recent alerts.

Designed for **authorized security research, defensive assessment, detection engineering, and hardening verification** on in-scope targets you own or have explicit written permission to test.

## Architecture

```
defense-framework/
├── defense.py              # CLI entry point
├── config.yaml             # Module + orchestrator configuration
├── core/
│   ├── __init__.py
│   ├── plugin_base.py      # Abstract BasePlugin + PluginManager (discovery/loading)
│   └── orchestrator.py     # AIOrchestrator — context-aware execution planner
├── modules/
│   ├── __init__.py
│   ├── vuln_scan.py        # Nikto / Nuclei vulnerability scanner wrapper
│   ├── detection_rules.py  # Sigma / YARA / Snort rule generator
│   ├── hardening.py        # SSH / firewall / web-header / file-perm checks
│   ├── log_analysis.py     # Syslog/auth.log analyzer + incident indicators
│   └── honeypot.py         # Lightweight decoy services (HTTP/SSH)
├── rules/
│   ├── sigma/              # Generated Sigma detection rules
│   ├── yara/               # Generated YARA rules
│   └── snort/              # Generated Snort/Suricata rules
├── data/                   # Runtime data
└── logs/                   # Runtime logs
```

## How the AI Decides What to Run

The `AIOrchestrator` (`core/orchestrator.py`) does **not** run every module blindly. It:

1. **Assesses context** — `routine`, `alert`, `incident`, `post_incident`, or `hardening_review`
2. **Weighs threat level** — `low`, `medium`, `high`, `critical`
3. **Considers recent alerts** — escalates log analysis and detection rules on high-severity alerts
4. **Produces an ordered execution plan** — one module per category, sorted by priority
5. **Executes** — runs modules via the `PluginManager`, collects `ModuleResult` objects

Example decision logic:
- **Critical threat + alert context** → Log analysis (priority 1), detection rules (priority 2), vulnerability scan (priority 3)
- **Routine context** → Vulnerability scan (priority 1), detection rules (priority 2), hardening (priority 3)
- **Post-incident** → Log analysis (priority 1), hardening (priority 2), vulnerability scan (priority 3)

## Installation

```bash
# Clone
git clone https://github.com/projectzerodays/hive.git
cd hive/defense-framework   # or standalone defense-framework repo

# Python 3.8+
python3 --version

# Install optional scanner binaries (the framework works without them, but they enable real scans)
# Kali / Debian:
sudo apt-get install -y nikto nuclei

# Run
python3 defense.py --help
```

## CLI Usage

### List modules
```bash
python3 defense.py list
```

### Run a single module
```bash
# Vulnerability scan (web target)
python3 defense.py run vuln_scan --target http://127.0.0.1:3000

# Hardening assessment (report-only, no changes)
python3 defense.py run hardening --target localhost --param apply_fixes=false

# Generate detection rules
python3 defense.py run detection_rules

# Analyze logs
python3 defense.py run log_analysis --log-paths /var/log/auth.log --lookback-hours 24

# Start honeypot decoys
python3 defense.py run honeypot --bind-address 127.0.0.1
```

### AI Orchestrator (decides for you)
```bash
# Routine assessment
python3 defense.py orchestrate --context routine --target http://127.0.0.1:3000

# Active alert — escalates log analysis + detection rules
python3 defense.py orchestrate --context alert --threat-level high

# Dry run — show what would run without executing
python3 defense.py orchestrate --context incident --dry-run

# Export plan to JSON
python3 defense.py orchestrate --context routine --export plan.json
```

### Module lifecycle
```bash
python3 defense.py module vuln_scan enable
python3 defense.py module hardening disable
```

### View last results
```bash
python3 defense.py report
```

## Example Output

### Orchestration plan (dry-run)
```json
{
  "context": "alert",
  "target": "http://127.0.0.1:3000",
  "threat_level": "high",
  "decisions": [
    {
      "module_name": "log_analysis",
      "category": "log_analysis",
      "priority": 1,
      "reason": "Correlate logs for indicators of compromise and anomalous behavior; elevated threat level: high"
    },
    {
      "module_name": "detection_rules",
      "category": "detection_rules",
      "priority": 2,
      "reason": "Ensure detection coverage for known attack patterns"
    }
  ]
}
```

### Hardening result
```json
{
  "summary": {
    "total": 8,
    "high": 2,
    "medium": 2,
    "low": 4
  },
  "findings": [
    {
      "check": "ssh_PermitRootLogin",
      "severity": "high",
      "detail": "PermitRootLogin is 'yes', recommended 'no'. Root login over SSH should be disabled",
      "remediation": "Set PermitRootLogin no in /etc/ssh/sshd_config"
    }
  ]
}
```

## Safety Boundaries

- **`apply_fixes` defaults to `false`** — the hardening module only reports, never changes your system unless you explicitly opt in.
- **Scan only targets you own or have written authorization to test.** The framework does not include targeting, credential stuffing, exploitation, or C2 capabilities.
- All network modules default to `127.0.0.1` or `localhost` unless you specify a target.

## Proven Operation: iSH / AOK-Workstation

This framework was developed and verified on **Kali GNU/Linux 2026.3 (AOK-Workstation)**, an iOS-compatible Linux guest environment (iSH-like userspace). The following was proven:

### Verified on this host
| Check | Result |
|-------|--------|
| Python 3 interpreter | `python3` present, v3.x |
| `nikto` installed | `apt-get install -y nikto` → `Nikto 2.6.1` |
| All 5 modules load | `pm.load_all()` → OK for vuln_scan, detection_rules, hardening, log_analysis, honeypot |
| Module health checks | All return healthy |
| Orchestrator dry-run | Produces prioritized 5-module plan |
| Hardening run | Returns structured findings (SSH, firewall, headers, file perms) |
| Detection rules run | Generates Sigma + YARA + Snort rules |
| Nikto against local Hive (:8787) | Completed in ~10s, reported missing security headers (HSTS, CSP, permissions-policy, referrer-policy) |

### iSH-specific notes
- iSH runs an Alpine-like userspace; install dependencies with `apk add nikto` (community repo) or use the Python-only fallback paths.
- The framework requires no compilation and only needs Python 3 + standard library (`subprocess`, `json`, `socket`, `threading`, `urllib`).
- Honeypot modules bind to `127.0.0.1` by default — safe to run inside iSH without exposing decoys to the network.
- Log analysis targets `/var/log/auth.log`, `/var/log/syslog`, `/var/log/messages` — paths may vary by iSH/Alpine version; override with `--log-paths`.

### AOK-Workstation (this environment)
- Confirmed running as `root` on `kali` with `sysvinit` (not systemd).
- `service postgresql start` used for DB-dependent workflows (Hive backend).
- `ss`, `curl`, `wget`, `python3`, `git`, `make`, `gcc` all present.
- Cloudflare quick tunnel (`cloudflared --protocol http2`) used to expose local services because QUIC/ECN is blocked in this sandbox.

## Configuration (`config.yaml`)

```yaml
modules:
  vulnerability_scanner:
    enabled: true
    target: http://127.0.0.1:3000
  hardening:
    apply_fixes: false   # safety: report only
  honeypot:
    bind_address: 127.0.0.1   # localhost-only by default

ai_orchestrator:
  default_context: routine
  default_threat_level: medium
```

## License

MIT License. See LICENSE in the parent repository.

## Disclaimer

This tool is for **defensive security assessment on systems you own or are explicitly authorized to test**. Unauthorized scanning or testing of third-party systems may violate law and the terms of service of the target. The authors are not responsible for misuse.
