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
by adding environment variables and configuring resource limits and requests.`,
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