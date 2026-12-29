# Design

## Context

See proposal.md. Cobra already provides the two hooks needed: `ValidArgsFunction` (positional args) and `RegisterFlagCompletionFunc` (flag values). Every command file already builds `RootConfig`/`RootRepo` in its `init()`, so the completion data sources are computed before any completion hook fires.

## Goals / Non-Goals

**Goals:**
- One shared completion helper; wiring stays in each command's existing `init()`.
- Completion must never fail a shell line: any error yields zero proposals, not an abort.

**Non-Goals:**
- `ref-branch` (`-r`) completion (deferred).
- Ticketing-driven issue-id completion (deferred).
- Rework of `completion.go` script generation/install UX (deferred).
- `commit` positional ValidArgs cleanup (its "message" placeholder is harmless; scope kept minimal).

## Decisions

- **Shared `helper/complete.go` vs per-command functions**: shared. Three functions (`CompleteWorkflowNames`, `CompleteBranchTypes`, `CompleteCommitTypes`) with cobra's expected `(cmd, args, toComplete)` signature; each command's `init()` registers them with one line. Alternative (inline closures per command) duplicates three trivial bodies five times.
- **Data source: package-init globals**: completion functions read `RootConfig` / `RootRepo` built during `init()`. Alternative (rebuild config/repo inside the completion function) doubles startup work; cobra invokes `init()` before `__complete` dispatch regardless.
- **Defensive completion**: functions check for nil `RootRepo`/`RootConfig` and empty sources, return `cobra.NoFileCompletions`-equivalent empty result on any error. Never `log.Fatalln` from a completion path — a fatal in `__complete` breaks the shell line.
- **Remove static `ValidArgs` on init/initLazy**: they shadow `ValidArgsFunction` behavior (cobra treats non-empty `ValidArgs` as authoritative for final filtering) and are wrong anyway (`message` vs `issue title branch_type`). `Args: ExactArgs` stays.

## Risks / Trade-offs

- [Latency when default branch expired] → `NewRepo` may hit the remote; same cost as every existing invocation, so no regression. Mitigation if reported: local-only config read for worklist (it reads the git config file directly and does not need the remote).
- [Globals unset during completion in edge cases (e.g. outside a repo)] → defensive nil/empty checks return zero proposals instead of crashing.

## Open Questions

- None blocking. Speed tuning (local-only worklist read) is deferred unless real-world use shows noticeable lag.
