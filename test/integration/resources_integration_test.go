// +build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func getContainerResource(container corev1.Container, resourceType corev1.ResourceName, resourceCategory string) (resource.Quantity, bool) {
	var resourceMap corev1.ResourceList
	switch resourceCategory {
	case "limits":
		resourceMap = container.Resources.Limits
	case "requests":
		resourceMap = container.Resources.Requests
	default:
		return resource.Quantity{}, false
	}

	if resourceMap == nil {
		return resource.Quantity{}, false
	}

	quantity, found := resourceMap[resourceType]
	return quantity, found
}

func TestResourcesIntegration_AddCPULimit(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add CPU limit with override since test-app already has CPU limit configured
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment, "--cpu-limit", "500m", "--override")
	require.NoError(t, err, "Failed to add CPU limit: %s", output)

	// Verify CPU limit was set
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	cpuLimit, found := getContainerResource(container, corev1.ResourceCPU, "limits")
	assert.True(t, found, "CPU limit should be present")
	assert.Equal(t, "500m", cpuLimit.String(), "CPU limit should be 500m")
}

func TestResourcesIntegration_AddMemoryLimit(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add memory limit with override since test-app already has memory limit configured
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment, "--memory-limit", "512Mi", "--override")
	require.NoError(t, err, "Failed to add memory limit: %s", output)

	// Verify memory limit was set
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	memoryLimit, found := getContainerResource(container, corev1.ResourceMemory, "limits")
	assert.True(t, found, "Memory limit should be present")
	assert.Equal(t, "512Mi", memoryLimit.String(), "Memory limit should be 512Mi")
}

func TestResourcesIntegration_AddCPURequest(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add CPU request with override since test-app already has CPU request configured
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment, "--cpu-request", "200m", "--override")
	require.NoError(t, err, "Failed to add CPU request: %s", output)

	// Verify CPU request was set
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	cpuRequest, found := getContainerResource(container, corev1.ResourceCPU, "requests")
	assert.True(t, found, "CPU request should be present")
	assert.Equal(t, "200m", cpuRequest.String(), "CPU request should be 200m")
}

func TestResourcesIntegration_AddMemoryRequest(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add memory request with override since test-app already has memory request configured
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment, "--memory-request", "256Mi", "--override")
	require.NoError(t, err, "Failed to add memory request: %s", output)

	// Verify memory request was set
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	memoryRequest, found := getContainerResource(container, corev1.ResourceMemory, "requests")
	assert.True(t, found, "Memory request should be present")
	assert.Equal(t, "256Mi", memoryRequest.String(), "Memory request should be 256Mi")
}

func TestResourcesIntegration_OverrideExistingResources(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Try to update existing CPU limit without override (should succeed with warning)
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment, "--cpu-limit", "2")
	assert.NoError(t, err, "Should succeed but skip existing resource")
	assert.Contains(t, output, "Warning", "Should show warning for existing resource")
	assert.Contains(t, output, "already exists", "Should mention resource already exists")

	// Verify CPU limit was NOT updated (should keep original value)
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]
	cpuLimit, found := getContainerResource(container, corev1.ResourceCPU, "limits")
	assert.True(t, found, "CPU limit should be present")
	assert.Equal(t, "1", cpuLimit.String(), "CPU limit should keep original value")

	// Update existing CPU limit with override
	output, err = runTweakerCommand(t, "resources", "-d", testDeployment, "--cpu-limit", "2", "--override")
	require.NoError(t, err, "Failed to override CPU limit: %s", output)

	// Verify CPU limit was updated
	deployment = getDeployment(t, clientset, "default", testDeployment)
	container = deployment.Spec.Template.Spec.Containers[0]
	cpuLimit, found = getContainerResource(container, corev1.ResourceCPU, "limits")
	assert.True(t, found, "CPU limit should be present")
	assert.Equal(t, "2", cpuLimit.String(), "CPU limit should be updated to 2")
}

func TestResourcesIntegration_RemoveResources(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Remove CPU and memory limits
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment,
		"--cpu-limit", "dummy", "--memory-limit", "dummy", "--remove")
	require.NoError(t, err, "Failed to remove resources: %s", output)

	// Verify resources were removed
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	_, cpuFound := getContainerResource(container, corev1.ResourceCPU, "limits")
	_, memoryFound := getContainerResource(container, corev1.ResourceMemory, "limits")
	assert.False(t, cpuFound, "CPU limit should be removed")
	assert.False(t, memoryFound, "Memory limit should be removed")
}

func TestResourcesIntegration_AllContainers(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add CPU limit to all containers with override to handle existing values
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment,
		"--cpu-limit", "800m", "--all-containers", "--override")
	require.NoError(t, err, "Failed to add CPU limit to all containers: %s", output)

	// Verify CPU limit was added to all containers
	deployment := getDeployment(t, clientset, "default", testDeployment)
	require.Len(t, deployment.Spec.Template.Spec.Containers, 2, "Expected 2 containers")

	for i, container := range deployment.Spec.Template.Spec.Containers {
		cpuLimit, found := getContainerResource(container, corev1.ResourceCPU, "limits")
		assert.True(t, found, "CPU limit should be present in container %d (%s)", i, container.Name)
		assert.Equal(t, "800m", cpuLimit.String(), "CPU limit should be 800m in container %d", i)
	}
}

func TestResourcesIntegration_SpecificContainer(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add memory limit to specific container
	output, err := runTweakerCommand(t, "resources", "-d", testDeployment,
		"--memory-limit", "1Gi", "-c", "sidecar")
	require.NoError(t, err, "Failed to add memory limit to specific container: %s", output)

	// Verify memory limit was added only to the sidecar container
	deployment := getDeployment(t, clientset, "default", testDeployment)

	// Check first container (app) - should not have the new memory limit
	appContainer := deployment.Spec.Template.Spec.Containers[0]
	assert.Equal(t, "app", appContainer.Name, "First container should be app")
	memoryLimit, found := getContainerResource(appContainer, corev1.ResourceMemory, "limits")
	if found {
		assert.Equal(t, "1Gi", memoryLimit.String(), "App container should keep original memory limit")
	}

	// Check second container (sidecar) - should have the new memory limit
	sidecarContainer := deployment.Spec.Template.Spec.Containers[1]
	assert.Equal(t, "sidecar", sidecarContainer.Name, "Second container should be sidecar")
	sidecarMemoryLimit, found := getContainerResource(sidecarContainer, corev1.ResourceMemory, "limits")
	assert.True(t, found, "Sidecar container should have memory limit")
	assert.Equal(t, "1Gi", sidecarMemoryLimit.String(), "Sidecar memory limit should be 1Gi")
}

func TestResourcesIntegration_MultipleDeployments(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add CPU request to multiple deployments with override to handle existing values
	deployments := testDeployment + "," + multiDeployment
	output, err := runTweakerCommand(t, "resources", "-d", deployments, "--cpu-request", "150m", "--override")
	require.NoError(t, err, "Failed to add CPU request to multiple deployments: %s", output)

	// Verify CPU request was added to both deployments
	for _, deployName := range []string{testDeployment, multiDeployment} {
		deployment := getDeployment(t, clientset, "default", deployName)
		container := deployment.Spec.Template.Spec.Containers[0]

		cpuRequest, found := getContainerResource(container, corev1.ResourceCPU, "requests")
		assert.True(t, found, "CPU request should be present in deployment %s", deployName)
		assert.Equal(t, "150m", cpuRequest.String(), "CPU request should be 150m in deployment %s", deployName)
	}
}

func TestResourcesIntegration_CompleteResourceSpec(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add complete resource specification
	output, err := runTweakerCommand(t, "resources", "-d", multiDeployment,
		"--cpu-limit", "1500m",
		"--memory-limit", "2Gi",
		"--cpu-request", "300m",
		"--memory-request", "512Mi")
	require.NoError(t, err, "Failed to add complete resource spec: %s", output)

	// Verify all resources were set
	deployment := getDeployment(t, clientset, "default", multiDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	// Check limits
	cpuLimit, found := getContainerResource(container, corev1.ResourceCPU, "limits")
	assert.True(t, found, "CPU limit should be present")
	assert.Equal(t, "1500m", cpuLimit.String(), "CPU limit should be 1500m")

	memoryLimit, found := getContainerResource(container, corev1.ResourceMemory, "limits")
	assert.True(t, found, "Memory limit should be present")
	assert.Equal(t, "2Gi", memoryLimit.String(), "Memory limit should be 2Gi")

	// Check requests
	cpuRequest, found := getContainerResource(container, corev1.ResourceCPU, "requests")
	assert.True(t, found, "CPU request should be present")
	assert.Equal(t, "300m", cpuRequest.String(), "CPU request should be 300m")

	memoryRequest, found := getContainerResource(container, corev1.ResourceMemory, "requests")
	assert.True(t, found, "Memory request should be present")
	assert.Equal(t, "512Mi", memoryRequest.String(), "Memory request should be 512Mi")
}

func TestResourcesIntegration_Namespace(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add resources to deployment in different namespace
	output, err := runTweakerCommand(t, "resources", "-d", namespacedDeploy,
		"--cpu-limit", "750m", "--memory-request", "256Mi", "-n", testNamespace)
	require.NoError(t, err, "Failed to add resources to namespaced deployment: %s", output)

	// Verify resources were added
	deployment := getDeployment(t, clientset, testNamespace, namespacedDeploy)
	container := deployment.Spec.Template.Spec.Containers[0]

	cpuLimit, found := getContainerResource(container, corev1.ResourceCPU, "limits")
	assert.True(t, found, "CPU limit should be present")
	assert.Equal(t, "750m", cpuLimit.String(), "CPU limit should be 750m")

	memoryRequest, found := getContainerResource(container, corev1.ResourceMemory, "requests")
	assert.True(t, found, "Memory request should be present")
	assert.Equal(t, "256Mi", memoryRequest.String(), "Memory request should be 256Mi")
}

func TestResourcesIntegration_ValidationErrors(t *testing.T) {
	buildTweakerBinary(t)

	tests := []struct {
		name string
		args []string
		expectedError string
	}{
		{
			name: "missing deployment",
			args: []string{"resources", "--cpu-limit", "500m"},
			expectedError: "required flag(s) \"deployment\" not set",
		},
		{
			name: "missing resource specification",
			args: []string{"resources", "-d", "test"},
			expectedError: "resource specification must be provided",
		},
		{
			name: "invalid CPU format",
			args: []string{"resources", "-d", "test", "--cpu-limit", "invalid"},
			expectedError: "invalid CPU limit",
		},
		{
			name: "invalid memory format",
			args: []string{"resources", "-d", "test", "--memory-limit", "invalid"},
			expectedError: "invalid memory limit",
		},
		{
			name: "conflicting flags override and remove",
			args: []string{"resources", "-d", "test", "--cpu-limit", "500m", "--override", "--remove"},
			expectedError: "cannot use --override and --remove flags together",
		},
		{
			name: "conflicting flags container and all-containers",
			args: []string{"resources", "-d", "test", "--cpu-limit", "500m", "-c", "app", "--all-containers"},
			expectedError: "cannot use --container and --all-containers flags together",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := runTweakerCommand(t, tt.args...)
			assert.Error(t, err, "Command should fail")
			assert.Contains(t, output, tt.expectedError, "Should contain expected error message")
		})
	}
}

func TestResourcesIntegration_ResourceFormats(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	tests := []struct {
		name string
		flag string
		value string
		resourceType corev1.ResourceName
		category string
	}{
		{"CPU millicores", "--cpu-limit", "750m", corev1.ResourceCPU, "limits"},
		{"CPU cores", "--cpu-limit", "2", corev1.ResourceCPU, "limits"},
		{"CPU decimal", "--cpu-request", "0.5", corev1.ResourceCPU, "requests"},
		{"Memory Mi", "--memory-limit", "512Mi", corev1.ResourceMemory, "limits"},
		{"Memory Gi", "--memory-limit", "1Gi", corev1.ResourceMemory, "limits"},
		{"Memory Ki", "--memory-request", "512Ki", corev1.ResourceMemory, "requests"},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use different deployments to avoid conflicts
			var deploymentName string
			if i%2 == 0 {
				deploymentName = "test-app"
			} else {
				deploymentName = "multi-app"
			}

			// Apply resource
			output, err := runTweakerCommand(t, "resources", "-d", deploymentName, tt.flag, tt.value, "--override")
			require.NoError(t, err, "Failed to set %s: %s", tt.name, output)

			// Verify resource was set with correct format
			deployment := getDeployment(t, clientset, "default", deploymentName)
			container := deployment.Spec.Template.Spec.Containers[0]

			quantity, found := getContainerResource(container, tt.resourceType, tt.category)
			assert.True(t, found, "%s should be present", tt.name)

			// For decimal CPU values, Kubernetes normalizes them
			if tt.value == "0.5" {
				assert.Equal(t, "500m", quantity.String(), "%s should be normalized", tt.name)
			} else {
				assert.Equal(t, tt.value, quantity.String(), "%s should have correct value", tt.name)
			}
		})
	}
}