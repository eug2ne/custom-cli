package cmd

import (
	"fmt"
	"greatingCLI/internal"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "greatingCLI",
	Short: "custom CLI for web publish task at greating",
	Long:  "custom CLI for web publish task at greating (maybe expand into general CLI tool??)",
	Run: func(cmd *cobra.Command, args []string) {
		// get cli-config
		cli_config, err := internal.NewCliConfig("./config.yml")
		if err != nil {
			log.Fatal(err)
		}

		if project {
			fmt.Fprintf(os.Stderr, "%v", cli_config.Projects)
			return
		}
		if version {
			fmt.Fprintf(os.Stderr, "%s", cli_config.Version)
		}
	},
}

var project bool
var version bool

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error while executing greatingCLI '%s'\n", err)
		os.Exit(1)
	}
}

func init() {
	// project flag
	rootCmd.Flags().BoolVarP(&project, "project", "p", false, "display projects created with CLI")
	// version flag
	rootCmd.Flags().BoolVar(&version, "version", false, "display CLI tool version")
}
