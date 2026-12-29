# Proposal

## Why

The CLI ships static shell completion only: no command offers dynamic suggestions. Typing `work-facilitator use -w <TAB>` proposes nothing, even though the candidate workflow list is already known locally. The static `ValidArgs` on `init` and `initLazy` are copy-paste leftovers from `commit` (`message\tCommit message`) and are wrong for their positional arguments.

## What Changes

- Add a shared completion helper (`helper/complete.go`) providing three dynamic completion functions: workflow names, branch types, commit types.
- Wire workflow-name completion to the `-w/--work` flag of `use`, `end`, and `recover` (source: repo worklist).
- Wire branch-type completion to positional `branch_type` of `init` (position 3) and `initLazy` (position 2) via `ValidArgsFunction` (source: config `BranchContent`).
- Wire commit-type completion to the `-c/--commit-type` flag of `init` and `initLazy` (source: config `CommitType`).
- Remove the bogus static `ValidArgs` on `init` and `initLazy` so they do not shadow dynamic completion.

## Capabilities

### New Capabilities

- `shell-completion`: Dynamic shell completion of command arguments and flag values (workflows, branch types, commit types) for all four shells.

### Modified Capabilities

<!-- none: git-operations and workflow-recovery requirements are unchanged -->

## Impact

- `src/work-facilitator/helper/complete.go` (new), `src/work-facilitator/cmd/use.go`, `cmd/end.go`, `cmd/recover.go`, `cmd/init.go`, `cmd/initLazy.go` (wiring + ValidArgs removal).
- No dependency changes: cobra already provides `ValidArgsFunction` and `RegisterFlagCompletionFunc`.
- Completion speed depends on the package-init `NewRepo`/`NewConfig` path already paid on every invocation; remote refresh on default-branch expiry may add latency (design concern, see design.md).
- README completion section updated if it documents completion behavior.
