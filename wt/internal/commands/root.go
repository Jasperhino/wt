package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/git"
	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

var (
	repoRoot string
	force    bool
	stack    string
	version  = "dev" // Version will be set at build time via ldflags
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "wt",
	Short: "WorkTree CLI - Manage Git worktrees with Docker Compose",
	Long: `WorkTree (wt) is a CLI tool for managing Git worktrees with automatic
setup, file copying, post-create commands, and native Docker Compose stack management.

Shortcuts:
  - wt <branch>  - Create or navigate to a worktree for the branch
  - wt @         - Navigate to the main worktree (repo root)`,
	RunE: runRoot,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	// Handle version flag before executing
	args := os.Args[1:]
	if len(args) > 0 {
		if args[0] == "--version" || args[0] == "-v" {
			fmt.Println(version)
			return nil
		}
	}

	// Set up to catch unknown command errors
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true

	err := rootCmd.Execute()
	if err != nil {
		// Check if this is an "unknown command" error
		if strings.Contains(err.Error(), "unknown command") {
			// Get the command that was attempted
			args := os.Args[1:]
			if len(args) > 0 {
				firstArg := args[0]
				// Check if it's a known command flag
				if firstArg == "--help" || firstArg == "-h" || firstArg == "help" {
					return rootCmd.Help()
				}
				if firstArg == "@" {
					return navigateToMainWorktree()
				}
				// Check if it's a known command
				knownCommands := map[string]bool{
					"list":       true,
					"ls":         true, // alias for list
					"remove":     true,
					"clean":      true,
					"cd":         true,
					"create":     true,
					"completion": true,
					"nuke":       true,
				}
				if !knownCommands[firstArg] {
					// Treat as branch name - create a dummy command to pass to handleBranchCommand
					dummyCmd := &cobra.Command{}
					return handleBranchCommand(dummyCmd, args)
				}
			}
		}
		return err
	}
	return nil
}

func init() {
	rootCmd.Version = version
	rootCmd.PersistentFlags().StringVarP(&repoRoot, "repo", "r", "", "Repository root directory (default: current directory)")
	rootCmd.PersistentFlags().BoolVarP(&force, "force", "f", false, "Force operation without confirmation")
}

// getRepoRoot returns the repository root, resolving from flag or current directory
func getRepoRoot() (string, error) {
	if repoRoot != "" {
		return repoRoot, nil
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	root, err := findRepoRoot(wd)
	if err != nil {
		return "", err
	}

	return root, nil
}

func findRepoRoot(startDir string) (string, error) {
	// Try using git command first
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = startDir
	output, err := cmd.Output()
	if err == nil {
		return strings.TrimSpace(string(output)), nil
	}

	// Fallback to walking up directories
	return utils.FindRepositoryRoot(startDir)
}

// navigateToMainWorktree navigates to the main worktree (the one at repo root)
func navigateToMainWorktree() error {
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}

	// Load config for editor opening
	cfg, err := config.LoadConfig(repoRoot)
	if err != nil {
		// Config is optional for navigation
		cfg = nil
	}

	// Get worktree info for the main repo
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	// Find the main worktree (matches repo root)
	var mainWorktree *git.WorktreeInfo
	repoRootAbs, _ := filepath.Abs(repoRoot)

	for _, wt := range worktrees {
		wtPathAbs, err := filepath.Abs(wt.Path)
		if err != nil {
			continue
		}
		if wtPathAbs == repoRootAbs {
			mainWorktree = &wt
			break
		}
	}

	if mainWorktree == nil {
		return fmt.Errorf("main worktree not found")
	}

	// If config specifies a main branch, ensure the repository is on it
	if cfg != nil {
		if targetBranch := getConfiguredMainBranch(cfg); targetBranch != "" {
			if err := ensureOnBranch(repoRoot, targetBranch); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to switch to default branch '%s': %v\n", targetBranch, err)
			} else {
				mainWorktree.Branch = targetBranch
			}
		}
	}

	// Use the same navigation logic as navigateToWorktree
	var templateVars utils.TemplateVars
	if cfg != nil {
		projectName := utils.GetProjectName(repoRoot)
		templateVars = utils.TemplateVars{
			BranchName:  mainWorktree.Branch,
			ProjectName: projectName,
			RepoRoot:    repoRoot,
		}
	}

	// Navigate to main worktree (path should be same as repoRoot, but use mainWorktree.Path for consistency)
	return navigateToWorktree(mainWorktree.Path, cfg, templateVars)
}

func getConfiguredMainBranch(cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	branch := cfg.SourceBranch
	branch = strings.TrimPrefix(branch, "origin/")
	branch = strings.TrimPrefix(branch, "refs/heads/")
	return strings.TrimSpace(branch)
}

func ensureOnBranch(repoRoot, targetBranch string) error {
	if targetBranch == "" {
		return nil
	}

	currentBranch, err := git.GetCurrentBranch(repoRoot)
	if err == nil && currentBranch == targetBranch {
		return nil
	}

	fmt.Printf("Switching to default branch '%s'...\n", targetBranch)
	return git.CheckoutBranch(repoRoot, targetBranch)
}

// runRoot handles the shortcut: if first arg is not a known command, treat as branch name
func runRoot(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		// No args - run list command
		// Import list command's RunList function
		return RunList(cmd, args)
	}

	firstArg := args[0]

	// Special command: @ navigates to main worktree
	if firstArg == "@" {
		return navigateToMainWorktree()
	}

	// Known commands
	knownCommands := map[string]bool{
		"list":       true,
		"ls":         true, // alias for list
		"remove":     true,
		"clean":      true,
		"cd":         true,
		"create":     true,
		"completion": true,
		"nuke":       true,
		"help":       true,
		"--help":     true,
		"-h":         true,
	}

	if knownCommands[firstArg] {
		return cmd.Help()
	}

	// Treat as branch name - check if worktree exists, if so navigate to it, otherwise create
	return handleBranchCommand(cmd, args)
}
