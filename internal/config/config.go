package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// cli config
var cliConfig CliConfig

func CreateCliConfig(config_path string) error {
	// Create cli config
	cliConfig = CliConfig{}

	// Open default config file
	default_config, err := os.Open("./config.yml")
	if err != nil {
		return err
	}
	defer default_config.Close()

	// Init new YAML decode
	d := yaml.NewDecoder(default_config)

	// Start YAML decoding from file
	if err := d.Decode(&cliConfig); err != nil {
		return err
	}

	// TODO: create new config.yml in new config_path
	content, err := yaml.Marshal(cliConfig)
	if err != nil {
		return err
	}
	if err := os.WriteFile(config_path, content, os.ModePerm); err != nil {
		return err
	}
	cliConfig.ProjectConfigs = make(map[string]*viper.Viper)

	return nil
}

func ReadCliConfig() (*CliConfig, error) {
	return &cliConfig, nil
}

// project config
func CreateProjectConfig(project_name string) error {
	// get default values from cli config
	default_values := cliConfig.DefaultValues
	// create project viper
	cfg_viper := viper.New()
	cfg_viper.Set("project_name", project_name)
	cfg_viper.Set("version", default_values.version)
	cfg_viper.SetDefault("local.port", default_values.local.port)
	cfg_viper.SetDefault("remote.url", default_values.remote.url)
	cfg_viper.SetDefault("remote.tag", default_values.remote.tag)

	cfg_viper.SetConfigName("config")
	cfg_viper.SetConfigType("json")
	cfg_viper.AddConfigPath(filepath.Join(".", project_name))

	// write project config file
	err := cfg_viper.SafeWriteConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileAlreadyExistsError); ok {
			err = cfg_viper.WriteConfig()
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}

	// save project viper instance
	if cliConfig.ProjectConfigs == nil {
		cliConfig.ProjectConfigs = map[string]*viper.Viper{
			project_name: cfg_viper,
		}
	}
	// DEBUG: cliConfig is not saved permanently

	return nil
}

func GetProjectViper() (*viper.Viper, error) {
	// read project_name from config.json
	cfg_json := struct{ project_name string }{}
	file, err := os.Open(filepath.Join(".", "config.json"))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	d := json.NewDecoder(file)
	if err := d.Decode(&cfg_json); err != nil {
		return nil, err
	}
	var project_name string = cfg_json.project_name

	// get project viper instance
	fmt.Printf("%v\n", cliConfig.ProjectConfigs)
	cfg_viper := cliConfig.ProjectConfigs[project_name]

	return cfg_viper, nil
}

func ReadProjectConfig() (*ProjectConfig, error) {
	// get project viper instance
	cfg_viper, err := GetProjectViper()
	if err != nil {
		return nil, err
	}
	// read viper instance
	config := &ProjectConfig{}
	err = cfg_viper.ReadInConfig()
	if err != nil {
		return nil, err
	}
	err = cfg_viper.Unmarshal(config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// func ValidateConfigPath(path string) error {
// 	s, err := os.Stat(path)
// 	if err != nil {
// 		return err
// 	}
// 	if s.IsDir() {
// 		return fmt.Errorf("'%s' is a directory, not a normal file", path)
// 	}
// 	return nil
// }
