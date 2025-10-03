package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateDeploymentName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldError bool
	}{
		{"valid name", "my-app", false},
		{"valid name with numbers", "app-123", false},
		{"valid name with dots", "app.service", false},
		{"empty name", "", true},
		{"invalid uppercase", "MyApp", true},
		{"invalid underscore", "my_app", true},
		{"invalid start with dash", "-app", true},
		{"invalid end with dash", "app-", true},
		{"too long", "a" + string(make([]byte, 254)), true},
		{"valid max length", "app123", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDeploymentName(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateNamespace(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldError bool
	}{
		{"valid namespace", "production", false},
		{"valid namespace with numbers", "ns-123", false},
		{"empty namespace", "", true},
		{"invalid uppercase", "Production", true},
		{"invalid dots", "prod.ns", true},
		{"reserved kube-system", "kube-system", true},
		{"reserved kube-public", "kube-public", true},
		{"reserved kube-node-lease", "kube-node-lease", true},
		{"too long", string(make([]byte, 64)), true},
		{"valid max length", "production", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNamespace(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateEnvironmentVariableName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldError bool
	}{
		{"valid name", "API_KEY", false},
		{"valid name with numbers", "VAR_123", false},
		{"valid name starts with underscore", "_PRIVATE", false},
		{"empty name", "", true},
		{"invalid start with number", "123VAR", true},
		{"invalid dash", "API-KEY", true},
		{"invalid dot", "API.KEY", true},
		{"invalid space", "API KEY", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEnvironmentVariableName(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateResourceQuantity(t *testing.T) {
	tests := []struct {
		name         string
		quantity     string
		resourceType string
		shouldError  bool
	}{
		{"valid CPU millicores", "500m", "CPU", false},
		{"valid CPU cores", "2", "CPU", false},
		{"valid memory Mi", "512Mi", "memory", false},
		{"valid memory Gi", "1Gi", "memory", false},
		{"empty quantity", "", "CPU", false}, // Empty is allowed
		{"invalid quantity", "invalid", "CPU", true},
		{"invalid unit", "500x", "CPU", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateResourceQuantity(tt.quantity, tt.resourceType)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateContainerName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldError bool
	}{
		{"valid name", "worker", false},
		{"valid name with dash", "api-server", false},
		{"empty name", "", false}, // Empty is allowed (defaults to first container)
		{"invalid uppercase", "Worker", true},
		{"invalid underscore", "api_server", true},
		{"too long", string(make([]byte, 64)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateContainerName(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseAndValidateEnvironmentVariable(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedKey string
		expectedVal string
		shouldError bool
	}{
		{"valid env var", "API_KEY=secret123", "API_KEY", "secret123", false},
		{"valid with equals in value", "URL=http://localhost:8080", "URL", "http://localhost:8080", false},
		{"valid empty value", "EMPTY=", "EMPTY", "", false},
		{"invalid no equals", "INVALID", "", "", true},
		{"invalid empty key", "=value", "", "", true},
		{"invalid key format", "123VAR=value", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, value, err := ParseAndValidateEnvironmentVariable(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedKey, key)
				assert.Equal(t, tt.expectedVal, value)
			}
		})
	}
}

func TestValidateEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		hasError bool
	}{
		{
			name: "valid env vars",
			envVars: map[string]string{
				"API_KEY": "secret",
				"DEBUG":   "true",
			},
			hasError: false,
		},
		{
			name: "invalid env var name",
			envVars: map[string]string{
				"123INVALID": "value",
			},
			hasError: true,
		},
		{
			name: "empty env vars",
			envVars: map[string]string{},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEnvironmentVariables(tt.envVars)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}