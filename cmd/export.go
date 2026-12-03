package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"

	"github.com/spf13/cobra"
)

// TODO: add overwrite flag (currently default is overwrite)
// TODO: add preserve flag (decide if older/newer versions will be deleted after creating export)
// TODO: add project config for version format
var projectName string
var fVersion string
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "export contents",
	Long:  "export contents + add version",
	Run: func(cmd *cobra.Command, args []string) {
		// get current working directory
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprint(os.Stderr, "Error: can not get current working directory.")
			panic(err)
		}

		// create + compress export contents
		version, err := internal.ExportContents(wd, projectName, fVersion)
		if err != nil {
			fmt.Print("Error: can not export contents.")
			panic(err)
		}
		fmt.Printf("latest version: %s\n", version)

		// update version in project config
		pViper.Set("version", version)
		if err := pViper.WriteConfig(); err != nil {
			fmt.Fprint(os.Stderr, "Error: can not update version in project config.")
			panic(err)
		}
	},
}

func init() {
	// create project viper
	var err error
	pViper, err = config.GetProjectViper()
	if err != nil {
		fmt.Printf("Error: can not create project viper: %s", err)
		os.Exit(1)
	}

	// project version flag
	exportCmd.Flags().StringVarP(&fVersion, "ver", "v", "", "save export in given version")

	// get projectName
	projectName = pViper.GetString("project_name")
}
