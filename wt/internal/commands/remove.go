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

var removeCmd = &cobra.Command{
	Use:   "remove <branch>",
	Short: "Remove a worktree",
	Long: `Remove a Git worktree, including Docker Compose cleanup.
This will stop and remove Docker containers and volumes for the worktree.`,
	Args: cobra.ExactArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemove(cmd *cobra.Command, args []string) error {
	branchName := args[0]
	
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}
	
	// Find worktree path
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}
	
	var worktreePath string
	for _, wt := range worktrees {
		if wt.Branch == branchName {
			worktreePath = wt.Path
			break
		}
	}
	
	if worktreePath == "" {
		return fmt.Errorf("worktree for branch '%s' not found", branchName)
	}
	
	// Load config to check if Docker cleanup is needed
	cfg, err := config.LoadConfig(repoRoot)
	if err == nil && cfg.Docker.ComposeFile != "" {
		// Stop Docker Compose stack
		fmt.Printf("Stopping Docker Compose stack in %s...\n", worktreePath)
		dockerClient := docker.NewClient()
		if dockerClient.IsAvailable() {
			if err := dockerClient.ComposeDown(worktreePath, true); err != nil {
				fmt.Printf("  Warning: Failed to stop Docker stack: %v\n", err)
			} else {
				fmt.Println("  ✓ Docker stack stopped")
			}
		}
	}
	
	// Confirm removal unless force flag is set
	if !force {
		fmt.Printf("Remove worktree '%s' at %s? [y/N]: ", branchName, worktreePath)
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
	
	// Remove worktree
	fmt.Printf("Removing worktree '%s'...\n", branchName)
	if err := git.RemoveWorktree(repoRoot, worktreePath); err != nil {
		// Try force remove
		if err := git.RemoveWorktreeForce(repoRoot, worktreePath); err != nil {
			return fmt.Errorf("failed to remove worktree: %w", err)
		}
	}
	fmt.Println("  ✓ Worktree removed")
	
	// Delete branch if configured
	if cfg != nil && cfg.DeleteBranchWithWorktree {
		fmt.Printf("Deleting branch '%s'...\n", branchName)
		if err := git.DeleteBranch(repoRoot, branchName); err != nil {
			if err := git.DeleteBranchForce(repoRoot, branchName); err != nil {
				fmt.Printf("  Warning: Failed to delete branch: %v\n", err)
			} else {
				fmt.Println("  ✓ Branch deleted")
			}
		} else {
			fmt.Println("  ✓ Branch deleted")
		}
	}
	
	fmt.Printf("\n✓ Worktree '%s' removed successfully\n", branchName)
	return nil
}







