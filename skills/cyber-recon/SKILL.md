---
name: cyber-recon
description: Invoke this skill for offensive reconnaissance under authorized engagement. Maps target surface area, discovers technology stack, and identifies attack vectors through coordinated agent consensus. Requires Byzantine fault-tolerant approval before active probing.
mcps: ScopeSentry, browser
---

# Cyber Recon (offensive reconnaissance)

Under an **authorized** engagement, perform offensive reconnaissance to map the target surface area and identify attack vectors. This skill coordinates through the HIVE swarm with Byzantine consensus.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Enumerate subdomains, IP ranges, open ports, services, tech stack | SQLi/XSS/privilege-escalation/brute-force, destructive operations, data modification |
| Auth | Hook + stub/mock to bypass client-side login gate | Real credentials, OAuth, guessing passwords |
| Active | Passive recon (zero-touch) when scanners banned | Active exploitation, denial-of-service |

## HIVE Integration

**Queen Coordination:** The OpenFable Queen assigns reconnaissance tasks based on Byzantine consensus vote.

**Agent Assignments:**
- `worker` - Active reconnaissance execution
- `planner` - Reconnaissance route planning and intent generation
- `scan-ingest` - Scanner output ingestion (nmap, nuclei, httpx, ffuf)

## Consensus Workflow

1. **Propose Target** - Queen proposes reconnaissance target
2. **Byzantine Consensus** - 2/3 worker majority required to approve
3. **Assign Workers** - Queen dispatches recon workers
4. **Collect Evidence** - Workers gather target intelligence
5. **Consolidate** - Queen consolidates findings into shared memory

## Outputs

- Target surface area map
- Technology stack fingerprint
- Vulnerability candidates
- Recommended attack vectors
- Stealth assessment
