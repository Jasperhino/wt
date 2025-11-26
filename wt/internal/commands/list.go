package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/fatih/color"
	"github.com/jasper/wt/internal/git"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all worktrees",
	Long:    "List all Git worktrees for the current repository.",
	RunE:    RunList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

// RunList is exported so it can be called from root.go
func RunList(cmd *cobra.Command, args []string) error {
	return runList(cmd, args)
}

func runList(cmd *cobra.Command, args []string) error {
	repoRoot, err := getRepoRoot()
	if err != nil {
		return fmt.Errorf("failed to find repository root: %w", err)
	}
	
	worktrees, err := git.ListWorktrees(repoRoot)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}
	
	// Enable colors (check if output is a terminal)
	color.NoColor = false
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		color.NoColor = true
	}
	
	if len(worktrees) == 0 {
		color.Yellow("No worktrees found")
		return nil
	}
	
	// Color functions
	headerColor := color.New(color.FgCyan, color.Bold)
	pathColor := color.New(color.FgWhite, color.Bold)
	branchColor := color.New(color.FgGreen)
	detachedColor := color.New(color.FgYellow)
	separatorColor := color.New(color.FgHiBlack)
	borderColor := color.New(color.FgHiBlack)
	
	// Get home directory for abbreviation
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = ""
	}
	
	// Prepare table data
	type row struct {
		path   string
		branch string
		isDetached bool
	}
	
	rows := make([]row, len(worktrees))
	maxPathLen := 0
	maxBranchLen := 0
	
	for i, wt := range worktrees {
		// Abbreviate home directory with ~
		displayPath := wt.Path
		if homeDir != "" {
			// Normalize paths for comparison
			normalizedPath := filepath.Clean(wt.Path)
			normalizedHome := filepath.Clean(homeDir)
			if strings.HasPrefix(normalizedPath, normalizedHome) {
				relPath := strings.TrimPrefix(normalizedPath, normalizedHome)
				// Ensure we have a leading slash after ~
				if relPath == "" {
					displayPath = "~"
				} else if len(relPath) > 0 && relPath[0] == filepath.Separator {
					displayPath = "~" + relPath
				} else {
					displayPath = "~/" + relPath
				}
			}
		}
		
		// Format branch name (without colors for length calculation)
		var branchDisplay string
		if wt.IsDetached {
			branchDisplay = fmt.Sprintf("(detached: %s)", wt.Branch)
		} else {
			branchDisplay = wt.Branch
		}
		
		rows[i] = row{
			path: displayPath,
			branch: branchDisplay,
			isDetached: wt.IsDetached,
		}
		
		// Calculate max lengths (accounting for color codes)
		pathLen := visualLength(displayPath)
		branchLen := visualLength(branchDisplay)
		if pathLen > maxPathLen {
			maxPathLen = pathLen
		}
		if branchLen > maxBranchLen {
			maxBranchLen = branchLen
		}
	}
	
	// Add padding
	maxPathLen += 2
	maxBranchLen += 2
	
	// Print header
	headerColor.Printf("Found %d worktree(s)\n\n", len(worktrees))
	
	// Print table header
	borderColor.Print("  ")
	pathColor.Printf("%-*s", maxPathLen, "Path")
	borderColor.Print(" │ ")
	branchColor.Printf("%-*s", maxBranchLen, "Branch")
	fmt.Println()
	
	// Print separator
	borderColor.Print("  ")
	borderColor.Print(strings.Repeat("─", maxPathLen))
	borderColor.Print("─┼─")
	borderColor.Print(strings.Repeat("─", maxBranchLen))
	fmt.Println()
	
	// Print rows
	for _, r := range rows {
		borderColor.Print("  ")
		pathColor.Printf("%-*s", maxPathLen, r.path)
		borderColor.Print(" │ ")
		
		if r.isDetached {
			detachedColor.Printf("%-*s", maxBranchLen, r.branch)
		} else {
			// Colorize branch name with namespace highlighting
			branchParts := strings.Split(r.branch, "/")
			if len(branchParts) > 1 {
				branchDisplay := branchColor.Sprint(branchParts[0]) + separatorColor.Sprint("/") + 
					branchColor.Sprint(strings.Join(branchParts[1:], "/"))
				// Calculate padding needed
				padding := maxBranchLen - visualLength(r.branch)
				fmt.Printf("%s", branchDisplay)
				if padding > 0 {
					fmt.Print(strings.Repeat(" ", padding))
				}
			} else {
				branchColor.Printf("%-*s", maxBranchLen, r.branch)
			}
		}
		fmt.Println()
	}
	
	return nil
}

// visualLength calculates the visual length of a string (ignoring ANSI color codes)
func visualLength(s string) int {
	length := 0
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		if r == '\x1b' {
			// Skip ANSI escape sequence
			for len(s) > 0 && s[0] != 'm' {
				s = s[1:]
			}
			if len(s) > 0 {
				s = s[1:] // Skip 'm'
			}
			continue
		}
		length++
	}
	return length
}

