/*
Tweaker - A Go CLI tool for modifying Kubernetes deployments

Licensed under MIT License
Copyright (c) 2025 Tweaker CLI
*/
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tweaker/internal/commands"
)

var rootCmd = &cobra.Command{
	Use:   "tweaker",
	Short: "A CLI tool to modify Kubernetes deployments",
	Long: `Tweaker is a CLI tool that allows you to modify Kubernetes deployments
by adding environment variables and configuring resource limits and requests.

QUICK START:
  tweaker env -d my-app -e "API_KEY=secret123"              # Add environment variable
  tweaker resources -d my-app --cpu-limit="500m"           # Set resource limit`,
	Example: `  # Environment variables
  tweaker env -d my-app -e "API_KEY=secret123"
  tweaker env -d my-app -e "DEBUG=true" --override

  # Resource limits
  tweaker resources -d my-app --cpu-limit="500m" --memory-limit="512Mi"
  tweaker resources -d my-app --cpu-request="100m" --memory-request="128Mi"

  # Multiple deployments
  tweaker env -d app1,app2 -e "SHARED_CONFIG=value"
  tweaker resources -d app1,app2 --cpu-limit="1"`,
}

func main() {
	// Add subcommands
	rootCmd.AddCommand(commands.NewEnvCommand())
	rootCmd.AddCommand(commands.NewResourcesCommand())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}