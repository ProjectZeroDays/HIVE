---
name: sandbox
description: Invoke this skill for safe file testing and malicious file analysis under authorized engagement. Provides an isolated sandbox environment where AI can test files, study malicious payloads, and analyze behavior without risking production systems. Requires consensus approval before sandbox deployment.
mcps: ScopeSentry
---

# Sandbox - Isolated File Testing and Malware Analysis

The sandbox provides an isolated environment where HIVE AI can safely test files, study malicious payloads, and analyze behavior without risking production systems or unauthorized networks.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Files | Authorized test files, captured malware samples | Unauthorized files, personal data, credentials |
| Network | Isolated sandbox network only | External network access without approval |
| Duration | Engagement-limited sandbox session | Persistent sandbox without authorization |

## HIVE Integration

**Agent Assignments:**
- `worker` - Sandbox file testing and malware analysis
- `retester` - Sandbox result verification and validation
- `planner` - Sandbox scope and test planning

## Sandbox Workflow

1. **Propose Test** - Worker proposes file for sandbox testing
2. **Safety Review** - Verify file is authorized and sandbox is isolated
3. **Byzantine Consensus** - 2/3 majority before sandbox deployment
4. **Execute** - Queen authorizes sandbox testing
5. **Analyze** - Worker studies malicious file behavior
6. **Report** - Findings consolidated into shared memory

## Outputs

- File behavior analysis
- Malware indicators and IOCs
- Network communication patterns
- File system changes
- Memory artifacts
- Risk assessment report

## Consensus Workflow

1. **Propose Sandbox Test** - Worker proposes file for testing
2. **Isolation Review** - Verify sandbox isolation and safety
3. **Byzantine Consensus** - 2/3 majority before testing
4. **Deploy Sandbox** - Queen authorizes sandbox deployment
5. **Test File** - Worker executes file in isolated environment
6. **Study Results** - Analyze malicious behavior and artifacts
7. **Report** - Findings to shared memory
