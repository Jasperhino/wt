package utils

import (
	"fmt"
	"path/filepath"
	"strings"
)

// TemplateVars holds variables for template substitution
type TemplateVars struct {
	BranchName   string
	ProjectName  string
	RepoRoot     string
	WorktreePath string
}

// SanitizeBranchNameForPath replaces characters that are problematic in filesystem paths
// Slashes are replaced with hyphens to avoid creating nested directory structures
func SanitizeBranchNameForPath(branchName string) string {
	// Replace slashes with hyphens for filesystem safety
	sanitized := strings.ReplaceAll(branchName, "/", "-")
	// Also replace other problematic characters
	sanitized = strings.ReplaceAll(sanitized, "..", "")
	sanitized = strings.ReplaceAll(sanitized, "\\", "-")
	return sanitized
}

// SubstituteTemplate replaces template variables in a string
func SubstituteTemplate(template string, vars TemplateVars) string {
	result := template
	result = strings.ReplaceAll(result, "$BRANCH_NAME", vars.BranchName)
	// Add sanitized branch name for path usage
	sanitizedBranch := SanitizeBranchNameForPath(vars.BranchName)
	result = strings.ReplaceAll(result, "$BRANCH_NAME_SANITIZED", sanitizedBranch)
	result = strings.ReplaceAll(result, "$PROJECT_NAME", vars.ProjectName)
	result = strings.ReplaceAll(result, "$REPO_ROOT", vars.RepoRoot)
	result = strings.ReplaceAll(result, "$WORKTREE_PATH", vars.WorktreePath)
	return result
}

// GetProjectName extracts the project name from the repository root
func GetProjectName(repoRoot string) string {
	absPath, err := filepath.Abs(repoRoot)
	if err != nil {
		return filepath.Base(repoRoot)
	}
	return filepath.Base(absPath)
}

// ExpandPath expands a template path relative to repoRoot
// Automatically sanitizes branch names in paths to avoid filesystem issues
func ExpandPath(template string, vars TemplateVars) (string, error) {
	// Use sanitized branch name for path expansion
	varsForPath := vars
	varsForPath.BranchName = SanitizeBranchNameForPath(vars.BranchName)
	
	expanded := SubstituteTemplate(template, varsForPath)
	
	// If path is relative, make it relative to repoRoot
	if !filepath.IsAbs(expanded) {
		expanded = filepath.Join(vars.RepoRoot, "..", expanded)
	}
	
	absPath, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("failed to resolve path: %w", err)
	}
	
	return absPath, nil
}

// ExpandCommand expands template variables in a command string
func ExpandCommand(cmd string, vars TemplateVars) string {
	return SubstituteTemplate(cmd, vars)
}

// ExpandCommands expands template variables in a slice of commands
func ExpandCommands(cmds []string, vars TemplateVars) []string {
	result := make([]string, len(cmds))
	for i, cmd := range cmds {
		result[i] = ExpandCommand(cmd, vars)
	}
	return result
}

