# HIVE architecture blueprint — Phase 0 review

**Status:** Review artifact; proposed decisions are in `docs/adr/`.
**Scope:** Baseline the current HIVE implementation and map the roadmap onto it. This is architecture documentation, not authorization to expand execution capabilities.

## Current baseline

- `cmd/hive` starts the Go service. `server` owns HTTP APIs, task lifecycle, scheduling, and the task-scoped engine.
- `agent` contains the planner and workers. The planner is the sole intent generator; workers claim individual intents and write results to the task exploration graph.
- PostgreSQL stores the shared asset graph and per-task exploration graph. Traffic bodies, transcripts, and workspaces also have filesystem-backed storage; they need separate backup and retention treatment.
- `guard` and `intercept` mediate tool calls and approvals; `traffic` records HTTP exchanges; `evidence` and `db` persist evidence and findings. The Next.js UI is statically exported and served by the Go process.
- The existing `docs/ARCHITECTURE.md` describes an older ARTEX layout and should not be used as the current HIVE source map.

## Blueprint mapped to HIVE

| Plane | Existing substrate | Guidance for roadmap work |
| --- | --- | --- |
| Governance | `guard`, `intercept`, task scope and approvals | Make authorization and policy checks authoritative and independent of prompts, agent choice, and scheduling. |
| Doctrine | Tasks, campaigns, skills, and persisted outcomes | Version methodology/catalog data separately from execution; retain provenance and campaign history. |
| Coordination | `server.Engine`, task scheduler, planner and workers | Keep the planner as sole intent authority. Marketplace assignment must not create or broaden authorization. Observer agents remain read-only. |
| Execution | `agent.Planner`, `agent.Worker`, tool assembly | Preserve explicit authorization, operator controls, and runtime enforcement for every side-effecting operation. |
| Knowledge | Asset and exploration graphs in `db` | Store observations, hypotheses, and signals as distinct types with source and confidence; do not promote them directly to findings. |
| Memory | Task history, transcripts, and persisted outcomes | Partition memory by tenant/task, preserve provenance, and make reuse reviewable and deletable under retention policy. |
| Evidence | `evidence`, `traffic`, and finding stores | Require verifiable evidence and lineage before a result becomes a finding. |
| Research | No separate experiment/benchmark plane identified | Keep evaluation isolated from live targets; use synthetic or explicitly authorized lab fixtures. |
| Operations | Go service, logs, health endpoints, deployment configuration | Add observability without logging credentials, sensitive traffic, or raw provider secrets. |
| Presentation | Static Next.js UI and Go APIs | Expose policy, approval, provenance, and audit state; the UI is not an enforcement boundary. |

Design influences map to these planes: XBOW to governance; Shannon to validation; Pentest-Swarm to shared observations/signals; Pentest-R1 to reasoning; HexStrike to a capability/tool registry; PentestGPT to memory; and HolyShit to doctrine and the campaign ledger. Treat these as concepts, not dependencies or sources of authority.

## Phase 0 findings and sequencing

1. **Authorization is a prerequisite.** `guard/guard.go` states that the RoE authorization-scope mechanism was removed, and `server/manager.go` describes the target gate as opt-in. Do not infer universal scope enforcement from prompts, intercept rules, or the UI. Resolve this gap before expanding autonomous execution or scheduling.
2. **Preserve evidence distinctions.** The current task graph and finding flow are useful foundations, but new observations, signals, and hypotheses need explicit types and provenance before they can support findings.
3. **Defer infrastructure choices.** The current engine is in-process; the plan's NATS preference is not yet a requirement. Define event delivery, replay, ordering, and durability needs before adopting an external bus.
4. **Keep learning subordinate to governance.** Experiments and memory may improve recommendations, but must not alter authorization, policy, or approval decisions.

Suggested order remains the plan's Phase 1–9, with authorization/policy foundations and feature flags before adding coordination, evidence-derived knowledge, memory, or experimentation. The four ADRs below are proposals for maintainer review, not accepted repository policy.
