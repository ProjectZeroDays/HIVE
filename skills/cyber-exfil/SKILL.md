---
name: cyber-exfil
description: Invoke this skill for data exfiltration under authorized engagement. Coordinates stealth data extraction through consensus-approved channels with integrity verification.
mcps: ScopeSentry, browser
---

# Cyber Exfil (data exfiltration)

Stealth data exfiltration through HIVE consensus-coordinated extraction channels.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Exfiltrate from authorized compromised systems only | Exfiltrate from unauthorized systems |
| Data | Engagement-relevant data only | Personal data, credentials, secrets |
| Channel | Consensus-approved exfiltration channels | Unapproved external upload |

## HIVE Integration

**Agent Assignments:**
- `worker` - Exfiltration channel deployment and execution
- `planner` - Exfiltration channel design

## Consensus Workflow

1. **Propose Exfil** - Worker proposes exfiltration target and method
2. **Risk Review** - Detection risk assessment
3. **Byzantine Consensus** - 2/3 majority for exfiltration approval
4. **Execute** - Queen authorizes data extraction
5. **Verify** - Integrity verification of exfiltrated data

## Outputs

- Exfiltration channel configuration
- Data packaging format
- Transfer verification
- Stealth assessment
- Chain of custody
