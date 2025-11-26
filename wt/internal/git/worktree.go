package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// WorktreeInfo represents information about a Git worktree
type WorktreeInfo struct {
	Path       string
	Branch     string
	IsDetached bool
}

// FindRepositoryRoot finds the Git repository root
func FindRepositoryRoot(startDir string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = startDir
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to find repository root: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// ListWorktrees returns all worktrees for the repository
func ListWorktrees(repoRoot string) ([]WorktreeInfo, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	cmd.Dir = repoRoot
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	var worktrees []WorktreeInfo
	lines := strings.Split(string(output), "\n")
	
	var current WorktreeInfo
	for _, line := range lines {
		if strings.HasPrefix(line, "worktree ") {
			if current.Path != "" {
				worktrees = append(worktrees, current)
			}
			current = WorktreeInfo{
				Path: strings.TrimPrefix(line, "worktree "),
			}
		} else if strings.HasPrefix(line, "branch ") {
			// Prefer branch line over HEAD line for more accurate branch name
			branch := strings.TrimPrefix(line, "branch ")
			if branch != "" {
				current.Branch = strings.TrimPrefix(branch, "refs/heads/")
				current.IsDetached = false
			}
		} else if strings.HasPrefix(line, "HEAD ") {
			head := strings.TrimPrefix(line, "HEAD ")
			// Only use HEAD if branch wasn't already set
			if head != "" && current.Branch == "" {
				// Check if detached (all zeros or not a ref)
				if head == "0000000000000000000000000000000000000000" || !strings.HasPrefix(head, "refs/heads/") {
					current.IsDetached = true
					if len(head) >= 7 {
						current.Branch = head[:7] // Short commit hash
					} else {
						current.Branch = head
					}
				} else {
					current.Branch = strings.TrimPrefix(head, "refs/heads/")
					current.IsDetached = false
				}
			}
		}
	}
	if current.Path != "" {
		worktrees = append(worktrees, current)
	}

	return worktrees, nil
}

// CreateWorktree creates a new worktree for a branch
func CreateWorktree(repoRoot, branchName, worktreePath string, createBranch bool) error {
	args := []string{"worktree", "add"}
	
	if createBranch {
		args = append(args, "-b", branchName)
	} else {
		args = append(args, branchName)
	}
	
	args = append(args, worktreePath)
	
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create worktree: %w", err)
	}
	return nil
}

// RemoveWorktree removes a worktree
func RemoveWorktree(repoRoot, worktreePath string) error {
	cmd := exec.Command("git", "worktree", "remove", worktreePath)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}
	return nil
}

// RemoveWorktreeForce removes a worktree forcefully
func RemoveWorktreeForce(repoRoot, worktreePath string) error {
	cmd := exec.Command("git", "worktree", "remove", "--force", worktreePath)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}
	return nil
}

// DeleteBranch deletes a branch
func DeleteBranch(repoRoot, branchName string) error {
	cmd := exec.Command("git", "branch", "-d", branchName)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete branch: %w", err)
	}
	return nil
}

// DeleteBranchForce deletes a branch forcefully
func DeleteBranchForce(repoRoot, branchName string) error {
	cmd := exec.Command("git", "branch", "-D", branchName)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete branch: %w", err)
	}
	return nil
}

// GetUpstreamBranch returns the upstream branch name for a given branch
func GetUpstreamBranch(repoRoot, branchName string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", branchName+"@{u}")
	cmd.Dir = repoRoot
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get upstream branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// IsUpstreamGone checks if the upstream branch is gone
func IsUpstreamGone(repoRoot, branchName string) (bool, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", branchName+"@{u}")
	cmd.Dir = repoRoot
	err := cmd.Run()
	if err != nil {
		// Check if it's because the upstream is gone
		statusCmd := exec.Command("git", "branch", "-vv")
		statusCmd.Dir = repoRoot
		output, err := statusCmd.Output()
		if err != nil {
			return false, fmt.Errorf("failed to check branch status: %w", err)
		}
		
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, branchName) && strings.Contains(line, ": gone]") {
				return true, nil
			}
		}
		return false, nil
	}
	return false, nil
}

// FetchPrune runs git fetch --prune
func FetchPrune(repoRoot string) error {
	cmd := exec.Command("git", "fetch", "--prune")
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to fetch prune: %w", err)
	}
	return nil
}

// GetCurrentBranch returns the current branch name
func GetCurrentBranch(repoRoot string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoRoot
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetDefaultBranch returns the default branch name for the repository
// Tries multiple methods: git symbolic-ref, init.defaultBranch config, or common defaults
func GetDefaultBranch(repoRoot string) (string, error) {
	// Try git symbolic-ref refs/remotes/origin/HEAD first
	cmd := exec.Command("git", "symbolic-ref", "refs/remotes/origin/HEAD")
	cmd.Dir = repoRoot
	output, err := cmd.Output()
	if err == nil {
		ref := strings.TrimSpace(string(output))
		// Extract branch name from refs/remotes/origin/main or similar
		if strings.HasPrefix(ref, "refs/remotes/origin/") {
			return strings.TrimPrefix(ref, "refs/remotes/origin/"), nil
		}
	}

	// Try git config init.defaultBranch
	cmd = exec.Command("git", "config", "--get", "init.defaultBranch")
	cmd.Dir = repoRoot
	output, err = cmd.Output()
	if err == nil {
		branch := strings.TrimSpace(string(output))
		if branch != "" {
			return branch, nil
		}
	}

	// Try common defaults: main, master, develop
	for _, branch := range []string{"main", "master", "develop"} {
		cmd = exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
		cmd.Dir = repoRoot
		if cmd.Run() == nil {
			return branch, nil
		}
	}

	return "", fmt.Errorf("could not determine default branch")
}

// CheckoutBranch checks out a branch in the given directory
func CheckoutBranch(repoRoot, branchName string) error {
	cmd := exec.Command("git", "checkout", branchName)
	cmd.Dir = repoRoot
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to checkout branch: %w", err)
	}
	return nil
}

// GetWorktreePath returns the path of a worktree for a given branch
func GetWorktreePath(repoRoot, branchName string) (string, error) {
	worktrees, err := ListWorktrees(repoRoot)
	if err != nil {
		return "", err
	}
	
	for _, wt := range worktrees {
		if wt.Branch == branchName {
			return wt.Path, nil
		}
	}
	return "", fmt.Errorf("worktree for branch %s not found", branchName)
}

// IsWorktree checks if a directory is a worktree
func IsWorktree(path string) bool {
	gitFile := filepath.Join(path, ".git")
	// Worktrees have a .git file (not directory) pointing to the main repo
	// Check if it's a file
	cmd := exec.Command("test", "-f", gitFile)
	return cmd.Run() == nil
}

// GetMainRepositoryRoot finds the main repository root, even when called from a worktree
// It uses git rev-parse --git-common-dir to find the main repo's .git directory
func GetMainRepositoryRoot(startDir string) (string, error) {
	// Use git rev-parse --git-common-dir to get the main repo's .git directory
	// This works even when in a worktree
	cmd := exec.Command("git", "rev-parse", "--git-common-dir")
	cmd.Dir = startDir
	output, err := cmd.Output()
	if err != nil {
		// Fallback to --show-toplevel if --git-common-dir fails
		return FindRepositoryRoot(startDir)
	}
	
	gitCommonDir := strings.TrimSpace(string(output))
	
	// Resolve to absolute path
	// git-common-dir might return absolute or relative path
	var gitCommonDirAbs string
	if filepath.IsAbs(gitCommonDir) {
		gitCommonDirAbs = gitCommonDir
	} else {
		// Relative path - resolve relative to startDir
		gitCommonDirAbs = filepath.Join(startDir, gitCommonDir)
	}
	
	gitCommonDirAbs, err = filepath.Abs(gitCommonDirAbs)
	if err != nil {
		return "", fmt.Errorf("failed to resolve git common dir: %w", err)
	}
	
	// The main repository root is the parent directory of the .git directory
	mainRepoRoot := filepath.Dir(gitCommonDirAbs)
	return mainRepoRoot, nil
}

