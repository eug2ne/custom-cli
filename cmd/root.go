package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "greatingCLI",
	Short: "custom CLI for web publish task at greating",
	Long:  "custom CLI for web publish task at greating (maybe expand into general CLI tool??)",
	Run: func(cmd *cobra.Command, args []string) {

	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error while executing greatingCLI '%s'\n", err)
		os.Exit(1)
	}
}
