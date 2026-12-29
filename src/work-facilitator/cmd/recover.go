/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package cmd

import (
	"fmt"
	"strconv"
	"strings"

	c "spirit-dev/work-facilitator/work-facilitator/common"
	"spirit-dev/work-facilitator/work-facilitator/helper"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	// Cmd Args
	workRecoverArg string

	// local
)

// recoverCmd represents the recover command
var recoverCmd = &cobra.Command{
	Use:    "recover",
	Short:  "Recover an existing workflow state",
	Long:   "Recover an existing workflow state",
	PreRun: recoverPreRunCommand,
	Run:    recoverCommand,
}

func recoverPreRunCommand(cmd *cobra.Command, args []string) {
	helper.WelcomeDisplay()
	RootConfig = helper.NewConfig()
	RootRepo = helper.NewRepo(RootConfig)

	log.Debug("pre run recover")
	helper.SpinStartDisplay("Verifications - recover...")

	work, err := resolveRecoverWork()
	if err != nil {
		helper.SpinStopDisplay("warning")
		log.Warningln(err.Error())
		log.Fatalln("Recovery aborted. No change has been made.")
	}
	workRecoverArg = work

	if err := verifyRecover(workRecoverArg); err != nil {
		helper.SpinStopDisplay("warning")
		log.Warningln(err.Error())
		log.Fatalln("Recovery aborted. No change has been made.")
	}

	helper.SpinUpdateDisplay("Verifications")
	helper.SpinStopDisplay("success")
}

// resolveRecoverWork returns the workflow to recover: the -w flag when given,
// otherwise the current branch. The implicit current-branch form is rejected
// on the default branch, where no workflow can stand.
func resolveRecoverWork() (string, error) {
	if workRecoverArg != c.NOTGIVEN {
		return workRecoverArg, nil
	}
	branch := helper.RepoHead().Name().Short()
	if branch == RootRepo.DefaultBranch {
		return "", fmt.Errorf("You are on the default branch '%s': no workflow to recover.\nCheckout a workflow branch first, or pass one explicitly:\n#> %s recover -w <workflow>", branch, RootConfig.ScriptName)
	}
	log.Debugf("recover: no -w given, using current branch '%s'", branch)
	return branch, nil
}

// verifyRecover checks that the workflow can be recovered. A known workflow
// follows the strict path: exists in config, branch exists locally, HEAD on
// branch. An unknown workflow falls into the rebuild verification: branch
// exists locally, HEAD on branch, branch name parses against the configured
// template. It returns an actionable error and touches no state on failure.
func verifyRecover(work string) error {
	if !helper.WorkflowExisting(work) {
		if err := verifyRebuild(work); err != nil {
			return fmt.Errorf("%s\nEnsure the workflow exists using the command:\n#> %s list", err.Error(), RootConfig.ScriptName)
		}
		return nil
	}
	if !helper.RepoBranchExists(work) {
		return fmt.Errorf("Branch '%s' does not exist locally.\nCreate it using the command:\n#> %s use -w %s", work, RootConfig.ScriptName, work)
	}
	if helper.RepoHead().Name() != helper.RepoGetBranchRef(work) {
		return fmt.Errorf("You are not on the workflow branch '%s'.\nCheckout it first:\n#> git checkout %s", work, work)
	}
	return nil
}

// verifyRebuild checks that a workflow missing from the configuration can be
// rebuilt from the branch name: the branch exists locally, HEAD stands on it
// and the branch name matches the configured branch template. Nothing is
// written until all checks pass.
func verifyRebuild(work string) error {
	if !helper.RepoBranchExists(work) {
		return fmt.Errorf("Branch '%s' does not exist locally.\nCannot rebuild a workflow from a missing branch.\nCreate it using the command:\n#> %s use -w %s", work, RootConfig.ScriptName, work)
	}
	if helper.RepoHead().Name() != helper.RepoGetBranchRef(work) {
		return fmt.Errorf("You are not on the workflow branch '%s'.\nCheckout it first to rebuild its workflow:\n#> git checkout %s", work, work)
	}
	if _, err := parseBranchName(work, RootConfig); err != nil {
		return fmt.Errorf("Branch name '%s' does not match the configured branch template '%s' (expected types %s).\n%s", work, RootConfig.BranchTemplate, RootConfig.BranchContentStr, err.Error())
	}
	return nil
}

// parseBranchName retro-engineers a workflow from a branch name using the
// configured branch template: the type prefix is split on the template
// separator, the remainder is parsed as issue-summary. A leading issue key
// without digits (e.g. 'PLT') is joined with the following numeric segment so
// 'fix/PLT-0-add-login' yields issue 'PLT-0' and summary 'add-login'.
func parseBranchName(branch string, cfg c.Config) (c.Workflow, error) {
	// Separators are derived from the template between its placeholders
	typeSep := templateSeparator(cfg.BranchTemplate, "type", "issue")
	issueSep := templateSeparator(cfg.BranchTemplate, "issue", "summary")
	if typeSep == "" || issueSep == "" {
		return c.Workflow{}, fmt.Errorf("Unsupported branch template '%s'.", cfg.BranchTemplate)
	}

	typeAndRest := strings.SplitN(branch, typeSep, 2)
	if len(typeAndRest) != 2 {
		return c.Workflow{}, fmt.Errorf("Branch name does not start with a type followed by '%s'.", typeSep)
	}
	branchType, remainder := typeAndRest[0], typeAndRest[1]

	parts := strings.Split(remainder, issueSep)
	issue := parts[0]
	// Issue key like 'PLT' carries no digit: the issue is 'PLT-<numeric>'
	if !strings.ContainsAny(issue, "0123456789") && len(parts) >= 2 {
		issue = issue + issueSep + parts[1]
		parts = parts[1:]
	}
	summary := strings.Join(parts[1:], issueSep)

	validType := false
	for _, t := range cfg.BranchContent {
		if branchType == t {
			validType = true
			break
		}
	}
	if !validType {
		return c.Workflow{}, fmt.Errorf("Branch type '%s' is not part of the expected types %s.", branchType, cfg.BranchContentStr)
	}
	if issue == "" || summary == "" {
		return c.Workflow{}, fmt.Errorf("Branch name does not carry an issue and a summary separated by '%s'.", issueSep)
	}

	commitType := helper.DefineCommit(branchType, cfg.TypeMapping)
	commit := helper.Template(cfg.CommitTemplate, map[string]interface{}{
		"type":  commitType,
		"issue": issue,
	})

	// GitLab stores the merge request reference as an integer; Jira keeps
	// the ticket key as-is (mirrors RepoConfigDefineWorkflow persistence)
	issueInt := 0
	if i, err := strconv.Atoi(issue); err == nil {
		issueInt = i
	} else if digits := digitPart(issue); digits != "" {
		issueInt, _ = strconv.Atoi(digits)
	}

	return c.Workflow{
		CurrentWork: branch,
		BranchType:  branchType,
		CommitType:  commitType,
		Issue:       issueInt,
		Ticket:      issue,
		Title:       summary,
		Commit:      commit,
		Branch:      branch,
	}, nil
}

// templateSeparator extracts the literal text between two placeholders of a
// Go template, e.g. 'type' and 'issue' in '{{type}}/{{issue}}-{{summary}}'.
func templateSeparator(template, from, to string) string {
	start := strings.Index(template, "{{"+from+"}}")
	end := strings.Index(template, "{{"+to+"}}")
	if start == -1 || end == -1 || end < start {
		return ""
	}
	sep := template[start+len(from)+4 : end]
	if sep == "" {
		return ""
	}
	return sep
}

// digitPart returns the last group of digits in a string (e.g. 'PLT-0' -> '0').
func digitPart(s string) string {
	digits := ""
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits += string(r)
		} else {
			digits = ""
		}
	}
	return digits
}

func recoverCommand(cmd *cobra.Command, args []string) {
	log.Debug("run recover")
	helper.SpinStartDisplay("Config update...")

	applyRecover(workRecoverArg)

	helper.SpinStopDisplay("success")

	// Say GoodBye
	helper.ByeByeDisplay()
}

// applyRecover re-attaches the workflow state to the standing branch and
// displays the summary. A workflow missing from the configuration is rebuilt
// from the branch name first, with the repository default branch as
// refbranch — the true merge base is unrecoverable after a crash. The user
// already did the git work by hand: no checkout, no pull, no remote interaction.
func applyRecover(work string) {
	if !helper.WorkflowExisting(work) {
		wf, err := parseBranchName(work, RootConfig)
		if err != nil {
			helper.SpinStopDisplay("fail")
			log.Fatalln(err)
		}
		wf.RefBranch = RootRepo.DefaultBranch
		helper.RepoConfigDefineWorkflow(RootConfig, wf)
	} else {
		helper.RepoConfigDefineCurrentWorkflow(work)
	}
	helper.RepoConfigWrite()

	latestWf := helper.RepoConfigGetCurrentWorkflow(work)

	helper.ShowSummary(RootConfig, latestWf)
}

func init() {
	rootCmd.AddCommand(recoverCmd)

	helper.Quiet = true // Ensure the first call to newconfig is done quietly
	RootConfig = helper.NewConfig()
	RootRepo := helper.NewRepo(RootConfig)
	helper.Quiet = false // Ensure to reset the value

	var worklistStr string
	for _, w := range RootRepo.Worklist {
		worklistStr += "\t - " + w + "\n"
	}

	recoverCmd.Flags().StringVarP(&workRecoverArg, "work", "w", c.NOTGIVEN, "Work to recover (default: current branch when not on the default branch)\n"+worklistStr)
	recoverCmd.RegisterFlagCompletionFunc("work", helper.CompleteWorkflowNames(RootRepo.Worklist))
}
