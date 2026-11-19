package cmd

import (
	"greatingCLI/internal"

	"github.com/spf13/cobra"
)

var port int16
var remote bool
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "run project in server",
	Long:  "run project in server + define local/",
	Run: func(cmd *cobra.Command, args []string) {
		// TODO: run content in local server (default)
		internal.RunLocal(port)

		// TODO: add remote flag + url, insert_tag option
		// TODO: set default flag + url value with viper
	},
}

func init() {
	// port flag - (default) 3000
	runCmd.Flags().Int16VarP(&port, "port", "p", 3000, "define port number for local server")

	// remote flag
	runCmd.Flags().BoolVarP(&remote, "remote", "r", false, "run layout in remote url")
	// TODO: add remote_url, remote_tag as flags

	rootCmd.AddCommand(runCmd)
}
