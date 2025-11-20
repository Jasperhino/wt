package docker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jasper/wt/internal/config"
)

// GenerateComposeOverride generates a docker-compose.override.yml file
func GenerateComposeOverride(workdir string, cfg *config.Config, stack *config.DockerStack, projectName string, portMappings map[string]int, mainPorts map[string]map[string]int) error {
	var override OverrideFile
	
	// Set project name
	override.Version = "3.8"
	override.Services = make(map[string]ServiceOverride)
	
	// Process included services (services to start in worktree)
	for _, serviceName := range stack.Include {
		serviceOverride := ServiceOverride{}
		
		// Set port mappings if auto_ports is enabled
		if stack.AutoPorts {
			if port, ok := portMappings[serviceName]; ok {
				serviceOverride.Ports = []string{fmt.Sprintf("%d:%d", port, port)}
			}
			
			// Set environment variables for port
			if svcCfg, ok := cfg.Docker.Services[serviceName]; ok {
				if svcCfg.PortEnvVar != "" {
					if port, ok := portMappings[serviceName]; ok {
						if serviceOverride.Environment == nil {
							serviceOverride.Environment = make(map[string]string)
						}
						serviceOverride.Environment[svcCfg.PortEnvVar] = fmt.Sprintf("%d", port)
					}
				}
			}
		}
		
		// Inject main stack ports as environment variables for linked services
		if mainPorts != nil && len(stack.LinkToMain) > 0 {
			if serviceOverride.Environment == nil {
				serviceOverride.Environment = make(map[string]string)
			}
			
			for _, linkedService := range stack.LinkToMain {
				if ports, ok := mainPorts[linkedService]; ok {
					if svcCfg, ok := cfg.Docker.Services[linkedService]; ok {
						if svcCfg.HostPortEnvVar != "" {
							// Find the first port (usually the main service port)
							// Prefer common ports, otherwise take the first one
							var hostPort int
							found := false
							for containerPort, hp := range ports {
								if containerPort == "80" || containerPort == "3000" || containerPort == "8080" || containerPort == "5432" {
									hostPort = hp
									found = true
									break
								}
							}
							if !found && len(ports) > 0 {
								// Take the first port if no common port found
								for _, hp := range ports {
									hostPort = hp
									found = true
									break
								}
							}
							if found {
								serviceOverride.Environment[svcCfg.HostPortEnvVar] = fmt.Sprintf("%d", hostPort)
							}
						}
					}
				}
			}
		}
		
		override.Services[serviceName] = serviceOverride
	}
	
	// Write override file
	overridePath := filepath.Join(workdir, "docker-compose.override.yml")
	return WriteOverrideFile(overridePath, override)
}

// OverrideFile represents a docker-compose override file
type OverrideFile struct {
	Version  string                      `yaml:"version"`
	Services map[string]ServiceOverride  `yaml:"services"`
}

// ServiceOverride represents service overrides
type ServiceOverride struct {
	Ports       []string          `yaml:"ports,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
}

// WriteOverrideFile writes the override file as YAML
func WriteOverrideFile(path string, override OverrideFile) error {
	// Simple YAML generation (could use a YAML library for more complex cases)
	var builder strings.Builder
	
	builder.WriteString("version: \"3.8\"\n")
	builder.WriteString("services:\n")
	
	for serviceName, service := range override.Services {
		builder.WriteString(fmt.Sprintf("  %s:\n", serviceName))
		
		if len(service.Ports) > 0 {
			builder.WriteString("    ports:\n")
			for _, port := range service.Ports {
				builder.WriteString(fmt.Sprintf("      - \"%s\"\n", port))
			}
		}
		
		if len(service.Environment) > 0 {
			builder.WriteString("    environment:\n")
			for key, value := range service.Environment {
				builder.WriteString(fmt.Sprintf("      %s: \"%s\"\n", key, value))
			}
		}
		
		if len(service.Volumes) > 0 {
			builder.WriteString("    volumes:\n")
			for _, volume := range service.Volumes {
				builder.WriteString(fmt.Sprintf("      - %s\n", volume))
			}
		}
	}
	
	return os.WriteFile(path, []byte(builder.String()), 0644)
}

// GetProjectNameFromCompose extracts the project name from docker-compose.yml
func GetProjectNameFromCompose(workdir, composeFile string) (string, error) {
	composePath := filepath.Join(workdir, composeFile)
	data, err := os.ReadFile(composePath)
	if err != nil {
		return "", fmt.Errorf("failed to read compose file: %w", err)
	}
	
	// Simple parsing - look for name: field
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "name:") {
			name := strings.TrimSpace(strings.TrimPrefix(line, "name:"))
			name = strings.Trim(name, "\"'")
			return name, nil
		}
	}
	
	// Default: use directory name
	return filepath.Base(workdir), nil
}

