package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

var (
	repoRoot string
	force    bool
	stack    string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "wt",
	Short: "WorkTree CLI - Manage Git worktrees with Docker Compose",
	Long: `WorkTree (wt) is a CLI tool for managing Git worktrees with automatic
setup, file copying, post-create commands, and native Docker Compose stack management.

Shortcut: If the first argument is not a known command (list, remove, clean, cd),
it is treated as a branch name for creation: wt <branch>`,
	RunE: runRoot,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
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
				// Check if it's a known command
				knownCommands := map[string]bool{
					"list":       true,
					"remove":     true,
					"clean":      true,
					"cd":         true,
					"create":     true,
					"completion": true,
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

// runRoot handles the shortcut: if first arg is not a known command, treat as branch name
func runRoot(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	
	// Known commands
	knownCommands := map[string]bool{
		"list":       true,
		"remove":     true,
		"clean":      true,
		"cd":         true,
		"create":     true,
		"completion": true,
		"help":       true,
		"--help":     true,
		"-h":         true,
	}
	
	firstArg := args[0]
	if knownCommands[firstArg] {
		return cmd.Help()
	}
	
	// Treat as branch name - check if worktree exists, if so navigate to it, otherwise create
	return handleBranchCommand(cmd, args)
}

