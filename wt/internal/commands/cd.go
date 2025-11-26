package commands

import (
	"fmt"
	"path/filepath"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/git"
	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

var cdCmd = &cobra.Command{
	Use:   "cd <branch>",
	Short: "Switch to a worktree for a given branch",
	Long: `Switch to a worktree for a given branch.
Outputs a shell command that can be evaluated: eval $(wt cd branch-name)
If the worktree doesn't exist, it will be created.`,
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
	
	cfg, err := config.LoadConfig(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	
	projectName := utils.GetProjectName(repoRoot)
	templateVars := utils.TemplateVars{
		BranchName:  branchName,
		ProjectName: projectName,
		RepoRoot:    repoRoot,
	}
	
	// Check if worktree already exists
	worktrees, err := git.ListWorktrees(repoRoot)
	if err == nil {
		for _, wt := range worktrees {
			if wt.Branch == branchName {
				// Worktree exists, navigate to it (use the shared function from navigate.go)
				return navigateToWorktree(wt.Path, cfg, templateVars)
			}
		}
	}
	
	// Worktree doesn't exist, create it
	// Use runCreate but we need to import it or call it directly
	// Since runCreate is not exported, we'll duplicate the logic or make it shared
	// For now, let's create it using the create command logic
	return createAndNavigate(branchName, repoRoot, cfg, templateVars)
}

func createAndNavigate(branchName string, repoRoot string, cfg *config.Config, templateVars utils.TemplateVars) error {
	// Expand worktree path
	worktreePath, err := utils.ExpandPath(cfg.WorktreePathTemplate, templateVars)
	if err != nil {
		return fmt.Errorf("failed to expand worktree path: %w", err)
	}
	
	// Check if worktree already exists
	if utils.PathExists(worktreePath) {
		// Worktree exists, just navigate to it
		return navigateToWorktree(worktreePath, cfg, templateVars)
	}
	
	// Create worktree directory
	if err := utils.EnsureDir(filepath.Dir(worktreePath)); err != nil {
		return fmt.Errorf("failed to create worktree directory: %w", err)
	}
	
	// Create Git worktree
	createBranch := true
	if err := git.CreateWorktree(repoRoot, branchName, worktreePath, createBranch); err != nil {
		return fmt.Errorf("failed to create git worktree: %w", err)
	}
	
	fmt.Printf("Created worktree for branch '%s' at %s\n", branchName, worktreePath)
	
	// Always navigate when using cd command
	return navigateToWorktree(worktreePath, cfg, templateVars)
}








