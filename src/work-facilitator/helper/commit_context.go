/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package helper

import c "spirit-dev/work-facilitator/work-facilitator/common"

// ResolveEffectiveCommitContext returns the branch and workflow pre-message
// prefix used by commit and ai-commit. Inside a workflow both come from the
// workflow data; outside, the branch is the given current git HEAD branch and
// there is no prefix.
func ResolveEffectiveCommitContext(repo c.Repo, headBranch string) (branch, preMessage string) {
	if repo.HasCurrentWorkflow {
		return repo.CurrentWorkflowData.Branch, repo.CurrentWorkflowData.Commit
	}
	return headBranch, ""
}
