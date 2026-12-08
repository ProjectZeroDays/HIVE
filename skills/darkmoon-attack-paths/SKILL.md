---
name: darkmoon-attack-paths
description: Invoke this skill when HIVE links findings into attack paths, records that one finding enabled another, or must decide how strongly a finding-dependency edge is supported. Applies the DarkMoon methodology: agents declare dependencies cheaply, the server qualifies edges by value attribution or a recorded negative control without extra model calls, and every path is classified as Declared / Evidence-Backed / Possible and labeled by its weakest step. Enforces honest evidence labeling and calibration so HIVE never over-claims causality.
hiveIntegration: true
consensusRequired: false
mcps: ScopeSentry, browser
---

# DarkMoon Attack Paths - Declared vs Proven Finding Dependencies

Adopted from the DarkMoon attack-paths research (AGPL-3.0; methodology only, not code).
HIVE already links findings into a per-task exploration graph; this skill adds the
**declaration + qualification + honest-labeling** discipline so attack paths are
reported without overstating what the system actually knows.

## Core principle

- **Agents declare; the server qualifies; labels follow the weakest link.**
- An LLM saying "finding A enabled finding B" is a *hypothesis*, not a fact.
- No extra model call is spent on the path itself; qualification is done on the
  server's own execution records.

## Phases

### 1. Declare (cheap, no inference cost)

On the finding HIVE pushes (`dashboard_push_finding` / the findings store), accept an
optional field:

```
enabled_by: [<finding_id>, ...]   # directed edges A -> B: "B's exploitation used a result obtained in A"
```

Rules (from DarkMoon `declared_links`):
- Empty list = the finding is an **entry point**.
- Each element is one edge; a list `[A1, A2]` means two edges (treated as OR).
- A reference to a finding pushed *after* the declaration is a **rejected
  (forward) declaration**.
- A re-push with more references **merges** and dates each (`enabled_by_at`).
- False-positive / withdrawn status **invalidates** the edges. The agent has no
  "unlink" call; corrections come from operator/status.
- Cross-agent references are allowed and resolved campaign-wide.
- Cost: the whole mechanism is ~+0.5% of a campaign's tokens. This is the cheapest
  relation an agent will actually fill (structured causal fields were filled 0/340
  times; `enabled_by` was filled 15–19/50–68 times with 0 invented ids).

### 2. Qualify (zero model calls, server records only)

Promote an edge `A -> B` **only** on one of:

- **`observed_flow`** - exact value attribution: a value *produced* by one recorded
  HIVE execution is *consumed* by a later **successful** execution, uniquely and in
  order. (DarkMoon `edge_verifier.qualify_edge`.)
- **`causal_necessity_demonstrated`** - a recorded **refused attempt without** that
  value on the same operation key in the same run.

Otherwise **abstain** and record one closed reason (e.g. `no_shared_value`,
`session_unknown`). The full closed set of ~14 reasons is in the Dark-Moon engine
(`edge_verifier.py`) - see `reference.md`.

Outcome classification (needed to know "success" vs "refused"):
- success = `http_2xx` or `exit0_expected_output`
- refusal = `http_refused` or `refusal_signature`
- `exit 0` alone = `unknown`

### 3. Classify and label the path

- **Evidence-Backed Attack Path** - every step is backed by a server rule
  (`observed_flow` / `causal_necessity_demonstrated` / a recorded server rule).
- **Possible Attack Path** - everything else (agent-declared, inferred, any
  `hypothesis`). **Never rank Possible paths.**
- Path level = the **weakest step's** level.
- Word it as **"observed flow, never causality proven."**

### 4. Proof levels (when a step needs a stronger claim)

| Level | Claim | Required evidence |
|---|---|---|
| **N1** Dependency | "P produces a value C reuses" | value first appears in P's successful response, absent from earlier requests/operator values, then appears in a later request to C; P != C |
| **N2** Precondition | "the value is necessary for C" | counterfactual `proven`, or the same request *without* the value was refused (401/403); 5xx/404/400 = inconclusive |
| **N3** Proven vuln | "a security property is violated on operation X" | oracle verdict `proven` against a reference capability |
| **N4** Exploitation transition | "the artefact from a proven vuln opens capability beyond reference on *another* operation" | illegitimate provenance + N2 on C + capability gain |
| **N5** Demonstrated impact | "data/action outside the reference capability is reached" | response contains the impact element, outside the reference |

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Evidence labels | Tag every claim VERIFIED / OBSERVED / SIMULATED / HYPOTHESIS / SUPERSEDED / UNKNOWN | Presenting an agent declaration as a fact |
| Causality | "observed flow" on server records | Claiming "A caused B" from an LLM link |
| Ranking | Rank only Evidence-Backed paths | Ranking or counting Possible paths as proven |
| Privacy | Mask credentials; sanitizer fails closed | Exposing raw secrets in pushed evidence |
| Negative results | Report abstentions and 0-qualifications | Hiding that nothing was server-qualified |

### Hard process prohibitions
| Prohibited | Do this instead |
|---|---|
| Reporting a "proven chain" built on agent-declared edges | Label it Evidence-Backed only if every step has a server rule/qualification; else Possible |
| Linking two facets of one root cause as an enabling step | Treat same-weakness findings as context, not progression (dominant measured error) |
| Treating "revealed"/"version-matched CVE" as "enabled" | Distinguish revealed vs exploited vs enabled |
| Citing an ancestor when the direct parent produced the value | Use the direct parent for the edge |

## Calibration facts to enforce in reports (single-run, n=1 per target - do not over-generalize)

- **0 server-qualified links on all real data** (c5 0/25, c7 0/19, final lab 0/19,
  Community by construction 0/16).
- Declared-link **strict precision 0.32 - 0.6**; dominant error = **same root cause
  ("facet") links**, mostly from sub-agents (12/13 false links in c7 from sub-agents;
  orchestrator made 0 such errors).
- **No multi-step (N4) chain was ever proven on real data.**
- Run-to-run variance ~±17-20 points; prompt rewording was NOT shown to help
  (two NO-GO studies).
- Figures do **not** transfer across targets; finding counts are not comparable.
- Agents contribute **coverage** (protocols the server can't observe, multi-step spines,
  cross-agent links), not **proof**.

## Privacy trade-off (matters for HIVE's proxy + masked creds)

Stronger model-side privacy (tokenized/masked secrets) and stronger server-side
value attribution compete for the same evidence - the values needed for
`observed_flow` are often absent because agents mask credentials and the gateway
tokenizes them. Mitigations noted in the research (not all implemented):
record which execution minted a placeholder by passing the exec id into the
sanitizer; fail closed on sanitization errors.

## Definition of done

- Findings carry an optional `enabled_by` and HIVE stores it (with `enabled_by_at`).
- Edges are classified Declared / Evidence-Backed / Possible; Possible is never ranked.
- Every path/step carries an evidence label; "proven" is worded "observed flow."
- Abstentions are recorded with closed reasons; 0-qualification outcomes are reported, not hidden.

## Sources

- Methodology: `darkmoon-attack-paths-research` (this project's clone at
  `/home/node/darkmoon-research`): `docs/causal-model/`, `docs/agent-native/`,
  `experiments/RESULTS.md`.
- Engine code (AGPL-3.0, do **not** vendor): `ASCIT31/Dark-Moon@10eaab0:mcp/api/`
  - `attack_paths.py`, `edge_verifier.py` (14 closed abstention reasons),
  `declared_links.py`, `attack_paths_observed.py`.
