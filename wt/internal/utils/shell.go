package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// GetShellCommand returns a shell command to change directory
// Works with bash, zsh, and fish
func GetShellCommand(path string) string {
	shell := detectShellName()
	
	switch shell {
	case "fish":
		return "cd " + escapeFishPath(path)
	case "zsh", "bash":
		return "cd " + escapeBashPath(path)
	default:
		// Default to bash-style escaping
		return "cd " + escapeBashPath(path)
	}
}

// detectShellName detects the shell name from environment
func detectShellName() string {
	shell := os.Getenv("SHELL")
	if shell != "" {
		shellName := filepath.Base(shell)
		// Remove any version suffix (e.g., fish3 -> fish)
		if strings.HasPrefix(shellName, "fish") {
			return "fish"
		}
		if strings.HasPrefix(shellName, "zsh") {
			return "zsh"
		}
		if strings.HasPrefix(shellName, "bash") {
			return "bash"
		}
		return shellName
	}
	return "bash" // default
}

// escapeFishPath escapes a path for fish shell
func escapeFishPath(path string) string {
	// Fish doesn't need much escaping, but we should quote paths with spaces
	if strings.Contains(path, " ") || strings.Contains(path, "(") || strings.Contains(path, ")") {
		return "'" + strings.ReplaceAll(path, "'", "\\'") + "'"
	}
	return path
}

// escapeBashPath escapes a path for bash/zsh
func escapeBashPath(path string) string {
	// Bash/zsh need quotes for paths with spaces or special chars
	if strings.Contains(path, " ") || strings.Contains(path, "$") || strings.Contains(path, "`") {
		return "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'"
	}
	return path
}

