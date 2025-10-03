// +build integration

package integration

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	testTimeout      = 30 * time.Second
	tweakerBinary    = "./bin/tweaker"
	testDeployment   = "test-app"
	multiDeployment  = "multi-app"
	namespacedDeploy = "namespaced-app"
	testNamespace    = "test-namespace"
)

func setupKubernetesClient(t *testing.T) kubernetes.Interface {
	// Use the same kubeconfig as the integration tests
	kubeconfigPath := os.Getenv("INTEGRATION_KUBECONFIG")
	require.NotEmpty(t, kubeconfigPath, "INTEGRATION_KUBECONFIG environment variable must be set")

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	require.NoError(t, err, "Failed to build kubeconfig")

	clientset, err := kubernetes.NewForConfig(config)
	require.NoError(t, err, "Failed to create Kubernetes client")

	return clientset
}

func buildTweakerBinary(t *testing.T) {
	// Change to project root directory
	cmd := exec.Command("make", "build")
	cmd.Dir = "../.." // Go up two directories to project root
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Failed to build tweaker binary: %s", string(output))
}

func applyTestDeployments(t *testing.T) {
	cmd := exec.Command("kubectl", "apply", "-f", "test/manifests/test-deployment.yaml")
	cmd.Dir = "../.." // Go up two directories to project root
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Failed to apply test deployments: %s", string(output))

	// Wait for deployments to be ready
	deployments := []string{testDeployment, multiDeployment}
	for _, deploy := range deployments {
		cmd := exec.Command("kubectl", "wait", "--for=condition=available", "--timeout=60s", "deployment/"+deploy)
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "Deployment %s not ready: %s", deploy, string(output))
	}

	// Wait for namespaced deployment
	cmd = exec.Command("kubectl", "wait", "--for=condition=available", "--timeout=60s",
		"deployment/"+namespacedDeploy, "-n", testNamespace)
	output, err = cmd.CombinedOutput()
	require.NoError(t, err, "Namespaced deployment not ready: %s", string(output))
}

func cleanupTestDeployments(t *testing.T) {
	cmd := exec.Command("kubectl", "delete", "-f", "test/manifests/test-deployment.yaml", "--ignore-not-found")
	cmd.Dir = "../.." // Go up two directories to project root
	cmd.Run() // Ignore errors during cleanup
}

func getDeployment(t *testing.T, clientset kubernetes.Interface, namespace, name string) *appsv1.Deployment {
	deployment, err := clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(), name, metav1.GetOptions{})
	require.NoError(t, err, "Failed to get deployment %s/%s", namespace, name)
	return deployment
}

func getContainerEnvVar(container corev1.Container, name string) (string, bool) {
	for _, env := range container.Env {
		if env.Name == name {
			return env.Value, true
		}
	}
	return "", false
}

func runTweakerCommand(t *testing.T, args ...string) (string, error) {
	cmd := exec.Command("../../"+tweakerBinary, args...)

	// Get kubeconfig path from environment variable set by Makefile
	kubeconfigPath := os.Getenv("INTEGRATION_KUBECONFIG")
	require.NotEmpty(t, kubeconfigPath, "INTEGRATION_KUBECONFIG environment variable must be set")

	// Verify kubeconfig file exists
	_, err := os.Stat(kubeconfigPath)
	require.NoError(t, err, "Kubeconfig file not found at %s", kubeconfigPath)

	cmd.Env = append(os.Environ(), "KUBECONFIG="+kubeconfigPath)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func TestEnvIntegration_AddEnvironmentVariable(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add new environment variable
	output, err := runTweakerCommand(t, "env", "-d", testDeployment, "-e", "NEW_VAR=test-value")
	require.NoError(t, err, "Failed to add environment variable: %s", output)

	// Verify the environment variable was added
	deployment := getDeployment(t, clientset, "default", testDeployment)
	require.Len(t, deployment.Spec.Template.Spec.Containers, 2, "Expected 2 containers")

	container := deployment.Spec.Template.Spec.Containers[0]
	value, found := getContainerEnvVar(container, "NEW_VAR")
	assert.True(t, found, "NEW_VAR should be present")
	assert.Equal(t, "test-value", value, "NEW_VAR should have correct value")
}

func TestEnvIntegration_OverrideEnvironmentVariable(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Try to update existing variable without override (should succeed with warning)
	output, err := runTweakerCommand(t, "env", "-d", testDeployment, "-e", "INITIAL_VAR=new-value")
	assert.NoError(t, err, "Should succeed but skip existing variable")
	assert.Contains(t, output, "Warning", "Should show warning for existing variable")
	assert.Contains(t, output, "already exists", "Should mention variable already exists")

	// Verify the environment variable was NOT updated (should keep original value)
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]
	value, found := getContainerEnvVar(container, "INITIAL_VAR")
	assert.True(t, found, "INITIAL_VAR should be present")
	assert.Equal(t, "initial-value", value, "INITIAL_VAR should keep original value")

	// Update existing variable with override
	output, err = runTweakerCommand(t, "env", "-d", testDeployment, "-e", "INITIAL_VAR=updated-value", "--override")
	require.NoError(t, err, "Failed to override environment variable: %s", output)

	// Verify the environment variable was updated
	deployment = getDeployment(t, clientset, "default", testDeployment)
	container = deployment.Spec.Template.Spec.Containers[0]
	value, found = getContainerEnvVar(container, "INITIAL_VAR")
	assert.True(t, found, "INITIAL_VAR should be present")
	assert.Equal(t, "updated-value", value, "INITIAL_VAR should have updated value")
}

func TestEnvIntegration_RemoveEnvironmentVariable(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Remove environment variable
	output, err := runTweakerCommand(t, "env", "-d", testDeployment, "-e", "INITIAL_VAR", "--remove")
	require.NoError(t, err, "Failed to remove environment variable: %s", output)

	// Verify the environment variable was removed
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]
	_, found := getContainerEnvVar(container, "INITIAL_VAR")
	assert.False(t, found, "INITIAL_VAR should be removed")
}

func TestEnvIntegration_AllContainers(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add environment variable to all containers
	output, err := runTweakerCommand(t, "env", "-d", testDeployment, "-e", "SHARED_VAR=shared-value", "--all-containers")
	require.NoError(t, err, "Failed to add environment variable to all containers: %s", output)

	// Verify the environment variable was added to all containers
	deployment := getDeployment(t, clientset, "default", testDeployment)
	require.Len(t, deployment.Spec.Template.Spec.Containers, 2, "Expected 2 containers")

	for i, container := range deployment.Spec.Template.Spec.Containers {
		value, found := getContainerEnvVar(container, "SHARED_VAR")
		assert.True(t, found, "SHARED_VAR should be present in container %d (%s)", i, container.Name)
		assert.Equal(t, "shared-value", value, "SHARED_VAR should have correct value in container %d", i)
	}
}

func TestEnvIntegration_MultipleDeployments(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add environment variable to multiple deployments
	deployments := testDeployment + "," + multiDeployment
	output, err := runTweakerCommand(t, "env", "-d", deployments, "-e", "MULTI_VAR=multi-value")
	require.NoError(t, err, "Failed to add environment variable to multiple deployments: %s", output)

	// Verify the environment variable was added to both deployments
	for _, deployName := range []string{testDeployment, multiDeployment} {
		deployment := getDeployment(t, clientset, "default", deployName)
		container := deployment.Spec.Template.Spec.Containers[0]
		value, found := getContainerEnvVar(container, "MULTI_VAR")
		assert.True(t, found, "MULTI_VAR should be present in deployment %s", deployName)
		assert.Equal(t, "multi-value", value, "MULTI_VAR should have correct value in deployment %s", deployName)
	}
}

func TestEnvIntegration_Namespace(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add environment variable to deployment in different namespace
	output, err := runTweakerCommand(t, "env", "-d", namespacedDeploy, "-e", "NS_VAR=namespace-value", "-n", testNamespace)
	require.NoError(t, err, "Failed to add environment variable to namespaced deployment: %s", output)

	// Verify the environment variable was added
	deployment := getDeployment(t, clientset, testNamespace, namespacedDeploy)
	container := deployment.Spec.Template.Spec.Containers[0]
	value, found := getContainerEnvVar(container, "NS_VAR")
	assert.True(t, found, "NS_VAR should be present")
	assert.Equal(t, "namespace-value", value, "NS_VAR should have correct value")
}

func TestEnvIntegration_MultipleVariables(t *testing.T) {
	clientset := setupKubernetesClient(t)
	buildTweakerBinary(t)
	applyTestDeployments(t)
	defer cleanupTestDeployments(t)

	// Add multiple environment variables
	output, err := runTweakerCommand(t, "env", "-d", testDeployment,
		"-e", "VAR1=value1", "-e", "VAR2=value2", "-e", "VAR3=value3")
	require.NoError(t, err, "Failed to add multiple environment variables: %s", output)

	// Verify all environment variables were added
	deployment := getDeployment(t, clientset, "default", testDeployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	expectedVars := map[string]string{
		"VAR1": "value1",
		"VAR2": "value2",
		"VAR3": "value3",
	}

	for name, expectedValue := range expectedVars {
		value, found := getContainerEnvVar(container, name)
		assert.True(t, found, "%s should be present", name)
		assert.Equal(t, expectedValue, value, "%s should have correct value", name)
	}
}

func TestEnvIntegration_ValidationErrors(t *testing.T) {
	buildTweakerBinary(t)

	tests := []struct {
		name string
		args []string
		expectedError string
	}{
		{
			name: "missing deployment",
			args: []string{"env", "-e", "VAR=value"},
			expectedError: "required flag(s) \"deployment\" not set",
		},
		{
			name: "missing environment variable",
			args: []string{"env", "-d", "test"},
			expectedError: "required flag(s) \"env\" not set",
		},
		{
			name: "invalid env format",
			args: []string{"env", "-d", "test", "-e", "INVALID"},
			expectedError: "invalid environment variable format",
		},
		{
			name: "conflicting flags",
			args: []string{"env", "-d", "test", "-e", "VAR=value", "--override", "--remove"},
			expectedError: "cannot use --override and --remove flags together",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := runTweakerCommand(t, tt.args...)
			assert.Error(t, err, "Command should fail")
			assert.Contains(t, strings.ToLower(output), strings.ToLower(tt.expectedError), "Should contain expected error message")
		})
	}
}