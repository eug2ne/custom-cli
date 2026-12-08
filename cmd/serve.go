package cmd

import (
	"custom-cli/internal"
	"custom-cli/internal/config"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var port int16
var remote bool
var mobile bool
var remote_url string
var remote_tag string
var cookie string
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
			fmt.Fprint(os.Stderr, "Saved flags to project config.\n")
		}

		if !remote {
			wd, err := os.Getwd()
			if err != nil {
				fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			path := filepath.Join(wd, "contents")
			// run content in local server (default)
			fmt.Printf("Server starting on localhost:%d\n", port)
			internal.RunLocal(port, path)
		} else {
			if remote_url == "" {
				fmt.Println("[ERR] Error: url was not provided or found in config.")
				os.Exit(1)
			}
			wd, err := os.Getwd()
			if err != nil {
				fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			path := filepath.Join(wd, "contents")
			// run content in remote url
			if err := internal.RunRemote(remote_url, remote_tag, path, cookie, mobile); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
	},
}

func init() {
	// create project viper
	var err error
	pViper, err = config.GetProjectViper()
	if err != nil {
		fmt.Fprint(os.Stderr, "[ERR] Config Error: can not create project viper.\n")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// port flag - (default) 3000
	serveCmd.Flags().Int16VarP(&port, "port", "p", int16(pViper.GetInt("local.port")), "define port number for local server")
	pViper.BindPFlag("local.port", serveCmd.Flag("port"))

	// remote flag
	serveCmd.Flags().BoolVarP(&remote, "remote", "r", false, "run layout in remote url")
	serveCmd.Flags().BoolVar(&mobile, "mo", false, "render layout in mobile view")
	// remote_url, remote_tag
	serveCmd.Flags().StringVarP(&remote_url, "url", "u", pViper.GetString("remote.url"), "define remote url used for remote rendering")
	pViper.BindPFlag("remote.url", serveCmd.Flag("url"))
	serveCmd.Flags().StringVarP(&remote_tag, "tag", "t", pViper.GetString("remote.tag"), "define the tag where the html content will be copied in the remote url")
	pViper.BindPFlag("remote.tag", serveCmd.Flag("tag"))
	// cookie flag
	serveCmd.Flags().StringVarP(&cookie, "cookie", "c", pViper.GetString("remote.cookie"), "define cookie for remote url")
	pViper.BindPFlag("remote.cookie", serveCmd.Flag("cookie"))

	// save flag
	serveCmd.Flags().BoolVarP(&save, "save", "s", false, "save flag values to project config")
}
