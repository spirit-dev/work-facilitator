# Design

## Context

`recover` (archived change `workflow-recover`) verifies workflow-in-config → local-branch → on-branch, then only re-attaches the `current` pointer. When the `[workflow "<name>"]` subsection was never written (interrupted `init`/`initLazy`), every command is stuck: `use` requires the config entry, `pause` requires a live current workflow. The branch name itself carries the missing information: with the default templates (`branch_template: '{{type}}/{{issue}}-{{summary}}'`), `fix/PLT-0-test` yields type `fix`, issue `PLT-0`, summary `test`.

Existing building blocks: `helper.Template` renders Go templates with a map; `helper.DefineCommit(branchType, typeMapping)` maps branch type to commit type; `helper.RepoConfigDefineWorkflow` writes the `[workflow]` subsection plus branch tracking config; default branch is already stored in `workflowsetup.default-branch` by `NewRepo`'s refresh logic.

## Goals / Non-Goals

**Goals:**
- `recover` recovers a workflow whose config entry is missing entirely, by retro-engineering it from the branch name.
- Zero git state modification: rebuild is config-only; the user must already stand on the branch.

**Non-Goals:**
- Creating or checking out branches when missing (user chose "only if on branch"; `use` remains the tool that creates/switches).
- Interactive refbranch selection or leaving it empty — default branch is the accepted approximation since the true merge base is unrecoverable.
- Ticket enrichment (title/ticket lookup from GitLab/Jira); summary parsed from the branch name is used as-is.

## Decisions

- **Overwrite `recover`, not a new command.** User decision: recovery covers both cases, one command. Known-workflow path unchanged; unknown-workflow path falls into rebuild instead of aborting.
- **Parse with the branch template, not hardcoded separators.** Split on `/` for the type prefix and on the first `-` after the issue segment: `type` = segment 0, remainder parsed against `{{issue}}-{{summary}}` from the end of the template. This keeps `summary` values containing `-` intact (`fix/PLT-0-add-login` → issue `PLT-0`, summary `add-login`). A branch not matching the template (wrong segment count, empty type/issue/summary) fails with a message showing the configured `branch_content` types and template.
- **Commit type via `DefineCommit`** with `global.type_mapping` — same derivation `initLazy` uses when the user does not pass one.
- **Ticketing-dependent persistence.** GitLab: ticket identifier stored as `mrref` (integer part of the issue segment); Jira: stored as `ticket` string — mirrors what `RepoConfigDefineWorkflow` writes per `RootConfig.Ticketing`.
- **refbranch = repository default branch.** Read from the `workflowsetup.default-branch` config value already maintained by `NewRepo`; no remote call.
- **Verification order for the rebuild path:** branch exists locally → HEAD on the branch → template parses. Nothing is written until all pass; every failure is actionable (checkout hint, expected branch format).

## Risks / Trade-offs

- A rebuilt `refbranch` may not be the real merge base; `pause -m` would then check out the default branch instead of the true origin. Accepted: user picked this trade-off; a comment documents it.
- Parsed `title` is the raw summary segment (no ticketing lookup), so it may differ from what `initLazy` would have stored. Accepted: display-only for now.
- Branch names created outside the tool (hand-made) usually won't match the template; recover fails loudly instead of guessing.
