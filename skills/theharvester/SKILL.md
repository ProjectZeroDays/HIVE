---
name: theharvester
description: Invoke this skill for OSINT and open-source intelligence gathering under authorized engagement. theHarvester gathers emails, subdomains, hosts, employee names, and public information from public sources. Requires consensus approval before use.
mcps: ScopeSentry
---

# theHarvester - OSINT Gathering

Under an **authorized** engagement, use theHarvester for open-source intelligence gathering from public sources.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized domains and organizations | Unauthorized domains, personal data of individuals |
| Source | Public sources only (search engines, PGP key servers, etc.) | Private databases, leaked credentials, dark web |
| Method | Passive OSINT gathering | Active probing of unrelated systems |

## HIVE Integration

**Agent Assignments:**
- `worker` - OSINT gathering execution
- `planner` - OSINT scope and source selection
- `scan-ingest` - OSINT output ingestion

## Consensus Workflow

1. **Propose OSINT** - Worker proposes OSINT gathering scope
2. **Scope Review** - Verify targets are within authorized scope
3. **Byzantine Consensus** - 2/3 majority before gathering
4. **Execute** - Queen authorizes theHarvester deployment
5. **Ingest** - scan-ingest processes OSINT results

## Outputs

- Email addresses associated with domain
- Subdomain names
- Host names and IP addresses
- Employee names from public sources
- Public information summary
