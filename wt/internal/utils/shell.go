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
	// Always quote paths to be safe, especially for editor commands
	// Replace single quotes with escaped version
	return "'" + strings.ReplaceAll(path, "'", "\\'") + "'"
}

// escapeBashPath escapes a path for bash/zsh
func escapeBashPath(path string) string {
	// Always quote paths to be safe, especially for editor commands
	// Replace single quotes with escaped version
	return "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'"
}

// EscapePathForShell escapes a path appropriately for the current shell
func EscapePathForShell(path string) string {
	shell := detectShellName()
	switch shell {
	case "fish":
		return escapeFishPath(path)
	case "zsh", "bash":
		return escapeBashPath(path)
	default:
		return escapeBashPath(path)
	}
}

