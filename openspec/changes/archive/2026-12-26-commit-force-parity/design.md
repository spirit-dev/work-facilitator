# Design

<!--TOC-->

______________________________________________________________________

**Table of Contents**

- [Context](#context)
- [Goals / Non-Goals](#goals--non-goals)
- [Decisions](#decisions)
- [Risks / Trade-offs](#risks--trade-offs)
- [Migration Plan](#migration-plan)
- [Open Questions](#open-questions)

______________________________________________________________________

<!--TOC-->

## Context

- `ai-commit` already implements the forced-outside-workflow flow: `forceAICommitArg` bypasses the workflow check (`aiCommit.go:64`) and standard validation (`aiCommit.go:146`), and `resolveEffectiveCommitContext` (`aiCommit.go`) returns the workflow branch/prefix when a workflow is active, otherwise the git HEAD branch with an empty prefix.
- `commit` has the same `--force-commit/-f` flag but only bypasses the workflow check (`commit.go:54`); it then unconditionally runs `TestStandard` against `CurrentWorkflowData.Branch` (empty outside a workflow) and pushes `RootRepo.CurrentWorkflowData.Branch` unconditionally (`commit.go:70`, `commit.go:96`).
- Pre-existing spec/code mismatch: the current `git-operations` spec (AC3) states forced `ai-commit` still validates the message, while the shipped code skips validation when forced. The user confirmed parity with the implemented behavior, so the delta also corrects AC3.
- `helper.RepoHead()` already fails with a clear `log.Fatalln` when HEAD cannot be resolved, satisfying the no-HEAD error requirement for both commands.

## Goals / Non-Goals

**Goals:**

- `commit -f` outside a workflow behaves identically to `ai-commit -f`: HEAD branch context, no prefix, no standard validation, push of the HEAD branch.
- Single source of truth for branch/pre-message resolution shared by both commands.
- Spec reflects the actual forced behavior of both commands.

**Non-Goals:**

- Changing `ai-commit` behavior (it is the reference implementation).
- Re-deciding whether forced commits *should* bypass validation (already the shipped behavior; only the spec text is corrected).
- Adding new flags or renaming existing ones (`--force-commit/-f` already matches on both commands).

## Decisions

1. **Move `resolveEffectiveCommitContext` to `helper`** (e.g. `helper.ResolveEffectiveCommitContext(repo common.Repo, headBranch string)`) and call it from both `commit` and `ai-commit`. Alternative — duplicate the logic in `commit.go` — rejected: it is exactly the drift that caused this change.
2. **Gate standard validation on the force flag in `commit` PreRun**: `if RootConfig.EnforceStandard && !forceCommitArg` around the existing `TestStandard` call, matching `aiCommit.go:146`. Inside a workflow, behavior is unchanged (force is irrelevant there since the workflow check already passes).
3. **Resolve branch and prefix once in PreRun, use resolved values everywhere**: `activeBranch` and the pre-message come from the shared helper; `commitCommand` pushes `activeBranch` instead of `RootRepo.CurrentWorkflowData.Branch`. Outside a workflow the prefix is empty, so the message is used as-is.
4. **HEAD resolution placement**: call `helper.RepoHead()` only when `!RootRepo.HasCurrentWorkflow` (forced path), mirroring `aiCommitCommand`; the existing `log.Fatalln` in `RepoHead` provides the required clear error.

## Risks / Trade-offs

- [Forced commits now bypass standard validation on `commit`, where they previously (accidentally) still validated] → This is the parity the user requested; the spec delta documents it. Users who relied on validation while forced lose that guard.
- [Moving `resolveEffectiveCommitContext` touches `aiCommit.go`] → Pure code move, no behavior change; `aiCommit_test.go` keeps covering it via the new helper location.
- [PreRun currently reads `CurrentWorkflowData` unconditionally] → After the change, workflow data is only read when a workflow exists, removing the zero-value read outside workflows.

## Migration Plan

No data or config migration. Single-codebase change; no API/CLI signature change (flag already exists). Rollback is reverting the commit.

## Open Questions

None — remaining details (exact helper name/placement) are implementation choices within the agreed approach.
