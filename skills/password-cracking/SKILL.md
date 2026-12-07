---
name: password-cracking
description: Invoke this skill for password hash cracking and password recovery under authorized engagement. Supports multiple hash algorithms and cracking methods.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Password Cracking Skill

Under an **authorized** engagement, use password cracking to recover passwords from hashes.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|-------|---------|------------|
| Target | Authorized password hashes only | Unauthorized hashes, personal accounts |
| Method | Dictionary, mask, rule-based attacks | Rainbow tables without authorization |
| Data | Provided hash lists only | Stolen credential databases |

## HIVE Integration

**Agent Assignments:**
- `password-cracking-agent` - Primary password cracking agent
- `retester` - Verify cracked passwords

## Outputs

- Cracked passwords
- Hash-to-password mappings
- Cracking statistics
- Success rate metrics
