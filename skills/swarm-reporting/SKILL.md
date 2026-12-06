---
name: swarm-reporting
description: "Use to synthesize deduplicated, evidence-backed reports with severity, remediation, retest steps, and honest coverage caveats."
---

# Swarm Reporting

This skill adapts the Pentest-Swarm report synthesis pattern to HIVE.

## Report Structure

For each finding include:

- title
- affected target
- evidence label
- authorization context
- observed behavior
- impact
- severity and confidence
- remediation
- exact retest or replay steps
- cleanup requirements

## Quality Rules

- Deduplicate with `swarm_finding_deduper`.
- Never inflate severity without demonstrated impact.
- Separate verified impact from inferred risk.
- Include tested endpoints and untested or blocked areas.
- Qualify zero-finding summaries with coverage confidence.
- Preserve original evidence; do not rewrite observations as certainty.

## Coverage Summary

Use `swarm_coverage_assessor` and include its caveats in the final report. A run with no successful target observations is inconclusive, not evidence that the target is secure.
