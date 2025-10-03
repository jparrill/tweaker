package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"tweaker/pkg/kubernetes"
	"tweaker/pkg/utils"
)

func NewResourcesCommand() *cobra.Command {
	var (
		namespace     string
		kubeconfig    string
		deployments   []string
		cpuLimit      string
		memoryLimit   string
		cpuRequest    string
		memoryRequest string
		containerName string
		override      bool
		remove        bool
		allContainers bool
	)

	cmd := &cobra.Command{
		Use:   "resources",
		Short: "Configure resource limits and requests for deployments",
		Long: `Configure, override, or remove CPU and memory limits and requests for one or more deployments.

BASIC USAGE:
  tweaker resources -d <deployment> --cpu-limit="500m" --memory-limit="512Mi"

If container name is not specified, resources will be applied to the first container.`,
		Example: `  # Basic: Set CPU and memory limits
  tweaker resources -d my-app --cpu-limit="500m" --memory-limit="512Mi"

  # Set requests
  tweaker resources -d my-app --cpu-request="100m" --memory-request="128Mi"

  # Set both limits and requests
  tweaker resources -d my-app --cpu-limit="1" --memory-limit="1Gi" --cpu-request="200m" --memory-request="256Mi"

  # Multiple deployments
  tweaker resources -d app1,app2 --cpu-limit="500m"

  # Update existing resources (requires --override)
  tweaker resources -d my-app --cpu-limit="2" --override

  # Remove resources
  tweaker resources -d my-app --cpu-limit --memory-limit --remove

  # Apply to all containers
  tweaker resources -d my-app --cpu-limit="500m" --all-containers

  # Specific container and namespace
  tweaker resources -n production -d my-app -c worker --cpu-limit="1"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(deployments) == 0 {
				return fmt.Errorf("at least one deployment must be specified")
			}

			// Validate mutually exclusive flags
			if override && remove {
				return fmt.Errorf("cannot use --override and --remove flags together")
			}

			// Validate container name and all-containers flags
			if containerName != "" && allContainers {
				return fmt.Errorf("cannot use --container and --all-containers flags together")
			}

			// Check if at least one resource specification is provided
			resourcesProvided := cmd.Flags().Changed("cpu-limit") || cmd.Flags().Changed("memory-limit") ||
							   cmd.Flags().Changed("cpu-request") || cmd.Flags().Changed("memory-request")

			if !resourcesProvided {
				return fmt.Errorf("at least one resource specification must be provided")
			}

			// Validate namespace
			if err := utils.ValidateNamespace(namespace); err != nil {
				return err
			}

			// Validate container name
			if err := utils.ValidateContainerName(containerName); err != nil {
				return err
			}

			// For remove operation, we don't need to validate quantities
			if !remove {
				// Validate resource quantities only if they are provided
				if cmd.Flags().Changed("cpu-limit") {
					if err := utils.ValidateResourceQuantity(cpuLimit, "CPU limit"); err != nil {
						return err
					}
				}
				if cmd.Flags().Changed("memory-limit") {
					if err := utils.ValidateResourceQuantity(memoryLimit, "memory limit"); err != nil {
						return err
					}
				}
				if cmd.Flags().Changed("cpu-request") {
					if err := utils.ValidateResourceQuantity(cpuRequest, "CPU request"); err != nil {
						return err
					}
				}
				if cmd.Flags().Changed("memory-request") {
					if err := utils.ValidateResourceQuantity(memoryRequest, "memory request"); err != nil {
						return err
					}
				}
			}

			// Parse and validate deployment names
			deploymentList := parseCommaSeparatedList(deployments)
			for _, deployment := range deploymentList {
				if err := utils.ValidateDeploymentName(deployment); err != nil {
					return err
				}
			}

			// Initialize Kubernetes client
			client, err := kubernetes.NewClient(kubeconfig)
			if err != nil {
				return fmt.Errorf("failed to create Kubernetes client: %w", err)
			}

			// Create resource specification
			resources := kubernetes.ResourceSpec{
				CPULimit:      cpuLimit,
				MemoryLimit:   memoryLimit,
				CPURequest:    cpuRequest,
				MemoryRequest: memoryRequest,
			}

			// Determine which resources to remove
			var resourcesToRemove []string
			if remove {
				if cmd.Flags().Changed("cpu-limit") {
					resourcesToRemove = append(resourcesToRemove, "cpu-limit")
				}
				if cmd.Flags().Changed("memory-limit") {
					resourcesToRemove = append(resourcesToRemove, "memory-limit")
				}
				if cmd.Flags().Changed("cpu-request") {
					resourcesToRemove = append(resourcesToRemove, "cpu-request")
				}
				if cmd.Flags().Changed("memory-request") {
					resourcesToRemove = append(resourcesToRemove, "memory-request")
				}
			}

			// Apply operations to each deployment
			for _, deployment := range deploymentList {
				if remove {
					fmt.Printf("Removing resources from deployment '%s' in namespace '%s'...\n", deployment, namespace)
					err := client.RemoveResourcesAdvanced(namespace, deployment, containerName, resourcesToRemove, allContainers)
					if err != nil {
						return fmt.Errorf("failed to update deployment %s: %w", deployment, err)
					}
					fmt.Printf("✓ Successfully removed resources from deployment '%s'\n", deployment)
				} else {
					action := "Configuring"
					if override {
						action = "Updating"
					}
					fmt.Printf("%s resources for deployment '%s' in namespace '%s'...\n", action, deployment, namespace)
					err := client.ManageResourcesAdvanced(namespace, deployment, containerName, resources, override, allContainers)
					if err != nil {
						return fmt.Errorf("failed to update deployment %s: %w", deployment, err)
					}
					fmt.Printf("✓ Successfully updated resources for deployment '%s'\n", deployment)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	cmd.Flags().StringVarP(&kubeconfig, "kubeconfig", "k", "", "Path to kubeconfig file")
	cmd.Flags().StringSliceVarP(&deployments, "deployment", "d", []string{}, "Deployment names (comma-separated or multiple flags)")
	cmd.Flags().StringVarP(&containerName, "container", "c", "", "Container name (defaults to first container)")
	cmd.Flags().StringVar(&cpuLimit, "cpu-limit", "", "CPU limit (e.g., '500m', '1')")
	cmd.Flags().StringVar(&memoryLimit, "memory-limit", "", "Memory limit (e.g., '512Mi', '1Gi')")
	cmd.Flags().StringVar(&cpuRequest, "cpu-request", "", "CPU request (e.g., '100m', '500m')")
	cmd.Flags().StringVar(&memoryRequest, "memory-request", "", "Memory request (e.g., '128Mi', '512Mi')")
	cmd.Flags().BoolVarP(&override, "override", "o", false, "Override existing resource values")
	cmd.Flags().BoolVarP(&remove, "remove", "r", false, "Remove specified resource values")
	cmd.Flags().BoolVarP(&allContainers, "all-containers", "a", false, "Apply changes to all containers in the deployment")

	cmd.MarkFlagRequired("deployment")

	return cmd
}