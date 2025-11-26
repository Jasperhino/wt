package commands

import (
	"fmt"

	"github.com/jasper/wt/internal/git"
	"github.com/spf13/cobra"
)

var cdCmd = &cobra.Command{
	Use:   "cd <branch>",
	Short: "Get the path to a worktree",
	Long: `Print the path to a worktree for a given branch.
Useful for shell integration: cd $(wt cd branch-name)`,
	Args: cobra.ExactArgs(1),
	RunE: runCD,
}

func init() {
	rootCmd.AddCommand(cdCmd)
}

func runCD(cmd *cobra.Command, args []string) error {
	branchName := args[0]
	
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}
	
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}
	
	for _, wt := range worktrees {
		if wt.Branch == branchName {
			fmt.Println(wt.Path)
			return nil
		}
	}
	
	return fmt.Errorf("worktree for branch '%s' not found", branchName)
}







