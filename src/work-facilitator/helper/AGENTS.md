# AGENTS.md — helper

## Purpose

Shared helpers: Viper config (`config.go`), display, git hooks (`hooks.go`), repo management (`repo.go`), gitignore handling (`ignore.go`), shared commit context resolution (`commit_context.go`), shell completion (`complete.go`).

## Ownership

- This package owns cross-cutting utilities used by `cmd/`, `ai/`, `ticketing/`
- Config contract: Viper-based, file at `~/.workflow.yaml`, entry point `helper.NewConfig()`

## Local Contracts

- Error handling: `log.Fatalln()` fatal, `log.Warningln()` warning, `log.Debugln()` debug
- Copyright header on all files; gofmt formatting

## Work Guidance

- Keep helpers provider- and command-agnostic; anything specific to a command belongs in `cmd/`
- `ResolveEffectiveCommitContext` (`commit_context.go`) is the single source of truth for branch/pre-message resolution used by both `commit` and `ai-commit`; do not duplicate this logic in `cmd/`
- SSH auth (`repo.go`): explicit key via `global.ssh_key_id`, else fallback to `~/.ssh` default keys (id_ed25519/id_ecdsa/id_rsa), else go-git default (ssh agent); never fatal when no key is found
- Completion (`complete.go`): `CompleteWorkflowNames`, `CompleteBranchTypes`, `CompleteCommitTypes` return cobra completion closures over a source list; `AtPosition` restricts a completion to one positional index. Completion must never fail a shell line — no `log.Fatalln` in these paths, empty source yields zero proposals

## Verification

- `cd src/work-facilitator && go test -v ./work-facilitator/helper` (existing tests: hooks, ignore, complete)

## Child DOX Index

None. Helper files live flat in this directory.
