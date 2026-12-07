---
name: traffic-obfuscator
description: Invoke this skill for network traffic obfuscation under authorized engagement. Uses tunneling, protocol mimicry, and traffic padding to hide reconnaissance and exploitation traffic from network monitoring. Requires consensus approval before deployment.
mcps: ScopeSentry
---

# Traffic Obfuscator - Network Traffic Evasion

Under an **authorized** engagement, use traffic obfuscation techniques to hide HIVE reconnaissance and exploitation traffic from network monitoring and IDS/IPS systems.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized C2 and exfiltration channels only | Unauthorized systems, data exfiltration from unauthorized sources |
| Technique | Protocol mimicry, traffic padding, tunneling | Encryption of unrelated traffic, man-in-the-middle attacks |
| Duration | Engagement-limited obfuscation | Persistent tunneling without authorization |

## HIVE Integration

**Agent Assignments:**
- `worker` - Traffic obfuscation setup and maintenance
- `planner` - Obfuscation architecture design
- `retester` - Obfuscation effectiveness verification

## Consensus Workflow

1. **Propose Obfuscation** - Worker proposes obfuscation technique and channel
2. **Risk Review** - Detection risk and stealth assessment
3. **Byzantine Consensus** - 2/3 majority required
4. **Deploy** - Queen authorizes traffic obfuscation deployment
5. **Verify** - retester confirms obfuscation effectiveness

## Outputs

- Obfuscated channel configuration
- Traffic padding settings
- Protocol mimicry rules
- Tunnel endpoints and credentials
- Detection avoidance log
