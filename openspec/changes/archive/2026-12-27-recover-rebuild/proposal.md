# Proposal

## Why

When a workflow is exited prematurely (interrupted `init`/`initLazy`, crashed session), the `[workflow "<name>"]` subsection may never have been written to `.git/config`, even though the workflow branch exists locally and the user stands on it. Today `recover` refuses with "workflow does not exist" and no command can rebuild the state: `use` requires the config entry, `pause` requires a live current workflow. The user is stuck and must recreate the workflow by hand.

## What Changes

- Extend the `recover` command with a rebuild fallback: when the workflow named with `-w` does not exist in `.git/config`, the command retro-engineers the workflow configuration from the branch name using the configured `branch_template`, `commit_template`, and `type_mapping`, writes the `[workflow]` subsection, and attaches the `current` pointer.
- The rebuilt `refbranch` is the repository default branch (from `workflowsetup.default-branch`); it is not derivable from the branch name.
- Rebuild applies only when the user stands on the workflow branch; no checkout, branch creation, pull, or remote interaction is ever performed.
- Behavior when the workflow already exists in config is unchanged (strict on-branch verification then config-only attach, as specified by `workflow-recovery`).

## Capabilities

### New Capabilities

- `workflow-rebuild`: retro-engineering a missing workflow configuration from the branch name (template-based parsing, commit type mapping, default-branch refbranch) and attaching it as the current workflow, with no git state modification.

### Modified Capabilities

- `workflow-recovery`: the "Recover requires existing workflow" requirement changes — an unknown workflow no longer aborts unconditionally; it triggers the rebuild flow from `workflow-rebuild`. The "Recover makes no git state changes" requirement is restated to cover the rebuild path.

## Impact

- `src/work-facilitator/cmd/recover.go`: branch-name parsing, config rebuild, adjusted verifications and failure messages.
- Reuses existing helpers: `helper.Template`, `helper.DefineCommit`, `helper.RepoConfigDefineWorkflow`, `helper.RepoConfigWrite`, `helper.RepoConfigGetCurrentWorkflow`, `helper.ShowSummary`, `helper.RepoBranchExists`, `helper.RepoHead`, default-branch accessor in `helper/repo.go`.
- `README.md`: document the rebuild behavior of `recover`.
- No change to `use`, `pause`, `init`, `initLazy`, `commit`, `end` behavior.
