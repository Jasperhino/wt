package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/docker"
	"github.com/jasper/wt/internal/git"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean orphaned worktrees",
	Long: `Clean worktrees whose remote tracking branches are gone.
This will fetch --prune and then check each worktree's upstream branch status.`,
	RunE: runClean,
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}

func runClean(cmd *cobra.Command, args []string) error {
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}
	
	// Fetch prune to update remote tracking info
	fmt.Println("Fetching and pruning remote branches...")
	if err := git.FetchPrune(repoRoot); err != nil {
		return fmt.Errorf("failed to fetch prune: %w", err)
	}
	fmt.Println("✓ Remote branches updated")
	
	// List all worktrees
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}
	
	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}
	
	// Check each worktree for orphaned status
	var orphaned []git.WorktreeInfo
	for _, wt := range worktrees {
		if wt.IsDetached {
			continue // Skip detached HEAD
		}
		
		gone, err := git.IsUpstreamGone(repoRoot, wt.Branch)
		if err != nil {
			// If we can't check, skip it
			continue
		}
		
		if gone {
			orphaned = append(orphaned, wt)
		}
	}
	
	if len(orphaned) == 0 {
		fmt.Println("No orphaned worktrees found")
		return nil
	}
	
	fmt.Printf("\nFound %d orphaned worktree(s):\n", len(orphaned))
	for _, wt := range orphaned {
		fmt.Printf("  - %s (branch: %s)\n", wt.Path, wt.Branch)
	}
	
	// Confirm removal
	if !force {
		fmt.Print("\nRemove these worktrees? [y/N]: ")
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
	
	// Remove orphaned worktrees
	for _, wt := range orphaned {
		fmt.Printf("\nRemoving orphaned worktree '%s'...\n", wt.Branch)
		
		// Stop Docker Compose if configured
		if cfg != nil && cfg.Docker.ComposeFile != "" {
			dockerClient := docker.NewClient()
			if dockerClient.IsAvailable() {
				if err := dockerClient.ComposeDown(wt.Path, true); err != nil {
					fmt.Printf("  Warning: Failed to stop Docker stack: %v\n", err)
				}
			}
		}
		
		// Remove worktree
		if err := git.RemoveWorktree(repoRoot, wt.Path); err != nil {
			if err := git.RemoveWorktreeForce(repoRoot, wt.Path); err != nil {
				fmt.Printf("  Error: Failed to remove worktree: %v\n", err)
				continue
			}
		}
		fmt.Printf("  ✓ Removed worktree '%s'\n", wt.Branch)
		
		// Delete branch if configured
		if cfg != nil && cfg.DeleteBranchWithWorktree {
			if err := git.DeleteBranch(repoRoot, wt.Branch); err != nil {
				git.DeleteBranchForce(repoRoot, wt.Branch)
			}
		}
	}
	
	fmt.Println("\n✓ Cleanup completed")
	return nil
}







