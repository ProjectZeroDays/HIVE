---
name: dnsrecon
description: Invoke this skill for DNS reconnaissance under authorized engagement. DNSrecon performs DNS enumeration including zone transfer, SRV records, TXT records, and subdomain brute-forcing. Requires consensus approval before active DNS probing.
mcps: ScopeSentry
---

# DNSRecon - DNS Reconnaissance

Under an **authorized** engagement, use DNSrecon to perform DNS enumeration and subdomain discovery.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized domains and subdomains | Unauthorized domains, zone transfer on unrelated systems |
| Query type | Standard DNS queries (A, AAAA, MX, NS, TXT, SRV, CNAME) | DNS amplification, cache poisoning attempts |
| Rate | Consensus-approved rate limiting | High-rate DNS flooding |

## HIVE Integration

**Agent Assignments:**
- `worker` - DNS reconnaissance execution
- `planner` - DNS enumeration scope planning
- `scan-ingest` - DNS output ingestion

## Consensus Workflow

1. **Propose DNS Recon** - Worker proposes domain enumeration scope
2. **Scope Review** - Verify domain is within authorized scope
3. **Byzantine Consensus** - 2/3 majority before active DNS probing
4. **Execute** - Queen authorizes DNSrecon deployment
5. **Ingest** - scan-ingest processes DNS findings

## Outputs

- Subdomain enumeration results
- DNS record types (A, AAAA, MX, NS, TXT, SRV, CNAME)
- Zone transfer results (if permitted)
- SRV service records
- TXT record contents
