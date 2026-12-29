# Shell-Completion Specification

## Purpose

Provide dynamic shell completion for the work-facilitator CLI: tab completion of workflow names, branch types, and commit types, sourced from the local repo configuration at completion time.

## Requirements

### Requirement: Workflow name completion

The system SHALL propose existing workflow names when the user requests completion for the `-w/--work` flag of the `use`, `end`, and `recover` commands.

#### Scenario: Complete workflows on use

- **WHEN** the user types `work-facilitator use -w <TAB>`
- **THEN** the shell proposes the workflow names listed in the repo workflow configuration

#### Scenario: No workflows configured

- **WHEN** the user requests `-w` completion and the repo has no workflow subsections
- **THEN** the completion returns no proposals

### Requirement: Branch type completion

The system SHALL propose configured branch types when the user requests completion for the `branch_type` positional argument of `init` (third argument) and `initLazy` (second argument).

#### Scenario: Complete branch types on init

- **WHEN** the user types `work-facilitator init 123 "my title" <TAB>`
- **THEN** the shell proposes the branch types configured in the global configuration

#### Scenario: Complete branch types on initLazy

- **WHEN** the user types `work-facilitator initLazy 123 <TAB>`
- **THEN** the shell proposes the branch types configured in the global configuration

### Requirement: Commit type completion

The system SHALL propose configured commit types when the user requests completion for the `-c/--commit-type` flag of `init` and `initLazy`.

#### Scenario: Complete commit types

- **WHEN** the user types `work-facilitator init -c <TAB>`
- **THEN** the shell proposes the commit types configured in the global configuration

### Requirement: No bogus static suggestions

The `init` and `initLazy` commands SHALL NOT propose static placeholder arguments (such as "message") that do not match their actual positional arguments.

#### Scenario: init completion does not propose message

- **WHEN** the user requests positional completion for `init`
- **THEN** no "message" suggestion is proposed
