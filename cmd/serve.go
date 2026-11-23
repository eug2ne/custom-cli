package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"

	"github.com/spf13/cobra"
)

var port int16
var remote bool
var remote_url string
var remote_tag string
var save bool
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "render project in either local server or remote url (default: local)",
	Long:  "render project in either local server or remote url (default: local) + save flag value to config using -s flag",
	Run: func(cmd *cobra.Command, args []string) {
		// TODO: get project viper instance
		cfg_viper, err := config.GetProjectViper()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		if save {
			// save any flags defined to project config
			if cmd.Flag("port").Changed {
				cfg_viper.Set("local.port", port)
			}
			if remote && cmd.Flag("url").Changed {
				cfg_viper.Set("remote.url", remote_url)
			}
			if remote && cmd.Flag("tag").Changed {
				cfg_viper.Set("remote.tag", remote_tag)
			}
			cfg_viper.WriteConfig()
			fmt.Printf("Saved flags to config\n")
		}

		if !remote {
			cfg_viper.ReadInConfig()
			// run content in local server (default)
			fmt.Printf("Project Name: %s\n", cfg_viper.GetString("project_name"))
			fmt.Printf("Viper Port: %v\n", cfg_viper.GetInt("local.port"))
			fmt.Printf("Flag Port: %v\n", port)
			if cmd.Flag("port").Changed {
				// run local server in provided port
				fmt.Printf("Server starting on localhost:%d\n", port)
				internal.RunLocal(port)
			} else {

			}
		} else {
			// TODO: run content in remote url

		}

		// TODO: add remote flag + tag option
		// TODO: set default flag + url value with viper
	},
}

func init() {
	// port flag - (default) 3000
	serveCmd.Flags().Int16VarP(&port, "port", "p", 3000, "define port number for local server")

	// remote flag
	serveCmd.Flags().BoolVarP(&remote, "remote", "r", false, "run layout in remote url")
	// remote_url, remote_tag
	serveCmd.Flags().StringVarP(&remote_url, "url", "u", "", "define remote url used for remote rendering")
	serveCmd.Flags().StringVarP(&remote_tag, "tag", "t", "body", "define the tag where the html content will be copied in the remote url")

	// save flag
	serveCmd.Flags().BoolVarP(&save, "save", "s", false, "save flag values to project config")

	rootCmd.AddCommand(serveCmd)
}
