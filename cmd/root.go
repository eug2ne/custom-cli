package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "greating-cli",
	Short: "custom CLI for web publish task at greating",
	Long:  "custom CLI for web publish task at greating (maybe expand into general CLI tool??)",
	Run: func(cmd *cobra.Command, args []string) {
		if version {
			fmt.Fprintf(os.Stderr, "%s", viper.GetString("version"))
		}
	},
}

var version bool

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Oops. An error while executing greatingCLI '%s'\n", err)
		os.Exit(1)
	}
}

func init() {
	// version flag
	rootCmd.Flags().BoolVar(&version, "version", false, "display CLI tool version")
}
