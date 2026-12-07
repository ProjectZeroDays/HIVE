---
name: emailosint
description: Invoke this skill for email-based OSINT under authorized engagement. Queries emailosint.org to discover email addresses associated with domains, breaches, and public records. Requires consensus approval before querying external OSINT services.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# EmailOSINT.org - Email OSINT

Under an **authorized** engagement, use emailosint.org to discover email addresses associated with domains, data breaches, and public records.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized domains and email addresses only | Unauthorized domains, personal emails without consent |
| Data | Publicly available email records, breach data | Private credentials, passwords, session tokens |
| Rate | Consensus-approved rate limiting | High-frequency queries, DoS patterns |

## HIVE Integration

**Agent Assignments:**
- `worker` - EmailOSINT query execution and result parsing
- `planner` - OSINT scope and query planning
- `scan-ingest` - EmailOSINT output ingestion into asset graph

## Consensus Workflow

1. **Propose Query** - Worker proposes emailosint.org query target
2. **Scope Review** - Verify target domain/email is within authorized scope
3. **Byzantine Consensus** - 2/3 majority before external OSINT query
4. **Execute** - Queen authorizes emailosint.org query
5. **Ingest** - scan-ingest processes results into findings

## Outputs

- Email addresses associated with target domain
- Breach data and leak records
- Public record associations
- Domain email patterns
