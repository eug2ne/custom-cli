package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// TODO: create command for setting cli config + default project config

var rootCmd = &cobra.Command{
	Use:   "greating-cli",
	Short: "custom CLI for web publish task at greating",
	Long:  "custom CLI for web publish task at greating (maybe expand into general CLI tool??)",
	Run: func(cmd *cobra.Command, args []string) {
		if version {
			fmt.Fprintf(os.Stderr, "%s\n", viper.GetString("version"))
		}
	},
}

var cfgFile string = `C:\Users\GFuser\Documents\dev\greatingCLI\config.yml`
var version bool

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprint(os.Stderr, "Oops. An error while executing greating-cli.\n")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	// version flag
	rootCmd.Flags().BoolVar(&version, "version", false, "display CLI tool version")

	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(exportCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		viper.AddConfigPath(wd)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// set default config values
	viper.SetDefault("default_config.version", "1.0.0")
	viper.SetDefault("default_config.local.port", "3000")
	viper.SetDefault("default_config.remote.url", "")
	viper.SetDefault("default_config.remote.tag", "body")

	viper.AutomaticEnv()
	viper.SetEnvPrefix("GREATINGCLI")

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "[ERR] Config Error: can not read cli-config from %s\n", viper.ConfigFileUsed())
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
