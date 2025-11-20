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
	
	fmt.Printf("Creating worktree for branch '%s' at %s\n", branchName, worktreePath)
	
	// Create worktree directory
	if err := utils.EnsureDir(filepath.Dir(worktreePath)); err != nil {
		return fmt.Errorf("failed to create worktree directory: %w", err)
	}
	
	// Create Git worktree
	createBranch := true // Always create new branch
	if err := git.CreateWorktree(repoRoot, branchName, worktreePath, createBranch); err != nil {
		return fmt.Errorf("failed to create git worktree: %w", err)
	}
	
	fmt.Println("✓ Git worktree created")
	
	// Copy files if configured
	if len(cfg.CopyFiles.Patterns) > 0 {
		sourceDir := repoRoot
		if cfg.CopyFiles.Source == "worktree" {
			// This would be from another worktree, not implemented yet
			sourceDir = repoRoot
		}
		
		fmt.Println("Copying files...")
		if err := files.CopyFiles(sourceDir, worktreePath, cfg.CopyFiles.Patterns, cfg.CopyFiles.Ignore); err != nil {
			return fmt.Errorf("failed to copy files: %w", err)
		}
		fmt.Println("✓ Files copied")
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
		fmt.Printf("✓ Docker stack '%s' started\n", stackFlag)
	}
	
	// Run post-create commands
	if len(cfg.PostCreate) > 0 {
		fmt.Println("Running post-create commands...")
		expandedCommands := utils.ExpandCommands(cfg.PostCreate, templateVars)
		for _, cmdStr := range expandedCommands {
			fmt.Printf("  Running: %s\n", cmdStr)
			if err := runCommand(worktreePath, cmdStr); err != nil {
				return fmt.Errorf("post-create command failed: %w", err)
			}
		}
		fmt.Println("✓ Post-create commands completed")
	}
	
	// Auto-push if configured
	if cfg.AutoPush {
		fmt.Println("Pushing branch to remote...")
		pushCmd := fmt.Sprintf("git push -u origin %s", branchName)
		if err := runCommand(worktreePath, pushCmd); err != nil {
			return fmt.Errorf("failed to push branch: %w", err)
		}
		fmt.Println("✓ Branch pushed")
	}
	
	// Open editor if configured
	if cfg.OpenEditor != "" {
		editorCmd := utils.ExpandCommand(cfg.OpenEditor, templateVars)
		fmt.Printf("Opening editor: %s\n", editorCmd)
		
		// Run editor command in the worktree directory
		cmd := exec.Command("sh", "-c", editorCmd)
		cmd.Dir = worktreePath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		
		// Run editor in background (don't wait for it)
		if err := cmd.Start(); err != nil {
			fmt.Printf("Warning: Failed to start editor: %v\n", err)
		}
		
		// Also output navigation command for shell wrapper
		fmt.Fprintf(os.Stderr, "WT_NAVIGATE:%s\n", worktreePath)
	}
	
	fmt.Printf("\n✓ Worktree created successfully at %s\n", worktreePath)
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

