# ADR-0003: Bounded coordination and event delivery

- **Status:** Proposed
- **Date:** 2026-12-03

## Context

HIVE already has an in-process task engine and planner/worker coordination. The blueprint proposes a marketplace, observers, a shared event bus, and NATS, but does not yet define delivery guarantees or operational requirements.

## Decision

Retain the existing coordination substrate until concrete scale, durability, and replay requirements justify a separate event bus. Any future scheduler may assign only work already authorized by policy. Observer agents are read-only and cannot approve, dispatch, or execute work.

## Consequences

- Define event schemas, ownership, idempotency, ordering, and retention before selecting NATS or another broker.
- Keep policy decisions outside bidding and scheduling.
- Add observers as consumers of auditable state, not as privileged control loops.
