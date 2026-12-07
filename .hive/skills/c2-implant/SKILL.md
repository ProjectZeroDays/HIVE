---
name: c2-implant
description: Invoke this skill for managing covert C2 communications with field implants through polymorphic encrypted channels, beacon management, and task distribution. Requires consensus approval for implant operations.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# C2 Implant - Covert Command & Control

Manages covert C2 communications with field implants through polymorphic encrypted channels, beacon management, and task distribution.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized compromised systems only | Unauthorized systems, personal devices |
| Communication | Polymorphic encrypted channels | Cleartext C2 communication |
| Beaconing | Consensus-approved intervals | High-frequency beaconing without approval |
| Commands | Authorized task types only | Destructive operations without approval |

## HIVE Integration

**Agent Assignments:**
- `c2-implant` - Primary C2 operator
- `network-evasion-c2` - Stealth communication routing
- `payload-delivery` - Payload delivery to implants

## Consensus Workflow

1. **Propose Implant Operation** - Agent proposes C2 operation
2. **Stealth Review** - Verify communication remains covert
3. **Byzantine Consensus** - 2/3 majority before implant command
4. **Execute** - Queen authorizes C2 operation
5. **Monitor** - Track beacon status and task results

## Outputs

- Implant registration and status
- Beacon check-in records
- Task distribution and results
- Communication channel health
