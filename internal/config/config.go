package config

import (
	"github.com/spf13/viper"
)

func init() {
	viper.SetDefault("server.port", 3000)
	viper.SetDefault("server.host", "0.0.0.0")
}
