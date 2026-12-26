/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package helper

import (
	"testing"

	"spirit-dev/work-facilitator/work-facilitator/common"
)

func TestResolveEffectiveCommitContext(t *testing.T) {
	// Outside a workflow: branch comes from current git HEAD, no pre-message
	t.Run("outside workflow uses HEAD branch and empty pre-message", func(t *testing.T) {
		repo := common.Repo{HasCurrentWorkflow: false}
		branch, preMessage := ResolveEffectiveCommitContext(repo, "feature-x")
		if branch != "feature-x" {
			t.Errorf("Expected branch 'feature-x', got '%s'", branch)
		}
		if preMessage != "" {
			t.Errorf("Expected empty preMessage, got '%s'", preMessage)
		}
	})

	// Inside a workflow: branch and pre-message come from workflow data
	// (regression guard: -f must not change the workflow path)
	t.Run("inside workflow uses workflow data", func(t *testing.T) {
		repo := common.Repo{
			HasCurrentWorkflow: true,
			CurrentWorkflowData: common.Workflow{
				Branch: "wf-branch",
				Commit: "wf-prefix: ",
			},
		}
		branch, preMessage := ResolveEffectiveCommitContext(repo, "ignored-head")
		if branch != "wf-branch" {
			t.Errorf("Expected branch 'wf-branch', got '%s'", branch)
		}
		if preMessage != "wf-prefix: " {
			t.Errorf("Expected preMessage 'wf-prefix: ', got '%s'", preMessage)
		}
	})
}
