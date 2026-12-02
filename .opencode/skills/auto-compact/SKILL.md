---
name: Auto Compact
description: Compact long sessions before the model runs out of context, preserve active task state, and continue queued work without restarting it.
---

## Purpose

Keep long implementation sessions moving when conversation history approaches the model's context limit. OpenCode performs automatic and background compaction; this skill defines the manual fallback and the state that must survive it.

## Before compacting

1. Confirm there is active or queued work worth preserving.
2. Record a compact checkpoint in the working notes or response:
   - current objective and the single active task;
   - completed changes and validation already run;
   - modified/uncommitted files that must not be overwritten;
   - exact next action and any blockers;
   - queued automation IDs or `.opencode/hive/QUEUE.md` state.
3. Never discard uncommitted work, weaken tests, or mark a task complete merely to reduce context.

## Compact

1. Prefer OpenCode's configured automatic/background compaction.
2. If a manual compaction is needed, request it through the current session API or `opencode api post /api/session/<session-id>/compact --data '{}'` at the next safe point.
3. Do not start a replacement session or repeat completed queue items while compaction is pending.
4. If a provider rejects a request as too long, allow OpenCode's compaction-and-retry recovery to run once; do not repeatedly resend the same oversized request.

## Resume

1. Read the latest checkpoint and current git status.
2. Re-read only the files needed for the active task; do not assume earlier edits are still unvalidated.
3. Continue the active task from its exact next action.
4. After it is validated and closed, inspect queued automations with `tools.automation.list` or the project queue and begin only the next eligible item.
5. Keep queue order and commit boundaries intact. Never execute scheduled deployment, network, credential, release, or destructive steps early merely because they appear in a summary.

## Configuration

The project configuration enables `compaction.auto` and `compaction.background`, retains approximately 15,000 recent tokens, and keeps a 15% context-window buffer. Increase `keep.tokens` only when recent exact details are more important than free context.
