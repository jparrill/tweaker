package utils

import (
	"fmt"
	"regexp"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
)

// ValidateDeploymentName validates a Kubernetes deployment name
func ValidateDeploymentName(name string) error {
	if name == "" {
		return fmt.Errorf("deployment name cannot be empty")
	}

	// Kubernetes name validation (RFC 1123 subdomain)
	valid := regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`)
	if !valid.MatchString(name) {
		return fmt.Errorf("invalid deployment name '%s': must be a valid DNS subdomain", name)
	}

	if len(name) > 253 {
		return fmt.Errorf("deployment name '%s' is too long (max 253 characters)", name)
	}

	return nil
}

// ValidateNamespace validates a Kubernetes namespace name
func ValidateNamespace(namespace string) error {
	if namespace == "" {
		return fmt.Errorf("namespace cannot be empty")
	}

	// Kubernetes namespace validation (RFC 1123 label)
	valid := regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	if !valid.MatchString(namespace) {
		return fmt.Errorf("invalid namespace '%s': must be a valid DNS label", namespace)
	}

	if len(namespace) > 63 {
		return fmt.Errorf("namespace '%s' is too long (max 63 characters)", namespace)
	}

	// Check for reserved namespaces
	reserved := []string{"kube-system", "kube-public", "kube-node-lease"}
	for _, res := range reserved {
		if namespace == res {
			return fmt.Errorf("namespace '%s' is reserved and should not be modified", namespace)
		}
	}

	return nil
}

// ValidateEnvironmentVariableName validates an environment variable name
func ValidateEnvironmentVariableName(name string) error {
	if name == "" {
		return fmt.Errorf("environment variable name cannot be empty")
	}

	// Environment variable name validation
	valid := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	if !valid.MatchString(name) {
		return fmt.Errorf("invalid environment variable name '%s': must start with letter or underscore, followed by letters, numbers, or underscores", name)
	}

	return nil
}

// ValidateResourceQuantity validates a Kubernetes resource quantity
func ValidateResourceQuantity(quantity string, resourceType string) error {
	if quantity == "" {
		return nil // Empty quantities are allowed (means unset)
	}

	_, err := resource.ParseQuantity(quantity)
	if err != nil {
		return fmt.Errorf("invalid %s quantity '%s': %w", resourceType, quantity, err)
	}

	return nil
}

// ValidateContainerName validates a container name
func ValidateContainerName(name string) error {
	if name == "" {
		return nil // Empty container name is allowed (defaults to first container)
	}

	// Container name validation (RFC 1123 label)
	valid := regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	if !valid.MatchString(name) {
		return fmt.Errorf("invalid container name '%s': must be a valid DNS label", name)
	}

	if len(name) > 63 {
		return fmt.Errorf("container name '%s' is too long (max 63 characters)", name)
	}

	return nil
}

// ValidateEnvironmentVariables validates a map of environment variables
func ValidateEnvironmentVariables(envVars map[string]string) error {
	for name, value := range envVars {
		if err := ValidateEnvironmentVariableName(name); err != nil {
			return err
		}

		// Check for potentially dangerous environment variables
		dangerous := []string{"PATH", "LD_LIBRARY_PATH", "HOME", "USER"}
		for _, danger := range dangerous {
			if strings.ToUpper(name) == danger {
				fmt.Printf("Warning: Modifying '%s' environment variable can be dangerous\n", name)
			}
		}

		// Warn about very long values
		if len(value) > 1000 {
			fmt.Printf("Warning: Environment variable '%s' has a very long value (%d characters)\n", name, len(value))
		}
	}

	return nil
}

// ParseAndValidateEnvironmentVariable parses and validates an environment variable string
func ParseAndValidateEnvironmentVariable(envVar string) (string, string, error) {
	parts := strings.SplitN(envVar, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid environment variable format: %s (expected KEY=VALUE)", envVar)
	}

	name := parts[0]
	value := parts[1]

	if err := ValidateEnvironmentVariableName(name); err != nil {
		return "", "", err
	}

	return name, value, nil
}