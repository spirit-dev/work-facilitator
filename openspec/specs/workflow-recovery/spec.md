# Workflow-Recovery Specification

## Purpose

Enables recovery of a prematurely exited workflow: a user who has manually checked out a workflow branch can re-attach the stored workflow configuration (the `current` pointer) to that branch so that `commit` and `end` work again, without any git state modification.

## Requirements

### Requirement: Recover command sets current workflow

The system SHALL provide a `recover` command that, given a workflow name, sets that workflow as the current workflow in the repository configuration and persists the configuration, provided all verification requirements pass.

#### Scenario: Successful recovery while on the workflow branch

- **WHEN** the user runs `recover` with a workflow name that exists in the repository configuration, whose branch exists locally, and the user is checked out on that branch
- **THEN** the workflow becomes the current workflow in the persisted repository configuration
- **AND** the workflow summary is displayed
- **AND** no checkout, pull, or remote interaction is performed

#### Scenario: Recovery without branch switch

- **WHEN** the user runs `recover` for a valid workflow while checked out on a different branch
- **THEN** the command fails with a message naming the branch to check out
- **AND** the current workflow configuration is left unchanged

### Requirement: Recover requires existing workflow

The `recover` command SHALL verify the named workflow exists in the repository configuration before making any change.

#### Scenario: Unknown workflow name

- **WHEN** the user runs `recover` with a workflow name that does not exist in the repository configuration
- **THEN** the command fails and lists the existing workflows via the `list` command hint
- **AND** the current workflow configuration is left unchanged

### Requirement: Recover requires local branch

The `recover` command SHALL verify the workflow branch exists locally before making any change.

#### Scenario: Workflow branch missing locally

- **WHEN** the user runs `recover` for a workflow whose branch does not exist locally
- **THEN** the command fails
- **AND** the current workflow configuration is left unchanged

### Requirement: Recover makes no git state changes

The `recover` command SHALL NOT perform checkout, pull, branch creation, or any remote interaction.

#### Scenario: Config-only recovery

- **WHEN** `recover` completes successfully
- **THEN** only the repository configuration file has been modified
- **AND** the working tree is on the same commit and branch as before the command
