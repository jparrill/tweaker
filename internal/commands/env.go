package commands

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"tweaker/pkg/kubernetes"
	"tweaker/pkg/utils"
)

func NewEnvCommand() *cobra.Command {
	var (
		namespace     string
		kubeconfig    string
		envVars       []string
		deployments   []string
		override      bool
		remove        bool
		allContainers bool
	)

	cmd := &cobra.Command{
		Use:   "env",
		Short: "Add environment variables to deployments",
		Long: `Add, modify, or remove environment variables in one or more deployments.

BASIC USAGE:
  tweaker env -d <deployment> -e "KEY=value"

Environment variables should be specified in KEY=VALUE format for add/modify operations,
or KEY format for remove operations.`,
		Example: `  # Basic: Add environment variable
  tweaker env -d my-app -e "API_KEY=secret123"

  # Multiple variables
  tweaker env -d my-app -e "API_KEY=secret123" -e "DEBUG=true"

  # Multiple deployments
  tweaker env -d app1,app2 -e "API_KEY=secret123"

  # Update existing variable (requires --override)
  tweaker env -d my-app -e "API_KEY=newsecret" --override

  # Remove variables
  tweaker env -d my-app -e "API_KEY" -e "DEBUG" --remove

  # Apply to all containers
  tweaker env -d my-app -e "CONFIG=value" --all-containers

  # Different namespace
  tweaker env -n production -d my-app -e "ENV=prod"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(deployments) == 0 {
				return fmt.Errorf("at least one deployment must be specified")
			}
			if len(envVars) == 0 {
				return fmt.Errorf("at least one environment variable must be specified")
			}

			// Validate mutually exclusive flags
			if override && remove {
				return fmt.Errorf("cannot use --override and --remove flags together")
			}

			// Validate namespace
			if err := utils.ValidateNamespace(namespace); err != nil {
				return err
			}

			var envMap map[string]string
			var envKeysToRemove []string

			if remove {
				// For remove operation, parse only keys
				for _, env := range envVars {
					key := strings.TrimSpace(env)
					if key == "" {
						return fmt.Errorf("environment variable key cannot be empty")
					}
					if err := utils.ValidateEnvironmentVariableName(key); err != nil {
						return err
					}
					envKeysToRemove = append(envKeysToRemove, key)
				}
			} else {
				// For add/modify operations, parse key=value pairs
				envMap = make(map[string]string)
				for _, env := range envVars {
					name, value, err := utils.ParseAndValidateEnvironmentVariable(env)
					if err != nil {
						return err
					}
					envMap[name] = value
				}

				// Validate all environment variables
				if err := utils.ValidateEnvironmentVariables(envMap); err != nil {
					return err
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

			// Apply operations to each deployment
			for _, deployment := range deploymentList {
				if remove {
					fmt.Printf("Removing environment variables from deployment '%s' in namespace '%s'...\n", deployment, namespace)
					err := client.RemoveEnvironmentVariablesAdvanced(namespace, deployment, envKeysToRemove, allContainers)
					if err != nil {
						return fmt.Errorf("failed to update deployment %s: %w", deployment, err)
					}
					fmt.Printf("✓ Successfully removed environment variables from deployment '%s'\n", deployment)
				} else {
					action := "Adding"
					if override {
						action = "Updating"
					}
					fmt.Printf("%s environment variables to deployment '%s' in namespace '%s'...\n", action, deployment, namespace)
					err := client.ManageEnvironmentVariablesAdvanced(namespace, deployment, envMap, override, allContainers)
					if err != nil {
						return fmt.Errorf("failed to update deployment %s: %w", deployment, err)
					}
					fmt.Printf("✓ Successfully updated deployment '%s'\n", deployment)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	cmd.Flags().StringVarP(&kubeconfig, "kubeconfig", "k", "", "Path to kubeconfig file")
	cmd.Flags().StringSliceVarP(&envVars, "env", "e", []string{}, "Environment variables in KEY=VALUE format (or KEY for removal)")
	cmd.Flags().StringSliceVarP(&deployments, "deployment", "d", []string{}, "Deployment names (comma-separated or multiple flags)")
	cmd.Flags().BoolVarP(&override, "override", "o", false, "Override existing environment variables")
	cmd.Flags().BoolVarP(&remove, "remove", "r", false, "Remove specified environment variables")
	cmd.Flags().BoolVarP(&allContainers, "all-containers", "a", false, "Apply changes to all containers in the deployment")

	cmd.MarkFlagRequired("deployment")
	cmd.MarkFlagRequired("env")

	return cmd
}

func parseCommaSeparatedList(items []string) []string {
	var result []string
	for _, item := range items {
		parts := strings.Split(item, ",")
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
	}
	return result
}