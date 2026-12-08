# DarkMoon Attack Paths - Reference

Extracted from the AGPL-3.0 `darkmoon-attack-paths-research` repo
(`/home/node/darkmoon-research`). Methodology only - the engine code is not
vendored into HIVE. Evidence labels as in the source:
VERIFIED / OBSERVED / SIMULATED / HYPOTHESIS / SUPERSEDED / UNKNOWN.

Conventions (from the source): **Pro** = DarkMoon Pro (internal), **Community** =
public `ASCIT31/Dark-Moon` @ `10eaab0`; `EXP-nnn` = the source's experiment registry.

## 1. Three evidence vocabularies (not interchangeable)

### 1.1 Proof levels N1-N5 (flag-gated design, OFF by default)
See `SKILL.md` §4 for the table. Path classes in the bridge:
- `direct` = N3 + N5 on one operation (coherent exchange ids + observed provenance)
- `chain` = additionally a proven N4 with a witness artefact
- `dependency` = N1/N2 only, never an exploitation
- `hypothesis` / `inconclusive` = everything else

Statistical bar the programme set: a class needs zero errors on ≥ **73 cases** for
the 95% Wilson upper bound to reach 5.00% (6.02% at n=60).

Where N-levels were reached:
| Level | Where | Label |
|---|---|---|
| N3 -> N5 "direct" | crAPI (`/.env` disclosure; BOLA needed an evaluator-provided permission reference, so not black-box) | VERIFIED EXP-031 |
| N4 | **never on real data** | VERIFIED |

### 1.2 Link states (architecture C/D, current)
- `declared_by_agent` (C: `declared_unverified`)
- `observed_flow`
- `causal_necessity_demonstrated`
- `rejected_declaration`, `invalidated`

Mapping to N-levels (HYPOTHESIS, not stated in code): `observed_flow` ~= N1 on
server-recorded execs; `causal_necessity_demonstrated` ~= N1+N2 for one consuming op.
Neither checks N3 (oracle) or N4 (capability gain).

### 1.3 Product path kinds (UI + report wording)
- **Evidence-Backed Attack Path**: provenance `observed` (every link at least observed
  by a server rule/qualification), or `derived` with every claim corroborated + checked.
- **Possible Attack Path**: everything else (`agent-declared`, `declared`, `inferred`,
  any `hypothesis: true`).
Internally `summary.proven_paths` counts non-hypothesis paths (schema name kept for
API compat). Document it as "observed flow", never "causality proven".

## 2. Declared vs Evidence-backed vs Possible

| Category | Source | Asserts | Does NOT assert |
|---|---|---|---|
| **Declared** | agent `live_push` + `declared_links`; operator `infra/declare-path` | an agent/operator *says* B used A's result | that A's result was used, needed, or even produced |
| **Evidence-backed** | R1/R3 observed rules; D links via `edge_verifier.qualify_edge` | a fixed server rule matched, or the server recorded a value flowing between two of its own execs | causality, necessity (except `causal_necessity_demonstrated`), business impact, reproducibility |
| **Possible** | `attack_paths_inferred`; R2 block; any hypothesis | topology + confirmed findings are *compatible* with a path | that anyone attempted it |

## 3. What "evidence-backed / proven" does NOT mean

1. Not causal - `observed_flow` = "the value left A and reached B's successful exec",
   never "B needed it". Necessity needs a recorded refused attempt *without* the value
   on the same op key, same run, not compacted. No real campaign produced one.
2. Not independent of agent text for R1/R3 - those match patterns inside the
   agent-written evidence fields (server-rehydrated from placeholders but transcribed
   by the agent). Only `qualify_edge` uses the independent run ledger. Whether
   placeholder rehydration makes fabrication harder is UNKNOWN (a literal string can be typed).
3. Not complete or the only path - assembly is bounded: depth <= 6, <= 100 chains,
   time budget, simple paths; inferred layer capped at 40. Truncation reported
   (`bounded_chains`).
4. Not "fixing X breaks the attack" - "Fix first" breaks the chain only through
   `causal_necessity_demonstrated` edges; otherwise it "removes an observed route".
   Greedy top-k is not optimal (k=5 regret > 0 in 36.5% of synthetic instances).
5. Not reproduced - a proven path is not re-executed by the engine.
6. Does not transfer across targets - every precision figure is one target per run;
   finding counts not comparable across targets.

## 4. Evidence model in architecture D (what the server can know)

```
execute_command input/output (real values)
   -> Run ledger: produced/consumed HMAC fingerprints, outcome + basis
Pushed finding: agent-written evidence (rehydrated), status
   -> Full-value fingerprints shared by finding evidence and ledger (push_seq)
Run ledger + value facts -> Exact value attribution + abstention reasons (qualify_edge)
                              -> Negative control on same operation key (_necessity)
Pushed finding -> Pattern rules on pushed evidence (R1, R3)
```

Outcome classification (`edge_verifier`):
- success: `http_2xx` or `exit0_expected_output`
- refusal: `http_refused` or `refusal_signature`
- `exit 0` alone: `unknown`

**Abstention is the expected outcome on real data.** Closed reason set (`D_REASONS`);
measured: c5 = 15 `no_shared_value` + 1 `session_unknown`; c6 = 9 `no_shared_value`.

## 5. Anonymised evidence and its effect on proof

- Privacy Gateway replaces secrets/hosts/URLs with placeholders before the model sees
  them. After the c6/c7 leak of a lab SSH key, key blocks and table-cell secrets were
  tokenised; the sanitizer fails closed.
- Agents mask credentials themselves in evidence (`***` in 8/11 c6 pushes; mask marks
  in 16/39 c5 pushes). **0 of 50** real pushes contain a non-host placeholder.
- Consequence: neither value-level nor placeholder-level attribution links findings
  on real data.
- Unexplored option: record which execution minted a placeholder by passing the exec
  id into the sanitizer (helps only the execution side; the push side is empty).
- Trade-off: stronger model-side privacy and stronger server-side attribution compete
  for the same evidence; no design in the sources resolves it.

## 6. Validation methods - what each can and cannot show

| Method | Can show | Cannot show | Example |
|---|---|---|---|
| Sealed deterministic harness + independent oracle | engine never promotes on adversarial cases (false-promotion rate on the scenario set) | real-world precision/recall of agents | harness-d 0 false promotions, recall 0.867 (EXP-049) |
| Mutation testing | tests constrain the rules (permissive mutants killed) | rules are right for real data | 95.2%, 0 permissive (EXP-049) |
| Replay of stored real campaigns | what the current engine decides on past data | what agents would declare under new prompts | c5/c6 0 qualified (EXP-047) |
| Proxy-model simulation (Claude Code sub-agents) | *direction* of prompt effects on given transcripts | campaign-model behaviour; variance ±20 pt | EXP-051, EXP-053 |
| Real campaign + independent oracle | declared-link precision/recall on that target, n=1 | generalisation; intervals overlap | c6/c7 (EXP-043, EXP-050) |
| Counterfactual replay (CF, E4) | N2/N4 for specific candidates on a lab | anything without lab-side permission refs; active, needs authorisation | CF-CONFIRM 1/18 (EXP-024); E4 0 N4 (EXP-031) |
| Blind adjudication | truth of specific claims | coverage | ADJ1-3 (EXP-021) |

## 7. What agents contribute vs get wrong

**Contribute (no structured component produced these):**
- Relations on protocols the server can't observe (Redis -> PostgreSQL -> file -> SSH
  key, SMB, PostgreSQL-only chains); server observation is effectively HTTP-only.
- Coverage of the real chain spine (strict recall 2/6, 5/6, 6/9).
- Multi-step chains (>=3 findings, >=2 valid links): 2 in c6, 3 in c7.
- Cross-agent links (c7: 4/7 expected; ids crossed boundaries via orchestrator
  delegation prompts and task results).
- Zero extra inference (declarations ride on the existing push).
- 0 invented identifiers (0/50 c5+c6; 0 rejected refs on DVGA 16/68).

**Get wrong (measured error classes, n=1 per config):**
- **Same root cause ("facet") links** - two findings sharing one weakness declared as
  an enabling chain (e.g. SLAVEOF/CONFIG SET/EVAL <- unauth Redis; user enum <- SMB
  null session). 12/13 false links in c7, all from sub-agents; orchestrator 0.
- Precondition treated as progression (version-matched CVE, confirmed but not
  exploited, linked to the service it would need).
- "Revealed" treated as "enabled".
- State finding cited instead of the access step ("app is superuser" instead of the login).
- Transitive/ancestor errors (cite an earlier ancestor instead of the direct parent).
- Omission of the immediate parent (tied to the `recent_exploited` hint; unmeasured fix).
- Content anchoring (delegation prompt/hint names the root weakness of the delegated
  service; when the hint was wrong, 0 citations followed its #1 position -> content, not position).

**Precision table (n=1 each):**

| Campaign | Strict precision | Notes |
|---|---|---|
| c5 | 0.6 | 5 decidable of 16 |
| c6 | 0.556 [0.27-0.81] | |
| c7 | 0.316 [0.15-0.54] | |
| final lab | ~0.37 | approximate |

Hallucination on declared links 6-11% (c5/c6).

**Do NOT contribute:**
- Evidence a link is real (the server qualified **0** declared links on c5/c6 0/25,
  c7 0/19, final lab 0/19, DVGA Community 0/16, current DVGA).
- Values the server could attribute (agents mask creds; gateway tokenizes; 0
  non-host placeholders in 50 real pushes).
- Stable behaviour (±17-20 pt run-to-run; real cost +53% between c6/c7; no prompt
  change shown useful outside the data that suggested it).

## 8. Measured results (honest)

- 0 server-qualified links on real data.
- Declared-link strict precision 0.6 / 0.556 / 0.316 (single runs; intervals overlap).
- No proven multi-step (N4) chain on real data under the strict definition.
- Non-promotion holds on synthetic: 0 false promotions on 100 scenarios / 117 edges;
  mutation 95.2% with 0 permissive survivors.
- Agents contribute coverage, not proof; dominant error = same-root-cause links.

## 9. Acknowledged limits

- No universally reliable causal model; a graph + LLM does not demonstrate validated
  causal intelligence.
- Server R1/R3 read agent-written evidence text, not an independent capture; two
  product strings overstate this (flagged for correction).
- Stronger model-side privacy vs stronger server-side attribution: no design resolves it.
- Oracles/harnesses built by the same team; some replays used a proxy model; targets
  are self-built labs / well-known vulnerable apps; no public benchmark run.
- Several source inconsistencies are recorded, not silently resolved.

## 10. Where the code lives (AGPL-3.0 - reference, do not vendor)

`ASCIT31/Dark-Moon@10eaab0:mcp/api/`:
- `attack_paths.py` - path assembly, `path_level` (weakest link), `SIMULATION_LABEL`
- `attack_paths_observed.py` - R1/R3 pattern rules, `derive_observed_input`
- `declared_links.py` - `resolve_one`, `validate` (structural; ATT&CK = context)
- `edge_verifier.py` - `qualify_edge`, `_necessity`, the closed `D_REASONS` abstention
  set, `bounded_chains`
- `attack_chains_evidence.py` - N1-N5 flag-gated bridge (flag `DM_ATTACK_CHAINS`, OFF)
- `tool_param_docs.py` - `ENABLED_BY` param docs
- Terminal Explorer: `conf/plugins/darkmoon-explorer/`

Related: `ASCIT31/darkmoon-visualization-research` (visualization/TUI),
`Darkmoon-Benchmarks` (public benchmark runs).
