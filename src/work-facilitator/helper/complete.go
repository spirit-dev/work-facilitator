/*
Copyright © 2024 Jean Bordat bordat.jean@gmail.com
*/
package helper

import (
	"strings"

	"github.com/spf13/cobra"
)

// CompleteFunc matches cobra's dynamic completion function signature.
type CompleteFunc = cobra.CompletionFunc

// CompleteWorkflowNames returns a flag-completion function proposing workflow
// names from the given repo worklist. Empty or nil worklist yields no proposals.
func CompleteWorkflowNames(worklist []string) CompleteFunc {
	return completeFromList(worklist)
}

// CompleteBranchTypes returns a completion function proposing branch types
// configured in the global configuration. Empty or nil list yields no proposals.
func CompleteBranchTypes(branchTypes []string) CompleteFunc {
	return completeFromList(branchTypes)
}

// CompleteCommitTypes returns a completion function proposing commit types
// configured in the global configuration. Empty or nil list yields no proposals.
func CompleteCommitTypes(commitTypes []string) CompleteFunc {
	return completeFromList(commitTypes)
}

// AtPosition restricts a positional-completion function to a single argument
// index (0-based); other positions yield no proposals.
func AtPosition(pos int, fn CompleteFunc) CompleteFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != pos {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return fn(cmd, args, toComplete)
	}
}

// completeFromList filters items by the toComplete prefix. Never fails a shell
// line: any empty source yields zero proposals.
func completeFromList(items []string) CompleteFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		var out []string
		for _, item := range items {
			if strings.HasPrefix(item, toComplete) {
				out = append(out, item)
			}
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}
