package cmd

import (
	"fmt"
	"greating-cli/internal"
	"greating-cli/internal/config"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5"

	"github.com/spf13/cobra"
)

var gitInit bool
var includeMobile bool
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "create web publish project",
	Long:  "create web publish project (can specify settings)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// create project directory
		var project_name = args[0]
		if gitInit {
			// create git repository
			if _, err := git.PlainInit(project_name, false); err != nil {
				fmt.Fprint(os.Stderr, "[ERR] Git Error: can not create git repository.\n")
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			if err := os.Mkdir(project_name, os.ModePerm); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}

		// create config.json in project directory
		if err := config.CreateProjectConfig(project_name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		// create folders within directory
		assets_folder_path := filepath.Join(project_name, "assets")
		contents_folder_path := filepath.Join(project_name, "contents")
		versions_folder_path := filepath.Join(project_name, "versions")

		if err := os.MkdirAll(assets_folder_path, os.ModePerm); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.MkdirAll(contents_folder_path, os.ModePerm); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.MkdirAll(versions_folder_path, os.ModePerm); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		// create index.html, style.css in contents
		if err := internal.CreateTemplate(project_name, contents_folder_path, "pc"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		// create mo contents
		if includeMobile {
			if err := internal.CreateTemplate(project_name, contents_folder_path, "mo"); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}

		// create .gitignore
		if gitInit {
			if err := os.WriteFile(filepath.Join(project_name, ".gitignore"), []byte(""), os.ModePerm); err != nil {
				fmt.Fprintf(os.Stderr, "[ERR] File Error: Can not create file %s.\n", filepath.Join(project_name, ".gitignore"))
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	},
}

func init() {
	createCmd.Flags().BoolVar(&gitInit, "git", false, "create project as a git repository")
	createCmd.Flags().BoolVarP(&includeMobile, "include-mobile", "m", false, "include mobile page in project")
}
