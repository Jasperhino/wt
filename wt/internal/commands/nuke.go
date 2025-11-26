package commands

import (
	"bufio"
	"fmt"
	"os"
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
	Short: "Remove all worktrees except the main one",
	Long: `Remove all worktrees except the main repository worktree and switch back to it.
This will stop Docker Compose stacks for each worktree before removal.`,
	RunE: runNuke,
}

func init() {
	rootCmd.AddCommand(nukeCmd)
}

func runNuke(cmd *cobra.Command, args []string) error {
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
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

	// Separate main worktree from others
	var mainWorktree *git.WorktreeInfo
	var otherWorktrees []git.WorktreeInfo

	for _, wt := range worktrees {
		wtPathAbs, err := filepath.Abs(wt.Path)
		if err != nil {
			// Skip if we can't resolve the path
			continue
		}
		
		// Compare normalized paths
		if wtPathAbs == repoRootAbs {
			mainWorktree = &wt
		} else {
			otherWorktrees = append(otherWorktrees, wt)
		}
	}

	if mainWorktree == nil {
		return fmt.Errorf("main worktree not found (this should not happen)")
	}

	if len(otherWorktrees) == 0 {
		fmt.Println("No additional worktrees to remove")
		// Still switch to main worktree
		return switchToMainWorktree(repoRoot, mainWorktree)
	}

	// Show what will be removed
	fmt.Printf("Found %d worktree(s) to remove:\n", len(otherWorktrees))
	for _, wt := range otherWorktrees {
		fmt.Printf("  - %s (branch: %s)\n", wt.Path, wt.Branch)
	}
	fmt.Printf("\nMain worktree will be preserved: %s (branch: %s)\n", mainWorktree.Path, mainWorktree.Branch)

	// Confirm removal unless force flag is set
	if !force {
		fmt.Print("\nRemove all worktrees except the main one? [y/N]: ")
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

	// Remove all other worktrees
	fmt.Println("\nRemoving worktrees...")
	for _, wt := range otherWorktrees {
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

	fmt.Printf("\n✓ Removed %d worktree(s)\n", len(otherWorktrees))

	// Switch back to main worktree
	return switchToMainWorktree(repoRoot, mainWorktree)
}

func switchToMainWorktree(repoRoot string, mainWorktree *git.WorktreeInfo) error {
	// Get the branch of the main worktree
	mainBranch := mainWorktree.Branch
	if mainBranch == "" || mainWorktree.IsDetached {
		// If branch is empty or detached, try to get current branch from main repo
		var err error
		mainBranch, err = git.GetCurrentBranch(repoRoot)
		if err != nil {
			// If we can't get the branch, that's okay - we'll just navigate there
			fmt.Printf("\nSwitching to main worktree...\n")
		} else {
			// Checkout the main branch in the main worktree (only if we're not already on it)
			fmt.Printf("\nSwitching to main worktree (branch: %s)...\n", mainBranch)
			if err := git.CheckoutBranch(repoRoot, mainBranch); err != nil {
				// If checkout fails, that's okay - we might already be on that branch
				fmt.Printf("  Note: Could not checkout branch (might already be on it)\n")
			} else {
				fmt.Println("✓ Switched to main branch")
			}
		}
	} else {
		// We have a branch name, try to checkout
		fmt.Printf("\nSwitching to main worktree (branch: %s)...\n", mainBranch)
		if err := git.CheckoutBranch(repoRoot, mainBranch); err != nil {
			// If checkout fails, that's okay - we might already be on that branch
			fmt.Printf("  Note: Could not checkout branch (might already be on it)\n")
		} else {
			fmt.Println("✓ Switched to main branch")
		}
	}

	// Output shell command to stdout that can be evaluated
	shellCmd := utils.GetShellCommand(repoRoot)
	fmt.Println(shellCmd)
	
	// Also output to stderr for backward compatibility with wrapper
	fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", repoRoot)

	fmt.Printf("\n✓ Nuke completed - switched to main worktree at %s\n", repoRoot)
	return nil
}

