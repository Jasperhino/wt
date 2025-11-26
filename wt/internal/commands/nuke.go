package commands

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/docker"
	"github.com/jasper/wt/internal/git"
	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

var nukeCmd = &cobra.Command{
	Use:   "nuke",
	Short: "Remove all worktrees and switch back to the original repository",
	Long: `Remove all worktrees and switch back to the original repository.
This will stop Docker Compose stacks for each worktree before removal.`,
	RunE: runNuke,
}

func init() {
	rootCmd.AddCommand(nukeCmd)
}

func runNuke(cmd *cobra.Command, args []string) error {
	// Get current working directory to find main repo root
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Find the main repository root (not the worktree we might be in)
	repoRoot, err := git.GetMainRepositoryRoot(wd)
	if err != nil {
		return fmt.Errorf("failed to find main repository root: %w", err)
	}

	// Normalize repoRoot path for comparison
	repoRootAbs, err := filepath.Abs(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to resolve repository root path: %w", err)
	}

	// List all worktrees
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}

	// Filter out the original repository - we'll delete all worktrees
	var worktreesToRemove []git.WorktreeInfo

	for _, wt := range worktrees {
		wtPathAbs, err := filepath.Abs(wt.Path)
		if err != nil {
			// Skip if we can't resolve the path
			continue
		}
		
		// Only include worktrees that are NOT the original repository
		if wtPathAbs != repoRootAbs {
			worktreesToRemove = append(worktreesToRemove, wt)
		}
	}

	if len(worktreesToRemove) == 0 {
		fmt.Println("No worktrees to remove")
		// Still switch to original repository
		return switchToOriginalRepo(repoRoot)
	}

	// Show what will be removed
	fmt.Printf("Found %d worktree(s) to remove:\n", len(worktreesToRemove))
	for _, wt := range worktreesToRemove {
		fmt.Printf("  - %s (branch: %s)\n", wt.Path, wt.Branch)
	}
	fmt.Printf("\nOriginal repository: %s\n", repoRoot)

	// Confirm removal unless force flag is set
	if !force {
		fmt.Print("\nRemove all worktrees? [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		response = strings.TrimSpace(strings.ToLower(response))
		if response != "y" && response != "yes" {
			fmt.Println("Cancelled")
			return nil
		}
	}

	// Load config for Docker cleanup
	cfg, _ := config.LoadConfig(repoRoot)

	// Remove all worktrees
	fmt.Println("\nRemoving worktrees...")
	for _, wt := range worktreesToRemove {
		fmt.Printf("Removing worktree '%s' at %s...\n", wt.Branch, wt.Path)

		// Stop Docker Compose if configured
		if cfg != nil && cfg.Docker.ComposeFile != "" {
			dockerClient := docker.NewClient()
			if dockerClient.IsAvailable() {
				if err := dockerClient.ComposeDown(wt.Path, true); err != nil {
					fmt.Printf("  Warning: Failed to stop Docker stack: %v\n", err)
				} else {
					fmt.Printf("  ✓ Docker stack stopped\n")
				}
			}
		}

		// Remove worktree
		if err := git.RemoveWorktree(repoRoot, wt.Path); err != nil {
			// Try force remove
			if err := git.RemoveWorktreeForce(repoRoot, wt.Path); err != nil {
				fmt.Printf("  Error: Failed to remove worktree: %v\n", err)
				continue
			}
		}
		fmt.Printf("  ✓ Removed worktree '%s'\n", wt.Branch)

		// Delete branch if configured
		if cfg != nil && cfg.DeleteBranchWithWorktree {
			if err := git.DeleteBranch(repoRoot, wt.Branch); err != nil {
				if err := git.DeleteBranchForce(repoRoot, wt.Branch); err != nil {
					fmt.Printf("  Warning: Failed to delete branch: %v\n", err)
				} else {
					fmt.Printf("  ✓ Branch deleted\n")
				}
			} else {
				fmt.Printf("  ✓ Branch deleted\n")
			}
		}
	}

	fmt.Printf("\n✓ Removed %d worktree(s)\n", len(worktreesToRemove))

	// Switch back to original repository
	return switchToOriginalRepo(repoRoot)
}

func switchToOriginalRepo(repoRoot string) error {
	// Try to get default branch from config first
	cfg, _ := config.LoadConfig(repoRoot)
	var defaultBranch string
	var err error

	if cfg != nil && cfg.SourceBranch != "" {
		// Extract branch name from source_branch (remove origin/ prefix if present)
		sourceBranch := cfg.SourceBranch
		if strings.HasPrefix(sourceBranch, "origin/") {
			defaultBranch = strings.TrimPrefix(sourceBranch, "origin/")
		} else {
			defaultBranch = sourceBranch
		}
		// Verify the branch exists locally
		cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+defaultBranch)
		cmd.Dir = repoRoot
		if cmd.Run() != nil {
			// Branch doesn't exist locally, try to get from git
			defaultBranch = ""
		}
	}

	// If we don't have a branch from config, try to get default from git
	if defaultBranch == "" {
		defaultBranch, err = git.GetDefaultBranch(repoRoot)
		if err != nil {
			// Fallback to current branch if we can't determine default
			defaultBranch, err = git.GetCurrentBranch(repoRoot)
			if err != nil {
				fmt.Printf("\nSwitching to original repository...\n")
			} else {
				fmt.Printf("\nSwitching to original repository (branch: %s)...\n", defaultBranch)
			}
		} else {
			fmt.Printf("\nSwitching to original repository (default branch: %s)...\n", defaultBranch)
		}
	} else {
		fmt.Printf("\nSwitching to original repository (default branch: %s)...\n", defaultBranch)
	}

	// Checkout the default branch if we have one
	if defaultBranch != "" {
		if err := git.CheckoutBranch(repoRoot, defaultBranch); err != nil {
			// If checkout fails, that's okay - we might already be on that branch
			fmt.Printf("  Note: Could not checkout branch (might already be on it)\n")
		} else {
			fmt.Printf("  ✓ Switched to default branch '%s'\n", defaultBranch)
		}
	}

	// Output shell command to stdout that can be evaluated
	shellCmd := utils.GetShellCommand(repoRoot)
	fmt.Println(shellCmd)
	
	// Also output to stderr for backward compatibility with wrapper
	fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", repoRoot)

	fmt.Printf("\n✓ Nuke completed - switched to original repository at %s\n", repoRoot)
	return nil
}

