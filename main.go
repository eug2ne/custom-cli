package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/eug2ne/custom-cli/cmd"
	"github.com/eug2ne/custom-cli/internal"
	"github.com/eug2ne/custom-cli/internal/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// TODO: set .env on cli install + import .env value as cfgFile path
//
//go:embed config.yml
var cfgFs embed.FS
var cfg config.CliConfig

//go:embed templates/*
var templates embed.FS

func main() {
	// pass templates embed
	internal.Templates = templates
	// execute root cmd
	cmd.Execute()
}

func initConfig() {
	viper.Unmarshal(&cfg)
	if (config.CliConfig{}) == cfg {
		// open cfgFs
		f, err := cfgFs.Open("config.yml")
		if err != nil {
			fmt.Fprint(os.Stderr, "[ERR] Error: can not parse config.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()

		// read config.yml to viper
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(f); err != nil {
			fmt.Fprint(os.Stderr, "[ERR] Error: can not parse config.\n")
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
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
