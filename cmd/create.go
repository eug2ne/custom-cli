package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// TODO: add git init option
var include_moblie bool
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "create web publish project",
	Long:  "create web publish project (can specify settings)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// create default project directory
		var project_name = args[0]
		if err := os.Mkdir(project_name, os.ModePerm); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		// create config.json in project directory
		if err := config.CreateProjectConfig(project_name); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// create folders within directory
		assets_folder_path := filepath.Join(project_name, "assets")
		contents_folder_path := filepath.Join(project_name, "contents")
		versions_folder_path := filepath.Join(project_name, "versions")

		if err := os.MkdirAll(assets_folder_path, os.ModePerm); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err := os.MkdirAll(contents_folder_path, os.ModePerm); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err := os.MkdirAll(versions_folder_path, os.ModePerm); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// create index.html, style.css in contents
		if err := internal.CreateTemplate(project_name, contents_folder_path, "pc"); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		// create mo contents
		if include_moblie {
			if err := internal.CreateTemplate(project_name, contents_folder_path, "mo"); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
	},
}

func init() {
	createCmd.Flags().BoolVarP(&include_moblie, "include-mobile", "m", false, "include mobile page in project")
	rootCmd.AddCommand(createCmd)
}
