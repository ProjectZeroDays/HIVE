---
name: maltego
description: Invoke this skill for link analysis and entity relationship mapping under authorized engagement. Maltego performs visual link analysis across domains, IPs, people, organizations, and infrastructure. Requires consensus approval before active entity transformation.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Maltego - Link Analysis & Entity Mapping

Under an **authorized** engagement, use Maltego for link analysis and entity relationship mapping across domains, IP addresses, people, organizations, and digital infrastructure.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized entities and infrastructure | Unauthorized entities, personal data without consent |
| Transform | Authorized Maltego transforms only | Maltego transforms on unrelated third parties |
| Data | Public OSINT entity data | Private credentials, authentication tokens |

## HIVE Integration

**Agent Assignments:**
- `worker` - Maltego transform execution and entity mapping
- `planner` - Link analysis scope and entity planning
- `scan-ingest` - Maltego output ingestion into findings graph

## Consensus Workflow

1. **Propose Transform** - Worker proposes Maltego transform on target entity
2. **Entity Review** - Verify target entity is within authorized scope
3. **Byzantine Consensus** - 2/3 majority before active transform
4. **Execute** - Queen authorizes Maltego transform execution
5. **Ingest** - scan-ingest processes link analysis into entity graph

## Outputs

- Entity relationship maps (domain → IP → person → org)
- Infrastructure attribution chains
- Entity transformation results
- Link analysis visualization data
