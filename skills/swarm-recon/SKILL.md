---
name: swarm-recon
description: "Use for authorized, breadth-first reconnaissance: build the surface map, prioritize uncovered endpoints, record reachability and blockers, and avoid out-of-scope drift."
---

# Swarm Reconnaissance

This skill adapts the Pentest-Swarm breadth-first recon pattern to HIVE.

## Procedure

1. Confirm the engagement target and scope with `swarm_scope_advisor` before inspecting any asset.
2. Catalogue roots, subdomains, applications, ports, services, endpoints, technologies, authentication states, and evidence source.
3. Partition the surface into distinct trust boundaries; do not repeatedly test the same endpoint.
4. Record both positive observations and missing observations. A failed request is not a successful negative.
5. Mark WAF/CDN responses, timeouts, DNS failures, redirects, and authentication barriers as coverage blockers.
6. Call `swarm_coverage_assessor` after a recon phase and hand the coverage gaps to another worker.

## Prioritization

Rank undiscovered routes by:

- access to a different role or trust boundary
- state-changing or sensitive operations
- unusual versions and deprecated paths
- parameterized requests
- evidence of authentication or authorization transitions

Do not escalate volume against a target that appears blocked or unreachable.

## Handoff

Send the verification analyst a compact hypothesis containing:

- exact target and authorization context
- observed behavior
- proposed differential or oracle
- expected baseline
- cleanup or retest constraints
