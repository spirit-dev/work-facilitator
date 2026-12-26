# Tasks

<!--TOC-->

______________________________________________________________________

**Table of Contents**

- [1. Shared branch resolution helper](#1-shared-branch-resolution-helper)
- [2. Forced `commit` parity](#2-forced-commit-parity)
- [3. Tests for forced behavior outside a workflow](#3-tests-for-forced-behavior-outside-a-workflow)
- [4. Documentation and validation](#4-documentation-and-validation)

______________________________________________________________________

<!--TOC-->

## 1. Shared branch resolution helper

- [ ] 1.1 Move `resolveEffectiveCommitContext` from `cmd/aiCommit.go` to `helper` as an exported helper (e.g. `helper.ResolveEffectiveCommitContext(repo common.Repo, headBranch string) (branch, preMessage string)`) and update `aiCommit.go` to call it; behavior unchanged. Verify: `go build ./...` passes and existing `aiCommit` tests pass (`cd src/work-facilitator && go test ./cmd/ ./helper/`).

## 2. Forced `commit` parity

- [ ] 2.1 In `cmd/commit.go` PreRun: gate the `TestStandard` call on `!forceCommitArg` (matching `aiCommit.go:146`) and resolve branch/prefix via the shared helper — HEAD branch and empty prefix when no workflow, workflow data otherwise; read `CurrentWorkflowData` only when a workflow exists. Verify: unit test asserting PreRun does not fail standard validation with `-f` outside a workflow and an enforced standard.
- [ ] 2.2 In `cmd/commit.go` Run: push the resolved branch instead of `RootRepo.CurrentWorkflowData.Branch`. Verify: test or code review showing `RepoPush` receives the HEAD branch in the forced-outside-workflow path.
- [ ] 2.3 Update the `--force-commit` flag help text on `commit` to match `ai-commit` ("Force the commit if we are not in a workflow"). Verify: `go run . commit --help` shows the updated text.

## 3. Tests for forced behavior outside a workflow

- [ ] 3.1 Add `cmd/commit_test.go` cases covering: forced commit outside workflow completes flow with HEAD branch context and no prefix; standard validation skipped when forced; active workflow path unchanged. Follow existing test patterns in `aiCommit_test.go`. Verify: `cd src/work-facilitator && go test -v -run TestCommit ./cmd/`.
- [ ] 3.2 Add/adjust helper test for `ResolveEffectiveCommitContext` covering both workflow and no-workflow branches. Verify: `cd src/work-facilitator && go test -v -run TestResolveEffectiveCommitContext ./helper/`.

## 4. Documentation and validation

- [ ] 4.1 Document the forced `commit` behavior (`-f` outside a workflow: HEAD branch, no prefix, no standard check) in `README.md` next to the existing `commit`/`ai-commit` docs. Verify: README section present and `markdownlint` passes via pre-commit hooks.
- [ ] 4.2 Run the full verification: `make test-dev` and `openspec validate --change commit-force-parity --strict`. Verify: all tests green and validation passes.
