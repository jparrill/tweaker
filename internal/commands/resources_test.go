package commands

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewResourcesCommand(t *testing.T) {
	cmd := NewResourcesCommand()

	// Test basic command properties
	assert.Equal(t, "resources", cmd.Use)
	assert.Contains(t, cmd.Short, "resource limits")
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

func TestResourcesCommandFlags(t *testing.T) {
	cmd := NewResourcesCommand()

	// Test flag parsing
	args := []string{
		"-d", "test-app",
		"--cpu-limit", "500m",
		"--memory-limit", "512Mi",
		"--cpu-request", "100m",
		"--memory-request", "128Mi",
		"-c", "worker",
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

	cpuLimit, err := cmd.Flags().GetString("cpu-limit")
	require.NoError(t, err)
	assert.Equal(t, "500m", cpuLimit)

	memoryLimit, err := cmd.Flags().GetString("memory-limit")
	require.NoError(t, err)
	assert.Equal(t, "512Mi", memoryLimit)

	cpuRequest, err := cmd.Flags().GetString("cpu-request")
	require.NoError(t, err)
	assert.Equal(t, "100m", cpuRequest)

	memoryRequest, err := cmd.Flags().GetString("memory-request")
	require.NoError(t, err)
	assert.Equal(t, "128Mi", memoryRequest)

	container, err := cmd.Flags().GetString("container")
	require.NoError(t, err)
	assert.Equal(t, "worker", container)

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

func TestResourcesCommandValidation(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expectedErr string
	}{
		{
			name:        "missing deployment flag",
			args:        []string{"--cpu-limit", "500m"},
			expectedErr: "deployment must be specified",
		},
		{
			name:        "missing resource specification",
			args:        []string{"-d", "test-app"},
			expectedErr: "resource specification must be provided",
		},
		{
			name:        "override and remove together",
			args:        []string{"-d", "test-app", "--cpu-limit", "500m", "--override", "--remove"},
			expectedErr: "cannot use --override and --remove flags together",
		},
		{
			name:        "container and all-containers together",
			args:        []string{"-d", "test-app", "--cpu-limit", "500m", "-c", "worker", "--all-containers"},
			expectedErr: "cannot use --container and --all-containers flags together",
		},
		{
			name:        "invalid namespace",
			args:        []string{"-d", "test-app", "--cpu-limit", "500m", "-n", "Invalid-Namespace"},
			expectedErr: "invalid namespace",
		},
		{
			name:        "invalid deployment name",
			args:        []string{"-d", "Invalid_Deployment", "--cpu-limit", "500m"},
			expectedErr: "invalid deployment name",
		},
		{
			name:        "invalid container name",
			args:        []string{"-d", "test-app", "--cpu-limit", "500m", "-c", "Invalid_Container"},
			expectedErr: "invalid container name",
		},
		{
			name:        "invalid cpu limit format",
			args:        []string{"-d", "test-app", "--cpu-limit", "invalid"},
			expectedErr: "invalid CPU limit",
		},
		{
			name:        "invalid memory limit format",
			args:        []string{"-d", "test-app", "--memory-limit", "invalid"},
			expectedErr: "invalid memory limit",
		},
		{
			name:        "invalid cpu request format",
			args:        []string{"-d", "test-app", "--cpu-request", "invalid"},
			expectedErr: "invalid CPU request",
		},
		{
			name:        "invalid memory request format",
			args:        []string{"-d", "test-app", "--memory-request", "invalid"},
			expectedErr: "invalid memory request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewResourcesCommand()
			err := cmd.ParseFlags(tt.args)
			require.NoError(t, err)

			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestResourcesCommandValidResources(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "valid cpu limit",
			args: []string{"-d", "test-app", "--cpu-limit", "500m"},
		},
		{
			name: "valid memory limit",
			args: []string{"-d", "test-app", "--memory-limit", "512Mi"},
		},
		{
			name: "valid cpu request",
			args: []string{"-d", "test-app", "--cpu-request", "100m"},
		},
		{
			name: "valid memory request",
			args: []string{"-d", "test-app", "--memory-request", "128Mi"},
		},
		{
			name: "valid all resources",
			args: []string{
				"-d", "test-app",
				"--cpu-limit", "1",
				"--memory-limit", "1Gi",
				"--cpu-request", "500m",
				"--memory-request", "512Mi",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewResourcesCommand()
			err := cmd.ParseFlags(tt.args)
			require.NoError(t, err)

			// This should fail because we don't have a real Kubernetes cluster
			// but it should pass validation and fail at the Kubernetes client creation
			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)
			assert.True(t,
				strings.Contains(err.Error(), "failed to create Kubernetes client") ||
				strings.Contains(err.Error(), "failed to update deployment") ||
				strings.Contains(err.Error(), "no such host") ||
				strings.Contains(err.Error(), "connection refused"),
				"Expected a Kubernetes connection error, got: %v", err.Error())
		})
	}
}

func TestResourcesCommandRemoveMode(t *testing.T) {
	cmd := NewResourcesCommand()

	removeArgs := []string{
		"-d", "test-app",
		"--cpu-limit", "dummy",
		"--memory-limit", "dummy",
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

func TestResourcesCommandResourceDetection(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectResource bool
	}{
		{
			name:           "cpu-limit provided",
			args:           []string{"-d", "app", "--cpu-limit", "500m"},
			expectResource: true,
		},
		{
			name:           "memory-limit provided",
			args:           []string{"-d", "app", "--memory-limit", "512Mi"},
			expectResource: true,
		},
		{
			name:           "cpu-request provided",
			args:           []string{"-d", "app", "--cpu-request", "100m"},
			expectResource: true,
		},
		{
			name:           "memory-request provided",
			args:           []string{"-d", "app", "--memory-request", "128Mi"},
			expectResource: true,
		},
		{
			name:           "no resources provided",
			args:           []string{"-d", "app"},
			expectResource: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewResourcesCommand()
			err := cmd.ParseFlags(tt.args)
			require.NoError(t, err)

			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)

			if tt.expectResource {
				// Should fail at client creation or connection
				assert.True(t,
					strings.Contains(err.Error(), "failed to create Kubernetes client") ||
					strings.Contains(err.Error(), "failed to update deployment") ||
					strings.Contains(err.Error(), "no such host") ||
					strings.Contains(err.Error(), "connection refused"),
					"Expected a Kubernetes connection error, got: %v", err.Error())
			} else {
				// Should fail at resource validation
				assert.Contains(t, err.Error(), "resource specification must be provided")
			}
		})
	}
}

func TestResourcesCommandHelp(t *testing.T) {
	cmd := NewResourcesCommand()

	// Help should be accessible
	help := cmd.UsageString()
	assert.Contains(t, help, "resources")
	assert.Contains(t, help, "--deployment")
	assert.Contains(t, help, "--cpu-limit")
	assert.Contains(t, help, "--memory-limit")
	assert.Contains(t, help, "--cpu-request")
	assert.Contains(t, help, "--memory-request")

	// Check long description separately
	assert.Contains(t, cmd.Long, "Configure, override, or remove CPU and memory limits")
	assert.Contains(t, help, "--override")
	assert.Contains(t, help, "--remove")
	assert.Contains(t, help, "--all-containers")
	assert.Contains(t, help, "--container")
}

func TestResourcesCommandExamples(t *testing.T) {
	cmd := NewResourcesCommand()

	examples := cmd.Example

	// Check that examples contain key usage patterns
	assert.Contains(t, examples, "tweaker resources -d my-app")
	assert.Contains(t, examples, "--cpu-limit")
	assert.Contains(t, examples, "--memory-limit")
	assert.Contains(t, examples, "--override")
	assert.Contains(t, examples, "--remove")
	assert.Contains(t, examples, "--all-containers")
	assert.Contains(t, examples, "500m")
	assert.Contains(t, examples, "512Mi")
}

func TestResourcesCommandLongDescription(t *testing.T) {
	cmd := NewResourcesCommand()

	long := cmd.Long

	// Check that long description covers all modes
	assert.Contains(t, long, "Configure, override, or remove")
	assert.Contains(t, long, "CPU and memory")
	assert.Contains(t, long, "container name")
}

func TestResourcesCommandFlagDescriptions(t *testing.T) {
	cmd := NewResourcesCommand()

	// Check that all flags have proper descriptions
	deploymentFlag := cmd.Flags().Lookup("deployment")
	require.NotNil(t, deploymentFlag)
	assert.Contains(t, deploymentFlag.Usage, "Deployment names")

	cpuLimitFlag := cmd.Flags().Lookup("cpu-limit")
	require.NotNil(t, cpuLimitFlag)
	assert.Contains(t, cpuLimitFlag.Usage, "CPU limit")

	memoryLimitFlag := cmd.Flags().Lookup("memory-limit")
	require.NotNil(t, memoryLimitFlag)
	assert.Contains(t, memoryLimitFlag.Usage, "Memory limit")

	cpuRequestFlag := cmd.Flags().Lookup("cpu-request")
	require.NotNil(t, cpuRequestFlag)
	assert.Contains(t, cpuRequestFlag.Usage, "CPU request")

	memoryRequestFlag := cmd.Flags().Lookup("memory-request")
	require.NotNil(t, memoryRequestFlag)
	assert.Contains(t, memoryRequestFlag.Usage, "Memory request")

	containerFlag := cmd.Flags().Lookup("container")
	require.NotNil(t, containerFlag)
	assert.Contains(t, containerFlag.Usage, "Container name")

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

func TestResourcesCommandFlagShortcuts(t *testing.T) {
	cmd := NewResourcesCommand()

	// Test that flag shortcuts work
	args := []string{"-d", "app", "-c", "worker", "-o", "-r", "-a", "-n", "test", "-k", "/path"}
	err := cmd.ParseFlags(args)
	require.NoError(t, err)

	// Verify shortcuts are parsed correctly
	deployment, _ := cmd.Flags().GetStringSlice("deployment")
	assert.Equal(t, []string{"app"}, deployment)

	container, _ := cmd.Flags().GetString("container")
	assert.Equal(t, "worker", container)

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

func TestResourcesCommandMultipleDeployments(t *testing.T) {
	cmd := NewResourcesCommand()

	// Test comma-separated deployments
	args1 := []string{
		"-d", "app1,app2,app3",
		"--cpu-limit", "500m",
	}

	err := cmd.ParseFlags(args1)
	require.NoError(t, err)

	// Test multiple deployment flags
	cmd2 := NewResourcesCommand()
	args2 := []string{
		"-d", "app1",
		"-d", "app2",
		"-d", "app3",
		"--memory-limit", "512Mi",
	}

	err = cmd2.ParseFlags(args2)
	require.NoError(t, err)
}

func TestResourcesCommandValidResourceFormats(t *testing.T) {
	validFormats := []struct {
		name  string
		flag  string
		value string
	}{
		{"cpu millicores", "--cpu-limit", "500m"},
		{"cpu cores", "--cpu-limit", "2"},
		{"cpu decimal", "--cpu-limit", "1.5"},
		{"memory Mi", "--memory-limit", "512Mi"},
		{"memory Gi", "--memory-limit", "1Gi"},
		{"memory Ki", "--memory-limit", "1024Ki"},
		{"cpu request millicores", "--cpu-request", "100m"},
		{"memory request Mi", "--memory-request", "128Mi"},
	}

	for _, test := range validFormats {
		t.Run(test.name, func(t *testing.T) {
			cmd := NewResourcesCommand()
			args := []string{"-d", "test-app", test.flag, test.value}

			err := cmd.ParseFlags(args)
			require.NoError(t, err)

			// Should pass validation and fail at client creation
			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)
			assert.True(t,
				strings.Contains(err.Error(), "failed to create Kubernetes client") ||
				strings.Contains(err.Error(), "failed to update deployment") ||
				strings.Contains(err.Error(), "no such host") ||
				strings.Contains(err.Error(), "connection refused"),
				"Expected a Kubernetes connection error, got: %v", err.Error())
		})
	}
}

func TestResourcesCommandRemoveOperations(t *testing.T) {
	removeOperations := []struct {
		name string
		args []string
	}{
		{
			"remove cpu limit only",
			[]string{"-d", "app", "--cpu-limit", "dummy", "--remove"},
		},
		{
			"remove memory limit only",
			[]string{"-d", "app", "--memory-limit", "dummy", "--remove"},
		},
		{
			"remove cpu request only",
			[]string{"-d", "app", "--cpu-request", "dummy", "--remove"},
		},
		{
			"remove memory request only",
			[]string{"-d", "app", "--memory-request", "dummy", "--remove"},
		},
		{
			"remove all limits",
			[]string{"-d", "app", "--cpu-limit", "dummy", "--memory-limit", "dummy", "--remove"},
		},
		{
			"remove all requests",
			[]string{"-d", "app", "--cpu-request", "dummy", "--memory-request", "dummy", "--remove"},
		},
		{
			"remove all resources",
			[]string{"-d", "app", "--cpu-limit", "dummy", "--memory-limit", "dummy", "--cpu-request", "dummy", "--memory-request", "dummy", "--remove"},
		},
	}

	for _, test := range removeOperations {
		t.Run(test.name, func(t *testing.T) {
			cmd := NewResourcesCommand()
			err := cmd.ParseFlags(test.args)
			require.NoError(t, err)

			// Should pass validation and fail at client creation
			err = cmd.RunE(cmd, []string{})
			require.Error(t, err)
			assert.True(t,
				strings.Contains(err.Error(), "failed to create Kubernetes client") ||
				strings.Contains(err.Error(), "failed to update deployment") ||
				strings.Contains(err.Error(), "no such host") ||
				strings.Contains(err.Error(), "connection refused"),
				"Expected a Kubernetes connection error, got: %v", err.Error())
		})
	}
}