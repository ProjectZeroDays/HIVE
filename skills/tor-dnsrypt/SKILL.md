---
name: tor-dnsrypt
description: Invoke this skill for anonymous network routing through Tor with DNSrypt DNS encryption, DNS-over-HTTPS reverse proxy, DNSSEC validation, and zero-logging policy. Provides complete network anonymity for HIVE swarm operations.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Tor + DNSrypt - Network Anonymity

Provides complete network anonymity through Tor routing, DNSrypt DNS encryption, DNS-over-HTTPS reverse proxy, and DNSSEC validation with a strict zero-logging policy.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Network | Tor SOCKS proxy (9050), DNSrypt (5300), DoH (5053) | Clearnet traffic without Tor, DNS leaks |
| Logging | No logs (safe logging mode) | Logging DNS queries, Tor circuit data, user activity |
| DNSSEC | Required validation | Bypassing DNSSEC, accepting unsigned responses |
| Traffic | Torified all HIVE traffic | Split tunneling without consensus approval |

## HIVE Integration

**Agent Assignments:**
- `network-evasion` - Tor circuit management, identity rotation
- `planner` - Network topology planning with anonymity constraints
- `worker` - All outbound traffic routed through Tor

## Consensus Workflow

1. **Propose Network Config** - Agent proposes Tor/DNSrypt configuration
2. **Anonymity Review** - Verify no logging, DNSSEC required, no DNS leaks
3. **Byzantine Consensus** - 2/3 majority before enabling network anonymity
4. **Activate** - Queen authorizes Tor/DNSrypt deployment
5. **Verify** - DNS leak test, Tor circuit validation, DNSSEC check

## Outputs

- Tor circuit status and identity
- DNS resolution through encrypted channels
- DNSSEC validation results
- Anonymity level assessment
- No-logging compliance verification

## Commands

```bash
# Start Tor with safe logging
tor --SOCKSPort 9050 --ControlPort 9051 --SafeLogging 1 --ClientOnly 1 --HideLocalIP 1

# Start DNSrypt with no logs and DNSSEC
dnscrypt-proxy --listen-addresses [127.0.0.1:5300] --require-dnssec --no-logs

# Test DNS leak resolution
dig @127.0.0.1 -p 5300 example.com +dnssec

# Test Tor connectivity
curl --socks5 127.0.0.1:9050 https://check.torproject.org
```
