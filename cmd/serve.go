package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/eug2ne/custom-cli/internal"
	"github.com/eug2ne/custom-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var port int16
var remote bool
var remoteurl string
var remotetag string
var cookie string
var no_cookie bool
var save bool

var pViper *viper.Viper
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "render project in either local server or remote url (default: local)",
	Long:  "render project in either local server or remote url (default: local) + save flag value to config using -s flag",
	Run: func(cmd *cobra.Command, args []string) {
		if save {
			// save any flags defined to project config
			if mobile {
				pViper.Set("remote.tag.mo", remotetag)
			} else {
				pViper.Set("remote.tag.pc", remotetag)
			}
			pViper.WriteConfig()
			fmt.Fprint(os.Stderr, "Saved flags to project config.\n")
		}

		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		if !remote {
			// run content in local server (default)
			fmt.Printf("Server starting on localhost:%d\n", port)
			internal.RunLocal(port, wd)
		} else {
			if remoteurl == "" {
				fmt.Println("[ERR] Error: url was not provided or found in config.json.")
				os.Exit(1)
			}
			path := filepath.Join(wd, "contents")

			// get remotetag
			if mobile && pViper.Get("remote.tag.mo") != nil && !cmd.Flags().Changed("tag") {
				remotetag = pViper.GetString("remote.tag.mo")
			} else if pViper.Get("remote.tag.pc") != nil && !cmd.Flags().Changed("tag") {
				remotetag = pViper.GetString("remote.tag.pc")
			}

			if no_cookie {
				cookie = "" // ignore all cookie values from flag + config.json
			}
			// run content in remote url
			if err := internal.RunRemote(remoteurl, remotetag, path, cookie, mobile); err != nil {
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
	// remoteurl, remotetag
	serveCmd.Flags().StringVarP(&remoteurl, "url", "u", pViper.GetString("remote.url"), "define remote url used for remote rendering")
	pViper.BindPFlag("remote.url", serveCmd.Flag("url"))
	serveCmd.Flags().StringVarP(&remotetag, "tag", "t", "body", "define the tag where the html content will be copied in the remote url")
	// cookie flag
	serveCmd.Flags().StringVar(&cookie, "cookie", pViper.GetString("remote.cookie"), "define cookie for remote url")
	pViper.BindPFlag("remote.cookie", serveCmd.Flag("cookie"))
	serveCmd.Flags().BoolVar(&no_cookie, "no-cookie", false, "ignore all cookie values both from the flag and config.json")

	// save flag
	serveCmd.Flags().BoolVarP(&save, "save", "s", false, "save flag values to project config")
}
