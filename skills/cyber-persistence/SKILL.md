---
name: cyber-persistence
description: Invoke this skill for post-exploitation persistence under authorized engagement. Establishes and maintains access through consensus-approved persistence mechanisms.
mcps: ScopeSentry, browser
---

# Cyber Persistence (post-exploitation persistence)

Establish and maintain persistent access to compromised systems through HIVE-coordinated persistence agent consensus.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Persistence on authorized compromised systems only | Install backdoors on unauthorized systems |
| Mechanism | Registry keys, scheduled tasks, services | Kernel modules, bootkits, firmware modification |
| Duration | Time-limited persistence for engagement | Permanent, undetectable persistence |

## HIVE Integration

**Agent Assignments:**
- `worker` - Persistence mechanism implementation
- `planner` - Persistence architecture design

## Consensus Workflow

1. **Propose Persistence** - Worker proposes persistence mechanism
2. **Architect Review** - System impact review
3. **Byzantine Consensus** - Worker majority approval required
4. **Deploy** - Queen authorizes persistence deployment
5. **Monitor** - Workers monitor persistence health

## Outputs

- Persistence mechanism
- Health check procedure
- Rollback/removal procedure
- Stealth assessment
