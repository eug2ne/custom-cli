package config

type CliConfig struct {
	Version string `yaml: "version"`
	Creator string `yaml: "creator"`
	Github  string `yaml: "github"`
}

type DefaultConfig struct {
	version string `yaml: "version"`
	local   struct {
		port int16 `yaml: "port"`
	} `yaml: "local"`
	remote struct {
		url string `yaml: "url"`
		tag struct {
			pc string `yaml: "pc"`
			mo string `yaml: "mo"`
		} `yaml: "tag"`
	} `yaml: "remote"`
}

type ProjectConfig struct {
	version     string `json: "version"`
	projectName string `json: "project_name"`
	local       struct {
		port int16 `json: "port"`
	} `json: "local"`
	remote struct {
		url string `json: "url"`
		tag struct {
			pc string `json: "pc"`
			mo string `json: "mo"`
		} `json: "tag"`
		cookie string `json: "cookie"`
	} `json: "remote"`
	github string `json: "github"`
}
