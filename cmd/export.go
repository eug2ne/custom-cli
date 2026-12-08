package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"

	"github.com/spf13/cobra"
)

// TODO: add overwrite flag (current default is overwrite)
// TODO: add preserve flag (decide if older/newer versions will be deleted after creating export)
// TODO: add project config for version format

var projectName string
var fVersion string
var force bool
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "export contents",
	Long:  "export contents + add version",
	Run: func(cmd *cobra.Command, args []string) {
		// get current working directory
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		// create + compress export contents
		version, err := internal.ExportContents(wd, projectName, fVersion, force)
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] Export Error: can not export contents.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "%s v%s exported successfully!\n", projectName, version)

		// update version in project config
		pViper.Set("version", version)
		if err := pViper.WriteConfig(); err != nil {
			fmt.Fprint(os.Stderr, "[ERR] Export Error: can not update version in project config.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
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

	// force flag - if true, bypass content checks
	exportCmd.Flags().BoolVar(&force, "force", false, "bypass content checks to export contents")
	// project version flag
	exportCmd.Flags().StringVarP(&fVersion, "ver", "v", "", "save export in given version")

	// get projectName
	projectName = pViper.GetString("project_name")
}
