---
name: network-scanning
description: Invoke this skill for network scanning and host discovery under authorized engagement. Discovers live hosts, open ports, and running services.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Network Scanning Skill

Under an **authorized** engagement, use network scanning to discover hosts and services.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|-------|---------|------------|
| Target | Authorized IP ranges and domains | Unauthorized networks, critical infrastructure |
| Scan type | Passive and active scanning | Denial-of-service, network disruption |
| Rate | Consensus-approved rate limits | High-frequency scanning |

## HIVE Integration

**Agent Assignments:**
- `network-engineer` - Primary network scanning agent
- `scan-ingest` - Ingest scan results

## Outputs

- Live hosts discovered
- Open ports and services
- OS fingerprinting results
- Service versions and banners
