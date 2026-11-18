package cmd

import (
	"github.com/spf13/cobra"
)

var remote bool
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "run project in server",
	Long:  "run project in server + define local/",
	Run: func(cmd *cobra.Command, args []string) {
		// TODO: run content in local server (default)

		// TODO: add remote flag + url, insert_tag option
		// TODO: set default flag + url value with viper
	},
}

func init() {
	runCmd.Flags().BoolVar(&remote, "remote", false, "run contents in remote page")
	rootCmd.AddCommand(runCmd)
}
