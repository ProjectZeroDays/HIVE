---
name: wapiti
description: Invoke this skill for black-box web application vulnerability scanning under authorized engagement. Wapiti performs injection (SQLi, XSS, XXE, command injection), file inclusion, and weak authentication detection by crawling the target and injecting payloads. Requires Byzantine consensus approval before active scanning.
mcps: ScopeSentry
---

# Wapiti - Web Application Vulnerability Scanner

Under an **authorized** engagement, use Wapiti to perform black-box vulnerability scanning of web applications. Wapiti crawls the target application and injects payloads to detect injection flaws, file inclusions, and authentication weaknesses.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized web applications and APIs only | Unauthorized systems, production systems without explicit scope |
| Scan type | Passive crawling + active payload injection | Denial-of-service, credential stuffing, brute-force |
| Intensity | Consensus-approved scan profile (low/medium/high) | Aggressive scanning without approval |

## HIVE Integration

**Agent Assignments:**
- `worker` - Wapiti scan execution and result parsing
- `scan-ingest` - Wapiti output ingestion into the asset graph
- `planner` - Scan scope and intensity planning

## Consensus Workflow

1. **Propose Scan** - Worker proposes Wapiti scan target and profile
2. **Scope Review** - Verify target is within authorized scope
3. **Byzantine Consensus** - 2/3 majority required before active scanning
4. **Execute** - Queen authorizes Wapiti scan deployment
5. **Ingest** - scan-ingest processes Wapiti output into findings

## Outputs

- Vulnerability findings with CVSS scores
- Injection points and payloads
- Weak authentication endpoints
- File inclusion vulnerabilities
- Scan report with evidence

## Commands

```bash
# Wapiti scan (consensus-approved)
wapiti -u https://target.example.com -o /tmp/wapiti-report -f json

# Wapiti with specific modules
wapiti -u https://target.example.com -m xss,sqli,xxe -o /tmp/wapiti-report
```
