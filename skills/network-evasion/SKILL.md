---
name: network-evasion
description: Invoke this skill for network identity change, stealth operations, and anonymity management. Handles MAC spoofing, hostname rotation, user-agent rotation, proxy chaining, and traffic pattern obfuscation.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Network Evasion - Identity Change & Stealth

Handles network identity change, stealth operations, and anonymity management through MAC spoofing, hostname rotation, user-agent rotation, proxy chaining, and traffic pattern obfuscation.

## Capabilities

### Identity Change
- MAC address spoofing per network interface
- Hostname rotation on schedule or per session
- User-Agent string rotation per request
- Proxy chain rotation (Tor → VPN → Proxy)
- Traffic pattern obfuscation (packet timing, size variation)

### Stealth Operations
- DNS leak prevention
- WebRTC leak prevention
- IPv6 leak prevention
- Timezone spoofing
- Language/locale spoofing
- Canvas fingerprinting protection

### Anonymity Management
- Tor circuit renewal (NEWNYM signal)
- Identity isolation per task/session
- Cross-session correlation prevention
- Behavioral pattern randomization

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Identity | MAC spoofing, hostname rotation, UA rotation | Impersonating specific individuals |
| Network | Tor, VPN, proxy chaining | Direct clearnet connections without consent |
| Stealth | Traffic obfuscation, packet timing variation | DoS, flooding, network disruption |
| Logging | No identity logs retained | Storing identity change history |

## HIVE Integration

**Agent Assignments:**
- `network-evasion` - Primary identity and stealth management
- `worker` - All outbound connections through evasion chain
- `planner` - Stealth operation planning per engagement

## Consensus Workflow

1. **Propose Evasion** - Agent proposes identity change or stealth operation
2. **Risk Assessment** - Evaluate detection risk and operational impact
3. **Byzantine Consensus** - 2/3 majority before identity change
4. **Execute** - Apply MAC spoofing, hostname rotation, proxy chain
5. **Verify** - Confirm anonymity, no leaks, identity isolation

## Outputs

- Current identity profile (MAC, hostname, user-agent)
- Active proxy chain (Tor → VPN → Proxy)
- Anonymity score and leak test results
- Identity change history (ephemeral, no logs)
