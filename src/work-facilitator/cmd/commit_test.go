/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package cmd

import (
	"testing"

	"spirit-dev/work-facilitator/work-facilitator/common"
)

// saveCommitGlobals / restoreCommitGlobals isolate globals mutated by
// buildCommitMessage across tests.
var savedCommitGlobals struct {
	forceCommitArg      bool
	commitMessageCommit string
	activeBranchCommit  string
	rootConfig          common.Config
	rootRepo            common.Repo
}

func saveCommitGlobals() {
	savedCommitGlobals.forceCommitArg = forceCommitArg
	savedCommitGlobals.commitMessageCommit = commitMessageCommit
	savedCommitGlobals.activeBranchCommit = activeBranchCommit
	savedCommitGlobals.rootConfig = RootConfig
	savedCommitGlobals.rootRepo = RootRepo
}

func restoreCommitGlobals() {
	forceCommitArg = savedCommitGlobals.forceCommitArg
	commitMessageCommit = savedCommitGlobals.commitMessageCommit
	activeBranchCommit = savedCommitGlobals.activeBranchCommit
	RootConfig = savedCommitGlobals.rootConfig
	RootRepo = savedCommitGlobals.rootRepo
}

// Forced commit outside a workflow with an enforced standard: the standard
// check must be skipped (matching ai-commit -f), the message must be used
// as-is (no workflow prefix) and the branch must be the HEAD branch.
func TestBuildCommitMessageForcedOutsideWorkflow(t *testing.T) {
	saveCommitGlobals()
	defer restoreCommitGlobals()

	RootRepo = common.Repo{HasCurrentWorkflow: false}
	RootConfig = common.Config{
		EnforceStandard: true,
		CommitExpr:      "^feat: ",
		BranchExpr:      ".*",
	}
	forceCommitArg = true

	// Message violates CommitExpr and would fail TestStandard if not skipped
	buildCommitMessage("custom message", "feature-x")

	if commitMessageCommit != "custom message" {
		t.Errorf("Expected commit message 'custom message' without prefix, got '%s'", commitMessageCommit)
	}
	if activeBranchCommit != "feature-x" {
		t.Errorf("Expected active branch 'feature-x' (HEAD branch), got '%s'", activeBranchCommit)
	}
}

// Active workflow path unchanged: workflow branch and commit prefix are used
// regardless of the force flag.
func TestBuildCommitMessageInsideWorkflow(t *testing.T) {
	saveCommitGlobals()
	defer restoreCommitGlobals()

	RootRepo = common.Repo{
		HasCurrentWorkflow: true,
		CurrentWorkflowData: common.Workflow{
			Branch: "wf-branch",
			Commit: "wf: ",
		},
	}
	RootConfig = common.Config{
		EnforceStandard: true,
		CommitExpr:      "^wf: ",
		BranchExpr:      ".*",
	}
	forceCommitArg = true

	buildCommitMessage("add login", "ignored-head")

	if commitMessageCommit != "wf: add login" {
		t.Errorf("Expected commit message 'wf: add login', got '%s'", commitMessageCommit)
	}
	if activeBranchCommit != "wf-branch" {
		t.Errorf("Expected active branch 'wf-branch', got '%s'", activeBranchCommit)
	}
}

// Not forced with a compliant message: standard check runs and passes.
func TestBuildCommitMessageStandardEnforcedCompliant(t *testing.T) {
	saveCommitGlobals()
	defer restoreCommitGlobals()

	RootRepo = common.Repo{HasCurrentWorkflow: false}
	RootConfig = common.Config{
		EnforceStandard: true,
		CommitExpr:      "^feat: ",
		BranchExpr:      ".*",
	}
	forceCommitArg = false

	buildCommitMessage("feat: add login", "feature-x")

	if commitMessageCommit != "feat: add login" {
		t.Errorf("Expected commit message 'add login', got '%s'", commitMessageCommit)
	}
	if activeBranchCommit != "feature-x" {
		t.Errorf("Expected active branch 'feature-x', got '%s'", activeBranchCommit)
	}
}
