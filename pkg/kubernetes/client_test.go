package kubernetes

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	testing_k8s "k8s.io/client-go/testing"
)

func createTestDeployment(name, namespace string, containers []corev1.Container) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					Containers: containers,
				},
			},
		},
	}
}

func createTestContainer(name string, envVars []corev1.EnvVar, resources corev1.ResourceRequirements) corev1.Container {
	return corev1.Container{
		Name:      name,
		Image:     "test:latest",
		Env:       envVars,
		Resources: resources,
	}
}

func TestManageEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name         string
		deployment   *appsv1.Deployment
		envVars      map[string]string
		override     bool
		expectedErr  bool
		expectedEnvs map[string]string
	}{
		{
			name: "add new environment variables",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
			}),
			envVars: map[string]string{
				"API_KEY": "secret123",
				"DEBUG":   "true",
			},
			override:    false,
			expectedErr: false,
			expectedEnvs: map[string]string{
				"API_KEY": "secret123",
				"DEBUG":   "true",
			},
		},
		{
			name: "fail to update existing without override",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{
					{Name: "API_KEY", Value: "old_secret"},
				}, corev1.ResourceRequirements{}),
			}),
			envVars: map[string]string{
				"API_KEY": "new_secret",
			},
			override:    false,
			expectedErr: true,
		},
		{
			name: "update existing with override",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{
					{Name: "API_KEY", Value: "old_secret"},
				}, corev1.ResourceRequirements{}),
			}),
			envVars: map[string]string{
				"API_KEY": "new_secret",
			},
			override:    true,
			expectedErr: false,
			expectedEnvs: map[string]string{
				"API_KEY": "new_secret",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fake client with the test deployment
			fakeClient := fake.NewSimpleClientset(tt.deployment)
			client := &Client{clientset: fakeClient}

			// Execute the function
			err := client.ManageEnvironmentVariables("default", "test-app", tt.envVars, tt.override)

			// Check error expectation
			if tt.expectedErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			// Verify the deployment was updated correctly
			updatedDeployment, err := fakeClient.AppsV1().Deployments("default").Get(
				context.TODO(), "test-app", metav1.GetOptions{})
			require.NoError(t, err)

			// Check environment variables
			container := updatedDeployment.Spec.Template.Spec.Containers[0]
			actualEnvs := make(map[string]string)
			for _, env := range container.Env {
				actualEnvs[env.Name] = env.Value
			}
			assert.Equal(t, tt.expectedEnvs, actualEnvs)
		})
	}
}

func TestManageEnvironmentVariablesAdvanced(t *testing.T) {
	tests := []struct {
		name          string
		deployment    *appsv1.Deployment
		envVars       map[string]string
		override      bool
		allContainers bool
		expectedErr   bool
	}{
		{
			name: "add to all containers",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
				createTestContainer("worker", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
			}),
			envVars: map[string]string{
				"SHARED_CONFIG": "value",
			},
			override:      false,
			allContainers: true,
			expectedErr:   false,
		},
		{
			name: "add to first container only",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
				createTestContainer("worker", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
			}),
			envVars: map[string]string{
				"WEB_CONFIG": "value",
			},
			override:      false,
			allContainers: false,
			expectedErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fake client with the test deployment
			fakeClient := fake.NewSimpleClientset(tt.deployment)
			client := &Client{clientset: fakeClient}

			// Execute the function
			err := client.ManageEnvironmentVariablesAdvanced("default", "test-app", tt.envVars, tt.override, tt.allContainers)

			// Check error expectation
			if tt.expectedErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			// Verify the deployment was updated correctly
			updatedDeployment, err := fakeClient.AppsV1().Deployments("default").Get(
				context.TODO(), "test-app", metav1.GetOptions{})
			require.NoError(t, err)

			// Check that the expected number of containers were updated
			containers := updatedDeployment.Spec.Template.Spec.Containers
			if tt.allContainers {
				// All containers should have the environment variables
				for _, container := range containers {
					found := false
					for _, env := range container.Env {
						if env.Name == "SHARED_CONFIG" && env.Value == "value" {
							found = true
							break
						}
					}
					assert.True(t, found, "Environment variable not found in container %s", container.Name)
				}
			} else {
				// Only first container should have the environment variable
				found := false
				for _, env := range containers[0].Env {
					if env.Name == "WEB_CONFIG" && env.Value == "value" {
						found = true
						break
					}
				}
				assert.True(t, found, "Environment variable not found in first container")

				// Second container should not have it
				for _, env := range containers[1].Env {
					assert.NotEqual(t, "WEB_CONFIG", env.Name, "Environment variable should not be in second container")
				}
			}
		})
	}
}

func TestRemoveEnvironmentVariables(t *testing.T) {
	tests := []struct {
		name        string
		deployment  *appsv1.Deployment
		keysToRemove []string
		expectedErr bool
	}{
		{
			name: "remove existing environment variables",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{
					{Name: "API_KEY", Value: "secret"},
					{Name: "DEBUG", Value: "true"},
					{Name: "KEEP_ME", Value: "value"},
				}, corev1.ResourceRequirements{}),
			}),
			keysToRemove: []string{"API_KEY", "DEBUG"},
			expectedErr:  false,
		},
		{
			name: "remove non-existing variables (should not error)",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{
					{Name: "KEEP_ME", Value: "value"},
				}, corev1.ResourceRequirements{}),
			}),
			keysToRemove: []string{"NON_EXISTING"},
			expectedErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fake client with the test deployment
			fakeClient := fake.NewSimpleClientset(tt.deployment)
			client := &Client{clientset: fakeClient}

			// Execute the function
			err := client.RemoveEnvironmentVariables("default", "test-app", tt.keysToRemove)

			// Check error expectation
			if tt.expectedErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			// Verify the deployment was updated correctly
			updatedDeployment, err := fakeClient.AppsV1().Deployments("default").Get(
				context.TODO(), "test-app", metav1.GetOptions{})
			require.NoError(t, err)

			// Check that the specified variables were removed
			container := updatedDeployment.Spec.Template.Spec.Containers[0]
			for _, env := range container.Env {
				for _, keyToRemove := range tt.keysToRemove {
					assert.NotEqual(t, keyToRemove, env.Name, "Environment variable %s should have been removed", keyToRemove)
				}
			}
		})
	}
}

func TestManageResources(t *testing.T) {
	tests := []struct {
		name         string
		deployment   *appsv1.Deployment
		resources    ResourceSpec
		override     bool
		expectedErr  bool
	}{
		{
			name: "add new resources",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
			}),
			resources: ResourceSpec{
				CPULimit:      "500m",
				MemoryLimit:   "512Mi",
				CPURequest:    "100m",
				MemoryRequest: "128Mi",
			},
			override:    false,
			expectedErr: false,
		},
		{
			name: "fail to update existing without override",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{
					Limits: corev1.ResourceList{
						corev1.ResourceCPU: resource.MustParse("1"),
					},
				}),
			}),
			resources: ResourceSpec{
				CPULimit: "500m",
			},
			override:    false,
			expectedErr: true,
		},
		{
			name: "update existing with override",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{
					Limits: corev1.ResourceList{
						corev1.ResourceCPU: resource.MustParse("1"),
					},
				}),
			}),
			resources: ResourceSpec{
				CPULimit: "500m",
			},
			override:    true,
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fake client with the test deployment
			fakeClient := fake.NewSimpleClientset(tt.deployment)
			client := &Client{clientset: fakeClient}

			// Execute the function
			err := client.ManageResources("default", "test-app", "", tt.resources, tt.override)

			// Check error expectation
			if tt.expectedErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			// Verify the deployment was updated correctly
			updatedDeployment, err := fakeClient.AppsV1().Deployments("default").Get(
				context.TODO(), "test-app", metav1.GetOptions{})
			require.NoError(t, err)

			// Check resources
			container := updatedDeployment.Spec.Template.Spec.Containers[0]
			if tt.resources.CPULimit != "" {
				expectedCPU := resource.MustParse(tt.resources.CPULimit)
				actualCPU := container.Resources.Limits[corev1.ResourceCPU]
				assert.True(t, expectedCPU.Equal(actualCPU), "CPU limit mismatch")
			}
			if tt.resources.MemoryLimit != "" {
				expectedMemory := resource.MustParse(tt.resources.MemoryLimit)
				actualMemory := container.Resources.Limits[corev1.ResourceMemory]
				assert.True(t, expectedMemory.Equal(actualMemory), "Memory limit mismatch")
			}
		})
	}
}

func TestRemoveResources(t *testing.T) {
	tests := []struct {
		name              string
		deployment        *appsv1.Deployment
		resourcesToRemove []string
		expectedErr       bool
	}{
		{
			name: "remove existing resources",
			deployment: createTestDeployment("test-app", "default", []corev1.Container{
				createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{
					Limits: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("1"),
						corev1.ResourceMemory: resource.MustParse("1Gi"),
					},
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("100m"),
						corev1.ResourceMemory: resource.MustParse("128Mi"),
					},
				}),
			}),
			resourcesToRemove: []string{"cpu-limit", "memory-request"},
			expectedErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create fake client with the test deployment
			fakeClient := fake.NewSimpleClientset(tt.deployment)
			client := &Client{clientset: fakeClient}

			// Execute the function
			err := client.RemoveResources("default", "test-app", "", tt.resourcesToRemove)

			// Check error expectation
			if tt.expectedErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			// Verify the deployment was updated correctly
			updatedDeployment, err := fakeClient.AppsV1().Deployments("default").Get(
				context.TODO(), "test-app", metav1.GetOptions{})
			require.NoError(t, err)

			// Check that specified resources were removed
			container := updatedDeployment.Spec.Template.Spec.Containers[0]
			for _, resourceType := range tt.resourcesToRemove {
				switch resourceType {
				case "cpu-limit":
					_, exists := container.Resources.Limits[corev1.ResourceCPU]
					assert.False(t, exists, "CPU limit should have been removed")
				case "memory-limit":
					_, exists := container.Resources.Limits[corev1.ResourceMemory]
					assert.False(t, exists, "Memory limit should have been removed")
				case "cpu-request":
					_, exists := container.Resources.Requests[corev1.ResourceCPU]
					assert.False(t, exists, "CPU request should have been removed")
				case "memory-request":
					_, exists := container.Resources.Requests[corev1.ResourceMemory]
					assert.False(t, exists, "Memory request should have been removed")
				}
			}
		})
	}
}

func TestGetDeployment(t *testing.T) {
	// Create a test deployment
	deployment := createTestDeployment("test-app", "default", []corev1.Container{
		createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
	})

	// Create fake client with the test deployment
	fakeClient := fake.NewSimpleClientset(deployment)
	client := &Client{clientset: fakeClient}

	t.Run("get existing deployment", func(t *testing.T) {
		result, err := client.GetDeployment("default", "test-app")
		require.NoError(t, err)
		assert.Equal(t, "test-app", result.Name)
		assert.Equal(t, "default", result.Namespace)
	})

	t.Run("get non-existing deployment", func(t *testing.T) {
		_, err := client.GetDeployment("default", "non-existing")
		assert.Error(t, err)
	})
}

func TestClientErrors(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	client := &Client{clientset: fakeClient}

	t.Run("deployment not found", func(t *testing.T) {
		err := client.ManageEnvironmentVariables("default", "non-existing", map[string]string{"KEY": "value"}, false)
		assert.Error(t, err)
	})

	t.Run("deployment not found for resources", func(t *testing.T) {
		err := client.ManageResources("default", "non-existing", "", ResourceSpec{CPULimit: "500m"}, false)
		assert.Error(t, err)
	})
}

func TestClientWithUpdateErrors(t *testing.T) {
	deployment := createTestDeployment("test-app", "default", []corev1.Container{
		createTestContainer("web", []corev1.EnvVar{}, corev1.ResourceRequirements{}),
	})

	fakeClient := fake.NewSimpleClientset(deployment)
	client := &Client{clientset: fakeClient}

	// Add a reactor to simulate update errors
	fakeClient.PrependReactor("update", "deployments", func(action testing_k8s.Action) (handled bool, ret runtime.Object, err error) {
		return true, nil, assert.AnError
	})

	t.Run("update error for environment variables", func(t *testing.T) {
		err := client.ManageEnvironmentVariables("default", "test-app", map[string]string{"KEY": "value"}, false)
		assert.Error(t, err)
	})

	t.Run("update error for resources", func(t *testing.T) {
		err := client.ManageResources("default", "test-app", "", ResourceSpec{CPULimit: "500m"}, false)
		assert.Error(t, err)
	})
}