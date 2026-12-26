# Git-Operations Specification

<!--TOC-->

______________________________________________________________________

**Table of Contents**

- [Purpose](#purpose)
- [Requirements](#requirements)
  - [Requirement: Forced AI-Assisted Commit Outside a Workflow](#requirement-forced-ai-assisted-commit-outside-a-workflow)
    - [Acceptance Criteria](#acceptance-criteria)
    - [Scenario: Forced Commit on a Plain Branch](#scenario-forced-commit-on-a-plain-branch)
    - [Scenario: Forced Commit Without Push](#scenario-forced-commit-without-push)
    - [Scenario: Forced Commit With Enforced Standard](#scenario-forced-commit-with-enforced-standard)
    - [Scenario: Forced Commit Without Resolvable HEAD](#scenario-forced-commit-without-resolvable-head)
    - [Scenario: Active Workflow Takes Precedence](#scenario-active-workflow-takes-precedence)
  - [Requirement: Forced Plain Commit Outside a Workflow](#requirement-forced-plain-commit-outside-a-workflow)
    - [Acceptance Criteria](#acceptance-criteria-1)
    - [Scenario: Forced Plain Commit on a Plain Branch](#scenario-forced-plain-commit-on-a-plain-branch)
    - [Scenario: Forced Plain Commit Without Push](#scenario-forced-plain-commit-without-push)
    - [Scenario: Forced Plain Commit With Enforced Standard](#scenario-forced-plain-commit-with-enforced-standard)
    - [Scenario: Forced Plain Commit Without Resolvable HEAD](#scenario-forced-plain-commit-without-resolvable-head)
    - [Scenario: Active Workflow Takes Precedence](#scenario-active-workflow-takes-precedence-1)

______________________________________________________________________

<!--TOC-->

## Purpose

Defines the behavior of forced commits (`ai-commit -f` and `commit -f`) when the repository has no active workflow, so users can generate or write commit messages and push them on any branch without starting a workflow.

## Requirements

### Requirement: Forced AI-Assisted Commit Outside a Workflow

**User Story:** As a developer, I want to run `work-facilitator ai-commit -f` on a branch with no active workflow, so that I can commit with an AI-generated message without starting a workflow.

The system SHALL complete the full commit-and-push flow when `-f` is used outside an active workflow, operating on the current git branch. Standard validation SHALL be skipped when the commit is forced, and both commit commands SHALL resolve branch context identically.

#### Acceptance Criteria

1. WHEN user runs `work-facilitator ai-commit -f` and no current workflow exists THEN system SHALL complete the commit and push flow instead of exiting
2. WHEN no current workflow exists THEN system SHALL resolve the current git branch and use it as the branch context for AI message generation
3. WHEN no current workflow exists and the commit standard is enforced THEN system SHALL skip standard validation, matching the plain `commit -f` behavior
4. WHEN no current workflow exists and push is requested THEN system SHALL push the current git branch to the remote
5. WHEN no current workflow exists and the repository has no resolvable HEAD (e.g., empty repository) THEN system SHALL fail with a clear error instead of pushing an invalid refspec
6. WHEN a current workflow exists THEN system SHALL behave exactly as without `-f` (workflow branch and commit prefix used)

#### Scenario: Forced Commit on a Plain Branch

- **WHEN** a developer on branch `feature-x` with no active workflow stages changes and runs `work-facilitator ai-commit -f`
- **THEN** the system generates an AI commit message using `feature-x` as branch context
- **AND** after the developer accepts the message, the system commits and pushes `feature-x` to the remote

#### Scenario: Forced Commit Without Push

- **WHEN** a developer with no active workflow runs `work-facilitator ai-commit -f -n`
- **THEN** the system generates, commits with the AI message, and does NOT push

#### Scenario: Forced Commit With Enforced Standard

- **WHEN** `enforce_standard: true` is configured and a developer on branch `main` with no active workflow runs `work-facilitator ai-commit -f`
- **THEN** the system skips standard validation and commits the accepted AI message as given

#### Scenario: Forced Commit Without Resolvable HEAD

- **WHEN** a developer runs `work-facilitator ai-commit -f` in a repository with no commits
- **THEN** the system reports a clear error and exits without committing or pushing

#### Scenario: Active Workflow Takes Precedence

- **WHEN** a developer runs `ai-commit` inside an active workflow
- **THEN** the system uses the workflow branch and commit prefix as before
- **AND** behavior is unchanged relative to running without `-f`

### Requirement: Forced Plain Commit Outside a Workflow

**User Story:** As a developer, I want to run `work-facilitator commit -f <message>` on a branch with no active workflow, so that I can commit a hand-written message without starting a workflow, exactly as `ai-commit -f` allows.

The system SHALL complete the full commit-and-push flow of the `commit` command when `-f` is used outside an active workflow, operating on the current git branch with the same resolution rules as `ai-commit -f`.

#### Acceptance Criteria

1. WHEN user runs `work-facilitator commit -f <message>` and no current workflow exists THEN system SHALL complete the commit and push flow instead of exiting
2. WHEN no current workflow exists THEN system SHALL resolve the current git branch and use it as the branch context, and SHALL NOT prepend any workflow commit prefix to the message
3. WHEN no current workflow exists and the commit standard is enforced THEN system SHALL NOT validate the message against the standard, matching `ai-commit -f` behavior
4. WHEN no current workflow exists and push is requested THEN system SHALL push the current git branch to the remote
5. WHEN no current workflow exists and the repository has no resolvable HEAD (e.g., empty repository) THEN system SHALL fail with a clear error instead of committing or pushing an invalid refspec
6. WHEN a current workflow exists THEN system SHALL behave exactly as without `-f` (workflow branch and commit prefix used)

#### Scenario: Forced Plain Commit on a Plain Branch

- **WHEN** a developer on branch `feature-x` with no active workflow runs `work-facilitator commit -f "feat: add login"`
- **THEN** the system commits the message without a workflow prefix and pushes `feature-x` to the remote
- **AND** the system displays success

#### Scenario: Forced Plain Commit Without Push

- **WHEN** a developer with no active workflow runs `work-facilitator commit -f -n "chore: cleanup"`
- **THEN** the system commits the message but does NOT push

#### Scenario: Forced Plain Commit With Enforced Standard

- **WHEN** `enforce_standard: true` is configured and a developer with no active workflow runs `work-facilitator commit -f "custom message"`
- **THEN** the system commits the message as given without validating it against the standard

#### Scenario: Forced Plain Commit Without Resolvable HEAD

- **WHEN** a developer runs `work-facilitator commit -f "message"` in a repository with no commits
- **THEN** the system reports a clear error and exits without committing or pushing

#### Scenario: Active Workflow Takes Precedence

- **WHEN** a developer runs `commit` inside an active workflow
- **THEN** the system uses the workflow branch and commit prefix as before
- **AND** behavior is unchanged relative to running without `-f`
