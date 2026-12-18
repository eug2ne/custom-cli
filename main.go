package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/eug2ne/custom-cli/cmd"
	"github.com/eug2ne/custom-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// TODO: set .env on cli install + import .env value as cfgFile path
// var cfgPath string = `C:\Users\GFuser\Documents\dev\greatingCLI\config.yml`
var cfg config.CliConfig

func main() {
	// execute root cmd
	cmd.Execute()
}

func initConfig() {
	if (config.CliConfig{}) == cfg {
		// TODO: get package meta data from git > create cfg
		meta, ok := debug.ReadBuildInfo()
		if !ok {
			fmt.Fprint(os.Stderr, "[ERR] Error: can not get package meta data.\n")
		}
		fmt.Println(meta.Main)
	} else {
		// wd, err := os.Getwd()
		// if err != nil {
		// 	fmt.Fprint(os.Stderr, "[ERR] File Error: can not get current working directory.\n")
		// 	fmt.Fprintln(os.Stderr, err)
		// 	os.Exit(1)
		// }
		// fmt.Printf("wd: %s\n", wd)
		// viper.AddConfigPath(wd)
		// viper.SetConfigType("yaml")
		// viper.SetConfigName("config")
	}

	// set default config values
	viper.SetDefault("default_config.version", "1.0.0")
	viper.SetDefault("default_config.local.port", "3000")
	viper.SetDefault("default_config.remote.url", "")

	viper.AutomaticEnv()
	viper.SetEnvPrefix("CUSTOMCLI")
}

func init() {
	// set config
	cobra.OnInitialize(initConfig)
}
