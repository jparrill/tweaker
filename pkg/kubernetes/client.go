package kubernetes

import (
	"context"
	"fmt"
	"os"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	clientset kubernetes.Interface
}

type ResourceSpec struct {
	CPULimit      string
	MemoryLimit   string
	CPURequest    string
	MemoryRequest string
}

// NewClient creates a new Kubernetes client
// Follows CI/CD approach: prioritize --kubeconfig flag, then KUBECONFIG env var
func NewClient(kubeconfig string) (*Client, error) {
	var config *rest.Config
	var err error

	// Priority 1: Use --kubeconfig flag if provided
	if kubeconfig != "" {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to build config from kubeconfig flag '%s': %w", kubeconfig, err)
		}
	} else {
		// Priority 2: Use KUBECONFIG environment variable
		if kubeconfigEnv := os.Getenv("KUBECONFIG"); kubeconfigEnv != "" {
			config, err = clientcmd.BuildConfigFromFlags("", kubeconfigEnv)
			if err != nil {
				return nil, fmt.Errorf("failed to build config from KUBECONFIG env var '%s': %w", kubeconfigEnv, err)
			}
		} else {
			return nil, fmt.Errorf("kubeconfig must be provided via --kubeconfig flag or KUBECONFIG environment variable")
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %w", err)
	}

	return &Client{
		clientset: clientset,
	}, nil
}

// ManageEnvironmentVariables adds or updates environment variables in a deployment
func (c *Client) ManageEnvironmentVariables(namespace, deploymentName string, envVars map[string]string, override bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Update environment variables for all containers
	for i := range deployment.Spec.Template.Spec.Containers {
		container := &deployment.Spec.Template.Spec.Containers[i]

		// Create a map of existing env vars for easy lookup
		existingEnvs := make(map[string]*corev1.EnvVar)
		for j := range container.Env {
			existingEnvs[container.Env[j].Name] = &container.Env[j]
		}

		// Add or update environment variables
		for key, value := range envVars {
			if existingEnv, exists := existingEnvs[key]; exists {
				if override {
					// Update existing env var
					existingEnv.Value = value
				} else {
					return fmt.Errorf("environment variable '%s' already exists in container '%s'. Use --override to update it", key, container.Name)
				}
			} else {
				// Add new env var
				container.Env = append(container.Env, corev1.EnvVar{
					Name:  key,
					Value: value,
				})
			}
		}
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// ManageEnvironmentVariablesAdvanced adds or updates environment variables with support for all containers
func (c *Client) ManageEnvironmentVariablesAdvanced(namespace, deploymentName string, envVars map[string]string, override, allContainers bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	var containersToProcess []int
	if allContainers {
		// Process all containers
		for i := range deployment.Spec.Template.Spec.Containers {
			containersToProcess = append(containersToProcess, i)
		}
	} else {
		// Process only the first container
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			containersToProcess = append(containersToProcess, 0)
		}
	}

	if len(containersToProcess) == 0 {
		return fmt.Errorf("no containers found in deployment")
	}

	// Update environment variables for specified containers
	for _, containerIndex := range containersToProcess {
		container := &deployment.Spec.Template.Spec.Containers[containerIndex]

		// Create a map of existing env vars for easy lookup
		existingEnvs := make(map[string]*corev1.EnvVar)
		for j := range container.Env {
			existingEnvs[container.Env[j].Name] = &container.Env[j]
		}

		// Add or update environment variables
		for key, value := range envVars {
			if existingEnv, exists := existingEnvs[key]; exists {
				if override {
					// Update existing env var
					existingEnv.Value = value
				} else {
					fmt.Printf("⚠️  Warning: Environment variable '%s' already exists in container '%s'. Skipping. Use --override to update it.\n", key, container.Name)
					continue
				}
			} else {
				// Add new env var
				container.Env = append(container.Env, corev1.EnvVar{
					Name:  key,
					Value: value,
				})
			}
		}
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// RemoveEnvironmentVariables removes environment variables from a deployment
func (c *Client) RemoveEnvironmentVariables(namespace, deploymentName string, envKeys []string) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Remove environment variables from all containers
	for i := range deployment.Spec.Template.Spec.Containers {
		container := &deployment.Spec.Template.Spec.Containers[i]

		// Create a map to track which keys to remove
		keysToRemove := make(map[string]bool)
		for _, key := range envKeys {
			keysToRemove[key] = true
		}

		// Filter out environment variables to remove
		var newEnvVars []corev1.EnvVar
		for _, envVar := range container.Env {
			if !keysToRemove[envVar.Name] {
				newEnvVars = append(newEnvVars, envVar)
			}
		}

		container.Env = newEnvVars
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// RemoveEnvironmentVariablesAdvanced removes environment variables with support for all containers
func (c *Client) RemoveEnvironmentVariablesAdvanced(namespace, deploymentName string, envKeys []string, allContainers bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	var containersToProcess []int
	if allContainers {
		// Process all containers
		for i := range deployment.Spec.Template.Spec.Containers {
			containersToProcess = append(containersToProcess, i)
		}
	} else {
		// Process only the first container
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			containersToProcess = append(containersToProcess, 0)
		}
	}

	if len(containersToProcess) == 0 {
		return fmt.Errorf("no containers found in deployment")
	}

	// Remove environment variables from specified containers
	for _, containerIndex := range containersToProcess {
		container := &deployment.Spec.Template.Spec.Containers[containerIndex]

		// Create a map to track which keys to remove
		keysToRemove := make(map[string]bool)
		for _, key := range envKeys {
			keysToRemove[key] = true
		}

		// Filter out environment variables to remove
		var newEnvVars []corev1.EnvVar
		for _, envVar := range container.Env {
			if !keysToRemove[envVar.Name] {
				newEnvVars = append(newEnvVars, envVar)
			}
		}

		container.Env = newEnvVars
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// ManageResources sets or updates resource limits and requests for a deployment
func (c *Client) ManageResources(namespace, deploymentName, containerName string, resources ResourceSpec, override bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Find the target container
	var targetContainer *corev1.Container
	if containerName == "" {
		// Use first container if no container name specified
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			targetContainer = &deployment.Spec.Template.Spec.Containers[0]
		}
	} else {
		// Find container by name
		for i := range deployment.Spec.Template.Spec.Containers {
			if deployment.Spec.Template.Spec.Containers[i].Name == containerName {
				targetContainer = &deployment.Spec.Template.Spec.Containers[i]
				break
			}
		}
	}

	if targetContainer == nil {
		if containerName == "" {
			return fmt.Errorf("no containers found in deployment")
		}
		return fmt.Errorf("container '%s' not found in deployment", containerName)
	}

	// Initialize resource requirements if nil
	if targetContainer.Resources.Limits == nil {
		targetContainer.Resources.Limits = make(corev1.ResourceList)
	}
	if targetContainer.Resources.Requests == nil {
		targetContainer.Resources.Requests = make(corev1.ResourceList)
	}

	// Helper function to check if resource exists
	checkAndSetResource := func(resourceType corev1.ResourceName, value string, resourceMap corev1.ResourceList, resourceTypeDesc string) error {
		if value != "" {
			// Check if resource already exists and override is not set
			if _, exists := resourceMap[resourceType]; exists && !override {
				return fmt.Errorf("%s already exists in container '%s'. Use --override to update it", resourceTypeDesc, targetContainer.Name)
			}

			quantity, err := resource.ParseQuantity(value)
			if err != nil {
				return fmt.Errorf("invalid %s format: %w", resourceTypeDesc, err)
			}
			resourceMap[resourceType] = quantity
		}
		return nil
	}

	// Set limits
	if err := checkAndSetResource(corev1.ResourceCPU, resources.CPULimit, targetContainer.Resources.Limits, "CPU limit"); err != nil {
		return err
	}
	if err := checkAndSetResource(corev1.ResourceMemory, resources.MemoryLimit, targetContainer.Resources.Limits, "memory limit"); err != nil {
		return err
	}

	// Set requests
	if err := checkAndSetResource(corev1.ResourceCPU, resources.CPURequest, targetContainer.Resources.Requests, "CPU request"); err != nil {
		return err
	}
	if err := checkAndSetResource(corev1.ResourceMemory, resources.MemoryRequest, targetContainer.Resources.Requests, "memory request"); err != nil {
		return err
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// ManageResourcesAdvanced sets or updates resource limits and requests with support for all containers
func (c *Client) ManageResourcesAdvanced(namespace, deploymentName, containerName string, resources ResourceSpec, override, allContainers bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	var containersToProcess []*corev1.Container
	if allContainers {
		// Process all containers
		for i := range deployment.Spec.Template.Spec.Containers {
			containersToProcess = append(containersToProcess, &deployment.Spec.Template.Spec.Containers[i])
		}
	} else {
		// Find the target container
		var targetContainer *corev1.Container
		if containerName == "" {
			// Use first container if no container name specified
			if len(deployment.Spec.Template.Spec.Containers) > 0 {
				targetContainer = &deployment.Spec.Template.Spec.Containers[0]
			}
		} else {
			// Find container by name
			for i := range deployment.Spec.Template.Spec.Containers {
				if deployment.Spec.Template.Spec.Containers[i].Name == containerName {
					targetContainer = &deployment.Spec.Template.Spec.Containers[i]
					break
				}
			}
		}

		if targetContainer != nil {
			containersToProcess = append(containersToProcess, targetContainer)
		}
	}

	if len(containersToProcess) == 0 {
		if containerName == "" {
			return fmt.Errorf("no containers found in deployment")
		}
		return fmt.Errorf("container '%s' not found in deployment", containerName)
	}

	// Process each container
	for _, targetContainer := range containersToProcess {
		// Initialize resource requirements if nil
		if targetContainer.Resources.Limits == nil {
			targetContainer.Resources.Limits = make(corev1.ResourceList)
		}
		if targetContainer.Resources.Requests == nil {
			targetContainer.Resources.Requests = make(corev1.ResourceList)
		}

		// Helper function to check if resource exists
		checkAndSetResource := func(resourceType corev1.ResourceName, value string, resourceMap corev1.ResourceList, resourceTypeDesc string) error {
			if value != "" {
				// Check if resource already exists and override is not set
				if _, exists := resourceMap[resourceType]; exists && !override {
					fmt.Printf("⚠️  Warning: %s already exists in container '%s'. Skipping. Use --override to update it.\n", resourceTypeDesc, targetContainer.Name)
					return nil
				}

				quantity, err := resource.ParseQuantity(value)
				if err != nil {
					return fmt.Errorf("invalid %s format: %w", resourceTypeDesc, err)
				}
				resourceMap[resourceType] = quantity
			}
			return nil
		}

		// Set limits
		if err := checkAndSetResource(corev1.ResourceCPU, resources.CPULimit, targetContainer.Resources.Limits, "CPU limit"); err != nil {
			return err
		}
		if err := checkAndSetResource(corev1.ResourceMemory, resources.MemoryLimit, targetContainer.Resources.Limits, "memory limit"); err != nil {
			return err
		}

		// Set requests
		if err := checkAndSetResource(corev1.ResourceCPU, resources.CPURequest, targetContainer.Resources.Requests, "CPU request"); err != nil {
			return err
		}
		if err := checkAndSetResource(corev1.ResourceMemory, resources.MemoryRequest, targetContainer.Resources.Requests, "memory request"); err != nil {
			return err
		}
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// RemoveResources removes specified resource limits and requests from a deployment
func (c *Client) RemoveResources(namespace, deploymentName, containerName string, resourcesToRemove []string) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Find the target container
	var targetContainer *corev1.Container
	if containerName == "" {
		// Use first container if no container name specified
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			targetContainer = &deployment.Spec.Template.Spec.Containers[0]
		}
	} else {
		// Find container by name
		for i := range deployment.Spec.Template.Spec.Containers {
			if deployment.Spec.Template.Spec.Containers[i].Name == containerName {
				targetContainer = &deployment.Spec.Template.Spec.Containers[i]
				break
			}
		}
	}

	if targetContainer == nil {
		if containerName == "" {
			return fmt.Errorf("no containers found in deployment")
		}
		return fmt.Errorf("container '%s' not found in deployment", containerName)
	}

	// Remove specified resources
	for _, resourceType := range resourcesToRemove {
		switch resourceType {
		case "cpu-limit":
			if targetContainer.Resources.Limits != nil {
				delete(targetContainer.Resources.Limits, corev1.ResourceCPU)
			}
		case "memory-limit":
			if targetContainer.Resources.Limits != nil {
				delete(targetContainer.Resources.Limits, corev1.ResourceMemory)
			}
		case "cpu-request":
			if targetContainer.Resources.Requests != nil {
				delete(targetContainer.Resources.Requests, corev1.ResourceCPU)
			}
		case "memory-request":
			if targetContainer.Resources.Requests != nil {
				delete(targetContainer.Resources.Requests, corev1.ResourceMemory)
			}
		}
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// RemoveResourcesAdvanced removes specified resource limits and requests with support for all containers
func (c *Client) RemoveResourcesAdvanced(namespace, deploymentName, containerName string, resourcesToRemove []string, allContainers bool) error {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	var containersToProcess []*corev1.Container
	if allContainers {
		// Process all containers
		for i := range deployment.Spec.Template.Spec.Containers {
			containersToProcess = append(containersToProcess, &deployment.Spec.Template.Spec.Containers[i])
		}
	} else {
		// Find the target container
		var targetContainer *corev1.Container
		if containerName == "" {
			// Use first container if no container name specified
			if len(deployment.Spec.Template.Spec.Containers) > 0 {
				targetContainer = &deployment.Spec.Template.Spec.Containers[0]
			}
		} else {
			// Find container by name
			for i := range deployment.Spec.Template.Spec.Containers {
				if deployment.Spec.Template.Spec.Containers[i].Name == containerName {
					targetContainer = &deployment.Spec.Template.Spec.Containers[i]
					break
				}
			}
		}

		if targetContainer != nil {
			containersToProcess = append(containersToProcess, targetContainer)
		}
	}

	if len(containersToProcess) == 0 {
		if containerName == "" {
			return fmt.Errorf("no containers found in deployment")
		}
		return fmt.Errorf("container '%s' not found in deployment", containerName)
	}

	// Remove specified resources from each container
	for _, targetContainer := range containersToProcess {
		for _, resourceType := range resourcesToRemove {
			switch resourceType {
			case "cpu-limit":
				if targetContainer.Resources.Limits != nil {
					delete(targetContainer.Resources.Limits, corev1.ResourceCPU)
				}
			case "memory-limit":
				if targetContainer.Resources.Limits != nil {
					delete(targetContainer.Resources.Limits, corev1.ResourceMemory)
				}
			case "cpu-request":
				if targetContainer.Resources.Requests != nil {
					delete(targetContainer.Resources.Requests, corev1.ResourceCPU)
				}
			case "memory-request":
				if targetContainer.Resources.Requests != nil {
					delete(targetContainer.Resources.Requests, corev1.ResourceMemory)
				}
			}
		}
	}

	// Update the deployment
	_, err = c.clientset.AppsV1().Deployments(namespace).Update(
		context.TODO(),
		deployment,
		metav1.UpdateOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// GetDeployment retrieves a deployment for inspection
func (c *Client) GetDeployment(namespace, deploymentName string) (*appsv1.Deployment, error) {
	deployment, err := c.clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		deploymentName,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %w", err)
	}
	return deployment, nil
}