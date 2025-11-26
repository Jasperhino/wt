package docker

import (
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
)

// FindFreePort finds an available port on the host
func FindFreePort() (int, error) {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:0")
	if err != nil {
		return 0, fmt.Errorf("failed to resolve address: %w", err)
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return 0, fmt.Errorf("failed to listen: %w", err)
	}
	defer l.Close()

	return l.Addr().(*net.TCPAddr).Port, nil
}

// GetContainerPorts returns the host ports mapped to a container's ports
func GetContainerPorts(containerName string) (map[string]int, error) {
	cmd := exec.Command("docker", "port", containerName)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get container ports: %w", err)
	}

	ports := make(map[string]int)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		// Format: "80/tcp -> 0.0.0.0:8080"
		parts := strings.Split(line, "->")
		if len(parts) != 2 {
			continue
		}
		containerPort := strings.TrimSpace(strings.Split(parts[0], "/")[0])
		hostAddr := strings.TrimSpace(parts[1])
		hostPortStr := strings.Split(hostAddr, ":")[1]
		hostPort, err := strconv.Atoi(hostPortStr)
		if err != nil {
			continue
		}
		ports[containerPort] = hostPort
	}
	return ports, nil
}

// GetServicePorts returns the host ports for services in a compose project
func (c *Client) GetServicePorts(workdir, projectName string, serviceNames []string) (map[string]map[string]int, error) {
	result := make(map[string]map[string]int)
	
	for _, serviceName := range serviceNames {
		// Get container name: project-service-1
		containerName := fmt.Sprintf("%s-%s-1", projectName, serviceName)
		ports, err := GetContainerPorts(containerName)
		if err != nil {
			// Service might not be running, skip
			continue
		}
		result[serviceName] = ports
	}
	
	return result, nil
}

// FindFreePorts finds free ports for multiple services
func FindFreePorts(count int) ([]int, error) {
	ports := make([]int, count)
	for i := 0; i < count; i++ {
		port, err := FindFreePort()
		if err != nil {
			return nil, err
		}
		ports[i] = port
	}
	return ports, nil
}







