---
name: nikto
description: Invoke this skill for web server vulnerability scanning under authorized engagement. Nikto scans web servers for dangerous files/CGIs, outdated server software, and other problems. Requires Byzantine consensus approval before active scanning.
mcps: ScopeSentry
---

# Nikto - Web Server Vulnerability Scanner

Under an **authorized** engagement, use Nikto to scan web servers for vulnerabilities. Nikto tests for dangerous files, outdated server software, version-specific problems, and other server misconfigurations.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized web servers and applications only | Unauthorized systems, production systems without scope |
| Scan type | Server header analysis, file probing, CGI testing | Denial-of-service, exploitation, data exfiltration |
| Intensity | Consensus-approved scan profile | Aggressive scanning without approval |

## HIVE Integration

**Agent Assignments:**
- `worker` - Nikto scan execution and result parsing
- `scan-ingest` - Nikto output ingestion into the asset graph
- `planner` - Scan scope and server targeting

## Consensus Workflow

1. **Propose Scan** - Worker proposes Nikto scan target and options
2. **Scope Review** - Verify target server is within authorized scope
3. **Byzantine Consensus** - 2/3 majority required before active scanning
4. **Execute** - Queen authorizes Nikto scan deployment
5. **Ingest** - scan-ingest processes Nikto output into findings

## Outputs

- Server version and software identification
- Dangerous files and directories
- Outdated server software detection
- CGI vulnerabilities
- Server misconfigurations
- Scan report with evidence

## Commands

```bash
# Nikto scan (consensus-approved)
nikto -h https://target.example.com -o /tmp/nikto-report -Format json

# Nikto with specific options
nikto -h https://target.example.com -C all -o /tmp/nikto-report
```
