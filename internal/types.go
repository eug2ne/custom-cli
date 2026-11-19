package internal

type CliConfig struct {
	Version     string
	creator     string
	Projects    []string
	github_repo string
}

type ProjectConfig struct {
	version      string
	project_name string
	server       struct {
		local struct {
			port int16
		}
		remote struct {
			url string
			tag string
		}
	}
}
