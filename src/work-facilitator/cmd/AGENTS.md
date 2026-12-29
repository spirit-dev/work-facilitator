# AGENTS.md — cmd

## Purpose

Cobra CLI commands for work-facilitator: aiCommit, commit, init, list, open, pause, recover, status, use, completion, end, version.

## Ownership

- This package owns all user-facing CLI command definitions and flags
- Business logic that outlives a command belongs in `helper/`, `ai/`, or `ticketing/`

## Local Contracts

- Cobra pattern: commands define `Use`, `Short`, `Long`; setup goes in `PreRun`, execution in `Run`
- Config access via `helper.NewConfig()` (Viper, `~/.workflow.yaml`)
- Error handling: `log.Fatalln()` fatal, `log.Warningln()` warning, `log.Debugln()` debug
- Copyright header on all files

## Work Guidance

- New commands go in one file per command, named after the command
- Keep flags and UX consistent with existing commands (e.g. `initLazy.go` variants)
- `-f/--force-commit` on `ai-commit`/`commit` bypasses the not-in-workflow check; on `ai-commit` it also bypasses commit/branch standard compliance (`EnforceStandard` validation)
- Dynamic completion: `use`/`end`/`recover` register `helper.CompleteWorkflowNames` on `-w`; `init`/`initLazy` use `helper.AtPosition` + `CompleteBranchTypes` for `branch_type` (positions 2 and 1) and `CompleteCommitTypes` on `-c`. Do not add static `ValidArgs` to these commands — they shadow `ValidArgsFunction`; sources come from the `RootConfig`/`RootRepo` built in each file's `init()`

## Verification

- `cd src/work-facilitator && go test -v -run TestName ./cmd` (existing tests: aiCommit, commit, recover)

## Child DOX Index

None. All command files live flat in this directory.
