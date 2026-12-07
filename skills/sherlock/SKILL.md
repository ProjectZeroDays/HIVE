---
name: sherlock
description: Invoke this skill for username-based social media OSINT under authorized engagement. Sherlock searches across hundreds of social media platforms for username existence and profile discovery. Requires consensus approval before active platform queries.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Sherlock - Username Social Media OSINT

Under an **authorized** engagement, use Sherlock to search across social media platforms for username existence and profile discovery.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized usernames and handles | Unauthorized usernames, private accounts |
| Platform | Public social media platforms only | Private platforms, restricted communities |
| Method | Passive profile existence checks | Account creation, interaction, messaging |

## HIVE Integration

**Agent Assignments:**
- `worker` - Sherlock platform search execution
- `planner` - Username scope and platform selection
- `scan-ingest` - Sherlock output ingestion into findings

## Consensus Workflow

1. **Propose Search** - Worker proposes Sherlock username search
2. **Scope Review** - Verify username/target is within authorized scope
3. **Byzantine Consensus** - 2/3 majority before platform queries
4. **Execute** - Queen authorizes Sherlock deployment
5. **Ingest** - scan-ingest processes social media results

## Outputs

- Social media profile existence by platform
- Username availability across platforms
- Profile URLs and handles
- Cross-platform presence mapping
