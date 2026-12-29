# Tasks

## 1. Completion helper

- [x] 1.1 Create `helper/complete.go` with `CompleteWorkflowNames`, `CompleteBranchTypes`, `CompleteCommitTypes`; defensive nil/empty checks, never fatal. Verify: `go build ./...` passes.
- [x] 1.2 Add unit tests in `helper/complete_test.go` covering empty and populated sources. Verify: `go test ./helper/ -run TestComplete -v` passes.

## 2. Workflow completion wiring

- [x] 2.1 Register workflow completion on `-w/--work` in `cmd/use.go`, `cmd/end.go`, `cmd/recover.go` via `RegisterFlagCompletionFunc`. Verify: `work-facilitator __complete use -w ""` lists worklist entries in a repo with workflows.

## 3. init / initLazy completion wiring

- [x] 3.1 Remove static `ValidArgs` from `cmd/init.go` and `cmd/initLazy.go`; keep `Args: ExactArgs`. Verify: `go build ./...` passes.
- [x] 3.2 Add `ValidArgsFunction` (branch_type position) and `-c` flag completion to both commands. Verify: `work-facilitator __complete init 123 "title" ""` and `__complete initLazy -c ""` list configured types.

## 4. Integration verification and docs

- [x] 4.1 Run full test suite. Verify: `make test-dev` passes.
- [x] 4.2 Update README completion section to document dynamic completions and regeneration via `work-facilitator completion <shell>`. Verify: documented commands run as written.
- [x] 4.3 Update `src/work-facilitator/helper/AGENTS.md` and `src/work-facilitator/cmd/AGENTS.md` if the new helper or wiring changes their described contracts. Verify: DOX pass complete.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
