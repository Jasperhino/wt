package files

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
)

// CopyFiles copies files matching patterns from source to destination
func CopyFiles(sourceDir, destDir string, patterns []string, ignorePatterns []string) error {
	var filesToCopy []string
	
	// Create filesystem from source directory
	sourceFS := os.DirFS(sourceDir)
	
	// Collect all matching files
	for _, pattern := range patterns {
		matches, err := doublestar.Glob(sourceFS, pattern)
		if err != nil {
			return fmt.Errorf("invalid pattern %s: %w", pattern, err)
		}
		
		for _, match := range matches {
			// Resolve full path
			fullPath := filepath.Join(sourceDir, match)
			
			// Check if file should be ignored
			shouldIgnore := false
			for _, ignorePattern := range ignorePatterns {
				matched, _ := doublestar.Match(ignorePattern, match)
				if matched {
					shouldIgnore = true
					break
				}
			}
			
			if !shouldIgnore {
				filesToCopy = append(filesToCopy, fullPath)
			}
		}
	}
	
	// Copy files
	for _, srcPath := range filesToCopy {
		relPath, err := filepath.Rel(sourceDir, srcPath)
		if err != nil {
			continue
		}
		
		destPath := filepath.Join(destDir, relPath)
		
		// Create destination directory
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
		
		// Copy file
		if err := copyFile(srcPath, destPath); err != nil {
			return fmt.Errorf("failed to copy %s: %w", relPath, err)
		}
	}
	
	return nil
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	
	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}
	
	// Copy file mode
	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}
	
	return os.Chmod(dst, srcInfo.Mode())
}

