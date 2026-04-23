package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "cicd",
		Short: "Run CI/CD pipelines from CLI",
	}

	path     string
	isFolder bool
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Add the flags to the root command.
}
