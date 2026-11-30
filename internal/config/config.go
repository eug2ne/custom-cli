package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// cli config
func ReadCliConfig() (*CliConfig, error) {
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cliConfig = &CliConfig{}
	if err := viper.Unmarshal(cliConfig); err != nil {
		return nil, err
	}

	return cliConfig, nil
}

// project config
func CreateProjectConfig(project_name string) error {
	// get default values from global viper
	var defaultConfig = DefaultConfig{}
	defaultConfig.version = viper.GetString("default_config.version")
	defaultConfig.local.port = int16(viper.GetInt("default_config.local.port"))
	defaultConfig.remote.url = viper.GetString("default_config.remote.url")
	defaultConfig.remote.tag = viper.GetString("default_config.remote.tag")

	// create project viper
	pViper := viper.New()
	pViper.Set("project_name", project_name)
	pViper.Set("version", defaultConfig.version)
	pViper.SetDefault("local.port", defaultConfig.local.port)
	pViper.SetDefault("remote.url", defaultConfig.remote.url)
	pViper.SetDefault("remote.tag", defaultConfig.remote.tag)

	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	pViper.AddConfigPath(filepath.Join(wd, project_name))
	pViper.SetConfigName("config")
	pViper.SetConfigType("json")

	// write project config file
	if err := pViper.SafeWriteConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileAlreadyExistsError); ok {
			err = pViper.WriteConfig()
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}

	return nil
}

func GetProjectViper() (*viper.Viper, error) {
	// create project viper
	pViper := viper.New()

	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	pViper.AddConfigPath(wd)
	pViper.SetConfigType("json")
	pViper.SetConfigName("config")

	if err := pViper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Project config using config file: ", pViper.ConfigFileUsed())
	}

	// type check
	var projectConfig = &ProjectConfig{}
	if err := pViper.Unmarshal(projectConfig); err != nil {
		return nil, err
	}

	return pViper, nil
}
