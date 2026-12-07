---
name: stealth-scan
description: Invoke this skill for stealth network scanning under authorized engagement. Uses timing evasion, packet fragmentation, and decoy scanning to avoid detection. Requires consensus approval before use.
mcps: ScopeSentry
---

# Stealth Scan - Evasive Network Scanning

Under an **authorized** engagement, perform stealth network scanning using timing evasion, packet fragmentation, and decoy techniques to avoid detection by IDS/IPS systems.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized network ranges only | Unauthorized networks, critical infrastructure |
| Technique | Timing evasion, fragmentation, decoys | DoS, SYN flooding, connection exhaustion |
| Rate | Consensus-approved low-and-slow rate | High-rate scanning without approval |

## HIVE Integration

**Agent Assignments:**
- `worker` - Stealth scan execution
- `planner` - Stealth scan scope and timing planning
- `retester` - Stealth effectiveness verification

## Consensus Workflow

1. **Propose Stealth Scan** - Worker proposes stealth scan scope and techniques
2. **Risk Assessment** - Detection risk evaluation
3. **Byzantine Consensus** - 2/3 majority required
4. **Execute** - Queen authorizes stealth scan deployment
5. **Verify** - retester confirms stealth effectiveness

## Outputs

- Open ports and services
- OS fingerprinting results
- Service version detection
- Stealth scan report with evasion metrics
- Detection avoidance log
