package docker

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Client wraps Docker CLI operations
type Client struct{}

// NewClient creates a new Docker client
func NewClient() *Client {
	return &Client{}
}

// ComposeUp starts services using docker compose
func (c *Client) ComposeUp(workdir string, services ...string) error {
	args := []string{"compose", "up", "-d"}
	args = append(args, services...)
	
	cmd := exec.Command("docker", args...)
	cmd.Dir = workdir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to start docker compose: %w", err)
	}
	return nil
}

// ComposeDown stops services using docker compose
func (c *Client) ComposeDown(workdir string, removeVolumes bool) error {
	args := []string{"compose", "down"}
	if removeVolumes {
		args = append(args, "-v")
	}
	
	cmd := exec.Command("docker", args...)
	cmd.Dir = workdir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stop docker compose: %w", err)
	}
	return nil
}

// ComposePs returns running services for a compose project
func (c *Client) ComposePs(workdir string) ([]ServiceInfo, error) {
	cmd := exec.Command("docker", "compose", "ps", "--format", "json")
	cmd.Dir = workdir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list compose services: %w", err)
	}

	var services []ServiceInfo
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var service ServiceInfo
		if err := json.Unmarshal([]byte(line), &service); err != nil {
			continue
		}
		services = append(services, service)
	}
	return services, nil
}

// ServiceInfo represents a Docker Compose service
type ServiceInfo struct {
	Name   string `json:"Name"`
	State  string `json:"State"`
	Ports  string `json:"Ports"`
}

// IsAvailable checks if Docker CLI is available
func (c *Client) IsAvailable() bool {
	cmd := exec.Command("docker", "version")
	return cmd.Run() == nil
}







