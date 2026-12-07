---
name: onionshare
description: Invoke this skill for anonymous file sharing through OnionShare using Tor onion services. Enables HIVE AI to send findings, loot, and reports anonymously without revealing the sender's identity or location.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# OnionShare - Anonymous File Sharing via Tor

OnionShare allows HIVE to securely and anonymously share files, findings, loot, and reports through Tor onion services. No central server is used - files are served directly from the sender's computer through a Tor hidden service.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Files | HIVE findings, reports, loot, evidence | Personal data, credentials, unauthorized files |
| Network | Tor onion services only | Clearnet file sharing, unencrypted transfers |
| Recipients | Authorized recipients only | Public distribution without consent |
| Persistence | Temporary onion service (auto-stops) | Permanent file hosting |

## HIVE Integration

**Agent Assignments:**
- `worker` - OnionShare service management, file preparation
- `network-evasion` - Tor hidden service configuration
- `retester` - Anonymous delivery verification

## Consensus Workflow

1. **Propose Share** - Agent proposes file sharing via OnionShare
2. **Content Review** - Verify file contents are authorized for sharing
3. **Byzantine Consensus** - 2/3 majority before creating onion service
4. **Deploy** - Queen authorizes OnionShare deployment
5. **Distribute** - Onion v3 address shared with authorized recipients
6. **Cleanup** - Onion service auto-stops after transfer completes

## Outputs

- Onion v3 address (.onion URL)
- Access credentials (if client auth enabled)
- Transfer status and completion
- Recipient download confirmation
- Service auto-termination

## Consensus Workflow

1. **Propose OnionShare** - Worker proposes file for anonymous sharing
2. **Content Review** - Verify no sensitive data or credentials in file
3. **Byzantine Consensus** - 2/3 majority required
4. **Deploy OnionShare** - Queen authorizes onion service creation
5. **Share v3 Address** - Distribute .onion URL to authorized recipients
6. **Verify Delivery** - Confirm recipient downloaded files
7. **Terminate** - Onion service auto-stops after transfer
