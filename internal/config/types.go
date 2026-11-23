package config

import (
	"github.com/spf13/viper"
)

type CliConfig struct {
	Version        string `yaml: "version"`
	Creator        string `yaml: "creator"`
	ProjectConfigs map[string]*viper.Viper
	GithubRepo     string `yaml: "github_repo"`
	DefaultValues  struct {
		version string `yaml: "version"`
		local   struct {
			port int16 `yaml: "port"`
		}
		remote struct {
			url string `yaml: "url"`
			tag string `yaml: "tag"`
		}
	} `yaml: "default_values"`
}

type ProjectConfig struct {
	Version     string `json: "version"`
	ProjectName string `json: "project_name"`
	Local       struct {
		Port int16 `json: "port"`
	} `json: "local"`
	Remote struct {
		Url string `json: "url"`
		Tag string `json: "tag"`
	} `json: "remote"`
	Github string `json: "github_repo"`
}
