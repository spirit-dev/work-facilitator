# Design

## Context

Workflow state lives in two places that the happy path keeps in sync: the `[workflow "<name>"]` subsection in `.git/config` (branch type, commit type, ticket, title, commit, refbranch) and the `[workflowsetup] current` pointer. When a user exits a workflow prematurely and manually checks out the workflow branch, the `current` pointer is unset or stale, and `commit`/`end` refuse to run because they rely on `HasCurrentWorkflow`.

Existing building blocks (all in `helper/repo.go`): `WorkflowExisting(branch)` checks the config subsection; `branchExists(branch)` checks local branches; `RepoConfigDefineCurrentWorkflow(wf)` sets the pointer; `RepoConfigWrite()` persists; `RepoConfigGetCurrentWorkflow(wf)` + `helper.ShowSummary` render the state. The `use` command (cmd/use.go) is the closest structural template for a new command with a `-w` flag and verification pre-run.

## Goals / Non-Goals

**Goals:**
- Re-attach `current` to a workflow the user already checked out manually, with no git state modification.
- Fail loudly and unchanged when state does not match (wrong branch, missing workflow, missing branch).

**Non-Goals:**
- Rebuilding a missing `[workflow]` subsection by reverse-parsing the branch name (failure mode A from exploration; not observed in practice).
- Fixing the general "current != checked-out branch" hole in `commit`/`end` for non-recovered flows.
- Any checkout, pull, push, or remote interaction.

## Decisions

- **Separate `recover` command, not a `use` flag.** `recover` and `use` have different failure contracts: `use` switches (checkout + pull + set current), `recover` only re-attaches config to the standing branch. A flag would blur which git actions run.
- **Require being on the workflow branch.** The whole point is "config agrees with the reality I created by hand". Recovering from another branch would recreate the current-vs-tree inconsistency that broke things. Failure message tells the user to `git checkout <branch>` first.
- **Verification order: workflow config → local branch → on-branch.** Each check fails fast with an actionable message; nothing is written until all pass. Reuses `WorkflowExisting` and `branchExists`; on-branch check compares the repo HEAD branch reference to the workflow branch.
- **Set `current` even if it is already set to another workflow.** Recover is an explicit user intent; overwriting is the desired behavior. Same semantics as `use`.
- **Print summary after write.** `ShowSummary` lets the user eyeball that ticket/type/title match what they remember, catching partially corrupted config entries without extra machinery.

## Risks / Trade-offs

- Recover trusts the `[workflow]` config entry as-is; if the entry itself is corrupted, recover happily re-attaches to it. Accepted: corruption is rare, and rebuilding from branch name was explicitly de-scoped.
- A user could recover, then manually checkout elsewhere and still hit the general current-vs-tree hole. Accepted for now; a broader consistency check is parked as a possible future change.
