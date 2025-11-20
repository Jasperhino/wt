package commands

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|fish|zsh]",
	Short: "Install shell completions",
	Long: `Install shell completions for bash, fish, or zsh.
Automatically detects your shell and installs completions to the appropriate location.

If no shell is specified, auto-detection is used.`,
	Args: cobra.MaximumNArgs(1),
	ValidArgs: []string{"bash", "fish", "zsh"},
	RunE: runCompletion,
}

func init() {
	rootCmd.AddCommand(completionCmd)
}

func runCompletion(cmd *cobra.Command, args []string) error {
	var shell string
	if len(args) > 0 {
		shell = strings.ToLower(args[0])
		if shell != "bash" && shell != "fish" && shell != "zsh" {
			return fmt.Errorf("unsupported shell: %s. Must be bash, fish, or zsh", args[0])
		}
	} else {
		shell = detectShell()
		if shell == "" {
			return fmt.Errorf("could not detect shell. Please specify: wt completion [bash|fish|zsh]")
		}
	}

	fmt.Printf("Detected shell: %s\n", shell)
	fmt.Printf("Installing completions for %s...\n", shell)

	// Generate completion script
	var completionScript string
	var err error

	switch shell {
	case "bash":
		completionScript, err = generateBashCompletion(cmd.Root())
	case "fish":
		completionScript, err = generateFishCompletion(cmd.Root())
	case "zsh":
		completionScript, err = generateZshCompletion(cmd.Root())
	default:
		return fmt.Errorf("unsupported shell: %s", shell)
	}

	if err != nil {
		return fmt.Errorf("failed to generate completion script: %w", err)
	}

	// Install completion script
	if err := installCompletion(shell, completionScript); err != nil {
		return fmt.Errorf("failed to install completion: %w", err)
	}

	fmt.Printf("✓ Completions installed successfully for %s\n", shell)
	
	switch shell {
	case "bash":
		fmt.Println("Please restart your shell or run: source ~/.bashrc")
	case "zsh":
		fmt.Println("Please restart your shell or run: source ~/.zshrc")
	case "fish":
		fmt.Println("Completions are automatically loaded. Restart your shell to use them.")
	}

	return nil
}

func detectShell() string {
	// Check SHELL environment variable
	shell := os.Getenv("SHELL")
	if shell != "" {
		shellName := filepath.Base(shell)
		if shellName == "bash" || shellName == "zsh" || shellName == "fish" {
			return shellName
		}
	}

	// Check parent process
	ppid := os.Getppid()
	if ppid > 0 {
		// Try to get process name (platform-specific)
		if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
			cmd := exec.Command("ps", "-p", fmt.Sprintf("%d", ppid), "-o", "comm=")
			if output, err := cmd.Output(); err == nil {
				procName := strings.TrimSpace(string(output))
				if strings.Contains(procName, "bash") {
					return "bash"
				}
				if strings.Contains(procName, "zsh") {
					return "zsh"
				}
				if strings.Contains(procName, "fish") {
					return "fish"
				}
			}
		}
	}

	// Default to bash on Unix systems
	if runtime.GOOS != "windows" {
		return "bash"
	}

	return ""
}

func generateBashCompletion(rootCmd *cobra.Command) (string, error) {
	var buf bytes.Buffer
	err := rootCmd.GenBashCompletion(&buf)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func generateFishCompletion(rootCmd *cobra.Command) (string, error) {
	var buf bytes.Buffer
	err := rootCmd.GenFishCompletion(&buf, true)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func generateZshCompletion(rootCmd *cobra.Command) (string, error) {
	var buf bytes.Buffer
	err := rootCmd.GenZshCompletion(&buf)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func installCompletion(shell, script string) error {
	var installPath string
	var installDir string

	switch shell {
	case "bash":
		// Try multiple locations for bash
		homeDir, _ := os.UserHomeDir()
		
		// Try ~/.local/share/bash-completion/completions/ (modern location)
		localShare := filepath.Join(homeDir, ".local", "share", "bash-completion", "completions")
		if dirExists(localShare) {
			installDir = localShare
			installPath = filepath.Join(installDir, "wt")
		} else {
			// Fallback to ~/.bash_completion.d/
			installDir = filepath.Join(homeDir, ".bash_completion.d")
			if err := os.MkdirAll(installDir, 0755); err == nil {
				installPath = filepath.Join(installDir, "wt")
			} else {
				// Last resort: ~/.bash_completion
				installPath = filepath.Join(homeDir, ".bash_completion")
				// Append to existing file or create new
				if existing, err := os.ReadFile(installPath); err == nil {
					script = string(existing) + "\n" + script
				}
			}
		}

	case "fish":
		homeDir, _ := os.UserHomeDir()
		installDir = filepath.Join(homeDir, ".config", "fish", "completions")
		if err := os.MkdirAll(installDir, 0755); err != nil {
			return fmt.Errorf("failed to create fish completions directory: %w", err)
		}
		installPath = filepath.Join(installDir, "wt.fish")

	case "zsh":
		homeDir, _ := os.UserHomeDir()
		
		// Try ~/.local/share/zsh/site-functions/ (modern location)
		localShare := filepath.Join(homeDir, ".local", "share", "zsh", "site-functions")
		if dirExists(localShare) {
			installDir = localShare
			installPath = filepath.Join(installDir, "_wt")
		} else {
			// Fallback to ~/.zsh_completion.d/
			installDir = filepath.Join(homeDir, ".zsh_completion.d")
			if err := os.MkdirAll(installDir, 0755); err == nil {
				installPath = filepath.Join(installDir, "_wt")
			} else {
				// Last resort: add to ~/.zshrc
				zshrcPath := filepath.Join(homeDir, ".zshrc")
				completionLine := fmt.Sprintf("\n# wt completion\nfpath=(~/.zsh_completion.d $fpath)\nautoload -U compinit\ncompinit\n")
				
				// Check if already added
				existing, _ := os.ReadFile(zshrcPath)
				if !strings.Contains(string(existing), "# wt completion") {
					if err := appendToFile(zshrcPath, completionLine); err != nil {
						return fmt.Errorf("failed to update .zshrc: %w", err)
					}
				}
				
				installDir = filepath.Join(homeDir, ".zsh_completion.d")
				os.MkdirAll(installDir, 0755)
				installPath = filepath.Join(installDir, "_wt")
			}
		}

	default:
		return fmt.Errorf("unsupported shell: %s", shell)
	}

	// Write completion script
	if err := os.WriteFile(installPath, []byte(script), 0644); err != nil {
		return fmt.Errorf("failed to write completion file: %w", err)
	}

	fmt.Printf("  Installed to: %s\n", installPath)
	return nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func appendToFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

