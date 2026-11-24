package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var port int16
var remote bool
var remote_url string
var remote_tag string
var save bool
var pViper *viper.Viper
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "render project in either local server or remote url (default: local)",
	Long:  "render project in either local server or remote url (default: local) + save flag value to config using -s flag",
	Run: func(cmd *cobra.Command, args []string) {
		if save {
			// save any flags defined to project config
			pViper.WriteConfig()
			fmt.Printf("Saved flags to config\n")
		}

		if !remote {
			// run content in local server (default)
			fmt.Printf("Server starting on localhost:%d\n", port)
			internal.RunLocal(port)
		} else {
			// TODO: run content in remote url

		}

		// TODO: add remote flag + tag option
		// TODO: set default flag + url value with viper
	},
}

func init() {
	// create project viper
	pViper, err := config.GetProjectViper()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// port flag - (default) 3000
	serveCmd.Flags().Int16VarP(&port, "port", "p", 3000, "define port number for local server")
	pViper.BindPFlag("local.port", serveCmd.Flag("port"))

	// remote flag
	serveCmd.Flags().BoolVarP(&remote, "remote", "r", false, "run layout in remote url")
	// remote_url, remote_tag
	serveCmd.Flags().StringVarP(&remote_url, "url", "u", "", "define remote url used for remote rendering")
	pViper.BindPFlag("remote.url", serveCmd.Flag("url"))
	serveCmd.Flags().StringVarP(&remote_tag, "tag", "t", "body", "define the tag where the html content will be copied in the remote url")
	pViper.BindPFlag("remote.tag", serveCmd.Flag("tag"))

	// save flag
	serveCmd.Flags().BoolVarP(&save, "save", "s", false, "save flag values to project config")

	rootCmd.AddCommand(serveCmd)
}
