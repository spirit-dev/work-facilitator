# Tasks

## 1. Recover command

- [x] 1.1 Create `src/work-facilitator/cmd/recover.go` following the `use.go` pattern: Cobra command `recover` with `-w/--work` flag (worklist in flag help, as in `use`), PreRun loading `RootConfig`/`RootRepo`, copyright header.
- [x] 1.2 Implement pre-run verifications in order, failing fast with actionable messages: workflow exists in config (`helper.WorkflowExisting`, hint `list` on failure), local branch exists, HEAD is on the workflow branch (message names the branch to checkout).
- [x] 1.3 Implement run: `helper.RepoConfigDefineCurrentWorkflow(workUseArg)`, `helper.RepoConfigWrite()`, then `helper.RepoConfigGetCurrentWorkflow` + `helper.ShowSummary` and goodbye display; no checkout, pull, or remote calls.
- [x] 1.4 Register the command in `init()` of `recover.go`.

## 2. Tests

- [x] 2.1 Add `recover_test.go` covering: success when on the branch (current set, config persisted, no git state change), failure when on a different branch, failure when workflow unknown, failure when branch missing locally.

## 3. Docs and validation

- [x] 3.1 Document the `recover` command in `README.md` (usage, when to use vs `use`).
- [x] 3.2 Run `make test-dev` and `gofmt`; fix findings.
