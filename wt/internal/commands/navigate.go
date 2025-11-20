package commands

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/git"
	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

// handleBranchCommand handles the shortcut command: wt <branch>
// If worktree exists, navigate to it and open editor. Otherwise, create it.
func handleBranchCommand(cmd *cobra.Command, args []string) error {
	branchName := args[0]
	
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}
	
	cfg, err := config.LoadConfig(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	
	projectName := utils.GetProjectName(repoRoot)
	templateVars := utils.TemplateVars{
		BranchName:  branchName,
		ProjectName: projectName,
		RepoRoot:    repoRoot,
	}
	
	// Check if worktree already exists by looking at actual worktrees
	worktrees, err := git.ListWorktrees(repoRoot)
	if err == nil {
		for _, wt := range worktrees {
			// Match by branch name (path might differ due to sanitization)
			if wt.Branch == branchName {
				// Worktree exists, navigate to it and open editor
				return navigateToWorktree(wt.Path, cfg, templateVars)
			}
		}
	}
	
	// Worktree doesn't exist, create it
	return runCreate(cmd, args)
}

// navigateToWorktree changes directory to the worktree and opens the editor
// Outputs the path to stderr in a special format that shell wrappers can detect
func navigateToWorktree(worktreePath string, cfg *config.Config, templateVars utils.TemplateVars) error {
	fmt.Printf("Worktree already exists at %s\n", worktreePath)
	fmt.Printf("Navigating to worktree...\n")
	
	// Output navigation command to stderr (for shell wrapper to detect and execute)
	// Format: WT_NAVIGATE:/path/to/worktree
	fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", worktreePath)
	
	// Open editor if configured
	if cfg.OpenEditor != "" {
		editorCmd := utils.ExpandCommand(cfg.OpenEditor, templateVars)
		fmt.Printf("Opening editor: %s\n", editorCmd)
		
		// Run editor command in the worktree directory
		cmd := exec.Command("sh", "-c", editorCmd)
		cmd.Dir = worktreePath
		// Don't capture stdout/stderr - let editor use terminal
		cmd.Stdin = nil
		
		// Run editor in background (don't wait for it)
		if err := cmd.Start(); err != nil {
			fmt.Printf("Warning: Failed to start editor: %v\n", err)
		} else {
			// Release the process so it can continue independently
			_ = cmd.Process.Release()
		}
	}
	
	return nil
}

