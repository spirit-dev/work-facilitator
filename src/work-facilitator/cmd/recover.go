/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package cmd

import (
	"fmt"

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

	if err := verifyRecover(workRecoverArg); err != nil {
		helper.SpinStopDisplay("warning")
		log.Warningln(err.Error())
		log.Fatalln("Recovery aborted. No change has been made.")
	}

	helper.SpinUpdateDisplay("Verifications")
	helper.SpinStopDisplay("success")
}

// verifyRecover checks, in order, that the workflow exists in the repository
// configuration, that its branch exists locally and that HEAD stands on that
// branch. It returns an actionable error and touches no state on failure.
func verifyRecover(work string) error {
	if !helper.WorkflowExisting(work) {
		return fmt.Errorf("Workflow '%s' does not exist.\nEnsure it exists using the command:\n#> %s list", work, RootConfig.ScriptName)
	}
	if !helper.RepoBranchExists(work) {
		return fmt.Errorf("Branch '%s' does not exist locally.\nCreate it using the command:\n#> %s use -w %s", work, RootConfig.ScriptName, work)
	}
	if helper.RepoHead().Name() != helper.RepoGetBranchRef(work) {
		return fmt.Errorf("You are not on the workflow branch '%s'.\nCheckout it first:\n#> git checkout %s", work, work)
	}
	return nil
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
// displays the summary. The user already did the git work by hand: no
// checkout, no pull, no remote interaction.
func applyRecover(work string) {
	helper.RepoConfigDefineCurrentWorkflow(work)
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

	recoverCmd.Flags().StringVarP(&workRecoverArg, "work", "w", c.NOTGIVEN, "Work to recover \n"+worklistStr)
}
