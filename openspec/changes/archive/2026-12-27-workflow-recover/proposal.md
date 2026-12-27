# Proposal

## Why

A workflow can be exited prematurely (interrupted `init`, manual branch switch, crashed session). In that state the user may be standing on the workflow branch, but the `current` pointer in `.git/config` is unset or stale, so `commit` and `end` refuse to run. There is no command to re-attach the config state to the branch the user manually checked out; `use` is not the right tool because it performs checkout and pull.

## What Changes

- Add a new `recover` CLI command (`work-facilitator recover -w <work>`).
- The command verifies, without modifying git state:
  - the workflow exists in `.git/config` (`workflow` section),
  - the workflow branch exists locally,
  - the user is currently checked out on that branch.
- If any verification fails, the command stops with an actionable message (e.g. "checkout branch X first") and changes nothing.
- If all verifications pass, the command sets the `current` workflow pointer, persists the config, and displays the workflow summary.
- No checkout, no pull, no config rebuild from the branch name, no remote interaction.

## Capabilities

### New Capabilities
- `workflow-recovery`: re-attaching the stored workflow configuration (`current` pointer) to a workflow branch the user has already checked out manually, with strict on-branch verification.

### Modified Capabilities

## Impact

- New file `src/work-facilitator/cmd/recover.go` (Cobra command, following the `use.go` pattern).
- Reuses existing helpers: `helper.WorkflowExisting`, `helper.RepoConfigDefineCurrentWorkflow`, `helper.RepoConfigWrite`, `helper.ShowSummary`, branch-existence check.
- `README.md`: document the new command.
- No change to `commit`, `end`, `init`, `use` behavior.
