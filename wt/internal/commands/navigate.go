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
// Outputs shell command to stdout that can be evaluated: eval $(wt my-branch)
func navigateToWorktree(worktreePath string, cfg *config.Config, templateVars utils.TemplateVars) error {
	// Open editor if configured (silently in background)
	if cfg.EditorCommand != "" {
		// Expand command template and append worktree path (properly escaped)
		editorCmd := utils.ExpandCommand(cfg.EditorCommand, templateVars)
		escapedPath := utils.EscapePathForShell(worktreePath)
		finalCmd := fmt.Sprintf("%s %s", editorCmd, escapedPath)
		
		// Debug logging
		fmt.Fprintf(os.Stderr, "DEBUG: Editor command from config: '%s'\n", cfg.EditorCommand)
		fmt.Fprintf(os.Stderr, "DEBUG: Expanded editor command: '%s'\n", editorCmd)
		fmt.Fprintf(os.Stderr, "DEBUG: Worktree path: '%s'\n", worktreePath)
		fmt.Fprintf(os.Stderr, "DEBUG: Escaped path: '%s'\n", escapedPath)
		fmt.Fprintf(os.Stderr, "DEBUG: Final command: '%s'\n", finalCmd)
		
		// Get user's shell from environment, default to fish
		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/fish"
		}
		fmt.Fprintf(os.Stderr, "DEBUG: Using shell: '%s'\n", shell)
		
		// Run editor command using user's shell (Fish/bash/zsh)
		// This allows shell functions/aliases/abbreviations like 'cursor' to work
		// Don't set cmd.Dir - let the editor open the path we pass as argument
		cmd := exec.Command(shell, "-c", finalCmd)
		// Don't capture output - let editor use terminal
		// Keep stderr open so debug output is visible
		cmd.Stdin = nil
		cmd.Stdout = nil
		// cmd.Stderr = nil  // Don't redirect stderr - we want to see debug output
		
		// Start the command in background (don't wait)
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "DEBUG: Error starting editor command: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "DEBUG: Editor command started successfully (PID: %d)\n", cmd.Process.Pid)
			// Detach the process so it doesn't become a zombie
			go func() {
				if err := cmd.Wait(); err != nil {
					fmt.Fprintf(os.Stderr, "DEBUG: Editor command exited with error: %v\n", err)
				} else {
					fmt.Fprintf(os.Stderr, "DEBUG: Editor command exited successfully\n")
				}
			}()
		}
		// Note: We don't wait for the process - it runs independently
	}
	
	// Output clean message
	fmt.Printf("Worktree already exists at %s and switching to it\n", worktreePath)
	
	// Output shell command to stdout LAST (so wrapper can extract it)
	// This allows: eval $(wt my-branch) to work natively
	shellCmd := utils.GetShellCommand(worktreePath)
	fmt.Println(shellCmd)
	
	// Also output to stderr for backward compatibility with wrapper
	fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", worktreePath)
	
	return nil
}

