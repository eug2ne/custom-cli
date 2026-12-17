package main

import (
	"fmt"
	"os"

	"github.com/eug2ne/custom-cli/cmd"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// TODO: set .env on cli install + import .env value as cfgFile path
var cfgPath string = `C:\Users\GFuser\Documents\dev\greatingCLI\config.yml`

func main() {
	// execute root cmd
	cmd.Execute()
}

func initConfig() {
	if len(cfgPath) != 0 {
		viper.SetConfigFile(cfgPath)
	} else {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wd: %s\n", wd)
		viper.AddConfigPath(wd)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// set default config values
	viper.SetDefault("default_config.version", "1.0.0")
	viper.SetDefault("default_config.local.port", "3000")
	viper.SetDefault("default_config.remote.url", "")

	viper.AutomaticEnv()
	viper.SetEnvPrefix("GREATINGCLI")

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "[ERR] Config Error: can not read cli-config from %s\n", viper.ConfigFileUsed())
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// set config
	cobra.OnInitialize(initConfig)
}
