package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func executeCommand(root *cobra.Command, args ...string) (output string, err error) {
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs(args)

	err = root.Execute()
	return buf.String(), err
}

func TestNewEnvCommand(t *testing.T) {
	cmd := NewEnvCommand()

	// Test basic command properties
	assert.Equal(t, "env", cmd.Use)
	assert.Contains(t, cmd.Short, "environment variables")
	assert.NotEmpty(t, cmd.Long)
	assert.NotEmpty(t, cmd.Example)

	// Test that required flags are marked as required
	err := cmd.ParseFlags([]string{})
	require.NoError(t, err)

	// Test that command fails without required flags
	err = cmd.RunE(cmd, []string{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "deployment must be specified")
}

func TestEnvCommandFlags(t *testing.T) {
	cmd := NewEnvCommand()

	// Test flag parsing
	args := []string{
		"-d", "test-app",
		"-e", "API_KEY=secret123",
		"-e", "DEBUG=true",
		"-n", "production",
		"-k", "/path/to/kubeconfig",
		"--override",
		"--all-containers",
	}

	err := cmd.ParseFlags(args)
	require.NoError(t, err)

	// Check flag values
	deployment, err := cmd.Flags().GetStringSlice("deployment")
	require.NoError(t, err)
	assert.Equal(t, []string{"test-app"}, deployment)

	env, err := cmd.Flags().GetStringSlice("env")
	require.NoError(t, err)
	assert.Equal(t, []string{"API_KEY=secret123", "DEBUG=true"}, env)

	namespace, err := cmd.Flags().GetString("namespace")
	require.NoError(t, err)
	assert.Equal(t, "production", namespace)

	kubeconfig, err := cmd.Flags().GetString("kubeconfig")
	require.NoError(t, err)
	assert.Equal(t, "/path/to/kubeconfig", kubeconfig)

	override, err := cmd.Flags().GetBool("override")
	require.NoError(t, err)
	assert.True(t, override)

	allContainers, err := cmd.Flags().GetBool("all-containers")
	require.NoError(t, err)
	assert.True(t, allContainers)
}

func TestEnvCommandValidation(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectedErr string
	}{
		{
			name:        "missing deployment flag",
			args:        []string{"-e", "KEY=value"},
			expectedErr: "deployment must be specified",
		},
		{
			name:        "missing env flag",
			args:        []string{"-d", "test-app"},
			expectedErr: "environment variable must be specified",
		},
		{
			name:        "override and remove together",
			args:        []string{"-d", "test-app", "-e", "KEY=value", "--override", "--remove"},
			expectedErr: "cannot use --override and --remove flags together",
		},
		{
			name:        "invalid namespace",
			args:        []string{"-d", "test-app", "-e", "KEY=value", "-n", "Invalid-Namespace"},
			expectedErr: "invalid namespace",
		},
		{
			name:        "invalid deployment name",
			args:        []string{"-d", "Invalid_Deployment", "-e", "KEY=value"},
			expectedErr: "invalid deployment name",
		},
		{
			name:        "invalid env var format for add",
			args:        []string{"-d", "test-app", "-e", "INVALID_FORMAT"},
			expectedErr: "invalid environment variable format",
		},
		{
			name:        "invalid env var name for remove",
			args:        []string{"-d", "test-app", "-e", "123INVALID", "--remove"},
			expectedErr: "invalid environment variable name",
		},
		{
			name:        "empty env var key for remove",
			args:        []string{"-d", "test-app", "--remove"},
			expectedErr: "at least one environment variable must be specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewEnvCommand()
			err := cmd.ParseFlags(tt.args)
			require.NoError(t, err)

			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestEnvCommandValidEnvironmentVariables(t *testing.T) {
	cmd := NewEnvCommand()

	validArgs := []string{
		"-d", "test-app",
		"-e", "API_KEY=secret123",
		"-e", "DEBUG=true",
		"-n", "default",
	}

	err := cmd.ParseFlags(validArgs)
	require.NoError(t, err)

	// This should fail because we don't have a real Kubernetes cluster
	// but it should pass validation and fail at the Kubernetes client creation
	err = cmd.RunE(cmd, []string{})
	require.Error(t, err)
	// It might fail with different error messages depending on kubeconfig setup
	assert.True(t,
		strings.Contains(err.Error(), "failed to create Kubernetes client") ||
		strings.Contains(err.Error(), "failed to update deployment") ||
		strings.Contains(err.Error(), "no such host") ||
		strings.Contains(err.Error(), "connection refused"),
		"Expected a Kubernetes connection error, got: %v", err.Error())
}

func TestEnvCommandRemoveMode(t *testing.T) {
	cmd := NewEnvCommand()

	removeArgs := []string{
		"-d", "test-app",
		"-e", "API_KEY",
		"-e", "DEBUG",
		"--remove",
	}

	err := cmd.ParseFlags(removeArgs)
	require.NoError(t, err)

	// This should fail at client creation, but validation should pass
	err = cmd.RunE(cmd, []string{})
	require.Error(t, err)
	assert.True(t,
		strings.Contains(err.Error(), "failed to create Kubernetes client") ||
		strings.Contains(err.Error(), "failed to update deployment") ||
		strings.Contains(err.Error(), "no such host") ||
		strings.Contains(err.Error(), "connection refused"),
		"Expected a Kubernetes connection error, got: %v", err.Error())
}

func TestEnvCommandMultipleDeployments(t *testing.T) {
	cmd := NewEnvCommand()

	// Test comma-separated deployments
	args1 := []string{
		"-d", "app1,app2,app3",
		"-e", "SHARED_CONFIG=value",
	}

	err := cmd.ParseFlags(args1)
	require.NoError(t, err)

	// Test multiple deployment flags
	cmd2 := NewEnvCommand()
	args2 := []string{
		"-d", "app1",
		"-d", "app2",
		"-d", "app3",
		"-e", "SHARED_CONFIG=value",
	}

	err = cmd2.ParseFlags(args2)
	require.NoError(t, err)
}

func TestParseCommaSeparatedList(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "single item",
			input:    []string{"app1"},
			expected: []string{"app1"},
		},
		{
			name:     "comma separated",
			input:    []string{"app1,app2,app3"},
			expected: []string{"app1", "app2", "app3"},
		},
		{
			name:     "multiple flags",
			input:    []string{"app1", "app2"},
			expected: []string{"app1", "app2"},
		},
		{
			name:     "mixed comma and flags",
			input:    []string{"app1,app2", "app3"},
			expected: []string{"app1", "app2", "app3"},
		},
		{
			name:     "with spaces",
			input:    []string{"app1, app2 , app3"},
			expected: []string{"app1", "app2", "app3"},
		},
		{
			name:     "empty items filtered",
			input:    []string{"app1,,app2"},
			expected: []string{"app1", "app2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseCommaSeparatedList(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEnvCommandHelp(t *testing.T) {
	cmd := NewEnvCommand()

	// Help should be accessible
	help := cmd.UsageString()
	assert.Contains(t, help, "env")
	assert.Contains(t, help, "environment variables")
	assert.Contains(t, help, "--deployment")
	assert.Contains(t, help, "--env")
	assert.Contains(t, help, "--override")
	assert.Contains(t, help, "--remove")
	assert.Contains(t, help, "--all-containers")
}

func TestEnvCommandExamples(t *testing.T) {
	cmd := NewEnvCommand()

	examples := cmd.Example

	// Check that examples contain key usage patterns
	assert.Contains(t, examples, "tweaker env -d my-app -e")
	assert.Contains(t, examples, "--override")
	assert.Contains(t, examples, "--remove")
	assert.Contains(t, examples, "--all-containers")
	assert.Contains(t, examples, "API_KEY=secret")
}

func TestEnvCommandLongDescription(t *testing.T) {
	cmd := NewEnvCommand()

	long := cmd.Long

	// Check that long description covers all modes
	assert.Contains(t, long, "Add, modify, or remove")
	assert.Contains(t, long, "KEY=VALUE format")
	assert.Contains(t, long, "KEY format for remove")
}

func TestEnvCommandFlagDescriptions(t *testing.T) {
	cmd := NewEnvCommand()

	// Check that all flags have proper descriptions
	deploymentFlag := cmd.Flags().Lookup("deployment")
	require.NotNil(t, deploymentFlag)
	assert.Contains(t, deploymentFlag.Usage, "Deployment names")

	envFlag := cmd.Flags().Lookup("env")
	require.NotNil(t, envFlag)
	assert.Contains(t, envFlag.Usage, "Environment variables")

	overrideFlag := cmd.Flags().Lookup("override")
	require.NotNil(t, overrideFlag)
	assert.Contains(t, overrideFlag.Usage, "Override existing")

	removeFlag := cmd.Flags().Lookup("remove")
	require.NotNil(t, removeFlag)
	assert.Contains(t, removeFlag.Usage, "Remove specified")

	allContainersFlag := cmd.Flags().Lookup("all-containers")
	require.NotNil(t, allContainersFlag)
	assert.Contains(t, allContainersFlag.Usage, "all containers")
}

func TestEnvCommandFlagShortcuts(t *testing.T) {
	cmd := NewEnvCommand()

	// Test that flag shortcuts work
	args := []string{"-d", "app", "-e", "KEY=value", "-o", "-r", "-a", "-n", "test", "-k", "/path"}
	err := cmd.ParseFlags(args)
	require.NoError(t, err)

	// Verify shortcuts are parsed correctly
	deployment, _ := cmd.Flags().GetStringSlice("deployment")
	assert.Equal(t, []string{"app"}, deployment)

	env, _ := cmd.Flags().GetStringSlice("env")
	assert.Equal(t, []string{"KEY=value"}, env)

	override, _ := cmd.Flags().GetBool("override")
	assert.True(t, override)

	remove, _ := cmd.Flags().GetBool("remove")
	assert.True(t, remove)

	allContainers, _ := cmd.Flags().GetBool("all-containers")
	assert.True(t, allContainers)

	namespace, _ := cmd.Flags().GetString("namespace")
	assert.Equal(t, "test", namespace)

	kubeconfig, _ := cmd.Flags().GetString("kubeconfig")
	assert.Equal(t, "/path", kubeconfig)
}