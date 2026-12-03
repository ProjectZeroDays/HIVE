# ADR-0002: Observation, evidence, and finding lifecycle

- **Status:** Proposed
- **Date:** 2026-12-03

## Context

The blueprint introduces observations, signals, hypotheses, evidence, and findings. Treating these as interchangeable would make confidence or model-generated reasoning appear conclusive.

## Decision

Represent observations, signals, and hypotheses separately from evidence and findings. Preserve source, time, scope, confidence, and derivation links. A finding requires validated evidence and a traceable relationship to its supporting records; model confidence alone is insufficient.

## Consequences

- Knowledge-graph and memory work must preserve provenance and uncertainty.
- Verification results must identify the evidence and validation method used.
- Dashboards and reports must distinguish unverified observations from verified findings.
