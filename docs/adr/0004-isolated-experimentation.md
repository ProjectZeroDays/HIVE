# ADR-0004: Isolated experimentation and learning

- **Status:** Proposed
- **Date:** 2026-12-03

## Context

The roadmap includes experiments, benchmarking, model comparison, and adaptive learning. Connecting these directly to live execution could produce unintended side effects or allow learned behavior to change safety controls.

## Decision

Run experiments against synthetic data or explicitly authorized lab fixtures by default. Require separate human authorization for any experiment with external effects. Experimental results may inform recommendations, but cannot change scope, policy, approvals, or execution permissions.

## Consequences

- Experiment records need a fixture/environment identifier, configuration, and reproducible result lineage.
- Promotion from experiment to production behavior requires review and normal policy controls.
- RL or adaptive coordination remains subordinate to the authorization and approval model.
