package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// TODO: create command for setting cli config + default project config

var mobile bool // common variable

var rootCmd = &cobra.Command{
	Use:   "custom-cli",
	Short: "custom CLI for managing simple web publish projects",
	Long:  "custom CLI for managing HTML, CSS, JS based web publish projects",
	Run: func(cmd *cobra.Command, args []string) {
		if version {
			fmt.Fprintf(os.Stderr, "%s\n", viper.GetString("version"))
		}
	},
}

var version bool

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprint(os.Stderr, "Oops. An error while executing custom-cli.\n")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// version flag
	rootCmd.Flags().BoolVar(&version, "version", false, "display custom-cli version")

	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(exportCmd)
}
