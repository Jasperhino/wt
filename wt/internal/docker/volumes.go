package docker

import (
	"fmt"
	"os/exec"
	"strings"
)

// CloneVolume clones a volume from source to destination using tar
func (c *Client) CloneVolume(sourceVol, destVol string) error {
	// Use tar to copy data between volumes via a helper container
	helperName := fmt.Sprintf("wt-volume-clone-%s", strings.ReplaceAll(destVol, "_", "-"))
	
	// Remove helper if it exists
	exec.Command("docker", "rm", "-f", helperName).Run()
	
	// Create destination volume if it doesn't exist
	if !VolumeExists(destVol) {
		if err := CreateVolume(destVol); err != nil {
			return fmt.Errorf("failed to create destination volume: %w", err)
		}
	}
	
	// Copy data using tar: source -> tar stream -> destination
	// This is more reliable than cp -a
	copyCmd := exec.Command("docker", "run", "--rm",
		"-v", sourceVol+":/source:ro",
		"-v", destVol+":/dest",
		"alpine", "sh", "-c", "cd /source && tar -cf - . | (cd /dest && tar -xf -)")
	
	if err := copyCmd.Run(); err != nil {
		return fmt.Errorf("failed to copy volume data: %w", err)
	}
	
	return nil
}

// GetVolumeName returns the full volume name for a compose project
func GetVolumeName(projectName, volumeName string) string {
	return fmt.Sprintf("%s_%s", projectName, volumeName)
}

// VolumeExists checks if a volume exists
func VolumeExists(volumeName string) bool {
	cmd := exec.Command("docker", "volume", "inspect", volumeName)
	return cmd.Run() == nil
}

// CreateVolume creates a new volume
func CreateVolume(volumeName string) error {
	cmd := exec.Command("docker", "volume", "create", volumeName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create volume: %w", err)
	}
	return nil
}

// ListVolumes lists volumes matching a prefix
func ListVolumes(prefix string) ([]string, error) {
	cmd := exec.Command("docker", "volume", "ls", "--format", "{{.Name}}")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list volumes: %w", err)
	}
	
	var volumes []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && strings.HasPrefix(line, prefix) {
			volumes = append(volumes, line)
		}
	}
	return volumes, nil
}

