---
name: shodan-io
description: Invoke this skill for internet-wide device discovery under authorized engagement. Shodan searches for internet-connected devices, services, and vulnerabilities using the Shodan API. Requires consensus approval and valid API key.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Shodan.io - Internet Device Discovery

Under an **authorized** engagement, use Shodan for internet-wide device and service discovery through the Shodan API.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized IP ranges and domains | Unauthorized IP ranges, personal devices |
| Query | Authorized organization and domain queries | Broad internet-wide queries without scope |
| API | Valid Shodan API key required | Sharing or leaking API keys |

## HIVE Integration

**Agent Assignments:**
- `worker` - Shodan query execution
- `planner` - Shodan scope and query planning
- `scan-ingest` - Shodan result ingestion into asset graph

## Consensus Workflow

1. **Propose Query** - Worker proposes Shodan query scope
2. **Scope Review** - Verify queries are within authorized scope
3. **Byzantine Consensus** - 2/3 majority required
4. **Execute** - Queen authorizes Shodan query deployment
5. **Ingest** - scan-ingest processes Shodan results into findings

## Outputs

- Internet-connected devices
- Service banners and versions
- Vulnerable services and ports
- Geographic distribution
- Organization-specific assets
