# Spec Delta

## MODIFIED Requirements

### Requirement: Recover requires existing workflow

The `recover` command SHALL verify the named workflow exists in the repository configuration before making any change. When the workflow does not exist, the command SHALL attempt the rebuild flow defined by the `workflow-rebuild` capability instead of aborting; it SHALL abort only when that flow fails, reporting the existing workflows via the `list` command hint on failure.

#### Scenario: Unknown workflow name

- **WHEN** the user runs `recover` with a workflow name that does not exist in the repository configuration and the rebuild flow cannot complete (unparseable branch name, branch missing locally, or user not on the branch)
- **THEN** the command fails and lists the existing workflows via the `list` command hint
- **AND** the current workflow configuration is left unchanged

#### Scenario: Unknown workflow name with successful rebuild

- **WHEN** the user runs `recover` with a workflow name that does not exist in the repository configuration and the rebuild flow succeeds
- **THEN** the command completes with the workflow attached as current, as specified by the `workflow-rebuild` capability
