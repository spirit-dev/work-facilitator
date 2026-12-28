# Tasks

## 1. Rebuild logic in recover
- [x] 1.1 Extract the branch-name parser into a testable function in `src/work-facilitator/cmd/recover.go`: given a branch name and `RootConfig.BranchTemplate`/`BranchContent`/`TypeMapping`, return the `common.Workflow` (type, issue/ticket, title/summary, commit type, branch) or an error when the name does not match the template.
- [x] 1.2 Rework `verifyRecover` into two paths: workflow known → existing strict verification (unchanged); workflow unknown → rebuild verification (branch exists locally, HEAD on the branch, template parses), each failing fast with actionable messages (checkout hint, expected branch format from `branch_content`).
- [x] 1.3 Implement the rebuild run: build `common.Workflow` with refbranch = default branch from `workflowsetup.default-branch`, call `helper.RepoConfigDefineWorkflow` + `helper.RepoConfigWrite`, then `helper.RepoConfigGetCurrentWorkflow` + `helper.ShowSummary`; no checkout, pull, or remote calls.
- [x] 1.4 Update the unknown-workflow failure message to hint at the expected branch format and `list` command.

## 2. Tests
- [x] 2.1 Extend `recover_test.go` covering the rebuild path: successful rebuild while on the branch (config section created, current persisted, no git state change), failure when not on the branch, failure when branch missing locally, failure when branch name does not match the template, and the unchanged known-workflow success path.

## 3. Docs and validation
- [x] 3.1 Update the `recover` section in `README.md`: document the rebuild fallback, its limits (template match, default-branch refbranch), and when to use vs `use`.
- [x] 3.2 Run `make test-dev` and `gofmt`; fix findings.
