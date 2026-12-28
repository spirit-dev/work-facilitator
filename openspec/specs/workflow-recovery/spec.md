# Workflow-Rebuild Specification

## Purpose

Enables rebuilding a missing workflow configuration from the branch name when the user stands on that branch, so that a prematurely exited workflow becomes usable again without recreating it by hand.

## Requirements

### Requirement: Recover rebuilds unknown workflow from branch name

The system SHALL, when `recover` is invoked with a workflow name that does not exist in the repository configuration, rebuild the workflow configuration by parsing the branch name according to the configured branch template, deriving the commit type from the configured type mapping, and setting the merge-base branch to the repository default branch; the rebuilt configuration SHALL be persisted and set as the current workflow, provided the user is checked out on that branch.

#### Scenario: Successful rebuild while on the workflow branch

- **WHEN** the user runs `recover` with a workflow name that does not exist in the repository configuration, the branch exists locally, and the user is checked out on that branch
- **THEN** a workflow configuration subsection is created from the branch name: branch type and ticket identifier parsed according to the configured branch template, commit type derived from the configured type mapping, merge-base branch set to the repository default branch
- **AND** the workflow becomes the current workflow in the persisted repository configuration
- **AND** the workflow summary is displayed
- **AND** no checkout, pull, or remote interaction is performed

#### Scenario: Unparseable branch name

- **WHEN** the branch name does not match the configured branch template
- **THEN** the command fails with a message explaining the expected branch format
- **AND** no workflow configuration is created

#### Scenario: Rebuild rejected when not on the branch

- **WHEN** the user runs `recover` with an unknown workflow while checked out on a different branch
- **THEN** the command fails with a message naming the branch to check out
- **AND** no workflow configuration is created and the current workflow is left unchanged

### Requirement: Rebuild requires local branch

The rebuild flow SHALL verify the workflow branch exists locally before writing any configuration.

#### Scenario: Unknown workflow and branch missing locally

- **WHEN** the user runs `recover` with a workflow name that does not exist in the repository configuration and whose branch does not exist locally
- **THEN** the command fails
- **AND** no workflow configuration is created and the current workflow is left unchanged
