# Proposal

<!--TOC-->

______________________________________________________________________

**Table of Contents**

- [Why](#why)
- [What Changes](#what-changes)
- [Capabilities](#capabilities)
  - [New Capabilities](#new-capabilities)
  - [Modified Capabilities](#modified-capabilities)
- [Impact](#impact)

______________________________________________________________________

<!--TOC-->

## Why

The `commit` command has a `--force-commit`/`-f` flag, but its behavior does not match `ai-commit -f`: outside a workflow, `commit -f` still runs standard validation against an empty workflow branch (causing spurious "Standard not respected" failures) and pushes to the empty `CurrentWorkflowData.Branch`. Users forced to work outside a workflow get a broken or inconsistent flow between the two commands.

## What Changes

- Make `commit -f` behave exactly like `ai-commit -f` outside a workflow:
  - Skip standard validation when forced (matches current `ai-commit` implementation).
  - Resolve the branch context from the current git HEAD branch when no workflow is active, with a clear error when HEAD cannot be resolved (empty repository).
  - Push the resolved branch (HEAD branch outside workflow) instead of the empty workflow branch.
- Extract the branch/pre-message resolution used by `ai-commit` (`resolveEffectiveCommitContext`) into a shared helper and use it from both commands, guaranteeing identical behavior.
- Update the `--force-commit` flag help text on `commit` to match `ai-commit`'s wording.
- Document the forced `commit` behavior in `README.md`.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `git-operations`: extend the existing "forced commit outside a workflow" capability to cover the plain `commit -f` command with the same branch resolution, standard bypass, push target, and no-HEAD error behavior as `ai-commit -f`.

## Impact

- `src/work-facilitator/cmd/commit.go` — PreRun and Run: gate standard validation on force, use resolved branch/prefix, push resolved branch.
- `src/work-facilitator/cmd/aiCommit.go` — move `resolveEffectiveCommitContext` to a shared location (behavior unchanged).
- `src/work-facilitator/helper/` — new or existing home for the shared resolution helper.
- `src/work-facilitator/cmd/commit_test.go`, `aiCommit_test.go` — new tests for forced behavior outside a workflow.
- `README.md` — document `-f` on `commit`.
