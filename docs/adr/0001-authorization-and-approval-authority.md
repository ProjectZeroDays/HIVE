# ADR-0001: Authorization and approval authority

- **Status:** Proposed
- **Date:** 2026-12-03

## Context

HIVE's roadmap adds coordination and agent capabilities, while the current `guard` package documents that its RoE authorization-scope mechanism was removed. A task-level target gate is opt-in. Prompts, agent roles, and scheduler decisions are not reliable authorization boundaries.

## Decision

Before expanding autonomous execution, define an explicit authorization scope and enforce it in runtime paths for every side-effecting operation. Only an authorized human-controlled workflow may grant or change scope or approve a gated action. Planners, workers, observers, experiment runners, and marketplace schedulers cannot grant, broaden, or waive authorization or policy.

Feature flags may disable functionality but must never grant authorization or bypass policy. Record the actor, scope, decision, and relevant policy version for approvals.

## Consequences

- Phase 1 must close and test the authorization gap before later execution-oriented phases proceed.
- UI and prompt controls can explain policy but cannot substitute for runtime enforcement.
- Emergency and administrative overrides need explicit, reviewable semantics; they are not implicit agent powers.
