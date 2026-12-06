---
name: swarm-verification
description: "Use after reconnaissance or classification to challenge hypotheses, require reproducible proof, separate leads from findings, and assess confidence."
---

# Swarm Verification

This skill adapts the Pentest-Swarm verification-oracle pattern to HIVE.

## Verification Gate

A lead becomes a finding only when the evidence demonstrates the claimed boundary, impact, or behavior.

Prefer:

- two-account or two-role differential tests
- baseline versus modified-request comparisons
- controlled timing measurements
- explicit out-of-band receipts
- exact replayable request/response pairs

Avoid:

- scanner signatures with no behavioral proof
- stock strings that could exist for unrelated reasons
- proof that requires exposing real third-party data
- destructive writes outside isolated test resources

## Process

1. State the hypothesis and the expected control behavior.
2. Verify the target with `swarm_scope_advisor`.
3. Compare control and test observations.
4. Redact secrets and unnecessary sensitive data.
5. Run `swarm_finding_deduper` before writing findings.
6. Use `swarm_coverage_assessor` to set confidence and caveats.

## Evidence Labels

- `VERIFIED`: the boundary or impact was observed directly.
- `UNVERIFIED`: a plausible lead remains without sufficient proof.
- `INCONCLUSIVE`: target reachability or coverage is insufficient.
- `OUT_OF_SCOPE`: observed content belongs outside the authorized engagement.
