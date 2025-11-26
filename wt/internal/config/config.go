package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Config represents the complete WorkTree configuration
type Config struct {
	SourceBranch          string            `toml:"source_branch"`
	WorktreePathTemplate  string            `toml:"worktree_path_template"`
	CopyFiles             CopyFilesConfig   `toml:"copy_files"`
	PostCreate            []string          `toml:"post_create"`
	EditorCommand         string            `toml:"editor_command"`
	AutoPush              bool              `toml:"auto_push"`
	AutoNavigate          bool              `toml:"auto_navigate"` // Auto-switch to worktree after create
	DeleteBranchWithWorktree bool          `toml:"delete_branch_with_worktree"`
	Docker                DockerConfig      `toml:"docker"`
}

// CopyFilesConfig defines file copying behavior
type CopyFilesConfig struct {
	Patterns []string `toml:"patterns"`
	Ignore   []string `toml:"ignore"`
	Source   string   `toml:"source"` // "main" or "worktree"
}

// DockerConfig defines Docker Compose stack management
type DockerConfig struct {
	ComposeFile      string                    `toml:"compose_file"`
	MainProjectName  string                    `toml:"main_project_name"`
	Services         map[string]DockerService  `toml:"services"`
	Stacks           map[string]DockerStack    `toml:"stacks"`
}

// DockerService defines port configuration for a service
type DockerService struct {
	PortEnvVar      string `toml:"port_env_var"`
	HostPortEnvVar  string `toml:"host_port_env_var"`
}

// DockerStack defines a stack configuration
type DockerStack struct {
	Description  string   `toml:"description"`
	Include      []string `toml:"include"`      // Services to start in worktree
	LinkToMain   []string `toml:"link_to_main"` // Services to link from main stack
	CopyVolumes  []string `toml:"copy_volumes"` // Volumes to clone from main
	AutoPorts    bool     `toml:"auto_ports"`   // Auto-find free ports
}

// LoadConfig loads configuration from wt.toml in the repository root
func LoadConfig(repoRoot string) (*Config, error) {
	configPath := filepath.Join(repoRoot, "wt.toml")
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	var config Config
	
	// Check if auto_navigate key exists in raw TOML for proper default handling
	var rawData map[string]interface{}
	autoNavigateSet := false
	if err := toml.Unmarshal(data, &rawData); err == nil {
		if _, exists := rawData["auto_navigate"]; exists {
			autoNavigateSet = true
		}
	}
	
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Set defaults
	if config.WorktreePathTemplate == "" {
		config.WorktreePathTemplate = "../$PROJECT_NAME.worktrees/$BRANCH_NAME"
	}
	if config.CopyFiles.Source == "" {
		config.CopyFiles.Source = "main"
	}
	if config.Docker.ComposeFile == "" {
		config.Docker.ComposeFile = "docker-compose.yml"
	}
	// Default auto_navigate to true for backward compatibility if not explicitly set
	if !autoNavigateSet {
		config.AutoNavigate = true
	}
	
	// Debug: Print config values to verify loading
	// fmt.Fprintf(os.Stderr, "Debug: Loaded config - EditorCommand: '%s'\n", config.EditorCommand)

	return &config, nil
}

// Validate checks that the configuration is valid
func (c *Config) Validate() error {
	if c.SourceBranch == "" {
		return fmt.Errorf("source_branch is required")
	}
	if c.WorktreePathTemplate == "" {
		return fmt.Errorf("worktree_path_template is required")
	}
	return nil
}

