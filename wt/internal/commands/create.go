package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jasper/wt/internal/config"
	"github.com/jasper/wt/internal/docker"
	"github.com/jasper/wt/internal/files"
	"github.com/jasper/wt/internal/git"
	"github.com/jasper/wt/internal/utils"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <branch>",
	Short: "Create a new worktree",
	Long: `Create a new Git worktree for a branch with automatic file copying,
Docker Compose stack setup, and post-create command execution.`,
	Args: cobra.ExactArgs(1),
	RunE: runCreate,
}

var (
	stackFlag string
)

func init() {
	createCmd.Flags().StringVarP(&stackFlag, "stack", "s", "isolated", "Docker stack mode (isolated, frontend_only, backend_only)")
	rootCmd.AddCommand(createCmd)
}

func runCreate(cmd *cobra.Command, args []string) error {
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
	
	// Expand worktree path
	worktreePath, err := utils.ExpandPath(cfg.WorktreePathTemplate, templateVars)
	if err != nil {
		return fmt.Errorf("failed to expand worktree path: %w", err)
	}
	
	// Check if worktree already exists
	if utils.PathExists(worktreePath) {
		return fmt.Errorf("worktree already exists at %s", worktreePath)
	}
	
	// Create worktree directory
	if err := utils.EnsureDir(filepath.Dir(worktreePath)); err != nil {
		return fmt.Errorf("failed to create worktree directory: %w", err)
	}
	
	// Create Git worktree
	createBranch := true // Always create new branch
	if err := git.CreateWorktree(repoRoot, branchName, worktreePath, createBranch); err != nil {
		return fmt.Errorf("failed to create git worktree: %w", err)
	}
	
	// Copy files if configured
	if len(cfg.CopyFiles.Patterns) > 0 {
		sourceDir := repoRoot
		if cfg.CopyFiles.Source == "worktree" {
			// This would be from another worktree, not implemented yet
			sourceDir = repoRoot
		}
		
		if err := files.CopyFiles(sourceDir, worktreePath, cfg.CopyFiles.Patterns, cfg.CopyFiles.Ignore); err != nil {
			return fmt.Errorf("failed to copy files: %w", err)
		}
	}
	
	// Setup Docker stack if configured
	if len(cfg.Docker.Stacks) > 0 {
		stackConfig, ok := cfg.Docker.Stacks[stackFlag]
		if !ok {
			return fmt.Errorf("stack '%s' not found in config", stackFlag)
		}
		
		if err := setupDockerStack(worktreePath, cfg, &stackConfig, projectName, branchName); err != nil {
			return fmt.Errorf("failed to setup docker stack: %w", err)
		}
	}
	
	// Run post-create commands
	if len(cfg.PostCreate) > 0 {
		expandedCommands := utils.ExpandCommands(cfg.PostCreate, templateVars)
		for _, cmdStr := range expandedCommands {
			if err := runCommand(worktreePath, cmdStr); err != nil {
				return fmt.Errorf("post-create command failed: %w", err)
			}
		}
	}
	
	// Auto-push if configured
	if cfg.AutoPush {
		pushCmd := fmt.Sprintf("git push -u origin %s", branchName)
		if err := runCommand(worktreePath, pushCmd); err != nil {
			return fmt.Errorf("failed to push branch: %w", err)
		}
	}
	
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
		// Detach from terminal for background execution
		// GUI apps like Cursor will still open properly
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
	fmt.Printf("Created worktree for branch '%s' at %s\n", branchName, worktreePath)
	
	// Auto-navigate if configured
	if cfg.AutoNavigate {
		fmt.Printf("Switching to worktree...\n")
		// Output shell command to stdout LAST (so wrapper can extract it)
		// This allows: eval $(wt create my-branch) to work natively
		shellCmd := utils.GetShellCommand(worktreePath)
		fmt.Println(shellCmd)
		
		// Also output to stderr for backward compatibility with wrapper
		fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", worktreePath)
	}
	
	return nil
}

func setupDockerStack(worktreePath string, cfg *config.Config, stack *config.DockerStack, projectName, branchName string) error {
	dockerClient := docker.NewClient()
	
	if !dockerClient.IsAvailable() {
		return fmt.Errorf("docker CLI is not available")
	}
	
	// Determine worktree project name
	worktreeProjectName := fmt.Sprintf("%s-%s", projectName, branchName)
	
	// Use configured main project name or fallback to projectName
	mainProjectName := cfg.Docker.MainProjectName
	if mainProjectName == "" {
		mainProjectName = projectName
	}
	
	// Handle isolated stack
	if stackFlag == "isolated" {
		return setupIsolatedStack(worktreePath, cfg, stack, worktreeProjectName, mainProjectName)
	}
	
	// Handle partial stacks (frontend_only, backend_only)
	return setupPartialStack(repoRoot, worktreePath, cfg, stack, worktreeProjectName, mainProjectName)
}

func setupIsolatedStack(worktreePath string, cfg *config.Config, stack *config.DockerStack, worktreeProjectName, mainProjectName string) error {
	dockerClient := docker.NewClient()
	
	portMappings := make(map[string]int)
	
	// Find free ports for services
	if stack.AutoPorts {
		for _, serviceName := range stack.Include {
			port, err := docker.FindFreePort()
			if err != nil {
				return fmt.Errorf("failed to find free port for %s: %w", serviceName, err)
			}
			portMappings[serviceName] = port
		}
	}
	
	// Clone volumes if configured
	if len(stack.CopyVolumes) > 0 {
		fmt.Println("Cloning volumes...")
		for _, volumeName := range stack.CopyVolumes {
			mainVolumeName := docker.GetVolumeName(mainProjectName, volumeName)
			worktreeVolumeName := docker.GetVolumeName(worktreeProjectName, volumeName)
			
			// Check if main volume exists
			if !docker.VolumeExists(mainVolumeName) {
				fmt.Printf("  Warning: Main volume %s does not exist, skipping\n", mainVolumeName)
				continue
			}
			
			// Create worktree volume
			if err := docker.CreateVolume(worktreeVolumeName); err != nil {
				return fmt.Errorf("failed to create volume: %w", err)
			}
			
			// Clone volume
			if err := dockerClient.CloneVolume(mainVolumeName, worktreeVolumeName); err != nil {
				return fmt.Errorf("failed to clone volume %s: %w", volumeName, err)
			}
			fmt.Printf("  ✓ Cloned volume %s\n", volumeName)
		}
	}
	
	// Generate compose override
	if err := docker.GenerateComposeOverride(worktreePath, cfg, stack, worktreeProjectName, portMappings, nil); err != nil {
		return fmt.Errorf("failed to generate compose override: %w", err)
	}
	
	// Start services
	return dockerClient.ComposeUp(worktreePath, stack.Include...)
}

func setupPartialStack(repoRoot, worktreePath string, cfg *config.Config, stack *config.DockerStack, worktreeProjectName, mainProjectName string) error {
	dockerClient := docker.NewClient()
	
	// Get ports from main stack
	mainPorts, err := dockerClient.GetServicePorts(repoRoot, mainProjectName, stack.LinkToMain)
	if err != nil {
		// Main services might not be running, warn but continue
		fmt.Printf("  Warning: Could not get ports from main stack: %v\n", err)
	}
	
	portMappings := make(map[string]int)
	
	// Find free ports for services in worktree
	for _, serviceName := range stack.Include {
		port, err := docker.FindFreePort()
		if err != nil {
			return fmt.Errorf("failed to find free port for %s: %w", serviceName, err)
		}
		portMappings[serviceName] = port
	}
	
	// Generate compose override with main stack ports
	if err := docker.GenerateComposeOverride(worktreePath, cfg, stack, worktreeProjectName, portMappings, mainPorts); err != nil {
		return fmt.Errorf("failed to generate compose override: %w", err)
	}
	
	// Start only included services
	return dockerClient.ComposeUp(worktreePath, stack.Include...)
}

func runCommand(workdir, command string) error {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = workdir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

